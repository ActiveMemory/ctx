//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package journal

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/ActiveMemory/ctx/internal/config/file"
	"github.com/ActiveMemory/ctx/internal/config/parser"
)

// writeAged creates path (and its parents) with the given mtime.
func writeAged(t *testing.T, path string, mtime time.Time) {
	t.Helper()
	if mkErr := os.MkdirAll(filepath.Dir(path), 0o750); mkErr != nil {
		t.Fatal(mkErr)
	}
	if writeErr := os.WriteFile(path, []byte("{}\n"), 0o600); writeErr != nil {
		t.Fatal(writeErr)
	}
	if chErr := os.Chtimes(path, mtime, mtime); chErr != nil {
		t.Fatal(chErr)
	}
}

// TestCountNewerFiles_SkipsSubagents pins that the unimported-session
// count skips the subagents/ transcripts the journal parser skips:
// sidechain files under subagents/ are not counted, while newer
// top-level and nested session files are. The count still differs
// from journal import in other ways (it covers every project, and
// each resume copy of a session counts).
func TestCountNewerFiles_SkipsSubagents(t *testing.T) {
	root := t.TempDir()
	now := time.Now()
	ref := now.Add(-time.Hour)
	proj := filepath.Join(root, "proj")

	writeAged(t, filepath.Join(proj, "s1.jsonl"), now)
	writeAged(t, filepath.Join(proj, "nested", "s2.jsonl"), now)
	writeAged(t, filepath.Join(proj, "old.jsonl"), now.Add(-2*time.Hour))
	writeAged(t, filepath.Join(proj, "s1", "tool-results", "r.txt"), now)
	writeAged(t, filepath.Join(
		proj, "s1", parser.DirSubagents, "agent-a.jsonl"), now)
	writeAged(t, filepath.Join(
		proj, "s1", parser.DirSubagents, "deep", "agent-b.jsonl"), now)

	got := CountNewerFiles(root, file.ExtJSONL, ref.Unix())
	if got != 2 {
		t.Errorf("CountNewerFiles = %d, want 2 "+
			"(s1.jsonl and nested/s2.jsonl)", got)
	}
}

// TestCountNewerFiles_OpenWriter pins that a transcript appended through
// a handle that is still open counts by its current mtime. On Windows
// the directory entry keeps the mtime of the last close until then.
func TestCountNewerFiles_OpenWriter(t *testing.T) {
	root := t.TempDir()
	now := time.Now()
	path := filepath.Join(root, "proj", "s1.jsonl")
	writeAged(t, path, now.Add(-2*time.Hour))

	f, openErr := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	if openErr != nil {
		t.Fatal(openErr)
	}
	defer func() {
		if closeErr := f.Close(); closeErr != nil {
			t.Log(closeErr)
		}
	}()
	if _, writeErr := f.WriteString("{}\n"); writeErr != nil {
		t.Fatal(writeErr)
	}

	ref := now.Add(-time.Hour)
	if got := CountNewerFiles(root, file.ExtJSONL, ref.Unix()); got != 1 {
		t.Errorf("CountNewerFiles = %d, want 1 "+
			"(appended after ref, still open)", got)
	}
}

// TestCountNewerFiles_MissingDir pins that a missing root counts zero.
func TestCountNewerFiles_MissingDir(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "absent")
	if got := CountNewerFiles(missing, file.ExtJSONL, 0); got != 0 {
		t.Errorf("CountNewerFiles(missing) = %d, want 0", got)
	}
}

// TestCountNewerFiles_SymlinkedRoot pins that a symlinked root directory
// is resolved before walking so newer transcripts beneath it still count.
func TestCountNewerFiles_SymlinkedRoot(t *testing.T) {
	target := filepath.Join(t.TempDir(), "real-projects")
	now := time.Now()
	ref := now.Add(-time.Hour)
	writeAged(t, filepath.Join(target, "proj", "s1.jsonl"), now)

	link := filepath.Join(t.TempDir(), "projects-link")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}

	if got := CountNewerFiles(link, file.ExtJSONL, ref.Unix()); got != 1 {
		t.Errorf("CountNewerFiles(symlinked root) = %d, want 1", got)
	}
}

// TestCountNewerFiles_SkipsCodexSubagents pins that newer Codex sub-agent
// rollouts (thread_spawn or review) are excluded from the unimported count,
// while regular Codex rollouts still count.
func TestCountNewerFiles_SkipsCodexSubagents(t *testing.T) {
	root := t.TempDir()
	now := time.Now()
	ref := now.Add(-time.Hour)
	day := filepath.Join(root, "2026", "12", "17")
	if err := os.MkdirAll(day, 0o750); err != nil {
		t.Fatal(err)
	}

	files := map[string]string{
		"rollout-main.jsonl": `{"type":"session_meta","payload":{"id":"m1","source":"cli"}}` + "\n",
		"rollout-sub.jsonl":  `{"type":"session_meta","payload":{"id":"s1","source":{"subagent":{"thread_spawn":{}}}}}` + "\n",
		"rollout-rev.jsonl":  `{"type":"session_meta","payload":{"id":"r1","source":{"subagent":"review"}}}` + "\n",
	}
	for name, body := range files {
		p := filepath.Join(day, name)
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, now, now); err != nil {
			t.Fatal(err)
		}
	}

	if got := CountNewerFiles(root, file.ExtJSONL, ref.Unix()); got != 1 {
		t.Errorf("CountNewerFiles = %d, want 1 (only rollout-main.jsonl)", got)
	}
}
