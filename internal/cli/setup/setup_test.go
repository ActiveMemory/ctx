//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package setup

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	coreCopilot "github.com/ActiveMemory/ctx/internal/cli/setup/core/copilot"
	cfgEnv "github.com/ActiveMemory/ctx/internal/config/env"
	cfgFreeHand "github.com/ActiveMemory/ctx/internal/config/freehand"
	errInit "github.com/ActiveMemory/ctx/internal/err/initialize"
)

// TestSetupCommand tests the setup command.
func TestSetupCommand(t *testing.T) {
	t.Setenv(cfgFreeHand.EnvHome, t.TempDir())
	tests := []struct {
		tool     string
		contains string
	}{
		{"claude-code", "Claude Code Integration"},
		{"cursor", "Cursor IDE Integration"},
		{"freehand", "Microsoft FreeHand Integration"},
		{"aider", "Aider Integration"},
		{"copilot", "GitHub Copilot Integration"},
		{"windsurf", "Windsurf Integration"},
	}

	for _, tt := range tests {
		t.Run(tt.tool, func(t *testing.T) {
			setupCmd := Cmd()
			var buf bytes.Buffer
			setupCmd.SetOut(&buf)
			setupCmd.SetArgs([]string{tt.tool})

			if err := setupCmd.Execute(); err != nil {
				t.Fatalf("setup %s command failed: %v", tt.tool, err)
			}
		})
	}
}

// putFakeCtxOnPath sets PATH to a fresh directory holding only a fake
// ctx, so the FreeHand status resolves the hook command the same way on
// every machine.
func putFakeCtxOnPath(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	name, content := "ctx", []byte("#!/bin/sh\nexit 0\n")
	if runtime.GOOS == cfgEnv.OSWindows {
		name, content = "ctx.exe", []byte("MZ")
	}
	if err := os.WriteFile(
		filepath.Join(dir, name), content, 0o755,
	); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
}

// TestSetupCommand_FreeHandReadOnly verifies `ctx setup freehand`
// prints overview and status without creating config.json.
func TestSetupCommand_FreeHandReadOnly(t *testing.T) {
	fhHome := t.TempDir()
	t.Setenv(cfgFreeHand.EnvHome, fhHome)
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir())
	putFakeCtxOnPath(t)

	setupCmd := Cmd()
	var buf bytes.Buffer
	setupCmd.SetOut(&buf)
	setupCmd.SetErr(&buf)
	setupCmd.SetArgs([]string{"freehand"})

	if err := setupCmd.Execute(); err != nil {
		t.Fatalf("setup freehand failed: %v", err)
	}

	out := buf.String()
	for _, want := range []string{
		"Microsoft FreeHand Integration",
		"FreeHand status:",
		"post_turn:",
		"trust:",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("expected %q in output:\n%s", want, out)
		}
	}

	cfgFile := filepath.Join(fhHome, cfgFreeHand.FileConfig)
	if _, statErr := os.Stat(cfgFile); !os.IsNotExist(statErr) {
		t.Fatalf("read-only setup must not create %s", cfgFile)
	}
}

// TestSetupCommand_FreeHandReadOnlyBlockedConfig verifies the status
// names a config.json that `--write` would refuse instead of telling
// the user to run `--write`.
func TestSetupCommand_FreeHandReadOnlyBlockedConfig(t *testing.T) {
	fhHome := t.TempDir()
	t.Setenv(cfgFreeHand.EnvHome, fhHome)
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir())
	putFakeCtxOnPath(t)
	cfgFile := filepath.Join(fhHome, cfgFreeHand.FileConfig)
	if writeErr := os.WriteFile(
		cfgFile, []byte("{not valid json"), 0o600,
	); writeErr != nil {
		t.Fatal(writeErr)
	}

	setupCmd := Cmd()
	var buf bytes.Buffer
	setupCmd.SetOut(&buf)
	setupCmd.SetErr(&buf)
	setupCmd.SetArgs([]string{"freehand"})

	if err := setupCmd.Execute(); err != nil {
		t.Fatalf("setup freehand failed: %v", err)
	}

	out := buf.String()
	if !strings.Contains(out, "post_turn: blocked: ") ||
		!strings.Contains(out, cfgFile) {
		t.Errorf("expected a blocked status naming %s:\n%s", cfgFile, out)
	}
	if strings.Contains(out, "not configured (run") {
		t.Errorf("status still tells the user to run --write:\n%s", out)
	}
}

