//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package handover_test

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	cfgKB "github.com/ActiveMemory/ctx/internal/config/kb"
	errHandover "github.com/ActiveMemory/ctx/internal/err/handover"
	"github.com/ActiveMemory/ctx/internal/write/closeout"
	"github.com/ActiveMemory/ctx/internal/write/handover"
)

func gitInit(t *testing.T, root string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skipf("git not on PATH: %v", err)
	}
	for _, args := range [][]string{
		{"init", "-q"},
		{"config", "user.email", "test@example.com"},
		{"config", "user.name", "Test User"},
		// The developer's global config may set commit.gpgsign; a
		// test must never reach for the GPG agent (pinentry hijacks
		// the terminal and hangs the run). Local config wins.
		{"config", "commit.gpgsign", "false"},
		{"config", "tag.gpgsign", "false"},
		{"commit", "--allow-empty", "-m", "init", "-q"},
	} {
		//nolint:gosec // G204: test fixture, args are hardcoded above
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
}

func TestWrite_HappyPathWithFold(t *testing.T) {
	root := t.TempDir()
	gitInit(t, root)
	handoversDir := filepath.Join(root, "handovers")
	closeoutsDir := filepath.Join(root, "closeouts")
	archiveDir := filepath.Join(root, "archive")

	// Pre-create a closeout that will be folded.
	_, err := closeout.Write(
		closeoutsDir, root, cfgKB.CloseoutModeIngest,
		"topic-page", "bootstrap", "## What changed\n\nstuff\n",
	)
	if err != nil {
		t.Fatalf("seed closeout: %v", err)
	}

	res, err := handover.Write(
		handoversDir, closeoutsDir, archiveDir, root,
		handover.Entry{
			Title:    "First Session",
			Summary:  "did the thing",
			Facts:    "established fact A",
			Verified: "modified foo.go; go test passed",
			DeadEnds: "no failed approaches in this stretch",
			Next:     "do the other thing",
		},
	)
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	if res.File.Path == "" {
		t.Fatal("Write returned empty path")
	}
	if !strings.HasSuffix(res.File.Path, "-first-session.md") {
		t.Errorf("filename: got %s", res.File.Path)
	}
	if len(res.FoldedCloseouts) != 1 {
		t.Errorf("folded count: want 1; got %d", len(res.FoldedCloseouts))
	}
	for _, sec := range []string{
		"## Summary",
		"## Established facts",
		"## Applied changes and verification",
		"## Dead ends",
		"## Next session",
		"## Folded closeouts",
	} {
		if !strings.Contains(res.File.Body, sec) {
			t.Errorf("section %q missing from body:\n%s", sec, res.File.Body)
		}
	}
	// Verify canonical section ordering.
	idxSummary := strings.Index(res.File.Body, "## Summary")
	idxFacts := strings.Index(res.File.Body, "## Established facts")
	idxVerified := strings.Index(res.File.Body, "## Applied changes and verification")
	idxDeadEnds := strings.Index(res.File.Body, "## Dead ends")
	idxNext := strings.Index(res.File.Body, "## Next session")
	if idxSummary >= idxFacts || idxFacts >= idxVerified || idxVerified >= idxDeadEnds || idxDeadEnds >= idxNext {
		t.Errorf("sections out of order in body:\n%s", res.File.Body)
	}
	// Source closeout should have been archived.
	if _, statErr := os.Stat(res.FoldedCloseouts[0].Path); !errors.Is(statErr, os.ErrNotExist) {
		t.Errorf("folded closeout still in source: %v", statErr)
	}
}

func TestWrite_NoFoldKeepsCloseouts(t *testing.T) {
	root := t.TempDir()
	gitInit(t, root)
	handoversDir := filepath.Join(root, "handovers")
	closeoutsDir := filepath.Join(root, "closeouts")
	archiveDir := filepath.Join(root, "archive")

	f, err := closeout.Write(
		closeoutsDir, root, cfgKB.CloseoutModeIngest, "", "", "body",
	)
	if err != nil {
		t.Fatalf("seed closeout: %v", err)
	}

	res, err := handover.Write(
		handoversDir, closeoutsDir, archiveDir, root,
		handover.Entry{
			Title:    "Mid-session checkpoint",
			Summary:  "checkpoint",
			Facts:    "facts recorded",
			Verified: "verified checks",
			DeadEnds: "no dead ends",
			Next:     "resume",
			NoFold:   true,
		},
	)
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	if len(res.FoldedCloseouts) != 0 {
		t.Errorf("expected no folds; got %d", len(res.FoldedCloseouts))
	}
	if _, statErr := os.Stat(f.Path); statErr != nil {
		t.Errorf("closeout should still exist after --no-fold: %v", statErr)
	}
}

