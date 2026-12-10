//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package initialize

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ActiveMemory/ctx/internal/assets"
	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	"github.com/ActiveMemory/ctx/internal/claude"
	coreEntry "github.com/ActiveMemory/ctx/internal/cli/initialize/core/entry"
	cfgClaude "github.com/ActiveMemory/ctx/internal/config/claude"
	"github.com/ActiveMemory/ctx/internal/config/ctx"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	"github.com/ActiveMemory/ctx/internal/config/env"
	"github.com/ActiveMemory/ctx/internal/config/marker"
	errFs "github.com/ActiveMemory/ctx/internal/err/fs"
	errInit "github.com/ActiveMemory/ctx/internal/err/initialize"
)

// TestInitCommand tests the init command creates the .context directory.
func TestInitCommand(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "cli-init-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	origDir, _ := os.Getwd()
	if err = os.Chdir(tmpDir); err != nil {
		t.Fatalf("failed to chdir: %v", err)
	}
	defer func() { _ = os.Chdir(origDir) }()
	t.Setenv("HOME", tmpDir)
	t.Setenv(env.SkipPathCheck, env.True)

	cmd := Cmd()
	cmd.SetArgs([]string{})
	if err = cmd.Execute(); err != nil {
		t.Fatalf("init command failed: %v", err)
	}

	ctxDir := filepath.Join(tmpDir, ".context")
	info, err := os.Stat(ctxDir)
	if err != nil {
		t.Fatalf(".context directory was not created: %v", err)
	}
	if !info.IsDir() {
		t.Fatal(".context should be a directory")
	}

	requiredFiles := []string{
		"CONSTITUTION.md",
		"TASKS.md",
		"DECISIONS.md",
		"CONVENTIONS.md",
		"ARCHITECTURE.md",
	}
	for _, name := range requiredFiles {
		path := filepath.Join(ctxDir, name)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			t.Errorf("required file %s was not created", name)
		}
	}
}

func TestInitCreatesSteeringHooksSkillsDirs(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "cli-init-dirs-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	origDir, _ := os.Getwd()
	if err = os.Chdir(tmpDir); err != nil {
		t.Fatalf("failed to chdir: %v", err)
	}
	defer func() { _ = os.Chdir(origDir) }()
	t.Setenv("HOME", tmpDir)
	t.Setenv(env.SkipPathCheck, env.True)

	cmd := Cmd()
	cmd.SetArgs([]string{})
	if err = cmd.Execute(); err != nil {
		t.Fatalf("init command failed: %v", err)
	}

	for _, sub := range []string{"steering", "hooks", "skills"} {
		dirPath := filepath.Join(tmpDir, ".context", sub)
		info, statErr := os.Stat(dirPath)
		if statErr != nil {
			t.Errorf(".context/%s was not created: %v", sub, statErr)
			continue
		}
		if !info.IsDir() {
			t.Errorf(".context/%s should be a directory", sub)
		}
	}
}

func TestInitSkipsExistingSteeringHooksSkillsDirs(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "cli-init-dirs-exist-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	origDir, _ := os.Getwd()
	if err = os.Chdir(tmpDir); err != nil {
		t.Fatalf("failed to chdir: %v", err)
	}
	defer func() { _ = os.Chdir(origDir) }()
	t.Setenv("HOME", tmpDir)
	t.Setenv(env.SkipPathCheck, env.True)

	// Pre-create the directories with a marker file inside each.
	for _, sub := range []string{"steering", "hooks", "skills"} {
		dirPath := filepath.Join(tmpDir, ".context", sub)
		if mkErr := os.MkdirAll(dirPath, 0755); mkErr != nil {
			t.Fatalf("failed to pre-create %s: %v", sub, mkErr)
		}
		marker := filepath.Join(dirPath, "marker.txt")
		if wErr := os.WriteFile(marker, []byte("keep"), 0644); wErr != nil {
			t.Fatalf("failed to write marker in %s: %v", sub, wErr)
		}
	}

	// No --reset needed: pre-existing subdirs without essential files
	// are not "populated" — init scaffolds the templates without
	// touching the marker files.
	cmd := Cmd()
	cmd.SetArgs([]string{})
	if err = cmd.Execute(); err != nil {
		t.Fatalf("init command failed: %v", err)
	}

	// Verify directories still exist and marker files are preserved.
	for _, sub := range []string{"steering", "hooks", "skills"} {
		marker := filepath.Join(tmpDir, ".context", sub, "marker.txt")
		content, readErr := os.ReadFile(marker)
		if readErr != nil {
			t.Errorf(".context/%s/marker.txt was lost: %v", sub, readErr)
			continue
		}
		if string(content) != "keep" {
			t.Errorf(".context/%s/marker.txt content changed", sub)
		}
	}
}

func TestInitMergeInsertsAfterH1(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "cli-init-merge-h1-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	origDir, _ := os.Getwd()
	if err = os.Chdir(tmpDir); err != nil {
		t.Fatalf("failed to chdir: %v", err)
	}
	defer func() { _ = os.Chdir(origDir) }()
	t.Setenv("HOME", tmpDir)
	t.Setenv(env.SkipPathCheck, env.True)

	existingContent := "# My Amazing Project\n\n" +
		"This is the project description.\n\n" +
		"## Build Instructions\n\nRun make build.\n"
	if err = os.WriteFile("CLAUDE.md", []byte(existingContent), 0600); err != nil {
		t.Fatalf("failed to create CLAUDE.md: %v", err)
	}

	initCmd := Cmd()
	initCmd.SetArgs([]string{"--merge"})
	if err = initCmd.Execute(); err != nil {
		t.Fatalf("init failed: %v", err)
	}

	content, err := os.ReadFile("CLAUDE.md")
	if err != nil {
		t.Fatalf("failed to read CLAUDE.md: %v", err)
	}
	contentStr := string(content)

	if !strings.HasPrefix(contentStr, "# My Amazing Project") {
		t.Error("H1 heading should remain at the start")
	}
	ctxIdx := strings.Index(contentStr, "ctx:context")
	buildIdx := strings.Index(contentStr, "## Build Instructions")
	if ctxIdx == -1 {
		t.Fatal("ctx:context marker not found")
	}
	if buildIdx == -1 {
		t.Fatal("Build Instructions section not found")
	}
	if ctxIdx > buildIdx {
		t.Error("ctx content should appear before Build Instructions, not after")
	}
	if !strings.Contains(contentStr, "Run make build") {
		t.Error("original content was lost")
	}
	if strings.Contains(contentStr, "# Project Context") {
		t.Error("merge should insert only the ctx block, not the template heading")
	}
}

func TestInitMergeInsertsAtTopWhenNoH1(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "cli-init-merge-no-h1-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	origDir, _ := os.Getwd()
	if err = os.Chdir(tmpDir); err != nil {
		t.Fatalf("failed to chdir: %v", err)
	}
	defer func() { _ = os.Chdir(origDir) }()
	t.Setenv("HOME", tmpDir)
	t.Setenv(env.SkipPathCheck, env.True)

	existingContent := "## Build Instructions\n\nRun make build.\n\n" +
		"## Testing\n\nRun make test.\n"
	if err = os.WriteFile("CLAUDE.md", []byte(existingContent), 0600); err != nil {
		t.Fatalf("failed to create CLAUDE.md: %v", err)
	}

	initCmd := Cmd()
	initCmd.SetArgs([]string{"--merge"})
	if err = initCmd.Execute(); err != nil {
		t.Fatalf("init failed: %v", err)
	}

	content, err := os.ReadFile("CLAUDE.md")
	if err != nil {
		t.Fatalf("failed to read CLAUDE.md: %v", err)
	}
	contentStr := string(content)

	ctxIdx := strings.Index(contentStr, "ctx:context")
	buildIdx := strings.Index(contentStr, "## Build Instructions")
	if ctxIdx == -1 {
		t.Fatal("ctx:context marker not found")
	}
	if buildIdx == -1 {
		t.Fatal("Build Instructions section not found")
	}
	if ctxIdx > buildIdx {
		t.Error("ctx content should appear at top, before Build Instructions")
	}
	if !strings.Contains(contentStr, "Run make test") {
		t.Error("original content was lost")
	}
}

func TestInitCreatesPermissions(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "cli-init-perms-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	origDir, _ := os.Getwd()
	if err = os.Chdir(tmpDir); err != nil {
		t.Fatalf("failed to chdir: %v", err)
	}
	defer func() { _ = os.Chdir(origDir) }()
	t.Setenv("HOME", tmpDir)
	t.Setenv(env.SkipPathCheck, env.True)

	cmd := Cmd()
	cmd.SetArgs([]string{})
	if err = cmd.Execute(); err != nil {
		t.Fatalf("init command failed: %v", err)
	}

	settingsPath := filepath.Join(tmpDir, ".claude", "settings.local.json")
	content, err := os.ReadFile(filepath.Clean(settingsPath))
	if err != nil {
		t.Fatalf("failed to read settings.local.json: %v", err)
	}

	var settings claude.Settings
	if err := json.Unmarshal(content, &settings); err != nil {
		t.Fatalf("failed to parse settings.local.json: %v", err)
	}

	permSet := make(map[string]bool)
	for _, p := range settings.Permissions.Allow {
		permSet[p] = true
	}
	requiredPerms := []string{
		"Bash(ctx:*)", "Skill(ctx-agent)",
		"Skill(ctx-learning-add)",
	}
	for _, p := range requiredPerms {
		if !permSet[p] {
			t.Errorf("missing required permission: %s", p)
		}
	}

	denySet := make(map[string]bool)
	for _, d := range settings.Permissions.Deny {
		denySet[d] = true
	}
	if !denySet["Bash(sudo *)"] {
		t.Error("missing deny rule: Bash(sudo *)")
	}
	if !denySet["Bash(git push *)"] {
		t.Error("missing deny rule: Bash(git push *)")
	}
}

