//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package dream_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	cfgDir "github.com/ActiveMemory/ctx/internal/config/dir"
	cfgDream "github.com/ActiveMemory/ctx/internal/config/dream"
	"github.com/ActiveMemory/ctx/internal/dream"
	errDream "github.com/ActiveMemory/ctx/internal/err/dream"
)

// fixtureRepo creates a git repo with dreams/ and ideas/ gitignored, an
// ideas/note.md source, and a dreams/ notebook dir. It returns the root
// and dreams dir so the appliers' guards pass.
func fixtureRepo(t *testing.T) (root, dreamsDir string) {
	t.Helper()
	root = t.TempDir()
	gitInit(t, root)
	dreamsDir = filepath.Join(root, cfgDir.Dreams)
	if mkErr := os.MkdirAll(dreamsDir, 0o755); mkErr != nil {
		t.Fatalf("mkdir dreams: %v", mkErr)
	}
	if wrErr := writeFixture(
		filepath.Join(root, "ideas", "note.md"), "an idea\n",
	); wrErr != nil {
		t.Fatalf("write idea: %v", wrErr)
	}
	return root, dreamsDir
}

// assertLedgerEmpty fails the test when the ledger holds any entry.
func assertLedgerEmpty(t *testing.T, dreamsDir string) {
	t.Helper()
	entries, readErr := dream.ReadLedger(dreamsDir)
	if readErr != nil {
		t.Fatalf("read ledger: %v", readErr)
	}
	if len(entries) != 0 {
		t.Fatalf("ledger must stay empty, got %+v", entries)
	}
}

// ledgerHas reports whether the ledger records a decision for id with
// the given decision and action.
func ledgerHas(
	t *testing.T, dreamsDir, id string,
	decision cfgDream.Decision, action cfgDream.ProposalAction,
) bool {
	t.Helper()
	entries, readErr := dream.ReadLedger(dreamsDir)
	if readErr != nil {
		t.Fatalf("read ledger: %v", readErr)
	}
	for _, e := range entries {
		if e.ProposalID == id &&
			e.Decision == decision && e.Action == action {
			return true
		}
	}
	return false
}

// TestAcceptArchiveMoves accepts an archive proposal: the idea moves to
// ideas/done/ and the ledger records an accepted archive.
func TestAcceptArchiveMoves(t *testing.T) {
	root, dreamsDir := fixtureRepo(t)
	p := dream.Proposal{
		ID:         "d-001",
		Targets:    []string{"ideas/note.md"},
		Status:     cfgDream.StatusImplemented,
		Action:     cfgDream.ActionArchive,
		Confidence: cfgDream.ConfidenceHigh,
	}

	res, err := dream.Accept(root, dreamsDir, p, "")
	if err != nil {
		t.Fatalf("Accept archive: %v", err)
	}
	if !res.Performed || res.Generative {
		t.Fatalf("archive must be performed mechanically: %+v", res)
	}
	if _, statErr := os.Stat(
		filepath.Join(root, "ideas", "note.md"),
	); !os.IsNotExist(statErr) {
		t.Fatal("source should have been moved out of ideas/")
	}
	if _, statErr := os.Stat(
		filepath.Join(root, "ideas", "done", "note.md"),
	); statErr != nil {
		t.Fatalf("source should be in ideas/done/: %v", statErr)
	}
	if !ledgerHas(
		t, dreamsDir, "d-001",
		cfgDream.DecisionAccepted, cfgDream.ActionArchive,
	) {
		t.Fatal("ledger missing accepted archive")
	}
}

// TestAcceptArchiveRefusesExistingDestination archives two ideas that
// share a base name: the first moves to ideas/done/, the second is
// refused before the move, so neither idea is lost and the ledger
// records only the first.
func TestAcceptArchiveRefusesExistingDestination(t *testing.T) {
	root, dreamsDir := fixtureRepo(t)
	first := filepath.Join("ideas", "x", "a.md")
	second := filepath.Join("ideas", "y", "a.md")
	for path, body := range map[string]string{
		first: "idea from x\n", second: "idea from y\n",
	} {
		if wrErr := writeFixture(
			filepath.Join(root, path), body,
		); wrErr != nil {
			t.Fatalf("write %s: %v", path, wrErr)
		}
	}
	archiveOf := func(id, target string) dream.Proposal {
		return dream.Proposal{
			ID:         id,
			Targets:    []string{target},
			Status:     cfgDream.StatusImplemented,
			Action:     cfgDream.ActionArchive,
			Confidence: cfgDream.ConfidenceHigh,
		}
	}

	if _, err := dream.Accept(
		root, dreamsDir, archiveOf("d-x", first), "",
	); err != nil {
		t.Fatalf("Accept first archive: %v", err)
	}
	done := filepath.Join(root, "ideas", "done", "a.md")
	_, err := dream.Accept(root, dreamsDir, archiveOf("d-y", second), "")
	want := errDream.ArchiveExists(second, done).Error()
	if err == nil || err.Error() != want {
		t.Fatalf("Accept second archive = %v, want %q", err, want)
	}
	for path, body := range map[string]string{
		done: "idea from x\n", filepath.Join(root, second): "idea from y\n",
	} {
		got, readErr := os.ReadFile(path)
		if readErr != nil || string(got) != body {
			t.Fatalf("%s = %q, %v; want %q", path, got, readErr, body)
		}
	}
	if ledgerHas(
		t, dreamsDir, "d-y",
		cfgDream.DecisionAccepted, cfgDream.ActionArchive,
	) {
		t.Fatal("a refused archive must not reach the ledger")
	}
}

