//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package dream_test

import (
	"encoding/json"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	cfgDream "github.com/ActiveMemory/ctx/internal/config/dream"
	"github.com/ActiveMemory/ctx/internal/dream"
)

// writeNamedRun writes proposals into dreams/<stamp>/proposals.json and
// returns the created run directory path.
func writeNamedRun(
	t *testing.T, dreamsDir, stamp string, proposals []dream.Proposal,
) string {
	t.Helper()
	runDir := filepath.Join(dreamsDir, stamp)
	payload, marshalErr := json.Marshal(proposals)
	if marshalErr != nil {
		t.Fatalf("marshal proposals: %v", marshalErr)
	}
	if wrErr := writeFixture(
		filepath.Join(runDir, cfgDream.FileProposals), string(payload),
	); wrErr != nil {
		t.Fatalf("write proposals: %v", wrErr)
	}
	return runDir
}

// writeRun writes proposals into a per-run dreams/<ts>/ directory and
// returns the dreams dir and run dir.
func writeRun(
	t *testing.T, proposals []dream.Proposal,
) (dreamsDir, runDir string) {
	t.Helper()
	dreamsDir = filepath.Join(t.TempDir(), "dreams")
	stamp := time.Now().UTC().Format(cfgDream.RunTimeLayout)
	runDir = filepath.Join(dreamsDir, stamp)
	payload, marshalErr := json.Marshal(proposals)
	if marshalErr != nil {
		t.Fatalf("marshal proposals: %v", marshalErr)
	}
	if wrErr := writeFixture(
		filepath.Join(runDir, cfgDream.FileProposals), string(payload),
	); wrErr != nil {
		t.Fatalf("write proposals: %v", wrErr)
	}
	return dreamsDir, runDir
}

// sampleProposals returns two well-formed proposals for list tests.
func sampleProposals() []dream.Proposal {
	return []dream.Proposal{
		{
			ID:         "p-1",
			Targets:    []string{"ideas/a.md"},
			Status:     cfgDream.StatusMeritorious,
			Action:     cfgDream.ActionKeep,
			Evidence:   "near-neighbor ideas/b.md (0.4)",
			Confidence: cfgDream.ConfidenceMed,
			Rationale:  "still live",
		},
		{
			ID:         "p-2",
			Targets:    []string{"ideas/c.md"},
			Status:     cfgDream.StatusImplemented,
			Action:     cfgDream.ActionArchive,
			Evidence:   "commit abc123",
			Confidence: cfgDream.ConfidenceHigh,
			Rationale:  "shipped",
		},
	}
}

// TestLatestRunDirPicksNewest returns the lexically greatest run dir
// and skips notebook files.
func TestLatestRunDirPicksNewest(t *testing.T) {
	dreamsDir, runDir := writeRun(t, sampleProposals())

	got, err := dream.LatestRunDir(dreamsDir)
	if err != nil {
		t.Fatalf("LatestRunDir: %v", err)
	}
	if got != runDir {
		t.Fatalf("LatestRunDir = %q, want %q", got, runDir)
	}
}

// TestLatestRunDirEmpty returns empty (not an error) when no runs exist.
func TestLatestRunDirEmpty(t *testing.T) {
	dreamsDir := filepath.Join(t.TempDir(), "dreams")
	if wrErr := writeFixture(
		filepath.Join(dreamsDir, cfgDream.FileLedger), "",
	); wrErr != nil {
		t.Fatalf("seed ledger: %v", wrErr)
	}

	got, err := dream.LatestRunDir(dreamsDir)
	if err != nil {
		t.Fatalf("LatestRunDir: %v", err)
	}
	if got != "" {
		t.Fatalf("LatestRunDir = %q, want empty", got)
	}
}

// TestReadAndFindProposal reads proposals back and finds one by id.
func TestReadAndFindProposal(t *testing.T) {
	_, runDir := writeRun(t, sampleProposals())

	proposals, err := dream.ReadProposals(runDir)
	if err != nil {
		t.Fatalf("ReadProposals: %v", err)
	}
	if len(proposals) != 2 {
		t.Fatalf("ReadProposals len = %d, want 2", len(proposals))
	}
	p, findErr := dream.FindProposal(runDir, "p-2")
	if findErr != nil {
		t.Fatalf("FindProposal: %v", findErr)
	}
	if p.Action != cfgDream.ActionArchive {
		t.Fatalf("FindProposal p-2 action = %q, want archive", p.Action)
	}
	if _, missErr := dream.FindProposal(runDir, "nope"); missErr == nil {
		t.Fatal("FindProposal must error on a missing id")
	}
}

