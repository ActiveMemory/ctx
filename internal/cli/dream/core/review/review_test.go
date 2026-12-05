//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package review_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	"github.com/ActiveMemory/ctx/internal/cli/dream/core/review"
	cfgDir "github.com/ActiveMemory/ctx/internal/config/dir"
	cfgDream "github.com/ActiveMemory/ctx/internal/config/dream"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	engine "github.com/ActiveMemory/ctx/internal/dream"
	"github.com/ActiveMemory/ctx/internal/rc"
)

// initProject lays out a project root with .context and chdir's in for
// the cwd-anchored resolver, returning the dreams/ directory path.
func initProject(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(
		filepath.Join(root, cfgDir.Context), 0o755,
	); err != nil {
		t.Fatalf("mkdir .context: %v", err)
	}
	t.Chdir(root)
	rc.Reset()
	t.Cleanup(rc.Reset)
	return filepath.Join(root, cfgDir.Dreams)
}

// writeRun writes proposals into dreams/<stamp>/proposals.json.
func writeRun(
	t *testing.T, dreamsDir, stamp string, proposals []engine.Proposal,
) {
	t.Helper()
	runDir := filepath.Join(dreamsDir, stamp)
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		t.Fatalf("mkdir run: %v", err)
	}
	payload, marshalErr := json.Marshal(proposals)
	if marshalErr != nil {
		t.Fatalf("marshal proposals: %v", marshalErr)
	}
	if err := os.WriteFile(
		filepath.Join(runDir, cfgDream.FileProposals), payload, 0o600,
	); err != nil {
		t.Fatalf("write proposals: %v", err)
	}
}

// seedProject lays out a project root with .context and a single dream
// run dir holding proposals, then chdir's in for the cwd-anchored
// resolver.
func seedProject(
	t *testing.T, proposals []engine.Proposal,
) (dreamsDir string) {
	t.Helper()
	dreamsDir = initProject(t)
	stamp := time.Now().UTC().Format(cfgDream.RunTimeLayout)
	writeRun(t, dreamsDir, stamp, proposals)
	return dreamsDir
}

func captureCmd() (*cobra.Command, *bytes.Buffer) {
	buf := &bytes.Buffer{}
	c := &cobra.Command{}
	c.SetOut(buf)
	c.SetErr(buf)
	return c, buf
}

// TestReviewListsPending lists the pending proposal and shows its id.
func TestReviewListsPending(t *testing.T) {
	seedProject(t, []engine.Proposal{
		{
			ID:         "p-1",
			Targets:    []string{"ideas/a.md"},
			Status:     cfgDream.StatusMeritorious,
			Action:     cfgDream.ActionKeep,
			Evidence:   "live",
			Confidence: cfgDream.ConfidenceMed,
			Rationale:  "keep it",
		},
	})

	c, buf := captureCmd()
	if err := review.Run(c); err != nil {
		t.Fatalf("review.Run: %v", err)
	}
	if !bytes.Contains(buf.Bytes(), []byte("p-1")) {
		t.Fatalf("review output missing p-1:\n%s", buf.String())
	}
}

// TestReviewFiltersSeen drops a proposal already recorded in the
// ledger (dedup-against-seen).
func TestReviewFiltersSeen(t *testing.T) {
	dreamsDir := seedProject(t, []engine.Proposal{
		{
			ID:         "p-1",
			Targets:    []string{"ideas/a.md"},
			Status:     cfgDream.StatusMeritorious,
			Action:     cfgDream.ActionKeep,
			Evidence:   "live",
			Confidence: cfgDream.ConfidenceMed,
			Rationale:  "keep it",
		},
	})
	if err := engine.AppendLedger(dreamsDir, engine.LedgerEntry{
		ProposalID: "p-1",
		Decision:   cfgDream.DecisionRejected,
		Action:     cfgDream.ActionKeep,
		At:         time.Now().UTC(),
	}); err != nil {
		t.Fatalf("AppendLedger: %v", err)
	}

	c, buf := captureCmd()
	if err := review.Run(c); err != nil {
		t.Fatalf("review.Run: %v", err)
	}
	if bytes.Contains(buf.Bytes(), []byte("p-1")) {
		t.Fatalf("seen proposal should be filtered:\n%s", buf.String())
	}
}