func TestInitMergesPermissions(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "cli-init-merge-perms-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	origDir, _ := os.Getwd()
	if err = os.Chdir(tmpDir); err != nil {
		t.Fatalf("failed to chdir: %v", err)
	}
	defer func() { _ = os.Chdir(origDir) }()
	t.Setenv("HOME", tmpDir)
	t.Setenv(env.SkipPathCheck, env.True)

	if err = os.MkdirAll(".claude", 0750); err != nil {
		t.Fatalf("failed to create .claude: %v", err)
	}

	existingSettings := claude.Settings{
		Permissions: claude.PermissionsConfig{
			Allow: []string{"Bash(git status:*)", "Bash(make build:*)", "Bash(ctx:*)"},
			Deny:  []string{"Bash(custom-block *)"},
		},
	}
	existingJSON, _ := json.MarshalIndent(existingSettings, "", "  ")
	settingsPath := ".claude/settings.local.json"
	if err = os.WriteFile(settingsPath, existingJSON, 0600); err != nil {
		t.Fatalf("failed to write settings: %v", err)
	}

	cmd := Cmd()
	cmd.SetArgs([]string{})
	if err = cmd.Execute(); err != nil {
		t.Fatalf("init command failed: %v", err)
	}

	content, err := os.ReadFile(".claude/settings.local.json")
	if err != nil {
		t.Fatalf("failed to read settings: %v", err)
	}

	var settings claude.Settings
	if err := json.Unmarshal(content, &settings); err != nil {
		t.Fatalf("failed to parse settings: %v", err)
	}

	permSet := make(map[string]bool)
	for _, p := range settings.Permissions.Allow {
		permSet[p] = true
	}
	if !permSet["Bash(git status:*)"] {
		t.Error("existing permission 'Bash(git status:*)' was removed")
	}
	if !permSet["Skill(ctx-agent)"] {
		t.Error("missing new permission 'Skill(ctx-agent)'")
	}

	denySet := make(map[string]bool)
	for _, d := range settings.Permissions.Deny {
		denySet[d] = true
	}
	if !denySet["Bash(custom-block *)"] {
		t.Error("existing deny rule 'Bash(custom-block *)' was removed")
	}
	if !denySet["Bash(sudo *)"] {
		t.Error("missing default deny rule 'Bash(sudo *)'")
	}
}

func TestInitWithExistingClaudeMdWithCtxMarker(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "cli-init-existing-claude-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	origDir, _ := os.Getwd()
	if err = os.Chdir(tmpDir); err != nil {
		t.Fatalf("failed to chdir: %v", err)
	}
	defer func() { _ = os.Chdir(origDir) }()
	t.Setenv("HOME", tmpDir)
	t.Setenv(env.SkipPathCheck, env.True)

	existingContent := "# My Project\n\n" +
		"This is my existing CLAUDE.md content.\n\n" +
		"<!-- ctx:context -->\nOld ctx content here\n" +
		"<!-- ctx:end -->\n\n## Custom Section\n\n" +
		"Some custom content here.\n"
	if err = os.WriteFile("CLAUDE.md", []byte(existingContent), 0600); err != nil {
		t.Fatalf("failed to create CLAUDE.md: %v", err)
	}

	initCmd := Cmd()
	initCmd.SetArgs([]string{})
	if err = initCmd.Execute(); err != nil {
		t.Fatalf("init failed: %v", err)
	}

	content, err := os.ReadFile("CLAUDE.md")
	if err != nil {
		t.Fatalf("failed to read CLAUDE.md: %v", err)
	}
	if !strings.Contains(string(content), "ctx:context") {
		t.Error("CLAUDE.md missing ctx:context marker")
	}
	if !strings.Contains(string(content), "Custom Section") {
		t.Error("CLAUDE.md lost custom section")
	}
}

func TestCmd_Flags(t *testing.T) {
	cmd := Cmd()
	if cmd == nil {
		t.Fatal("Cmd() returned nil")
	}
	if cmd.Use != "init" {
		t.Errorf("Cmd().Use = %q, want %q", cmd.Use, "init")
	}
	flags := []string{"reset", "minimal", "merge"}
	for _, f := range flags {
		if cmd.Flags().Lookup(f) == nil {
			t.Errorf("missing --%s flag", f)
		}
	}
	if cmd.Flags().Lookup("force") != nil {
		t.Error("--force flag should be retired (replaced by --reset)")
	}
	if cmd.Flags().ShorthandLookup("m") == nil {
		t.Error("missing -m shorthand for --minimal")
	}
}

func TestRunInit_Minimal(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "ctx-init-minimal-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	origDir, _ := os.Getwd()
	if err = os.Chdir(tmpDir); err != nil {
		t.Fatalf("failed to chdir: %v", err)
	}
	defer func() { _ = os.Chdir(origDir) }()
	t.Setenv("HOME", tmpDir)
	t.Setenv(env.SkipPathCheck, env.True)

	cmd := Cmd()
	cmd.SetArgs([]string{"--minimal"})
	if err = cmd.Execute(); err != nil {
		t.Fatalf("init --minimal failed: %v", err)
	}

	for _, name := range ctx.FilesRequired {
		path := filepath.Join(".context", name)
		if _, err := os.Stat(path); err != nil {
			t.Errorf("required file %s missing with --minimal: %v", name, err)
		}
	}

	glossaryPath := filepath.Join(".context", ctx.Glossary)
	if _, err := os.Stat(glossaryPath); err == nil {
		t.Error("GLOSSARY.md should not exist with --minimal")
	}
}

// TestRunInit_RefuseWhenPopulated verifies that a second init
// against an already-initialized .context/ refuses with
// errInit.ErrContextPopulated rather than silently overwriting.
// This is the regression guard for the 2026-04-25 incident
// (specs/future-complete/ctx-init-overwrite-safety.md). The
// refusal names --merge, the non-destructive upgrade.
func TestRunInit_RefuseWhenPopulated(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "ctx-init-refuse-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	origDir, _ := os.Getwd()
	if err = os.Chdir(tmpDir); err != nil {
		t.Fatalf("failed to chdir: %v", err)
	}
	defer func() { _ = os.Chdir(origDir) }()
	t.Setenv("HOME", tmpDir)
	t.Setenv(env.SkipPathCheck, env.True)

	cmd := Cmd()
	cmd.SetArgs([]string{})
	if err = cmd.Execute(); err != nil {
		t.Fatalf("first init failed: %v", err)
	}

	// Mark TASKS.md so we can prove it survives the refused second init.
	tasksPath := filepath.Join(".context", ctx.Task)
	originalTasks, readErr := os.ReadFile(tasksPath)
	if readErr != nil {
		t.Fatalf("read TASKS.md before refusal: %v", readErr)
	}
	sentinel := make([]byte, 0, len(originalTasks)+50)
	sentinel = append(sentinel, originalTasks...)
	sentinel = append(sentinel, []byte("\n# CURATED USER CONTENT — must survive\n")...)
	if writeErr := os.WriteFile(filepath.Clean(tasksPath), sentinel, 0o644); writeErr != nil { //nolint:gosec // test temp file
		t.Fatalf("write sentinel: %v", writeErr)
	}

	cmd2 := Cmd()
	cmd2.SetArgs([]string{})
	err = cmd2.Execute()
	if err == nil {
		t.Fatal("second init without --reset must refuse, got nil error")
	}
	if !errors.Is(err, errInit.ErrContextPopulated) {
		t.Errorf("got %v, want errInit.ErrContextPopulated", err)
	}
	if !strings.Contains(err.Error(), "ctx init --merge") {
		t.Errorf("refusal should name the --merge upgrade: %v", err)
	}

	got, readErr := os.ReadFile(tasksPath)
	if readErr != nil {
		t.Fatalf("read TASKS.md after refusal: %v", readErr)
	}
	if !strings.Contains(string(got), "CURATED USER CONTENT") {
		t.Error("refused init must not modify TASKS.md")
	}
}

// TestRunInit_ResetRequiresInteractive verifies that --reset
// refuses when --caller is set (the editor / scripted entry
// point gate). Reset is destructive; only real terminal sessions
// may invoke it. --merge keeps every knowledge file, so it runs
// from an editor without a prompt.
func TestRunInit_ResetRequiresInteractive(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "ctx-init-reset-tty-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	origDir, _ := os.Getwd()
	if err = os.Chdir(tmpDir); err != nil {
		t.Fatalf("failed to chdir: %v", err)
	}
	defer func() { _ = os.Chdir(origDir) }()
	t.Setenv("HOME", tmpDir)
	t.Setenv(env.SkipPathCheck, env.True)

	cmd := Cmd()
	cmd.SetArgs([]string{})
	if err = cmd.Execute(); err != nil {
		t.Fatalf("first init failed: %v", err)
	}

	cmd2 := Cmd()
	cmd2.SetArgs([]string{"--reset", "--caller", "vscode"})
	err = cmd2.Execute()
	if err == nil {
		t.Fatal("--reset with --caller must refuse, got nil error")
	}
	if !errors.Is(err, errInit.ErrResetRequiresInteractive) {
		t.Errorf("got %v, want errInit.ErrResetRequiresInteractive", err)
	}

	cmd3 := Cmd()
	cmd3.SetIn(strings.NewReader(""))
	cmd3.SetArgs([]string{"--merge", "--caller", "vscode"})
	if err = cmd3.Execute(); err != nil {
		t.Errorf("--merge with --caller must not need a terminal: %v", err)
	}
}

