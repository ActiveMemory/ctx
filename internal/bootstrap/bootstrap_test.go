//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package bootstrap

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ActiveMemory/ctx/internal/cli/resolve"
	"github.com/ActiveMemory/ctx/internal/config/cli"
	"github.com/ActiveMemory/ctx/internal/config/ctx"
	"github.com/ActiveMemory/ctx/internal/config/dir"
	"github.com/ActiveMemory/ctx/internal/config/flag"
	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/rc"
)

// discardWriter silences command output in tests.
type discardWriter struct{}

func (discardWriter) Write(p []byte) (int, error) { return len(p), nil }

func TestRootCmd(t *testing.T) {
	cmd := RootCmd()

	if cmd == nil {
		t.Fatal("RootCmd() returned nil")
	}

	if cmd.Use != "ctx" {
		t.Errorf("RootCmd().Use = %q, want %q", cmd.Use, "ctx")
	}

	if cmd.Short == "" {
		t.Error("RootCmd().Short is empty")
	}

	if cmd.Long == "" {
		t.Error("RootCmd().Long is empty")
	}
}

// TestRoot_NoContextDirFlag is the regression guard for the
// removed --context-dir flag (spec:
// specs/single-source-context-anchor.md). Cobra must reject
// the flag with its standard "unknown flag" error.
func TestRoot_NoContextDirFlag(t *testing.T) {
	cmd := RootCmd()
	cmd.SetOut(&discardWriter{})
	cmd.SetErr(&discardWriter{})
	cmd.SetArgs([]string{"--context-dir=/tmp", "status"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected error for removed --context-dir flag")
	}
	if !strings.Contains(err.Error(), "unknown flag") {
		t.Errorf("error = %q, want cobra unknown-flag error", err.Error())
	}
}

func TestInitialize(t *testing.T) {
	root := RootCmd()
	cmd := Initialize(root)

	if cmd == nil {
		t.Fatal("Initialize() returned nil")
	}

	// Verify all expected subcommands are registered
	expectedCommands := []string{
		"init",
		"status",
		"load",
		"agent",
		"drift",
		"sync",
		"compact",
		"decision",
		"watch",
		"setup",
		"learning",
		"task",
		"convention",
		"index",
		"loop",
		"journal",
		"serve",
		"guide",
	}

	commands := make(map[string]bool)
	for _, c := range cmd.Commands() {
		commands[c.Use] = true
		// Handle commands with args in Use (e.g., "serve [directory]")
		for _, exp := range expectedCommands {
			if c.Name() == exp {
				commands[exp] = true
			}
		}
	}

	for _, exp := range expectedCommands {
		if !commands[exp] {
			t.Errorf("missing subcommand: %s", exp)
		}
	}
}

// TestReindexCommandRemoved guards the index-projection migration: the stored
// DECISIONS/LEARNINGS index is gone, so no `reindex` command (top-level or
// under decision/learning) may be reintroduced. The computed `ctx index`
// replaces it. The `kb` subtree is exempt — KB keeps its own indexing
// machinery (spec Non-Goal), so its `kb reindex` is out of scope.
func TestReindexCommandRemoved(t *testing.T) {
	root := Initialize(RootCmd())

	var walk func(c *cobra.Command)
	walk = func(c *cobra.Command) {
		for _, sub := range c.Commands() {
			if sub.Name() == "kb" {
				continue // KB indexing is intentionally untouched
			}
			if sub.Name() == "reindex" {
				t.Errorf("reindex command must not exist; found under %q", c.Name())
			}
			walk(sub)
		}
	}
	walk(root)
}

func TestRootCmdVersion(t *testing.T) {
	cmd := RootCmd()

	if cmd.Version == "" {
		t.Error("RootCmd().Version is empty")
	}
}

// TestRootCmdPersistentPreRun_CtxDirEnv: CTX_DIR env declares the
// context directory; non-init annotated dummy bypasses the
// initialized check.
func TestRootCmdPersistentPreRun_CtxDirEnv(t *testing.T) {
	tmp := t.TempDir()
	ctxDir := filepath.Join(tmp, dir.Context)
	if err := os.MkdirAll(ctxDir, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Chdir(tmp)
	rc.Reset()
	t.Cleanup(rc.Reset)

	cmd := RootCmd()

	dummy := &cobra.Command{
		Use:         "dummy",
		Annotations: map[string]string{cli.AnnotationSkipInit: "true"},
		Run:         func(cmd *cobra.Command, args []string) {},
	}
	cmd.AddCommand(dummy)
	cmd.SetArgs([]string{"dummy"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("Execute() error: %v", err)
	}

	got, ctxErr := rc.ContextDir()
	if ctxErr != nil {
		t.Fatalf("ContextDir: %v", ctxErr)
	}
	gotResolved, _ := filepath.EvalSymlinks(got)
	wantResolved, _ := filepath.EvalSymlinks(ctxDir)
	if gotResolved != wantResolved {
		t.Errorf("ContextDir() = %q, want %q", gotResolved, wantResolved)
	}
}

func TestRootCmdPersistentPreRun_DefaultFlags(t *testing.T) {
	// Test PersistentPreRun with default flags.
	// The dummy command carries AnnotationSkipInit, so PersistentPreRunE
	// skips the context-dir declaration gate and returns immediately.
	cmd := RootCmd()

	dummy := &cobra.Command{
		Use:         "dummy",
		Annotations: map[string]string{cli.AnnotationSkipInit: "true"},
		Run:         func(cmd *cobra.Command, args []string) {},
	}
	cmd.AddCommand(dummy)
	cmd.SetArgs([]string{"dummy"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("Execute() error: %v", err)
	}
}

func TestInitializeReturnsSameCommand(t *testing.T) {
	root := RootCmd()
	result := Initialize(root)
	if result != root {
		t.Error("Initialize() should return the same command pointer")
	}
}

func TestInitializeSubcommandCount(t *testing.T) {
	root := RootCmd()
	Initialize(root)

	// There should be at least 19 subcommands registered
	count := len(root.Commands())
	if count < 19 {
		t.Errorf("Initialize() registered %d subcommands, want at least 19", count)
	}
}

func TestInitGuard_BlocksUninitializedCommand(t *testing.T) {
	tmp := t.TempDir()
	ctxDir := filepath.Join(tmp, dir.Context)
	if err := os.MkdirAll(ctxDir, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Chdir(tmp)
	rc.Reset()
	t.Cleanup(rc.Reset)

	cmd := RootCmd()
	dummy := &cobra.Command{
		Use: "dummy",
		Run: func(cmd *cobra.Command, args []string) {},
	}
	cmd.AddCommand(dummy)
	cmd.SetArgs([]string{"dummy"})

	execErr := cmd.Execute()
	if execErr == nil {
		t.Fatal("expected error for uninitialized context directory")
	}
	want := `ctx: not initialized - run "ctx init" first`
	if got := execErr.Error(); got != want {
		t.Errorf("unexpected error: %s", got)
	}
}

func TestInitGuard_AllowsAnnotatedCommand(t *testing.T) {
	tmp := t.TempDir() // empty - not initialized
	ctxDir := filepath.Join(tmp, dir.Context)
	if err := os.MkdirAll(ctxDir, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Chdir(tmp)
	rc.Reset()
	t.Cleanup(rc.Reset)

	cmd := RootCmd()
	dummy := &cobra.Command{
		Use:         "dummy",
		Annotations: map[string]string{cli.AnnotationSkipInit: "true"},
		Run:         func(cmd *cobra.Command, args []string) {},
	}
	cmd.AddCommand(dummy)
	cmd.SetArgs([]string{"dummy"})

	if execErr := cmd.Execute(); execErr != nil {
		t.Fatalf("annotated command should succeed: %v", execErr)
	}
}

func TestInitGuard_AllowsHiddenCommand(t *testing.T) {
	tmp := t.TempDir() // empty - not initialized
	ctxDir := filepath.Join(tmp, dir.Context)
	if err := os.MkdirAll(ctxDir, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Chdir(tmp)
	rc.Reset()
	t.Cleanup(rc.Reset)

	cmd := RootCmd()
	dummy := &cobra.Command{
		Use:    "dummy",
		Hidden: true,
		Run:    func(cmd *cobra.Command, args []string) {},
	}
	cmd.AddCommand(dummy)
	cmd.SetArgs([]string{"dummy"})

	if execErr := cmd.Execute(); execErr != nil {
		t.Fatalf("hidden command should succeed: %v", execErr)
	}
}

// TestHiddenCommandErrorSkipsUsage keeps hook stdout machine-readable:
// cobra prints the usage text on stdout, so a hidden (hook) command's
// RunE error must not append it. A flag-parse error happens before
// the init guard runs and keeps the usage.
func TestHiddenCommandErrorSkipsUsage(t *testing.T) {
	run := func(args ...string) string {
		t.Helper()
		cmd := RootCmd()
		cmd.AddCommand(&cobra.Command{
			Use:    "dummy",
			Hidden: true,
			RunE: func(*cobra.Command, []string) error {
				return errors.New("hook failed")
			},
		})
		var out bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetErr(&out)
		cmd.SetArgs(args)
		if execErr := cmd.Execute(); execErr == nil {
			t.Fatalf("%v: want an error", args)
		}
		return out.String()
	}
	if out := run("dummy"); strings.Contains(out, "Usage:") {
		t.Errorf("RunE error printed the usage text:\n%s", out)
	}
	if out := run("dummy", "--nope"); !strings.Contains(out, "Usage:") {
		t.Errorf("flag-parse error lost the usage text:\n%s", out)
	}
}

func TestInitGuard_AllowsGroupingCommand(t *testing.T) {
	cmd := RootCmd()
	// Grouping command: no Run or RunE - just shows help.
	group := &cobra.Command{
		Use:   "group",
		Short: "A grouping command",
	}
	cmd.AddCommand(group)
	cmd.SetArgs([]string{"group"})

	if execErr := cmd.Execute(); execErr != nil {
		t.Fatalf("grouping command should succeed: %v", execErr)
	}
}

func TestInitGuard_AllowsCompletionSubcommand(t *testing.T) {
	tmp := t.TempDir() // empty - not initialized
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if chdirErr := os.Chdir(tmp); chdirErr != nil {
		t.Fatal(chdirErr)
	}
	t.Cleanup(func() { _ = os.Chdir(origDir) })

	rc.Reset()
	t.Cleanup(func() { rc.Reset() })

	cmd := RootCmd()
	Initialize(cmd)

	// "completion bash" is added by cobra during Execute; simulate by
	// running the full command.
	cmd.SetArgs([]string{"completion", "bash"})
	cmd.SetOut(&discardWriter{})
	cmd.SetErr(&discardWriter{})

	if execErr := cmd.Execute(); execErr != nil {
		t.Fatalf("completion bash should succeed without init: %v", execErr)
	}
}

func TestInitGuard_AllowsInitializedCommand(t *testing.T) {
	tmp := t.TempDir()
	ctxDir := filepath.Join(tmp, dir.Context)
	if mkErr := os.MkdirAll(ctxDir, 0o700); mkErr != nil {
		t.Fatal(mkErr)
	}
	// Phase RG: the root PersistentPreRunE requires a .git/
	// directory under the project root. Without it, every
	// subcommand short-circuits with "git working tree
	// required". Create an empty .git/ marker to satisfy the
	// precondition (no real repo needed for this guard).
	gitDir := filepath.Join(tmp, ".git")
	if mkGitErr := os.MkdirAll(gitDir, 0o700); mkGitErr != nil {
		t.Fatal(mkGitErr)
	}

	// Create required context files so Initialized() returns true.
	for _, f := range ctx.FilesRequired {
		path := filepath.Join(ctxDir, f)
		content := []byte("# " + f + "\n")
		if writeErr := os.WriteFile(path, content, 0o600); writeErr != nil {
			t.Fatalf("setup: %v", writeErr)
		}
	}

	t.Chdir(tmp)
	rc.Reset()
	t.Cleanup(rc.Reset)

	cmd := RootCmd()
	dummy := &cobra.Command{
		Use: "dummy",
		Run: func(cmd *cobra.Command, args []string) {},
	}
	cmd.AddCommand(dummy)
	cmd.SetArgs([]string{"dummy"})

	if execErr := cmd.Execute(); execErr != nil {
		t.Fatalf("initialized command should succeed: %v", execErr)
	}
}

// TestHookUnknownVerbReachesRelayWithoutContext is the regression guard
// for the AnnotationSkipInit on the `ctx hook` group. The group now has
// a RunE (the unknown-subcommand relay), which would otherwise make
// RootCmd's PersistentPreRunE demand an initialized context + git tree.
// In an uninitialized cwd, an unknown `ctx hook` verb must surface the
// unknown-subcommand error (naming the verb), not the not-initialized
// gate. Spec: specs/unknown-subcommand-relay-generalization.md.
func TestHookUnknownVerbReachesRelayWithoutContext(t *testing.T) {
	t.Chdir(t.TempDir()) // empty cwd: no .context, no .git
	rc.Reset()
	t.Cleanup(rc.Reset)

	cmd := RootCmd()
	Initialize(cmd)
	cmd.SetOut(&discardWriter{})
	cmd.SetErr(&discardWriter{})
	cmd.SetArgs([]string{"hook", "no-such-verb"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("want non-nil error for an unknown `ctx hook` verb")
	}
	if !strings.Contains(err.Error(), "no-such-verb") {
		t.Errorf("want the unknown-subcommand error naming the verb, got: %v", err)
	}
	if strings.Contains(err.Error(), "not initialized") {
		t.Errorf("the init gate must not fire for the hook group; got: %v", err)
	}
}

// TestHookBareReachesHelpWithoutContext confirms a bare `ctx hook`
// still prints help and exits 0 in an uninitialized cwd (the friendly
// behavior the AnnotationSkipInit preserves).
func TestHookBareReachesHelpWithoutContext(t *testing.T) {
	t.Chdir(t.TempDir())
	rc.Reset()
	t.Cleanup(rc.Reset)

	cmd := RootCmd()
	Initialize(cmd)
	cmd.SetOut(&discardWriter{})
	cmd.SetErr(&discardWriter{})
	cmd.SetArgs([]string{"hook"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("bare `ctx hook` without context: want nil error, got %v", err)
	}
}

func TestRootCmdToolFlag(t *testing.T) {
	cmd := RootCmd()

	f := cmd.PersistentFlags().Lookup(flag.Tool)
	if f == nil {
		t.Fatal("--tool flag not found")
	}
	if f.DefValue != "" {
		t.Errorf("--tool default = %q, want empty", f.DefValue)
	}
}

func TestResolveTool_FlagOverridesRC(t *testing.T) {
	rc.Reset()
	t.Cleanup(func() { rc.Reset() })

	cmd := RootCmd()
	dummy := &cobra.Command{
		Use:         "dummy",
		Annotations: map[string]string{cli.AnnotationSkipInit: "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			tool, err := resolve.Tool(cmd)
			if err != nil {
				return err
			}
			if tool != "cursor" {
				t.Errorf("resolve.Tool() = %q, want %q", tool, "cursor")
			}
			return nil
		},
	}
	cmd.AddCommand(dummy)
	cmd.SetArgs([]string{"--tool", "cursor", "dummy"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute() error: %v", err)
	}
}

func TestResolveTool_FallsBackToRC(t *testing.T) {
	// When --tool is not set, ResolveTool falls back to rc.Tool().
	// With a fresh rc (no .ctxrc), rc.Tool() returns "" so this
	// should return an error. We test the fallback path indirectly.
	rc.Reset()
	t.Cleanup(func() { rc.Reset() })

	cmd := RootCmd()
	dummy := &cobra.Command{
		Use:         "dummy",
		Annotations: map[string]string{cli.AnnotationSkipInit: "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			_, err := resolve.Tool(cmd)
			if err == nil {
				t.Error("resolve.Tool() should return error when no tool is set")
			}
			return nil // swallow error so Execute succeeds
		},
	}
	cmd.AddCommand(dummy)
	cmd.SetArgs([]string{"dummy"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute() error: %v", err)
	}
}

func TestResolveTool_ErrorMessage(t *testing.T) {
	rc.Reset()
	t.Cleanup(func() { rc.Reset() })

	cmd := RootCmd()
	dummy := &cobra.Command{
		Use:         "dummy",
		Annotations: map[string]string{cli.AnnotationSkipInit: "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			_, err := resolve.Tool(cmd)
			if err == nil {
				t.Fatal("expected error")
			}
			want := "no tool specified: use --tool <tool> or set the tool field in .ctxrc"
			if err.Error() != want {
				t.Errorf("error = %q, want %q", err.Error(), want)
			}
			return nil
		},
	}
	cmd.AddCommand(dummy)
	cmd.SetArgs([]string{"dummy"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute() error: %v", err)
	}
}
