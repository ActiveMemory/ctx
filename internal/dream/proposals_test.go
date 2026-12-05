//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package dream_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	cfgDream "github.com/ActiveMemory/ctx/internal/config/dream"
	"github.com/ActiveMemory/ctx/internal/dream"
	errDream "github.com/ActiveMemory/ctx/internal/err/dream"
	logWarn "github.com/ActiveMemory/ctx/internal/log/warn"
)

// writeNamedRun writes proposals into dreams/<stamp>/proposals.json,
// creates every target that does not exist yet under the project root
// (the parent of dreamsDir), and returns the created run directory.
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
	root := filepath.Dir(dreamsDir)
	for _, p := range proposals {
		for _, target := range p.Targets {
			path := filepath.Join(root, target)
			if _, statErr := os.Stat(path); statErr == nil {
				continue
			}
			if wrErr := writeFixture(path, "x\n"); wrErr != nil {
				t.Fatalf("seed target %s: %v", path, wrErr)
			}
		}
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
	return dreamsDir, writeNamedRun(t, dreamsDir, stamp, proposals)
}

// ideaProposal returns a valid ideas proposal with the given id and
// targets.
func ideaProposal(id string, targets ...string) dream.Proposal {
	return dream.Proposal{
		ID:         id,
		Targets:    targets,
		Status:     cfgDream.StatusMeritorious,
		Action:     cfgDream.ActionKeep,
		Evidence:   "still live",
		Confidence: cfgDream.ConfidenceMed,
	}
}

// cites returns an episode proposal with the given id and pattern_key
// citing the digests s1.json and s2.json.
func cites(id, patternKey string) dream.Proposal {
	p := episodeProposal(
		patternKey, "dreams/episodes/s1.json", "dreams/episodes/s2.json",
	)
	p.ID = id
	return p
}

// pendingIDs returns the IDs PendingAcrossRuns lists for the notebook
// under dreamsDir, in order.
func pendingIDs(
	t *testing.T, dreamsDir string, ledger []dream.LedgerEntry,
) []string {
	t.Helper()
	pending, err := dream.PendingAcrossRuns(
		filepath.Dir(dreamsDir), dreamsDir, ledger,
	)
	if err != nil {
		t.Fatalf("PendingAcrossRuns: %v", err)
	}
	ids := []string{}
	for _, p := range pending {
		ids = append(ids, p.ID)
	}
	return ids
}

// assertNotFound fails unless FindProposalAcrossRuns reports exactly
// ProposalNotFound for id.
func assertNotFound(t *testing.T, dreamsDir, id string) {
	t.Helper()
	_, err := dream.FindProposalAcrossRuns(
		filepath.Dir(dreamsDir), dreamsDir, id,
	)
	want := errDream.ProposalNotFound(id, dreamsDir)
	if err == nil || err.Error() != want.Error() {
		t.Fatalf("FindProposalAcrossRuns(%s) error = %v, want %v",
			id, err, want)
	}
}