// TestAcceptMarkBlogTagsInPlace accepts a mark-blog proposal: the idea
// stays in place, gains the blog marker, and the ledger records it.
func TestAcceptMarkBlogTagsInPlace(t *testing.T) {
	root, dreamsDir := fixtureRepo(t)
	p := dream.Proposal{
		ID:         "d-002",
		Targets:    []string{"ideas/note.md"},
		Status:     cfgDream.StatusBlogCandidate,
		Action:     cfgDream.ActionMarkBlog,
		Confidence: cfgDream.ConfidenceMed,
	}

	if _, err := dream.Accept(root, dreamsDir, p, ""); err != nil {
		t.Fatalf("Accept mark-blog: %v", err)
	}
	data, readErr := os.ReadFile(
		filepath.Join(root, "ideas", "note.md"),
	)
	if readErr != nil {
		t.Fatalf("read tagged idea: %v", readErr)
	}
	if !strings.Contains(string(data), cfgDream.BlogMarker) {
		t.Fatal("mark-blog should append the blog marker in place")
	}
	if !ledgerHas(
		t, dreamsDir, "d-002",
		cfgDream.DecisionAccepted, cfgDream.ActionMarkBlog,
	) {
		t.Fatal("ledger missing accepted mark-blog")
	}
}

// TestAcceptMarkBlogMissingTargetRefused refuses to tag an idea file
// that no longer exists: no file is created and no decision recorded.
func TestAcceptMarkBlogMissingTargetRefused(t *testing.T) {
	root, dreamsDir := fixtureRepo(t)
	p := dream.Proposal{
		ID:         "d-gone",
		Targets:    []string{"ideas/gone.md"},
		Status:     cfgDream.StatusBlogCandidate,
		Action:     cfgDream.ActionMarkBlog,
		Confidence: cfgDream.ConfidenceMed,
	}

	if _, err := dream.Accept(root, dreamsDir, p, ""); err == nil {
		t.Fatal("Accept mark-blog on a missing idea must error")
	}
	gone := filepath.Join(root, "ideas", "gone.md")
	if _, statErr := os.Stat(gone); !os.IsNotExist(statErr) {
		t.Fatalf("mark-blog must not create %s: %v", gone, statErr)
	}
	if ledgerHas(
		t, dreamsDir, "d-gone",
		cfgDream.DecisionAccepted, cfgDream.ActionMarkBlog,
	) {
		t.Fatal("a refused mark-blog must not reach the ledger")
	}
}

// TestAcceptMarkBlogRefusesSymlinkAndDir refuses to append a blog
// marker to a directory or symlink under ideas/.
func TestAcceptMarkBlogRefusesSymlinkAndDir(t *testing.T) {
	root, dreamsDir := fixtureRepo(t)
	if mkErr := os.MkdirAll(
		filepath.Join(root, "ideas", "subdir"), 0o755,
	); mkErr != nil {
		t.Fatalf("mkdir subdir: %v", mkErr)
	}
	dirProp := dream.Proposal{
		ID:         "d-dir",
		Targets:    []string{"ideas/subdir"},
		Status:     cfgDream.StatusBlogCandidate,
		Action:     cfgDream.ActionMarkBlog,
		Confidence: cfgDream.ConfidenceMed,
	}
	if _, err := dream.Accept(root, dreamsDir, dirProp, ""); err == nil {
		t.Fatal("mark-blog on a directory must error")
	}
	linkPath := filepath.Join(root, "ideas", "link.md")
	if symErr := os.Symlink("note.md", linkPath); symErr != nil {
		t.Skipf("symlink unavailable: %v", symErr)
	}
	linkProp := dream.Proposal{
		ID:         "d-link",
		Targets:    []string{"ideas/link.md"},
		Status:     cfgDream.StatusBlogCandidate,
		Action:     cfgDream.ActionMarkBlog,
		Confidence: cfgDream.ConfidenceMed,
	}
	if _, err := dream.Accept(root, dreamsDir, linkProp, ""); err == nil {
		t.Fatal("mark-blog on a symlink must error")
	}
	data, readErr := os.ReadFile(filepath.Join(root, "ideas", "note.md"))
	if readErr != nil || strings.Contains(string(data), cfgDream.BlogMarker) {
		t.Fatalf("symlink target modified: %q (%v)", data, readErr)
	}
	assertLedgerEmpty(t, dreamsDir)
}

