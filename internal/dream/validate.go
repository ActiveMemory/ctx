//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package dream

import (
	"fmt"
	"slices"
	"strings"

	cfgDream "github.com/ActiveMemory/ctx/internal/config/dream"
	errDream "github.com/ActiveMemory/ctx/internal/err/dream"
)

// SourceKnown reports whether s is a recognized dream Source scope.
// Exported so CLI flag and rc validators can reject unknown sources
// before starting a pass.
//
// Parameters:
//   - s: the source scope value to check
//
// Returns:
//   - bool: true when s is one of cfgDream.KnownSources
func SourceKnown(s cfgDream.Source) bool {
	return slices.Contains(cfgDream.KnownSources, s)
}

// SourceStatusKnown reports whether s is a recognized SourceStatus
// lifecycle state. Exported so state-record producers can validate a
// status before persisting it.
//
// Parameters:
//   - s: the source status value to check
//
// Returns:
//   - bool: true when s is one of cfgDream.KnownSourceStatuses
func SourceStatusKnown(s cfgDream.SourceStatus) bool {
	for _, known := range cfgDream.KnownSourceStatuses {
		if s == known {
			return true
		}
	}
	return false
}

// DecisionKnown reports whether d is a recognized review Decision.
// Exported so ledger producers can validate a decision before
// recording it.
//
// Parameters:
//   - d: the decision value to check
//
// Returns:
//   - bool: true when d is one of cfgDream.KnownDecisions
func DecisionKnown(d cfgDream.Decision) bool {
	for _, known := range cfgDream.KnownDecisions {
		if d == known {
			return true
		}
	}
	return false
}

// ProposalValid validates that a proposal carries an ID, known enum
// values, AND the provenance a gated proposal requires: a non-empty
// target and non-empty evidence. Every target must be a direct
// dreams/episodes/<file>.json digest or, once cleaned, under ideas/
// (excluding ideas/done/) relative to the project root, without
// control characters or mixed/traversal backslashes, so a proposal
// cannot aim an action at any other file. For targets under
// dreams/episodes/, it first requires a non-empty pattern_key and
// rejects mechanical ideas-only actions (archive, mark-blog). It is
// the schema gate the review and ledger build on — a missing ID, an
// unrecognized field, a target out of scope, or stripped provenance
// is rejected before the proposal is surfaced or applied.
//
// Parameters:
//   - p: the proposal to validate
//
// Returns:
//   - error: nil when every field is valid and provenance is present;
//     otherwise an err/dream.InvalidProposal or err/dream.EpisodeAction
func ProposalValid(p Proposal) error {
	if strings.TrimSpace(p.ID) == "" {
		return errDream.InvalidProposal(p.ID, fmt.Sprintf(
			cfgDream.ReasonMissing, cfgDream.FieldID,
		))
	}
	if !statusKnown(p.Status) {
		return errDream.InvalidProposal(p.ID, fmt.Sprintf(
			cfgDream.ReasonUnknownValue,
			cfgDream.FieldStatus, p.Status,
		))
	}
	if !actionKnown(p.Action) {
		return errDream.InvalidProposal(p.ID, fmt.Sprintf(
			cfgDream.ReasonUnknownValue,
			cfgDream.FieldAction, p.Action,
		))
	}
	if !confidenceKnown(p.Confidence) {
		return errDream.InvalidProposal(p.ID, fmt.Sprintf(
			cfgDream.ReasonUnknownValue,
			cfgDream.FieldConfidence, p.Confidence,
		))
	}
	if len(p.Targets) == 0 {
		return errDream.InvalidProposal(p.ID, fmt.Sprintf(
			cfgDream.ReasonMissing, cfgDream.FieldTargets,
		))
	}
	if targetsEpisode(p.Targets) {
		if strings.TrimSpace(p.PatternKey) == "" {
			return errDream.InvalidProposal(p.ID, fmt.Sprintf(
				cfgDream.ReasonMissing, cfgDream.FieldPatternKey,
			))
		}
		if episodeDisallowedAction(p.Action) {
			return errDream.EpisodeAction(p.ID, p.Action)
		}
	}
	for _, t := range p.Targets {
		if _, ok := episodeFile(t); !ok && !ideasTarget(t) {
			return errDream.InvalidProposal(p.ID, fmt.Sprintf(
				cfgDream.ReasonUnknownValue, cfgDream.FieldTargets, t,
			))
		}
	}
	if p.Evidence == "" {
		return errDream.InvalidProposal(p.ID, fmt.Sprintf(
			cfgDream.ReasonMissing, cfgDream.FieldEvidence,
		))
	}
	return nil
}

// FinalizeProposals turns the proposals an executor wrote into the set
// ctx dream keeps for review. It assigns every ID (a value the
// executor wrote is replaced): a dreams/episodes/ proposal gets
// ProposalPatternID(pattern_key); an ideas proposal gets a hash of its
// normalized, sorted targets, each paired with its current content
// hash, plus its status. It drops each proposal that fails
// ProposalValid or cites an episode target that is not an existing
// dreams/episodes/<file>.json digest, merges proposals that share an
// ID into the first occurrence (targets unioned, differing evidence
// joined, the first occurrence's other fields kept), then drops each
// episode proposal below the session threshold. The ledger is not
// read: decided IDs are filtered when proposals are read for review.
//
// Parameters:
//   - dreamsDir: absolute path to the dreams/ notebook directory
//   - ideasHashes: content hash of each current ideas file, keyed by
//     its OS-native path relative to the project root
//   - proposals: the proposals the executor wrote, in file order
//   - drop: called once for each dropped proposal with the reason
//
// Returns:
//   - []Proposal: the kept proposals in first-seen order, never nil
func FinalizeProposals(
	dreamsDir string,
	ideasHashes map[string]string,
	proposals []Proposal,
	drop func(Proposal, error),
) []Proposal {
	kept := make([]Proposal, 0, len(proposals))
	index := make(map[string]int, len(proposals))
	for _, p := range proposals {
		p.ID = stableID(p, ideasHashes)
		if checkErr := checkProposal(dreamsDir, p); checkErr != nil {
			drop(p, checkErr)
			continue
		}
		if i, seen := index[p.ID]; seen {
			kept[i] = mergeProposal(kept[i], p)
			continue
		}
		index[p.ID] = len(kept)
		kept = append(kept, p)
	}
	final := kept[:0]
	for _, p := range kept {
		if targetsEpisode(p.Targets) &&
			!sessionThresholdMet(dreamsDir, p.Targets) {
			drop(p, errDream.InvalidProposal(p.ID, fmt.Sprintf(
				cfgDream.ReasonSessionThreshold,
				cfgDream.MinEpisodeSessions,
			)))
			continue
		}
		final = append(final, p)
	}
	return final
}