// removeAll deletes each path, failing the test on an error.
func removeAll(t *testing.T, paths ...string) {
	t.Helper()
	for _, p := range paths {
		if rmErr := os.Remove(p); rmErr != nil {
			t.Fatalf("remove %s: %v", p, rmErr)
		}
	}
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
	for _, got := range proposals {
		if got.Run != filepath.Base(runDir) {
			t.Fatalf("ReadProposals Run = %q, want %q",
				got.Run, filepath.Base(runDir))
		}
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
			filepath.Join(
				dreamsDir, cfgDream.DirFailedRuns, "20261205T000000Z",
				cfgDream.FileProposals,
			),
			filepath.Join(
				dreamsDir, cfgDream.DirStaging, "20261205T000000Z",
				cfgDream.FileProposals,
			),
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
// stable pattern_key ledger suppression across runs whatever action a
// later run recommends.
func TestPendingAcrossRuns(t *testing.T) {
	t.Run("absent and notebook-only dirs return empty slice", func(t *testing.T) {
		missing := filepath.Join(t.TempDir(), "dreams")
		gotMissing, missingErr := dream.PendingAcrossRuns(filepath.Dir(missing), missing, nil)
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

		gotNotebook, notebookErr := dream.PendingAcrossRuns(filepath.Dir(dreamsDir), dreamsDir, nil)
		if notebookErr != nil {
			t.Fatalf("PendingAcrossRuns(notebook): %v", notebookErr)
		}
		if gotNotebook == nil || len(gotNotebook) != 0 {
			t.Fatalf("PendingAcrossRuns(notebook) = %#v, want empty non-nil slice", gotNotebook)
		}
	})

	t.Run("back-to-back runs merge undecided and newest run wins on shared ID", func(t *testing.T) {
		dreamsDir := filepath.Join(t.TempDir(), "dreams")
		run1, run2 := "20261205T010000Z", "20261205T020000Z"
		sharedID := dream.ProposalPatternID("crlf-drift")
		s1 := dream.Proposal{
			ID: dream.ProposalPatternID("go-work-sum"),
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

		writeNamedRun(t, dreamsDir, run1, []dream.Proposal{s1, sharedV1})
		writeNamedRun(t, dreamsDir, run2, []dream.Proposal{i1, sharedV2})

		got, err := dream.PendingAcrossRuns(filepath.Dir(dreamsDir), dreamsDir, nil)
		if err != nil {
			t.Fatalf("PendingAcrossRuns: %v", err)
		}
		s1.Run, sharedV2.Run, i1.Run = run1, run2, run2
		want := []dream.Proposal{s1, sharedV2, i1}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("PendingAcrossRuns mismatch:\n got %+v\nwant %+v", got, want)
		}
	})

	t.Run("rejected pattern_key stays suppressed when re-emitted with new session targets", func(t *testing.T) {
		dreamsDir := filepath.Join(t.TempDir(), "dreams")
		suppressedID := dream.ProposalPatternID("git-fetch-tls")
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
			ID: dream.ProposalPatternID("git-fetch-tls"),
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
		pending, pendingErr := dream.PendingAcrossRuns(filepath.Dir(dreamsDir), dreamsDir, ledger)
		if pendingErr != nil {
			t.Fatalf("PendingAcrossRuns: %v", pendingErr)
		}
		run1Undecided.Run = "20261205T010000Z"
		run2Undecided.Run = "20261205T020000Z"
		want := []dream.Proposal{run1Undecided, run2Undecided}
		if !reflect.DeepEqual(pending, want) {
			t.Fatalf("PendingAcrossRuns mismatch:\n got %+v\nwant %+v", pending, want)
		}
	})

	t.Run("one decision settles a pattern whatever action a run recommends", func(t *testing.T) {
		const pk = "git-fetch-tls"
		episode := func(action cfgDream.ProposalAction) dream.Proposal {
			return dream.Proposal{
				ID: dream.ProposalPatternID(pk),
				Targets: []string{
					"dreams/episodes/s1.json", "dreams/episodes/s2.json",
				},
				Status:     cfgDream.StatusRecurringTrap,
				Action:     action,
				Evidence:   "s1 turn 12, s2 turn 8",
				Confidence: cfgDream.ConfidenceHigh,
				PatternKey: pk,
			}
		}
		cases := []struct {
			name       string
			run1, run2 cfgDream.ProposalAction
			decision   cfgDream.Decision
			recorded   cfgDream.ProposalAction
		}{
			{
				name:     "rejected under one action, re-proposed under another",
				run1:     cfgDream.ActionPromoteLearning,
				run2:     cfgDream.ActionPromoteConvention,
				decision: cfgDream.DecisionRejected,
				recorded: cfgDream.ActionPromoteLearning,
			},
			{
				name:     "accepted the newest of two actions",
				run1:     cfgDream.ActionPromoteLearning,
				run2:     cfgDream.ActionPromoteConvention,
				decision: cfgDream.DecisionAccepted,
				recorded: cfgDream.ActionPromoteConvention,
			},
			{
				name:     "amended to the action a later run recommends",
				run1:     cfgDream.ActionPromoteConvention,
				run2:     cfgDream.ActionPromoteLearning,
				decision: cfgDream.DecisionAmended,
				recorded: cfgDream.ActionPromoteLearning,
			},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				dreamsDir := filepath.Join(t.TempDir(), "dreams")
				writeNamedRun(t, dreamsDir, "20261205T010000Z",
					[]dream.Proposal{episode(tc.run1)})
				writeNamedRun(t, dreamsDir, "20261205T020000Z",
					[]dream.Proposal{episode(tc.run2)})

				before, beforeErr := dream.PendingAcrossRuns(filepath.Dir(dreamsDir), dreamsDir, nil)
				if beforeErr != nil {
					t.Fatalf("PendingAcrossRuns: %v", beforeErr)
				}
				if len(before) != 1 || before[0].Action != tc.run2 {
					t.Fatalf("pending before the decision = %+v, "+
						"want run 2's proposal only", before)
				}
				if appendErr := dream.AppendLedger(dreamsDir, dream.LedgerEntry{
					ProposalID: before[0].ID,
					Decision:   tc.decision,
					Action:     tc.recorded,
					At:         time.Date(2026, 12, 5, 3, 0, 0, 0, time.UTC),
					PatternKey: pk,
				}); appendErr != nil {
					t.Fatalf("AppendLedger: %v", appendErr)
				}
				ledger, ledgerErr := dream.ReadLedger(dreamsDir)
				if ledgerErr != nil {
					t.Fatalf("ReadLedger: %v", ledgerErr)
				}
				after, afterErr := dream.PendingAcrossRuns(filepath.Dir(dreamsDir), dreamsDir, ledger)
				if afterErr != nil {
					t.Fatalf("PendingAcrossRuns: %v", afterErr)
				}
				if len(after) != 0 {
					t.Fatalf("pending after the decision = %+v, want none", after)
				}
			})
		}
	})

	t.Run("ideas and legacy ledger entries hide no other proposal", func(t *testing.T) {
		dreamsDir := filepath.Join(t.TempDir(), "dreams")
		const run = "20261205T010000Z"
		ideaA := dream.Proposal{
			ID:         "idea-a",
			Targets:    []string{"ideas/a.md"},
			Status:     cfgDream.StatusImplemented,
			Action:     cfgDream.ActionArchive,
			Evidence:   "commit abc1234",
			Confidence: cfgDream.ConfidenceHigh,
		}
		ideaB := ideaA
		ideaB.ID = "idea-b"
		ideaB.Targets = []string{"ideas/b.md"}
		episode := dream.Proposal{
			ID: dream.ProposalPatternID("windows-git-openssl-backend"),
			Targets: []string{
				"dreams/episodes/s1.json", "dreams/episodes/s2.json",
			},
			Status:     cfgDream.StatusRecurringTrap,
			Action:     cfgDream.ActionPromoteLearning,
			Evidence:   "s1 turn 12, s2 turn 8",
			Confidence: cfgDream.ConfidenceHigh,
			PatternKey: "windows-git-openssl-backend",
		}
		writeNamedRun(t, dreamsDir, run,
			[]dream.Proposal{ideaA, ideaB, episode})
		at := time.Date(2026, 12, 5, 1, 30, 0, 0, time.UTC)
		for _, e := range []dream.LedgerEntry{
			{
				ProposalID: ideaA.ID,
				Decision:   cfgDream.DecisionRejected,
				Action:     cfgDream.ActionArchive,
				At:         at,
			},
			// A line from a build that hashed the action into the ID and
			// recorded no pattern_key: it matches only its own ID.
			{
				ProposalID: "95966783655ad144",
				Decision:   cfgDream.DecisionRejected,
				Action:     cfgDream.ActionPromoteLearning,
				At:         at,
			},
		} {
			if appendErr := dream.AppendLedger(dreamsDir, e); appendErr != nil {
				t.Fatalf("AppendLedger: %v", appendErr)
			}
		}
		ledger, ledgerErr := dream.ReadLedger(dreamsDir)
		if ledgerErr != nil {
			t.Fatalf("ReadLedger: %v", ledgerErr)
		}
		pending, pendingErr := dream.PendingAcrossRuns(filepath.Dir(dreamsDir), dreamsDir, ledger)
		if pendingErr != nil {
			t.Fatalf("PendingAcrossRuns: %v", pendingErr)
		}
		ideaB.Run, episode.Run = run, run
		want := []dream.Proposal{ideaB, episode}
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
		if _, err := dream.FindProposalAcrossRuns(filepath.Dir(dreamsDir), dreamsDir, "p-1"); err == nil {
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

		olderOnly.Run = "20261205T010000Z"
		sharedNew.Run = "20261205T020000Z"
		gotOlder, olderErr := dream.FindProposalAcrossRuns(filepath.Dir(dreamsDir), dreamsDir, olderOnly.ID)
		if olderErr != nil {
			t.Fatalf("FindProposalAcrossRuns(older-only): %v", olderErr)
		}
		if !reflect.DeepEqual(gotOlder, olderOnly) {
			t.Fatalf("older-only mismatch:\n got %+v\nwant %+v", gotOlder, olderOnly)
		}

		gotShared, sharedErr := dream.FindProposalAcrossRuns(filepath.Dir(dreamsDir), dreamsDir, "shared-id")
		if sharedErr != nil {
			t.Fatalf("FindProposalAcrossRuns(shared-id): %v", sharedErr)
		}
		if !reflect.DeepEqual(gotShared, sharedNew) {
			t.Fatalf("shared-id should return newest run version:\n got %+v\nwant %+v", gotShared, sharedNew)
		}

		if _, unknownErr := dream.FindProposalAcrossRuns(filepath.Dir(dreamsDir), dreamsDir, "unknown-id"); unknownErr == nil {
			t.Fatal("FindProposalAcrossRuns must error on unknown ID")
		}
	})
}

// TestPendingAcrossRunsSkipsUnreadableRuns lists the proposals of the
// readable runs when an older or a newer run cannot be read, warns
// with the unreadable run's path, and lets Find resolve around it
// without returning its read error. Not parallel: the warning sink is
// process-global.
func TestPendingAcrossRunsSkipsUnreadableRuns(t *testing.T) {
	for _, tc := range []struct {
		name, bad, good string
	}{
		{"older run unreadable", "20261205T010000Z", "20261205T020000Z"},
		{"newer run unreadable", "20261205T020000Z", "20261205T010000Z"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dreamsDir := filepath.Join(t.TempDir(), "dreams")
			writeNamedRun(t, dreamsDir, tc.good,
				[]dream.Proposal{ideaProposal("ok", "ideas/a.md")})
			badRun := filepath.Join(dreamsDir, tc.bad)
			if wrErr := writeFixture(
				filepath.Join(badRun, cfgDream.FileProposals), "{not json",
			); wrErr != nil {
				t.Fatalf("seed unreadable run: %v", wrErr)
			}
			var warned bytes.Buffer
			defer logWarn.SetSink(&warned)()

			got := pendingIDs(t, dreamsDir, nil)
			if !reflect.DeepEqual(got, []string{"ok"}) {
				t.Fatalf("pending = %v, want [ok]", got)
			}
			if !strings.Contains(warned.String(), badRun) {
				t.Fatalf("warning %q does not name %s",
					warned.String(), badRun)
			}
			p, findErr := dream.FindProposalAcrossRuns(
				filepath.Dir(dreamsDir), dreamsDir, "ok",
			)
			if findErr != nil || p.Run != tc.good {
				t.Fatalf("Find(ok) = %+v, %v; want run %s",
					p, findErr, tc.good)
			}
			assertNotFound(t, dreamsDir, "unknown-id")
		})
	}
}

