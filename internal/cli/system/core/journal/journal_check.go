//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package journal

import (
	"os"
	"path/filepath"
	"strings"

	cfgParser "github.com/ActiveMemory/ctx/internal/config/parser"
	"github.com/ActiveMemory/ctx/internal/config/warn"
	internalIo "github.com/ActiveMemory/ctx/internal/io"
	"github.com/ActiveMemory/ctx/internal/journal/parser"
	"github.com/ActiveMemory/ctx/internal/journal/state"
	ctxLog "github.com/ActiveMemory/ctx/internal/log/warn"
)

// NewestMtime returns the most recent mtime (as Unix timestamp) of files
// with the given extension in the directory. Returns 0 if none is found.
//
// Parameters:
//   - dir: absolute path to the directory to scan
//   - ext: file extension to match (e.g., file.ExtMarkdown)
//
// Returns:
//   - int64: Unix timestamp of the newest matching file, or 0
func NewestMtime(dir, ext string) int64 {
	entries, readErr := os.ReadDir(dir)
	if readErr != nil {
		return 0
	}

	var latest int64
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ext) {
			continue
		}
		info, infoErr := entry.Info()
		if infoErr != nil {
			continue
		}
		mtime := info.ModTime().Unix()
		if mtime > latest {
			latest = mtime
		}
	}
	return latest
}

// CountNewerFiles recursively counts files with the given extension that
// are newer than the reference timestamp. It resolves a symlinked root
// before walking, and like the journal parser it skips subagents/
// directories and Codex sub-agent rollout transcripts: their transcripts
// are never imported, so counting them would report sessions import
// cannot add.
//
// Parameters:
//   - dir: absolute path to the root directory to walk
//   - ext: file extension to match (e.g. ".jsonl")
//   - refTime: Unix timestamp threshold; only files newer than this are counted
//
// Returns:
//   - int: number of matching files newer than refTime
func CountNewerFiles(dir, ext string, refTime int64) int {
	resolved, evalErr := filepath.EvalSymlinks(dir)
	if evalErr != nil {
		return 0
	}
	dir = resolved

	count := 0
	if walkErr := filepath.WalkDir(dir,
		func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return nil // unreadable root or directory: skip it
			}
			if d.IsDir() {
				if d.Name() == cfgParser.DirSubagents {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(d.Name(), ext) {
				return nil
			}
			// Not d.Info(): on Windows the directory entry keeps a stale
			// mtime while a writer still holds the file open.
			info, lstatErr := os.Lstat(path)
			if lstatErr != nil {
				return nil
			}
			if info.ModTime().Unix() > refTime &&
				!parser.IsSubagentTranscript(path) {
				count++
			}
			return nil
		}); walkErr != nil {
		ctxLog.Warn(warn.Walk, dir, walkErr)
	}
	return count
}

// CountNewerAgyTranscripts counts the Antigravity conversations whose
// canonical transcript ([parser.AgyTranscripts]) is newer than the
// reference timestamp. One file per conversation is stat'd; the rest
// of the brain tree is never walked.
//
// Parameters:
//   - refTime: Unix timestamp threshold; only transcripts newer than
//     this are counted
//
// Returns:
//   - int: number of conversations with a newer transcript
func CountNewerAgyTranscripts(refTime int64) int {
	count := 0
	for _, path := range parser.AgyTranscripts() {
		info, statErr := internalIo.SafeStat(path)
		if statErr == nil && info.ModTime().Unix() > refTime {
			count++
		}
	}
	return count
}

// CountUnenriched counts journal .md files that lack an enriched date
// in the journal state file.
//
// Parameters:
//   - dir: the absolute path to the journal directory
//
// Returns:
//   - int: number of unenriched journal entries
func CountUnenriched(dir string) int {
	jState, loadErr := state.Load(dir)
	if loadErr != nil {
		return 0
	}
	return jState.CountUnenriched(dir)
}
