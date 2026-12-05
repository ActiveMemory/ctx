//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package dream_test

import (
	"path/filepath"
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
// carrying an unknown status, action, or confidence.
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
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := dream.ProposalValid(tc.p); err == nil {
				t.Fatal("expected validation error, got nil")
			}
		})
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
