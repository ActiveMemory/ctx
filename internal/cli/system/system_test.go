//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package system_test

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/cli/parent"
	"github.com/ActiveMemory/ctx/internal/cli/system"
	coreSession "github.com/ActiveMemory/ctx/internal/cli/system/core/session"
	cfgAgy "github.com/ActiveMemory/ctx/internal/config/agy"
	cfgCtx "github.com/ActiveMemory/ctx/internal/config/ctx"
	"github.com/ActiveMemory/ctx/internal/config/dir"
	embedCmd "github.com/ActiveMemory/ctx/internal/config/embed/cmd"
	cFlag "github.com/ActiveMemory/ctx/internal/config/flag"
	"github.com/ActiveMemory/ctx/internal/config/hook"
	"github.com/ActiveMemory/ctx/internal/rc"
)

// newRoot wraps a command in a minimal parent so the wrapped group
// reports HasParent()==true — the condition under which cobra lets an
// unmatched subcommand reach the group's RunE (rather than raising
// "unknown command" as it does only for the root).
func newRoot(child *cobra.Command) (*cobra.Command, *bytes.Buffer) {
	root := &cobra.Command{Use: "ctx"}
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	root.AddCommand(child)
	return root, &out
}

func TestSystemUnknownSubcommandFailsLoud(t *testing.T) {
	root, out := newRoot(system.Cmd())
	root.SetArgs([]string{"system", "no-such-verb"})

	if err := root.Execute(); err == nil {
		t.Fatal("want non-nil error for an unknown `ctx system` subcommand")
	}
	got := out.String()
	if !strings.Contains(got, "no-such-verb") {
		t.Errorf("want a relay box naming the verb; got:\n%s", got)
	}
	// The whole point: no ~51-line Long-help dump on the unknown path.
	if strings.Contains(got, "Available Commands:") {
		t.Errorf("unknown subcommand must not dump help; got:\n%s", got)
	}
}

func TestSystemBareStillPrintsHelp(t *testing.T) {
	root, out := newRoot(system.Cmd())
	root.SetArgs([]string{"system"})

	if err := root.Execute(); err != nil {
		t.Fatalf("bare `ctx system`: want nil error (help), got %v", err)
	}
	if out.Len() == 0 {
		t.Error("bare `ctx system` should print help")
	}
}

// TestParentCmdScopeUnchanged documents that the unknown-subcommand
// relay is an explicit per-group opt-in (system, hook), not a default:
// the shared parent.Cmd still produces a group with no RunE, so groups
// that do not opt in keep cobra's default (help + exit 0) on an unknown
// subcommand. If someone moves the relay into parent.Cmd, this fails.
func TestParentCmdScopeUnchanged(t *testing.T) {
	if system.Cmd().RunE == nil {
		t.Fatal("system.Cmd() must set a RunE (the unknown-subcommand fix)")
	}

	grp := parent.Cmd(embedCmd.DescKeySystem, "grouplike",
		&cobra.Command{
			Use:  "real",
			RunE: func(*cobra.Command, []string) error { return nil },
		},
	)
	if grp.RunE != nil {
		t.Error("parent.Cmd must not set RunE; fix is scoped to system")
	}

	root, _ := newRoot(grp)
	root.SetArgs([]string{"grouplike", "bogus"})
	if err := root.Execute(); err != nil {
		t.Errorf(
			"a parent.Cmd group should exit 0 (help) on an unknown "+
				"subcommand, got %v", err,
		)
	}
}

// TestSystemCallerFlag checks that every `ctx system` subcommand
// accepts the hidden --caller flag the Antigravity hook manifest
// passes, and reads its value back.
func TestSystemCallerFlag(t *testing.T) {
	sys := system.Cmd()

	flag := sys.PersistentFlags().Lookup(cFlag.Caller)
	if flag == nil {
		t.Fatal("ctx system has no persistent --caller flag")
	}
	if !flag.Hidden {
		t.Error("--caller must be hidden")
	}
	for _, sub := range sys.Commands() {
		parseErr := sub.ParseFlags([]string{"--" + cFlag.Caller, hook.ToolAgy})
		if parseErr != nil {
			t.Errorf("%s: --caller rejected: %v", sub.Name(), parseErr)
			continue
		}
		got, getErr := sub.Flags().GetString(cFlag.Caller)
		if getErr != nil || got != hook.ToolAgy {
			t.Errorf("%s: --caller = %q, %v; want %q",
				sub.Name(), got, getErr, hook.ToolAgy)
		}
	}
}

// agyProject creates an initialized project, enters it, and restores
// the process state that Antigravity hook runs change. It returns the
// project's state directory.
func agyProject(t *testing.T) string {
	t.Helper()
	project := t.TempDir()
	stateDir := filepath.Join(project, dir.Context, dir.State)
	if mkErr := os.MkdirAll(stateDir, 0o750); mkErr != nil {
		t.Fatalf("MkdirAll: %v", mkErr)
	}
	for _, f := range cfgCtx.FilesRequired {
		p := filepath.Join(project, dir.Context, f)
		if wErr := os.WriteFile(p, []byte("# "+f+"\n"), 0o600); wErr != nil {
			t.Fatalf("WriteFile(%s): %v", p, wErr)
		}
	}
	t.Chdir(project)
	rc.Reset()
	t.Cleanup(rc.Reset)
	t.Cleanup(func() { coreSession.SetAgyMode(false, "", "", "") })
	realStdin := os.Stdin
	t.Cleanup(func() { os.Stdin = realStdin })
	return stateDir
}