// TestRunInit_ResetWithConfirmationBacksUp verifies the happy
// path: --reset prompts, accepts y, copies every file it is about
// to overwrite into a timestamped .backup-init-* subdirectory,
// then scaffolds fresh templates. The backup of an AGENTS.md whose
// outdated block it refreshes lands in the same directory.
func TestRunInit_ResetWithConfirmationBacksUp(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "ctx-init-reset-ok-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	origDir, _ := os.Getwd()
	if err = os.Chdir(tmpDir); err != nil {
		t.Fatalf("failed to chdir: %v", err)
	}
	defer func() { _ = os.Chdir(origDir) }()
	t.Setenv("HOME", tmpDir)
	t.Setenv(env.SkipPathCheck, env.True)

	cmd := Cmd()
	cmd.SetArgs([]string{})
	if err = cmd.Execute(); err != nil {
		t.Fatalf("first init failed: %v", err)
	}

	tasksPath := filepath.Join(".context", ctx.Task)
	curated := []byte("# Curated tasks before reset\n")
	if writeErr := os.WriteFile(tasksPath, curated, 0o644); writeErr != nil {
		t.Fatalf("write curated TASKS.md: %v", writeErr)
	}

	// Reset overwrites more than the essential files: knowledge
	// files outside ctx.FilesRequired and the entry templates must
	// land in the backup too.
	entryPaths, entryErr := coreEntry.TemplatePaths()
	if entryErr != nil || len(entryPaths) == 0 {
		t.Fatalf("list entry templates: %v", entryErr)
	}
	alsoCurated := []string{ctx.Learning, entryPaths[0]}
	for _, name := range alsoCurated {
		path := filepath.Join(".context", name)
		if writeErr := os.WriteFile(path, curated, 0o644); writeErr != nil {
			t.Fatalf("write curated %s: %v", name, writeErr)
		}
	}
	// An outdated AGENTS.md block is refreshed by --reset; its backup
	// joins the snapshot in the same per-run directory.
	outdated := "# P\n\n" + marker.AgentsStart + "\nOld agents block\n" +
		marker.AgentsEnd + "\n"
	if writeErr := os.WriteFile(
		"AGENTS.md", []byte(outdated), 0o644,
	); writeErr != nil {
		t.Fatalf("write outdated AGENTS.md: %v", writeErr)
	}

	var out bytes.Buffer
	cmd2 := Cmd()
	cmd2.SetOut(&out)
	cmd2.SetIn(strings.NewReader("y\n"))
	cmd2.SetArgs([]string{"--reset"})
	if err = cmd2.Execute(); err != nil {
		t.Fatalf("init --reset failed: %v", err)
	}
	for _, name := range alsoCurated {
		line := fmt.Sprintf(
			desc.Text(text.DescKeyWriteInitResetPromptFile), name,
		)
		if !strings.Contains(out.String(), line) {
			t.Errorf("reset prompt does not list %s", name)
		}
	}

	// CONSTITUTION must be scaffolded (templates landed).
	if _, statErr := os.Stat(filepath.Join(".context", ctx.Constitution)); statErr != nil {
		t.Error("CONSTITUTION.md missing after reset")
	}

	// One backup directory must contain the curated TASKS.md and the
	// outdated AGENTS.md.
	agentsBaks := initBackups(t, "AGENTS.md")
	if len(agentsBaks) != 1 {
		t.Fatalf("want one AGENTS.md backup, got %v", agentsBaks)
	}
	if bak, _ := os.ReadFile(agentsBaks[0]); string(bak) != outdated {
		t.Errorf("the AGENTS.md backup does not hold the original: %q", bak)
	}
	runDirs, _ := filepath.Glob(filepath.Join(".context", ".backup-init-*"))
	if len(runDirs) != 1 {
		t.Errorf("want one backup directory per run, got %v", runDirs)
	}
	entries, readErr := os.ReadDir(".context")
	if readErr != nil {
		t.Fatalf("read .context: %v", readErr)
	}
	var foundBackup bool
	for _, e := range entries {
		if !e.IsDir() || !strings.HasPrefix(e.Name(), ".backup-init-") {
			continue
		}
		foundBackup = true
		backedUp, backupErr := os.ReadFile(filepath.Join(
			".context", e.Name(), ctx.Task,
		))
		if backupErr != nil {
			t.Errorf("read backup TASKS.md: %v", backupErr)
			continue
		}
		if !strings.Contains(string(backedUp), "Curated tasks before reset") {
			t.Error("backup did not preserve curated content")
		}
		for _, name := range alsoCurated {
			data, dataErr := os.ReadFile(
				filepath.Join(".context", e.Name(), name),
			)
			if dataErr != nil || !bytes.Equal(data, curated) {
				t.Errorf("backup missing curated %s: %v", name, dataErr)
			}
		}
	}
	if !foundBackup {
		t.Error("--reset must create .backup-init-<ISO>/ before overwriting")
	}
}

// TestRunInit_ResetDeclinedNoChanges verifies that answering 'n'
// at the --reset prompt aborts cleanly: no backup is written
// and the existing files are left untouched.
func TestRunInit_ResetDeclinedNoChanges(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "ctx-init-reset-n-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	origDir, _ := os.Getwd()
	if err = os.Chdir(tmpDir); err != nil {
		t.Fatalf("failed to chdir: %v", err)
	}
	defer func() { _ = os.Chdir(origDir) }()
	t.Setenv("HOME", tmpDir)
	t.Setenv(env.SkipPathCheck, env.True)

	cmd := Cmd()
	cmd.SetArgs([]string{})
	if err = cmd.Execute(); err != nil {
		t.Fatalf("first init failed: %v", err)
	}

	tasksPath := filepath.Join(".context", ctx.Task)
	curated := []byte("# Curated tasks must not be touched\n")
	if writeErr := os.WriteFile(tasksPath, curated, 0o644); writeErr != nil {
		t.Fatalf("write curated TASKS.md: %v", writeErr)
	}

	cmd2 := Cmd()
	cmd2.SetIn(strings.NewReader("n\n"))
	cmd2.SetArgs([]string{"--reset"})
	if err = cmd2.Execute(); err != nil {
		t.Fatalf("init --reset declined returned error: %v", err)
	}

	got, readErr := os.ReadFile(tasksPath)
	if readErr != nil {
		t.Fatalf("read TASKS.md: %v", readErr)
	}
	if !strings.Contains(string(got), "Curated tasks must not be touched") {
		t.Error("declined reset must not modify TASKS.md")
	}

	entries, _ := os.ReadDir(".context")
	for _, e := range entries {
		if e.IsDir() && strings.HasPrefix(e.Name(), ".backup-init-") {
			t.Errorf("declined reset must not create backup, found %s", e.Name())
		}
	}
}

// TestRunInit_ResetWithoutEssentialFilesBacksUp verifies that
// --reset also prompts and backs up when none of the essential
// files exists: any file it overwrites gets a copy first.
func TestRunInit_ResetWithoutEssentialFilesBacksUp(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "ctx-init-reset-bare-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	origDir, _ := os.Getwd()
	if err = os.Chdir(tmpDir); err != nil {
		t.Fatalf("failed to chdir: %v", err)
	}
	defer func() { _ = os.Chdir(origDir) }()
	t.Setenv("HOME", tmpDir)
	t.Setenv(env.SkipPathCheck, env.True)

	if err = os.Mkdir(".context", 0o755); err != nil {
		t.Fatalf("mkdir .context: %v", err)
	}
	curated := []byte("# Curated learnings before reset\n")
	learnings := filepath.Join(".context", ctx.Learning)
	if err = os.WriteFile(learnings, curated, 0o644); err != nil {
		t.Fatalf("write curated LEARNINGS.md: %v", err)
	}

	cmd := Cmd()
	cmd.SetIn(strings.NewReader("y\n"))
	cmd.SetArgs([]string{"--reset"})
	if err = cmd.Execute(); err != nil {
		t.Fatalf("init --reset failed: %v", err)
	}

	backups, _ := filepath.Glob(
		filepath.Join(".context", ".backup-init-*", ctx.Learning),
	)
	if len(backups) != 1 {
		t.Fatalf("want one backup of %s, got %v", ctx.Learning, backups)
	}
	data, readErr := os.ReadFile(backups[0])
	if readErr != nil || !bytes.Equal(data, curated) {
		t.Errorf("backup of %s differs: %v", ctx.Learning, readErr)
	}
}

// TestRunInit_ResetEntryTemplateListError verifies that --reset
// stops before prompting when the entry templates cannot be
// listed. --minimal keeps the catalog listing off the embedded
// FS, so the entry template listing is the first read to fail.
func TestRunInit_ResetEntryTemplateListError(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "ctx-init-reset-list-err-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	origDir, _ := os.Getwd()
	if err = os.Chdir(tmpDir); err != nil {
		t.Fatalf("failed to chdir: %v", err)
	}
	defer func() { _ = os.Chdir(origDir) }()
	t.Setenv("HOME", tmpDir)
	t.Setenv(env.SkipPathCheck, env.True)

	if err = os.Mkdir(".context", 0o755); err != nil {
		t.Fatalf("mkdir .context: %v", err)
	}
	tasks := filepath.Join(".context", ctx.Task)
	if err = os.WriteFile(tasks, []byte("# Tasks\n"), 0o644); err != nil {
		t.Fatalf("write TASKS.md: %v", err)
	}

	cmd := Cmd()
	cmd.SetIn(strings.NewReader("y\n"))
	cmd.SetArgs([]string{"--reset", "--minimal"})

	orig := assets.FS
	defer func() { assets.FS = orig }()
	assets.FS = embed.FS{} // empty FS: the entry templates cannot be listed

	_, listErr := coreEntry.TemplatePaths()
	want := errInit.DeployList(text.DescKeyErrPromptListEntryTemplates, listErr)
	if err = cmd.Execute(); err == nil || err.Error() != want.Error() {
		t.Fatalf("want %v, got %v", want, err)
	}
	backups, _ := filepath.Glob(filepath.Join(".context", ".backup-init-*"))
	if len(backups) != 0 {
		t.Errorf("failed reset must not create a backup, found %v", backups)
	}
}

func TestRunInit_Merge(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "ctx-init-merge-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	origDir, _ := os.Getwd()
	if err = os.Chdir(tmpDir); err != nil {
		t.Fatalf("failed to chdir: %v", err)
	}
	defer func() { _ = os.Chdir(origDir) }()
	t.Setenv("HOME", tmpDir)
	t.Setenv(env.SkipPathCheck, env.True)

	mdContent := "# My Project\n\nExisting.\n"
	if err = os.WriteFile(cfgClaude.Md, []byte(mdContent), 0600); err != nil {
		t.Fatal(err)
	}

	cmd := Cmd()
	cmd.SetArgs([]string{"--merge"})
	if err = cmd.Execute(); err != nil {
		t.Fatalf("init --merge failed: %v", err)
	}

	content, _ := os.ReadFile(cfgClaude.Md)
	if !strings.Contains(string(content), "My Project") {
		t.Error("original content lost with --merge")
	}
}

// TestInitScaffoldsFoundationSteeringFiles verifies that
// `ctx init` (without --no-steering-init) populates
// .context/steering/ with the four foundation files, each
// containing the inline inclusion-mode guidance comment.
func TestInitScaffoldsFoundationSteeringFiles(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "cli-init-steering-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	origDir, _ := os.Getwd()
	if err = os.Chdir(tmpDir); err != nil {
		t.Fatalf("failed to chdir: %v", err)
	}
	defer func() { _ = os.Chdir(origDir) }()
	t.Setenv("HOME", tmpDir)
	t.Setenv(env.SkipPathCheck, env.True)

	cmd := Cmd()
	cmd.SetArgs([]string{})
	if err = cmd.Execute(); err != nil {
		t.Fatalf("init command failed: %v", err)
	}

	steeringDir := filepath.Join(tmpDir, ".context", "steering")
	foundationFiles := []string{
		"product.md", "tech.md",
		"structure.md", "workflow.md",
	}

	for _, name := range foundationFiles {
		path := filepath.Join(steeringDir, name)
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			t.Errorf("%s was not created: %v", name, readErr)
			continue
		}
		if !strings.Contains(string(data), "inclusion: always") {
			t.Errorf("%s missing inclusion: always frontmatter", name)
		}
		if !strings.Contains(string(data), "This is a ctx steering file") {
			t.Errorf("%s missing inline mode guidance comment", name)
		}
	}
}