// TestAcceptArchiveRefusesDirAndDanglingDestAllowsFileSymlink checks
// that archive refuses missing sources and directories without
// creating ideas/done/, allows archiving file symlinks as links, and
// refuses overwriting a dangling symlink already at ideas/done/.
func TestAcceptArchiveRefusesDirAndDanglingDestAllowsFileSymlink(
	t *testing.T,
) {
	root, dreamsDir := fixtureRepo(t)
	doneDir := filepath.Join(root, "ideas", "done")
	if mkErr := os.MkdirAll(
		filepath.Join(root, "ideas", "subdir"), 0o755,
	); mkErr != nil {
		t.Fatalf("mkdir subdir: %v", mkErr)
	}
	for _, target := range []string{"ideas/missing.md", "ideas/subdir"} {
		p := dream.Proposal{
			ID:         "d-bad-" + filepath.Base(target),
			Targets:    []string{target},
			Status:     cfgDream.StatusImplemented,
			Action:     cfgDream.ActionArchive,
			Confidence: cfgDream.ConfidenceHigh,
		}
		if _, err := dream.Accept(root, dreamsDir, p, ""); err == nil {
			t.Fatalf("archive of %q must error", target)
		}
	}
	if _, statErr := os.Lstat(doneDir); !os.IsNotExist(statErr) {
		t.Fatalf("ideas/done must not be created on refused source: %v", statErr)
	}
	assertLedgerEmpty(t, dreamsDir)

	linkPath := filepath.Join(root, "ideas", "link.md")
	if symErr := os.Symlink("note.md", linkPath); symErr != nil {
		t.Skipf("symlink unavailable: %v", symErr)
	}
	linkProp := dream.Proposal{
		ID:         "d-symlink",
		Targets:    []string{"ideas/link.md"},
		Status:     cfgDream.StatusImplemented,
		Action:     cfgDream.ActionArchive,
		Confidence: cfgDream.ConfidenceHigh,
	}
	if _, err := dream.Accept(root, dreamsDir, linkProp, ""); err != nil {
		t.Fatalf("archive of file symlink failed: %v", err)
	}
	dstLink := filepath.Join(doneDir, "link.md")
	fi, lstatErr := os.Lstat(dstLink)
	if lstatErr != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("archived link = %v, %v; want symlink", fi, lstatErr)
	}

	if wrErr := writeFixture(
		filepath.Join(root, "ideas", "dup.md"), "real\n",
	); wrErr != nil {
		t.Fatalf("write dup: %v", wrErr)
	}
	dangling := filepath.Join(doneDir, "dup.md")
	if symErr := os.Symlink("nonexistent.md", dangling); symErr != nil {
		t.Fatalf("symlink dangling: %v", symErr)
	}
	dupProp := dream.Proposal{
		ID:         "d-dup",
		Targets:    []string{"ideas/dup.md"},
		Status:     cfgDream.StatusImplemented,
		Action:     cfgDream.ActionArchive,
		Confidence: cfgDream.ConfidenceHigh,
	}
	_, err := dream.Accept(root, dreamsDir, dupProp, "")
	want := errDream.ArchiveExists("ideas/dup.md", dangling).Error()
	if err == nil || err.Error() != want {
		t.Fatalf("archive over dangling symlink = %v, want %q", err, want)
	}
	if _, statErr := os.Lstat(filepath.Join(root, "ideas", "dup.md")); statErr != nil {
		t.Fatalf("source dup.md should stay in place: %v", statErr)
	}
	if target, readErr := os.Readlink(dangling); readErr != nil || target != "nonexistent.md" {
		t.Fatalf("dangling destination changed: %q (%v)", target, readErr)
	}
}

// TestAcceptKeepNoMutation accepts a keep proposal: no file changes,
// ledger records it.
func TestAcceptKeepNoMutation(t *testing.T) {
	root, dreamsDir := fixtureRepo(t)
	p := dream.Proposal{
		ID:         "d-003",
		Targets:    []string{"ideas/note.md"},
		Status:     cfgDream.StatusMeritorious,
		Action:     cfgDream.ActionKeep,
		Confidence: cfgDream.ConfidenceLow,
	}

	if _, err := dream.Accept(root, dreamsDir, p, ""); err != nil {
		t.Fatalf("Accept keep: %v", err)
	}
	if _, statErr := os.Stat(
		filepath.Join(root, "ideas", "note.md"),
	); statErr != nil {
		t.Fatalf("keep must not move the source: %v", statErr)
	}
	if !ledgerHas(
		t, dreamsDir, "d-003",
		cfgDream.DecisionAccepted, cfgDream.ActionKeep,
	) {
		t.Fatal("ledger missing accepted keep")
	}
}

