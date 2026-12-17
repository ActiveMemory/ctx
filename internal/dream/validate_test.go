//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package dream_test

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	cfgDream "github.com/ActiveMemory/ctx/internal/config/dream"
	"github.com/ActiveMemory/ctx/internal/dream"
)

// TestSourceKnown verifies that known source scopes pass and empty or
// unrecognized values are rejected.
func TestSourceKnown(t *testing.T) {
	for _, valid := range []cfgDream.Source{
		cfgDream.SourceAll,
		cfgDream.SourceIdeas,
		cfgDream.SourceSessions,
	} {
		if !dream.SourceKnown(valid) {
			t.Errorf("SourceKnown(%q) = false, want true", valid)
		}
	}
	for _, invalid := range []cfgDream.Source{"", "bogus", "ALL"} {
		if dream.SourceKnown(invalid) {
			t.Errorf("SourceKnown(%q) = true, want false", invalid)
		}
	}
}

// TestProposalValid accepts a fully-known proposal and rejects ones
// carrying an unknown status, action, or confidence, or missing their
// targets, evidence, or ID.
func TestProposalValid(t *testing.T) {
	good := dream.Proposal{
		ID:         "p1",
		Targets:    []string{"ideas/a.md"},
		Status:     cfgDream.StatusMeritorious,
		Action:     cfgDream.ActionKeep,
		Evidence:   "spec",
		Confidence: cfgDream.ConfidenceHigh,
	}
	if err := dream.ProposalValid(good); err != nil {
		t.Fatalf("known proposal rejected: %v", err)
	}

	cases := []struct {
		name string
		p    dream.Proposal
	}{
		{
			name: "bad status",
			p: dream.Proposal{
				ID: "p2", Status: "nonsense",
				Action:     cfgDream.ActionKeep,
				Confidence: cfgDream.ConfidenceHigh,
			},
		},
		{
			name: "bad action",
			p: dream.Proposal{
				ID: "p3", Status: cfgDream.StatusSidenote,
				Action: "nuke", Confidence: cfgDream.ConfidenceLow,
			},
		},
		{
			name: "bad confidence",
			p: dream.Proposal{
				ID: "p4", Status: cfgDream.StatusDuplicate,
				Action: cfgDream.ActionMerge, Confidence: "certain",
			},
		},
		{
			name: "missing targets",
			p: dream.Proposal{
				ID: "p5", Targets: nil,
				Status:     cfgDream.StatusMeritorious,
				Action:     cfgDream.ActionKeep,
				Evidence:   "spec",
				Confidence: cfgDream.ConfidenceHigh,
			},
		},
		{
			name: "missing evidence (stripped provenance)",
			p: dream.Proposal{
				ID: "p6", Targets: []string{"ideas/a.md"},
				Status:     cfgDream.StatusMeritorious,
				Action:     cfgDream.ActionKeep,
				Evidence:   "",
				Confidence: cfgDream.ConfidenceHigh,
			},
		},
		{
			name: "missing id",
			p: dream.Proposal{
				ID: " ", Targets: []string{"ideas/a.md"},
				Status:     cfgDream.StatusMeritorious,
				Action:     cfgDream.ActionKeep,
				Evidence:   "spec",
				Confidence: cfgDream.ConfidenceHigh,
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := dream.ProposalValid(tc.p); err == nil {
				t.Fatal("expected validation error, got nil")
			}
		})
	}
}

