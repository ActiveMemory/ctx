//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package bridge

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/config/cli"
	"github.com/ActiveMemory/ctx/internal/config/mcp/cfg"
	"github.com/ActiveMemory/ctx/internal/config/mcp/schema"
	"github.com/ActiveMemory/ctx/internal/entity"
	"github.com/ActiveMemory/ctx/internal/rc"
)

// sample is a tool with one parameter of each shape.
func sample() Tool {
	return Tool{
		Name: "ctx_sample",
		Params: []Param{
			{Name: "id", Type: schema.String, Required: true},
			{Name: "note", Flag: "note", Type: schema.String},
			{Name: "last", Flag: "last", Type: schema.Integer},
			{Name: "dry_run", Flag: "dry-run", Type: schema.Boolean},
			{Name: "types", Type: schema.String, Split: true},
			{Name: "short", Flag: "short", Type: schema.String, MaxLen: 4},
			{
				Name: "mode", Flag: "mode", Type: schema.String,
				Enum: []string{"slow", "safe"},
			},
		},
		Fixed: []string{"--yes"},
	}
}

// strict is sample plus a required split positional.
func strict() Tool {
	t := sample()
	t.Params = append(t.Params, Param{
		Name: "kinds", Type: schema.String, Split: true, Required: true,
	})
	return t
}

