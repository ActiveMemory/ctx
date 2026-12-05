//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package git_test

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	execGit "github.com/ActiveMemory/ctx/internal/exec/git"
)

// TestHeadOID verifies HeadOID returns "" on an unborn branch, the
// commit ID once HEAD points at a commit, and an error outside a
// repository.
func TestHeadOID(t *testing.T) {
	if _, lookErr := exec.LookPath("git"); lookErr != nil {
		t.Skipf("git not on PATH: %v", lookErr)
	}
	base := t.TempDir()
	t.Setenv("GIT_CEILING_DIRECTORIES", base)
	git := func(dir string, args ...string) string {
		t.Helper()
		//nolint:gosec // test fixture, hardcoded args
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		out, runErr := cmd.CombinedOutput()
		if runErr != nil {
			t.Fatalf("git %v: %v\n%s", args, runErr, out)
		}
		return strings.TrimSpace(string(out))
	}

	repo := filepath.Join(base, "repo")
	git(base, "init", "-q", repo)
	if oid, oidErr := execGit.HeadOID(repo); oid != "" || oidErr != nil {
		t.Fatalf("HeadOID(unborn) = %q, %v; want \"\", nil", oid, oidErr)
	}

	git(repo, "-c", "user.name=Test", "-c", "user.email=test@example.com",
		"-c", "commit.gpgsign=false",
		"commit", "-q", "--allow-empty", "-m", "init")
	want := git(repo, "rev-parse", "HEAD")
	if oid, oidErr := execGit.HeadOID(repo); oid != want || oidErr != nil {
		t.Fatalf("HeadOID(commit) = %q, %v; want %q, nil", oid, oidErr, want)
	}

	if oid, oidErr := execGit.HeadOID(base); oidErr == nil {
		t.Fatalf("HeadOID(non-repo) = %q, nil; want an error", oid)
	}
}