// TestProposalValidTargetScope verifies that a target that is not an
// episode digest must stay under ideas/ once cleaned: a path outside
// ideas/, one that climbs out through "..", and an absolute path are
// rejected, in either slash style and beside a valid target.
func TestProposalValidTargetScope(t *testing.T) {
	p := dream.Proposal{
		ID:         "p1",
		Status:     cfgDream.StatusImplemented,
		Action:     cfgDream.ActionArchive,
		Evidence:   "spec",
		Confidence: cfgDream.ConfidenceHigh,
	}
	for _, target := range []string{
		"ideas/a.md", `ideas\a.md`, "./ideas/sub/a.md", "ideas/x/../a.md",
		"ideas/done-later.md",
	} {
		p.Targets = []string{target}
		if err := dream.ProposalValid(p); err != nil {
			t.Errorf("target %q rejected: %v", target, err)
		}
	}
	for _, target := range []string{
		".context/TASKS.md",
		"ideas/../.context/DECISIONS.md",
		`ideas\..\.context\DECISIONS.md`,
		`ideas/a\b/../../.context/TASKS.md`,
		`ideas/a\b.md`,
		"ideas/done",
		"ideas/done/",
		"ideas/done/old.md",
		`ideas\done\old.md`,
		"ideas/x/../done/old.md",
		"ideas/a\nb.md",
		"ideas/a\rb.md",
		"ideas/a\tb.md",
		"ideas/a\x1b[31mb.md",
		"ideas/a\u2028b.md",
		"/etc/passwd",
		`C:\notes\a.md`,
		"notes/ideas/a.md",
		"ideas",
		"dreams/state.json",
	} {
		p.Targets = []string{"ideas/a.md", target}
		if err := dream.ProposalValid(p); err == nil {
			t.Errorf("target %q accepted", target)
		}
	}

	// Out-of-tree or malformed episode targets are rejected even with a
	// non-empty pattern_key and an allowed action such as keep.
	ep := dream.Proposal{
		ID:         "ep-scope",
		Status:     cfgDream.StatusRecurringTrap,
		Action:     cfgDream.ActionKeep,
		Evidence:   "spec",
		Confidence: cfgDream.ConfidenceHigh,
		PatternKey: "scope-check",
	}
	for _, target := range []string{
		"/tmp/other/dreams/episodes/x.json",
		`C:\other\dreams\episodes\x.json`,
		"../dreams/episodes/x.json",
		"dreams/episodes/sub/x.json",
		"dreams/episodes/x.txt",
		"dreams/episodes/x\n.json",
		"dreams/episodes/x\x1b.json",
		`dreams/episodes/a\b/../../x.json`,
	} {
		ep.Targets = []string{target}
		err := dream.ProposalValid(ep)
		if err == nil {
			t.Errorf("episode target %q accepted", target)
			continue
		}
		if !strings.Contains(err.Error(), cfgDream.FieldTargets) {
			t.Errorf("episode target %q error %q must mention %q",
				target, err.Error(), cfgDream.FieldTargets)
		}
	}
}

// TestSourceStatusAndDecisionKnown exercises the lifecycle and decision
// predicates across known and unknown values.
func TestSourceStatusAndDecisionKnown(t *testing.T) {
	if !dream.SourceStatusKnown(cfgDream.SourceMerged) {
		t.Fatal("SourceMerged must be known")
	}
	if dream.SourceStatusKnown("zombie") {
		t.Fatal("unknown source status must be rejected")
	}
	if !dream.DecisionKnown(cfgDream.DecisionAmended) {
		t.Fatal("DecisionAmended must be known")
	}
	if dream.DecisionKnown("maybe") {
		t.Fatal("unknown decision must be rejected")
	}
}