// TestInitNoSteeringInitFlagSkipsScaffold verifies that
// --no-steering-init suppresses foundation file scaffolding
// while still creating the empty directory.
func TestInitNoSteeringInitFlagSkipsScaffold(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "cli-init-no-steering-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	origDir, _ := os.Getwd()
	if err = os.Chdir(tmpDir); err != nil {
		t.Fatalf("failed to chdir: %v", err)
	}
	defer func() { _ = os.Chdir(origDir) }()
	t.Setenv("HOME", tmpDir)
	t.Setenv(env.SkipPathCheck, env.True)

	cmd := Cmd()
	cmd.SetArgs([]string{"--no-steering-init"})
	if err = cmd.Execute(); err != nil {
		t.Fatalf("init --no-steering-init failed: %v", err)
	}

	steeringDir := filepath.Join(tmpDir, ".context", "steering")
	info, statErr := os.Stat(steeringDir)
	if statErr != nil || !info.IsDir() {
		t.Errorf(".context/steering should still be created")
	}
	entries, readErr := os.ReadDir(steeringDir)
	if readErr != nil {
		t.Fatalf("failed to read steering dir: %v", readErr)
	}
	if len(entries) != 0 {
		t.Errorf(
			"expected empty steering dir with --no-steering-init, got %d entries",
			len(entries),
		)
	}
}

// Note: the former TestRunInit_EnvCwdMismatch_* tests have been
// removed. Under the cwd-anchored resolution model
// (spec: specs/cwd-anchored-context.md) init always targets
// `$PWD/.context/`; the env-vs-cwd mismatch class can no longer
// occur. The mismatch guard (envmatch package and ErrEnvCwdMismatch
// sentinel) was deleted in the same change.

// TestInitCreatesAgentsMdAndClaudeBridge verifies that a fresh init
// writes the ctx instructions into AGENTS.md and leaves CLAUDE.md as
// an @AGENTS.md import, so the instructions live in AGENTS.md alone.
func TestInitCreatesAgentsMdAndClaudeBridge(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "cli-init-agents-md-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	origDir, _ := os.Getwd()
	if err = os.Chdir(tmpDir); err != nil {
		t.Fatalf("failed to chdir: %v", err)
	}
	defer func() { _ = os.Chdir(origDir) }()
	t.Setenv("HOME", tmpDir)
	t.Setenv(env.SkipPathCheck, env.True)

	initCmd := Cmd()
	initCmd.SetArgs([]string{})
	if err = initCmd.Execute(); err != nil {
		t.Fatalf("init failed: %v", err)
	}

	agents, err := os.ReadFile("AGENTS.md")
	if err != nil {
		t.Fatalf("AGENTS.md not created: %v", err)
	}
	agentsStr := string(agents)
	for _, want := range []string{
		marker.AgentsStart, marker.AgentsEnd, "ctx system bootstrap",
	} {
		if !strings.Contains(agentsStr, want) {
			t.Errorf("AGENTS.md missing %q", want)
		}
	}

	claudeMd, err := os.ReadFile("CLAUDE.md")
	if err != nil {
		t.Fatalf("CLAUDE.md not created: %v", err)
	}
	claudeStr := string(claudeMd)
	for _, want := range []string{
		marker.CtxStart, marker.CtxEnd, "\n@AGENTS.md\n",
	} {
		if !strings.Contains(claudeStr, want) {
			t.Errorf("CLAUDE.md missing %q", want)
		}
	}
	if strings.Contains(claudeStr, "ctx system bootstrap") {
		t.Error("CLAUDE.md should import AGENTS.md, not repeat its instructions")
	}
}

// TestInitMergeAgentsMdInsertsAfterH1 verifies that --merge inserts
// the ctx block into an existing AGENTS.md right after its H1 and
// keeps the rest of the file intact, mirroring the CLAUDE.md merge.
func TestInitMergeAgentsMdInsertsAfterH1(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "cli-init-agents-merge-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	origDir, _ := os.Getwd()
	if err = os.Chdir(tmpDir); err != nil {
		t.Fatalf("failed to chdir: %v", err)
	}
	defer func() { _ = os.Chdir(origDir) }()
	t.Setenv("HOME", tmpDir)
	t.Setenv(env.SkipPathCheck, env.True)

	existingContent := "# My Amazing Project\n\n" +
		"This is the project description.\n\n" +
		"## Build Instructions\n\nRun make build.\n"
	if err = os.WriteFile("AGENTS.md", []byte(existingContent), 0600); err != nil {
		t.Fatalf("failed to create AGENTS.md: %v", err)
	}

	initCmd := Cmd()
	initCmd.SetArgs([]string{"--merge"})
	if err = initCmd.Execute(); err != nil {
		t.Fatalf("init failed: %v", err)
	}

	content, err := os.ReadFile("AGENTS.md")
	if err != nil {
		t.Fatalf("failed to read AGENTS.md: %v", err)
	}
	contentStr := string(content)

	if !strings.HasPrefix(contentStr, "# My Amazing Project") {
		t.Error("H1 heading should remain at the start")
	}
	ctxIdx := strings.Index(contentStr, marker.AgentsStart)
	buildIdx := strings.Index(contentStr, "## Build Instructions")
	if ctxIdx == -1 {
		t.Fatal("ctx:agents marker not found")
	}
	if buildIdx == -1 {
		t.Fatal("Build Instructions section not found")
	}
	if ctxIdx > buildIdx {
		t.Error("ctx content should appear before Build Instructions, not after")
	}
	if !strings.Contains(contentStr, "Run make build") {
		t.Error("original content was lost")
	}
	if strings.Contains(contentStr, "# Project Context") {
		t.Error("merge should insert only the ctx block, not the template heading")
	}
	if _, statErr := os.Stat("CLAUDE.md"); statErr != nil {
		t.Errorf("CLAUDE.md bridge not created alongside AGENTS.md: %v", statErr)
	}
}

// TestInitExistingAgentsMdWithMarkersUntouched verifies that an
// AGENTS.md already carrying a ctx block (for example one deployed by
// ctx setup codex) is left alone unless --merge or --reset is given,
// that an outdated block is reported as such, and that CLAUDE.md gets
// no bridge to the outdated block.
func TestInitExistingAgentsMdWithMarkersUntouched(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "cli-init-agents-existing-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	origDir, _ := os.Getwd()
	if err = os.Chdir(tmpDir); err != nil {
		t.Fatalf("failed to chdir: %v", err)
	}
	defer func() { _ = os.Chdir(origDir) }()
	t.Setenv("HOME", tmpDir)
	t.Setenv(env.SkipPathCheck, env.True)

	existingContent := "# My Project\n\n" +
		marker.AgentsStart + "\nOld agents block\n" + marker.AgentsEnd +
		"\n\n## Custom Section\n\nSome custom content here.\n"
	if err = os.WriteFile("AGENTS.md", []byte(existingContent), 0600); err != nil {
		t.Fatalf("failed to create AGENTS.md: %v", err)
	}

	var out bytes.Buffer
	initCmd := Cmd()
	initCmd.SetOut(&out)
	initCmd.SetArgs([]string{})
	if err = initCmd.Execute(); err != nil {
		t.Fatalf("init failed: %v", err)
	}

	content, err := os.ReadFile("AGENTS.md")
	if err != nil {
		t.Fatalf("failed to read AGENTS.md: %v", err)
	}
	contentStr := string(content)
	if contentStr != existingContent {
		t.Errorf("AGENTS.md changed without --merge:\n%s", contentStr)
	}
	outdated := fmt.Sprintf(
		desc.Text(text.DescKeyWriteInitCtxContentOutdated), "AGENTS.md",
	)
	if !strings.Contains(out.String(), outdated) {
		t.Errorf("missing %q in output:\n%s", outdated, out.String())
	}
	if !strings.Contains(contentStr, "Old agents block") {
		t.Error("existing ctx block was replaced without --reset")
	}
	if !strings.Contains(contentStr, "Custom Section") {
		t.Error("AGENTS.md lost custom section")
	}
	if strings.Contains(contentStr, "ctx system bootstrap") {
		t.Error("template merged into a file that already has ctx markers")
	}
	// No CLAUDE.md bridge to the outdated block.
	if _, statErr := os.Lstat(cfgClaude.Md); !os.IsNotExist(statErr) {
		t.Errorf("CLAUDE.md written for an outdated AGENTS.md: %v", statErr)
	}
	skipped := fmt.Sprintf(desc.Text(text.DescKeyWriteInitBridgeSkipped),
		cfgClaude.Md, "AGENTS.md")
	if !strings.Contains(out.String(), skipped) {
		t.Errorf("missing %q in output:\n%s", skipped, out.String())
	}
}

// initBackups returns the copies of the root file name that init
// wrote to its per-run .context/.backup-init-*/ directories, as
// <name>.bak, and fails the test if any backup landed in the project
// root or kept an instruction file's name (an agent that opens a
// file in that directory would load it as live instructions).
func initBackups(t *testing.T, name string) []string {
	t.Helper()
	if baks, _ := filepath.Glob("*.bak"); len(baks) != 0 {
		t.Errorf("backups written to the project root: %v", baks)
	}
	for _, md := range []string{"AGENTS.md", cfgClaude.Md} {
		if kept, _ := filepath.Glob(
			filepath.Join(".context", ".backup-init-*", md),
		); len(kept) != 0 {
			t.Errorf("backup keeps an instruction file name: %v", kept)
		}
	}
	found, _ := filepath.Glob(
		filepath.Join(".context", ".backup-init-*", name+".bak"),
	)
	return found
}

