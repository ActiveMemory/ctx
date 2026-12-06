//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package dream

import (
	"os"
	"path/filepath"
	"time"

	cfgDream "github.com/ActiveMemory/ctx/internal/config/dream"
	errDream "github.com/ActiveMemory/ctx/internal/err/dream"
)

// ScanAndSyncEpisodes discovers project sessions, filters out active
// transcripts within the quiet window and unchanged sessions recorded
// in prior state, deterministically distills actionable sessions into
// gitignored dreams/episodes/<session-id>.json digests, and collects a
// bounded newest-first list of historical digests for clustering.
//
// ActionableDelta, CleanStates, and ProcessedStates preserve
// deterministic candidate ordering (most recent modification time
// first, tie-breaking by project-relative POSIX path ascending).
// LookbackPaths excludes every path in ActionableDelta and is sorted
// newest-first up to lookback entries.
//
// Parameters:
//   - projectRoot: absolute path to the project root
//   - dreamsDir: absolute path to the dreams/ notebook directory
//   - journalDir: optional .context/journal/ directory for enrichment
//   - prior: previously saved SourceState records from dreams/state.json
//   - quiet: minimum quiet duration before a modified session is scanned
//   - maxFiles: maximum delta sessions processed per pass (<=0 uncapped)
//   - lookback: maximum historical digests returned (<=0 returns none)
//   - finder: session discovery hook; nil defaults to
//     parser.FindSessionsForCWD
//
// Returns:
//   - EpisodeSyncResult: delta paths, historical lookback paths, and
//     clean/processed SourceState records
//   - error: non-nil on discovery, stat, guard refusal, or I/O failure
func ScanAndSyncEpisodes(
	projectRoot, dreamsDir, journalDir string,
	prior []SourceState,
	quiet time.Duration,
	maxFiles, lookback int,
	finder SessionFinder,
) (EpisodeSyncResult, error) {
	if finder == nil {
		finder = defaultSessionFinder
	}
	sessions, findErr := finder(projectRoot)
	if findErr != nil {
		return EpisodeSyncResult{}, errDream.ScanEpisodes(
			projectRoot, findErr,
		)
	}

	now := time.Now().UTC()
	episodesDir := filepath.Join(dreamsDir, cfgDream.DirEpisodes)
	candidates, candErr := collectEpisodeCandidates(
		sessions, episodesDir, prior, quiet, maxFiles, now,
	)
	if candErr != nil {
		return EpisodeSyncResult{}, candErr
	}

	homeDir, _ := os.UserHomeDir()
	opts := EpisodeOpts{
		ProjectRoot: projectRoot,
		HomeDir:     homeDir,
		JournalDir:  journalDir,
	}

	var result EpisodeSyncResult
	deltaSet := make(map[string]bool, len(candidates))
	for _, cand := range candidates {
		digest, hasSignal := BuildEpisodeDigest(cand.sess, opts)
		rec := SourceState{
			Path:         cand.relKey,
			Hash:         cand.fingerprint,
			LastModified: cand.modTime.UTC(),
			LastSurfaced: now,
			Status:       cfgDream.SourceActive,
		}
		if !hasSignal {
			result.CleanStates = append(result.CleanStates, rec)
			continue
		}
		if writeErr := writeEpisodeDigest(
			projectRoot, episodesDir, cand.absTarget, digest,
		); writeErr != nil {
			return EpisodeSyncResult{}, writeErr
		}
		deltaSet[cand.relKey] = true
		result.ActionableDelta = append(
			result.ActionableDelta, cand.relKey,
		)
		result.ProcessedStates = append(result.ProcessedStates, rec)
	}

	lookbackPaths, histErr := collectEpisodeLookback(
		episodesDir, deltaSet, lookback,
	)
	if histErr != nil {
		return EpisodeSyncResult{}, histErr
	}
	result.LookbackPaths = lookbackPaths

	return result, nil
}
