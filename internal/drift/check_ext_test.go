//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package drift

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	cfgDrift "github.com/ActiveMemory/ctx/internal/config/drift"
	cfgHook "github.com/ActiveMemory/ctx/internal/config/hook"
	"github.com/ActiveMemory/ctx/internal/config/marker"
	"github.com/ActiveMemory/ctx/internal/config/token"
	"github.com/ActiveMemory/ctx/internal/steering"
	"github.com/ActiveMemory/ctx/internal/testutil/testctx"
)

// **Validates: Requirements 19.7**

func TestCheckSteeringTools(t *testing.T) {
	tests := []struct {
		name         string
		files        map[string]string // steering file name → content
		wantWarnings int
		wantPassed   bool
	}{
		{
			name:         "no steering directory",
			files:        nil,
			wantWarnings: 0,
			wantPassed:   true,
		},
		{
			name: "valid tool identifiers",
			files: map[string]string{
				"api.md": "---\nname: api\ntools: [claude, cursor, agy, freehand]\n---\nBody\n",
			},
			wantWarnings: 0,
			wantPassed:   true,
		},
		{
			name: "empty tools list (all tools)",
			files: map[string]string{
				"api.md": "---\nname: api\n---\nBody\n",
			},
			wantWarnings: 0,
			wantPassed:   true,
		},
		{
			name: "invalid tool identifier",
			files: map[string]string{
				"api.md": "---\nname: api\ntools: [claude, vscode]\n---\nBody\n",
			},
			wantWarnings: 1,
			wantPassed:   false,
		},
		{
			name: "multiple invalid tools in one file",
			files: map[string]string{
				"api.md": "---\nname: api\ntools: [vscode, neovim]\n---\nBody\n",
			},
			wantWarnings: 2,
			wantPassed:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()

			steeringDir := filepath.Join(tmpDir, ".context", "steering")
			if tt.files != nil {
				if err := os.MkdirAll(steeringDir, 0o755); err != nil {
					t.Fatal(err)
				}
				for name, content := range tt.files {
					if err := os.WriteFile(
						filepath.Join(steeringDir, name),
						[]byte(content), 0o644,
					); err != nil {
						t.Fatal(err)
					}
				}
			}

			writeCtxRC(t, tmpDir, fmt.Sprintf("steering:\n  dir: %s\n", steeringDir))
			testctx.Declare(t, tmpDir)

			report := &Report{
				Warnings:   []Issue{},
				Violations: []Issue{},
				Passed:     []cfgDrift.CheckName{},
			}

			checkSteeringTools(report)

			if len(report.Warnings) != tt.wantWarnings {
				t.Errorf("expected %d warnings, got %d", tt.wantWarnings, len(report.Warnings))
				for _, w := range report.Warnings {
					t.Logf("  warning: %s", w.Message)
				}
			}

			listed := strings.Join(supportedTools, token.CommaSpace)
			for _, w := range report.Warnings {
				if w.Type != cfgDrift.IssueInvalidTool {
					t.Errorf("expected issue type %q, got %q", cfgDrift.IssueInvalidTool, w.Type)
				}
				if !strings.Contains(w.Message, listed) ||
					strings.Contains(w.Message, "%!") {
					t.Errorf("message %q does not list %q", w.Message, listed)
				}
			}

			passed := checkPassed(report, cfgDrift.CheckSteeringTools)
			if passed != tt.wantPassed {
				t.Errorf("expected passed=%v, got passed=%v", tt.wantPassed, passed)
			}
		})
	}
}