// TestInitMergeRefreshesOutdatedAgentsBlock verifies that --merge
// replaces an outdated AGENTS.md ctx block with the current one after
// a single backup to the run's .context/.backup-init-*/ directory,
// names that backup in its output, and keeps the text outside the
// markers.
func TestInitMergeRefreshesOutdatedAgentsBlock(t *testing.T) {
	tmpDir := t.TempDir()
	t.Chdir(tmpDir)
	t.Setenv("HOME", tmpDir)
	t.Setenv(env.SkipPathCheck, env.True)

	existing := "# My Project\n\n" +
		marker.AgentsStart + "\nOld agents block\n" + marker.AgentsEnd +
		"\n\n## Custom Section\n\nSome custom content here.\n"
	if writeErr := os.WriteFile(
		"AGENTS.md", []byte(existing), 0o600,
	); writeErr != nil {
		t.Fatalf("failed to create AGENTS.md: %v", writeErr)
	}

	var out bytes.Buffer
	initCmd := Cmd()
	initCmd.SetOut(&out)
	initCmd.SetArgs([]string{"--merge"})
	if execErr := initCmd.Execute(); execErr != nil {
		t.Fatalf("init --merge failed: %v", execErr)
	}

	content, readErr := os.ReadFile("AGENTS.md")
	if readErr != nil {
		t.Fatalf("failed to read AGENTS.md: %v", readErr)
	}
	contentStr := string(content)
	if strings.Contains(contentStr, "Old agents block") ||
		!strings.Contains(contentStr, "ctx system bootstrap") {
		t.Errorf("outdated ctx block was not refreshed:\n%s", contentStr)
	}
	if !strings.HasPrefix(contentStr, "# My Project") ||
		!strings.Contains(contentStr, "Some custom content here.") {
		t.Errorf("text outside the markers was lost:\n%s", contentStr)
	}
	baks := initBackups(t, "AGENTS.md")
	if len(baks) != 1 {
		t.Fatalf("want one AGENTS.md backup, got %v", baks)
	}
	if bak, _ := os.ReadFile(baks[0]); string(bak) != existing {
		t.Error("the AGENTS.md backup does not hold the original file")
	}
	notice := fmt.Sprintf(desc.Text(text.DescKeyWriteInitBackup), baks[0])
	if !strings.Contains(out.String(), notice) {
		t.Errorf("missing %q in output:\n%s", notice, out.String())
	}
}

// TestInitMergeDropsStrayTitle verifies that init --merge leaves one
// H1 in a file an earlier ctx wrote its whole LF template into, title
// included: an AGENTS.md the former `ctx setup agents|codex --write`
// appended testdata/setup-agents-md.md to (byte for byte what it
// wrote) and a CLAUDE.md the former init merged its template into
// below the file's H1. The user's own lines, the H1 with or without
// text below it, are LF or CRLF; either
// way every line of the result, the user's H1 included, ends the way
// the user's lines do, and a second run changes neither file.
func TestInitMergeDropsStrayTitle(t *testing.T) {
	fixture, fixtureErr := os.ReadFile(
		filepath.Join("testdata", "setup-agents-md.md"),
	)
	if fixtureErr != nil {
		t.Fatal(fixtureErr)
	}
	// The former ctx wrote LF; a checkout may have converted it.
	setupAgents := strings.ReplaceAll(string(fixture), "\r\n", "\n")
	title := "# Project Context"
	for _, tc := range []struct{ name, nl, user string }{
		{"LF user lines", "\n", "# My Project\n\nBuild with make.\n"},
		{"CRLF user lines", "\r\n",
			"# My Project\r\n\r\nBuild with make.\r\n"},
		{"LF H1 only", "\n", "# My Project\n"},
		{"CRLF H1 only", "\r\n", "# My Project\r\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			t.Chdir(tmpDir)
			t.Setenv("HOME", tmpDir)
			t.Setenv(env.SkipPathCheck, env.True)

			nl := tc.nl
			// The former setup writer: the file, a newline, the
			// template.
			agents := tc.user + "\n" + setupAgents
			// The former init merge: the H1, a newline, the
			// template, a newline, the rest of the file.
			claudeMd := "# My Project" + nl + nl + "\n" + title + "\n\n" +
				marker.CtxStart + "\nOld full instructions\n" +
				marker.CtxEnd + "\n" + "\n" + "Notes for Claude." + nl
			for name, content := range map[string]string{
				"AGENTS.md": agents, cfgClaude.Md: claudeMd,
			} {
				if writeErr := os.WriteFile(
					name, []byte(content), 0o600,
				); writeErr != nil {
					t.Fatal(writeErr)
				}
			}

			initCmd := Cmd()
			initCmd.SetArgs([]string{"--merge"})
			if execErr := initCmd.Execute(); execErr != nil {
				t.Fatalf("init --merge failed: %v", execErr)
			}

			gotAgents, _ := os.ReadFile("AGENTS.md")
			agentsStr := string(gotAgents)
			if strings.Contains(agentsStr, title) ||
				!strings.HasPrefix(agentsStr,
					tc.user+nl+marker.AgentsStart) ||
				!strings.Contains(agentsStr, "ctx system bootstrap") {
				t.Errorf("AGENTS.md keeps a second H1 or lost text:\n%q",
					agentsStr)
			}
			gotClaude, _ := os.ReadFile(cfgClaude.Md)
			claudeStr := string(gotClaude)
			if strings.Contains(claudeStr, title) ||
				!strings.HasPrefix(claudeStr,
					"# My Project"+nl+nl+marker.CtxStart) ||
				!strings.HasSuffix(claudeStr, nl+"@AGENTS.md"+nl+
					marker.CtxEnd+nl+nl+"Notes for Claude."+nl) {
				t.Errorf("CLAUDE.md keeps a second H1 or lost text:\n%q",
					claudeStr)
			}
			for name, s := range map[string]string{
				"AGENTS.md": agentsStr, cfgClaude.Md: claudeStr,
			} {
				want := 0
				if nl == "\r\n" {
					want = strings.Count(s, "\n")
				}
				if got := strings.Count(s, "\r\n"); got != want {
					t.Errorf("%s: %d CRLF line endings, want %d:\n%q",
						name, got, want, s)
				}
			}

			again := Cmd()
			again.SetArgs([]string{"--merge"})
			if execErr := again.Execute(); execErr != nil {
				t.Fatalf("second init --merge failed: %v", execErr)
			}
			for name, want := range map[string]string{
				"AGENTS.md": agentsStr, cfgClaude.Md: claudeStr,
			} {
				if got, _ := os.ReadFile(name); string(got) != want {
					t.Errorf("second run changed %s:\n%q", name, got)
				}
			}
		})
	}
}

