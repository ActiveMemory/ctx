//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package sessionevent

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"

	coreSession "github.com/ActiveMemory/ctx/internal/cli/system/core/session"
	cfgCtx "github.com/ActiveMemory/ctx/internal/config/ctx"
	"github.com/ActiveMemory/ctx/internal/config/dir"
	cfgEvent "github.com/ActiveMemory/ctx/internal/config/event"
	"github.com/ActiveMemory/ctx/internal/config/file"
	cFlag "github.com/ActiveMemory/ctx/internal/config/flag"
	"github.com/ActiveMemory/ctx/internal/config/hook"
	"github.com/ActiveMemory/ctx/internal/rc"
)

// writeInitializedProject makes root a ctx project with the event log
// enabled, so a logged session event leaves a file behind.
func writeInitializedProject(t *testing.T, root string) {
	t.Helper()
	ctxDir := filepath.Join(root, dir.Context)
	if mkErr := os.MkdirAll(ctxDir, 0o750); mkErr != nil {
		t.Fatalf("MkdirAll(%s): %v", ctxDir, mkErr)
	}
	for _, f := range cfgCtx.FilesRequired {
		p := filepath.Join(ctxDir, f)
		if wErr := os.WriteFile(p, []byte("# "+f+"\n"), 0o600); wErr != nil {
			t.Fatalf("WriteFile(%s): %v", p, wErr)
		}
	}
	rcPath := filepath.Join(root, file.CtxRC)
	if wErr := os.WriteFile(
		rcPath, []byte("event_log: true\n"), 0o600,
	); wErr != nil {
		t.Fatalf("WriteFile(%s): %v", rcPath, wErr)
	}
}

// runEvent runs session-event for workspace ws with an Antigravity
// Stop payload on stdin and the import stubbed. It returns stdout,
// the number of import starts and Run's error.
func runEvent(
	t *testing.T, ws, eventType, caller string, stubErr error,
) (string, int, error) {
	t.Helper()
	calls := 0
	origImport := startImport
	startImport = func() error {
		calls++
		return stubErr
	}

	stdinPath := filepath.Join(t.TempDir(), "stdin.json")
	payload := `{"conversationId": "sess-stop", "workspacePaths": ["` +
		filepath.ToSlash(ws) + `"]}`
	if wErr := os.WriteFile(stdinPath, []byte(payload), 0o600); wErr != nil {
		t.Fatalf("WriteFile(%s): %v", stdinPath, wErr)
	}
	stdin, openErr := os.Open(stdinPath)
	if openErr != nil {
		t.Fatalf("Open(%s): %v", stdinPath, openErr)
	}

	origWd, _ := os.Getwd()
	origStdin := os.Stdin
	os.Stdin = stdin
	// Restore before t.TempDir cleanup runs: Windows cannot remove a
	// directory that is the working directory or holds an open file.
	defer func() {
		startImport = origImport
		os.Stdin = origStdin
		_ = stdin.Close()
		_ = os.Chdir(origWd)
		rc.Reset()
		coreSession.SetAgyMode(false, "", "", "")
	}()

	// Non-Antigravity callers send no payload; they run in the project.
	if chErr := os.Chdir(ws); chErr != nil {
		t.Fatalf("Chdir(%s): %v", ws, chErr)
	}
	rc.Reset()

	cmd := &cobra.Command{}
	cmd.Flags().String(cFlag.Caller, caller, "")
	var buf bytes.Buffer
	cmd.SetOut(&buf)
	runErr := Run(cmd, eventType, caller)
	return strings.TrimSpace(buf.String()), calls, runErr
}