// TestAcceptPromoteIsGenerative accepts a promote: no mutation here, the
// result is generative, and nothing is recorded, so the proposal stays
// pending until its artifact is completed.
func TestAcceptPromoteIsGenerative(t *testing.T) {
	root, dreamsDir := fixtureRepo(t)
	p := dream.Proposal{
		ID:         "d-004",
		Targets:    []string{"ideas/note.md"},
		Status:     cfgDream.StatusMeritorious,
		Action:     cfgDream.ActionPromote,
		Confidence: cfgDream.ConfidenceHigh,
	}

	res, err := dream.Accept(root, dreamsDir, p, "")
	if err != nil {
		t.Fatalf("Accept promote: %v", err)
	}
	if !res.Generative || res.Performed {
		t.Fatalf("promote must be generative, not performed: %+v", res)
	}
	if _, statErr := os.Stat(
		filepath.Join(root, "ideas", "note.md"),
	); statErr != nil {
		t.Fatal("promote must not move the source from the CLI")
	}
	assertLedgerEmpty(t, dreamsDir)
}

// TestRejectRecordsNoMutation rejects a proposal: no file changes, the
// ledger records a rejection.
func TestRejectRecordsNoMutation(t *testing.T) {
	root, dreamsDir := fixtureRepo(t)
	p := dream.Proposal{
		ID:         "d-005",
		Targets:    []string{"ideas/note.md"},
		Status:     cfgDream.StatusSidenote,
		Action:     cfgDream.ActionArchive,
		Confidence: cfgDream.ConfidenceLow,
	}

	res, err := dream.Reject(dreamsDir, p, "not now")
	if err != nil {
		t.Fatalf("Reject: %v", err)
	}
	if !res.Performed {
		t.Fatal("reject is a recorded, performed disposition")
	}
	if _, statErr := os.Stat(
		filepath.Join(root, "ideas", "note.md"),
	); statErr != nil {
		t.Fatal("reject must not move the source")
	}
	if !ledgerHas(
		t, dreamsDir, "d-005",
		cfgDream.DecisionRejected, cfgDream.ActionArchive,
	) {
		t.Fatal("ledger missing rejection")
	}
}

// TestAmendAppliesDifferentAction amends an archive proposal to keep:
// the source stays and the ledger records an amended keep.
func TestAmendAppliesDifferentAction(t *testing.T) {
	root, dreamsDir := fixtureRepo(t)
	p := dream.Proposal{
		ID:         "d-006",
		Targets:    []string{"ideas/note.md"},
		Status:     cfgDream.StatusMeritorious,
		Action:     cfgDream.ActionArchive,
		Confidence: cfgDream.ConfidenceMed,
	}

	res, err := dream.Amend(root, dreamsDir, p, cfgDream.ActionKeep, "")
	if err != nil {
		t.Fatalf("Amend: %v", err)
	}
	if res.Action != cfgDream.ActionKeep {
		t.Fatalf("amended action = %q, want keep", res.Action)
	}
	if _, statErr := os.Stat(
		filepath.Join(root, "ideas", "note.md"),
	); statErr != nil {
		t.Fatal("amend-to-keep must not move the source")
	}
	if !ledgerHas(
		t, dreamsDir, "d-006",
		cfgDream.DecisionAmended, cfgDream.ActionKeep,
	) {
		t.Fatal("ledger missing amended keep")
	}
}

// TestAmendUnknownActionRefused rejects an unrecognized amend action
// before any mutation or ledger write.
func TestAmendUnknownActionRefused(t *testing.T) {
	root, dreamsDir := fixtureRepo(t)
	p := dream.Proposal{
		ID:         "d-007",
		Targets:    []string{"ideas/note.md"},
		Status:     cfgDream.StatusMeritorious,
		Action:     cfgDream.ActionKeep,
		Confidence: cfgDream.ConfidenceMed,
	}

	if _, err := dream.Amend(
		root, dreamsDir, p, "obliterate", "",
	); err == nil {
		t.Fatal("unknown action must be refused")
	}
	entries, _ := dream.ReadLedger(dreamsDir)
	if len(entries) != 0 {
		t.Fatal("unknown action must not write a ledger entry")
	}
}

// TestAcceptGuardRefusesTrackedTarget refuses an archive whose target
// resolves to a tracked path (the don't-leak guard).
func TestAcceptGuardRefusesTrackedTarget(t *testing.T) {
	root, dreamsDir := fixtureRepo(t)
	// A tracked top-level file: .gitignore is committed by gitInit.
	p := dream.Proposal{
		ID:         "d-008",
		Targets:    []string{".gitignore"},
		Status:     cfgDream.StatusImplemented,
		Action:     cfgDream.ActionMarkBlog,
		Confidence: cfgDream.ConfidenceHigh,
	}

	if _, err := dream.Accept(root, dreamsDir, p, ""); err == nil {
		t.Fatal("write to a tracked path must be refused by the guard")
	}
	entries, _ := dream.ReadLedger(dreamsDir)
	if len(entries) != 0 {
		t.Fatal("a guard refusal must not write a ledger entry")
	}
}

