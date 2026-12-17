//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package parser

import (
	"encoding/json"
	"path/filepath"
	"strings"

	cfgCodex "github.com/ActiveMemory/ctx/internal/config/codex"
	"github.com/ActiveMemory/ctx/internal/config/file"
	cfgParser "github.com/ActiveMemory/ctx/internal/config/parser"
	cfgWarn "github.com/ActiveMemory/ctx/internal/config/warn"
	logWarn "github.com/ActiveMemory/ctx/internal/log/warn"
)

// IsSubagentTranscript reports whether path is a Codex sub-agent rollout
// transcript (its first session_meta carries an object source with a
// subagent key), matching the skip rule applied by [Codex.ParseFile].
//
// The file is opened at most once. Files whose basename starts with
// [cfgCodex.RolloutPrefix] inspect up to [cfgParser.LinesToPeek]
// non-empty lines so leading malformed or bookkeeping lines cannot hide
// session_meta; all other JSONL files inspect only the first non-empty
// line. Non-JSONL or unreadable files return false.
//
// Parameters:
//   - path: path to the candidate transcript file
//
// Returns:
//   - bool: true when the file is a Codex sub-agent transcript
func IsSubagentTranscript(path string) bool {
	if !strings.HasSuffix(path, file.ExtJSONL) {
		return false
	}

	f, scanner, openErr := openScanner(path, cfgParser.BufMaxSizeSchema)
	if openErr != nil {
		return false
	}
	defer func() {
		if closeErr := f.Close(); closeErr != nil {
			logWarn.Warn(cfgWarn.Close, path, closeErr)
		}
	}()

	limit := 1
	if strings.HasPrefix(filepath.Base(path), cfgCodex.RolloutPrefix) {
		limit = cfgParser.LinesToPeek
	}

	seen := 0
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		seen++

		var raw codexRawLine
		if json.Unmarshal(line, &raw) == nil &&
			raw.Type == cfgCodex.LineTypeSessionMeta {
			var meta codexRawSessionMeta
			if json.Unmarshal(raw.Payload, &meta) == nil {
				if isCodexSubagentSource(meta.Source) {
					return true
				}
				if codexSessionID(meta) != "" {
					return false
				}
			}
		}

		if seen >= limit {
			break
		}
	}

	return false
}
