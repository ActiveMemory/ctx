//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package dream

import (
	"time"

	cfgDream "github.com/ActiveMemory/ctx/internal/config/dream"
	cfgWarn "github.com/ActiveMemory/ctx/internal/config/warn"
	ctxIo "github.com/ActiveMemory/ctx/internal/io"
	logWarn "github.com/ActiveMemory/ctx/internal/log/warn"
)

// runDirName reports whether name parses as a per-run timestamp
// directory under the RunTimeLayout, so notebook artifacts like the
// state file, ledger, lock, failmark, and the episodes/, failed/ and
// staging/ directories are not mistaken for runs.
//
// Parameters:
//   - name: a directory base name under dreams/
//
// Returns:
//   - bool: true when name parses under cfgDream.RunTimeLayout
func runDirName(name string) bool {
	_, parseErr := time.Parse(cfgDream.RunTimeLayout, name)
	return parseErr == nil
}

// liveProposals returns the proposals review and dispose may act on,
// read from every run directory under dreamsDir, oldest first. A run
// whose proposals cannot be read, and a proposal that fails
// validation, is skipped with a warning. When an ID appears in several
// runs, the newest copy replaces the earlier one in place. A proposal
// is then dropped when a newer run proposes on one of its ideas
// targets or on its episode pattern_key, and when one of its targets
// is gone. The ledger is not consulted.
//
// Parameters:
//   - projectRoot: absolute path to the project root
//   - dreamsDir: absolute path to the dreams/ notebook directory
//
// Returns:
//   - []Proposal: the live proposals in first-seen order (empty slice
//     when none)
//   - error: non-nil when dreamsDir cannot be listed
func liveProposals(projectRoot, dreamsDir string) ([]Proposal, error) {
	dirs, dirsErr := RunDirs(dreamsDir)
	if dirsErr != nil {
		return nil, dirsErr
	}
	var merged []Proposal
	indexByID := make(map[string]int)
	newest := make(map[string]string)
	for _, dir := range dirs {
		proposals, readErr := ReadProposals(dir)
		if readErr != nil {
			logWarn.Warn(cfgWarn.DreamSkipRun, dir, readErr)
			continue
		}
		for _, p := range proposals {
			if validErr := ProposalValid(p); validErr != nil {
				logWarn.Warn(cfgWarn.DreamSkipProposal, p.ID, dir, validErr)
				continue
			}
			for _, k := range supersedeKeys(p) {
				newest[k] = p.Run
			}
			if idx, seen := indexByID[p.ID]; seen {
				merged[idx] = p
				continue
			}
			indexByID[p.ID] = len(merged)
			merged = append(merged, p)
		}
	}
	live := []Proposal{}
	for _, p := range merged {
		if !superseded(p, newest) && !targetGone(projectRoot, p) {
			live = append(live, p)
		}
	}
	return live, nil
}

// supersedeKeys returns what a newer run's proposal must share with p
// to supersede it: the pattern ID of an episode proposal (its folded
// pattern_key), or each normalized target of an ideas proposal.
//
// Parameters:
//   - p: a valid proposal
//
// Returns:
//   - []string: the keys of p
func supersedeKeys(p Proposal) []string {
	if targetsEpisode(p.Targets) {
		return []string{ProposalPatternID(p.PatternKey)}
	}
	keys := make([]string, len(p.Targets))
	for i, t := range p.Targets {
		keys[i] = normalizeTarget(t)
	}
	return keys
}

// superseded reports whether a run newer than p's run proposes on one
// of p's keys. Run names sort chronologically.
//
// Parameters:
//   - p: a proposal read from a run directory (Run set)
//   - newest: the newest run name per key
//
// Returns:
//   - bool: true when a newer run holds one of p's keys
func superseded(p Proposal, newest map[string]string) bool {
	for _, k := range supersedeKeys(p) {
		if newest[k] > p.Run {
			return true
		}
	}
	return false
}

// targetGone reports whether one of p's targets no longer exists. An
// episode digest still counts while p's run holds its frozen copy,
// so a proposal outlives the digest it cites until its run is pruned.
//
// Parameters:
//   - projectRoot: absolute path to the project root
//   - p: a proposal read from a run directory (Run set)
//
// Returns:
//   - bool: true when a target and any frozen copy of it are missing
func targetGone(projectRoot string, p Proposal) bool {
	for _, t := range p.Targets {
		if present(projectRoot, t) {
			continue
		}
		file, ok := episodeFile(t)
		if !ok || !present(projectRoot, snapshotPath(p.Run, file)) {
			return true
		}
	}
	return false
}

// present reports whether target exists. Only a not-exist error
// counts as absent; any other stat failure leaves the target to the
// write guards.
//
// Parameters:
//   - projectRoot: absolute path to the project root
//   - target: a path relative to the root, or absolute
//
// Returns:
//   - bool: false only when the target does not exist
func present(projectRoot, target string) bool {
	_, statErr := ctxIo.SafeStat(targetPath(projectRoot, target))
	return !pathMissing(statErr)
}