// TestPendingAcrossRunsSkipsInvalidProposals hides each proposal that
// fails validation on read from review and dispose, warning with its
// ID, while the valid proposals of the same run stay listed. Proposals
// without an ID are hidden too, rather than merged into one.
func TestPendingAcrossRunsSkipsInvalidProposals(t *testing.T) {
	dreamsDir := filepath.Join(t.TempDir(), "dreams")
	badStatus := ideaProposal("bad-status", "ideas/b.md")
	badStatus.Status = "bogus"
	writeNamedRun(t, dreamsDir, "20261205T010000Z", []dream.Proposal{
		ideaProposal("ok", "ideas/a.md"), badStatus, cites("no-key", " "),
		ideaProposal("", "ideas/c.md"), ideaProposal(" ", "ideas/d.md"),
	})
	var warned bytes.Buffer
	defer logWarn.SetSink(&warned)()

	if got := pendingIDs(t, dreamsDir, nil); !reflect.DeepEqual(
		got, []string{"ok"},
	) {
		t.Fatalf("pending = %v, want [ok]", got)
	}
	noID := fmt.Sprintf(cfgDream.ReasonMissing, cfgDream.FieldID)
	if n := strings.Count(warned.String(), noID); n != 2 {
		t.Fatalf("warning %q names %q %d times, want 2",
			warned.String(), noID, n)
	}
	for _, id := range []string{"bad-status", "no-key"} {
		if !strings.Contains(warned.String(), id) {
			t.Fatalf("warning %q does not name %s", warned.String(), id)
		}
		assertNotFound(t, dreamsDir, id)
	}
	assertNotFound(t, dreamsDir, "")
}

