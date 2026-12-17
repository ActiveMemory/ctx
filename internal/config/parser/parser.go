//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package parser

// Parser configuration.
const (
	// LinesToPeek is the number of lines to scan when detecting file format.
	LinesToPeek = 50
	// DirSubagents is the directory name for sidechain sessions that share
	// the parent sessionId and would cause duplicates if scanned.
	DirSubagents = "subagents"
	// TabStopWidth is the CommonMark tab stop width used when tabs
	// participate in block-structure indentation.
	TabStopWidth = 4
	// MaxFenceIndent is the maximum leading column indent before a code
	// fence opener or list item marker starts an indented code block.
	MaxFenceIndent = 3
	// MaxListMarkerDigits is the CommonMark limit on digits in an
	// ordered list item marker.
	MaxListMarkerDigits = 9
)

// DefaultSessionPrefixes are the built-in session header prefixes
// recognized by the Markdown parser. Users can extend this list via
// the session_prefixes key in .ctxrc.
var DefaultSessionPrefixes = []string{
	"Session:",
}