// TestReviewNoRuns prints the no-pending message when no run exists.
func TestReviewNoRuns(t *testing.T) {
	initProject(t)

	c, buf := captureCmd()
	if err := review.Run(c); err != nil {
		t.Fatalf("review.Run: %v", err)
	}
	want := desc.Text(text.DescKeyWriteDreamReviewNone)
	if !strings.Contains(buf.String(), want) {
		t.Fatalf(
			"review with no runs missing %q:\n%s", want, buf.String(),
		)
	}
}

// TestReviewAggregatesAcrossRuns surfaces pending proposals from both
// an older sessions run (including draft_hint) and a newer ideas run.
func TestReviewAggregatesAcrossRuns(t *testing.T) {
	dreamsDir := initProject(t)
	run1 := time.Date(2026, 12, 5, 1, 0, 0, 0, time.UTC).
		Format(cfgDream.RunTimeLayout)
	run2 := time.Date(2026, 12, 5, 2, 0, 0, 0, time.UTC).
		Format(cfgDream.RunTimeLayout)

	epID := engine.ProposalPatternID(
		"go-work-sum-drift", cfgDream.ActionPromoteLearning,
	)
	draftHint := "Commit go.work.sum delta after dependabot merge"
	writeRun(t, dreamsDir, run1, []engine.Proposal{
		{
			ID: epID,
			Targets: []string{
				"dreams/episodes/s1.json",
				"dreams/episodes/s2.json",
			},
			Status:     cfgDream.StatusRecurringTrap,
			Action:     cfgDream.ActionPromoteLearning,
			Evidence:   "s1 turn 4, s2 turn 9",
			Confidence: cfgDream.ConfidenceHigh,
			Rationale:  "go.work.sum drifts after dependabot bump",
			PatternKey: "go-work-sum-drift",
			DraftHint:  draftHint,
		},
	})
	writeRun(t, dreamsDir, run2, []engine.Proposal{
		{
			ID:         "idea-1",
			Targets:    []string{"ideas/a.md"},
			Status:     cfgDream.StatusMeritorious,
			Action:     cfgDream.ActionKeep,
			Evidence:   "still active",
			Confidence: cfgDream.ConfidenceMed,
			Rationale:  "worth keeping",
		},
	})

	c, buf := captureCmd()
	if err := review.Run(c); err != nil {
		t.Fatalf("review.Run: %v", err)
	}
	out := buf.String()
	for _, want := range []string{
		"Pending proposals (2):",
		epID,
		"draft: " + draftHint,
		"idea-1",
		"worth keeping",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("review output missing %q:\n%s", want, out)
		}
	}
}

// TestReviewDuplicateIDNewestRunWins deduplicates identical proposal
// IDs across runs so the newest run's version is rendered.
func TestReviewDuplicateIDNewestRunWins(t *testing.T) {
	dreamsDir := initProject(t)
	run1 := time.Date(2026, 12, 5, 1, 0, 0, 0, time.UTC).
		Format(cfgDream.RunTimeLayout)
	run2 := time.Date(2026, 12, 5, 2, 0, 0, 0, time.UTC).
		Format(cfgDream.RunTimeLayout)

	sharedID := engine.ProposalPatternID(
		"crlf-drift", cfgDream.ActionPromoteConvention,
	)
	writeRun(t, dreamsDir, run1, []engine.Proposal{
		{
			ID:         sharedID,
			Targets:    []string{"dreams/episodes/s1.json", "dreams/episodes/s2.json"},
			Status:     cfgDream.StatusRecurringTrap,
			Action:     cfgDream.ActionPromoteConvention,
			Evidence:   "run1 stale evidence",
			Confidence: cfgDream.ConfidenceMed,
			Rationale:  "run1 stale rationale",
			PatternKey: "crlf-drift",
			DraftHint:  "run1 stale draft",
		},
	})
	writeRun(t, dreamsDir, run2, []engine.Proposal{
		{
			ID: sharedID,
			Targets: []string{
				"dreams/episodes/s1.json",
				"dreams/episodes/s2.json",
				"dreams/episodes/s3.json",
			},
			Status:     cfgDream.StatusRecurringTrap,
			Action:     cfgDream.ActionPromoteConvention,
			Evidence:   "run2 fresh evidence",
			Confidence: cfgDream.ConfidenceHigh,
			Rationale:  "run2 fresh rationale",
			PatternKey: "crlf-drift",
			DraftHint:  "run2 fresh draft",
		},
	})

	c, buf := captureCmd()
	if err := review.Run(c); err != nil {
		t.Fatalf("review.Run: %v", err)
	}
	out := buf.String()
	for _, want := range []string{
		"Pending proposals (1):",
		sharedID,
		"run2 fresh evidence",
		"run2 fresh rationale",
		"draft: run2 fresh draft",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("review output missing %q:\n%s", want, out)
		}
	}
	for _, stale := range []string{
		"run1 stale evidence",
		"run1 stale rationale",
		"run1 stale draft",
	} {
		if strings.Contains(out, stale) {
			t.Fatalf("review output must not contain %q:\n%s", stale, out)
		}
	}
}