// TestProposalValidEpisode verifies v2 episode proposal validation:
// valid episode statuses and promote-* actions pass with pattern_key,
// missing pattern_key and archive/mark-blog are rejected across Unix
// and Windows paths, and v1 ideas/ proposals stay backward-compatible.
func TestProposalValidEpisode(t *testing.T) {
	// v1 ideas/ proposals without pattern_key remain accepted for
	// mechanical archive and mark-blog actions.
	for _, action := range []cfgDream.ProposalAction{
		cfgDream.ActionArchive,
		cfgDream.ActionMarkBlog,
	} {
		v1 := dream.Proposal{
			ID:         "v1-" + action,
			Targets:    []string{"ideas/a.md"},
			Status:     cfgDream.StatusImplemented,
			Action:     action,
			Evidence:   "commit abc1234",
			Confidence: cfgDream.ConfidenceHigh,
		}
		if err := dream.ProposalValid(v1); err != nil {
			t.Errorf("v1 ideas proposal with %s rejected: %v", action, err)
		}
	}

	// All 3 new episode statuses and all 5 new promote-* actions pass
	// when pattern_key is populated.
	statuses := []cfgDream.ProposalStatus{
		cfgDream.StatusRecurringTrap,
		cfgDream.StatusRecurringWorkflow,
		cfgDream.StatusToolingGap,
	}
	actions := []cfgDream.ProposalAction{
		cfgDream.ActionPromoteLearning,
		cfgDream.ActionPromoteConvention,
		cfgDream.ActionPromoteDecision,
		cfgDream.ActionPromoteSkill,
		cfgDream.ActionPromoteTask,
	}
	for i, action := range actions {
		status := statuses[i%len(statuses)]
		target := "dreams/episodes/s1.json"
		if i%2 == 1 {
			target = `dreams\episodes\s1.json`
		}
		p := dream.Proposal{
			ID:         "ep-ok-" + action,
			Targets:    []string{target},
			Status:     status,
			Action:     action,
			Evidence:   "s1 turn 4, s2 turn 7",
			Confidence: cfgDream.ConfidenceHigh,
			PatternKey: "windows-git-schannel",
		}
		if err := dream.ProposalValid(p); err != nil {
			t.Errorf(
				"valid episode proposal (%s, %s, %q) rejected: %v",
				status, action, target, err,
			)
		}
	}

	// Missing or whitespace-only pattern_key on episode targets must be
	// rejected with an error mentioning pattern_key.
	missingKeyCases := []struct {
		name       string
		targets    []string
		patternKey string
	}{
		{
			name:       "empty pattern_key unix",
			targets:    []string{"dreams/episodes/s1.json"},
			patternKey: "",
		},
		{
			name:       "whitespace pattern_key windows",
			targets:    []string{`dreams\episodes\s1.json`},
			patternKey: "   \t ",
		},
		{
			name:       "dot-slash episode target",
			targets:    []string{"./dreams/episodes/s1.json"},
			patternKey: "",
		},
		{
			name:       "mixed targets containing episode",
			targets:    []string{"ideas/a.md", "dreams/episodes/s2.json"},
			patternKey: "",
		},
		{
			name:       "unix absolute episode target",
			targets:    []string{"/repo/dreams/episodes/s1.json"},
			patternKey: "",
		},
		{
			name:       "windows absolute episode target",
			targets:    []string{`C:\repo\dreams\episodes\s1.json`},
			patternKey: "",
		},
		{
			name:       "native absolute episode target",
			targets:    []string{filepath.Join(t.TempDir(), "dreams", "episodes", "s1.json")},
			patternKey: "",
		},
	}
	for _, tc := range missingKeyCases {
		t.Run(tc.name, func(t *testing.T) {
			p := dream.Proposal{
				ID:         "ep-nokey",
				Targets:    tc.targets,
				Status:     cfgDream.StatusRecurringTrap,
				Action:     cfgDream.ActionPromoteLearning,
				Evidence:   "s1 turn 8",
				Confidence: cfgDream.ConfidenceMed,
				PatternKey: tc.patternKey,
			}
			err := dream.ProposalValid(p)
			if err == nil {
				t.Fatal("expected error for missing pattern_key, got nil")
			}
			if !strings.Contains(err.Error(), cfgDream.FieldPatternKey) {
				t.Fatalf(
					"error %q must mention %q",
					err.Error(), cfgDream.FieldPatternKey,
				)
			}
		})
	}

	// Mechanical ideas-only actions (archive, mark-blog) must be
	// rejected on episode targets across Unix and Windows path forms.
	disallowedCases := []struct {
		name   string
		target string
		action cfgDream.ProposalAction
	}{
		{
			name:   "archive unix",
			target: "dreams/episodes/s1.json",
			action: cfgDream.ActionArchive,
		},
		{
			name:   "archive windows",
			target: `dreams\episodes\s1.json`,
			action: cfgDream.ActionArchive,
		},
		{
			name:   "archive dot-slash",
			target: "./dreams/episodes/s1.json",
			action: cfgDream.ActionArchive,
		},
		{
			name:   "mark-blog unix",
			target: "dreams/episodes/s1.json",
			action: cfgDream.ActionMarkBlog,
		},
		{
			name:   "mark-blog windows",
			target: `dreams\episodes\s1.json`,
			action: cfgDream.ActionMarkBlog,
		},
		{
			name:   "archive unix absolute",
			target: "/repo/dreams/episodes/s1.json",
			action: cfgDream.ActionArchive,
		},
		{
			name:   "archive windows absolute",
			target: `C:\repo\dreams\episodes\s1.json`,
			action: cfgDream.ActionArchive,
		},
		{
			name:   "archive native absolute",
			target: filepath.Join(t.TempDir(), "dreams", "episodes", "s1.json"),
			action: cfgDream.ActionArchive,
		},
		{
			name:   "mark-blog unix absolute",
			target: "/repo/dreams/episodes/s1.json",
			action: cfgDream.ActionMarkBlog,
		},
		{
			name:   "mark-blog windows absolute",
			target: `C:\repo\dreams\episodes\s1.json`,
			action: cfgDream.ActionMarkBlog,
		},
		{
			name:   "mark-blog native absolute",
			target: filepath.Join(t.TempDir(), "dreams", "episodes", "s1.json"),
			action: cfgDream.ActionMarkBlog,
		},
	}
	for _, tc := range disallowedCases {
		t.Run(tc.name, func(t *testing.T) {
			p := dream.Proposal{
				ID:         "ep-bad-action",
				Targets:    []string{tc.target},
				Status:     cfgDream.StatusToolingGap,
				Action:     tc.action,
				Evidence:   "s1 turn 5",
				Confidence: cfgDream.ConfidenceHigh,
				PatternKey: "some-pattern",
			}
			err := dream.ProposalValid(p)
			if err == nil {
				t.Fatalf(
					"expected error for %s on %q, got nil",
					tc.action, tc.target,
				)
			}
			if !strings.Contains(err.Error(), tc.action) {
				t.Fatalf("error %q must mention %q", err.Error(), tc.action)
			}
		})
	}
}

