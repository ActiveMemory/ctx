//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package unknown

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	coreSession "github.com/ActiveMemory/ctx/internal/cli/system/core/session"
	"github.com/ActiveMemory/ctx/internal/config/agy"
	cfgCtx "github.com/ActiveMemory/ctx/internal/config/ctx"
	"github.com/ActiveMemory/ctx/internal/config/dir"
	cFlag "github.com/ActiveMemory/ctx/internal/config/flag"
	"github.com/ActiveMemory/ctx/internal/config/hook"
	"github.com/ActiveMemory/ctx/internal/entity"
	"github.com/ActiveMemory/ctx/internal/testutil/testctx"
	writeSetup "github.com/ActiveMemory/ctx/internal/write/setup"
)

// stubRelay swaps the package relay seam for the duration of a test
// and returns a restore func.
func stubRelay(
	fn func(string, string, *entity.TemplateRef) error,
) func() {
	prev := relay
	relay = fn
	return func() { relay = prev }
}

// tempStdin writes content to a temp file and rewinds it, yielding an
// *os.File usable as injected stdin. Empty content models a stream
// with no hook JSON (session resolves to IDUnknown).
func tempStdin(t *testing.T, content string) *os.File {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "stdin-*.json")
	if err != nil {
		t.Fatalf("create temp stdin: %v", err)
	}
	t.Cleanup(func() { _ = f.Close() })
	if content != "" {
		if _, err := f.WriteString(content); err != nil {
			t.Fatalf("write temp stdin: %v", err)
		}
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		t.Fatalf("rewind temp stdin: %v", err)
	}
	return f
}

func TestHandleSystemUnknownEmitsBoxSilencesUsageAndErrors(t *testing.T) {
	t.Setenv(hook.EnvOpenCodeSessionID, "")
	cmd := &cobra.Command{Use: "system"}
	var out bytes.Buffer
	cmd.SetOut(&out)

	called := false
	defer stubRelay(func(string, string, *entity.TemplateRef) error {
		called = true
		return nil
	})()

	// Empty stdin → no session → relay leg must be skipped.
	err := handle(
		cmd, []string{"check-anchor-drift"},
		tempStdin(t, ""), SystemConfig,
	)
	if err == nil {
		t.Fatal("want non-nil error for an unknown subcommand")
	}
	if !strings.Contains(err.Error(), "check-anchor-drift") {
		t.Errorf("error should name the verb; got %v", err)
	}

	got := out.String()
	for _, want := range []string{
		"check-anchor-drift", "version skew", "VERBATIM",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("relay box missing %q\n---\n%s", want, got)
		}
	}
	if !cmd.SilenceUsage {
		t.Error("want SilenceUsage=true so cobra does not re-dump help")
	}
	if called {
		t.Error("relay must be skipped when stdin carries no session")
	}
}

func TestHandleSystemUnknownFiresRelayWithSession(t *testing.T) {
	cmd := &cobra.Command{Use: "system"}
	cmd.SetOut(&bytes.Buffer{})

	var gotMsg, gotSID string
	var gotRef *entity.TemplateRef
	defer stubRelay(
		func(msg, sid string, ref *entity.TemplateRef) error {
			gotMsg, gotSID, gotRef = msg, sid, ref
			return nil
		},
	)()

	err := handle(
		cmd, []string{"check-anchor-drift"},
		tempStdin(t, `{"session_id":"sess-9"}`), SystemConfig,
	)
	if err == nil {
		t.Fatal("want non-nil error")
	}
	if gotSID != "sess-9" {
		t.Errorf("relay session = %q, want sess-9", gotSID)
	}
	if !strings.Contains(gotMsg, "check-anchor-drift") {
		t.Errorf("relay msg %q should name the verb", gotMsg)
	}
	if gotRef == nil ||
		gotRef.Variant != hook.VariantUnknownSubcommand ||
		gotRef.Hook != hook.System {
		t.Errorf("relay ref = %+v, want hook=%q variant=%q",
			gotRef, hook.System, hook.VariantUnknownSubcommand)
	}
}

