//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package parser

import (
	"os"
	"path/filepath"
	"sort"

	"github.com/ActiveMemory/ctx/internal/config/dir"
	cfgWarn "github.com/ActiveMemory/ctx/internal/config/warn"
	"github.com/ActiveMemory/ctx/internal/entity"
	logWarn "github.com/ActiveMemory/ctx/internal/log/warn"
)

// findSessionsWithFilter scans common locations and additional directories
// for session files, applying an optional filter.
//
// It checks ~/.claude/projects/ (Claude Code default), the Copilot,
// Codex, and FreeHand session directories, the canonical Antigravity
// transcripts [AgyTranscripts] lists, and any additional directories
// provided. Results are deduplicated by session ID and sorted by
// start time (newest first). A directory or file that cannot be read
// or parsed is skipped with a stderr warning naming it.
//
// Parameters:
//   - filter: Optional function to filter sessions (nil includes all)
//   - keep: Optional pre-parse file filter (see ScanDirectoryWithErrors).
//     Antigravity transcripts do not pass through it: their project
//     comes from history.jsonl, which can change when they do not.
//   - additionalDirs: Optional additional directories to scan
//
// Returns:
//   - []*entity.Session: Deduplicated, filtered sessions sorted by start time
//   - error: Currently always nil (errors are logged as warnings)
func findSessionsWithFilter(
	filter func(*entity.Session) bool,
	keep func(path string, info os.FileInfo) bool,
	additionalDirs ...string,
) ([]*entity.Session, error) {
	var allSessions []*entity.Session
	scannedDirs := make(map[string]bool)

	// scanOnce scans a directory only if it hasn't been scanned yet.
	scanOnce := func(dirPath string) {
		resolved, symlinkErr := filepath.EvalSymlinks(dirPath)
		if symlinkErr != nil {
			resolved = filepath.Clean(dirPath)
		}
		if scannedDirs[resolved] {
			return
		}
		if info, statErr := os.Stat(resolved); statErr == nil && info.IsDir() {
			scannedDirs[resolved] = true
			sessions, parseErrs, scanErr := ScanDirectoryWithErrors(
				resolved, keep,
			)
			if scanErr != nil {
				logWarn.Warn(cfgWarn.JournalScanDir, resolved, scanErr)
			}
			for _, parseErr := range parseErrs {
				logWarn.Warn(cfgWarn.JournalScanDirFile, parseErr)
			}
			allSessions = append(allSessions, sessions...)
		}
	}

	// Check Claude Code default location
	home, homeErr := os.UserHomeDir()
	if homeErr == nil {
		scanOnce(filepath.Join(home, dir.Claude, dir.Projects))
	}

	// Check Copilot Chat session directories (Code + Code Insiders)
	for _, sessionDir := range CopilotSessionDirs() {
		scanOnce(sessionDir)
	}

	// Check Copilot CLI session directories (~/.copilot/ or $COPILOT_HOME)
	for _, sessionDir := range CopilotCLISessionDirs() {
		scanOnce(sessionDir)
	}

	// Check Codex rollout directory (~/.codex/sessions or $CODEX_HOME)
	for _, sessionDir := range CodexSessionDirs() {
		scanOnce(sessionDir)
	}

	// Parse Antigravity's canonical transcripts ($AGY_HOME or ~/.gemini).
	// The brain tree also holds Markdown artifacts and transcript
	// copies, so it is not walked with every parser.
	agyParser := NewAgy()
	for _, path := range AgyTranscripts() {
		sessions, parseErr := parseStamped(agyParser, path)
		if parseErr != nil {
			logWarn.Warn(cfgWarn.JournalScanFile, path, parseErr)
			continue
		}
		allSessions = append(allSessions, sessions...)
	}

	// Check FreeHand session directory (~/.freehand/sessions or $FREEHAND_HOME)
	for _, sessionDir := range FreeHandSessionDirs() {
		scanOnce(sessionDir)
	}

	// Check .context/sessions/ in the current working directory
	if cwd, cwdErr := os.Getwd(); cwdErr == nil {
		scanOnce(filepath.Join(cwd, dir.Context, dir.Sessions))
	}

	// Check additional directories
	for _, sessionDir := range additionalDirs {
		scanOnce(sessionDir)
	}

	// Apply filter if provided
	var filtered []*entity.Session
	for _, s := range allSessions {
		if filter == nil || filter(s) {
			filtered = append(filtered, s)
		}
	}

	// Deduplicate by session ID, keeping the richest transcript (most
	// messages) for each. One session can span multiple transcript files
	// — a resume copies prior history into a new, larger file — and that
	// largest copy is the authoritative source. Picking it here (rather
	// than first-seen by walk order) means a partial early copy never
	// wins over the complete one, so import cannot truncate a resumed
	// session; switching to a larger copy is treated as growth downstream
	// (plan.Import compares the recorded source path, mtime, and size).
	richest := make(map[string]*entity.Session)
	var order []string
	for _, s := range filtered {
		existing, ok := richest[s.ID]
		if !ok {
			order = append(order, s.ID)
			richest[s.ID] = s
			continue
		}
		if len(s.Messages) > len(existing.Messages) {
			richest[s.ID] = s
		}
	}
	unique := make([]*entity.Session, 0, len(order))
	for _, id := range order {
		unique = append(unique, richest[id])
	}

	// Sort by start time (newest first)
	sort.Slice(unique, func(i, j int) bool {
		return unique[i].StartTime.After(unique[j].StartTime)
	})

	return unique, nil
}

// cwdMatcher builds the session filter of FindSessionsForCWD.
//
// Matching is done in order of preference: the same git remote, the
// same path relative to the home directory, then the exact working
// directory. remote is asked once per distinct directory: sessions
// share few working directories, and each lookup spawns git.
//
// Parameters:
//   - cwd: Working directory to match sessions against
//   - remote: Git remote lookup for a directory ("" when unknown)
//
// Returns:
//   - func(*entity.Session) bool: true when the session belongs to cwd
func cwdMatcher(
	cwd string, remote func(string) string,
) func(*entity.Session) bool {
	remotes := make(map[string]string)
	remoteOf := func(d string) string {
		url, seen := remotes[d]
		if !seen {
			url = remote(d)
			remotes[d] = url
		}
		return url
	}
	currentRemote := remoteOf(cwd)
	currentRelPath := getPathRelativeToHome(cwd)

	return func(s *entity.Session) bool {
		if currentRemote != "" && remoteOf(s.CWD) == currentRemote {
			return true
		}
		if currentRelPath != "" &&
			getPathRelativeToHome(s.CWD) == currentRelPath {
			return true
		}
		return s.CWD == cwd
	}
}
