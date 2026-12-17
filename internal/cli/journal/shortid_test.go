//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package journal

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	cfgCodex "github.com/ActiveMemory/ctx/internal/config/codex"
	cfgDir "github.com/ActiveMemory/ctx/internal/config/dir"
	cfgFreeHand "github.com/ActiveMemory/ctx/internal/config/freehand"
	cfgHook "github.com/ActiveMemory/ctx/internal/config/hook"
	"github.com/ActiveMemory/ctx/internal/rc"
)

// writeFreeHandSession lays out one completed FreeHand 0.1.3 turn the
// way its writer does (microsoft/FreeHand commit 76605265,
// session.create in src/freehand/session.py L571 and Agent.journal in
// src/freehand/runtime/agent.py L885-L888).
func writeFreeHandSession(t *testing.T, fhHome, id, created, title string) {
	t.Helper()
	sessDir := filepath.Join(fhHome, cfgFreeHand.DirSessions, id)
	logDir := filepath.Join(sessDir, cfgFreeHand.DirLog)
	if mkErr := os.MkdirAll(logDir, 0o700); mkErr != nil {
		t.Fatal(mkErr)
	}
	meta := `{"id": "` + id + `", "cwd": "/repo", "project": "/repo", ` +
		`"created": "` + created + `", "interactive": true, ` +
		`"title": "` + title + `"}` + "\n"
	records := `{"ts": 1796541312.408, "turn": 0, "kind": "user", ` +
		`"text": "List the files in this project.", "images": 0}` + "\n" +
		`{"ts": 1796541319.876, "turn": 1, "kind": "assistant", ` +
		`"text": "The project has three files."}` + "\n"
	for name, body := range map[string]string{
		filepath.Join(sessDir, cfgFreeHand.FileSessionJSON): meta,
		filepath.Join(logDir, cfgFreeHand.FileJournalJSONL): records,
	} {
		if writeErr := os.WriteFile(name, []byte(body), 0o600); writeErr != nil {
			t.Fatal(writeErr)
		}
	}
}

// runJournal executes `ctx journal <args>` and returns its output.
func runJournal(t *testing.T, args ...string) (string, string, error) {
	t.Helper()
	c := Cmd()
	var out, errOut bytes.Buffer
	c.SetOut(&out)
	c.SetErr(&errOut)
	c.SetArgs(args)
	runErr := c.Execute()
	return out.String(), errOut.String(), runErr
}

