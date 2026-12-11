//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package qareminder

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/cli/system/core/nudge"
	coreSession "github.com/ActiveMemory/ctx/internal/cli/system/core/session"
	cfgCtx "github.com/ActiveMemory/ctx/internal/config/ctx"
	"github.com/ActiveMemory/ctx/internal/config/dir"
	cFlag "github.com/ActiveMemory/ctx/internal/config/flag"
	"github.com/ActiveMemory/ctx/internal/config/hook"
	"github.com/ActiveMemory/ctx/internal/testutil/testctx"
	writeSetup "github.com/ActiveMemory/ctx/internal/write/setup"
)

func writeInitializedProject(t *testing.T, tempDir string) {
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

// TestRun_AgyPrintsNothing checks that qa-reminder, a PreToolUse
// hook, never answers Antigravity: `allow` would auto-approve the
// command and `{}` would deny it, so the only neutral answer is empty
// stdout. A due reminder is handed back for the
// pending queue instead.
func TestRun_AgyPrintsNothing(t *testing.T) {
	const sessionID = "qa-agy"
	cases := []struct {
		name    string
		command string
		init    bool
		paused  bool
		queued  int
	}{
		{"uninitialized", "git commit -m x", false, false, 0},
		{"paused", "git commit -m x", true, true, 0},
		{"not a git command", "ls", true, false, 0},
		{"git command", "git commit -m x", true, false, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ws := t.TempDir()
			if tc.init {
				writeInitializedProject(t, ws)
			}
			testctx.Declare(t, ws)
			t.Cleanup(func() { coreSession.SetAgyMode(false, "", "", "") })
			if tc.paused {
				stateDir := filepath.Join(ws, dir.Context, dir.State)
				if mkErr := os.MkdirAll(stateDir, 0o750); mkErr != nil {
					t.Fatal(mkErr)
				}
				if pauseErr := nudge.Pause(sessionID); pauseErr != nil {
					t.Fatal(pauseErr)
				}
			}
			payload, marshalErr := json.Marshal(map[string]any{
				"conversationId": sessionID,
				"hookEventName":  "PreToolUse",
				"workspacePaths": []string{ws},
				"toolCall": map[string]any{
					"name": "run_command",
					"args": map[string]string{"CommandLine": tc.command},
				},
			})
			if marshalErr != nil {
				t.Fatal(marshalErr)
			}
			stdin := writeTempFile(t, string(payload))
			defer func() { _ = stdin.Close() }()

			cmd := &cobra.Command{}
			cmd.Flags().String(cFlag.Caller, hook.ToolAgy, "")
			var buf bytes.Buffer
			cmd.SetOut(&buf)
			if runErr := Run(cmd, stdin); runErr != nil {
				t.Fatalf("Run: %v", runErr)
			}
			if !coreSession.Agy() {
				t.Fatal("--caller agy did not select the Antigravity protocol")
			}
			steps := writeSetup.AgyRespond(cmd, nil)
			if buf.Len() != 0 {
				t.Errorf("stdout = %q, want nothing", buf.String())
			}
			if got := len(steps); got != tc.queued {
				t.Errorf("%d steps for the queue, want %d", got, tc.queued)
			}
		})
	}
}