// TestSetupCommand_FreeHandReadOnlyCtxNotOnPath verifies the status
// reports the hook as blocked when ctx is not on PATH, the refusal
// `--write` would stop on, instead of telling the user to run it.
func TestSetupCommand_FreeHandReadOnlyCtxNotOnPath(t *testing.T) {
	t.Setenv(cfgFreeHand.EnvHome, t.TempDir())
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir())
	t.Setenv("PATH", t.TempDir())

	setupCmd := Cmd()
	var buf bytes.Buffer
	setupCmd.SetOut(&buf)
	setupCmd.SetErr(&buf)
	setupCmd.SetArgs([]string{"freehand"})

	if err := setupCmd.Execute(); err != nil {
		t.Fatalf("setup freehand failed: %v", err)
	}

	out := buf.String()
	if !strings.Contains(out, "post_turn: blocked: ") ||
		!strings.Contains(out, errInit.CtxNotInPath().Error()) {
		t.Errorf("expected a blocked status naming the PATH error:\n%s", out)
	}
	if strings.Contains(out, "not configured (run") {
		t.Errorf("status still tells the user to run --write:\n%s", out)
	}
}

// TestSetupCommandUnknownTool tests setup command with unknown tool.
func TestSetupCommandUnknownTool(t *testing.T) {
	setupCmd := Cmd()
	setupCmd.SetArgs([]string{"unknown-tool"})

	err := setupCmd.Execute()
	if err == nil {
		t.Error("setup command should fail for unknown tool")
	}
}

// TestSetupCopilotPrintNamesAgentsMd verifies that print mode, which
// writes nothing, says how to create the AGENTS.md its block points
// to.
func TestSetupCopilotPrintNamesAgentsMd(t *testing.T) {
	var out bytes.Buffer
	setupCmd := Cmd()
	setupCmd.SetOut(&out)
	setupCmd.SetArgs([]string{"copilot"})
	if err := setupCmd.Execute(); err != nil {
		t.Fatalf("setup copilot: %v", err)
	}
	want := "ctx setup agents --write"
	if !strings.Contains(out.String(), want) {
		t.Errorf("print mode lacks %q:\n%s", want, out.String())
	}
}

// newHookTestCmd creates a cobra command with a captured output buffer.
func newHookTestCmd() *cobra.Command {
	buf := new(bytes.Buffer)
	cmd := &cobra.Command{}
	cmd.SetOut(buf)
	return cmd
}

// setupCmdOutput returns the captured output from a test command.
func setupCmdOutput(cmd *cobra.Command) string {
	return cmd.OutOrStdout().(*bytes.Buffer).String()
}

// TestDeployInstructions_NewFile creates the file from scratch.
func TestDeployInstructions_NewFile(t *testing.T) {
	tmpDir := t.TempDir()

	// coreCopilot.DeployInstructions uses relative paths, so chdir.
	origDir, wdErr := os.Getwd()
	if wdErr != nil {
		t.Fatal(wdErr)
	}
	if chdirErr := os.Chdir(tmpDir); chdirErr != nil {
		t.Fatal(chdirErr)
	}
	t.Cleanup(func() {
		_ = os.Chdir(origDir)
	})

	cmd := newHookTestCmd()
	if runErr := coreCopilot.DeployInstructions(cmd); runErr != nil {
		t.Fatalf("coreCopilot.DeployInstructions failed: %v", runErr)
	}

	targetFile := filepath.Join(tmpDir, ".github", "copilot-instructions.md")
	data, readErr := os.ReadFile(targetFile)
	if readErr != nil {
		t.Fatalf("expected file to be created: %v", readErr)
	}

	content := string(data)
	if !strings.Contains(content, "<!-- ctx:copilot -->") {
		t.Error("created file should contain the ctx marker")
	}
	if !strings.Contains(content, "<!-- ctx:copilot:end -->") {
		t.Error("created file should contain the ctx end marker")
	}
}