// writeDigest writes d as episodes/<name> under dreamsDir.
func writeDigest(
	t *testing.T, dreamsDir, name string, d dream.EpisodeDigest,
) {
	t.Helper()
	data, marshalErr := json.Marshal(d)
	if marshalErr != nil {
		t.Fatalf("marshal digest %s: %v", name, marshalErr)
	}
	if wrErr := writeFixture(
		filepath.Join(dreamsDir, cfgDream.DirEpisodes, name), string(data),
	); wrErr != nil {
		t.Fatalf("write digest %s: %v", name, wrErr)
	}
}

// resolvedChain returns one friction chain resolved after n failed
// calls.
func resolvedChain(n int) []dream.FrictionChain {
	calls := make([]dream.FailedCall, n)
	for i := range calls {
		calls[i] = dream.FailedCall{
			Tool: "Bash", Summary: "git fetch upstream",
			ErrorSnippet: "fatal: schannel",
		}
	}
	return []dream.FrictionChain{{
		Kind:        cfgDream.FrictionKindRetryPivot,
		FailedCalls: calls,
		ResolvedBy:  "exit 0 on turn 9",
	}}
}

// episodeProposal returns a session-cluster proposal for key citing
// targets, under a model-written ID that ctx dream must replace.
func episodeProposal(key string, targets ...string) dream.Proposal {
	return dream.Proposal{
		ID:         "model-written",
		Targets:    targets,
		Status:     cfgDream.StatusRecurringTrap,
		Action:     cfgDream.ActionPromoteLearning,
		Evidence:   key + " turn 3",
		Confidence: cfgDream.ConfidenceHigh,
		PatternKey: key,
	}
}

// finalize runs FinalizeProposals and collects the dropped proposals
// and their reasons.
func finalize(
	dreamsDir string, hashes map[string]string, in ...dream.Proposal,
) (kept, dropped []dream.Proposal, reasons []error) {
	kept = dream.FinalizeProposals(
		dreamsDir, hashes, in,
		func(p dream.Proposal, reason error) {
			dropped = append(dropped, p)
			reasons = append(reasons, reason)
		},
	)
	return kept, dropped, reasons
}

