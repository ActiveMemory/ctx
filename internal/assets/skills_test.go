//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package assets

import (
	"path"
	"strings"
	"testing"

	"github.com/ActiveMemory/ctx/internal/config/asset"
	"github.com/ActiveMemory/ctx/internal/config/hook"
)

func TestListSkills(t *testing.T) {
	entries, err := FS.ReadDir(asset.DirClaudeSkills)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(entries) == 0 {
		t.Error("returned empty list")
	}

	skillSet := make(map[string]bool)
	for _, e := range entries {
		if e.IsDir() {
			skillSet[e.Name()] = true
		}
	}
	expected := []string{
		"ctx-code-review", "ctx-status",
		"ctx-history", "ctx-brainstorm",
	}
	for _, exp := range expected {
		if !skillSet[exp] {
			t.Errorf("missing expected skill: %s", exp)
		}
	}
}

func TestSkillContent(t *testing.T) {
	content, err := FS.ReadFile(path.Join(
		asset.DirClaudeSkills,
		"ctx-history",
		asset.FileSKILLMd,
	))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(string(content), "history") {
		t.Error("ctx-history SKILL.md does not contain 'history'")
	}
	if !strings.HasPrefix(string(content), "---") {
		t.Error("ctx-history SKILL.md missing frontmatter")
	}
}

// TestRememberSkillGatesHandoverByBranch checks that /ctx-remember
// across all six embedded skill trees finds the handover through
// ctx agent --include-handover, which leaves out one written on
// another branch, instead of picking the newest file under
// .context/handovers/ itself.
func TestRememberSkillGatesHandoverByBranch(t *testing.T) {
	dirs := []string{
		asset.DirAgySkills,
		asset.DirClaudeSkills,
		asset.DirCodexSkills,
		asset.DirIntegrationsCopilotSkill,
		asset.DirIntegrationsOpenCodeSkill,
		asset.DirIntegrationsPiSkill,
	}
	for _, dir := range dirs {
		t.Run(dir, func(t *testing.T) {
			content, err := FS.ReadFile(path.Join(
				dir, "ctx-remember", asset.FileSKILLMd,
			))
			if err != nil {
				t.Fatalf("read ctx-remember: %v", err)
			}
			body := string(content)
			if !strings.Contains(body, "ctx agent --include-handover") {
				t.Error("ctx-remember does not load the handover with " +
					"ctx agent --include-handover")
			}
			if strings.Contains(body, "sort by filename") {
				t.Error("ctx-remember still picks the newest handover " +
					"from a listing of .context/handovers/")
			}
			for _, want := range []string{
				"unknown flag: --include-handover",
				"`git branch --show-current`",
			} {
				if !strings.Contains(body, want) {
					t.Errorf("ctx-remember has no fallback for a ctx "+
						"binary older than --include-handover: "+
						"missing %q", want)
				}
			}
		})
	}
}

func TestSkillReference(t *testing.T) {
	refPath := path.Join(
		asset.DirClaudeSkills, "ctx-skill-audit",
		asset.DirReferences,
		"anthropic-best-practices.md",
	)
	content, err := FS.ReadFile(refPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(string(content), "Anthropic") {
		t.Error("anthropic-best-practices.md does not contain 'Anthropic'")
	}
}

func TestListSkillReferences(t *testing.T) {
	refDir := path.Join(
		asset.DirClaudeSkills,
		"ctx-skill-audit",
		asset.DirReferences,
	)
	entries, err := FS.ReadDir(refDir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(entries) == 0 {
		t.Error("returned empty list")
	}

	found := false
	for _, e := range entries {
		if e.Name() == "anthropic-best-practices.md" {
			found = true
			break
		}
	}
	if !found {
		t.Error("missing anthropic-best-practices.md")
	}
}

func TestListSkillReferencesNonexistent(t *testing.T) {
	noRefDir := path.Join(
		asset.DirClaudeSkills,
		"ctx-status",
		asset.DirReferences,
	)
	_, err := FS.ReadDir(noRefDir)
	if err == nil {
		t.Error("expected error for skill without references")
	}
}

// TestPauseSkillsNameSessionSources keeps /ctx-pause and /ctx-resume
// in step with session.ResolveID: the pause skill names every
// session-ID variable ctx reads, so the agent knows where its bare
// `ctx hook pause` takes the session from. Both skills give the
// --session-id route for GitHub Copilot CLI, which sets none, and the
// `--session-id unknown` route for an OpenCode 1 started from another
// tool's shell, whose inherited variable would name the outer session.
func TestPauseSkillsNameSessionSources(t *testing.T) {
	read := func(name string) string {
		content, err := FS.ReadFile(path.Join(
			asset.DirClaudeSkills, name, asset.FileSKILLMd,
		))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		return string(content)
	}
	pause := read("ctx-pause")
	for _, v := range hook.SessionIDEnvVars {
		if !strings.Contains(pause, "`"+v+"`") {
			t.Errorf("ctx-pause does not name %s", v)
		}
	}
	for name, verb := range map[string]string{
		"ctx-pause": "pause", "ctx-resume": "resume",
	} {
		body := read(name)
		if !strings.Contains(body, "Copilot CLI") {
			t.Errorf("%s does not mention Copilot CLI", name)
		}
		for _, id := range []string{"<ID>", "unknown"} {
			cmd := "ctx hook " + verb + " --session-id " + id
			if !strings.Contains(body, cmd) {
				t.Errorf("%s does not give the %q route", name, cmd)
			}
		}
	}
}