// TestInitMergeKeepsCRLF verifies that init --merge keeps CRLF root
// files CRLF: the block inserted into a hand-written AGENTS.md, the
// bridge that replaces an old CLAUDE.md block and the primer that
// replaces an edited GETTING_STARTED.md all end their lines in CRLF,
// each original is backed up byte for byte, and a second run finds
// every file current and backs nothing up.
func TestInitMergeKeepsCRLF(t *testing.T) {
	tmpDir := t.TempDir()
	t.Chdir(tmpDir)
	t.Setenv("HOME", tmpDir)
	t.Setenv(env.SkipPathCheck, env.True)

	toCRLF := func(s string) string {
		return strings.ReplaceAll(s, "\n", "\r\n")
	}
	originals := map[string]string{
		"AGENTS.md": toCRLF("# Team rules\n\nHand-written.\n"),
		cfgClaude.Md: toCRLF("# My Project\n\n" + marker.CtxStart +
			"\nOld full instructions\n" + marker.CtxEnd +
			"\n\n## Notes\n\nKEEP-ME\n"),
		"GETTING_STARTED.md": toCRLF("# Our onboarding\n\nTeam steps.\n"),
	}
	for name, content := range originals {
		if err := os.WriteFile(name, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	initRun := func() string {
		var out bytes.Buffer
		c := Cmd()
		c.SetOut(&out)
		c.SetArgs([]string{"--merge"})
		if execErr := c.Execute(); execErr != nil {
			t.Fatalf("init --merge failed: %v", execErr)
		}
		return out.String()
	}

	initRun()
	for name, original := range originals {
		got, readErr := os.ReadFile(name)
		if readErr != nil {
			t.Fatal(readErr)
		}
		s := string(got)
		if s == original {
			t.Errorf("%s was not updated", name)
		}
		if strings.Count(s, "\n") != strings.Count(s, "\r\n") {
			t.Errorf("%s has LF line endings after the merge:\n%q", name, s)
		}
		baks := initBackups(t, name)
		if len(baks) != 1 {
			t.Errorf("want one %s backup, got %v", name, baks)
			continue
		}
		if bak, _ := os.ReadFile(baks[0]); string(bak) != original {
			t.Errorf("the %s backup differs from the original: %q", name, bak)
		}
	}
	agents, _ := os.ReadFile("AGENTS.md")
	claudeMd, _ := os.ReadFile(cfgClaude.Md)
	if !strings.Contains(string(agents), "Hand-written.") ||
		!strings.Contains(string(claudeMd), "\r\n@AGENTS.md\r\n") ||
		!strings.Contains(string(claudeMd), "KEEP-ME") {
		t.Errorf("merged files lost content:\n%q\n%q", agents, claudeMd)
	}

	out := initRun()
	for _, line := range []string{
		"AGENTS.md (ctx content exists",
		cfgClaude.Md + " (ctx content exists",
		"GETTING_STARTED.md (exists, skipped)",
	} {
		if !strings.Contains(out, line) {
			t.Errorf("second run should report %q:\n%s", line, out)
		}
	}
	if strings.Contains(out, "(backup)") {
		t.Errorf("second run backed up a current file:\n%s", out)
	}
}

// TestRunInit_MergeUpgradesPopulatedContext verifies the
// non-destructive upgrade of an initialized project: init --merge
// keeps every knowledge file and entry template byte-identical,
// creates AGENTS.md, turns an old full CLAUDE.md block into the
// @AGENTS.md bridge after backing up CLAUDE.md, and only CLAUDE.md,
// to the run's gitignored .context/.backup-init-*/ directory, and
// changes nothing when run again.
func TestRunInit_MergeUpgradesPopulatedContext(t *testing.T) {
	tmpDir := t.TempDir()
	t.Chdir(tmpDir)
	t.Setenv("HOME", tmpDir)
	t.Setenv(env.SkipPathCheck, env.True)

	first := Cmd()
	first.SetArgs([]string{})
	if execErr := first.Execute(); execErr != nil {
		t.Fatalf("first init failed: %v", execErr)
	}

	// Curate every knowledge file and entry template.
	mds, _ := filepath.Glob(filepath.Join(".context", "*.md"))
	tpls, _ := filepath.Glob(filepath.Join(".context", "templates", "*"))
	if len(mds) == 0 || len(tpls) == 0 {
		t.Fatalf("first init left nothing to curate: %v %v", mds, tpls)
	}
	curated := map[string]string{}
	for _, p := range append(mds, tpls...) {
		data, readErr := os.ReadFile(p)
		if readErr != nil {
			t.Fatal(readErr)
		}
		curated[p] = string(data) + "\nCURATED " + p + "\n"
		if writeErr := os.WriteFile(
			p, []byte(curated[p]), 0o600,
		); writeErr != nil {
			t.Fatal(writeErr)
		}
	}

	// A project set up by an older release: CLAUDE.md holds the
	// full instructions and there is no AGENTS.md.
	oldClaude := "# My Project\n\n" + marker.CtxStart +
		"\nOld full instructions: run ctx system bootstrap\n" +
		marker.CtxEnd + "\n\n## Notes\n\nKEEP-ME\n"
	if writeErr := os.WriteFile(
		cfgClaude.Md, []byte(oldClaude), 0o600,
	); writeErr != nil {
		t.Fatal(writeErr)
	}
	if rmErr := os.Remove("AGENTS.md"); rmErr != nil {
		t.Fatal(rmErr)
	}

	upgrade := Cmd()
	upgrade.SetArgs([]string{"--merge"})
	if execErr := upgrade.Execute(); execErr != nil {
		t.Fatalf("init --merge on a populated context failed: %v", execErr)
	}

	for p, want := range curated {
		if got, readErr := os.ReadFile(p); readErr != nil || string(got) != want {
			t.Errorf("%s changed by init --merge", p)
		}
	}
	// The run's backup directory holds the CLAUDE.md backup and
	// nothing else: no snapshot of the knowledge files.
	baks := initBackups(t, cfgClaude.Md)
	if len(baks) != 1 {
		t.Fatalf("want one CLAUDE.md backup, got %v", baks)
	}
	if bak, _ := os.ReadFile(baks[0]); string(bak) != oldClaude {
		t.Errorf("the CLAUDE.md backup does not hold the original: %q", bak)
	}
	backedUp, _ := filepath.Glob(
		filepath.Join(".context", ".backup-init-*", "*"),
	)
	if len(backedUp) != 1 {
		t.Errorf("init --merge backed up more than CLAUDE.md: %v", backedUp)
	}
	// The backup directory is gitignored, so `git add -A` after an
	// upgrade does not pick the backups up.
	ignore, ignoreErr := os.ReadFile(".gitignore")
	if ignoreErr != nil || !slices.Contains(
		strings.Split(string(ignore), "\n"), ".context/.backup-init-*",
	) {
		t.Errorf(".gitignore does not ignore the backups (%v):\n%s",
			ignoreErr, ignore)
	}
	agents, agentsErr := os.ReadFile("AGENTS.md")
	if agentsErr != nil || !strings.Contains(string(agents), marker.AgentsEnd) {
		t.Fatalf("AGENTS.md not created with a ctx block: %v", agentsErr)
	}
	claudeMd, _ := os.ReadFile(cfgClaude.Md)
	claudeStr := string(claudeMd)
	if !strings.Contains(claudeStr, "\n@AGENTS.md\n") ||
		strings.Contains(claudeStr, "Old full instructions") ||
		!strings.HasPrefix(claudeStr, "# My Project") ||
		!strings.Contains(claudeStr, "KEEP-ME") {
		t.Errorf("CLAUDE.md block not turned into the bridge:\n%s", claudeStr)
	}
	if rmErr := os.RemoveAll(filepath.Dir(baks[0])); rmErr != nil {
		t.Fatal(rmErr)
	}

	// A second run finds both blocks current: no write, no backup.
	var out bytes.Buffer
	again := Cmd()
	again.SetOut(&out)
	again.SetArgs([]string{"--merge"})
	if execErr := again.Execute(); execErr != nil {
		t.Fatalf("second init --merge failed: %v", execErr)
	}
	for _, name := range []string{"AGENTS.md", cfgClaude.Md} {
		if !strings.Contains(out.String(), name+" (ctx content exists") {
			t.Errorf("second run should skip the current %s:\n%s",
				name, out.String())
		}
	}
	if dirs, _ := filepath.Glob(
		filepath.Join(".context", ".backup-init-*"),
	); len(dirs) != 0 || len(initBackups(t, "*")) != 0 {
		t.Errorf("re-running --merge wrote backups: %v", dirs)
	}
}

// TestRunInit_MergeBacksUpEditedGettingStarted verifies that init
// --merge backs up a GETTING_STARTED.md the user edited to the run's
// .context/.backup-init-*/ directory before it restores the primer,
// leaves a current primer alone whatever its line endings, restores
// an edited CRLF primer with CRLF line endings, and warns when the
// primer cannot be rewritten.
func TestRunInit_MergeBacksUpEditedGettingStarted(t *testing.T) {
	tmpDir := t.TempDir()
	t.Chdir(tmpDir)
	t.Setenv("HOME", tmpDir)
	t.Setenv(env.SkipPathCheck, env.True)

	initRun := func(args ...string) string {
		var out bytes.Buffer
		c := Cmd()
		c.SetOut(&out)
		c.SetArgs(args)
		if execErr := c.Execute(); execErr != nil {
			t.Fatalf("init %v failed: %v", args, execErr)
		}
		return out.String()
	}

	initRun()
	primer, readErr := os.ReadFile("GETTING_STARTED.md")
	if readErr != nil {
		t.Fatalf("GETTING_STARTED.md not written: %v", readErr)
	}
	const userText = "# Our onboarding\n\nTeam-specific steps.\n"
	if writeErr := os.WriteFile(
		"GETTING_STARTED.md", []byte(userText), 0o600,
	); writeErr != nil {
		t.Fatal(writeErr)
	}

	initRun("--merge")
	baks := initBackups(t, "GETTING_STARTED.md")
	if len(baks) != 1 {
		t.Fatalf("want one GETTING_STARTED.md backup, got %v", baks)
	}
	if bak, _ := os.ReadFile(baks[0]); string(bak) != userText {
		t.Errorf("the backup does not hold the user text: %q", bak)
	}
	if got, _ := os.ReadFile("GETTING_STARTED.md"); string(got) != string(primer) {
		t.Error("GETTING_STARTED.md should hold the primer again")
	}
	if rmErr := os.RemoveAll(filepath.Dir(baks[0])); rmErr != nil {
		t.Fatal(rmErr)
	}

	// A current primer is left alone, CRLF line endings included.
	if out := initRun("--merge"); !strings.Contains(
		out, "GETTING_STARTED.md (exists, skipped)",
	) {
		t.Errorf("second run should skip the current primer:\n%s", out)
	}
	crlf := strings.ReplaceAll(string(primer), "\n", "\r\n")
	if writeErr := os.WriteFile(
		"GETTING_STARTED.md", []byte(crlf), 0o600,
	); writeErr != nil {
		t.Fatal(writeErr)
	}
	initRun("--merge")
	if baks = initBackups(t, "GETTING_STARTED.md"); len(baks) != 0 {
		t.Errorf("re-runs backed up an unchanged primer: %v", baks)
	}

	// An edited CRLF primer is restored with CRLF line endings.
	if writeErr := os.WriteFile("GETTING_STARTED.md", []byte(
		strings.ReplaceAll(userText, "\n", "\r\n"),
	), 0o600); writeErr != nil {
		t.Fatal(writeErr)
	}
	initRun("--merge")
	if got, _ := os.ReadFile("GETTING_STARTED.md"); string(got) != crlf {
		t.Errorf("an edited CRLF primer should be restored with CRLF: %q",
			got)
	}
	if baks = initBackups(t, "GETTING_STARTED.md"); len(baks) != 1 {
		t.Fatalf("want one GETTING_STARTED.md backup, got %v", baks)
	}
	if rmErr := os.RemoveAll(filepath.Dir(baks[0])); rmErr != nil {
		t.Fatal(rmErr)
	}

	// An edited primer that cannot be rewritten is reported, not
	// silently kept.
	primerPath := filepath.Join(tmpDir, "GETTING_STARTED.md")
	if writeErr := os.WriteFile(
		primerPath, []byte(userText), 0o600,
	); writeErr != nil {
		t.Fatal(writeErr)
	}
	if chmodErr := os.Chmod(primerPath, 0o400); chmodErr != nil {
		t.Fatal(chmodErr)
	}
	t.Cleanup(func() { _ = os.Chmod(primerPath, 0o600) })
	f, probeErr := os.OpenFile("GETTING_STARTED.md", os.O_WRONLY, 0)
	if probeErr == nil {
		_ = f.Close()
		t.Skip("a read-only file is still writable here")
	}
	want := fmt.Sprintf(desc.Text(text.DescKeyWriteInitWarnNonFatal),
		"GETTING_STARTED.md", errFs.FileWrite("GETTING_STARTED.md", probeErr))
	if out := initRun("--merge"); !strings.Contains(out, want) {
		t.Errorf("missing %q in output:\n%s", want, out)
	}
	if got, _ := os.ReadFile(primerPath); string(got) != userText {
		t.Errorf("read-only primer changed: %q", got)
	}
}

// TestInitRefusesLinkedOrIrregularRootFiles verifies that init
// --merge never writes through a symlinked or irregular AGENTS.md,
// CLAUDE.md or GETTING_STARTED.md: the file is left unchanged and the
// non-fatal warning names it. A refused AGENTS.md gets no CLAUDE.md
// bridge, and the skip says AGENTS.md was not updated. A hard link is
// a regular file and is merged as usual, but a CLAUDE.md that is the
// same file as AGENTS.md never gets a bridge that imports itself.
func TestInitRefusesLinkedOrIrregularRootFiles(t *testing.T) {
	outside := t.TempDir()
	shared := filepath.Join(outside, "shared.md")
	sharedContent := "# Shared rules\n\nUsed by many repos.\n"
	if err := os.WriteFile(shared, []byte(sharedContent), 0600); err != nil {
		t.Fatal(err)
	}
	noBridge := func(t *testing.T) {
		t.Helper()
		if _, err := os.Lstat(cfgClaude.Md); !os.IsNotExist(err) {
			t.Errorf("CLAUDE.md bridge written for a refused AGENTS.md: %v", err)
		}
	}

	tests := []struct {
		name    string
		refused string // the root file the warning names, if any
		setup   func(t *testing.T) error
		check   func(t *testing.T)
	}{
		{
			name:    "CLAUDE.md symlinked to AGENTS.md",
			refused: "CLAUDE.md",
			setup: func(t *testing.T) error {
				if err := os.WriteFile(
					"AGENTS.md", []byte("# My Project\n\nRules.\n"), 0600,
				); err != nil {
					t.Fatal(err)
				}
				return os.Symlink("AGENTS.md", "CLAUDE.md")
			},
			check: func(t *testing.T) {
				got, err := os.ReadFile("AGENTS.md")
				if err != nil {
					t.Fatal(err)
				}
				if strings.Contains(string(got), marker.CtxStart) {
					t.Errorf("bridge written through the link:\n%s", got)
				}
				if !strings.Contains(string(got), marker.AgentsStart) {
					t.Error("AGENTS.md itself should still be merged")
				}
			},
		},
		{
			name:    "AGENTS.md symlinked outside the project",
			refused: "AGENTS.md",
			setup: func(t *testing.T) error {
				return os.Symlink(shared, "AGENTS.md")
			},
			check: func(t *testing.T) {
				got, err := os.ReadFile(shared)
				if err != nil {
					t.Fatal(err)
				}
				if string(got) != sharedContent {
					t.Errorf("file outside the project was modified:\n%s", got)
				}
				noBridge(t)
			},
		},
		{
			name:    "dangling AGENTS.md symlink",
			refused: "AGENTS.md",
			setup: func(t *testing.T) error {
				return os.Symlink(filepath.Join(outside, "new.md"), "AGENTS.md")
			},
			check: func(t *testing.T) {
				_, err := os.Stat(filepath.Join(outside, "new.md"))
				if err == nil {
					t.Error("init created a file outside the project")
				}
				noBridge(t)
			},
		},
		{
			name:    "directory named AGENTS.md",
			refused: "AGENTS.md",
			setup: func(t *testing.T) error {
				return os.Mkdir("AGENTS.md", 0750)
			},
			check: func(t *testing.T) {
				info, err := os.Lstat("AGENTS.md")
				if err != nil || !info.IsDir() {
					t.Errorf("the AGENTS.md directory was replaced: %v", err)
				}
				noBridge(t)
			},
		},
		{
			name:    "AGENTS.md symlinked to CLAUDE.md",
			refused: "AGENTS.md",
			setup: func(t *testing.T) error {
				if err := os.WriteFile(
					"CLAUDE.md", []byte("# Mine\n\nClaude notes.\n"), 0600,
				); err != nil {
					t.Fatal(err)
				}
				return os.Symlink("CLAUDE.md", "AGENTS.md")
			},
			check: func(t *testing.T) {
				got, err := os.ReadFile("CLAUDE.md")
				if err != nil {
					t.Fatal(err)
				}
				if string(got) != "# Mine\n\nClaude notes.\n" {
					t.Errorf("CLAUDE.md changed (it would import itself):\n%s", got)
				}
			},
		},
		{
			name:    "GETTING_STARTED.md symlinked outside the project",
			refused: "GETTING_STARTED.md",
			setup: func(t *testing.T) error {
				return os.Symlink(shared, "GETTING_STARTED.md")
			},
			check: func(t *testing.T) {
				got, err := os.ReadFile(shared)
				if err != nil {
					t.Fatal(err)
				}
				if string(got) != sharedContent {
					t.Errorf("file outside the project was modified:\n%s", got)
				}
				if baks := initBackups(t, "GETTING_STARTED.md"); len(baks) != 0 {
					t.Errorf("refused GETTING_STARTED.md backed up: %v", baks)
				}
			},
		},
		{
			name:    "dangling GETTING_STARTED.md symlink",
			refused: "GETTING_STARTED.md",
			setup: func(t *testing.T) error {
				return os.Symlink(
					filepath.Join(outside, "primer.md"), "GETTING_STARTED.md",
				)
			},
			check: func(t *testing.T) {
				_, err := os.Stat(filepath.Join(outside, "primer.md"))
				if err == nil {
					t.Error("init created a file outside the project")
				}
			},
		},
		{
			name: "CLAUDE.md hard-linked to AGENTS.md",
			setup: func(t *testing.T) error {
				if err := os.WriteFile(
					"AGENTS.md", []byte("# My Project\n\nRules.\n"), 0600,
				); err != nil {
					t.Fatal(err)
				}
				return os.Link("AGENTS.md", "CLAUDE.md")
			},
			check: func(t *testing.T) {
				got, err := os.ReadFile("AGENTS.md")
				if err != nil {
					t.Fatal(err)
				}
				if !strings.Contains(string(got), marker.AgentsStart) {
					t.Error("AGENTS.md itself should still be merged")
				}
				if strings.Contains(string(got), marker.CtxStart) {
					t.Errorf("AGENTS.md imports itself through the link:\n%s", got)
				}
			},
		},
		{
			name: "hard-linked AGENTS.md",
			setup: func(t *testing.T) error {
				if err := os.WriteFile(
					"rules.md", []byte("# My Project\n\nRules.\n"), 0600,
				); err != nil {
					t.Fatal(err)
				}
				return os.Link("rules.md", "AGENTS.md")
			},
			check: func(t *testing.T) {
				got, err := os.ReadFile("AGENTS.md")
				if err != nil {
					t.Fatal(err)
				}
				if !strings.Contains(string(got), marker.AgentsStart) {
					t.Error("a hard link is a regular file and should be merged")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			t.Chdir(tmpDir)
			t.Setenv("HOME", tmpDir)
			t.Setenv(env.SkipPathCheck, env.True)
			if err := tt.setup(t); err != nil {
				t.Skipf("cannot create test file layout here: %v", err)
			}

			var out bytes.Buffer
			initCmd := Cmd()
			initCmd.SetOut(&out)
			initCmd.SetArgs([]string{"--merge"})
			if err := initCmd.Execute(); err != nil {
				t.Fatalf("init failed: %v", err)
			}
			for _, name := range []string{
				"AGENTS.md", "CLAUDE.md", "GETTING_STARTED.md",
			} {
				want := name == tt.refused
				got := strings.Contains(
					out.String(), errFs.NotRegularFile(name).Error(),
				)
				if got != want {
					t.Errorf("not-regular warning for %s: got %v, want %v\n%s",
						name, got, want, out.String())
				}
			}
			// A refused AGENTS.md was not updated; it may well hold the
			// ctx block, so the skip names no missing block and no
			// --merge remedy.
			unmanaged := fmt.Sprintf(
				desc.Text(text.DescKeyWriteInitBridgeSkippedUnmanaged),
				cfgClaude.Md, "AGENTS.md")
			noBlock := fmt.Sprintf(
				desc.Text(text.DescKeyWriteInitBridgeSkipped),
				cfgClaude.Md, "AGENTS.md")
			refusedAgents := tt.refused == "AGENTS.md"
			if strings.Contains(out.String(), unmanaged) != refusedAgents {
				t.Errorf("%q printed: want %v\n%s",
					unmanaged, refusedAgents, out.String())
			}
			if refusedAgents && strings.Contains(out.String(), noBlock) {
				t.Errorf("refused AGENTS.md reported as missing its block:\n%s",
					out.String())
			}
			tt.check(t)
		})
	}
}

// TestInitPromptsShareInput verifies that answers piped to the
// back-to-back init prompts (the --reset confirmation, then the
// AGENTS.md and CLAUDE.md merge prompts) each reach their own
// prompt. A bufio.Reader per prompt buffered the later answers and
// dropped them, so the next prompt read EOF.
func TestInitPromptsShareInput(t *testing.T) {
	cases := []struct {
		name      string
		populated bool
		args      []string
		answers   string
	}{
		{"merge prompts", false, []string{}, "y\ny\n"},
		{"reset then merge prompts", true, []string{"--reset"}, "y\ny\ny\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			t.Chdir(tmpDir)
			t.Setenv("HOME", tmpDir)
			t.Setenv(env.SkipPathCheck, env.True)

			if tc.populated {
				first := Cmd()
				first.SetArgs([]string{})
				if err := first.Execute(); err != nil {
					t.Fatalf("first init failed: %v", err)
				}
			}
			for _, name := range []string{"AGENTS.md", cfgClaude.Md} {
				body := "# Notes\n\nHand-written " + name + " text.\n"
				if err := os.WriteFile(name, []byte(body), 0600); err != nil {
					t.Fatalf("failed to write %s: %v", name, err)
				}
			}

			initCmd := Cmd()
			initCmd.SetIn(strings.NewReader(tc.answers))
			initCmd.SetArgs(tc.args)
			if err := initCmd.Execute(); err != nil {
				t.Fatalf("init failed: %v", err)
			}

			for name, start := range map[string]string{
				"AGENTS.md":  marker.AgentsStart,
				cfgClaude.Md: marker.CtxStart,
			} {
				content, readErr := os.ReadFile(name)
				if readErr != nil {
					t.Fatalf("failed to read %s: %v", name, readErr)
				}
				if !strings.Contains(string(content), start) {
					t.Errorf(
						"%s not merged: its answer never reached the prompt",
						name,
					)
				}
				if !strings.Contains(string(content), "Hand-written") {
					t.Errorf("%s lost its hand-written text", name)
				}
			}
		})
	}
}

// TestInitMergePromptsDifferPerFile verifies that the interactive
// merge asks a file-specific question for AGENTS.md and for CLAUDE.md,
// in that order, so two prompts in a row are never identical.
func TestInitMergePromptsDifferPerFile(t *testing.T) {
	tmpDir := t.TempDir()
	t.Chdir(tmpDir)
	t.Setenv("HOME", tmpDir)
	t.Setenv(env.SkipPathCheck, env.True)

	for _, name := range []string{"AGENTS.md", cfgClaude.Md} {
		body := []byte("# Mine\n\nHand-written notes.\n")
		if err := os.WriteFile(name, body, 0600); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}

	var out bytes.Buffer
	initCmd := Cmd()
	initCmd.SetIn(strings.NewReader("y\ny\n"))
	initCmd.SetOut(&out)
	initCmd.SetErr(&out)
	initCmd.SetArgs([]string{})
	if err := initCmd.Execute(); err != nil {
		t.Fatalf("init failed: %v", err)
	}

	agentsPrompt := desc.Text(text.DescKeyInitConfirmAgents)
	claudePrompt := desc.Text(text.DescKeyInitConfirmClaude)
	if agentsPrompt == claudePrompt {
		t.Fatal("AGENTS.md and CLAUDE.md share one prompt text")
	}
	got := out.String()
	agentsIdx := strings.Index(got, agentsPrompt)
	claudeIdx := strings.Index(got, claudePrompt)
	if agentsIdx == -1 || claudeIdx == -1 {
		t.Fatalf("missing a merge prompt in output:\n%s", got)
	}
	if agentsIdx > claudeIdx {
		t.Error("AGENTS.md prompt should come before the CLAUDE.md prompt")
	}
}

// TestInitSkipsBridgeWithoutAgentsBlock verifies that CLAUDE.md gets
// no @AGENTS.md bridge when AGENTS.md ends up without the current ctx
// block: the user declined its merge, also after confirming --reset,
// a --caller run skipped it without asking, or --merge could not
// refresh an outdated block in a read-only AGENTS.md. CLAUDE.md is
// left byte-identical, with no backup, and the skip is reported.
// Only a declined or skipped merge is told to run ctx init --merge:
// under --merge that advice would loop, so the failed write gets
// the "was not updated" notice instead.
func TestInitSkipsBridgeWithoutAgentsBlock(t *testing.T) {
	oldClaude := "# My Project\n\n" + marker.CtxStart +
		"\nOld full instructions\n" + marker.CtxEnd + "\n"
	handWritten := "# Team rules\n\nHand-written.\n"
	outdated := "# Team rules\n\n" + marker.AgentsStart +
		"\nOld agents block\n" + marker.AgentsEnd + "\n"
	cases := []struct {
		name     string
		args     []string
		answers  string
		agents   string // existing AGENTS.md
		readOnly bool   // AGENTS.md cannot be written
		claude   string // existing CLAUDE.md; "" means none
		notice   string // text key of the expected skip notice
	}{
		{"declined merge prompt", []string{}, "n\n",
			handWritten, false, "", text.DescKeyWriteInitBridgeSkipped},
		{"reset confirmed, merge declined", []string{"--reset"}, "y\nn\n",
			handWritten, false, oldClaude, text.DescKeyWriteInitBridgeSkipped},
		{"caller set, no prompt", []string{"--caller", "vscode"}, "y\n",
			handWritten, false, "", text.DescKeyWriteInitBridgeSkipped},
		{"outdated block not refreshed", []string{"--merge"}, "",
			outdated, true, oldClaude,
			text.DescKeyWriteInitBridgeSkippedUnmanaged},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			t.Chdir(tmpDir)
			t.Setenv("HOME", tmpDir)
			t.Setenv(env.SkipPathCheck, env.True)

			if tc.claude != "" {
				// A populated context: --reset asks to confirm, and
				// --merge upgrades it.
				first := Cmd()
				first.SetArgs([]string{})
				if err := first.Execute(); err != nil {
					t.Fatalf("first init failed: %v", err)
				}
				if err := os.WriteFile(
					cfgClaude.Md, []byte(tc.claude), 0600,
				); err != nil {
					t.Fatal(err)
				}
			}
			agentsPath := filepath.Join(tmpDir, "AGENTS.md")
			if err := os.WriteFile(
				agentsPath, []byte(tc.agents), 0600,
			); err != nil {
				t.Fatal(err)
			}
			if tc.readOnly {
				if err := os.Chmod(agentsPath, 0400); err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _ = os.Chmod(agentsPath, 0600) })
				if f, openErr := os.OpenFile(
					agentsPath, os.O_WRONLY, 0,
				); openErr == nil {
					_ = f.Close()
					t.Skip("a read-only file is still writable here")
				}
			}

			var out bytes.Buffer
			initCmd := Cmd()
			initCmd.SetOut(&out)
			initCmd.SetIn(strings.NewReader(tc.answers))
			initCmd.SetArgs(tc.args)
			if err := initCmd.Execute(); err != nil {
				t.Fatalf("init failed: %v", err)
			}

			if got, _ := os.ReadFile("AGENTS.md"); string(got) != tc.agents {
				t.Errorf("AGENTS.md changed:\n%s", got)
			}
			claudeMd, readErr := os.ReadFile(cfgClaude.Md)
			if tc.claude == "" && !os.IsNotExist(readErr) {
				t.Errorf("bridge written to an AGENTS.md without the current "+
					"ctx block:\n%s", claudeMd)
			}
			if tc.claude != "" && string(claudeMd) != tc.claude {
				t.Errorf("CLAUDE.md changed:\n%s", claudeMd)
			}
			if baks := initBackups(t, cfgClaude.Md); len(baks) != 0 {
				t.Errorf("CLAUDE.md backed up for a skipped bridge: %v", baks)
			}
			for _, key := range []string{
				text.DescKeyWriteInitBridgeSkipped,
				text.DescKeyWriteInitBridgeSkippedUnmanaged,
			} {
				line := fmt.Sprintf(desc.Text(key), cfgClaude.Md, "AGENTS.md")
				if got := strings.Contains(out.String(), line); got != (key == tc.notice) {
					t.Errorf("%q printed: %v, want %v:\n%s",
						line, got, key == tc.notice, out.String())
				}
			}
		})
	}
}

