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
	"time"

	cfgDream "github.com/ActiveMemory/ctx/internal/config/dream"
	"github.com/ActiveMemory/ctx/internal/dream"
)

// TestLedgerAppendReadback appends entries and reads them back in order.
func TestLedgerAppendReadback(t *testing.T) {
	dreamsDir := filepath.Join(t.TempDir(), "dreams")
	at := time.Date(2026, 6, 7, 2, 30, 0, 0, time.UTC)

	entries := []dream.LedgerEntry{
		{
			ProposalID: "p1",
			Decision:   cfgDream.DecisionAccepted,
			Action:     cfgDream.ActionArchive,
			At:         at,
		},
		{
			ProposalID: "p2",
			Decision:   cfgDream.DecisionRejected,
			Action:     cfgDream.ActionKeep,
			At:         at,
			Note:       "not relevant anymore",
		},
	}
	for _, e := range entries {
		if err := dream.AppendLedger(dreamsDir, e); err != nil {
			t.Fatalf("AppendLedger: %v", err)
		}
	}

	got, err := dream.ReadLedger(dreamsDir)
	if err != nil {
		t.Fatalf("ReadLedger: %v", err)
	}
	if len(got) != len(entries) {
		t.Fatalf("read %d entries, want %d", len(got), len(entries))
	}
	if got[0].ProposalID != "p1" || got[1].ProposalID != "p2" {
		t.Fatalf("append order not preserved: %+v", got)
	}
	if got[1].Note != "not relevant anymore" {
		t.Fatalf("note not preserved: %q", got[1].Note)
	}
}

// TestLedgerSeenDedup verifies the dedup-against-seen signal: a recorded
// proposal (including a rejection) reports as seen; an unrecorded one
// does not.
func TestLedgerSeenDedup(t *testing.T) {
	dreamsDir := filepath.Join(t.TempDir(), "dreams")
	if err := dream.AppendLedger(dreamsDir, dream.LedgerEntry{
		ProposalID: "rejected-1",
		Decision:   cfgDream.DecisionRejected,
		Action:     cfgDream.ActionKeep,
		At:         time.Now().UTC(),
	}); err != nil {
		t.Fatalf("AppendLedger: %v", err)
	}

	entries, err := dream.ReadLedger(dreamsDir)
	if err != nil {
		t.Fatalf("ReadLedger: %v", err)
	}
	if !dream.Seen(entries, "rejected-1") {
		t.Fatal("rejected proposal must report as seen")
	}
	if dream.Seen(entries, "never-surfaced") {
		t.Fatal("unrecorded proposal must not report as seen")
	}
}

// TestLedgerReadMissing returns an empty slice when no ledger exists.
func TestLedgerReadMissing(t *testing.T) {
	dreamsDir := filepath.Join(t.TempDir(), "dreams")
	got, err := dream.ReadLedger(dreamsDir)
	if err != nil {
		t.Fatalf("ReadLedger: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("want empty, got %d", len(got))
	}
}

// TestLedgerRecordsPatternKey verifies that Reject, Record, and Accept
// record the pattern_key of a dreams/episodes/ proposal, that an ideas
// entry omits it even when the proposal carries one, and that a ledger
// line written before the field existed still reads.
func TestLedgerRecordsPatternKey(t *testing.T) {
	root, dreamsDir := fixtureRepo(t)
	writeEpisodeFixture(t, root, "s1.json", `{"session_id":"s1"}`)
	episode := dream.Proposal{
		ID:         dream.ProposalPatternID("git-fetch-tls"),
		Targets:    []string{"dreams/episodes/s1.json"},
		Status:     cfgDream.StatusRecurringTrap,
		Action:     cfgDream.ActionPromoteLearning,
		Evidence:   "s1 turn 5",
		Confidence: cfgDream.ConfidenceHigh,
		PatternKey: "git-fetch-tls",
	}
	idea := dream.Proposal{
		ID:         "idea-keep",
		Targets:    []string{"ideas/note.md"},
		Status:     cfgDream.StatusMeritorious,
		Action:     cfgDream.ActionKeep,
		Evidence:   "still live",
		Confidence: cfgDream.ConfidenceMed,
		PatternKey: "stray-key",
	}
	if _, err := dream.Reject(dreamsDir, episode, ""); err != nil {
		t.Fatalf("Reject: %v", err)
	}
	if err := dream.Record(
		dreamsDir, episode, cfgDream.DecisionAccepted,
		cfgDream.ActionPromoteLearning, "",
	); err != nil {
		t.Fatalf("Record accepted: %v", err)
	}
	if err := dream.Record(
		dreamsDir, episode, cfgDream.DecisionAmended,
		cfgDream.ActionPromoteTask, "",
	); err != nil {
		t.Fatalf("Record amended: %v", err)
	}
	if _, err := dream.Accept(root, dreamsDir, idea, ""); err != nil {
		t.Fatalf("Accept idea: %v", err)
	}
	legacy := `- {"proposal_id":"95966783655ad144",` +
		`"decision":"rejected","action":"promote-learning",` +
		`"at":"2026-12-05T01:30:00Z"}` + "\n"
	ledgerPath := filepath.Join(dreamsDir, cfgDream.FileLedger)
	f, openErr := os.OpenFile(ledgerPath, os.O_APPEND|os.O_WRONLY, 0o600)
	if openErr != nil {
		t.Fatalf("open ledger: %v", openErr)
	}
	if _, wrErr := f.WriteString(legacy); wrErr != nil {
		t.Fatalf("append legacy line: %v", wrErr)
	}
	if closeErr := f.Close(); closeErr != nil {
		t.Fatalf("close ledger: %v", closeErr)
	}

	entries, readErr := dream.ReadLedger(dreamsDir)
	if readErr != nil {
		t.Fatalf("ReadLedger: %v", readErr)
	}
	if len(entries) != 5 {
		t.Fatalf("read %d entries, want 5: %+v", len(entries), entries)
	}
	for i, want := range []string{
		"git-fetch-tls", "git-fetch-tls", "git-fetch-tls", "", "",
	} {
		if entries[i].PatternKey != want {
			t.Errorf("entry %d pattern_key = %q, want %q",
				i, entries[i].PatternKey, want)
		}
	}
	if entries[4].ProposalID != "95966783655ad144" ||
		entries[4].Decision != cfgDream.DecisionRejected {
		t.Errorf("legacy entry = %+v", entries[4])
	}
	raw, rawErr := os.ReadFile(ledgerPath)
	if rawErr != nil {
		t.Fatalf("read ledger: %v", rawErr)
	}
	lines := strings.Split(string(raw), "\n")
	if strings.Contains(lines[3], "pattern_key") {
		t.Errorf("ideas ledger line carries pattern_key: %s", lines[3])
	}
}