func TestWrite_RejectsEmptyFields(t *testing.T) {
	root := t.TempDir()
	gitInit(t, root)
	dirs := struct{ h, c, a string }{
		filepath.Join(root, "handovers"),
		filepath.Join(root, "closeouts"),
		filepath.Join(root, "archive"),
	}
	cases := []handover.Entry{
		{Title: "", Summary: "s", Facts: "f", Verified: "v", DeadEnds: "d", Next: "n"},
		{Title: "t", Summary: "", Facts: "f", Verified: "v", DeadEnds: "d", Next: "n"},
		{Title: "t", Summary: "s", Facts: "f", Verified: "v", DeadEnds: "d", Next: ""},
	}
	for i, e := range cases {
		_, err := handover.Write(dirs.h, dirs.c, dirs.a, root, e)
		if err == nil {
			t.Errorf("case %d: expected error", i)
		}
	}
}

func TestWrite_OmitsEmptyBriefSections(t *testing.T) {
	root := t.TempDir()
	gitInit(t, root)
	res, err := handover.Write(
		filepath.Join(root, "handovers"),
		filepath.Join(root, "closeouts"),
		filepath.Join(root, "archive"),
		root,
		handover.Entry{Title: "t", Summary: "s", Next: "n", NoFold: true},
	)
	if err != nil {
		t.Fatalf("Write without the brief fields: %v", err)
	}
	want := "## Summary\n\ns\n\n## Next session\n\nn\n"
	if !strings.Contains(res.File.Body, want) {
		t.Errorf("body: want %q in\n%s", want, res.File.Body)
	}
}

func TestWrite_ClosesFenceAFieldLeavesOpen(t *testing.T) {
	root := t.TempDir()
	gitInit(t, root)
	list := "- ```sh\n  make test\n  ```"
	res, err := handover.Write(
		filepath.Join(root, "handovers"),
		filepath.Join(root, "closeouts"),
		filepath.Join(root, "archive"),
		root,
		handover.Entry{
			Title: "t", Summary: "s", Verified: "Ran:\n\n```text\nok x",
			DeadEnds: "d", Next: list, NoFold: true,
		},
	)
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	for _, want := range []string{
		"```text\nok x\n```\n\n## Dead ends",
		"## Next session\n\n" + list + "\n",
	} {
		if !strings.Contains(res.File.Body, want) {
			t.Errorf("body: want %q in\n%s", want, res.File.Body)
		}
	}
}

func TestLatestFile_EmptyDir(t *testing.T) {
	_, ok, err := handover.LatestFile(t.TempDir())
	if err != nil {
		t.Fatalf("LatestFile: %v", err)
	}
	if ok {
		t.Error("LatestFile reported a handover in an empty dir")
	}
}

func TestLatestFile_ReturnsMostRecent(t *testing.T) {
	root := t.TempDir()
	gitInit(t, root)
	handoversDir := filepath.Join(root, "handovers")
	closeoutsDir := filepath.Join(root, "closeouts")
	archiveDir := filepath.Join(root, "archive")

	for i, title := range []string{"first", "second"} {
		_, err := handover.Write(
			handoversDir, closeoutsDir, archiveDir, root,
			handover.Entry{
				Title:    title,
				Summary:  "s",
				Facts:    "f",
				Verified: "v",
				DeadEnds: "d",
				Next:     "n",
				NoFold:   true,
			},
		)
		if err != nil {
			t.Fatalf("Write %d: %v", i, err)
		}
		time.Sleep(20 * time.Millisecond)
	}

	latest, ok, err := handover.LatestFile(handoversDir)
	if err != nil {
		t.Fatalf("LatestFile: %v", err)
	}
	if !ok {
		t.Fatal("LatestFile found no handover after writes")
	}
	if !strings.HasSuffix(latest.Path, "-second.md") {
		t.Errorf("want second handover; got %s", latest.Path)
	}
}

