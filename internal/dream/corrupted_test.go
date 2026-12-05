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

	cfgDream "github.com/ActiveMemory/ctx/internal/config/dream"
	cfgFs "github.com/ActiveMemory/ctx/internal/config/fs"
	"github.com/ActiveMemory/ctx/internal/dream"
	ctxIo "github.com/ActiveMemory/ctx/internal/io"
)

// corruptedFixture is a regression corpus modeled on the corrupted-
// artifact appendix of arXiv 2605.12978 ("Useful Memories Become Faulty
// When Continuously Updated by LLMs"): one well-formed proposal among
// several corrupted ones (an unknown status enum, stripped evidence, a
// dropped target, and episode proposals missing pattern_key, missing
// evidence, or attempting archive). It guards the review/dedup gate
// against silently admitting a faulty artifact.
const corruptedFixture = "testdata/corrupted-2605.12978.json"

// TestCorruptedArtifactGate feeds the corrupted corpus through the real
// reader and the schema gate and asserts that only the one well-formed,
// provenance-bearing proposal survives — the corrupted entries are
// rejected, not silently admitted.
func TestCorruptedArtifactGate(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	runDir := t.TempDir()

	data, readErr := os.ReadFile(corruptedFixture)
	if readErr != nil {
		t.Fatalf("read fixture: %v", readErr)
	}
	if writeErr := ctxIo.SafeWriteFileAtomic(
		filepath.Join(runDir, cfgDream.FileProposals), data, cfgFs.PermSecret,
	); writeErr != nil {
		t.Fatalf("stage proposals: %v", writeErr)
	}

	proposals, err := dream.ReadProposals(runDir)
	if err != nil {
		t.Fatalf("ReadProposals on a well-formed array: %v", err)
	}
	if len(proposals) != 7 {
		t.Fatalf("expected 7 parsed proposals, got %d", len(proposals))
	}

	var survived []string
	rejected := make(map[string]error)
	for _, p := range proposals {
		if validErr := dream.ProposalValid(p); validErr == nil {
			survived = append(survived, p.ID)
		} else {
			rejected[p.ID] = validErr
		}
	}
	if len(survived) != 1 || survived[0] != "clean-1" {
		t.Fatalf(
			"gate should pass only the provenance-bearing proposal; survived=%v",
			survived,
		)
	}

	wantSubstr := map[string]string{
		"episode-missing-pattern-key": cfgDream.FieldPatternKey,
		"episode-missing-evidence":    cfgDream.FieldEvidence,
		"episode-disallowed-archive":  cfgDream.ActionArchive,
	}
	for id, substr := range wantSubstr {
		rejErr, ok := rejected[id]
		if !ok {
			t.Errorf("corrupted proposal %q was not rejected", id)
			continue
		}
		if !strings.Contains(rejErr.Error(), substr) {
			t.Errorf(
				"rejection for %q = %q, want substring %q",
				id, rejErr.Error(), substr,
			)
		}
	}
}

// TestCorruptedArtifactMalformedJSON asserts a structurally corrupt
// proposals file surfaces as an error, not a panic or a silent empty
// result that would let a pass look successful while reading garbage.
func TestCorruptedArtifactMalformedJSON(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	runDir := t.TempDir()

	if writeErr := ctxIo.SafeWriteFileAtomic(
		filepath.Join(runDir, cfgDream.FileProposals),
		[]byte("{ this is not valid json"), cfgFs.PermSecret,
	); writeErr != nil {
		t.Fatalf("stage malformed proposals: %v", writeErr)
	}

	if _, err := dream.ReadProposals(runDir); err == nil {
		t.Fatal("expected an error on malformed proposals.json, got nil")
	}
}

// TestCorruptedArtifactDedup asserts the dedup-against-seen gate drops a
// proposal already recorded in the ledger — so a corrupted artifact that
// was already decided cannot re-surface on a later pass.
func TestCorruptedArtifactDedup(t *testing.T) {
	proposals := []dream.Proposal{
		{ID: "clean-1"},
		{ID: "already-decided"},
	}
	ledger := []dream.LedgerEntry{
		{ProposalID: "already-decided", Decision: cfgDream.DecisionRejected},
	}

	pending := dream.PendingProposals(proposals, ledger)
	if len(pending) != 1 || pending[0].ID != "clean-1" {
		t.Fatalf(
			"dedup-against-seen should drop the already-decided artifact; pending=%v",
			pending,
		)
	}
}
