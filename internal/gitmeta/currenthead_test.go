//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package gitmeta_test

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	cfgGitmeta "github.com/ActiveMemory/ctx/internal/config/gitmeta"
	cfgSession "github.com/ActiveMemory/ctx/internal/config/session"
	"github.com/ActiveMemory/ctx/internal/gitmeta"
)

// Outside a repository both halves are "unknown", and the CI replay
// override that ResolveHead honors does not apply.
func TestCurrentHead_NoGitIsUnknown(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(dir))
	t.Setenv(cfgGitmeta.EnvCtxTaskCommit, "deadbee")
	t.Chdir(dir)

	want := gitmeta.HeadRef{
		SHA: cfgSession.IDUnknown, Branch: cfgSession.IDUnknown,
	}
	if got := gitmeta.CurrentHead(); got != want {
		t.Errorf("CurrentHead() = %+v; want %+v", got, want)
	}
}

// Branch and short SHA come from git in the working directory; a
// detached HEAD reports its branch as "unknown", as the relay always
// has, where ResolveHead says "detached".
func TestCurrentHead_RealRepo(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not on PATH")
	}
	dir := t.TempDir()
	runGit := func(args ...string) string {
		t.Helper()
		//nolint:gosec // G204: test fixture, args are hardcoded literals
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	runGit("init", "--initial-branch=trunk")
	runGit("config", "user.email", "test@example.com")
	runGit("config", "user.name", "Test")
	runGit("config", "commit.gpgsign", "false")
	runGit("commit", "--allow-empty", "-m", "init")
	t.Setenv(cfgGitmeta.EnvCtxTaskCommit, "deadbee")
	t.Chdir(dir)
	sha := runGit("rev-parse", "--short", "HEAD")

	want := gitmeta.HeadRef{SHA: sha, Branch: "trunk"}
	if got := gitmeta.CurrentHead(); got != want {
		t.Errorf("on trunk: CurrentHead() = %+v; want %+v", got, want)
	}

	runGit("checkout", "-q", "--detach")
	want.Branch = cfgSession.IDUnknown
	if got := gitmeta.CurrentHead(); got != want {
		t.Errorf("detached: CurrentHead() = %+v; want %+v", got, want)
	}
}
