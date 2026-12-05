//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package dream

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	journalParse "github.com/ActiveMemory/ctx/internal/cli/journal/core/parse"
	cfgDir "github.com/ActiveMemory/ctx/internal/config/dir"
	cfgDream "github.com/ActiveMemory/ctx/internal/config/dream"
	cfgFs "github.com/ActiveMemory/ctx/internal/config/fs"
	cfgToken "github.com/ActiveMemory/ctx/internal/config/token"
	cfgWarn "github.com/ActiveMemory/ctx/internal/config/warn"
	"github.com/ActiveMemory/ctx/internal/entity"
	errDream "github.com/ActiveMemory/ctx/internal/err/dream"
	"github.com/ActiveMemory/ctx/internal/i18n"
	ctxIo "github.com/ActiveMemory/ctx/internal/io"
	logWarn "github.com/ActiveMemory/ctx/internal/log/warn"
	"github.com/ActiveMemory/ctx/internal/sanitize"
)

// executorSession reports whether sess is a dream executor run: a
// typed user turn, once system reminders are stripped, starts with the
// executor prompt lead-in. Every typed user turn is checked because
// harnesses may inject context turns ahead of the prompt; injected
// records (skill bodies, compaction summaries, notifications) never
// mark a run, even when they quote the prompt.
//
// Parameters:
//   - sess: parsed session to inspect
//
// Returns:
//   - bool: true when sess carries the executor prompt
func executorSession(sess *entity.Session) bool {
	for _, msg := range sess.Messages {
		text, ok := typedUserText(msg)
		if ok && strings.HasPrefix(text, cfgDream.ExecutorPromptPrefix) {
			return true
		}
	}
	return false
}

// scanJournal reads the journal entries once per pass for frontmatter
// enrichment. An empty journalDir or a missing directory yields no
// entries; any other read failure is warned about and skipped so the
// optional enrichment never aborts the pass.
//
// Parameters:
//   - journalDir: optional .context/journal/ directory
//
// Returns:
//   - []entity.JournalEntry: parsed journal entries, or nil
func scanJournal(journalDir string) []entity.JournalEntry {
	if strings.TrimSpace(journalDir) == "" {
		return nil
	}
	entries, readErr := journalParse.ScanJournalEntries(journalDir)
	if readErr != nil {
		if !pathMissing(readErr) {
			logWarn.Warn(cfgWarn.JournalScanDir, journalDir, readErr)
		}
		return nil
	}
	return entries
}

// sanitizeEpisodeID converts a raw session identifier into a path-safe
// filename stem for dreams/episodes/<id>.json. Unsafe characters and
// traversal segments are removed; empty, ".", or ".." results return "".
//
// Parameters:
//   - raw: raw session identifier from the parsed transcript
//
// Returns:
//   - string: path-safe identifier stem, or "" when unusable
func sanitizeEpisodeID(raw string) string {
	cleaned := sanitize.SessionID(strings.TrimSpace(raw))
	cleaned = strings.ReplaceAll(cleaned, cfgToken.ParentDir, "")
	if cleaned == "" ||
		cleaned == cfgToken.Dot ||
		cleaned == cfgToken.ParentDir {
		return ""
	}
	return cleaned
}

// episodeRelKey builds the canonical project-relative POSIX key
// dreams/episodes/<baseName> used in dreams/state.json,
// ActionableDelta, and LookbackPaths.
//
// Parameters:
//   - baseName: episode JSON file base name (for example, s1.json)
//
// Returns:
//   - string: POSIX relative path dreams/episodes/<baseName>
func episodeRelKey(baseName string) string {
	return strings.Join(
		[]string{cfgDir.Dreams, cfgDream.DirEpisodes, baseName},
		cfgToken.Slash,
	)
}

