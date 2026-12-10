//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package claude

import (
	"path"
	"strings"

	cfgClaude "github.com/ActiveMemory/ctx/internal/config/claude"
	"github.com/ActiveMemory/ctx/internal/config/marker"
	"github.com/ActiveMemory/ctx/internal/config/regex"
	"github.com/ActiveMemory/ctx/internal/config/token"
)

// AgentsMarked reports whether AGENTS.md content holds the ctx
// block, that is both ctx:agents markers.
//
// Parameters:
//   - content: AGENTS.md content
//
// Returns:
//   - bool: True when both markers are present
func AgentsMarked(content string) bool {
	return strings.Contains(content, marker.AgentsStart) &&
		strings.Contains(content, marker.AgentsEnd)
}

// Imports reports whether CLAUDE.md content imports target the way
// Claude Code reads imports: a word that is "@" and the path
// ("@AGENTS.md" or "@./AGENTS.md"), anywhere in the text, but not
// inside a fenced code block, a code span or an HTML comment, whatever
// the line ending. Claude Code strips block-level HTML comments
// before the content reaches the model and documents no import
// inside a comment, so a commented-out import does not count, inline
// or across lines.
//
// Parameters:
//   - content: CLAUDE.md content
//   - target: Imported file name, as in "AGENTS.md"
//
// Returns:
//   - bool: True when content imports target
func Imports(content, target string) bool {
	inFence, inComment := false, false
	for _, line := range strings.Split(content, token.NewlineLF) {
		if inComment {
			_, rest, closed := strings.Cut(line, marker.CommentClose)
			if !closed {
				continue
			}
			line, inComment = rest, false
		} else if regex.CodeFenceLine.MatchString(line) {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		var prose string
		prose, inComment = uncommented(
			regex.CodeSpan.ReplaceAllString(line, ""),
		)
		for _, word := range strings.Fields(prose) {
			rest, found := strings.CutPrefix(word, cfgClaude.ImportPrefix)
			if found && path.Clean(rest) == target {
				return true
			}
		}
	}
	return false
}
