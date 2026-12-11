//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package copilotcli

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/assets/read/agent"
	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	cfgHook "github.com/ActiveMemory/ctx/internal/config/hook"
)

// inTempProject runs the test from an empty project directory with
// COPILOT_HOME pointed at a temp dir, so Deploy's MCP registration
// cannot touch the real ~/.copilot.
func inTempProject(t *testing.T) *cobra.Command {
	t.Helper()
	t.Chdir(t.TempDir())
	t.Setenv(cfgHook.EnvCopilotHome, t.TempDir())
	cmd := &cobra.Command{}
	cmd.SetOut(&bytes.Buffer{})
	return cmd
}

func skillPath(name string) string {
	return filepath.Join(
		cfgHook.DirGitHub, cfgHook.DirGitHubSkills, name,
		cfgHook.FileSKILLMd,
	)
}

func seed(t *testing.T, target string, content []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(target, content, 0o644); err != nil {
		t.Fatalf("seed %s: %v", target, err)
	}
}

// printed reports whether cmd printed line as a whole output line.
func printed(cmd *cobra.Command, line string) bool {
	out := cmd.OutOrStdout().(*bytes.Buffer).String()
	return slices.Contains(strings.Split(out, "\n"), line)
}

func shipped(t *testing.T, name string) []byte {
	t.Helper()
	skills, err := agent.CopilotCLISkills()
	if err != nil {
		t.Fatalf("CopilotCLISkills: %v", err)
	}
	return skills[name]
}

// A project set up by an older ctx keeps its old skills unless setup
// refreshes them: the old ctx-pause ran a bare `ctx hook pause`,
// which pauses no Copilot CLI session.
func TestDeploySkills_RefreshesStaleSkill(t *testing.T) {
	cmd := inTempProject(t)
	target := skillPath("ctx-pause")
	seed(t, target, []byte("stale skill"))

	if err := deploySkills(cmd); err != nil {
		t.Fatalf("deploySkills: %v", err)
	}
	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("read skill: %v", err)
	}
	if !bytes.Equal(got, shipped(t, "ctx-pause")) {
		t.Fatal("stale skill not refreshed")
	}
	// A refresh replaces what was there, local edits included, so it
	// is reported as a refresh and not as a new file.
	refreshed := fmt.Sprintf(
		desc.Text(text.DescKeyWriteHookCopilotCLIRefreshed), target,
	)
	created := fmt.Sprintf(
		desc.Text(text.DescKeyWriteHookCopilotCLICreated), target,
	)
	if !printed(cmd, refreshed) || printed(cmd, created) {
		t.Errorf("output %q: want the line %q and not %q",
			cmd.OutOrStdout(), refreshed, created)
	}
	other := skillPath("ctx-resume")
	if !printed(cmd, fmt.Sprintf(
		desc.Text(text.DescKeyWriteHookCopilotCLICreated), other,
	)) {
		t.Errorf("output %q: a new skill is not reported as created",
			cmd.OutOrStdout())
	}
}

// Rerunning setup in a project that already has ctx-hooks.json must
// still reach the skills, and must leave the hooks file alone.
func TestDeploy_ExistingHooksStillDeploysSkills(t *testing.T) {
	cmd := inTempProject(t)
	hooks := filepath.Join(
		cfgHook.DirGitHub, cfgHook.DirGitHubHooks,
		cfgHook.FileCopilotCLIHooksJSON,
	)
	custom := []byte(`{"version":1,"hooks":{}}`)
	seed(t, hooks, custom)

	if err := Deploy(cmd); err != nil {
		t.Fatalf("Deploy: %v", err)
	}
	if got, _ := os.ReadFile(hooks); !bytes.Equal(got, custom) {
		t.Fatalf("existing hooks file rewritten: %q", got)
	}
	got, err := os.ReadFile(skillPath("ctx-pause"))
	if err != nil {
		t.Fatalf("skill not deployed: %v", err)
	}
	if !bytes.Equal(got, shipped(t, "ctx-pause")) {
		t.Fatal("deployed skill differs from the shipped one")
	}
}

// A symlinked SKILL.md is an error, as for the Codex, OpenCode and Pi
// skills: setup neither writes through the link nor replaces it.
func TestDeploySkills_RejectsSymlink(t *testing.T) {
	cmd := inTempProject(t)
	outside := filepath.Join(t.TempDir(), "outside.md")
	seed(t, outside, []byte("outside"))
	target := skillPath("ctx-pause")
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.Symlink(outside, target); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}

	if err := deploySkills(cmd); err == nil {
		t.Fatal("deploySkills: nil error for a symlinked SKILL.md")
	}
	if got, _ := os.ReadFile(outside); string(got) != "outside" {
		t.Fatalf("wrote through the symlink: %q", got)
	}
	fi, err := os.Lstat(target)
	if err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("the symlink was replaced: %v", err)
	}
}

// A SKILL.md that cannot be read is an error and stays as it is: the
// refresh must not take it for a stale skill and write over it.
func TestDeploySkills_UnreadableSkillKept(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("permission semantics differ on windows")
	}
	if os.Geteuid() == 0 {
		t.Skip("root bypasses permission checks")
	}
	cmd := inTempProject(t)
	target := skillPath("ctx-pause")
	seed(t, target, []byte("team skill"))
	// Write-only: the read fails, a write would succeed.
	if err := os.Chmod(target, 0o200); err != nil {
		t.Fatalf("chmod skill: %v", err)
	}

	deployErr := deploySkills(cmd)
	if chmodErr := os.Chmod(target, 0o600); chmodErr != nil {
		t.Fatalf("restore skill mode: %v", chmodErr)
	}
	if deployErr == nil {
		t.Fatal("expected a read error, got nil")
	}
	if got, _ := os.ReadFile(target); string(got) != "team skill" {
		t.Fatalf("unreadable skill rewritten: %q", got)
	}
}
