//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package handover

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ActiveMemory/ctx/internal/config/dir"
	cfgGitmeta "github.com/ActiveMemory/ctx/internal/config/gitmeta"
	cfgHandover "github.com/ActiveMemory/ctx/internal/config/handover"
	"github.com/ActiveMemory/ctx/internal/gitmeta"
	logWarn "github.com/ActiveMemory/ctx/internal/log/warn"
	writeHandover "github.com/ActiveMemory/ctx/internal/write/handover"
)

const testRel = ".context/handovers/20261208T090000Z-resume.md"

// written returns a handover File written at sha on branch.
func written(sha, branch string) writeHandover.File {
	return writeHandover.File{
		Frontmatter: writeHandover.Frontmatter{
			SHA:         sha,
			Branch:      branch,
			GeneratedAt: time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC),
		},
		Body: "\n## Summary\n\nWired the opt-in.\n",
	}
}

func TestCompose_SameBranchAndCommit(t *testing.T) {
	got, ok := Compose(written("abc1234", "main"),
		gitmeta.HeadRef{SHA: "abc1234", Branch: "main"}, testRel)
	want := "Source: " + testRel +
		" (generated 2026-12-08T09:00:00Z, branch main, commit abc1234)" +
		"\n\n## Summary\n\nWired the opt-in."
	if !ok || got != want {
		t.Errorf("Compose() = %q, %v; want %q, true", got, ok, want)
	}
}

func TestCompose_CommitMoved(t *testing.T) {
	got, ok := Compose(written("abc1234", "main"),
		gitmeta.HeadRef{SHA: "def5678", Branch: "main"}, testRel)
	if !ok || !strings.Contains(got, "commit abc1234; HEAD is now def5678)") {
		t.Errorf("Compose() = %q, %v; want the HEAD marker", got, ok)
	}
}

func TestCompose_AbbreviatedSHAMatches(t *testing.T) {
	full := "abc1234def5678abc1234def5678abc1234def56"
	for _, c := range []struct{ file, head string }{
		{full, "abc1234"},
		{"abc1234", full},
	} {
		got, ok := Compose(written(c.file, "main"),
			gitmeta.HeadRef{SHA: c.head, Branch: "main"}, testRel)
		if !ok || strings.Contains(got, "HEAD is now") {
			t.Errorf("file %s, head %s: Compose() = %q, %v; want no marker",
				c.file, c.head, got, ok)
		}
	}
}

func TestCompose_OtherBranchSkipped(t *testing.T) {
	got, ok := Compose(written("abc1234", "feature"),
		gitmeta.HeadRef{SHA: "abc1234", Branch: "main"}, testRel)
	if ok || got != "" {
		t.Errorf("Compose() = %q, %v; want \"\", false", got, ok)
	}
}

func TestCompose_DetachedEitherSideKept(t *testing.T) {
	for _, c := range []struct{ file, head string }{
		{cfgHandover.BranchDetached, "main"},
		{"main", cfgGitmeta.BranchDetached},
	} {
		got, ok := Compose(written("abc1234", c.file),
			gitmeta.HeadRef{SHA: "abc1234", Branch: c.head}, testRel)
		if !ok || !strings.HasPrefix(got, "Source: ") {
			t.Errorf("file %s, head %s: Compose() = %q, %v; want kept",
				c.file, c.head, got, ok)
		}
	}
}

func TestCompose_UnknownHeadKept(t *testing.T) {
	got, ok := Compose(written("abc1234", "main"), gitmeta.HeadRef{}, testRel)
	if !ok || !strings.HasPrefix(got, "Source: ") ||
		strings.Contains(got, "HEAD is now") {
		t.Errorf("Compose() = %q, %v; want kept without a marker", got, ok)
	}
}

// captureWarnings routes warnings into a buffer until the test ends.
func captureWarnings(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	t.Cleanup(logWarn.SetSink(&buf))
	return &buf
}

// writeBrief writes a handover whose summary is marker under
// root/.context and returns the context directory.
func writeBrief(t *testing.T, root, marker, commit string) string {
	t.Helper()
	ctxDir := filepath.Join(root, dir.Context)
	if _, err := writeHandover.Write(
		filepath.Join(ctxDir, cfgHandover.Subdir),
		filepath.Join(root, "closeouts"), filepath.Join(root, "archive"),
		root, writeHandover.Entry{
			Title: "resume", Summary: marker, Next: "Run the gate.",
			CommitOverride: commit, NoFold: true,
		},
	); err != nil {
		t.Fatalf("write handover: %v", err)
	}
	return ctxDir
}