func TestArgv(t *testing.T) {
	tests := []struct {
		name string
		args map[string]interface{}
		want []string
	}{
		{
			name: "positional only",
			args: map[string]interface{}{"id": "a1"},
			want: []string{"--yes", "--", "a1"},
		},
		{
			name: "flags precede fixed args and positionals",
			args: map[string]interface{}{
				"id": "a1", "note": "good catch",
				"last": float64(5), "dry_run": true,
			},
			want: []string{
				"--note=good catch", "--last=5", "--dry-run=true",
				"--yes", "--", "a1",
			},
		},
		{
			name: "explicit false is passed",
			args: map[string]interface{}{"id": "a1", "dry_run": false},
			want: []string{"--dry-run=false", "--yes", "--", "a1"},
		},
		{
			name: "split positional",
			args: map[string]interface{}{
				"id": "a1", "types": "decision, learning,,",
			},
			want: []string{"--yes", "--", "a1", "decision", "learning"},
		},
		{
			name: "blank optional string is absent",
			args: map[string]interface{}{"id": "a1", "note": "  "},
			want: []string{"--yes", "--", "a1"},
		},
		{
			name: "undeclared argument is ignored",
			args: map[string]interface{}{"id": "a1", "rm": "-rf"},
			want: []string{"--yes", "--", "a1"},
		},
		{
			name: "dash values cannot become flags",
			args: map[string]interface{}{
				"id": "--force", "note": "--all",
			},
			want: []string{"--note=--all", "--yes", "--", "--force"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, _, err := Argv(sample(), tc.args)
			if err != nil {
				t.Fatalf("Argv: %v", err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("argv = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestArgvRejects(t *testing.T) {
	tests := []struct {
		name string
		args map[string]interface{}
		want string
	}{
		{"missing required", map[string]interface{}{}, "id is required"},
		{
			"blank required",
			map[string]interface{}{"id": " "}, "id is required",
		},
		{
			"string given a number",
			map[string]interface{}{"id": float64(1)},
			"id must be of type string",
		},
		{
			"number given a string",
			map[string]interface{}{"id": "a", "last": "5"},
			"last must be of type integer",
		},
		{
			"number with a fraction",
			map[string]interface{}{"id": "a", "last": 1.5},
			"last must be of type integer",
		},
		{
			"boolean given a string",
			map[string]interface{}{"id": "a", "dry_run": "true"},
			"dry_run must be of type boolean",
		},
		{
			"negative number",
			map[string]interface{}{"id": "a", "last": float64(-1)},
			"last must not be negative",
		},
		{
			"number too large to be exact",
			map[string]interface{}{"id": "a", "last": 1e300},
			"last must be of type integer",
		},
		{
			"required split value with no items",
			map[string]interface{}{"id": "a", "kinds": " , "},
			"kinds is required",
		},
		{
			"value outside the enum",
			map[string]interface{}{"id": "a", "mode": "fast"},
			"mode must be one of: slow, safe",
		},
		{
			"string over its own cap",
			map[string]interface{}{"id": "a", "short": "12345"},
			"short exceeds maximum length (4 bytes)",
		},
		{
			"string over the default cap",
			map[string]interface{}{
				"id": strings.Repeat("x", cfg.MaxOptsFieldLen+1),
			},
			"id exceeds maximum length",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tool := sample()
			if _, usesKinds := tc.args["kinds"]; usesKinds {
				tool = strict()
			}
			_, _, err := Argv(tool, tc.args)
			if err == nil {
				t.Fatal("Argv accepted invalid arguments")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error = %q, want it to contain %q", err, tc.want)
			}
		})
	}
}

// echo builds a command exempt from the context gate that reports
// its arguments on stdout, a line on stderr, and what it could
// read from stdin.
func echo(runErr error) *cobra.Command {
	var note string
	c := &cobra.Command{
		Use:         "echo",
		Annotations: map[string]string{cli.AnnotationSkipInit: cli.AnnotationTrue},
		RunE: func(cmd *cobra.Command, args []string) error {
			cmd.Println("note=" + note + " args=" + strings.Join(args, ","))
			cmd.PrintErrln("warned")
			in, _ := io.ReadAll(cmd.InOrStdin())
			cmd.Println("stdin=" + string(in))
			tool, _ := cmd.Flags().GetString("tool")
			cmd.Println("tool=" + tool)
			return runErr
		},
	}
	c.Flags().StringVar(&note, "note", "", "")
	return c
}

func TestExecCapturesStdoutAndStderr(t *testing.T) {
	out, err := Exec(echo(nil), []string{"--note=hi", "--", "--x", "y"}, 0)
	if err != nil {
		t.Fatalf("Exec: %v", err)
	}
	for _, want := range []string{
		"note=hi args=--x,y", "warned", "stdin=\n", "tool=\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}
}

func TestExecReturnsCommandError(t *testing.T) {
	out, err := Exec(echo(errors.New("boom")), nil, 0)
	if err == nil || err.Error() != "boom" {
		t.Fatalf("error = %v, want boom", err)
	}
	if !strings.Contains(out, "warned") {
		t.Errorf("output before the error was dropped:\n%s", out)
	}
	if strings.Contains(out, "Usage:") {
		t.Errorf("usage text leaked into the output:\n%s", out)
	}
}

func TestExecRejectsUnknownFlag(t *testing.T) {
	_, err := Exec(echo(nil), []string{"--nope=1"}, 0)
	if err == nil || !strings.Contains(err.Error(), "unknown flag") {
		t.Fatalf("error = %v, want unknown flag", err)
	}
}

// A command that is not exempt must pass the same gate as on the
// CLI: no .context/ in the working directory, no run.
func TestExecAppliesContextGate(t *testing.T) {
	t.Chdir(t.TempDir())
	rc.Reset()
	t.Cleanup(rc.Reset)

	gated := echo(nil)
	gated.Annotations = nil
	out, err := Exec(gated, nil, 0)
	if err == nil {
		t.Fatalf("gated command ran without a context directory:\n%s", out)
	}
	if strings.Contains(out, "note=") {
		t.Errorf("command body ran despite the gate:\n%s", out)
	}
}

func TestCallRunsInProcess(t *testing.T) {
	tool := Tool{
		Name: "ctx_echo",
		Cmd:  func() *cobra.Command { return echo(nil) },
		Params: []Param{
			{Name: "id", Type: schema.String, Required: true},
			{Name: "note", Flag: "note", Type: schema.String},
		},
	}
	out, err := Call(&entity.MCPDeps{}, tool, map[string]interface{}{
		"id": "a1", "note": "n",
	})
	if err != nil {
		t.Fatalf("Call: %v", err)
	}
	if !strings.Contains(out, "note=n args=a1") {
		t.Errorf("unexpected output:\n%s", out)
	}
}

func TestCallValidatesBeforeRunning(t *testing.T) {
	ran := false
	tool := Tool{
		Name: "ctx_echo",
		Cmd: func() *cobra.Command {
			ran = true
			return echo(nil)
		},
		Params: []Param{{Name: "id", Type: schema.String, Required: true}},
	}
	if _, err := Call(&entity.MCPDeps{}, tool, nil); err == nil {
		t.Fatal("Call accepted a missing required argument")
	}
	if ran {
		t.Error("command was built despite invalid arguments")
	}
}

func TestCallFailureCarriesOutput(t *testing.T) {
	tool := Tool{
		Name: "ctx_echo",
		Cmd:  func() *cobra.Command { return echo(errors.New("boom")) },
	}
	_, err := Call(&entity.MCPDeps{}, tool, nil)
	if err == nil {
		t.Fatal("Call returned no error")
	}
	for _, want := range []string{"warned", "boom"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q missing %q", err, want)
		}
	}
}

func TestCallDetached(t *testing.T) {
	var spawned []string
	deps := &entity.MCPDeps{
		Spawn: func(args []string) (int, error) {
			spawned = args
			return 4242, nil
		},
	}
	tool := Tool{
		Name:     "ctx_dream_run",
		Detached: []string{"dream"},
		Cmd: func() *cobra.Command {
			t.Fatal("a detached tool must not build its command")
			return nil
		},
		Params: []Param{{Name: "force", Flag: "force", Type: schema.Boolean}},
	}
	out, err := Call(deps, tool, map[string]interface{}{"force": true})
	if err != nil {
		t.Fatalf("Call: %v", err)
	}
	if want := []string{"dream", "--force=true"}; !reflect.DeepEqual(spawned, want) {
		t.Errorf("spawned %q, want %q", spawned, want)
	}
	if !strings.Contains(out, "ctx dream") || !strings.Contains(out, "4242") {
		t.Errorf("notice does not name the command and pid:\n%s", out)
	}
	if len(tool.Detached) != 1 {
		t.Errorf("Call changed the declaration: %q", tool.Detached)
	}
}

func TestCallDetachedStartError(t *testing.T) {
	deps := &entity.MCPDeps{
		Spawn: func([]string) (int, error) {
			return 0, errors.New("no such binary")
		},
	}
	_, err := Call(deps, Tool{Detached: []string{"dream"}}, nil)
	if err == nil || !strings.Contains(err.Error(), "no such binary") {
		t.Fatalf("error = %v, want the start error", err)
	}
}

func TestDef(t *testing.T) {
	def := Def(sample())
	if def.Name != "ctx_sample" || def.InputSchema.Type != schema.Object {
		t.Fatalf("unexpected definition: %+v", def)
	}
	if got := def.InputSchema.Required; !reflect.DeepEqual(got, []string{"id"}) {
		t.Errorf("required = %q, want [id]", got)
	}
	if len(def.InputSchema.Properties) != len(sample().Params) {
		t.Errorf(
			"properties = %d, want %d",
			len(def.InputSchema.Properties), len(sample().Params),
		)
	}
	if def.InputSchema.Properties["last"].Type != schema.Integer {
		t.Errorf("last type = %q", def.InputSchema.Properties["last"].Type)
	}
	if def.Annotations == nil {
		t.Fatal("annotations are nil")
	}
}

// MCP reads an omitted destructiveHint as true, so a writing tool
// must always state it and a read-only tool must not carry one.
func TestDefAnnotations(t *testing.T) {
	writer := Def(Tool{Name: "w"})
	if hint := writer.Annotations.DestructiveHint; hint == nil || *hint {
		t.Errorf("non-destructive writer: destructiveHint = %v, want false", hint)
	}
	destroyer := Def(Tool{Name: "d", Destructive: true, Idempotent: true})
	if hint := destroyer.Annotations.DestructiveHint; hint == nil || !*hint {
		t.Errorf("destructive tool: destructiveHint = %v, want true", hint)
	}
	if !destroyer.Annotations.IdempotentHint {
		t.Error("idempotentHint was dropped")
	}
	reader := Def(Tool{Name: "r", ReadOnly: true})
	if !reader.Annotations.ReadOnlyHint ||
		reader.Annotations.DestructiveHint != nil {
		t.Errorf("read-only tool annotations = %+v", reader.Annotations)
	}
}

func TestArgvRules(t *testing.T) {
	tool := Tool{
		Params: []Param{
			{Name: "session", Type: schema.String},
			{Name: "all", Flag: "all", Type: schema.Boolean},
		},
		OneOf:     []string{"session", "all"},
		Conflicts: []string{"session", "all"},
	}
	if _, _, err := Argv(tool, nil); err == nil ||
		!strings.Contains(err.Error(), "one of these is required: session, all") {
		t.Errorf("neither given: %v", err)
	}
	_, _, err := Argv(tool, map[string]interface{}{"session": "s", "all": true})
	if err == nil ||
		!strings.Contains(err.Error(), "give only one of: session, all") {
		t.Errorf("both given: %v", err)
	}
	_, _, err = Argv(tool, map[string]interface{}{"all": true})
	if err != nil {
		t.Errorf("one given: %v", err)
	}
	// false is not a choice: it must not satisfy "one of".
	_, _, err = Argv(tool, map[string]interface{}{"all": false})
	if err == nil ||
		!strings.Contains(err.Error(), "one of these is required") {
		t.Errorf("all=false alone: %v", err)
	}
	// ...and it does not conflict with the other alternative.
	_, _, err = Argv(tool, map[string]interface{}{
		"session": "s", "all": false,
	})
	if err != nil {
		t.Errorf("session with all=false: %v", err)
	}
}

// A path argument marked InProject must not leave the project
// root, by "..", by an absolute path, or through a symlink.
func TestArgvConfinesProjectPaths(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	t.Chdir(root)
	if err := os.WriteFile(
		filepath.Join(root, "in.md"), []byte("x"), 0o644,
	); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "link")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	tool := Tool{Params: []Param{
		{Name: "file", Type: schema.String, InProject: true},
	}}
	cwd, _ := os.Getwd()
	for _, good := range []string{
		"in.md", "./in.md", "sub/new.md", "in.md:10-20",
		filepath.Join(cwd, "in.md"),
	} {
		if _, _, err := Argv(tool, map[string]interface{}{"file": good}); err != nil {
			t.Errorf("%q rejected: %v", good, err)
		}
	}
	for _, bad := range []string{
		"../x", "sub/../../x", filepath.Join(outside, "x"),
		"/etc/hosts", "link/secret.md",
	} {
		_, _, err := Argv(tool, map[string]interface{}{"file": bad})
		if err == nil ||
			!strings.Contains(err.Error(), "file must be a path inside the project") {
			t.Errorf("%q: got %v, want a confinement error", bad, err)
		}
	}
}

func TestArgvEscapesContent(t *testing.T) {
	tool := Tool{Params: []Param{
		{Name: "text", Type: schema.String, Content: true},
	}}
	got, _, err := Argv(tool, map[string]interface{}{
		"text": "- [ ] forged task",
	})
	if err != nil {
		t.Fatalf("Argv: %v", err)
	}
	if text := got[len(got)-1]; text == "- [ ] forged task" {
		t.Errorf("content was passed through unescaped: %q", text)
	}
}

// Staging writes a file, so it must happen only once the whole
// call is known to be valid, and the cleanup must undo it.
func TestArgvStagesLastAndCleansUp(t *testing.T) {
	var staged, removed []string
	stage := func(v string, args map[string]interface{}) (string, func(), error) {
		path := "/staged/" + args["id"].(string)
		staged = append(staged, path+":"+v)
		return path, func() { removed = append(removed, path) }, nil
	}
	tool := Tool{
		Params: []Param{
			{Name: "id", Type: schema.String, Required: true},
			{Name: "json_file", Flag: "json-file", Type: schema.String},
			{Name: "draft", Flag: "json-file", Type: schema.String, Stage: stage},
			{Name: "last", Flag: "last", Type: schema.Integer},
		},
		Conflicts: []string{"json_file", "draft"},
	}

	for name, args := range map[string]map[string]interface{}{
		"conflict":            {"id": "p", "draft": "{}", "json_file": "f"},
		"later argument bad":  {"id": "p", "draft": "{}", "last": "x"},
		"required one absent": {"draft": "{}"},
	} {
		if _, _, err := Argv(tool, args); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if len(staged) != 0 {
		t.Fatalf("a rejected call staged a file: %q", staged)
	}

	argv, cleanup, err := Argv(tool, map[string]interface{}{
		"id": "p1", "draft": "{}",
	})
	if err != nil {
		t.Fatalf("Argv: %v", err)
	}
	if want := []string{"--json-file=/staged/p1", "--", "p1"}; !reflect.DeepEqual(argv, want) {
		t.Errorf("argv = %q, want %q", argv, want)
	}
	if len(removed) != 0 {
		t.Error("the staged file was removed before the command ran")
	}
	cleanup()
	if !reflect.DeepEqual(removed, []string{"/staged/p1"}) {
		t.Errorf("cleanup removed %q", removed)
	}
}

func TestExecRecoversFromPanic(t *testing.T) {
	c := echo(nil)
	c.RunE = func(cmd *cobra.Command, _ []string) error {
		cmd.Println("before")
		panic("kaboom")
	}
	out, err := Exec(c, nil, 0)
	if err == nil || !strings.Contains(err.Error(), "kaboom") {
		t.Fatalf("error = %v, want the recovered panic", err)
	}
	if !strings.Contains(out, "before") {
		t.Errorf("output before the panic was dropped: %q", out)
	}
}

// The timeout cancels the command's context, which is what the
// hub commands run their network calls under.
func TestExecTimeoutCancelsContext(t *testing.T) {
	c := echo(nil)
	c.RunE = func(cmd *cobra.Command, _ []string) error {
		select {
		case <-cmd.Context().Done():
			return cmd.Context().Err()
		case <-time.After(30 * time.Second):
			return nil
		}
	}
	start := time.Now()
	_, err := Exec(c, nil, 20*time.Millisecond)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("error = %v, want a deadline error", err)
	}
	if time.Since(start) > 5*time.Second {
		t.Error("the timeout did not end the command")
	}
}