// runAgyHook runs `ctx system <verb> --caller agy` through the real
// command tree with payload on stdin, as the Antigravity manifest
// does, and returns its stdout and error.
func runAgyHook(t *testing.T, verb, payload string) (string, error) {
	t.Helper()
	stdin := filepath.Join(t.TempDir(), "stdin.json")
	if wErr := os.WriteFile(stdin, []byte(payload), 0o600); wErr != nil {
		t.Fatalf("WriteFile: %v", wErr)
	}
	in, openErr := os.Open(stdin)
	if openErr != nil {
		t.Fatalf("Open: %v", openErr)
	}
	defer func() { _ = in.Close() }()
	os.Stdin = in
	root, out := newRoot(system.Cmd())
	root.SetErr(io.Discard)
	root.SetArgs([]string{"system", verb, "--" + cFlag.Caller, hook.ToolAgy})
	execErr := root.Execute()
	return out.String(), execErr
}

// TestSystemAgyRespondsAtExit checks the one response every `ctx
// system` run writes at exit under Antigravity: a PreToolUse hook
// prints nothing and its step waits in the pending queue, the next
// PostInvocation run writes it as one injectSteps object, and a failed
// run prints nothing and queues its steps.
func TestSystemAgyRespondsAtExit(t *testing.T) {
	agyProject(t)

	out, runErr := runAgyHook(t, hook.QAReminder, `{"conversationId":"c1",`+
		`"hookEventName":"PreToolUse","toolCall":{"name":"run_command",`+
		`"args":{"CommandLine":"git commit -m x"}}}`)
	if runErr != nil || out != "" {
		t.Fatalf("qa-reminder: stdout %q, err %v; want nothing", out, runErr)
	}

	out, runErr = runAgyHook(t, hook.Heartbeat,
		`{"conversationId":"c1","hookEventName":"PostInvocation"}`)
	if runErr != nil {
		t.Fatalf("heartbeat: %v", runErr)
	}
	if strings.Count(out, "\n") != 1 {
		t.Fatalf("heartbeat stdout %q is not one line", out)
	}
	var resp struct {
		InjectSteps []struct {
			SystemMessage struct {
				SystemMessage string `json:"systemMessage"`
			} `json:"systemMessage"`
		} `json:"injectSteps"`
	}
	if jsonErr := json.Unmarshal([]byte(out), &resp); jsonErr != nil {
		t.Fatalf("heartbeat stdout %q: %v", out, jsonErr)
	}
	if len(resp.InjectSteps) != 1 ||
		resp.InjectSteps[0].SystemMessage.SystemMessage == "" {
		t.Errorf("injectSteps = %+v, want the queued qa reminder", resp)
	}
	if left := coreSession.DrainPendingAgy(); len(left) != 0 {
		t.Errorf("queue after delivery = %q, want empty", left)
	}

	out, runErr = runAgyHook(t, "no-such-verb",
		`{"conversationId":"c1","hookEventName":"PreToolUse"}`)
	if runErr == nil || out != "" {
		t.Fatalf("unknown verb: stdout %q, err %v; want the error only",
			out, runErr)
	}
	queued := coreSession.DrainPendingAgy()
	if len(queued) != 1 || !strings.Contains(queued[0], "no-such-verb") {
		t.Errorf("queued = %q, want the relay box", queued)
	}
}

// TestAgyOncePerTurnHooksConsultTheGate runs each hook that acts once
// per Antigravity turn as the manifest does and checks that it hands
// its own name and the payload's invocationNum to the per-turn gate
// (TestAgyTurnStart pins the gate itself).
func TestAgyOncePerTurnHooksConsultTheGate(t *testing.T) {
	stateDir := agyProject(t)

	const sessionID = "turn-wiring"
	payload := `{"conversationId":"` + sessionID + `","invocationNum":2}`
	for _, check := range []string{
		hook.CheckContextSize, hook.CheckPersistence, hook.CheckResource,
		hook.CheckReminder, hook.Heartbeat,
	} {
		if _, execErr := runAgyHook(t, check, payload); execErr != nil {
			t.Fatalf("%s: %v", check, execErr)
		}
		marker := filepath.Join(
			stateDir, cfgAgy.PrefixTurnMarker+check+"-"+sessionID,
		)
		got, readErr := os.ReadFile(marker)
		if readErr != nil || string(got) != "2" {
			t.Errorf("%s: turn marker = %q, %v; want \"2\"",
				check, got, readErr)
		}
	}
}

// TestSystemFreeHandPostTurnRegistered pins the hook command that
// `ctx setup freehand --write` records in FreeHand's global
// config.json: renaming it would silently stop every existing
// install from importing sessions.
func TestSystemFreeHandPostTurnRegistered(t *testing.T) {
	sys := system.Cmd()
	found, _, err := sys.Find([]string{"freehand-post-turn"})
	if err != nil || found.Name() != "freehand-post-turn" {
		t.Fatalf("ctx system freehand-post-turn not registered: %v", err)
	}
	if !found.Hidden {
		t.Error("ctx system freehand-post-turn must be hidden")
	}
	for _, c := range sys.Commands() {
		if c.Name() == "post-turn" {
			t.Error("old name ctx system post-turn is still registered")
		}
	}
}
