//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package dream_test

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	cfgDream "github.com/ActiveMemory/ctx/internal/config/dream"
	cfgFs "github.com/ActiveMemory/ctx/internal/config/fs"
	"github.com/ActiveMemory/ctx/internal/dream"
	errFs "github.com/ActiveMemory/ctx/internal/err/fs"
	logWarn "github.com/ActiveMemory/ctx/internal/log/warn"
)

// pruneDays is the retention window the prune tests use.
const pruneDays = 30

// pruneNow is the clock the prune tests pass to Prune.
var pruneNow = time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)

// pruneCutoff is the instant before which pruneDays expires an entry.
var pruneCutoff = pruneNow.AddDate(0, 0, -pruneDays)

// stampAt formats at as a run directory name.
func stampAt(at time.Time) string {
	return at.UTC().Format(cfgDream.RunTimeLayout)
}

// exists reports whether path exists, failing on any other stat error.
func exists(t *testing.T, path string) bool {
	t.Helper()
	_, statErr := os.Stat(path)
	if statErr == nil {
		return true
	}
	if !os.IsNotExist(statErr) {
		t.Fatalf("stat %s: %v", path, statErr)
	}
	return false
}

// writeAged writes content to path and sets its modification time.
func writeAged(t *testing.T, path, content string, mtime time.Time) {
	t.Helper()
	if wrErr := writeFixture(path, content); wrErr != nil {
		t.Fatalf("write %s: %v", path, wrErr)
	}
	if chErr := os.Chtimes(path, mtime, mtime); chErr != nil {
		t.Fatalf("chtimes %s: %v", path, chErr)
	}
}

// prune runs Prune with the test window and clock, failing on error.
func prune(t *testing.T, dreamsDir string) {
	t.Helper()
	if pruneErr := dream.Prune(
		dreamsDir, pruneDays, pruneNow,
	); pruneErr != nil {
		t.Fatalf("Prune: %v", pruneErr)
	}
}

// TestPruneRunDirsByName removes the run directories under dreams/,
// failed/ and staging/ whose timestamp name is older than the cutoff,
// keeps the one named at the cutoff and newer ones, and leaves a
// timestamp-named file alone.
func TestPruneRunDirsByName(t *testing.T) {
	dreamsDir := filepath.Join(t.TempDir(), "dreams")
	expired := stampAt(pruneCutoff.Add(-time.Second))
	kept := []string{stampAt(pruneCutoff), stampAt(pruneNow)}
	parents := []string{
		dreamsDir,
		filepath.Join(dreamsDir, cfgDream.DirFailedRuns),
		filepath.Join(dreamsDir, cfgDream.DirStaging),
	}
	for _, parent := range parents {
		for _, stamp := range append([]string{expired}, kept...) {
			path := filepath.Join(parent, stamp, cfgDream.FileProposals)
			if wrErr := writeFixture(path, "[]"); wrErr != nil {
				t.Fatalf("seed %s: %v", path, wrErr)
			}
		}
	}
	strayFile := filepath.Join(dreamsDir, "20200101T000000Z")
	if wrErr := writeFixture(strayFile, "x"); wrErr != nil {
		t.Fatalf("seed %s: %v", strayFile, wrErr)
	}

	prune(t, dreamsDir)

	for _, parent := range parents {
		if exists(t, filepath.Join(parent, expired)) {
			t.Errorf("expired run %s survived under %s", expired, parent)
		}
		for _, stamp := range kept {
			if !exists(t, filepath.Join(parent, stamp)) {
				t.Errorf("run %s removed under %s", stamp, parent)
			}
		}
	}
	if !exists(t, strayFile) {
		t.Error("a timestamp-named file was removed")
	}
}