func TestHandleRelayFailureDoesNotMaskError(t *testing.T) {
	cmd := &cobra.Command{Use: "system"}
	cmd.SetOut(&bytes.Buffer{})
	defer stubRelay(func(string, string, *entity.TemplateRef) error {
		return errors.New("relay boom")
	})()

	err := handle(cmd, []string{"x"}, tempStdin(t, `{"session_id":"s"}`), SystemConfig)
	if err == nil || !strings.Contains(err.Error(), "x") {
		t.Fatalf("want unknown-subcommand error naming x, got %v", err)
	}
}

func TestHandleBareReturnsNilNoRelay(t *testing.T) {
	cmd := &cobra.Command{Use: "hook"}
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetErr(&bytes.Buffer{})

	called := false
	defer stubRelay(func(string, string, *entity.TemplateRef) error {
		called = true
		return nil
	})()

	// Bare group invocation (no leftover args) prints help and exits 0;
	// the help-output itself is covered by integration tests against the
	// real command. Here: no error, no relay, no SilenceUsage flip.
	if err := handle(cmd, nil, tempStdin(t, `{"session_id":"s"}`), HookConfig); err != nil {
		t.Fatalf("bare group: want nil error, got %v", err)
	}
	if called {
		t.Error("bare group must not fire the relay")
	}
	if cmd.SilenceUsage {
		t.Error("bare group must not set SilenceUsage")
	}
}

func TestHandleHookUnknownEmitsHookCopy(t *testing.T) {
	cmd := &cobra.Command{Use: "hook"}
	var out bytes.Buffer
	cmd.SetOut(&out)

	defer stubRelay(func(string, string, *entity.TemplateRef) error {
		return nil
	})()

	err := handle(cmd, []string{"notifyy"}, tempStdin(t, ""), HookConfig)
	if err == nil || !strings.Contains(err.Error(), "notifyy") {
		t.Fatalf("want unknown-subcommand error naming notifyy, got %v", err)
	}

	got := out.String()
	for _, want := range []string{
		"notifyy", "Unknown Hook Subcommand", "CLI drift", "VERBATIM",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("hook relay box missing %q\n---\n%s", want, got)
		}
	}
	if !cmd.SilenceUsage {
		t.Error("want SilenceUsage=true")
	}
}

func TestHandleHookUnknownRelayRefUsesHookLabel(t *testing.T) {
	cmd := &cobra.Command{Use: "hook"}
	cmd.SetOut(&bytes.Buffer{})

	var gotRef *entity.TemplateRef
	defer stubRelay(
		func(_, _ string, ref *entity.TemplateRef) error {
			gotRef = ref
			return nil
		},
	)()

	if err := handle(
		cmd, []string{"pausse"},
		tempStdin(t, `{"session_id":"sess-7"}`), HookConfig,
	); err == nil {
		t.Fatal("want non-nil error")
	}
	if gotRef == nil ||
		gotRef.Hook != hook.Hook ||
		gotRef.Variant != hook.VariantUnknownSubcommand {
		t.Errorf("relay ref = %+v, want hook=%q variant=%q",
			gotRef, hook.Hook, hook.VariantUnknownSubcommand)
	}
}

// TestHandleSystemUnknownIgnoresHostSessionEnv keeps the relay on
// the stdin envelope only: a manual typo inside OpenCode 2 or
// Antigravity, whose shells export a session ID, records no relay.
func TestHandleSystemUnknownIgnoresHostSessionEnv(t *testing.T) {
	t.Setenv(hook.EnvOpenCodeSessionID, "ses_dd0794edaffedYFgsfK5SUu1nO")
	t.Setenv(agy.EnvConversationID, "3f2b8c1e-9d4a-4c7b-8e21-0a1b2c3d4e5f")
	cmd := &cobra.Command{Use: "system"}
	cmd.SetOut(&bytes.Buffer{})

	called := false
	defer stubRelay(func(string, string, *entity.TemplateRef) error {
		called = true
		return nil
	})()

	err := handle(
		cmd, []string{"check-anchor-drift"},
		tempStdin(t, ""), SystemConfig,
	)
	if err == nil {
		t.Fatal("want non-nil error for an unknown subcommand")
	}
	if called {
		t.Error("relay must be skipped when stdin carries no session")
	}
}

// agyStdinCmd returns a `system` group command that names
// Antigravity as its hook runner, writing stdout to out.
func agyStdinCmd(out *bytes.Buffer) *cobra.Command {
	cmd := &cobra.Command{Use: "system"}
	cmd.Flags().String(cFlag.Caller, hook.ToolAgy, "")
	cmd.SetOut(out)
	return cmd
}

