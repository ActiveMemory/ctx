//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package heartbeat

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/cli/system/core/counter"
	coreSession "github.com/ActiveMemory/ctx/internal/cli/system/core/session"
	"github.com/ActiveMemory/ctx/internal/cli/system/core/state"
	cfgCtx "github.com/ActiveMemory/ctx/internal/config/ctx"
	"github.com/ActiveMemory/ctx/internal/config/dir"
	cFlag "github.com/ActiveMemory/ctx/internal/config/flag"
	"github.com/ActiveMemory/ctx/internal/config/heartbeat"
	"github.com/ActiveMemory/ctx/internal/config/hook"
	"github.com/ActiveMemory/ctx/internal/rc"
	writeSetup "github.com/ActiveMemory/ctx/internal/write/setup"
)

func writeInitializedProject(t *testing.T, tempDir string) string {
	t.Helper()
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
	return ctxDir
}

func writeTempFile(t *testing.T, content string) *os.File {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "hook-stdin-*.json")
	if err != nil {
		t.Fatalf("CreateTemp: %v", err)
	}
	if _, err := f.WriteString(content); err != nil {
		t.Fatalf("WriteString: %v", err)
	}
	if _, err := f.Seek(0, 0); err != nil {
		t.Fatalf("Seek: %v", err)
	}
	return f
}

func TestRun_AgyHeartbeatDrainsPending(t *testing.T) {
	origWd, _ := os.Getwd()
	defer func() {
		_ = os.Chdir(origWd)
		rc.Reset()
		coreSession.SetAgyMode(false, "", "", "")
	}()

	workspaceDir := t.TempDir()
	writeInitializedProject(t, workspaceDir)

	stdinJSON := `{
		"conversationId": "sess-hb-drain",
		"hookEventName": "PostInvocation",
		"workspacePaths": ["` + filepath.ToSlash(workspaceDir) + `"]
	}`
	stdinFile := writeTempFile(t, stdinJSON)
	defer func() { _ = stdinFile.Close() }()

	// Pretend a previous PreToolUse/PostToolUse queued a pending nudge
	_ = os.Chdir(workspaceDir)
	rc.Reset()
	coreSession.SetAgyMode(true, "sess-hb-drain", "", "")
	coreSession.QueuePendingAgy("queued qa reminder nudge")

	cmd := &cobra.Command{}
	cmd.Flags().String(cFlag.Caller, hook.ToolAgy, "")
	var buf bytes.Buffer
	cmd.SetOut(&buf)

	err := Run(cmd, stdinFile)
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	writeSetup.AgyRespond(cmd, err)

	out := strings.TrimSpace(buf.String())
	var resp struct {
		InjectSteps []struct {
			SystemMessage struct {
				SystemMessage string `json:"systemMessage"`
			} `json:"systemMessage"`
		} `json:"injectSteps"`
	}
	if unmarshalErr := json.Unmarshal([]byte(out), &resp); unmarshalErr != nil {
		t.Fatalf("expected valid JSON injectSteps, got %q (err: %v)", out, unmarshalErr)
	}
	if len(resp.InjectSteps) != 1 {
		t.Fatalf("len(InjectSteps) = %d, want 1", len(resp.InjectSteps))
	}
	if !strings.Contains(resp.InjectSteps[0].SystemMessage.SystemMessage, "queued qa reminder nudge") {
		t.Errorf("unexpected injectSteps content: %q", resp.InjectSteps[0].SystemMessage.SystemMessage)
	}

	// Second run: the queue was drained, so there is nothing to say.
	stdinFile2 := writeTempFile(t, stdinJSON)
	defer func() { _ = stdinFile2.Close() }()
	buf.Reset()
	cmd.SetOut(&buf)

	err = Run(cmd, stdinFile2)
	if err != nil {
		t.Fatalf("Run 2 returned error: %v", err)
	}
	writeSetup.AgyRespond(cmd, err)
	if buf.Len() != 0 {
		t.Errorf("expected no stdout when the queue is empty, got %q",
			buf.String())
	}
}

func TestRun_ClaudeProducesNoStdout(t *testing.T) {
	origWd, _ := os.Getwd()
	defer func() {
		_ = os.Chdir(origWd)
		rc.Reset()
		coreSession.SetAgyMode(false, "", "", "")
	}()

	workspaceDir := t.TempDir()
	writeInitializedProject(t, workspaceDir)

	stdinJSON := `{"session_id": "sess-claude-hb"}`
	stdinFile := writeTempFile(t, stdinJSON)
	defer func() { _ = stdinFile.Close() }()

	_ = os.Chdir(workspaceDir)
	rc.Reset()

	cmd := &cobra.Command{}
	var buf bytes.Buffer
	cmd.SetOut(&buf)

	err := Run(cmd, stdinFile)
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	if buf.Len() != 0 {
		t.Errorf("expected no stdout in Claude mode, got: %q", buf.String())
	}
}

// TestRun_AgyHeartbeatOncePerTurn pins the per-turn gate: PostInvocation
// fires after every model call, the pending drain runs on each call,
// and the heartbeat itself (counter, event log, webhook) once per turn.
func TestRun_AgyHeartbeatOncePerTurn(t *testing.T) {
	origWd, _ := os.Getwd()
	defer func() {
		_ = os.Chdir(origWd)
		rc.Reset()
		coreSession.SetAgyMode(false, "", "", "")
	}()

	workspaceDir := t.TempDir()
	writeInitializedProject(t, workspaceDir)
	_ = os.Chdir(workspaceDir)
	rc.Reset()

	const sessionID = "sess-hb-turn"
	run := func(invocationNum int) string {
		stdinFile := writeTempFile(t, `{"conversationId": "`+sessionID+
			`", "hookEventName": "PostInvocation", "invocationNum": `+
			strconv.Itoa(invocationNum)+
			`, "workspacePaths": ["`+filepath.ToSlash(workspaceDir)+`"]}`)
		defer func() { _ = stdinFile.Close() }()
		cmd := &cobra.Command{}
		cmd.Flags().String(cFlag.Caller, hook.ToolAgy, "")
		var buf bytes.Buffer
		cmd.SetOut(&buf)
		if err := Run(cmd, stdinFile); err != nil {
			t.Fatalf("Run(%d): %v", invocationNum, err)
		}
		writeSetup.AgyRespond(cmd, nil)
		return buf.String()
	}
	stateDir, dirErr := state.Dir()
	if dirErr != nil {
		t.Fatalf("state.Dir: %v", dirErr)
	}
	counterFile := filepath.Join(stateDir, heartbeat.CounterPrefix+sessionID)

	// Turn 1: two model calls; a tool hook queues a nudge in between.
	run(0)
	coreSession.SetAgyMode(true, sessionID, "", "")
	coreSession.QueuePendingAgy("between calls nudge")
	if out := run(1); !strings.Contains(out, "between calls nudge") {
		t.Errorf("second call must still drain the queue, got %q", out)
	}
	if got := counter.Read(counterFile); got != 1 {
		t.Errorf("after turn 1: counter = %d, want 1", got)
	}

	// Turn 2: invocationNum restarts.
	run(0)
	if got := counter.Read(counterFile); got != 2 {
		t.Errorf("after turn 2: counter = %d, want 2", got)
	}
}