// A closeout left in the queue by a --no-fold checkpoint, or
// written in the same second as the previous handover, must be
// folded and archived by the next folding handover.
func TestWrite_FoldsCloseoutsQueuedBeforeCheckpoint(t *testing.T) {
	root := t.TempDir()
	gitInit(t, root)
	handoversDir := filepath.Join(root, "handovers")
	closeoutsDir := filepath.Join(root, "closeouts")
	archiveDir := filepath.Join(root, "archive")
	entry := handover.Entry{
		Title: "t", Summary: "s", Facts: "f", Verified: "v",
		DeadEnds: "d", Next: "n",
	}

	before, err := closeout.Write(
		closeoutsDir, root, cfgKB.CloseoutModeIngest, "", "", "one",
	)
	if err != nil {
		t.Fatalf("seed closeout: %v", err)
	}
	checkpoint := entry
	checkpoint.NoFold = true
	if _, cpErr := handover.Write(
		handoversDir, closeoutsDir, archiveDir, root, checkpoint,
	); cpErr != nil {
		t.Fatalf("checkpoint: %v", cpErr)
	}
	after, err := closeout.Write(
		closeoutsDir, root, cfgKB.CloseoutModeAsk, "", "", "two",
	)
	if err != nil {
		t.Fatalf("seed closeout: %v", err)
	}

	res, err := handover.Write(
		handoversDir, closeoutsDir, archiveDir, root, entry,
	)
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	if len(res.FoldedCloseouts) != 2 {
		t.Fatalf("folded: want 2; got %d", len(res.FoldedCloseouts))
	}
	for _, f := range []closeout.File{before, after} {
		if _, statErr := os.Stat(f.Path); !errors.Is(statErr, os.ErrNotExist) {
			t.Errorf("closeout still queued: %s", f.Path)
		}
	}
}

// writeAt writes a no-fold handover titled title under dir. The
// fixed commit means no git repository is needed.
func writeAt(dir, title string) (handover.Result, error) {
	return handover.Write(
		filepath.Join(dir, "handovers"),
		filepath.Join(dir, "closeouts"),
		filepath.Join(dir, "archive"),
		dir,
		handover.Entry{
			Title: title, Summary: "s", Facts: "f", Verified: "v",
			DeadEnds: "d", Next: "n", NoFold: true,
			CommitOverride: "abc1234",
		},
	)
}

// Of two handovers written within the same second, the one written
// second is the latest even when its title sorts first.
func TestWrite_SameSecondNewestWins(t *testing.T) {
	for i := 0; i < 10; i++ {
		dir := t.TempDir()
		if _, err := writeAt(dir, "zeta"); err != nil {
			t.Fatal(err)
		}
		time.Sleep(20 * time.Millisecond)
		second, err := writeAt(dir, "alpha")
		if err != nil {
			t.Fatal(err)
		}
		got, ok, err := handover.LatestFile(filepath.Join(dir, "handovers"))
		if err != nil || !ok {
			t.Fatalf("LatestFile: ok=%v err=%v", ok, err)
		}
		if got.Path != second.File.Path {
			t.Errorf("latest %s; want %s",
				filepath.Base(got.Path), filepath.Base(second.File.Path))
		}
	}
}

func TestWrite_SameTitleKeepsBoth(t *testing.T) {
	dir := t.TempDir()
	first, err := writeAt(dir, "checkpoint")
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(20 * time.Millisecond)
	second, err := writeAt(dir, "checkpoint")
	if err != nil {
		t.Fatal(err)
	}
	if first.File.Path == second.File.Path {
		t.Fatalf("same path %s", first.File.Path)
	}
	for _, p := range []string{first.File.Path, second.File.Path} {
		if _, statErr := os.Stat(p); statErr != nil {
			t.Errorf("missing %s: %v", p, statErr)
		}
	}
}

// Two same-title writes in one millisecond collide on the name:
// the second fails with an error matching os.ErrExist and leaves
// the first handover untouched. A handover is never overwritten.
func TestWrite_NeverOverwrites(t *testing.T) {
	for i := 0; i < 50; i++ {
		dir := t.TempDir()
		first, err := writeAt(dir, "checkpoint")
		if err != nil {
			t.Fatal(err)
		}
		before, readErr := os.ReadFile(first.File.Path)
		if readErr != nil {
			t.Fatal(readErr)
		}
		second, err := writeAt(dir, "checkpoint")
		if err != nil {
			if !errors.Is(err, os.ErrExist) {
				t.Fatalf("unexpected error: %v", err)
			}
			after, afterErr := os.ReadFile(first.File.Path)
			if afterErr != nil {
				t.Fatal(afterErr)
			}
			if string(after) != string(before) {
				t.Fatal("first handover modified by colliding write")
			}
			continue
		}
		if second.File.Path == first.File.Path {
			t.Fatal("second write reused the first path")
		}
	}
}