// TestPendingProposalsDedupAgainstSeen filters out proposals already
// recorded in the ledger.
func TestPendingProposalsDedupAgainstSeen(t *testing.T) {
	dreamsDir, runDir := writeRun(t, sampleProposals())

	if appendErr := dream.AppendLedger(dreamsDir, dream.LedgerEntry{
		ProposalID: "p-1",
		Decision:   cfgDream.DecisionRejected,
		Action:     cfgDream.ActionKeep,
		At:         time.Now().UTC(),
	}); appendErr != nil {
		t.Fatalf("AppendLedger: %v", appendErr)
	}

	proposals, _ := dream.ReadProposals(runDir)
	ledger, _ := dream.ReadLedger(dreamsDir)
	pending := dream.PendingProposals(proposals, ledger)

	if len(pending) != 1 {
		t.Fatalf("pending len = %d, want 1", len(pending))
	}
	if pending[0].ID != "p-2" {
		t.Fatalf("pending[0] = %q, want p-2 (p-1 was seen)", pending[0].ID)
	}
}

// TestRunDirs verifies absent directories, notebook/episodes artifact
// filtering, and chronological ascending sort order across runs.
func TestRunDirs(t *testing.T) {
	t.Run("absent dreamsDir returns empty slice", func(t *testing.T) {
		dreamsDir := filepath.Join(t.TempDir(), "dreams")
		dirs, err := dream.RunDirs(dreamsDir)
		if err != nil {
			t.Fatalf("RunDirs: %v", err)
		}
		if len(dirs) != 0 {
			t.Fatalf("RunDirs len = %d, want 0", len(dirs))
		}
		latest, latestErr := dream.LatestRunDir(dreamsDir)
		if latestErr != nil {
			t.Fatalf("LatestRunDir: %v", latestErr)
		}
		if latest != "" {
			t.Fatalf("LatestRunDir = %q, want empty", latest)
		}
	})

	t.Run("notebook files and episodes dir are ignored", func(t *testing.T) {
		dreamsDir := filepath.Join(t.TempDir(), "dreams")
		fixtures := []string{
			filepath.Join(dreamsDir, cfgDream.FileState),
			filepath.Join(dreamsDir, cfgDream.FileLedger),
			filepath.Join(dreamsDir, cfgDream.FileLock),
			filepath.Join(dreamsDir, cfgDream.FileFailed),
			filepath.Join(dreamsDir, cfgDream.DirEpisodes, "s1.json"),
			// Regular file with a timestamp name (not a directory).
			filepath.Join(dreamsDir, "20261205T000000Z"),
		}
		for _, p := range fixtures {
			if wrErr := writeFixture(p, "{}"); wrErr != nil {
				t.Fatalf("seed %s: %v", p, wrErr)
			}
		}

		dirs, err := dream.RunDirs(dreamsDir)
		if err != nil {
			t.Fatalf("RunDirs: %v", err)
		}
		if len(dirs) != 0 {
			t.Fatalf("RunDirs = %v, want empty", dirs)
		}
		latest, latestErr := dream.LatestRunDir(dreamsDir)
		if latestErr != nil {
			t.Fatalf("LatestRunDir: %v", latestErr)
		}
		if latest != "" {
			t.Fatalf("LatestRunDir = %q, want empty", latest)
		}
	})

	t.Run("sorts run directories chronologically ascending", func(t *testing.T) {
		dreamsDir := filepath.Join(t.TempDir(), "dreams")
		if wrErr := writeFixture(
			filepath.Join(dreamsDir, cfgDream.DirEpisodes, "s1.json"), "{}",
		); wrErr != nil {
			t.Fatalf("seed episode: %v", wrErr)
		}

		run3 := writeNamedRun(t, dreamsDir, "20261205T030000Z", sampleProposals())
		run1 := writeNamedRun(t, dreamsDir, "20261205T010000Z", sampleProposals())
		run2 := writeNamedRun(t, dreamsDir, "20261205T020000Z", sampleProposals())

		dirs, err := dream.RunDirs(dreamsDir)
		if err != nil {
			t.Fatalf("RunDirs: %v", err)
		}
		want := []string{run1, run2, run3}
		if !reflect.DeepEqual(dirs, want) {
			t.Fatalf("RunDirs = %v, want %v", dirs, want)
		}

		latest, latestErr := dream.LatestRunDir(dreamsDir)
		if latestErr != nil {
			t.Fatalf("LatestRunDir: %v", latestErr)
		}
		if latest != run3 {
			t.Fatalf("LatestRunDir = %q, want %q", latest, run3)
		}
	})
}

