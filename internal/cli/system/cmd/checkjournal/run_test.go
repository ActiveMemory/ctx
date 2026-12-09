//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package checkjournal_test

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/assets/read/lookup"
	"github.com/ActiveMemory/ctx/internal/cli/system/cmd/checkjournal"
	cfgAgy "github.com/ActiveMemory/ctx/internal/config/agy"
	cfgCodex "github.com/ActiveMemory/ctx/internal/config/codex"
	cfgCopilot "github.com/ActiveMemory/ctx/internal/config/copilot"
	"github.com/ActiveMemory/ctx/internal/config/ctx"
	"github.com/ActiveMemory/ctx/internal/config/dir"
	"github.com/ActiveMemory/ctx/internal/config/env"
	cfgHook "github.com/ActiveMemory/ctx/internal/config/hook"
	"github.com/ActiveMemory/ctx/internal/config/journal"
	"github.com/ActiveMemory/ctx/internal/rc"
)

// TestMain loads the embedded text so the nudge renders real strings.
func TestMain(m *testing.M) {
	lookup.Init()
	os.Exit(m.Run())
}

// writeFileAt writes content to path (creating parents) and sets its
// modification time to mtime.
func writeFileAt(t *testing.T, path string, mtime time.Time) {
	t.Helper()
	if mkErr := os.MkdirAll(filepath.Dir(path), 0o750); mkErr != nil {
		t.Fatalf("MkdirAll(%s): %v", filepath.Dir(path), mkErr)
	}
	if wErr := os.WriteFile(path, []byte("{}\n"), 0o600); wErr != nil {
		t.Fatalf("WriteFile(%s): %v", path, wErr)
	}
	if chErr := os.Chtimes(path, mtime, mtime); chErr != nil {
		t.Fatalf("Chtimes(%s): %v", path, chErr)
	}
}

// setupProject creates an initialized ctx project with one journal
// entry dated old and chdirs into it. HOME, USERPROFILE, APPDATA and
// LOCALAPPDATA point at one fresh temp home, CODEX_HOME and
// COPILOT_HOME are cleared so Codex and Copilot CLI resolve under it,
// and AGY_HOME points at another temp directory. Returns the home and
// the Antigravity brain directory (neither session tree is created).
func setupProject(t *testing.T, old time.Time) (string, string) {
	t.Helper()
	project := t.TempDir()
	ctxDir := filepath.Join(project, dir.Context)
	for _, f := range ctx.FilesRequired {
		writeFileAt(t, filepath.Join(ctxDir, f), old)
	}
	writeFileAt(t, filepath.Join(ctxDir, dir.Journal, "2026-01-01-old.md"), old)

	home := t.TempDir()
	t.Setenv(env.Home, home)
	t.Setenv("USERPROFILE", home)
	t.Setenv(cfgCopilot.EnvAppData, filepath.Join(home, "AppData", "Roaming"))
	t.Setenv(env.LocalAppData, filepath.Join(home, "AppData", "Local"))
	t.Setenv(cfgCodex.EnvHome, "")
	t.Setenv(cfgHook.EnvCopilotHome, "")
	agyHome := t.TempDir()
	t.Setenv(cfgAgy.EnvHome, agyHome)

	t.Chdir(project)
	rc.Reset()
	t.Cleanup(rc.Reset)

	brain := filepath.Join(agyHome, cfgAgy.DirAntigravityCLI, cfgAgy.DirBrain)
	return home, brain
}

// codexDir returns a day directory of Codex rollouts under home.
func codexDir(home string) string {
	return filepath.Join(
		home, cfgCodex.DirHome, cfgCodex.DirSessions, "2026", "01", "02",
	)
}

// copilotChatDir returns the Copilot Chat sessions directory of one
// VS Code workspace under home, where CopilotSessionDirs looks on this
// OS (APPDATA on Windows, as setupProject sets it).
func copilotChatDir(home string) string {
	var appData string
	switch runtime.GOOS {
	case env.OSWindows:
		appData = filepath.Join(home, "AppData", "Roaming")
	case cfgCopilot.OSDarwin:
		appData = filepath.Join(
			home, cfgCopilot.DirLibrary, cfgCopilot.DirAppSupport,
		)
	default:
		appData = filepath.Join(home, cfgCopilot.DirDotConfig)
	}
	return filepath.Join(
		appData, cfgCopilot.AppCode, cfgCopilot.DirUser,
		cfgCopilot.DirWorkspace, "ws", cfgCopilot.DirChatSessions,
	)
}

// copilotCLIDir returns the Copilot CLI sessions directory under home.
func copilotCLIDir(home string) string {
	return filepath.Join(home, cfgHook.DirCopilotHome, cfgCopilot.DirSessions)
}

// writeConversation plants one Antigravity conversation: the canonical
// transcript plus the duplicates Antigravity keeps beside it.
func writeConversation(t *testing.T, brain, id string, mtime time.Time) {
	t.Helper()
	logs := filepath.Join(brain, id, cfgAgy.DirSystemGenerated, cfgAgy.DirLogs)
	writeFileAt(t, filepath.Join(logs, cfgAgy.FileTranscriptJSONL), mtime)
	writeFileAt(t, filepath.Join(logs, cfgAgy.FileTranscriptFullJSONL), mtime)
	writeFileAt(t, filepath.Join(logs, "chunks", "transcript", "00000000.jsonl"), mtime)
	writeFileAt(t, filepath.Join(logs, "chunks", "transcript_full", "00000000.jsonl"), mtime)
	writeFileAt(t, filepath.Join(brain, id, "scratch", "notes.jsonl"), mtime)
}

