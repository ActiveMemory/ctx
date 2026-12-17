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
	cfgWarn "github.com/ActiveMemory/ctx/internal/config/warn"
	errDream "github.com/ActiveMemory/ctx/internal/err/dream"
	"github.com/ActiveMemory/ctx/internal/journal/parser"
	logWarn "github.com/ActiveMemory/ctx/internal/log/warn"
)

// ScanAndSyncEpisodes discovers project sessions, filters out the
// dream's own executor sessions, active transcripts within the quiet
// window, and unchanged sessions recorded in prior state,
// deterministically distills actionable sessions into
// gitignored dreams/episodes/<session-id>.json digests, and collects a
// bounded newest-first list of historical digests for clustering.
//
// ActionableDelta, CleanStates, and ProcessedStates preserve
// deterministic candidate ordering (most recent modification time
// first, tie-breaking by project-relative POSIX path ascending).
// LookbackPaths excludes every path in ActionableDelta and is sorted
// newest-first up to lookback entries. A transcript that cannot be
// stat'ed is skipped with a stderr warning and left out of every
// returned state, so it is retried next pass instead of aborting it.
// History a forked or continued session copied from an earlier one is
// digested with the earlier session only. A changed session that no
// longer carries friction loses its earlier digest, so lookback never
// clusters evidence its transcript dropped; a removal that fails is
// warned and left out of the returned states, so it is retried.
//
// Parameters:
//   - projectRoot: absolute path to the project root
//   - dreamsDir: absolute path to the dreams/ notebook directory
//   - journalDir: optional .context/journal/ directory for enrichment,
//     read once per pass and only when there are candidates
//   - prior: previously saved SourceState records from dreams/state.json
//   - quiet: minimum quiet duration before a modified session is scanned
//   - maxFiles: maximum delta sessions processed per pass (<=0 uncapped)
//   - lookback: maximum historical digests returned (<=0 returns none)
//   - finder: session discovery hook; nil uses the indexed default
//     finder, which skips unchanged transcripts that held no session
//     of this project (dreams/sessions-index.json)
//
// Returns:
//   - EpisodeSyncResult: delta paths, historical lookback paths, and
//     clean/processed SourceState records
//   - error: non-nil on discovery, guard refusal, or I/O failure, and
//     before any transcript is read when the home directory that
//     redaction replaces with ~ cannot be resolved
func ScanAndSyncEpisodes(
	projectRoot, dreamsDir, journalDir string,
	prior []SourceState,
	quiet time.Duration,
	maxFiles, lookback int,
	finder SessionFinder,
) (EpisodeSyncResult, error) {
	homeDir, homeErr := os.UserHomeDir()
	if homeErr != nil {
		return EpisodeSyncResult{}, errDream.ResolveHome(homeErr)
	}
	if finder == nil {
		finder = indexedSessionFinder(
			dreamsDir, parser.FindSessionsForCWDFiltered,
		)
	}
	sessions, findErr := finder(projectRoot)
	if findErr != nil {
		return EpisodeSyncResult{}, errDream.ScanEpisodes(
			projectRoot, findErr,
		)
	}
	sessions = dropCopiedHistory(sessions)

	now := time.Now().UTC()
	episodesDir := filepath.Join(dreamsDir, cfgDream.DirEpisodes)
	candidates := collectEpisodeCandidates(
		sessions, episodesDir, prior, quiet, maxFiles, now,
	)

	opts := EpisodeOpts{ProjectRoot: projectRoot, HomeDir: homeDir}
	if len(candidates) > 0 {
		opts.Journal = scanJournal(journalDir)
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
			rmErr := os.Remove(cand.absTarget)
			if rmErr != nil && !pathMissing(rmErr) {
				logWarn.Warn(cfgWarn.DreamRemoveDigest, cand.absTarget, rmErr)
				continue
			}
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