func TestCheckHookPerms(t *testing.T) {
	tests := []struct {
		name         string
		setup        func(t *testing.T, hooksDir string)
		wantWarnings int
		wantPassed   bool
	}{
		{
			name:         "no hooks directory",
			setup:        func(_ *testing.T, _ string) {},
			wantWarnings: 0,
			wantPassed:   true,
		},
		{
			name: "all hooks executable",
			setup: func(t *testing.T, hooksDir string) {
				t.Helper()
				dir := filepath.Join(hooksDir, "pre-tool-use")
				mustMkdir(t, dir)
				mustWriteFile(t, filepath.Join(dir, "check.sh"),
					"#!/bin/bash\necho ok", 0o755)
			},
			wantWarnings: 0,
			wantPassed:   true,
		},
		{
			name: "hook missing executable bit",
			setup: func(t *testing.T, hooksDir string) {
				t.Helper()
				dir := filepath.Join(hooksDir, "session-start")
				mustMkdir(t, dir)
				mustWriteFile(t, filepath.Join(dir, "init.sh"),
					"#!/bin/bash\necho ok", 0o644)
			},
			wantWarnings: 1,
			wantPassed:   false,
		},
		{
			name: "mixed executable and non-executable",
			setup: func(t *testing.T, hooksDir string) {
				t.Helper()
				dir := filepath.Join(hooksDir, "post-tool-use")
				mustMkdir(t, dir)
				mustWriteFile(t, filepath.Join(dir, "lint.sh"),
					"#!/bin/bash\necho ok", 0o755)
				mustWriteFile(t, filepath.Join(dir, "broken.sh"),
					"#!/bin/bash\necho ok", 0o644)
			},
			wantWarnings: 1,
			wantPassed:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()

			hooksDir := filepath.Join(tmpDir, ".context", "hooks")
			tt.setup(t, hooksDir)

			writeCtxRC(t, tmpDir, fmt.Sprintf("hooks:\n  dir: %s\n", hooksDir))
			testctx.Declare(t, tmpDir)

			report := &Report{
				Warnings:   []Issue{},
				Violations: []Issue{},
				Passed:     []cfgDrift.CheckName{},
			}

			checkHookPerms(report)

			if len(report.Warnings) != tt.wantWarnings {
				t.Errorf("expected %d warnings, got %d", tt.wantWarnings, len(report.Warnings))
				for _, w := range report.Warnings {
					t.Logf("  warning: %s (file=%s)", w.Message, w.File)
				}
			}

			for _, w := range report.Warnings {
				if w.Type != cfgDrift.IssueHookNoExec {
					t.Errorf("expected issue type %q, got %q", cfgDrift.IssueHookNoExec, w.Type)
				}
			}

			passed := checkPassed(report, cfgDrift.CheckHookPerms)
			if passed != tt.wantPassed {
				t.Errorf("expected passed=%v, got passed=%v", tt.wantPassed, passed)
			}
		})
	}
}

