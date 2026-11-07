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
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/assets/read/lookup"
	"github.com/ActiveMemory/ctx/internal/cli/system/cmd/checkjournal"
	cfgAgy "github.com/ActiveMemory/ctx/internal/config/agy"
	"github.com/ActiveMemory/ctx/internal/config/ctx"
	"github.com/ActiveMemory/ctx/internal/config/dir"
	"github.com/ActiveMemory/ctx/internal/config/env"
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
// entry dated old, chdirs into it, and points HOME, USERPROFILE and
// AGY_HOME at fresh temp directories. Returns the Claude-style home
// and the Antigravity brain directory (neither is created).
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
	agyHome := t.TempDir()
	t.Setenv(cfgAgy.EnvHome, agyHome)

	t.Chdir(project)
	rc.Reset()
	t.Cleanup(rc.Reset)

	brain := filepath.Join(agyHome, cfgAgy.DirAntigravityCLI, cfgAgy.DirBrain)
	return home, brain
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

// TestRun_ClaudeAndAntigravity: both sources are summed.
func TestRun_ClaudeAndAntigravity(t *testing.T) {
	now := time.Now()
	old := now.Add(-48 * time.Hour)
	home, brain := setupProject(t, old)
	writeFileAt(t, filepath.Join(home, journal.ClaudeProjectsSubdir, "p", "s.jsonl"), now)
	writeConversation(t, brain, "conv-new", now)

	out := run(t)
	if !strings.Contains(out, "You have 2 new session(s) not yet imported.") {
		t.Errorf("want 2 unimported sessions in nudge, got %q", out)
	}
}

// TestRun_NoSessionSource: neither ~/.claude/projects nor an
// Antigravity brain exists, so the hook stays silent (unchanged).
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
