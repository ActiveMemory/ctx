//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package check

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	coreSession "github.com/ActiveMemory/ctx/internal/cli/system/core/session"
	cfgCtx "github.com/ActiveMemory/ctx/internal/config/ctx"
	"github.com/ActiveMemory/ctx/internal/config/dir"
	cFlag "github.com/ActiveMemory/ctx/internal/config/flag"
	"github.com/ActiveMemory/ctx/internal/config/hook"
	"github.com/ActiveMemory/ctx/internal/rc"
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

func TestAgyPreambleAndCWDAnchor(t *testing.T) {
	origWd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd: %v", err)
	}
	defer func() {
		_ = os.Chdir(origWd)
		rc.Reset()
		coreSession.SetAgyMode(false, "", "", "")
	}()

	// Outer directory where hook command was ostensibly spawned
	spawnDir := t.TempDir()
	_ = os.Chdir(spawnDir)

	// Target workspace with initialized .context
	workspaceDir := t.TempDir()
	writeInitializedProject(t, workspaceDir)

	// Antigravity sends plain paths, JSON-escaped (backslashes on
	// Windows), in both cwd and workspacePaths.
	wsJSON, marshalErr := json.Marshal(workspaceDir)
	if marshalErr != nil {
		t.Fatalf("Marshal: %v", marshalErr)
	}
	stdinPayload := `{
		"conversationId": "sess-anchor-test",
		"hookEventName": "PreToolUse",
		"cwd": ` + string(wsJSON) + `,
		"workspacePaths": [` + string(wsJSON) + `],
		"transcriptPath": "/logs/transcript.jsonl",
		"modelName": "gemini-2.0-flash",
		"lastUserInput": "test prompt",
		"toolCall": {
			"name": "run_command",
			"args": {
				"CommandLine": "echo hello"
			}
		}
	}`

	stdinFile := writeTempFile(t, stdinPayload)
	defer func() { _ = stdinFile.Close() }()

	input, sessionID, ctxDir, stateDir, ok := FullPreamble(
		callerCmd(hook.ToolAgy), stdinFile,
	)
	if !ok {
		t.Fatal("expected FullPreamble to succeed after CWD anchor to workspace")
	}

	if sessionID != "sess-anchor-test" {
		t.Errorf("sessionID = %q, want %q", sessionID, "sess-anchor-test")
	}
	if input.ToolName != "run_command" {
		t.Errorf("input.ToolName = %q, want %q", input.ToolName, "run_command")
	}
	if input.ToolInput.Command != "echo hello" {
		t.Errorf(
			"input.ToolInput.Command = %q, want %q",
			input.ToolInput.Command, "echo hello",
		)
	}

	currentWd, _ := os.Getwd()
	currentWdCanonical, _ := filepath.EvalSymlinks(currentWd)
	workspaceCanonical, _ := filepath.EvalSymlinks(workspaceDir)
	if !strings.EqualFold(currentWdCanonical, workspaceCanonical) {
		t.Errorf(
			"cwd = %q, want workspace %q",
			currentWdCanonical, workspaceCanonical,
		)
	}

	if ctxDir == "" || stateDir == "" {
		t.Errorf(
			"expected non-empty ctxDir and stateDir, got ctxDir=%q stateDir=%q",
			ctxDir, stateDir,
		)
	}
}

// TestPreambleWithoutCallerStaysPut sends an Antigravity payload
// without --caller agy: the hook keeps the Claude protocol, so it
// neither anchors nor finds the workspace's .context.
func TestPreambleWithoutCallerStaysPut(t *testing.T) {
	spawnDir := t.TempDir()
	t.Chdir(spawnDir)
	rc.Reset()
	t.Cleanup(func() {
		rc.Reset()
		coreSession.SetAgyMode(false, "", "", "")
	})
	workspaceDir := t.TempDir()
	writeInitializedProject(t, workspaceDir)
	wsJSON, marshalErr := json.Marshal(workspaceDir)
	if marshalErr != nil {
		t.Fatalf("Marshal: %v", marshalErr)
	}
	stdinFile := writeTempFile(t, `{"conversationId": "conv-1",`+
		`"cwd": `+string(wsJSON)+`,"workspacePaths": [`+string(wsJSON)+`]}`)
	t.Cleanup(func() { _ = stdinFile.Close() })

	_, _, _, _, ok := FullPreamble(callerCmd(""), stdinFile)

	if ok {
		t.Error("FullPreamble ok = true, want a bail outside a ctx project")
	}
	if coreSession.Agy() {
		t.Error("Agy() = true without --caller agy")
	}
	here, hereErr := os.Stat(".")
	spawn, spawnErr := os.Stat(spawnDir)
	if hereErr != nil || spawnErr != nil {
		t.Fatalf("Stat: %v, %v", hereErr, spawnErr)
	}
	if !os.SameFile(here, spawn) {
		t.Error("hook left its start directory without --caller agy")
	}
}

// callerCmd returns a hook command whose --caller flag is set to
// caller, the way `ctx system` defines it.
func callerCmd(caller string) *cobra.Command {
	cmd := &cobra.Command{}
	cmd.Flags().String(cFlag.Caller, caller, "")
	return cmd
}