// TestFreeHandShortIDLookup checks that the short ID a FreeHand journal
// filename ends with (the hex suffix of `YYYYMMDD-HHMMSS-<hex>`) is
// accepted as a query by `ctx journal source --show` and
// `ctx journal import`, while ambiguous matches list full session IDs.
func TestFreeHandShortIDLookup(t *testing.T) {
	home := t.TempDir()
	for _, key := range []string{"HOME", "USERPROFILE"} {
		t.Setenv(key, home)
	}
	t.Setenv("APPDATA", filepath.Join(home, "appdata"))
	t.Setenv("LOCALAPPDATA", filepath.Join(home, "localappdata"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "xdg"))
	t.Setenv(cfgCodex.EnvHome, filepath.Join(home, "no-codex"))
	t.Setenv(cfgHook.EnvCopilotHome, filepath.Join(home, "no-copilot"))
	fhHome := t.TempDir()
	t.Setenv(cfgFreeHand.EnvHome, fhHome)
	writeFreeHandSession(t, fhHome, "20261206-101500-a1b2c3",
		"2026-12-06T10:15:00+0300", "List project files")
	writeFreeHandSession(t, fhHome, "20261206-102000-d4e5f6",
		"2026-12-06T10:20:00+0300", "Count Go files")

	// A Claude Code session whose ID starts like the first hex.
	ccDir := filepath.Join(home, cfgDir.Claude, cfgDir.Projects, "repo")
	if mkErr := os.MkdirAll(ccDir, 0o700); mkErr != nil {
		t.Fatal(mkErr)
	}
	ccID := "a1b9ffff-0000-4000-8000-000000000001"
	ccLine := `{"uuid":"u1","sessionId":"` + ccID + `","slug":"fix-auth",` +
		`"type":"user","timestamp":"2026-12-05T10:00:00Z",` +
		`"cwd":"/repo","version":"2.1.0","message":{"role":"user",` +
		`"content":[{"type":"text","text":"Fix the auth bug."}]}}` + "\n"
	if writeErr := os.WriteFile(
		filepath.Join(ccDir, ccID+".jsonl"), []byte(ccLine), 0o600,
	); writeErr != nil {
		t.Fatal(writeErr)
	}

	repo := t.TempDir()
	if mkErr := os.Mkdir(filepath.Join(repo, cfgDir.Context), 0o755); mkErr != nil {
		t.Fatal(mkErr)
	}
	t.Chdir(repo)
	rc.Reset()
	t.Cleanup(rc.Reset)

	// Both sessions share the date prefix: the match lines and the
	// hint name each one by its full session ID.
	_, stderr, showErr := runJournal(t,
		"source", "--show", "20261206", "--all-projects")
	if showErr == nil {
		t.Fatal("source --show 20261206: want an ambiguity error")
	}
	for _, want := range []string{
		"list-project-files (20261206-101500-a1b2c3)",
		"count-go-files (20261206-102000-d4e5f6)",
		"--show 20261206-102000-d4e5f6)",
	} {
		if !strings.Contains(stderr, want) {
			t.Errorf("source --show stderr lacks %q:\n%s", want, stderr)
		}
	}

	stdout, _, showErr := runJournal(t,
		"source", "--show", "d4e5f6", "--all-projects")
	if showErr != nil {
		t.Fatalf("source --show d4e5f6: %v", showErr)
	}
	if !strings.Contains(stdout, "20261206-102000-d4e5f6") {
		t.Errorf("source --show d4e5f6 shows another session:\n%s", stdout)
	}

	// A query must equal the short ID: part of it matches nothing.
	if _, _, showErr = runJournal(t,
		"source", "--show", "b2c3", "--all-projects",
	); showErr == nil {
		t.Error("source --show b2c3: want not found")
	}

	_, stderr, importErr := runJournal(t,
		"import", "20261206", "--all-projects")
	if importErr == nil {
		t.Fatal("import 20261206: want an ambiguity error")
	}
	for _, want := range []string{
		"list-project-files (20261206-101500-a1b2c3)",
		"count-go-files (20261206-102000-d4e5f6)",
	} {
		if !strings.Contains(stderr, want) {
			t.Errorf("import stderr lacks %q:\n%s", want, stderr)
		}
	}

	if _, _, importErr = runJournal(t,
		"import", "a1b2c3", "--all-projects",
	); importErr != nil {
		t.Fatalf("import a1b2c3: %v", importErr)
	}
	entries, readErr := filepath.Glob(
		filepath.Join(repo, cfgDir.Context, cfgDir.Journal, "*.md"),
	)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if len(entries) != 1 || !strings.HasSuffix(entries[0], "-a1b2c3.md") {
		t.Errorf("journal entries = %v, want one ending -a1b2c3.md",
			entries)
	}

	// The start of the hex does not take over a query that selects
	// another tool's session by its ID prefix.
	stdout, _, showErr = runJournal(t,
		"source", "--show", "a1b", "--all-projects")
	if showErr != nil {
		t.Fatalf("source --show a1b: %v", showErr)
	}
	if !strings.Contains(stdout, ccID) {
		t.Errorf("source --show a1b shows another session:\n%s", stdout)
	}
	if _, _, importErr = runJournal(t,
		"import", "a1b", "--all-projects",
	); importErr != nil {
		t.Fatalf("import a1b: %v", importErr)
	}
	ccEntries, ccErr := filepath.Glob(filepath.Join(
		repo, cfgDir.Context, cfgDir.Journal, "*-a1b9ffff.md",
	))
	if ccErr != nil {
		t.Fatal(ccErr)
	}
	if len(ccEntries) != 1 {
		t.Errorf("import a1b wrote %v, want one entry ending -a1b9ffff.md",
			ccEntries)
	}
}
