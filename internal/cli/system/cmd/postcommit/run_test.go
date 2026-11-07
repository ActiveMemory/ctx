//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package postcommit

import (
	"bytes"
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
	cfgVersion "github.com/ActiveMemory/ctx/internal/config/version"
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

func TestRun_AgyToolErrorSuppression(t *testing.T) {
	origWd, _ := os.Getwd()
	defer func() {
		_ = os.Chdir(origWd)
		rc.Reset()
		coreSession.SetAgyMode(false, "", "", "")
	}()

	workspaceDir := t.TempDir()
	writeInitializedProject(t, workspaceDir)

	// Tool call failed: error is non-empty
	errorJSON := `{
		"conversationId": "sess-post-err",
		"hookEventName": "PostToolUse",
		"workspacePaths": ["` + filepath.ToSlash(workspaceDir) + `"],
		"error": "command failed with exit code 1",
		"toolCall": {
			"name": "run_command",
			"args": {
				"CommandLine": "git commit -m 'feat: something'"
			}
		}
	}`
	errorFile := writeTempFile(t, errorJSON)
	defer func() { _ = errorFile.Close() }()

	cmd := &cobra.Command{}
	cmd.Flags().String(cFlag.Caller, hook.ToolAgy, "")
	var buf bytes.Buffer
	cmd.SetOut(&buf)

	err := Run(cmd, errorFile)
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	if steps := writeSetup.AgyRespond(cmd, err); len(steps) != 0 {
		t.Errorf("expected no steps on tool error, got: %q", steps)
	}
	if buf.Len() != 0 {
		t.Errorf("expected no stdout on error suppression, got %q", buf.String())
	}

	// Verify nothing was queued
	pending := coreSession.DrainPendingAgy()
	if len(pending) != 0 {
		t.Errorf("expected no pending nudges on tool error, got: %+v", pending)
	}
}

func TestRun_AgySuccessQueuesNudge(t *testing.T) {
	origWd, _ := os.Getwd()
	defer func() {
		_ = os.Chdir(origWd)
		rc.Reset()
		coreSession.SetAgyMode(false, "", "", "")
	}()

	workspaceDir := t.TempDir()
	writeInitializedProject(t, workspaceDir)

	// Tool call succeeded: error is empty, command is git commit
	successJSON := `{
		"conversationId": "sess-post-ok",
		"hookEventName": "PostToolUse",
		"workspacePaths": ["` + filepath.ToSlash(workspaceDir) + `"],
		"error": "",
		"toolCall": {
			"name": "run_command",
			"args": {
				"CommandLine": "git commit -m 'feat: something new'"
			}
		}
	}`
	successFile := writeTempFile(t, successJSON)
	defer func() { _ = successFile.Close() }()

	cmd := &cobra.Command{}
	cmd.Flags().String(cFlag.Caller, hook.ToolAgy, "")
	var buf bytes.Buffer
	cmd.SetOut(&buf)

	err := Run(cmd, successFile)
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	// PostToolUse takes no injectSteps: the nudge comes back for the
	// pending queue and stdout stays empty.
	if steps := writeSetup.AgyRespond(cmd, err); len(steps) == 0 {
		t.Error("expected the nudge back for the pending queue")
	}
	if buf.Len() != 0 {
		t.Errorf("expected no stdout, got %q", buf.String())
	}
}

// TestRun_AgyVersionDriftQueuesPlainText checks that the version-drift
// nudge comes back for the Antigravity queue as plain text: a Claude
// hookSpecificOutput wrapper inside an injectSteps entry would show
// the agent raw JSON.
func TestRun_AgyVersionDriftQueuesPlainText(t *testing.T) {
	origWd, _ := os.Getwd()
	defer func() {
		_ = os.Chdir(origWd)
		rc.Reset()
		coreSession.SetAgyMode(false, "", "", "")
	}()

	workspaceDir := t.TempDir()
	writeInitializedProject(t, workspaceDir)
	// VERSION and marketplace.json disagree, so CheckVersion reports drift.
	pluginDir := filepath.Join(workspaceDir, cfgVersion.DirClaudePlugin)
	if mkErr := os.MkdirAll(pluginDir, 0o750); mkErr != nil {
		t.Fatalf("MkdirAll(%s): %v", pluginDir, mkErr)
	}
	marketVer := "0.0.2"
	for p, content := range map[string]string{
		filepath.Join(workspaceDir, cfgVersion.FileVersion): "0.0.1\n",
		filepath.Join(pluginDir, cfgVersion.FileMarketplace): `{"plugins":[{"version":"` +
			marketVer + `"}]}`,
	} {
		if wErr := os.WriteFile(p, []byte(content), 0o600); wErr != nil {
			t.Fatalf("WriteFile(%s): %v", p, wErr)
		}
	}

	stdin := writeTempFile(t, `{"conversationId": "sess-post-drift",
		"hookEventName": "PostToolUse",
		"workspacePaths": ["`+filepath.ToSlash(workspaceDir)+`"],
		"toolCall": {"name": "run_command",
			"args": {"CommandLine": "git commit -m 'feat: x'"}}}`)
	defer func() { _ = stdin.Close() }()

	cmd := &cobra.Command{}
	cmd.Flags().String(cFlag.Caller, hook.ToolAgy, "")
	var buf bytes.Buffer
	cmd.SetOut(&buf)
	if err := Run(cmd, stdin); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	steps := writeSetup.AgyRespond(cmd, nil)
	if buf.Len() != 0 {
		t.Errorf("stdout = %q, want nothing", buf.String())
	}

	drift := false
	for _, step := range steps {
		if strings.Contains(step, "hookSpecificOutput") {
			t.Errorf("queued step carries a Claude hook wrapper: %q", step)
		}
		drift = drift || strings.Contains(step, marketVer)
	}
	if !drift {
		t.Error("expected the version-drift nudge among the steps")
	}
}