// TestHandleSystemUnknownAgyQueuesBoxPrintsNothing checks the
// Antigravity split: the hook event may be PreToolUse, where any JSON
// object is a decision (`{}` denies the call), so the failed run hands
// the box back for the pending queue, stdout stays empty, and the
// relay still records the conversation.
func TestHandleSystemUnknownAgyQueuesBoxPrintsNothing(t *testing.T) {
	ws := t.TempDir()
	ctxDir := filepath.Join(ws, dir.Context)
	if mkErr := os.MkdirAll(ctxDir, 0o750); mkErr != nil {
		t.Fatal(mkErr)
	}
	for _, f := range cfgCtx.FilesRequired {
		p := filepath.Join(ctxDir, f)
		if wErr := os.WriteFile(p, []byte("# "+f+"\n"), 0o600); wErr != nil {
			t.Fatal(wErr)
		}
	}
	testctx.Declare(t, ws)
	t.Cleanup(func() { coreSession.SetAgyMode(false, "", "", "") })

	var gotSID string
	defer stubRelay(func(_, sid string, _ *entity.TemplateRef) error {
		gotSID = sid
		return nil
	})()

	var out bytes.Buffer
	payload, marshalErr := json.Marshal(map[string]any{
		"conversationId": "conv-1",
		"hookEventName":  agy.EventPreToolUse,
		"workspacePaths": []string{ws},
	})
	if marshalErr != nil {
		t.Fatal(marshalErr)
	}
	cmd := agyStdinCmd(&out)
	err := handle(
		cmd, []string{"check-anchor-drift"},
		tempStdin(t, string(payload)), SystemConfig,
	)
	if err == nil || !strings.Contains(err.Error(), "check-anchor-drift") {
		t.Fatalf("want unknown-subcommand error naming the verb, got %v", err)
	}
	queued := writeSetup.AgyRespond(cmd, err)
	if out.Len() != 0 {
		t.Errorf("stdout = %q, want nothing", out.String())
	}
	if gotSID != "conv-1" {
		t.Errorf("relay session = %q, want conv-1", gotSID)
	}
	if len(queued) != 1 || !strings.Contains(queued[0], "check-anchor-drift") {
		t.Errorf("queued = %q, want one box naming the verb", queued)
	}
}

// TestHandleSystemUnknownAgyNoSessionSkipsRelay keeps the no-session
// rule under --caller agy: a terminal, blank stdin or an envelope
// without a conversation ID records no relay. A terminal never enters
// Antigravity mode, so the person who typed the command sees the
// box; piped input prints nothing.
func TestHandleSystemUnknownAgyNoSessionSkipsRelay(t *testing.T) {
	terminal := func(t *testing.T) *os.File {
		t.Helper()
		// The null device is a character device on every OS, which
		// is what ReadInput checks to detect a terminal.
		f, openErr := os.Open(os.DevNull)
		if openErr != nil {
			t.Fatal(openErr)
		}
		t.Cleanup(func() { _ = f.Close() })
		return f
	}
	piped := func(content string) func(t *testing.T) *os.File {
		return func(t *testing.T) *os.File { return tempStdin(t, content) }
	}
	cases := []struct {
		name    string
		stdin   func(t *testing.T) *os.File
		wantBox bool
	}{
		{"terminal", terminal, true},
		{"blank stdin", piped(""), false},
		{"no conversation id", piped("{}"), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testctx.Declare(t, t.TempDir())
			t.Cleanup(func() { coreSession.SetAgyMode(false, "", "", "") })
			called := false
			defer stubRelay(func(string, string, *entity.TemplateRef) error {
				called = true
				return nil
			})()

			var out bytes.Buffer
			err := handle(
				agyStdinCmd(&out), []string{"x"}, tc.stdin(t), SystemConfig,
			)
			if err == nil {
				t.Fatal("want non-nil error for an unknown subcommand")
			}
			if called {
				t.Error("relay must be skipped when stdin carries no session")
			}
			if gotBox := out.Len() != 0; gotBox != tc.wantBox {
				t.Errorf("stdout = %q, want box printed: %v",
					out.String(), tc.wantBox)
			}
		})
	}
}