// sessionFingerprint resolves a session's modification timestamp and
// content fingerprint while enforcing the quiet-window live-session
// skip. When SourceFile is set, it stats the file on disk: a vanished
// file is skipped silently and any other stat failure is skipped with
// a warning, so one unreadable transcript never aborts the pass and is
// retried next pass. Otherwise it uses EndTime/StartTime and the
// in-memory message count.
//
// Parameters:
//   - sess: parsed conversation session
//   - quiet: minimum quiet duration before a modified session is scanned
//   - now: reference UTC timestamp for quiet-window evaluation
//
// Returns:
//   - string: SHA-256 fingerprint for prior-state comparison
//   - time.Time: resolved modification timestamp
//   - bool: true when the session must be skipped for this pass
func sessionFingerprint(
	sess *entity.Session, quiet time.Duration, now time.Time,
) (string, time.Time, bool) {
	if sess.SourceFile != "" {
		info, statErr := os.Stat(sess.SourceFile)
		if statErr != nil {
			if !pathMissing(statErr) {
				logWarn.Warn(cfgWarn.DreamSkipSession, sess.ID, statErr)
			}
			return "", time.Time{}, true
		}
		modTime := info.ModTime()
		if quiet > 0 && now.Sub(modTime) < quiet {
			return "", time.Time{}, true
		}
		raw := strings.Join([]string{
			sess.SourceFile,
			strconv.FormatInt(info.Size(), 10),
			strconv.FormatInt(modTime.UnixNano(), 10),
		}, cfgToken.Colon)
		return Hash([]byte(raw)), modTime, false
	}

	modTime := sess.EndTime
	if modTime.IsZero() {
		modTime = sess.StartTime
	}
	if quiet > 0 && !modTime.IsZero() && now.Sub(modTime) < quiet {
		return "", time.Time{}, true
	}
	raw := strings.Join([]string{
		sess.ID,
		strconv.Itoa(len(sess.Messages)),
		strconv.FormatInt(modTime.UnixNano(), 10),
	}, cfgToken.Colon)
	return Hash([]byte(raw)), modTime, false
}

// collectEpisodeCandidates drops the dream's own executor sessions,
// filters sessions by valid ID, quiet window, and fingerprint delta
// against prior state, deduplicates by relative key, sorts
// deterministically (newest modTime first, relKey ascending
// tie-break), and caps the slice at maxFiles when positive.
//
// Parameters:
//   - sessions: discovered project sessions
//   - episodesDir: absolute path to dreams/episodes/
//   - prior: previously saved SourceState records
//   - quiet: minimum quiet duration for active-session skipping
//   - maxFiles: maximum candidates returned (<=0 uncapped)
//   - now: reference UTC timestamp for quiet-window evaluation
//
// Returns:
//   - []episodeCandidate: deterministic bounded delta candidate slice
func collectEpisodeCandidates(
	sessions []*entity.Session,
	episodesDir string,
	prior []SourceState,
	quiet time.Duration,
	maxFiles int,
	now time.Time,
) []episodeCandidate {
	priorByKey := make(map[string]string, len(prior))
	for _, s := range prior {
		priorByKey[s.Path] = s.Hash
	}

	byKey := make(map[string]episodeCandidate, len(sessions))
	for _, sess := range sessions {
		if sess == nil || executorSession(sess) {
			continue
		}
		safeID := sanitizeEpisodeID(sess.ID)
		if safeID == "" {
			continue
		}
		fp, modTime, skip := sessionFingerprint(sess, quiet, now)
		if skip {
			continue
		}
		baseName := safeID + cfgDream.ExtJSON
		relKey := episodeRelKey(baseName)
		if saved, seen := priorByKey[relKey]; seen && saved == fp {
			continue
		}
		if prev, dup := byKey[relKey]; dup && !modTime.After(prev.modTime) {
			continue
		}
		byKey[relKey] = episodeCandidate{
			sess:        sess,
			relKey:      relKey,
			absTarget:   filepath.Join(episodesDir, baseName),
			modTime:     modTime,
			fingerprint: fp,
		}
	}

	candidates := make([]episodeCandidate, 0, len(byKey))
	for _, cand := range byKey {
		candidates = append(candidates, cand)
	}
	sort.Slice(candidates, func(i, j int) bool {
		if !candidates[i].modTime.Equal(candidates[j].modTime) {
			return candidates[i].modTime.After(candidates[j].modTime)
		}
		return candidates[i].relKey < candidates[j].relKey
	})
	if maxFiles > 0 && len(candidates) > maxFiles {
		candidates = candidates[:maxFiles]
	}
	return candidates
}