// TestPendingAcrossRuns verifies empty/notebook-only handling,
// multi-run merging where the newest run wins on duplicate IDs, and
// stable pattern_key + action ledger suppression across runs.
func TestPendingAcrossRuns(t *testing.T) {
	t.Run("absent and notebook-only dirs return empty slice", func(t *testing.T) {
		missing := filepath.Join(t.TempDir(), "dreams")
		gotMissing, missingErr := dream.PendingAcrossRuns(missing, nil)
		if missingErr != nil {
			t.Fatalf("PendingAcrossRuns(missing): %v", missingErr)
		}
		if gotMissing == nil || len(gotMissing) != 0 {
			t.Fatalf("PendingAcrossRuns(missing) = %#v, want empty non-nil slice", gotMissing)
		}

		dreamsDir := filepath.Join(t.TempDir(), "dreams")
		for _, p := range []string{
			filepath.Join(dreamsDir, cfgDream.FileState),
			filepath.Join(dreamsDir, cfgDream.FileLedger),
			filepath.Join(dreamsDir, cfgDream.FileLock),
			filepath.Join(dreamsDir, cfgDream.DirEpisodes, "s1.json"),
		} {
			if wrErr := writeFixture(p, "{}"); wrErr != nil {
				t.Fatalf("seed %s: %v", p, wrErr)
			}
		}

		gotNotebook, notebookErr := dream.PendingAcrossRuns(dreamsDir, nil)
		if notebookErr != nil {
			t.Fatalf("PendingAcrossRuns(notebook): %v", notebookErr)
		}
		if gotNotebook == nil || len(gotNotebook) != 0 {
			t.Fatalf("PendingAcrossRuns(notebook) = %#v, want empty non-nil slice", gotNotebook)
		}
	})

	t.Run("back-to-back runs merge undecided and newest run wins on shared ID", func(t *testing.T) {
		dreamsDir := filepath.Join(t.TempDir(), "dreams")
		sharedID := dream.ProposalPatternID(
			"crlf-drift", cfgDream.ActionPromoteConvention,
		)
		s1 := dream.Proposal{
			ID: dream.ProposalPatternID(
				"go-work-sum", cfgDream.ActionPromoteLearning,
			),
			Targets: []string{
				"dreams/episodes/s1.json",
				"dreams/episodes/s2.json",
			},
			Status:     cfgDream.StatusRecurringTrap,
			Action:     cfgDream.ActionPromoteLearning,
			Evidence:   "s1 turn 4, s2 turn 9",
			Confidence: cfgDream.ConfidenceHigh,
			Rationale:  "go.work.sum drifts after dependabot bump",
			PatternKey: "go-work-sum",
			DraftHint:  "Commit go.work.sum delta after dependabot merge",
		}
		sharedV1 := dream.Proposal{
			ID: sharedID,
			Targets: []string{
				"dreams/episodes/s1.json",
				"dreams/episodes/s2.json",
			},
			Status:     cfgDream.StatusRecurringTrap,
			Action:     cfgDream.ActionPromoteConvention,
			Evidence:   "run1 evidence",
			Confidence: cfgDream.ConfidenceMed,
			Rationale:  "run1 rationale",
			PatternKey: "crlf-drift",
			DraftHint:  "run1 draft",
		}
		i1 := dream.Proposal{
			ID:         "idea-1",
			Targets:    []string{"ideas/a.md"},
			Status:     cfgDream.StatusMeritorious,
			Action:     cfgDream.ActionPromote,
			Evidence:   "specs/ctx-dream.md",
			Confidence: cfgDream.ConfidenceHigh,
			Rationale:  "ready for promotion",
		}
		sharedV2 := dream.Proposal{
			ID: sharedID,
			Targets: []string{
				"dreams/episodes/s1.json",
				"dreams/episodes/s2.json",
				"dreams/episodes/s3.json",
			},
			Status:     cfgDream.StatusRecurringTrap,
			Action:     cfgDream.ActionPromoteConvention,
			Evidence:   "run2 evidence with s3",
			Confidence: cfgDream.ConfidenceHigh,
			Rationale:  "run2 updated rationale",
			PatternKey: "crlf-drift",
			DraftHint:  "run2 updated draft",
		}

		writeNamedRun(t, dreamsDir, "20261205T010000Z", []dream.Proposal{s1, sharedV1})
		writeNamedRun(t, dreamsDir, "20261205T020000Z", []dream.Proposal{i1, sharedV2})

		got, err := dream.PendingAcrossRuns(dreamsDir, nil)
		if err != nil {
			t.Fatalf("PendingAcrossRuns: %v", err)
		}
		want := []dream.Proposal{s1, sharedV2, i1}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("PendingAcrossRuns mismatch:\n got %+v\nwant %+v", got, want)
		}
	})

	t.Run("rejected pattern_key stays suppressed when re-emitted with new session targets", func(t *testing.T) {
		dreamsDir := filepath.Join(t.TempDir(), "dreams")
		suppressedID := dream.ProposalPatternID(
			"git-fetch-tls", cfgDream.ActionPromoteLearning,
		)
		run1Rejected := dream.Proposal{
			ID: suppressedID,
			Targets: []string{
				"dreams/episodes/S1.json",
				"dreams/episodes/S2.json",
			},
			Status:     cfgDream.StatusRecurringTrap,
			Action:     cfgDream.ActionPromoteLearning,
			Evidence:   "S1 turn 12, S2 turn 8",
			Confidence: cfgDream.ConfidenceHigh,
			Rationale:  "schannel fails without openssl",
			PatternKey: "git-fetch-tls",
		}
		run1Undecided := dream.Proposal{
			ID:         "undecided-run1",
			Targets:    []string{"ideas/keep-me.md"},
			Status:     cfgDream.StatusMeritorious,
			Action:     cfgDream.ActionKeep,
			Evidence:   "still active",
			Confidence: cfgDream.ConfidenceMed,
			Rationale:  "worth revisiting",
		}
		writeNamedRun(
			t, dreamsDir, "20261205T010000Z",
			[]dream.Proposal{run1Rejected, run1Undecided},
		)

		if appendErr := dream.AppendLedger(dreamsDir, dream.LedgerEntry{
			ProposalID: suppressedID,
			Decision:   cfgDream.DecisionRejected,
			Action:     cfgDream.ActionPromoteLearning,
			At:         time.Date(2026, 12, 5, 1, 30, 0, 0, time.UTC),
		}); appendErr != nil {
			t.Fatalf("AppendLedger: %v", appendErr)
		}

		run2ReEmitted := dream.Proposal{
			ID: dream.ProposalPatternID(
				"git-fetch-tls", cfgDream.ActionPromoteLearning,
			),
			Targets: []string{
				"dreams/episodes/S1.json",
				"dreams/episodes/S2.json",
				"dreams/episodes/S3.json",
			},
			Status:     cfgDream.StatusRecurringTrap,
			Action:     cfgDream.ActionPromoteLearning,
			Evidence:   "S1 turn 12, S2 turn 8, S3 turn 5",
			Confidence: cfgDream.ConfidenceHigh,
			Rationale:  "schannel fails without openssl",
			PatternKey: "git-fetch-tls",
		}
		run2Undecided := dream.Proposal{
			ID:         "undecided-run2",
			Targets:    []string{"ideas/new.md"},
			Status:     cfgDream.StatusMeritorious,
			Action:     cfgDream.ActionPromote,
			Evidence:   "specs/ctx-dream.md",
			Confidence: cfgDream.ConfidenceHigh,
			Rationale:  "new spec candidate",
		}
		writeNamedRun(
			t, dreamsDir, "20261205T020000Z",
			[]dream.Proposal{run2ReEmitted, run2Undecided},
		)

		ledger, ledgerErr := dream.ReadLedger(dreamsDir)
		if ledgerErr != nil {
			t.Fatalf("ReadLedger: %v", ledgerErr)
		}
		pending, pendingErr := dream.PendingAcrossRuns(dreamsDir, ledger)
		if pendingErr != nil {
			t.Fatalf("PendingAcrossRuns: %v", pendingErr)
		}
		want := []dream.Proposal{run1Undecided, run2Undecided}
		if !reflect.DeepEqual(pending, want) {
			t.Fatalf("PendingAcrossRuns mismatch:\n got %+v\nwant %+v", pending, want)
		}
	})
}

