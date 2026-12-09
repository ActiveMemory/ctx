//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package parser

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/ActiveMemory/ctx/internal/agy"
	cfgAgy "github.com/ActiveMemory/ctx/internal/config/agy"
	cfgHttp "github.com/ActiveMemory/ctx/internal/config/http"
	cfgWarn "github.com/ActiveMemory/ctx/internal/config/warn"
	"github.com/ActiveMemory/ctx/internal/io"
	logWarn "github.com/ActiveMemory/ctx/internal/log/warn"
)

// AgySessionDirs returns the directory where Antigravity sessions are
// stored: `$AGY_HOME/antigravity-cli/brain`, or
// `~/.gemini/antigravity-cli/brain` when the variable is unset.
// Transcripts nest as `<id>/.system_generated/logs/transcript.jsonl`
// beneath it; [AgyTranscripts] lists them.
//
// Returns:
//   - []string: the sessions directory, or nil when it does not exist
func AgySessionDirs() []string {
	agyHome := agy.Home()
	if agyHome == "" {
		return nil
	}

	dir := filepath.Join(
		agyHome, cfgAgy.DirAntigravityCLI, cfgAgy.DirBrain,
	)
	info, statErr := io.SafeStat(dir)
	if statErr != nil || !info.IsDir() {
		return nil
	}

	return []string{dir}
}

// AgyTranscripts returns the canonical transcript of every Antigravity
// conversation under [AgySessionDirs]:
// `<id>/.system_generated/logs/transcript.jsonl`, one per conversation
// directory. Subagent conversations (see agySubagents) are skipped, as
// Claude Code's subagent transcripts are. The rest of the brain tree
// (Markdown artifacts, transcript copies) is never listed. A brain
// directory that cannot be read is logged and skipped.
//
// Returns:
//   - []string: transcript paths, or nil when there are none
func AgyTranscripts() []string {
	var paths []string
	for _, brain := range AgySessionDirs() {
		entries, readErr := os.ReadDir(brain)
		if readErr != nil {
			logWarn.Warn(cfgWarn.JournalScanDir, brain, readErr)
			continue
		}
		subagents := agySubagents(brain, entries)
		for _, entry := range entries {
			if subagents[entry.Name()] {
				continue
			}
			path := filepath.Join(
				brain, entry.Name(), cfgAgy.DirSystemGenerated,
				cfgAgy.DirLogs, cfgAgy.FileTranscriptJSONL,
			)
			info, statErr := io.SafeStat(path)
			if statErr == nil && !info.IsDir() {
				paths = append(paths, path)
			}
		}
	}
	return paths
}

// WorkspacePath normalizes an Antigravity workspace path or file URI.
//
// Parameters:
//   - raw: raw workspace string
//
// Returns:
//   - string: normalized local filesystem path
func WorkspacePath(raw string) string {
	if strings.HasPrefix(raw, cfgHttp.PrefixFile) {
		return fileURIToPath(raw)
	}
	return filepath.Clean(raw)
}