// writeEpisodeDigest verifies both structural dream guards for
// absTarget before creating episodesDir and atomically writing digest
// as indented JSON with owner-only permissions (0600).
//
// Parameters:
//   - projectRoot: absolute path to the project root
//   - episodesDir: absolute path to dreams/episodes/
//   - absTarget: absolute path to the target digest JSON file
//   - digest: populated EpisodeDigest to persist
//
// Returns:
//   - error: guard refusal, directory creation, JSON marshal, or atomic
//     write failure
func writeEpisodeDigest(
	projectRoot, episodesDir, absTarget string, digest EpisodeDigest,
) error {
	if guardErr := guard(
		projectRoot, absTarget, cfgDream.ActionKeep,
	); guardErr != nil {
		return guardErr
	}
	if mkErr := ctxIo.SafeMkdirAll(
		episodesDir, cfgFs.PermRestrictedDir,
	); mkErr != nil {
		return errDream.Mkdir(episodesDir, mkErr)
	}
	data, marshalErr := json.MarshalIndent(
		digest, "", cfgDream.JSONIndent,
	)
	if marshalErr != nil {
		return errDream.WriteEpisode(absTarget, marshalErr)
	}
	data = append(data, cfgToken.NewlineLF...)
	if writeErr := ctxIo.SafeWriteFileAtomic(
		absTarget, data, cfgFs.PermSecret,
	); writeErr != nil {
		return errDream.WriteEpisode(absTarget, writeErr)
	}
	return nil
}

// collectEpisodeLookback lists up to lookback existing episode digest
// JSON files in episodesDir that are not already in deltaSet, ordered
// newest modification time first with POSIX key ascending tie-break.
// A missing episodesDir or non-positive lookback yields an empty slice.
//
// Parameters:
//   - episodesDir: absolute path to dreams/episodes/
//   - deltaSet: set of project-relative POSIX keys already in delta
//   - lookback: maximum number of historical paths to return
//
// Returns:
//   - []string: newest-first historical episode keys capped at lookback
//   - error: non-nil on directory read or entry stat failures other than
//     not-exist
func collectEpisodeLookback(
	episodesDir string, deltaSet map[string]bool, lookback int,
) ([]string, error) {
	if lookback <= 0 {
		return nil, nil
	}
	entries, readErr := os.ReadDir(episodesDir)
	if readErr != nil {
		if pathMissing(readErr) {
			return nil, nil
		}
		return nil, errDream.ScanEpisodes(episodesDir, readErr)
	}

	var historical []episodeHistoryEntry
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasSuffix(i18n.Fold(name), cfgDream.ExtJSON) {
			continue
		}
		relKey := episodeRelKey(name)
		if deltaSet[relKey] {
			continue
		}
		info, infoErr := entry.Info()
		if infoErr != nil {
			if pathMissing(infoErr) {
				continue
			}
			return nil, errDream.ScanEpisodes(
				filepath.Join(episodesDir, name), infoErr,
			)
		}
		historical = append(historical, episodeHistoryEntry{
			relKey:  relKey,
			modTime: info.ModTime(),
		})
	}

	sort.Slice(historical, func(i, j int) bool {
		if !historical[i].modTime.Equal(historical[j].modTime) {
			return historical[i].modTime.After(historical[j].modTime)
		}
		return historical[i].relKey < historical[j].relKey
	})
	if len(historical) > lookback {
		historical = historical[:lookback]
	}

	paths := make([]string, len(historical))
	for i, item := range historical {
		paths[i] = item.relKey
	}
	return paths, nil
}