// TestFindProposalAcrossRuns verifies locating proposals from older
// runs, preferring the newest run on duplicate IDs, and returning an
// error when the ID is absent or no runs exist.
func TestFindProposalAcrossRuns(t *testing.T) {
	t.Run("missing dreamsDir errors", func(t *testing.T) {
		dreamsDir := filepath.Join(t.TempDir(), "dreams")
		if _, err := dream.FindProposalAcrossRuns(dreamsDir, "p-1"); err == nil {
			t.Fatal("FindProposalAcrossRuns must error when no runs exist")
		}
	})

	t.Run("older run lookup, newest-wins duplicate, and unknown ID error", func(t *testing.T) {
		dreamsDir := filepath.Join(t.TempDir(), "dreams")
		olderOnly := dream.Proposal{
			ID:         "older-only",
			Targets:    []string{"dreams/episodes/s1.json", "dreams/episodes/s2.json"},
			Status:     cfgDream.StatusRecurringWorkflow,
			Action:     cfgDream.ActionPromoteSkill,
			Evidence:   "s1 and s2 verification workflow",
			Confidence: cfgDream.ConfidenceHigh,
			Rationale:  "only emitted in run 1",
			PatternKey: "audit-gate-workflow",
		}
		sharedOld := dream.Proposal{
			ID:         "shared-id",
			Targets:    []string{"ideas/shared.md"},
			Status:     cfgDream.StatusMeritorious,
			Action:     cfgDream.ActionKeep,
			Evidence:   "old evidence",
			Confidence: cfgDream.ConfidenceLow,
			Rationale:  "old rationale",
		}
		sharedNew := dream.Proposal{
			ID:         "shared-id",
			Targets:    []string{"ideas/shared.md"},
			Status:     cfgDream.StatusMeritorious,
			Action:     cfgDream.ActionPromote,
			Evidence:   "new evidence",
			Confidence: cfgDream.ConfidenceHigh,
			Rationale:  "new rationale",
		}
		newerOnly := dream.Proposal{
			ID:         "newer-only",
			Targets:    []string{"ideas/newer.md"},
			Status:     cfgDream.StatusImplemented,
			Action:     cfgDream.ActionArchive,
			Evidence:   "commit def456",
			Confidence: cfgDream.ConfidenceHigh,
			Rationale:  "only emitted in run 2",
		}

		writeNamedRun(
			t, dreamsDir, "20261205T010000Z",
			[]dream.Proposal{olderOnly, sharedOld},
		)
		writeNamedRun(
			t, dreamsDir, "20261205T020000Z",
			[]dream.Proposal{newerOnly, sharedNew},
		)

		gotOlder, olderErr := dream.FindProposalAcrossRuns(dreamsDir, olderOnly.ID)
		if olderErr != nil {
			t.Fatalf("FindProposalAcrossRuns(older-only): %v", olderErr)
		}
		if !reflect.DeepEqual(gotOlder, olderOnly) {
			t.Fatalf("older-only mismatch:\n got %+v\nwant %+v", gotOlder, olderOnly)
		}

		gotShared, sharedErr := dream.FindProposalAcrossRuns(dreamsDir, "shared-id")
		if sharedErr != nil {
			t.Fatalf("FindProposalAcrossRuns(shared-id): %v", sharedErr)
		}
		if !reflect.DeepEqual(gotShared, sharedNew) {
			t.Fatalf("shared-id should return newest run version:\n got %+v\nwant %+v", gotShared, sharedNew)
		}

		if _, unknownErr := dream.FindProposalAcrossRuns(dreamsDir, "unknown-id"); unknownErr == nil {
			t.Fatal("FindProposalAcrossRuns must error on unknown ID")
		}
	})
}
