//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package trace

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// repo makes the working directory a git repository with one
// commit and returns its path.
func repo(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skipf("git not on PATH: %v", err)
	}
	dir := t.TempDir()
	t.Chdir(dir)
	for _, args := range [][]string{
		{"init", "-q"},
		{"config", "user.email", "test@example.com"},
		{"config", "user.name", "Test User"},
		{"config", "commit.gpgsign", "false"},
		{"commit", "--allow-empty", "-q", "-m", "init"},
	} {
		//nolint:gosec // G204: test fixture, hardcoded args
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	return dir
}

// A commit reference comes from the user (and, over MCP, from a
// client). One that starts with a dash must be read as a revision
// that does not exist, never as a git option: "--output=FILE"
// makes git log truncate and rewrite FILE.
func TestCommitRefIsNeverAGitOption(t *testing.T) {
	dir := repo(t)
	victim := filepath.Join(dir, "victim.txt")
	if err := os.WriteFile(victim, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	evil := "--output=" + victim

	if hash, err := ResolveCommitHash(evil); err == nil {
		t.Errorf("ResolveCommitHash(%q) = %q, want an error", evil, hash)
	}
	if msg, err := CommitMessage(evil); err == nil {
		t.Errorf("CommitMessage(%q) = %q, want an error", evil, msg)
	}
	if date := CommitDate(evil); date != "" {
		t.Errorf("CommitDate(%q) = %q, want empty", evil, date)
	}
	if refs := ReadTrailerRefs(evil); len(refs) != 0 {
		t.Errorf("ReadTrailerRefs(%q) = %q, want none", evil, refs)
	}

	data, err := os.ReadFile(victim)
	if err != nil || string(data) != "keep" {
		t.Errorf("victim file was rewritten: %q (err %v)", data, err)
	}
}

func TestResolveCommitHashResolvesARealRef(t *testing.T) {
	repo(t)
	hash, err := ResolveCommitHash("HEAD")
	if err != nil {
		t.Fatalf("ResolveCommitHash(HEAD): %v", err)
	}
	if len(hash) != 40 {
		t.Errorf("hash = %q, want a full hash and nothing else", hash)
	}
	if msg, err := CommitMessage(hash); err != nil || msg != "init" {
		t.Errorf("CommitMessage = %q, %v", msg, err)
	}
}