func TestCheckSyncStaleness(t *testing.T) {
	tests := []struct {
		name         string
		setup        func(t *testing.T, tmpDir, steeringDir string)
		wantWarnings int
		wantPassed   bool
	}{
		{
			name:         "no steering files",
			setup:        func(_ *testing.T, _, _ string) {},
			wantWarnings: 0,
			wantPassed:   true,
		},
		{
			name: "synced files up to date",
			setup: func(t *testing.T, tmpDir, steeringDir string) {
				t.Helper()
				// Create a steering file.
				mustMkdir(t, steeringDir)
				mustWriteFile(t, filepath.Join(steeringDir, "api.md"),
					"---\nname: api\ndescription: API rules\ninclusion: always\npriority: 50\n---\nAPI body\n", 0o644)

				// Sync to all tools so all native files are up to date.
				_, err := steering.SyncAll(steeringDir, tmpDir)
				if err != nil {
					t.Fatal(err)
				}
			},
			wantWarnings: 0,
			wantPassed:   true,
		},
		{
			name: "synced file is stale",
			setup: func(t *testing.T, tmpDir, steeringDir string) {
				t.Helper()
				mustMkdir(t, steeringDir)
				mustWriteFile(t, filepath.Join(steeringDir, "api.md"),
					"---\nname: api\ndescription: API rules\ninclusion: always\npriority: 50\n---\nAPI body\n", 0o644)

				// Sync all tools first.
				_, err := steering.SyncAll(steeringDir, tmpDir)
				if err != nil {
					t.Fatal(err)
				}

				// Now modify the source steering file — all synced files become stale.
				mustWriteFile(t, filepath.Join(steeringDir, "api.md"),
					"---\nname: api\ndescription: Updated API rules\ninclusion: always\npriority: 50\n---\nUpdated body\n", 0o644)
			},
			// All 3 syncable tools (cursor, cline, kiro) will report stale.
			wantWarnings: 3,
			wantPassed:   false,
		},
		{
			// The headline fix: steering source exists but was never
			// synced to any tool (e.g. a Claude-only project). With no
			// native outputs on disk, no tool is "in play", so the
			// check stays silent instead of nagging for cursor/cline/
			// kiro outputs the project never wanted.
			name: "unsynced tools are not checked (presence-based)",
			setup: func(t *testing.T, _, steeringDir string) {
				t.Helper()
				mustMkdir(t, steeringDir)
				mustWriteFile(t, filepath.Join(steeringDir, "api.md"),
					"---\nname: api\ndescription: API rules\ninclusion: always\npriority: 50\n---\nAPI body\n", 0o644)
			},
			wantWarnings: 0,
			wantPassed:   true,
		},
		{
			// Only tools with an existing output are checked. Cursor is
			// synced (present) then staled; cline/kiro were never synced
			// (absent) so they are not reported — exactly one warning.
			name: "only synced tools are checked",
			setup: func(t *testing.T, tmpDir, steeringDir string) {
				t.Helper()
				mustMkdir(t, steeringDir)
				mustWriteFile(t, filepath.Join(steeringDir, "api.md"),
					"---\nname: api\ndescription: API rules\ninclusion: always\npriority: 50\n---\nAPI body\n", 0o644)

				if _, err := steering.SyncTool(
					steeringDir, tmpDir, cfgHook.ToolCursor,
				); err != nil {
					t.Fatal(err)
				}

				// Stale the source — only cursor (present) reports.
				mustWriteFile(t, filepath.Join(steeringDir, "api.md"),
					"---\nname: api\ndescription: Updated API rules\ninclusion: always\npriority: 50\n---\nUpdated body\n", 0o644)
			},
			wantWarnings: 1,
			wantPassed:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()

			steeringDir := filepath.Join(tmpDir, ".context", "steering")
			tt.setup(t, tmpDir, steeringDir)

			writeCtxRC(t, tmpDir, fmt.Sprintf("steering:\n  dir: %s\n", steeringDir))
			// Resolver reads $PWD/.context, so the dir must exist before
			// testctx.Declare positions cwd at tmpDir.
			if mkErr := os.MkdirAll(filepath.Join(tmpDir, ".context"), 0o755); mkErr != nil {
				t.Fatalf("mkdir .context: %v", mkErr)
			}
			testctx.Declare(t, tmpDir)

			report := &Report{
				Warnings:   []Issue{},
				Violations: []Issue{},
				Passed:     []cfgDrift.CheckName{},
			}

			checkSyncStaleness(report)

			if len(report.Warnings) != tt.wantWarnings {
				t.Errorf("expected %d warnings, got %d", tt.wantWarnings, len(report.Warnings))
				for _, w := range report.Warnings {
					t.Logf("  warning: %s (file=%s path=%s)", w.Message, w.File, w.Path)
				}
			}

			for _, w := range report.Warnings {
				if w.Type != cfgDrift.IssueStaleSyncFile {
					t.Errorf("expected issue type %q, got %q", cfgDrift.IssueStaleSyncFile, w.Type)
				}
			}

			passed := checkPassed(report, cfgDrift.CheckSyncStaleness)
			if passed != tt.wantPassed {
				t.Errorf("expected passed=%v, got passed=%v", tt.wantPassed, passed)
			}
		})
	}
}

func TestCheckRCTool(t *testing.T) {
	tests := []struct {
		name         string
		rcContent    string
		wantWarnings int
		wantPassed   bool
	}{
		{
			name:         "no tool configured",
			rcContent:    "",
			wantWarnings: 0,
			wantPassed:   true,
		},
		{
			name:         "valid tool",
			rcContent:    "tool: kiro\n",
			wantWarnings: 0,
			wantPassed:   true,
		},
		{
			name:         "valid agy tool",
			rcContent:    "tool: agy\n",
			wantWarnings: 0,
			wantPassed:   true,
		},
		{
			name:         "valid freehand tool",
			rcContent:    "tool: freehand\n",
			wantWarnings: 0,
			wantPassed:   true,
		},
		{
			name:         "invalid tool",
			rcContent:    "tool: vscode\n",
			wantWarnings: 1,
			wantPassed:   false,
		},
		{
			name:         "antigravity alias is not an identifier",
			rcContent:    "tool: antigravity\n",
			wantWarnings: 1,
			wantPassed:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()

			// Under the cwd-anchored model, rc.RC() reads
			// $PWD/.ctxrc only when $PWD/.context/ exists.
			if mkErr := os.MkdirAll(
				filepath.Join(tmpDir, ".context"), 0o700,
			); mkErr != nil {
				t.Fatal(mkErr)
			}

			writeCtxRC(t, tmpDir, tt.rcContent)
			testctx.Declare(t, tmpDir)

			report := &Report{
				Warnings:   []Issue{},
				Violations: []Issue{},
				Passed:     []cfgDrift.CheckName{},
			}

			checkRCTool(report)

			if len(report.Warnings) != tt.wantWarnings {
				t.Errorf("expected %d warnings, got %d", tt.wantWarnings, len(report.Warnings))
				for _, w := range report.Warnings {
					t.Logf("  warning: %s", w.Message)
				}
			}

			listed := strings.Join(supportedTools, token.CommaSpace)
			for _, w := range report.Warnings {
				if w.Type != cfgDrift.IssueInvalidTool {
					t.Errorf("expected issue type %q, got %q", cfgDrift.IssueInvalidTool, w.Type)
				}
				if !strings.Contains(w.Message, listed) ||
					strings.Contains(w.Message, "%!") {
					t.Errorf("message %q does not list %q", w.Message, listed)
				}
			}

			passed := checkPassed(report, cfgDrift.CheckRCTool)
			if passed != tt.wantPassed {
				t.Errorf("expected passed=%v, got passed=%v", tt.wantPassed, passed)
			}
		})
	}
}