// TestInitCallerNeverPrompts verifies that init run by a tool
// (--caller set) asks no merge question: a caller has no terminal to
// answer on, so a prompt read EOF or blocked on an open pipe. A
// hand-written AGENTS.md or CLAUDE.md is left byte-identical even
// with answers on the input, and the notice names ctx init --merge,
// which still merges the file under --caller without asking.
func TestInitCallerNeverPrompts(t *testing.T) {
	handWritten := "# Team rules\n\nHand-written.\n"
	cases := []struct{ name, start string }{
		{"AGENTS.md", marker.AgentsStart},
		{cfgClaude.Md, marker.CtxStart},
	}
	for _, tc := range cases {
		name := tc.name
		t.Run(name, func(t *testing.T) {
			tmpDir := t.TempDir()
			t.Chdir(tmpDir)
			t.Setenv("HOME", tmpDir)
			t.Setenv(env.SkipPathCheck, env.True)
			if err := os.WriteFile(
				name, []byte(handWritten), 0600,
			); err != nil {
				t.Fatal(err)
			}

			var out bytes.Buffer
			initCmd := Cmd()
			initCmd.SetOut(&out)
			// A prompt would read these answers and merge.
			initCmd.SetIn(strings.NewReader("y\ny\n"))
			initCmd.SetArgs([]string{"--caller", "vscode"})
			if err := initCmd.Execute(); err != nil {
				t.Fatalf("init failed: %v", err)
			}

			if got, _ := os.ReadFile(name); string(got) != handWritten {
				t.Errorf("%s changed:\n%s", name, got)
			}
			got := out.String()
			if strings.Contains(got, desc.Text(text.DescKeyConfirmProceed)) {
				t.Errorf("init prompted under --caller:\n%s", got)
			}
			skipped := fmt.Sprintf(
				desc.Text(text.DescKeyWriteInitCtxContentMissing), name,
			)
			if !strings.Contains(got, skipped) {
				t.Errorf("missing %q:\n%s", skipped, got)
			}

			out.Reset()
			mergeCmd := Cmd()
			mergeCmd.SetOut(&out)
			mergeCmd.SetIn(strings.NewReader(""))
			mergeCmd.SetArgs([]string{"--merge", "--caller", "vscode"})
			if err := mergeCmd.Execute(); err != nil {
				t.Fatalf("init --merge failed: %v", err)
			}
			merged, _ := os.ReadFile(name)
			if !strings.Contains(string(merged), tc.start) {
				t.Errorf("--merge --caller left %s unmerged:\n%s\n%s",
					name, merged, out.String())
			}
		})
	}
}