// putHandover writes a hand-made handover named name under dir
// with the given generated-at value; an empty generatedAt leaves
// the key out, which makes the file unparseable.
func putHandover(t *testing.T, dir, name, generatedAt string) {
	t.Helper()
	content := "---\nsha: abc1234\nbranch: main\n"
	if generatedAt != "" {
		content += "generated-at: " + generatedAt + "\n"
	}
	content += "title: t\n---\n\n## Summary\n\n" + name + "\n"
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// assertLatest checks that LatestFile(dir) returns the file named
// want.
func assertLatest(t *testing.T, dir, want string) {
	t.Helper()
	got, ok, err := handover.LatestFile(dir)
	if err != nil || !ok {
		t.Fatalf("LatestFile: ok=%v err=%v", ok, err)
	}
	if filepath.Base(got.Path) != want {
		t.Errorf("latest %s; want %s", filepath.Base(got.Path), want)
	}
}

func TestLatestFile_MissingDir(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "handovers")
	_, ok, err := handover.LatestFile(missing)
	if err != nil || ok {
		t.Fatalf("want (false, nil); got (%v, %v)", ok, err)
	}
}

// Filename order, not the generated-at value, decides which
// handover is the newest.
func TestLatestFile_NameBeatsFrontmatter(t *testing.T) {
	dir := t.TempDir()
	putHandover(t, dir, "20261201T000000Z-older.md", "2026-12-02T00:00:00Z")
	putHandover(t, dir, "20261201T000100Z-newer.md", "2026-12-01T00:00:00Z")
	assertLatest(t, dir, "20261201T000100Z-newer.md")
}

func TestLatestFile_MillisecondNameBeatsOlderLegacyName(t *testing.T) {
	dir := t.TempDir()
	putHandover(t, dir, "20261201T000000Z-legacy.md", "2026-12-01T00:00:00Z")
	putHandover(t, dir, "20261201T000001.250Z-new.md",
		"2026-12-01T00:00:01.25Z")
	assertLatest(t, dir, "20261201T000001.250Z-new.md")
}

// Hand-dropped notes, directories and other extensions are never
// taken for the newest handover, even when they sort last.
func TestLatestFile_IgnoresNonHandovers(t *testing.T) {
	dir := t.TempDir()
	putHandover(t, dir, "20261201T000000Z-real.md", "2026-12-01T00:00:00Z")
	putHandover(t, dir, "notes.md", "2026-12-03T00:00:00Z")
	putHandover(t, dir, "README.md", "2026-12-03T00:00:00Z")
	putHandover(t, dir, "20261202T000000Z-draft.txt", "2026-12-02T00:00:00Z")
	if err := os.Mkdir(filepath.Join(dir, "zz-archive.md"), 0o750); err != nil {
		t.Fatal(err)
	}
	assertLatest(t, dir, "20261201T000000Z-real.md")
}

// An unparseable newest handover is an error that names it; the
// older handover is never returned in its place.
func TestLatestFile_BrokenNewest(t *testing.T) {
	dir := t.TempDir()
	putHandover(t, dir, "20261201T000000Z-good.md", "2026-12-01T00:00:00Z")
	putHandover(t, dir, "20261202T000000Z-broken.md", "")
	got, ok, err := handover.LatestFile(dir)
	if err == nil {
		t.Fatalf("want an error; got %s", got.Path)
	}
	if !strings.Contains(err.Error(), "20261202T000000Z-broken.md") {
		t.Errorf("error does not name the newest file: %v", err)
	}
	if ok || got.Path != "" {
		t.Errorf("older handover returned: ok=%v path=%s", ok, got.Path)
	}
}

// A regular file at the handovers path: Windows reports the path
// as not found, so there is no handover; Linux and macOS report
// the directory read failure.
func TestLatestFile_DirIsFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "handovers")
	if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, ok, err := handover.LatestFile(path)
	if ok {
		t.Fatal("LatestFile reported a handover for a regular file")
	}
	if runtime.GOOS == "windows" {
		if err != nil {
			t.Fatalf("want a nil error on Windows; got %v", err)
		}
		return
	}
	want := errHandover.ReadHandoversDir(errors.New("")).Error()
	if err == nil || !strings.HasPrefix(err.Error(), want) {
		t.Fatalf("want an error starting %q; got %v", want, err)
	}
}
