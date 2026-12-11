//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package checkreminder_test

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/cli/system/cmd/checkreminder"
	coreProv "github.com/ActiveMemory/ctx/internal/cli/system/core/provenance"
	coreSession "github.com/ActiveMemory/ctx/internal/cli/system/core/session"
	cfgAgy "github.com/ActiveMemory/ctx/internal/config/agy"
	cfgCtx "github.com/ActiveMemory/ctx/internal/config/ctx"
	"github.com/ActiveMemory/ctx/internal/config/dir"
	cFlag "github.com/ActiveMemory/ctx/internal/config/flag"
	"github.com/ActiveMemory/ctx/internal/config/hook"
	"github.com/ActiveMemory/ctx/internal/entity"
	"github.com/ActiveMemory/ctx/internal/rc"
	writeSetup "github.com/ActiveMemory/ctx/internal/write/setup"
)

// TestRun_NoLeakInUninitializedProject reproduces the cross-IDE
// hook leak (specs/state-dir-no-mkdir-when-uninitialized.md) at
// the entry point that originally triggered it: check-reminder
// was called from Cursor's imported Claude hooks with CTX_DIR
// pointing at a non-ctx workspace, and the call chain
// (Preamble → nudge.Paused → PauseMarkerPath → state.Dir) leaked
// `.context/state/` (mode 0750) into the workspace.
//
// Acceptance: after running check-reminder against a directory
// that has CTX_DIR set but no ctx init, neither `.context/` nor
// `.context/state/` exists on disk. Hook exit must be non-error
// (hooks never fail the parent operation).
func TestRun_NoLeakInUninitializedProject(t *testing.T) {
	tempDir := t.TempDir()
	ctxDir := filepath.Join(tempDir, dir.Context) // not on disk
	stateDir := filepath.Join(ctxDir, dir.State)

	t.Chdir(tempDir)
	rc.Reset()
	t.Cleanup(rc.Reset)

	// Feed a minimal valid hook envelope on stdin via a pipe so
	// Run reads from a real *os.File (its signature is exact).
	r, w, pipeErr := os.Pipe()
	if pipeErr != nil {
		t.Fatalf("os.Pipe: %v", pipeErr)
	}
	go func() {
		defer func() { _ = w.Close() }()
		_, _ = io.Copy(w, bytes.NewReader([]byte(
			`{"session_id":"00000000-0000-0000-0000-000000000000"}`,
		)))
	}()
	t.Cleanup(func() { _ = r.Close() })

	cmd := &cobra.Command{}
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)

	if err := checkreminder.Run(cmd, r); err != nil {
		t.Fatalf("Run() error = %v, want nil (hooks must never fail)", err)
	}

	if _, statErr := os.Stat(ctxDir); !os.IsNotExist(statErr) {
		t.Errorf(".context/ leaked into uninitialized project: stat err = %v (want IsNotExist)", statErr)
	}
	if _, statErr := os.Stat(stateDir); !os.IsNotExist(statErr) {
		t.Errorf(".context/state/ leaked into uninitialized project: stat err = %v (want IsNotExist)", statErr)
	}
}

// runAgy runs check-reminder as Antigravity's PreInvocation hook,
// with workspace as the payload's workspace root, and returns its
// stdout.
func runAgy(
	t *testing.T, workspace, conversationID string, invocationNum int,
) string {
	t.Helper()
	payload, marshalErr := json.Marshal(entity.HookInput{
		ConversationID: conversationID,
		WorkspacePaths: []string{workspace},
		HookEventName:  cfgAgy.EventPreInvocation,
		InvocationNum:  invocationNum,
	})
	if marshalErr != nil {
		t.Fatalf("json.Marshal: %v", marshalErr)
	}
	r, w, pipeErr := os.Pipe()
	if pipeErr != nil {
		t.Fatalf("os.Pipe: %v", pipeErr)
	}
	go func() {
		defer func() { _ = w.Close() }()
		_, _ = w.Write(payload)
	}()
	defer func() { _ = r.Close() }()

	var out bytes.Buffer
	cmd := &cobra.Command{}
	cmd.Flags().String(cFlag.Caller, hook.ToolAgy, "")
	cmd.SetOut(&out)
	cmd.SetErr(io.Discard)

	if err := checkreminder.Run(cmd, r); err != nil {
		t.Fatalf("Run() error = %v, want nil", err)
	}
	writeSetup.AgyRespond(cmd, nil)
	return out.String()
}

// TestRun_AgyProvenanceWithoutReminders pins that under Antigravity
// the provenance line reaches the agent as its own injectSteps entry
// even when no reminder is due (here: a ctx project without
// reminders), on the first PreInvocation of a turn only.
func TestRun_AgyProvenanceWithoutReminders(t *testing.T) {
	tempDir := t.TempDir()
	ctxDir := filepath.Join(tempDir, dir.Context)
	if mkErr := os.MkdirAll(ctxDir, 0o750); mkErr != nil {
		t.Fatalf("MkdirAll(%s): %v", ctxDir, mkErr)
	}
	for _, f := range cfgCtx.FilesRequired {
		p := filepath.Join(ctxDir, f)
		if wErr := os.WriteFile(p, []byte("# "+f+"\n"), 0o600); wErr != nil {
			t.Fatalf("WriteFile(%s): %v", p, wErr)
		}
	}
	t.Chdir(tempDir)
	rc.Reset()
	t.Cleanup(rc.Reset)
	t.Cleanup(func() { coreSession.SetAgyMode(false, "", "", "") })

	conversationID := "agyconv-0000-0000"
	out := runAgy(t, tempDir, conversationID, 1)

	var resp struct {
		InjectSteps []struct {
			SystemMessage struct {
				SystemMessage string `json:"systemMessage"`
			} `json:"systemMessage"`
		} `json:"injectSteps"`
	}
	if err := json.Unmarshal([]byte(out), &resp); err != nil {
		t.Fatalf("output is not one JSON object: %v (%q)", err, out)
	}
	if len(resp.InjectSteps) != 1 {
		t.Fatalf("injectSteps = %d, want 1 provenance step; output %q",
			len(resp.InjectSteps), out)
	}
	got := resp.InjectSteps[0].SystemMessage.SystemMessage
	short := coreProv.ShortSessionID(conversationID)
	if !strings.Contains(got, short) {
		t.Errorf("step %q does not carry session %q", got, short)
	}

	if second := runAgy(t, tempDir, conversationID, 2); second != "" {
		t.Errorf("second call of the turn printed %q, want nothing", second)
	}
}

// TestRun_AgyUninitializedPrintsNothing pins that under Antigravity,
// whose plugin hooks run in every workspace, check-reminder prints
// nothing outside a ctx project, on any model call of the turn.
func TestRun_AgyUninitializedPrintsNothing(t *testing.T) {
	tempDir := t.TempDir()
	t.Chdir(tempDir)
	rc.Reset()
	t.Cleanup(rc.Reset)
	t.Cleanup(func() { coreSession.SetAgyMode(false, "", "", "") })

	for _, invocationNum := range []int{1, 2} {
		out := runAgy(t, tempDir, "agyconv-0000-0000", invocationNum)
		if out != "" {
			t.Errorf("invocationNum %d printed %q, want nothing",
				invocationNum, out)
		}
	}
}