// TestDeployInstructions_ExistingWithMarker skips when marker exists.
func TestDeployInstructions_ExistingWithMarker(t *testing.T) {
	tmpDir := t.TempDir()

	origDir, wdErr := os.Getwd()
	if wdErr != nil {
		t.Fatal(wdErr)
	}
	if chdirErr := os.Chdir(tmpDir); chdirErr != nil {
		t.Fatal(chdirErr)
	}
	t.Cleanup(func() {
		_ = os.Chdir(origDir)
	})

	// Pre-create the file with the ctx marker.
	githubDir := filepath.Join(tmpDir, ".github")
	if mkErr := os.MkdirAll(githubDir, 0o755); mkErr != nil {
		t.Fatal(mkErr)
	}
	existingContent := "# Existing\n<!-- ctx:copilot -->\nSome content\n"
	targetFile := filepath.Join(githubDir, "copilot-instructions.md")
	if writeErr := os.WriteFile(
		targetFile, []byte(existingContent), 0o644,
	); writeErr != nil {
		t.Fatal(writeErr)
	}

	cmd := newHookTestCmd()
	if runErr := coreCopilot.DeployInstructions(cmd); runErr != nil {
		t.Fatalf("coreCopilot.DeployInstructions failed: %v", runErr)
	}

	// File should be unchanged (skipped).
	data, readErr := os.ReadFile(targetFile)
	if readErr != nil {
		t.Fatalf("unexpected read error: %v", readErr)
	}
	if string(data) != existingContent {
		t.Error("file with existing ctx marker should not be modified")
	}

	out := setupCmdOutput(cmd)
	if !strings.Contains(out, "skipped") {
		t.Errorf("output should mention skipped, got: %s", out)
	}
}

// TestDeployInstructions_ExistingWithoutMarker merges content.
func TestDeployInstructions_ExistingWithoutMarker(t *testing.T) {
	tmpDir := t.TempDir()

	origDir, wdErr := os.Getwd()
	if wdErr != nil {
		t.Fatal(wdErr)
	}
	if chdirErr := os.Chdir(tmpDir); chdirErr != nil {
		t.Fatal(chdirErr)
	}
	t.Cleanup(func() {
		_ = os.Chdir(origDir)
	})

	// Pre-create file without ctx marker.
	githubDir := filepath.Join(tmpDir, ".github")
	if mkErr := os.MkdirAll(githubDir, 0o755); mkErr != nil {
		t.Fatal(mkErr)
	}
	originalContent := "# My Custom Copilot Rules\n\nDo cool things.\n"
	targetFile := filepath.Join(githubDir, "copilot-instructions.md")
	writeErr := os.WriteFile(
		targetFile, []byte(originalContent), 0o644)
	if writeErr != nil {
		t.Fatal(writeErr)
	}

	cmd := newHookTestCmd()
	if runErr := coreCopilot.DeployInstructions(cmd); runErr != nil {
		t.Fatalf("coreCopilot.DeployInstructions failed: %v", runErr)
	}

	data, readErr := os.ReadFile(targetFile)
	if readErr != nil {
		t.Fatalf("unexpected read error: %v", readErr)
	}

	content := string(data)
	// Should contain both the original and the ctx content.
	if !strings.Contains(content, "My Custom Copilot Rules") {
		t.Error("merged file should preserve original content")
	}
	if !strings.Contains(content, "<!-- ctx:copilot -->") {
		t.Error("merged file should contain the ctx marker")
	}

	out := setupCmdOutput(cmd)
	if !strings.Contains(out, "merged") {
		t.Errorf("output should mention merged, got: %s", out)
	}
}