// TestFinalizeProposals verifies that every kept or dropped episode
// proposal carries the ID ctx dream derives from its pattern_key, that
// an episode target must name an existing digest, and that the session
// threshold holds: two distinct sessions, or one unwrapped session with
// a resolved chain of enough failed calls or with churn plus a green
// verification.
func TestFinalizeProposals(t *testing.T) {
	dreamsDir := filepath.Join(t.TempDir(), "dreams")
	writeDigest(t, dreamsDir, "s1.json", dream.EpisodeDigest{SessionID: "s1"})
	writeDigest(t, dreamsDir, "s2.json", dream.EpisodeDigest{SessionID: "s2"})
	writeDigest(t, dreamsDir, "pivot.json", dream.EpisodeDigest{
		SessionID:      "pivot",
		FrictionChains: resolvedChain(cfgDream.PivotMinFailures),
	})
	writeDigest(t, dreamsDir, "cheap.json", dream.EpisodeDigest{
		SessionID:      "cheap",
		FrictionChains: resolvedChain(cfgDream.PivotMinFailures - 1),
	})
	writeDigest(t, dreamsDir, "wrapped.json", dream.EpisodeDigest{
		SessionID:      "wrapped",
		WrappedUp:      true,
		FrictionChains: resolvedChain(cfgDream.PivotMinFailures),
	})
	writeDigest(t, dreamsDir, "churn.json", dream.EpisodeDigest{
		SessionID: "churn",
		HighChurnFiles: []dream.ChurnFile{
			{Path: "main.go", Edits: 4, InterleavedErrors: 2},
		},
		VerificationCommands: []string{"go test ./..."},
	})
	if wrErr := writeFixture(filepath.Join(
		dreamsDir, cfgDream.DirEpisodes, "broken.json",
	), "{not json"); wrErr != nil {
		t.Fatalf("write broken digest: %v", wrErr)
	}

	threshold := fmt.Sprintf(
		cfgDream.ReasonSessionThreshold, cfgDream.MinEpisodeSessions,
	)
	emptyID := episodeProposal(
		"empty-id", "dreams/episodes/s1.json", "dreams/episodes/s2.json",
	)
	emptyID.ID = ""
	noKey := episodeProposal(
		"", "dreams/episodes/s1.json", "dreams/episodes/s2.json",
	)
	cases := []struct {
		name    string
		in      dream.Proposal
		wantErr string
	}{
		{
			name: "two sessions under a model-written id",
			in: episodeProposal(
				"two-sessions",
				"dreams/episodes/s1.json", "dreams/episodes/s2.json",
			),
		},
		{name: "empty id", in: emptyID},
		{
			name: "single wrapped-up session",
			in: episodeProposal(
				"wrapped", "dreams/episodes/wrapped.json",
			),
			wantErr: threshold,
		},
		{
			name: "single session with a costly pivot",
			in:   episodeProposal("pivot", "dreams/episodes/pivot.json"),
		},
		{
			name:    "single session with a cheap pivot",
			in:      episodeProposal("cheap", "dreams/episodes/cheap.json"),
			wantErr: threshold,
		},
		{
			name: "single session with churn and verification",
			in:   episodeProposal("churn", "dreams/episodes/churn.json"),
		},
		{
			name:    "single session with an unreadable digest",
			in:      episodeProposal("broken", "dreams/episodes/broken.json"),
			wantErr: threshold,
		},
		{
			name: "missing digest",
			in: episodeProposal(
				"missing",
				"dreams/episodes/missing.json", "dreams/episodes/s1.json",
			),
			wantErr: "dreams/episodes/missing.json",
		},
		{
			name: "one session spelled three ways",
			in: episodeProposal(
				"spellings", "dreams/episodes/s1.json",
				`dreams\episodes\s1.json`, "./dreams/episodes/s1.json",
			),
			wantErr: threshold,
		},
		{
			name: "absolute target",
			in: episodeProposal(
				"absolute",
				filepath.Join(dreamsDir, cfgDream.DirEpisodes, "s1.json"),
				"dreams/episodes/s2.json",
			),
			wantErr: cfgDream.FieldTargets,
		},
		{
			name: "target in a subfolder",
			in: episodeProposal(
				"subfolder",
				"dreams/episodes/sub/s1.json", "dreams/episodes/s2.json",
			),
			wantErr: cfgDream.FieldTargets,
		},
		{
			name: "target in another checkout",
			in: episodeProposal(
				"climb",
				"../dreams/episodes/s1.json", "dreams/episodes/s2.json",
			),
			wantErr: cfgDream.FieldTargets,
		},
		{
			name: "target in another checkout with backslashes",
			in: episodeProposal(
				"climb-backslash",
				`..\dreams\episodes\s1.json`, "dreams/episodes/s2.json",
			),
			wantErr: cfgDream.FieldTargets,
		},
		{
			name: "target climbing out of episodes is out of scope",
			in: episodeProposal(
				"climb-out",
				"dreams/episodes/../../s1.json", "dreams/episodes/s2.json",
			),
			wantErr: cfgDream.FieldTargets,
		},
		{name: "missing pattern_key", in: noKey, wantErr: cfgDream.FieldPatternKey},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			kept, dropped, reasons := finalize(dreamsDir, nil, tc.in)
			wantID := dream.ProposalPatternID(tc.in.PatternKey)
			if tc.wantErr == "" {
				if len(reasons) != 0 {
					t.Fatalf("unexpected drop: %v", reasons)
				}
				if len(kept) != 1 || kept[0].ID != wantID {
					t.Fatalf("kept = %+v, want one proposal %q", kept, wantID)
				}
				return
			}
			if len(kept) != 0 || len(dropped) != 1 {
				t.Fatalf("kept %+v, dropped %+v; want one drop", kept, dropped)
			}
			if dropped[0].ID != wantID {
				t.Fatalf("dropped ID = %q, want %q", dropped[0].ID, wantID)
			}
			msg := reasons[0].Error()
			if !strings.Contains(msg, tc.wantErr) ||
				!strings.Contains(msg, wantID) {
				t.Fatalf("reason %q must name %q and %q", msg, tc.wantErr, wantID)
			}
		})
	}
}