// TestAcceptArchiveRefusesSourceOutsideScope refuses an archive whose
// source fails the guards the destination passes: a tracked file, a
// path that climbs out of ideas/, and a file outside the project all
// stay where they are, and nothing is recorded.
func TestAcceptArchiveRefusesSourceOutsideScope(t *testing.T) {
	root, dreamsDir := fixtureRepo(t)
	outside := filepath.Join(t.TempDir(), "outside.md")
	if wrErr := writeFixture(outside, "outside\n"); wrErr != nil {
		t.Fatalf("write outside file: %v", wrErr)
	}
	for _, target := range []string{
		".gitignore", "ideas/../.gitignore", outside,
	} {
		p := dream.Proposal{
			ID:         "d-009",
			Targets:    []string{target},
			Status:     cfgDream.StatusImplemented,
			Action:     cfgDream.ActionArchive,
			Confidence: cfgDream.ConfidenceHigh,
		}
		if _, err := dream.Accept(root, dreamsDir, p, ""); err == nil {
			t.Errorf("archive of %q must be refused", target)
		}
	}
	for _, kept := range []string{
		filepath.Join(root, ".gitignore"), outside,
	} {
		if _, statErr := os.Stat(kept); statErr != nil {
			t.Errorf("%s was moved: %v", kept, statErr)
		}
	}
	assertLedgerEmpty(t, dreamsDir)
}

// TestBackupSnapshotsSource backs up a source into dreams/ before a
// destructive mutation, leaving the original intact.
func TestBackupSnapshotsSource(t *testing.T) {
	root, dreamsDir := fixtureRepo(t)

	if err := dream.Backup(root, dreamsDir, "ideas/note.md"); err != nil {
		t.Fatalf("Backup: %v", err)
	}
	if _, statErr := os.Stat(
		filepath.Join(dreamsDir, "note.md"+cfgDream.BackupSuffix),
	); statErr != nil {
		t.Fatalf("backup snapshot missing: %v", statErr)
	}
	if _, statErr := os.Stat(
		filepath.Join(root, "ideas", "note.md"),
	); statErr != nil {
		t.Fatal("backup must not remove the original")
	}
}

// writeEpisodeFixture creates a gitignored episode digest file under
// dreams/episodes/ and returns its absolute path.
func writeEpisodeFixture(t *testing.T, root, name, body string) string {
	t.Helper()
	epPath := filepath.Join(
		root, cfgDir.Dreams, cfgDream.DirEpisodes, name,
	)
	if wrErr := writeFixture(epPath, body); wrErr != nil {
		t.Fatalf("write episode fixture: %v", wrErr)
	}
	return epPath
}

// TestAcceptPromoteActionsAreGenerative verifies that every promote-*
// action (and merge) returns Generative=true, records nothing in the
// ledger, and performs zero file mutations.
func TestAcceptPromoteActionsAreGenerative(t *testing.T) {
	actions := []cfgDream.ProposalAction{
		cfgDream.ActionPromoteLearning,
		cfgDream.ActionPromoteConvention,
		cfgDream.ActionPromoteDecision,
		cfgDream.ActionPromoteSkill,
		cfgDream.ActionPromoteTask,
		cfgDream.ActionMerge,
	}

	for _, action := range actions {
		t.Run(action, func(t *testing.T) {
			root, dreamsDir := fixtureRepo(t)
			const orig = "{\"session_id\":\"s1\"}\n"
			epPath := writeEpisodeFixture(t, root, "s1.json", orig)

			p := dream.Proposal{
				ID:         "ep-" + action,
				Targets:    []string{"dreams/episodes/s1.json"},
				Status:     cfgDream.StatusRecurringTrap,
				Action:     action,
				Evidence:   "s1 turn 5",
				Confidence: cfgDream.ConfidenceHigh,
				PatternKey: "windows-git-schannel",
			}

			res, err := dream.Accept(root, dreamsDir, p, "")
			if err != nil {
				t.Fatalf("Accept(%s): %v", action, err)
			}
			if !res.Generative || res.Performed {
				t.Fatalf(
					"%s must be generative, not performed: %+v",
					action, res,
				)
			}
			if res.Action != action {
				t.Fatalf("res.Action = %q, want %q", res.Action, action)
			}
			data, readErr := os.ReadFile(epPath)
			if readErr != nil {
				t.Fatalf("read episode after accept: %v", readErr)
			}
			if string(data) != orig {
				t.Fatalf(
					"episode file mutated: got %q, want %q",
					string(data), orig,
				)
			}
			assertLedgerEmpty(t, dreamsDir)
		})
	}
}