func TestLoad_AbsentDirIsSilent(t *testing.T) {
	warned := captureWarnings(t)
	if got := Load(filepath.Join(t.TempDir(), dir.Context)); got != "" {
		t.Errorf("Load() = %q; want \"\"", got)
	}
	if warned.Len() != 0 {
		t.Errorf("unexpected warning %q", warned.String())
	}
}

func TestLoad_UnresolvedHeadWarnsAndKeeps(t *testing.T) {
	t.Setenv(cfgGitmeta.EnvCtxTaskCommit, "")
	t.Setenv(cfgGitmeta.EnvGithubActions, "")
	root := t.TempDir()
	// Stop git from finding a repository above the temp dir.
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(root))
	ctxDir := writeBrief(t, root, "NOGIT-MARKER", "abc1234")
	warned := captureWarnings(t)

	got := Load(ctxDir)
	if !strings.HasPrefix(got, "Source: .context/handovers/") ||
		!strings.Contains(got, "commit abc1234)") ||
		!strings.Contains(got, "NOGIT-MARKER") {
		t.Errorf("Load() = %q; want the brief kept", got)
	}
	if w := warned.String(); !strings.Contains(w, "cannot resolve HEAD") {
		t.Errorf("warning = %q; want the unresolved HEAD named", w)
	}
}

func TestLoad_BrokenNewestWarnsAndSkips(t *testing.T) {
	root := t.TempDir()
	ctxDir := writeBrief(t, root, "OLDER-MARKER", "abc1234")
	broken := "20991231T235959Z-broken.md"
	if err := os.WriteFile(
		filepath.Join(ctxDir, cfgHandover.Subdir, broken),
		[]byte("---\ntitle: broken\n"), 0o600,
	); err != nil {
		t.Fatalf("write broken handover: %v", err)
	}
	warned := captureWarnings(t)

	if got := Load(ctxDir); got != "" {
		t.Errorf("Load() = %q; want \"\" and never the older brief", got)
	}
	// The warning names the file from the project root, as the
	// other-branch warning and the packet's source line do.
	want := "ctx: handover left out of the packet: latest handover " +
		".context/handovers/" + broken + " is unreadable: "
	if w := warned.String(); !strings.HasPrefix(w, want) ||
		strings.Contains(w, root) {
		t.Errorf("warning = %q; want it to start %q", w, want)
	}
}

func TestLoad_OtherBranchWarns(t *testing.T) {
	t.Setenv(cfgGitmeta.EnvCtxTaskCommit, "")
	t.Setenv(cfgGitmeta.EnvGithubActions, "")
	t.Setenv(cfgGitmeta.EnvGithubSHA, "")
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not on PATH")
	}
	root := t.TempDir()
	runGit := func(args ...string) {
		t.Helper()
		//nolint:gosec // G204: test fixture, args are hardcoded literals
		cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	runGit("init", "--initial-branch=trunk")
	runGit("config", "user.email", "test@example.com")
	runGit("config", "user.name", "Test")
	runGit("config", "commit.gpgsign", "false")
	runGit("config", "tag.gpgsign", "false")
	runGit("commit", "--allow-empty", "-m", "init")
	ctxDir := writeBrief(t, root, "TRUNK-MARKER", "")
	warned := captureWarnings(t)

	got := Load(ctxDir)
	if !strings.HasPrefix(got, "Source: .context/handovers/") ||
		!strings.Contains(got, "branch trunk") ||
		!strings.Contains(got, "TRUNK-MARKER") ||
		strings.Contains(got, "HEAD is now") {
		t.Errorf("same branch: Load() = %q", got)
	}
	if warned.Len() != 0 {
		t.Errorf("same branch: unexpected warning %q", warned.String())
	}

	runGit("branch", "-m", "other")
	if got := Load(ctxDir); got != "" {
		t.Errorf("other branch: Load() = %q; want \"\"", got)
	}
	want := "written on branch trunk, current branch is other"
	if w := warned.String(); !strings.Contains(w, want) {
		t.Errorf("warning = %q; want it to contain %q", w, want)
	}
}