func TestRun_AgyStopStartsJournalImport(t *testing.T) {
	cases := []struct {
		name        string
		eventType   string
		caller      string
		initialized bool
		stubErr     error
		wantCalls   int
		wantLogged  bool
	}{
		{
			name:      "agy end starts the import and logs nothing",
			eventType: cfgEvent.TypeEnd, caller: hook.ToolAgy,
			initialized: true, wantCalls: 1,
		},
		{
			name:      "agy start does not import",
			eventType: cfgEvent.TypeStart, caller: hook.ToolAgy,
			initialized: true,
		},
		{
			name:      "agy end in an uninitialized workspace",
			eventType: cfgEvent.TypeEnd, caller: hook.ToolAgy,
		},
		{
			name:      "agy end with a failed start still succeeds",
			eventType: cfgEvent.TypeEnd, caller: hook.ToolAgy,
			initialized: true, stubErr: errors.New("no exec"),
			wantCalls: 1,
		},
		{
			name:      "claude end starts the import and logs nothing",
			eventType: cfgEvent.TypeEnd, caller: hook.ToolClaude,
			initialized: true, wantCalls: 1,
		},
		{
			name:      "claude-code end starts the import and logs nothing",
			eventType: cfgEvent.TypeEnd, caller: hook.ToolClaudeCode,
			initialized: true, wantCalls: 1,
		},
		{
			name:      "claude start does not import",
			eventType: cfgEvent.TypeStart, caller: hook.ToolClaude,
			initialized: true,
		},
		{
			name:      "claude end in an uninitialized workspace",
			eventType: cfgEvent.TypeEnd, caller: hook.ToolClaude,
		},
		{
			name:      "claude end with a failed start still succeeds",
			eventType: cfgEvent.TypeEnd, caller: hook.ToolClaude,
			initialized: true, stubErr: errors.New("no exec"),
			wantCalls: 1,
		},
		{
			name:      "codex end starts the import and logs nothing",
			eventType: cfgEvent.TypeEnd, caller: hook.ToolCodex,
			initialized: true, wantCalls: 1,
		},
		{
			name:      "codex start does not import",
			eventType: cfgEvent.TypeStart, caller: hook.ToolCodex,
			initialized: true,
		},
		{
			name:      "codex end in an uninitialized workspace",
			eventType: cfgEvent.TypeEnd, caller: hook.ToolCodex,
		},
		{
			name:      "vscode end logs the event and does not import",
			eventType: cfgEvent.TypeEnd, caller: "vscode",
			initialized: true, wantLogged: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ws := t.TempDir()
			if tc.initialized {
				writeInitializedProject(t, ws)
			}

			out, calls, runErr := runEvent(
				t, ws, tc.eventType, tc.caller, tc.stubErr,
			)
			if runErr != nil {
				t.Fatalf("Run returned error: %v", runErr)
			}
			if calls != tc.wantCalls {
				t.Errorf("import starts = %d, want %d",
					calls, tc.wantCalls)
			}
			if !tc.wantLogged && out != "" {
				t.Errorf("stdout = %q, want nothing", out)
			}
			logPath := filepath.Join(
				ws, dir.Context, dir.State, cfgEvent.FileLog,
			)
			_, statErr := os.Stat(logPath)
			if logged := statErr == nil; logged != tc.wantLogged {
				t.Errorf("event logged = %v, want %v",
					logged, tc.wantLogged)
			}
		})
	}
}

// TestRun_ImportCallersDoNotBlockOnOpenStdin verifies that Claude
// Code and Codex SessionEnd hooks do not read stdin: if the host
// leaves stdin open, Run returns promptly after starting the import.
func TestRun_ImportCallersDoNotBlockOnOpenStdin(t *testing.T) {
	for _, caller := range []string{
		hook.ToolClaude, hook.ToolClaudeCode, hook.ToolCodex,
	} {
		t.Run(caller, func(t *testing.T) {
			ws := t.TempDir()
			writeInitializedProject(t, ws)

			r, w, pipeErr := os.Pipe()
			if pipeErr != nil {
				t.Fatalf("os.Pipe: %v", pipeErr)
			}
			origImport := startImport
			origWd, _ := os.Getwd()
			origStdin := os.Stdin
			calls := 0
			startImport = func() error {
				calls++
				return nil
			}
			os.Stdin = r
			defer func() {
				startImport = origImport
				os.Stdin = origStdin
				_ = w.Close()
				_ = r.Close()
				_ = os.Chdir(origWd)
				rc.Reset()
				coreSession.SetAgyMode(false, "", "", "")
			}()

			if chErr := os.Chdir(ws); chErr != nil {
				t.Fatalf("Chdir: %v", chErr)
			}
			rc.Reset()

			cmd := &cobra.Command{}
			var buf bytes.Buffer
			cmd.SetOut(&buf)

			done := make(chan error, 1)
			go func() {
				done <- Run(cmd, cfgEvent.TypeEnd, caller)
			}()

			select {
			case err := <-done:
				if err != nil {
					t.Fatalf("Run returned error: %v", err)
				}
			case <-time.After(2 * time.Second):
				t.Fatalf("Run(%q) blocked on open stdin", caller)
			}
			if calls != 1 {
				t.Errorf("import starts = %d, want 1", calls)
			}
			if buf.Len() != 0 {
				t.Errorf("stdout = %q, want empty", buf.String())
			}
		})
	}
}
