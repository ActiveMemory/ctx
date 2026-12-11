//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package pass

import (
	cfgDream "github.com/ActiveMemory/ctx/internal/config/dream"
	engine "github.com/ActiveMemory/ctx/internal/dream"
)

// Opts carries the run-pass parameters resolved from flags and rc.
//
// Fields:
//   - Mode: execution mode (discipline in v1)
//   - Source: source slice to consolidate (ideas, sessions, or all)
//   - Lookback: maximum historical friction-bearing episode digests
//     included as context for cross-session clustering
//   - Max: ceiling on the combined ideas/ and session delta of one
//     pass (ideas/ first, sessions get the remainder)
//   - Budget: step/token budget for the pass (executor turn bound)
//   - Force: bypass the opt-in/cadence trigger gate for a manual run
//   - SessionFinder: optional session scanner override for hermetic
//     tests; nil uses the indexed default finder of
//     engine.ScanAndSyncEpisodes
type Opts struct {
	Mode          string
	Source        cfgDream.Source
	Lookback      int
	Max           int
	Budget        int
	Force         bool
	SessionFinder engine.SessionFinder
}

// sourceSelection bundles the ideas/ and session-episode deltas
// computed for a single dream pass, together with the snapshot maps and
// state records needed to persist progress after validation succeeds.
//
// Fields:
//   - ideasCurrent: scanned ideas/ relative path to SHA-256 hash map
//   - ideasDelta: bounded, sorted ideas/ paths selected for this pass
//   - episodes: episode scan deltas, lookback paths, and state records
type sourceSelection struct {
	ideasCurrent map[string]string
	ideasDelta   []string
	episodes     engine.EpisodeSyncResult
}

// treeState is a snapshot of the git work tree outside the run
// directory, taken before and after the executor runs.
//
// Fields:
//   - head: the commit HEAD points at ("" on an unborn branch)
//   - files: repository-relative path of each changed, staged, or
//     untracked file to its porcelain status code and content hash
type treeState struct {
	head  string
	files map[string]string
}