// TestFinalizeProposalsMerge verifies that proposals sharing a
// pattern_key merge into the first occurrence whatever action each
// recommends (targets unioned and sorted, evidence joined once), that
// two single-session proposals pass the threshold together, that two
// ideas proposals with different targets stay apart, and that a run
// whose proposals all drop yields an empty, non-nil set.
func TestFinalizeProposalsMerge(t *testing.T) {
	dreamsDir := t.TempDir()
	writeDigest(t, dreamsDir, "s1.json", dream.EpisodeDigest{SessionID: "s1"})
	writeDigest(t, dreamsDir, "s2.json", dream.EpisodeDigest{SessionID: "s2"})

	first := episodeProposal("git-fetch-tls", "dreams/episodes/s2.json")
	first.Evidence = "s2 turn 5; s2 turn 9"
	second := episodeProposal(" Git-Fetch-TLS", `dreams\episodes\s1.json`)
	second.Action = cfgDream.ActionPromoteTask
	second.Evidence = "s1 turn 3; s2 turn 9"
	repeat := episodeProposal("git-fetch-tls", "dreams/episodes/s2.json")
	repeat.Evidence = "s2 turn 5; s2 turn 9"
	ideaA := dream.Proposal{
		ID: "garbage", Targets: []string{"ideas/a.md"},
		Status: cfgDream.StatusSidenote, Action: cfgDream.ActionArchive,
		Evidence: "aside", Confidence: cfgDream.ConfidenceLow,
	}
	ideaB := ideaA
	ideaB.Targets = []string{"ideas/b.md"}

	kept, _, reasons := finalize(
		dreamsDir, nil, first, ideaA, second, ideaB, repeat,
	)
	if len(reasons) != 0 {
		t.Fatalf("unexpected drops: %v", reasons)
	}
	if len(kept) != 3 {
		t.Fatalf("kept %d proposals, want 3: %+v", len(kept), kept)
	}
	merged := kept[0]
	if merged.ID != dream.ProposalPatternID("git-fetch-tls") {
		t.Errorf("merged ID = %q", merged.ID)
	}
	if merged.Action != cfgDream.ActionPromoteLearning {
		t.Errorf("merged action = %q, want the first one", merged.Action)
	}
	wantTargets := []string{
		"dreams/episodes/s1.json", "dreams/episodes/s2.json",
	}
	if !reflect.DeepEqual(merged.Targets, wantTargets) {
		t.Errorf("merged targets = %v, want %v", merged.Targets, wantTargets)
	}
	if merged.Evidence != "s2 turn 5; s2 turn 9; s1 turn 3" {
		t.Errorf("merged evidence = %q", merged.Evidence)
	}
	if kept[1].ID == kept[2].ID || kept[1].ID == "garbage" {
		t.Errorf("ideas IDs = %q, %q; want two Go-assigned IDs",
			kept[1].ID, kept[2].ID)
	}

	none, _, dropReasons := finalize(
		dreamsDir, nil, episodeProposal("lonely", "dreams/episodes/s1.json"),
	)
	if none == nil || len(none) != 0 || len(dropReasons) != 1 {
		t.Fatalf("all-dropped run = %#v (%v); want empty non-nil",
			none, dropReasons)
	}
}