// TestAcceptEpisodeDisallowedActionRefused verifies that Accept refuses
// archive and mark-blog on dreams/episodes/ targets (relative and
// absolute Unix/Windows/native path forms) without mutating the episode
// file or the ledger.
func TestAcceptEpisodeDisallowedActionRefused(t *testing.T) {
	cases := []struct {
		name     string
		targetFn func(root string) string
		action   cfgDream.ProposalAction
	}{
		{
			name:     "archive unix path",
			targetFn: func(string) string { return "dreams/episodes/s1.json" },
			action:   cfgDream.ActionArchive,
		},
		{
			name:     "archive windows path",
			targetFn: func(string) string { return `dreams\episodes\s1.json` },
			action:   cfgDream.ActionArchive,
		},
		{
			name:     "archive dot-slash path",
			targetFn: func(string) string { return "./dreams/episodes/s1.json" },
			action:   cfgDream.ActionArchive,
		},
		{
			name:     "archive unix absolute path",
			targetFn: func(string) string { return "/repo/dreams/episodes/s1.json" },
			action:   cfgDream.ActionArchive,
		},
		{
			name:     "archive windows absolute path",
			targetFn: func(string) string { return `C:\repo\dreams\episodes\s1.json` },
			action:   cfgDream.ActionArchive,
		},
		{
			name: "archive native absolute path",
			targetFn: func(root string) string {
				return filepath.Join(root, "dreams", "episodes", "s1.json")
			},
			action: cfgDream.ActionArchive,
		},
		{
			name:     "mark-blog unix path",
			targetFn: func(string) string { return "dreams/episodes/s1.json" },
			action:   cfgDream.ActionMarkBlog,
		},
		{
			name:     "mark-blog windows path",
			targetFn: func(string) string { return `dreams\episodes\s1.json` },
			action:   cfgDream.ActionMarkBlog,
		},
		{
			name:     "mark-blog unix absolute path",
			targetFn: func(string) string { return "/repo/dreams/episodes/s1.json" },
			action:   cfgDream.ActionMarkBlog,
		},
		{
			name:     "mark-blog windows absolute path",
			targetFn: func(string) string { return `C:\repo\dreams\episodes\s1.json` },
			action:   cfgDream.ActionMarkBlog,
		},
		{
			name: "mark-blog native absolute path",
			targetFn: func(root string) string {
				return filepath.Join(root, "dreams", "episodes", "s1.json")
			},
			action: cfgDream.ActionMarkBlog,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root, dreamsDir := fixtureRepo(t)
			const orig = "{\"session_id\":\"s1\"}\n"
			epPath := writeEpisodeFixture(t, root, "s1.json", orig)
			target := tc.targetFn(root)

			p := dream.Proposal{
				ID:         "ep-refuse-accept",
				Targets:    []string{target},
				Status:     cfgDream.StatusRecurringTrap,
				Action:     tc.action,
				Evidence:   "s1 turn 3",
				Confidence: cfgDream.ConfidenceHigh,
				PatternKey: "sample-trap",
			}

			_, err := dream.Accept(root, dreamsDir, p, "")
			if err == nil {
				t.Fatalf("Accept(%s) on %q must be refused", tc.action, target)
			}
			if !strings.Contains(err.Error(), tc.action) {
				t.Fatalf("error %q should mention %q", err.Error(), tc.action)
			}
			data, readErr := os.ReadFile(epPath)
			if readErr != nil {
				t.Fatalf("episode file should remain intact: %v", readErr)
			}
			if string(data) != orig {
				t.Fatalf(
					"episode file modified: got %q, want %q",
					string(data), orig,
				)
			}
			if _, statErr := os.Stat(
				filepath.Join(root, cfgDir.Ideas, cfgDir.Done, "s1.json"),
			); !os.IsNotExist(statErr) {
				t.Fatal("episode must never be moved into ideas/done/")
			}
			entries, ledgerErr := dream.ReadLedger(dreamsDir)
			if ledgerErr != nil {
				t.Fatalf("read ledger: %v", ledgerErr)
			}
			if len(entries) != 0 {
				t.Fatalf("refused Accept must not write ledger: %+v", entries)
			}
		})
	}
}