// TestPendingAcrossRunsNewestRunWins hides an older proposal once a
// newer run proposes on the same ideas target or the same pattern_key,
// whatever its ID and whether it is decided, and keeps every proposal
// of a single run.
func TestPendingAcrossRunsNewestRunWins(t *testing.T) {
	const run1, run2 = "20261205T010000Z", "20261205T020000Z"

	t.Run("per ideas target, across spellings", func(t *testing.T) {
		dreamsDir := filepath.Join(t.TempDir(), "dreams")
		writeNamedRun(t, dreamsDir, run1, []dream.Proposal{
			ideaProposal("old", "./ideas/a.md"),
			ideaProposal("other", "ideas/b.md"),
		})
		writeNamedRun(t, dreamsDir, run2,
			[]dream.Proposal{ideaProposal("new", "ideas/a.md")})
		got := pendingIDs(t, dreamsDir, nil)
		if !reflect.DeepEqual(got, []string{"other", "new"}) {
			t.Fatalf("pending = %v, want [other new]", got)
		}
		assertNotFound(t, dreamsDir, "old")
	})

	t.Run("per pattern_key, across case and spacing", func(t *testing.T) {
		dreamsDir := filepath.Join(t.TempDir(), "dreams")
		writeNamedRun(t, dreamsDir, run1,
			[]dream.Proposal{cites("ep-old", "Go-Work-Sum ")})
		writeNamedRun(t, dreamsDir, run2,
			[]dream.Proposal{cites("ep-new", "go-work-sum")})
		got := pendingIDs(t, dreamsDir, nil)
		if !reflect.DeepEqual(got, []string{"ep-new"}) {
			t.Fatalf("pending = %v, want [ep-new]", got)
		}
		assertNotFound(t, dreamsDir, "ep-old")
	})

	t.Run("a decided newer proposal still hides the older", func(t *testing.T) {
		dreamsDir := filepath.Join(t.TempDir(), "dreams")
		writeNamedRun(t, dreamsDir, run1, []dream.Proposal{
			ideaProposal("old", "ideas/a.md"), cites("ep-old", "crlf-drift"),
		})
		writeNamedRun(t, dreamsDir, run2, []dream.Proposal{
			ideaProposal("new", "ideas/a.md"), cites("ep-new", "crlf-drift"),
		})
		ledger := []dream.LedgerEntry{{
			ProposalID: "new",
			Decision:   cfgDream.DecisionRejected,
			Action:     cfgDream.ActionKeep,
		}, {
			ProposalID: "ep-new",
			Decision:   cfgDream.DecisionAccepted,
			Action:     cfgDream.ActionPromoteLearning,
			PatternKey: "crlf-drift",
		}}
		if got := pendingIDs(t, dreamsDir, ledger); len(got) != 0 {
			t.Fatalf("pending = %v, want none", got)
		}
		assertNotFound(t, dreamsDir, "old")
		assertNotFound(t, dreamsDir, "ep-old")
	})

	t.Run("one run's proposals on one target are all kept", func(t *testing.T) {
		dreamsDir := filepath.Join(t.TempDir(), "dreams")
		writeNamedRun(t, dreamsDir, run1, []dream.Proposal{
			ideaProposal("x1", "ideas/a.md"),
			ideaProposal("x2", "ideas/a.md", "ideas/b.md"),
		})
		got := pendingIDs(t, dreamsDir, nil)
		if !reflect.DeepEqual(got, []string{"x1", "x2"}) {
			t.Fatalf("pending = %v, want [x1 x2]", got)
		}
	})
}

