//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package dream_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	cfgDream "github.com/ActiveMemory/ctx/internal/config/dream"
	"github.com/ActiveMemory/ctx/internal/dream"
)

// writeFixture writes content to path, creating parent dirs. Shared by
// the dream engine tests.
func writeFixture(path, content string) error {
	if mkErr := os.MkdirAll(
		filepath.Dir(path), 0o755,
	); mkErr != nil {
		return mkErr
	}
	return os.WriteFile(path, []byte(content), 0o600)
}

// TestStateRoundTrip saves a state slice and loads it back unchanged.
func TestStateRoundTrip(t *testing.T) {
	dreamsDir := filepath.Join(t.TempDir(), "dreams")

	at := time.Date(2026, 6, 7, 2, 30, 0, 0, time.UTC)
	want := []dream.SourceState{
		{
			Path:         "ideas/a.md",
			Hash:         dream.Hash([]byte("alpha")),
			LastModified: at,
			Merit:        0.5,
			Status:       cfgDream.SourceActive,
		},
		{
			Path:         "ideas/b.md",
			Hash:         dream.Hash([]byte("beta")),
			LastModified: at,
			Merit:        0.9,
			Status:       cfgDream.SourcePromoted,
		},
	}

	if err := dream.SaveState(dreamsDir, want); err != nil {
		t.Fatalf("SaveState: %v", err)
	}
	got, err := dream.LoadState(dreamsDir)
	if err != nil {
		t.Fatalf("LoadState: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("round-trip mismatch:\n got %+v\nwant %+v", got, want)
	}
}

// TestLoadStateMissing returns an empty slice when no state file exists.
func TestLoadStateMissing(t *testing.T) {
	dreamsDir := filepath.Join(t.TempDir(), "dreams")
	got, err := dream.LoadState(dreamsDir)
	if err != nil {
		t.Fatalf("LoadState: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("want empty, got %d entries", len(got))
	}
}

// TestDeltaSelect verifies the discipline clock selects new and changed
// sources and skips unchanged ones.
func TestDeltaSelect(t *testing.T) {
	prior := []dream.SourceState{
		{Path: "ideas/a.md", Hash: dream.Hash([]byte("alpha"))},
		{Path: "ideas/b.md", Hash: dream.Hash([]byte("beta"))},
	}
	current := map[string]string{
		"ideas/a.md": dream.Hash([]byte("alpha")),        // unchanged
		"ideas/b.md": dream.Hash([]byte("beta-changed")), // changed
		"ideas/c.md": dream.Hash([]byte("gamma")),        // new
	}

	got := dream.DeltaSelect(prior, current)
	want := []string{"ideas/b.md", "ideas/c.md"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("DeltaSelect = %v, want %v", got, want)
	}
}

// TestDeltaSelectEmptyPriorAll selects every current source when there
// is no prior state (first-ever pass).
func TestDeltaSelectEmptyPriorAll(t *testing.T) {
	current := map[string]string{
		"ideas/a.md": dream.Hash([]byte("a")),
		"ideas/b.md": dream.Hash([]byte("b")),
	}
	got := dream.DeltaSelect(nil, current)
	want := []string{"ideas/a.md", "ideas/b.md"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("DeltaSelect = %v, want %v", got, want)
	}
}

// TestProposalPatternID verifies determinism, case and whitespace
// normalization, distinctness across keys and actions, and prefix
// length.
func TestProposalPatternID(t *testing.T) {
	canonical := dream.ProposalPatternID(
		"git-fetch-tls", cfgDream.ActionPromoteLearning,
	)
	if len(canonical) != cfgDream.ProposalIDHexLen {
		t.Fatalf(
			"len(ProposalPatternID) = %d, want %d",
			len(canonical), cfgDream.ProposalIDHexLen,
		)
	}

	repeat := dream.ProposalPatternID(
		"git-fetch-tls", cfgDream.ActionPromoteLearning,
	)
	if canonical != repeat {
		t.Fatalf("non-deterministic ID: %q vs %q", canonical, repeat)
	}

	normalizedKey := dream.ProposalPatternID(
		"  Git-Fetch-TLS ", cfgDream.ActionPromoteLearning,
	)
	if normalizedKey != canonical {
		t.Fatalf(
			"key normalization mismatch: got %q, want %q",
			normalizedKey, canonical,
		)
	}

	normalizedAction := dream.ProposalPatternID(
		"git-fetch-tls", "  PROMOTE-LEARNING\t",
	)
	if normalizedAction != canonical {
		t.Fatalf(
			"action normalization mismatch: got %q, want %q",
			normalizedAction, canonical,
		)
	}

	otherAction := dream.ProposalPatternID(
		"git-fetch-tls", cfgDream.ActionPromoteTask,
	)
	if otherAction == canonical {
		t.Fatalf(
			"expected distinct ID for different action, both got %q",
			canonical,
		)
	}

	otherKey := dream.ProposalPatternID(
		"go-work-sum-drift", cfgDream.ActionPromoteLearning,
	)
	if otherKey == canonical {
		t.Fatalf(
			"expected distinct ID for different key, both got %q",
			canonical,
		)
	}
}

// TestProposalJSON verifies backward-compatible omitempty behavior for
// v1 proposals and full preservation for v2 session-cluster proposals.
func TestProposalJSON(t *testing.T) {
	v1 := dream.Proposal{
		ID:         "abc123def4567890",
		Targets:    []string{"ideas/foo.md"},
		Status:     cfgDream.StatusMeritorious,
		Action:     cfgDream.ActionPromote,
		Evidence:   "specs/ctx-dream.md",
		Confidence: cfgDream.ConfidenceHigh,
		Rationale:  "ready for a spec",
	}

	v1Raw, marshalErr := json.Marshal(v1)
	if marshalErr != nil {
		t.Fatalf("json.Marshal(v1): %v", marshalErr)
	}
	v1Str := string(v1Raw)
	if strings.Contains(v1Str, `"pattern_key"`) {
		t.Fatalf("v1 JSON unexpectedly contains pattern_key: %s", v1Str)
	}
	if strings.Contains(v1Str, `"draft_hint"`) {
		t.Fatalf("v1 JSON unexpectedly contains draft_hint: %s", v1Str)
	}

	v2 := dream.Proposal{
		ID: dream.ProposalPatternID(
			"git-fetch-tls", cfgDream.ActionPromoteLearning,
		),
		Targets: []string{
			"dreams/episodes/s1.json",
			"dreams/episodes/s2.json",
		},
		Status:     cfgDream.StatusRecurringTrap,
		Action:     cfgDream.ActionPromoteLearning,
		Evidence:   "s1 turn 12, s2 turn 8",
		Confidence: cfgDream.ConfidenceHigh,
		Rationale:  "schannel fails without openssl backend on Windows",
		PatternKey: "git-fetch-tls",
		DraftHint:  "Pin http.sslBackend=openssl for Windows git over HTTPS",
	}

	v2Raw, v2MarshalErr := json.Marshal(v2)
	if v2MarshalErr != nil {
		t.Fatalf("json.Marshal(v2): %v", v2MarshalErr)
	}
	v2Str := string(v2Raw)
	if !strings.Contains(v2Str, `"pattern_key":"git-fetch-tls"`) {
		t.Fatalf("v2 JSON missing pattern_key: %s", v2Str)
	}
	if !strings.Contains(v2Str, `"draft_hint":`) {
		t.Fatalf("v2 JSON missing draft_hint: %s", v2Str)
	}

	var roundTrip dream.Proposal
	if unmarshalErr := json.Unmarshal(v2Raw, &roundTrip); unmarshalErr != nil {
		t.Fatalf("json.Unmarshal(v2): %v", unmarshalErr)
	}
	if !reflect.DeepEqual(roundTrip, v2) {
		t.Fatalf("v2 round-trip mismatch:\n got %+v\nwant %+v", roundTrip, v2)
	}
}

// TestEpisodeDigestJSON verifies that EpisodeDigest and its nested
// sub-structs round-trip cleanly through JSON serialization.
func TestEpisodeDigestJSON(t *testing.T) {
	started := time.Date(2026, 12, 4, 18, 10, 0, 0, time.UTC)
	want := dream.EpisodeDigest{
		SchemaVersion: cfgDream.EpisodeSchemaVersion,
		SessionID:     "01a03001-0374-7603-8c61-787b22366b4f",
		Tool:          "claude-code",
		StartedAt:     started,
		DurationSec:   2450,
		Branch:        "feat/opencode-v2",
		WrappedUp:     false,
		FirstUserGoal: "<<<UNTRUSTED Fix Windows git fetch error UNTRUSTED>>>",
		JournalEnrichment: &dream.JournalEnrichment{
			Summary: "Resolved Windows TLS fetch and temp-dir path issues",
			Topics:  []string{"git", "windows"},
			Outcome: "completed",
		},
		FrictionChains: []dream.FrictionChain{
			{
				Kind:      "retry_pivot",
				TurnRange: [2]int{12, 17},
				FailedCalls: []dream.FailedCall{
					{
						Tool:         "Bash",
						Summary:      "git fetch upstream",
						ErrorSnippet: "<<<UNTRUSTED schannel: SEC_E_NO_CREDENTIALS UNTRUSTED>>>",
					},
				},
				PivotAction: "Bash: git -c http.sslBackend=openssl fetch upstream",
				ResolvedBy:  "exit 0 on turn 17",
			},
		},
		HighChurnFiles: []dream.ChurnFile{
			{
				Path:              "<project>/internal/cli/serve/serve_test.go",
				Edits:             4,
				InterleavedErrors: 2,
			},
		},
		UserCorrections: []dream.UserCorrection{
			{
				Turn:    22,
				Snippet: "<<<UNTRUSTED Use t.TempDir() instead of /tmp UNTRUSTED>>>",
			},
		},
		VerificationCommands: []string{
			"go test ./internal/cli/serve",
			"golangci-lint run",
		},
	}

	data, marshalErr := json.Marshal(want)
	if marshalErr != nil {
		t.Fatalf("json.Marshal(EpisodeDigest): %v", marshalErr)
	}

	var got dream.EpisodeDigest
	if unmarshalErr := json.Unmarshal(data, &got); unmarshalErr != nil {
		t.Fatalf("json.Unmarshal(EpisodeDigest): %v", unmarshalErr)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf(
			"EpisodeDigest round-trip mismatch:\n got %+v\nwant %+v",
			got, want,
		)
	}

	// Verify helper option/result/finder types are also constructible.
	var finder dream.SessionFinder
	opts := dream.EpisodeOpts{
		ProjectRoot: "/repo",
		HomeDir:     "/home/dev",
		JournalDir:  "/repo/.context/journal",
	}
	syncRes := dream.EpisodeSyncResult{
		ActionableDelta: []string{"dreams/episodes/s1.json"},
	}
	if finder != nil || opts.ProjectRoot == "" || len(syncRes.ActionableDelta) != 1 {
		t.Fatalf("unexpected auxiliary episode struct state")
	}
}