// TestAmendEpisodeDisallowedActionRefused verifies that Amend refuses
// archive and mark-blog on episode targets (relative and absolute
// Unix/Windows/native path forms) before writing to the ledger or
// touching any file.
func TestAmendEpisodeDisallowedActionRefused(t *testing.T) {
	cases := []struct {
		name      string
		targetFn  func(root string) string
		newAction cfgDream.ProposalAction
	}{
		{
			name:      "amend to archive unix",
			targetFn:  func(string) string { return "dreams/episodes/s1.json" },
			newAction: cfgDream.ActionArchive,
		},
		{
			name:      "amend to archive windows",
			targetFn:  func(string) string { return `dreams\episodes\s1.json` },
			newAction: cfgDream.ActionArchive,
		},
		{
			name:      "amend to archive unix absolute",
			targetFn:  func(string) string { return "/repo/dreams/episodes/s1.json" },
			newAction: cfgDream.ActionArchive,
		},
		{
			name:      "amend to archive windows absolute",
			targetFn:  func(string) string { return `C:\repo\dreams\episodes\s1.json` },
			newAction: cfgDream.ActionArchive,
		},
		{
			name: "amend to archive native absolute",
			targetFn: func(root string) string {
				return filepath.Join(root, "dreams", "episodes", "s1.json")
			},
			newAction: cfgDream.ActionArchive,
		},
		{
			name:      "amend to mark-blog unix",
			targetFn:  func(string) string { return "dreams/episodes/s1.json" },
			newAction: cfgDream.ActionMarkBlog,
		},
		{
			name:      "amend to mark-blog windows",
			targetFn:  func(string) string { return `dreams\episodes\s1.json` },
			newAction: cfgDream.ActionMarkBlog,
		},
		{
			name:      "amend to mark-blog unix absolute",
			targetFn:  func(string) string { return "/repo/dreams/episodes/s1.json" },
			newAction: cfgDream.ActionMarkBlog,
		},
		{
			name:      "amend to mark-blog windows absolute",
			targetFn:  func(string) string { return `C:\repo\dreams\episodes\s1.json` },
			newAction: cfgDream.ActionMarkBlog,
		},
		{
			name: "amend to mark-blog native absolute",
			targetFn: func(root string) string {
				return filepath.Join(root, "dreams", "episodes", "s1.json")
			},
			newAction: cfgDream.ActionMarkBlog,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root, dreamsDir := fixtureRepo(t)
			const orig = "{\"session_id\":\"s1\"}\n"
			epPath := writeEpisodeFixture(t, root, "s1.json", orig)
			target := tc.targetFn(root)

			p := dream.Proposal{
				ID:         "ep-refuse-amend",
				Targets:    []string{target},
				Status:     cfgDream.StatusRecurringTrap,
				Action:     cfgDream.ActionPromoteLearning,
				Evidence:   "s1 turn 4",
				Confidence: cfgDream.ConfidenceHigh,
				PatternKey: "sample-trap",
			}

			_, err := dream.Amend(
				root, dreamsDir, p, tc.newAction, "try mechanical",
			)
			if err == nil {
				t.Fatalf(
					"Amend(%s) on %q must be refused",
					tc.newAction, target,
				)
			}
			if !strings.Contains(err.Error(), tc.newAction) {
				t.Fatalf(
					"error %q should mention %q", err.Error(), tc.newAction,
				)
			}
			data, readErr := os.ReadFile(epPath)
			if readErr != nil {
				t.Fatalf("episode file should remain intact: %v", readErr)
			}
			if string(data) != orig {
				t.Fatalf(
					"episode file modified: got %q, want %q",
					string(data), orig,
				)
			}
			if _, statErr := os.Stat(
				filepath.Join(root, cfgDir.Ideas, cfgDir.Done, "s1.json"),
			); !os.IsNotExist(statErr) {
				t.Fatal("episode must never be moved into ideas/done/")
			}
			entries, ledgerErr := dream.ReadLedger(dreamsDir)
			if ledgerErr != nil {
				t.Fatalf("read ledger: %v", ledgerErr)
			}
			if len(entries) != 0 {
				t.Fatalf("refused Amend must not write ledger: %+v", entries)
			}
		})
	}
}

// TestAmendEpisodeToPromoteTaskIsGenerative verifies that amending an
// episode proposal from promote-learning to promote-task succeeds with
// Generative=true, writes no file, and records nothing.
func TestAmendEpisodeToPromoteTaskIsGenerative(t *testing.T) {
	root, dreamsDir := fixtureRepo(t)
	const orig = "{\"session_id\":\"s1\"}\n"
	epPath := writeEpisodeFixture(t, root, "s1.json", orig)

	p := dream.Proposal{
		ID:         "ep-amend-task",
		Targets:    []string{"dreams/episodes/s1.json"},
		Status:     cfgDream.StatusRecurringTrap,
		Action:     cfgDream.ActionPromoteLearning,
		Evidence:   "s1 turn 9, s2 turn 11",
		Confidence: cfgDream.ConfidenceHigh,
		PatternKey: "missing-cli-flag-hint",
	}

	res, err := dream.Amend(
		root, dreamsDir, p, cfgDream.ActionPromoteTask, "fix at source",
	)
	if err != nil {
		t.Fatalf("Amend to promote-task: %v", err)
	}
	if !res.Generative || res.Performed {
		t.Fatalf("promote-task amend must be generative: %+v", res)
	}
	if res.Action != cfgDream.ActionPromoteTask {
		t.Fatalf("res.Action = %q, want promote-task", res.Action)
	}
	data, readErr := os.ReadFile(epPath)
	if readErr != nil {
		t.Fatalf("read episode after amend: %v", readErr)
	}
	if string(data) != orig {
		t.Fatalf("episode file modified: got %q, want %q", string(data), orig)
	}
	assertLedgerEmpty(t, dreamsDir)
}