// TestIdeasProposalID pins the ID ctx dream assigns an ideas proposal:
// its sorted normalized targets, each paired with its current content
// hash, plus its status. The IDs persist in dreams/ledger.md, so a
// change to the formula must fail here.
func TestIdeasProposalID(t *testing.T) {
	dreamsDir := t.TempDir()
	hashes := map[string]string{
		filepath.FromSlash("ideas/caching.md"): dream.Hash(
			[]byte("# Caching\n"),
		),
		filepath.FromSlash("ideas/b.md"): dream.Hash([]byte("b\n")),
	}
	idea := func(
		status cfgDream.ProposalStatus, targets ...string,
	) dream.Proposal {
		return dream.Proposal{
			ID: "model-written", Targets: targets, Status: status,
			Action: cfgDream.ActionArchive, Evidence: "commit abc1234",
			Confidence: cfgDream.ConfidenceHigh,
		}
	}
	id := func(h map[string]string, p dream.Proposal) string {
		kept, _, reasons := finalize(dreamsDir, h, p)
		if len(kept) != 1 {
			t.Fatalf("proposal %+v not kept: %v", p, reasons)
		}
		return kept[0].ID
	}

	pinned := id(hashes, idea(cfgDream.StatusImplemented, "ideas/caching.md"))
	if pinned != "48b689e013dc94f6" {
		t.Fatalf("ideas ID = %q, want 48b689e013dc94f6", pinned)
	}
	noHash := id(nil, idea(cfgDream.StatusImplemented, "ideas/caching.md"))
	if noHash != "733541f8a2bdedb1" {
		t.Fatalf("ideas ID without a hash = %q, want 733541f8a2bdedb1", noHash)
	}
	changed := map[string]string{
		filepath.FromSlash("ideas/caching.md"): dream.Hash(
			[]byte("# Caching v2\n"),
		),
	}
	if id(changed, idea(
		cfgDream.StatusImplemented, "ideas/caching.md",
	)) == pinned {
		t.Error("a changed idea must get a new ID")
	}
	if id(hashes, idea(
		cfgDream.StatusDuplicate, "ideas/caching.md",
	)) == pinned {
		t.Error("a different status must get a new ID")
	}
	ab := id(hashes, idea(
		cfgDream.StatusDuplicate, "ideas/caching.md", "ideas/b.md",
	))
	ba := id(hashes, idea(
		cfgDream.StatusDuplicate, `ideas\b.md`, "./ideas/caching.md",
	))
	if ab != ba {
		t.Errorf("target order or spelling changed the ID: %q vs %q", ab, ba)
	}
}