// TestPruneDigestsByModTime removes the episode digests and the
// completion drafts last modified before the cutoff, keeps newer ones,
// and leaves any other file in episodes/ or drafts/ alone.
func TestPruneDigestsByModTime(t *testing.T) {
	for _, sub := range []string{cfgDream.DirEpisodes, cfgDream.DirDrafts} {
		t.Run(sub, func(t *testing.T) {
			dreamsDir := filepath.Join(t.TempDir(), "dreams")
			dir := filepath.Join(dreamsDir, sub)
			old := filepath.Join(dir, "old.json")
			fresh := filepath.Join(dir, "fresh.json")
			notes := filepath.Join(dir, "notes.txt")
			writeAged(t, old, "{}", pruneCutoff.Add(-time.Hour))
			writeAged(t, fresh, "{}", pruneCutoff.Add(time.Hour))
			writeAged(t, notes, "x", pruneCutoff.Add(-time.Hour))

			prune(t, dreamsDir)

			if exists(t, old) {
				t.Errorf("an expired %s file survived", sub)
			}
			for _, path := range []string{fresh, notes} {
				if !exists(t, path) {
					t.Errorf("%s was removed", path)
				}
			}
		})
	}
}

// TestPruneKeepsNotebookFiles leaves every other notebook entry byte
// for byte, however old: the ledger, the state, the lock, the
// failmark, a backup, a subdirectory and any other top-level file.
func TestPruneKeepsNotebookFiles(t *testing.T) {
	dreamsDir := filepath.Join(t.TempDir(), "dreams")
	files := map[string]string{
		cfgDream.FileLedger:            "- ledger line\n",
		cfgDream.FileState:             `{"sources":[]}`,
		cfgDream.FileLock:              "",
		cfgDream.FileFailed:            "failed\n",
		"draft.md.bak":                 "backup\n",
		filepath.Join("notes", "n.md"): "note\n",
		"sessions-index.json":          "{}",
	}
	for name, content := range files {
		writeAged(t, filepath.Join(dreamsDir, name), content,
			pruneNow.AddDate(-1, 0, 0))
	}

	prune(t, dreamsDir)

	for name, content := range files {
		got, readErr := os.ReadFile(filepath.Join(dreamsDir, name))
		if readErr != nil || string(got) != content {
			t.Errorf("%s = %q, %v; want %q unchanged",
				name, got, readErr, content)
		}
	}
}

// TestPruneDisabledOrAbsent removes nothing for a non-positive window
// and returns nil when dreams/ or its subdirectories do not exist.
func TestPruneDisabledOrAbsent(t *testing.T) {
	for _, days := range []int{0, -1} {
		dreamsDir := filepath.Join(t.TempDir(), "dreams")
		run := filepath.Join(dreamsDir, stampAt(pruneNow.AddDate(-1, 0, 0)))
		digest := filepath.Join(dreamsDir, cfgDream.DirEpisodes, "s1.json")
		if wrErr := writeFixture(
			filepath.Join(run, cfgDream.FileProposals), "[]",
		); wrErr != nil {
			t.Fatalf("seed run: %v", wrErr)
		}
		writeAged(t, digest, "{}", pruneNow.AddDate(-1, 0, 0))
		if pruneErr := dream.Prune(dreamsDir, days, pruneNow); pruneErr != nil {
			t.Fatalf("Prune(days=%d): %v", days, pruneErr)
		}
		if !exists(t, run) || !exists(t, digest) {
			t.Fatalf("Prune(days=%d) removed an entry", days)
		}
	}
	prune(t, filepath.Join(t.TempDir(), "dreams"))
	notebookOnly := filepath.Join(t.TempDir(), "dreams")
	if wrErr := writeFixture(
		filepath.Join(notebookOnly, cfgDream.FileLedger), "",
	); wrErr != nil {
		t.Fatalf("seed ledger: %v", wrErr)
	}
	prune(t, notebookOnly)
}

// TestPruneListingFailure reports a run directory Prune cannot list as
// a directory read failure that names it, not as a proposals read. A
// NUL byte in the path makes the listing fail on every OS.
func TestPruneListingFailure(t *testing.T) {
	dreamsDir := filepath.Join(t.TempDir(), "dreams\x00")
	pruneErr := dream.Prune(dreamsDir, pruneDays, pruneNow)
	want := errFs.ReadDirectory(dreamsDir, errors.Unwrap(pruneErr))
	if pruneErr == nil || pruneErr.Error() != want.Error() {
		t.Fatalf("Prune = %v, want %v", pruneErr, want)
	}
}