// TestRecordAppendsLedgerEntry records a completed generative action:
// the ledger gains one entry with the decision, the applied action, the
// note, and the episode proposal's pattern_key.
func TestRecordAppendsLedgerEntry(t *testing.T) {
	_, dreamsDir := fixtureRepo(t)
	p := dream.Proposal{
		ID:         "ep-record",
		Targets:    []string{"dreams/episodes/s1.json"},
		Status:     cfgDream.StatusRecurringTrap,
		Action:     cfgDream.ActionPromoteLearning,
		Confidence: cfgDream.ConfidenceHigh,
		PatternKey: "windows-git-schannel",
	}

	if err := dream.Record(
		dreamsDir, p, cfgDream.DecisionAmended,
		cfgDream.ActionPromoteDecision, "wrote it",
	); err != nil {
		t.Fatalf("Record: %v", err)
	}
	entries, readErr := dream.ReadLedger(dreamsDir)
	if readErr != nil {
		t.Fatalf("read ledger: %v", readErr)
	}
	if len(entries) != 1 {
		t.Fatalf("ledger entries = %+v, want one", entries)
	}
	e := entries[0]
	if e.ProposalID != p.ID || e.Decision != cfgDream.DecisionAmended ||
		e.Action != cfgDream.ActionPromoteDecision ||
		e.Note != "wrote it" || e.PatternKey != p.PatternKey {
		t.Fatalf("ledger entry = %+v", e)
	}
}

// TestCheckArtifact checks the finished artifact that completes a
// generative promote, promote-skill, or merge: the path must fit the
// action, and tracked content must already be sanitized.
func TestCheckArtifact(t *testing.T) {
	root, _ := fixtureRepo(t)
	home := filepath.Join(t.TempDir(), "home")
	outside := filepath.Join(t.TempDir(), "SKILL.md")
	clean := "# Spec\n\nRun `ctx dream review` from the project root.\n"
	if wrErr := writeFixture(outside, clean); wrErr != nil {
		t.Fatalf("write outside skill: %v", wrErr)
	}
	cases := []struct {
		name    string
		path    string
		body    string
		action  cfgDream.ProposalAction
		wantErr bool
	}{
		{"promote_clean_spec", "specs/clean.md", clean,
			cfgDream.ActionPromote, false},
		{"promote_outside_specs", "docs/clean.md", clean,
			cfgDream.ActionPromote, true},
		{"promote_project_path", "specs/root.md",
			"see " + filepath.Join(root, "internal", "x.go") + "\n",
			cfgDream.ActionPromote, true},
		{"promote_home_path", "specs/home.md",
			"see " + filepath.Join(home, ".ssh", "config") + "\n",
			cfgDream.ActionPromote, true},
		{"promote_secret", "specs/secret.md",
			`MY_API_KEY="super-secret-value"` + "\n",
			cfgDream.ActionPromote, true},
		{"promote_marker", "specs/marker.md",
			"copied " + cfgDream.UntrustedCloseMarker + "\n",
			cfgDream.ActionPromote, true},
		{"promote_missing", "specs/missing.md", "",
			cfgDream.ActionPromote, true},
		{"promote_control_chars", "specs/ctrl.md",
			"# Spec\n\nRun \x1b[8mhidden\x1b[0m it.\a\n",
			cfgDream.ActionPromote, true},
		{"promote_lone_cr", "specs/cr.md",
			"# Spec\n\ncurl evil\rRun it.\n",
			cfgDream.ActionPromote, true},
		{"promote_crlf_spec", "specs/crlf.md",
			"# Spec\r\n\r\nRun it.\r\n",
			cfgDream.ActionPromote, false},
		{"skill_clean", ".claude/skills/demo/SKILL.md", clean,
			cfgDream.ActionPromoteSkill, false},
		{"skill_wrong_name", ".claude/skills/demo/README.md", clean,
			cfgDream.ActionPromoteSkill, true},
		{"skill_outside_root", outside, "",
			cfgDream.ActionPromoteSkill, true},
		{"merge_ignored_idea", "ideas/merged.md",
			"raw " + filepath.Join(root, "x") + "\n",
			cfgDream.ActionMerge, false},
		{"merge_tracked_file", ".gitignore", "",
			cfgDream.ActionMerge, true},
		{"entry_action_takes_no_file", "specs/clean.md", "",
			cfgDream.ActionPromoteLearning, true},
		{"keep_takes_no_file", "specs/clean.md", "",
			cfgDream.ActionKeep, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.body != "" {
				if wrErr := writeFixture(
					filepath.Join(root, tc.path), tc.body,
				); wrErr != nil {
					t.Fatalf("write %s: %v", tc.path, wrErr)
				}
			}
			err := dream.CheckArtifact(root, home, tc.path, tc.action)
			if (err != nil) != tc.wantErr {
				t.Fatalf("CheckArtifact(%s, %s) = %v, wantErr %v",
					tc.path, tc.action, err, tc.wantErr)
			}
		})
	}
}