// TestPendingAcrossRunsExpiresGoneTargets hides a proposal whose target
// is gone. A digest counts as present while the canonical file or the
// frozen copy under the proposal's own run exists.
func TestPendingAcrossRunsExpiresGoneTargets(t *testing.T) {
	const run1, run2 = "20261205T010000Z", "20261205T020000Z"
	canonical := func(dreamsDir string) []string {
		return []string{
			filepath.Join(dreamsDir, cfgDream.DirEpisodes, "s1.json"),
			filepath.Join(dreamsDir, cfgDream.DirEpisodes, "s2.json"),
		}
	}
	freeze := func(t *testing.T, runDir string, files ...string) {
		t.Helper()
		for _, f := range files {
			if wrErr := writeFixture(
				filepath.Join(runDir, cfgDream.DirEpisodes, f), "{}",
			); wrErr != nil {
				t.Fatalf("freeze %s: %v", f, wrErr)
			}
		}
	}

	t.Run("an ideas target that is gone", func(t *testing.T) {
		dreamsDir := filepath.Join(t.TempDir(), "dreams")
		writeNamedRun(t, dreamsDir, run1, []dream.Proposal{
			ideaProposal("gone", "ideas/gone.md"),
			ideaProposal("kept", "ideas/kept.md"),
		})
		removeAll(t,
			filepath.Join(filepath.Dir(dreamsDir), "ideas", "gone.md"))
		got := pendingIDs(t, dreamsDir, nil)
		if !reflect.DeepEqual(got, []string{"kept"}) {
			t.Fatalf("pending = %v, want [kept]", got)
		}
		assertNotFound(t, dreamsDir, "gone")
	})

	t.Run("a removed digest with a frozen copy", func(t *testing.T) {
		dreamsDir := filepath.Join(t.TempDir(), "dreams")
		runDir := writeNamedRun(t, dreamsDir, run1,
			[]dream.Proposal{cites("ep", "crlf-drift")})
		freeze(t, runDir, "s1.json", "s2.json")
		removeAll(t, canonical(dreamsDir)...)
		got := pendingIDs(t, dreamsDir, nil)
		if !reflect.DeepEqual(got, []string{"ep"}) {
			t.Fatalf("pending = %v, want [ep]", got)
		}
		p, findErr := dream.FindProposalAcrossRuns(
			filepath.Dir(dreamsDir), dreamsDir, "ep",
		)
		if findErr != nil || p.Run != run1 {
			t.Fatalf("Find(ep) = %+v, %v; want run %s", p, findErr, run1)
		}
	})

	t.Run("a removed digest with no frozen copy", func(t *testing.T) {
		dreamsDir := filepath.Join(t.TempDir(), "dreams")
		// A run written before snapshots existed has no copies at all.
		writeNamedRun(t, dreamsDir, run1,
			[]dream.Proposal{cites("ep-a", "pattern-a")})
		// A run that froze only one of the digests it cites.
		runDir := writeNamedRun(t, dreamsDir, run2,
			[]dream.Proposal{cites("ep-b", "pattern-b")})
		freeze(t, runDir, "s1.json")
		removeAll(t, canonical(dreamsDir)...)
		if got := pendingIDs(t, dreamsDir, nil); len(got) != 0 {
			t.Fatalf("pending = %v, want none", got)
		}
		assertNotFound(t, dreamsDir, "ep-a")
		assertNotFound(t, dreamsDir, "ep-b")
	})
}