// TestInitClaudeMdAlreadyImportsAgents verifies that a CLAUDE.md that
// already imports AGENTS.md, on a line of its own or inside a
// sentence, with or without an H1, is left byte-identical: no second
// import, no ctx block.
func TestInitClaudeMdAlreadyImportsAgents(t *testing.T) {
	for name, claudeMd := range map[string]string{
		"with H1":    "# Notes\n\n@AGENTS.md\n",
		"without H1": "@AGENTS.md\n",
		"inline":     "# Notes\n\nFollow the rules in @AGENTS.md first.\n",
	} {
		t.Run(name, func(t *testing.T) {
			tmpDir := t.TempDir()
			t.Chdir(tmpDir)
			t.Setenv("HOME", tmpDir)
			t.Setenv(env.SkipPathCheck, env.True)
			if err := os.WriteFile(
				cfgClaude.Md, []byte(claudeMd), 0600,
			); err != nil {
				t.Fatal(err)
			}

			var out bytes.Buffer
			initCmd := Cmd()
			initCmd.SetOut(&out)
			initCmd.SetArgs([]string{"--merge"})
			if err := initCmd.Execute(); err != nil {
				t.Fatalf("init failed: %v", err)
			}

			if got, _ := os.ReadFile(cfgClaude.Md); string(got) != claudeMd {
				t.Errorf("CLAUDE.md changed (a second import?):\n%s", got)
			}
			agents, _ := os.ReadFile("AGENTS.md")
			if !strings.Contains(string(agents), marker.AgentsStart) {
				t.Error("AGENTS.md should still get the ctx block")
			}
			want := fmt.Sprintf(desc.Text(text.DescKeyWriteInitAlreadyImports),
				cfgClaude.Md, "AGENTS.md")
			if !strings.Contains(out.String(), want) {
				t.Errorf("missing %q in output:\n%s", want, out.String())
			}
		})
	}
}

// TestInitClaudeMdInertImportGetsBridge verifies that an @AGENTS.md
// Claude Code does not import, inside a fenced code block or an HTML
// comment (Claude Code strips block-level comments), is not taken for
// an import: --merge still writes the bridge and keeps the text.
func TestInitClaudeMdInertImportGetsBridge(t *testing.T) {
	for name, inert := range map[string]string{
		"fenced block":       "```text\n@AGENTS.md\n```\n",
		"HTML comment":       "<!-- @AGENTS.md -->\n",
		"multi-line comment": "<!--\nDisabled for now:\n@AGENTS.md\n-->\n",
	} {
		t.Run(name, func(t *testing.T) {
			tmpDir := t.TempDir()
			t.Chdir(tmpDir)
			t.Setenv("HOME", tmpDir)
			t.Setenv(env.SkipPathCheck, env.True)
			if err := os.WriteFile(
				cfgClaude.Md, []byte("# Notes\n\n"+inert), 0600,
			); err != nil {
				t.Fatal(err)
			}

			var out bytes.Buffer
			initCmd := Cmd()
			initCmd.SetOut(&out)
			initCmd.SetArgs([]string{"--merge"})
			if err := initCmd.Execute(); err != nil {
				t.Fatalf("init failed: %v", err)
			}

			got, _ := os.ReadFile(cfgClaude.Md)
			if !strings.Contains(string(got), marker.CtxStart) ||
				!strings.Contains(string(got), inert) {
				t.Errorf("want the bridge and the text kept:\n%s", got)
			}
			skipped := fmt.Sprintf(
				desc.Text(text.DescKeyWriteInitAlreadyImports),
				cfgClaude.Md, "AGENTS.md",
			)
			if strings.Contains(out.String(), skipped) {
				t.Errorf("inert @AGENTS.md taken for an import:\n%s",
					out.String())
			}
		})
	}
}