// TestPruneKeepsCitedEvidenceLive prunes an old digest that a retained
// run still cites: the proposal stays listed and resolvable through
// the run's frozen copy, while its copy in an expired run goes with
// that run.
func TestPruneKeepsCitedEvidenceLive(t *testing.T) {
	dreamsDir := filepath.Join(t.TempDir(), "dreams")
	expired := stampAt(pruneCutoff.Add(-time.Hour))
	retained := stampAt(pruneNow.Add(-time.Hour))
	p := cites("ep", "crlf-drift")
	writeNamedRun(t, dreamsDir, expired, []dream.Proposal{p})
	runDir := writeNamedRun(t, dreamsDir, retained, []dream.Proposal{p})
	for _, f := range []string{"s1.json", "s2.json"} {
		writeAged(t, filepath.Join(dreamsDir, cfgDream.DirEpisodes, f),
			"{}", pruneCutoff.Add(-time.Hour))
		if wrErr := writeFixture(
			filepath.Join(runDir, cfgDream.DirEpisodes, f), "{}",
		); wrErr != nil {
			t.Fatalf("freeze %s: %v", f, wrErr)
		}
	}

	prune(t, dreamsDir)

	if exists(t, filepath.Join(dreamsDir, cfgDream.DirEpisodes, "s1.json")) {
		t.Fatal("the expired canonical digest survived")
	}
	if exists(t, filepath.Join(dreamsDir, expired)) {
		t.Fatal("the expired run survived")
	}
	if got := pendingIDs(t, dreamsDir, nil); !reflect.DeepEqual(
		got, []string{"ep"},
	) {
		t.Fatalf("pending = %v, want [ep]", got)
	}
	found, findErr := dream.FindProposalAcrossRuns(
		filepath.Dir(dreamsDir), dreamsDir, "ep",
	)
	if findErr != nil || found.Run != retained {
		t.Fatalf("Find(ep) = %+v, %v; want run %s", found, findErr, retained)
	}
}

// pinDir keeps dir from being removed until the test ends: a file held
// open inside it on Windows, an inaccessible directory elsewhere.
func pinDir(t *testing.T, dir string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		held, openErr := os.Open(filepath.Join(dir, cfgDream.FileProposals))
		if openErr != nil {
			t.Fatalf("hold %s open: %v", dir, openErr)
		}
		t.Cleanup(func() { _ = held.Close() })
		return
	}
	if os.Geteuid() == 0 {
		t.Skip("root removes entries of an inaccessible directory")
	}
	if chErr := os.Chmod(dir, 0); chErr != nil {
		t.Fatalf("chmod %s: %v", dir, chErr)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, cfgFs.PermKeyDir) })
}

// TestPruneWarnsAndContinues warns with the path of an expired run it
// cannot remove and still removes the other expired entries. Not
// parallel: the warning sink is process-global.
func TestPruneWarnsAndContinues(t *testing.T) {
	dreamsDir := filepath.Join(t.TempDir(), "dreams")
	stamp := stampAt(pruneCutoff.Add(-time.Hour))
	stuck := filepath.Join(dreamsDir, stamp)
	removable := filepath.Join(dreamsDir, cfgDream.DirFailedRuns, stamp)
	for _, dir := range []string{stuck, removable} {
		if wrErr := writeFixture(
			filepath.Join(dir, cfgDream.FileProposals), "[]",
		); wrErr != nil {
			t.Fatalf("seed %s: %v", dir, wrErr)
		}
	}
	pinDir(t, stuck)
	var warned bytes.Buffer
	defer logWarn.SetSink(&warned)()

	prune(t, dreamsDir)

	if !strings.Contains(warned.String(), stuck) {
		t.Fatalf("warning %q does not name %s", warned.String(), stuck)
	}
	if exists(t, removable) {
		t.Fatal("prune stopped at the first failure")
	}
}