// run feeds a UserPromptSubmit envelope and returns stdout.
func run(t *testing.T) string {
	t.Helper()
	r, w, pipeErr := os.Pipe()
	if pipeErr != nil {
		t.Fatalf("os.Pipe: %v", pipeErr)
	}
	envelope := `{"session_id":"00000000-0000-0000-0000-000000000000",` +
		`"prompt":"hi"}`
	go func() {
		defer func() { _ = w.Close() }()
		_, _ = io.Copy(w, bytes.NewReader([]byte(envelope)))
	}()
	t.Cleanup(func() { _ = r.Close() })

	var out bytes.Buffer
	cmd := &cobra.Command{}
	cmd.SetOut(&out)
	cmd.SetErr(io.Discard)
	if runErr := checkjournal.Run(cmd, r); runErr != nil {
		t.Fatalf("Run() error = %v", runErr)
	}
	return out.String()
}

// TestRun_AntigravityOnly: no ~/.claude/projects, one Antigravity
// conversation newer than the journal, one older, one without a
// transcript. The nudge must count exactly one unimported session.
func TestRun_AntigravityOnly(t *testing.T) {
	now := time.Now()
	old := now.Add(-48 * time.Hour)
	_, brain := setupProject(t, old)
	writeConversation(t, brain, "conv-new", now)
	writeConversation(t, brain, "conv-old", now.Add(-72*time.Hour))
	if mkErr := os.MkdirAll(filepath.Join(brain, "conv-empty"), 0o750); mkErr != nil {
		t.Fatal(mkErr)
	}

	out := run(t)
	if !strings.Contains(out, "You have 1 new session(s) not yet imported.") {
		t.Errorf("want 1 unimported Antigravity session in nudge, got %q", out)
	}
	if !strings.Contains(out, "1 existing entries need enrichment.") {
		t.Errorf("want unenriched count in nudge, got %q", out)
	}
}

// TestRun_AllSources: one new session in each of Claude Code,
// Antigravity, Codex, Copilot Chat and Copilot CLI; all are summed.
func TestRun_AllSources(t *testing.T) {
	now := time.Now()
	old := now.Add(-48 * time.Hour)
	home, brain := setupProject(t, old)
	writeFileAt(t, filepath.Join(home, journal.ClaudeProjectsSubdir, "p", "s.jsonl"), now)
	writeConversation(t, brain, "conv-new", now)
	writeFileAt(t, filepath.Join(codexDir(home), "rollout-new.jsonl"), now)
	writeFileAt(t, filepath.Join(copilotChatDir(home), "chat.jsonl"), now)
	writeFileAt(t, filepath.Join(copilotCLIDir(home), "cli.jsonl"), now)

	out := run(t)
	if !strings.Contains(out, "You have 5 new session(s) not yet imported.") {
		t.Errorf("want 5 unimported sessions in nudge, got %q", out)
	}
}

// TestRun_SingleOtherSource: Codex, Copilot Chat or Copilot CLI alone
// (no ~/.claude/projects, no Antigravity brain) keeps the hook running;
// only the session newer than the journal is counted.
func TestRun_SingleOtherSource(t *testing.T) {
	sources := map[string]func(string) string{
		"codex":       codexDir,
		"copilot":     copilotChatDir,
		"copilot-cli": copilotCLIDir,
	}
	for name, sessionDir := range sources {
		t.Run(name, func(t *testing.T) {
			now := time.Now()
			home, _ := setupProject(t, now.Add(-48*time.Hour))
			d := sessionDir(home)
			writeFileAt(t, filepath.Join(d, "new.jsonl"), now)
			writeFileAt(t, filepath.Join(d, "old.jsonl"), now.Add(-72*time.Hour))

			out := run(t)
			want := "You have 1 new session(s) not yet imported."
			if !strings.Contains(out, want) {
				t.Errorf("want 1 unimported %s session in nudge, got %q", name, out)
			}
		})
	}
}

// TestRun_CopilotHome: a Copilot CLI session under a $COPILOT_HOME
// with no ".copilot" in its path is counted; the importer imports it
// too (parser TestFindSessions_CopilotCLIDirs).
func TestRun_CopilotHome(t *testing.T) {
	now := time.Now()
	home, _ := setupProject(t, now.Add(-48*time.Hour))
	cpHome := filepath.Join(home, "cpdata")
	t.Setenv(cfgHook.EnvCopilotHome, cpHome)
	writeFileAt(t, filepath.Join(cpHome, cfgCopilot.DirSessions, "new.jsonl"), now)

	out := run(t)
	if !strings.Contains(out, "You have 1 new session(s) not yet imported.") {
		t.Errorf("want 1 unimported Copilot CLI session in nudge, got %q", out)
	}
}

// TestRun_NoSessionSource: no session source exists (Claude Code,
// Antigravity, Codex, Copilot Chat, Copilot CLI), so the hook stays
// silent even with unenriched entries.
func TestRun_NoSessionSource(t *testing.T) {
	setupProject(t, time.Now().Add(-48*time.Hour))
	if out := run(t); out != "" {
		t.Errorf("want silence without any session source, got %q", out)
	}
}

// TestRun_ClaudeOnly: the pre-existing Claude-only path is unchanged.
func TestRun_ClaudeOnly(t *testing.T) {
	now := time.Now()
	home, _ := setupProject(t, now.Add(-48*time.Hour))
	writeFileAt(t, filepath.Join(home, journal.ClaudeProjectsSubdir, "p", "s.jsonl"), now)

	out := run(t)
	if !strings.Contains(out, "You have 1 new session(s) not yet imported.") {
		t.Errorf("want 1 unimported Claude session in nudge, got %q", out)
	}
}