// TestReviewRejectedPatternStaysSuppressedAcrossRuns ensures a
// rejected pattern_key + action ID stays suppressed even when a newer
// run re-emits the same ID with additional session targets.
func TestReviewRejectedPatternStaysSuppressedAcrossRuns(t *testing.T) {
	dreamsDir := initProject(t)
	run1 := time.Date(2026, 12, 5, 1, 0, 0, 0, time.UTC).
		Format(cfgDream.RunTimeLayout)
	run2 := time.Date(2026, 12, 5, 2, 0, 0, 0, time.UTC).
		Format(cfgDream.RunTimeLayout)

	suppressedID := engine.ProposalPatternID(
		"git-fetch-tls", cfgDream.ActionPromoteLearning,
	)
	writeRun(t, dreamsDir, run1, []engine.Proposal{
		{
			ID: suppressedID,
			Targets: []string{
				"dreams/episodes/s1.json",
				"dreams/episodes/s2.json",
			},
			Status:     cfgDream.StatusRecurringTrap,
			Action:     cfgDream.ActionPromoteLearning,
			Evidence:   "s1 turn 6, s2 turn 4",
			Confidence: cfgDream.ConfidenceHigh,
			Rationale:  "schannel TLS error on Windows",
			PatternKey: "git-fetch-tls",
		},
	})
	if err := engine.AppendLedger(dreamsDir, engine.LedgerEntry{
		ProposalID: suppressedID,
		Decision:   cfgDream.DecisionRejected,
		Action:     cfgDream.ActionPromoteLearning,
		At:         time.Date(2026, 12, 5, 1, 30, 0, 0, time.UTC),
	}); err != nil {
		t.Fatalf("AppendLedger: %v", err)
	}
	writeRun(t, dreamsDir, run2, []engine.Proposal{
		{
			ID: engine.ProposalPatternID(
				"git-fetch-tls", cfgDream.ActionPromoteLearning,
			),
			Targets: []string{
				"dreams/episodes/s1.json",
				"dreams/episodes/s2.json",
				"dreams/episodes/s3.json",
			},
			Status:     cfgDream.StatusRecurringTrap,
			Action:     cfgDream.ActionPromoteLearning,
			Evidence:   "s1 turn 6, s2 turn 4, s3 turn 2",
			Confidence: cfgDream.ConfidenceHigh,
			Rationale:  "schannel TLS error on Windows",
			PatternKey: "git-fetch-tls",
		},
	})

	c, buf := captureCmd()
	if err := review.Run(c); err != nil {
		t.Fatalf("review.Run: %v", err)
	}
	out := buf.String()
	if strings.Contains(out, suppressedID) {
		t.Fatalf("rejected pattern should stay suppressed:\n%s", out)
	}
	wantNone := desc.Text(text.DescKeyWriteDreamReviewNone)
	if !strings.Contains(out, wantNone) {
		t.Fatalf("expected ReviewNone %q, got:\n%s", wantNone, out)
	}
}
