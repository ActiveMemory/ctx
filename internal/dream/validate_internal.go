//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package dream

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	cfgDream "github.com/ActiveMemory/ctx/internal/config/dream"
	cfgToken "github.com/ActiveMemory/ctx/internal/config/token"
	errDream "github.com/ActiveMemory/ctx/internal/err/dream"
	"github.com/ActiveMemory/ctx/internal/i18n"
	ctxIo "github.com/ActiveMemory/ctx/internal/io"
)

// canonicalTargets normalizes, sorts, and dedupes proposal targets so
// two spellings of one path count once.
//
// Parameters:
//   - targets: the proposal target paths
//
// Returns:
//   - []string: the distinct normalized targets in sorted order
func canonicalTargets(targets []string) []string {
	out := make([]string, 0, len(targets))
	for _, t := range targets {
		out = append(out, normalizeTarget(t))
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// stableID computes the ID ctx dream assigns to p. A dreams/episodes/
// proposal is identified by its pattern_key alone. An ideas proposal
// is identified by its canonical targets, each paired with its current
// content hash, plus its status, so a changed idea re-surfaces even
// when it is re-triaged to the same disposition.
//
// Parameters:
//   - p: the proposal to identify
//   - ideasHashes: content hash of each current ideas file, keyed by
//     its OS-native path relative to the project root
//
// Returns:
//   - string: 16-character lowercase hex SHA-256 prefix
func stableID(p Proposal, ideasHashes map[string]string) string {
	if targetsEpisode(p.Targets) {
		return ProposalPatternID(p.PatternKey)
	}
	targets := canonicalTargets(p.Targets)
	parts := make([]string, 0, len(targets)+1)
	for _, t := range targets {
		parts = append(
			parts, t+cfgToken.Colon+ideasHashes[filepath.FromSlash(t)],
		)
	}
	parts = append(parts, p.Status)
	full := Hash([]byte(strings.Join(parts, cfgToken.NewlineLF)))
	return full[:cfgDream.ProposalIDHexLen]
}

// checkProposal runs ProposalValid and then requires every episode
// target to name an existing dreams/episodes/<file>.json digest.
//
// Parameters:
//   - dreamsDir: absolute path to the dreams/ notebook directory
//   - p: the proposal to check, with its ID already assigned
//
// Returns:
//   - error: the ProposalValid error, or an InvalidProposal naming the
//     first episode target that is malformed or has no digest
func checkProposal(dreamsDir string, p Proposal) error {
	if validErr := ProposalValid(p); validErr != nil {
		return validErr
	}
	for _, t := range p.Targets {
		if !episodeTarget(t) {
			continue
		}
		file, ok := episodeFile(t)
		if ok {
			_, statErr := os.Stat(
				filepath.Join(dreamsDir, cfgDream.DirEpisodes, file),
			)
			ok = statErr == nil
		}
		if !ok {
			return errDream.InvalidProposal(p.ID, fmt.Sprintf(
				cfgDream.ReasonUnknownValue, cfgDream.FieldTargets, t,
			))
		}
	}
	return nil
}

// mergeProposal folds next into first, two proposals that share an
// ID: targets are unioned, normalized, and sorted; each
// semicolon-separated evidence clause of next that first lacks is
// appended; first's other fields are kept.
//
// Parameters:
//   - first: the first occurrence of the ID
//   - next: a later proposal with the same ID
//
// Returns:
//   - Proposal: the merged proposal
func mergeProposal(first, next Proposal) Proposal {
	first.Targets = canonicalTargets(
		slices.Concat(first.Targets, next.Targets),
	)
	seen := strings.Split(first.Evidence, cfgToken.SemicolonSpace)
	for _, clause := range strings.Split(
		next.Evidence, cfgToken.SemicolonSpace,
	) {
		if !slices.Contains(seen, clause) {
			seen = append(seen, clause)
		}
	}
	first.Evidence = strings.Join(seen, cfgToken.SemicolonSpace)
	return first
}

// sessionThresholdMet reports whether an episode proposal's targets
// cite enough distinct sessions: cfgDream.MinEpisodeSessions digests,
// or a single digest that passes the high-cost pivot exception.
//
// Parameters:
//   - dreamsDir: absolute path to the dreams/ notebook directory
//   - targets: the proposal target paths
//
// Returns:
//   - bool: true when the proposal meets the session threshold
func sessionThresholdMet(dreamsDir string, targets []string) bool {
	sessions := make(map[string]bool, len(targets))
	var last string
	for _, t := range targets {
		if file, ok := episodeFile(t); ok {
			sessions[i18n.Fold(file)] = true
			last = file
		}
	}
	if len(sessions) >= cfgDream.MinEpisodeSessions {
		return true
	}
	return len(sessions) == 1 && pivotException(dreamsDir, last)
}

// pivotException reports whether one session's digest stands on its
// own: the session was not wrapped up, and it either resolved a
// friction chain after cfgDream.PivotMinFailures failed calls or
// edited high-churn files and ran a green verification command.
//
// Parameters:
//   - dreamsDir: absolute path to the dreams/ notebook directory
//   - file: the digest file name under dreams/episodes/
//
// Returns:
//   - bool: true when the digest meets the exception; false when it
//     does not or cannot be read and decoded
func pivotException(dreamsDir, file string) bool {
	data, readErr := ctxIo.SafeReadUserFile(
		filepath.Join(dreamsDir, cfgDream.DirEpisodes, file),
	)
	if readErr != nil {
		return false
	}
	var d EpisodeDigest
	if json.Unmarshal(data, &d) != nil || d.WrappedUp {
		return false
	}
	for _, c := range d.FrictionChains {
		if c.ResolvedBy != "" &&
			len(c.FailedCalls) >= cfgDream.PivotMinFailures {
			return true
		}
	}
	// The digest does not record whether the verification ran after
	// the churn, so any green verification in a session with
	// high-churn files meets the exception.
	return len(d.HighChurnFiles) > 0 && len(d.VerificationCommands) > 0
}