func TestCheckAgentsBridge(t *testing.T) {
	bridge := "# Project Context\n\n" +
		marker.CtxStart + "\n@AGENTS.md\n" + marker.CtxEnd + "\n"
	marked := "# Rules\n\n" +
		marker.AgentsStart + "\nctx\n" + marker.AgentsEnd + "\n"
	unmarked := "# Rules\n\nHand-written.\n"
	tests := []struct {
		name         string
		claude       string // CLAUDE.md content; "" means no file
		agents       string // AGENTS.md content; "" means no file
		wantWarnings int
	}{
		{"no CLAUDE.md", "", unmarked, 0},
		{"bridge to a marked AGENTS.md", bridge, marked, 0},
		{"bridge to a missing AGENTS.md", bridge, "", 1},
		{"bridge to an unmarked AGENTS.md", bridge, unmarked, 1},
		{
			"own import outside an old full block",
			"# Mine\n\n@AGENTS.md\n\n" + marker.CtxStart +
				"\nOld full ctx block\n" + marker.CtxEnd + "\n",
			unmarked, 0,
		},
		{"own import without a ctx block", "# Mine\n\n@AGENTS.md\n", unmarked, 1},
		{"inline import", "# Mine\n\nRead @AGENTS.md first.\n", unmarked, 1},
		{"fenced mention", "# Mine\n\n```\n@AGENTS.md\n```\n", unmarked, 0},
		{"commented-out import", "# Mine\n\n<!-- @AGENTS.md -->\n", unmarked, 0},
		{"bridge to an unmarked AGENTS.md, import commented out",
			"# Project Context\n\n" + marker.CtxStart +
				"\n<!--\n@AGENTS.md\n-->\n" + marker.CtxEnd + "\n",
			unmarked, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			mustMkdir(t, filepath.Join(tmpDir, ".context"))
			for name, content := range map[string]string{
				"CLAUDE.md": tt.claude, "AGENTS.md": tt.agents,
			} {
				if content != "" {
					mustWriteFile(t, filepath.Join(tmpDir, name), content, 0o644)
				}
			}
			testctx.Declare(t, tmpDir)

			report := &Report{
				Warnings:   []Issue{},
				Violations: []Issue{},
				Passed:     []cfgDrift.CheckName{},
			}

			checkAgentsBridge(report)

			if len(report.Warnings) != tt.wantWarnings {
				t.Errorf("expected %d warnings, got %d", tt.wantWarnings, len(report.Warnings))
			}
			for _, w := range report.Warnings {
				if w.Type != cfgDrift.IssueBridgeTarget || w.File != "CLAUDE.md" {
					t.Errorf("unexpected warning %+v", w)
				}
			}
			passed := checkPassed(report, cfgDrift.CheckAgentsBridge)
			if passed != (tt.wantWarnings == 0) {
				t.Errorf("passed=%v with %d warnings", passed, len(report.Warnings))
			}
		})
	}
}

// --- helpers ---

func checkPassed(report *Report, check cfgDrift.CheckName) bool {
	for _, p := range report.Passed {
		if p == check {
			return true
		}
	}
	return false
}

func mustMkdir(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatal(err)
	}
}

func mustWriteFile(t *testing.T, path, content string, perm os.FileMode) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), perm); err != nil {
		t.Fatal(err)
	}
}

func writeCtxRC(t *testing.T, dir, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, ".ctxrc"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
