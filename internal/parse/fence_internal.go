//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package parse

import (
	"strings"

	cfgParser "github.com/ActiveMemory/ctx/internal/config/parser"
	"github.com/ActiveMemory/ctx/internal/config/token"
)

const (
	// byteSpace is the ASCII space byte used when measuring indentation.
	byteSpace = ' '

	// byteTab is the ASCII horizontal tab byte used when measuring indentation.
	byteTab = '\t'
)

// measureIndent measures leading ASCII spaces and tabs starting at
// column startCol, expanding each tab to the next 4-column tab stop.
//
// Parameters:
//   - s: Line slice beginning at the indentation to measure
//   - startCol: Zero-based column of s[0] in the full line
//
// Returns:
//   - int: Ending column after all leading spaces and tabs
//   - int: Byte index in s of the first non-space, non-tab byte
func measureIndent(s string, startCol int) (int, int) {
	col := startCol
	i := 0
	for i < len(s) && (s[i] == byteSpace || s[i] == byteTab) {
		if s[i] == byteSpace {
			col++
		} else {
			col += cfgParser.TabStopWidth - (col % cfgParser.TabStopWidth)
		}
		i++
	}
	return col, i
}

// listMarkerLen returns the byte length of a CommonMark list item
// marker at the start of s, or 0 when none is present.
//
// Parameters:
//   - s: Line slice positioned after leading indentation
//
// Returns:
//   - int: Marker length in bytes (1 for bullet, digits+1 for ordered)
func listMarkerLen(s string) int {
	if s == "" {
		return 0
	}
	if s[0] == '-' || s[0] == '*' || s[0] == '+' {
		return 1
	}
	n := 0
	for n < len(s) && n < cfgParser.MaxListMarkerDigits &&
		s[n] >= '0' && s[n] <= '9' {
		n++
	}
	if n > 0 && n < len(s) && (s[n] == '.' || s[n] == ')') {
		return n + 1
	}
	return 0
}

// expandFencePrefix expands structural tabs in line's leading
// indentation and after an optional list item marker to 4-column
// tab stops, leaving the fence body and info string untouched.
//
// Parameters:
//   - line: Markdown line without its line ending
//
// Returns:
//   - string: Line with structural prefix tabs replaced by spaces
func expandFencePrefix(line string) string {
	leadCols, i := measureIndent(line, 0)
	if leadCols > cfgParser.MaxFenceIndent {
		return line
	}
	var sb strings.Builder
	sb.WriteString(strings.Repeat(token.Space, leadCols))
	if mLen := listMarkerLen(line[i:]); mLen > 0 {
		sb.WriteString(line[i : i+mLen])
		i += mLen
		markerEnd := leadCols + mLen
		afterCols, j := measureIndent(line[i:], markerEnd)
		sb.WriteString(strings.Repeat(token.Space, afterCols-markerEnd))
		i += j
	}
	sb.WriteString(line[i:])
	return sb.String()
}

// stripIndentColumns strips cols columns of leading whitespace from
// line, expanding tabs to 4-column tab stops. Any remaining leading
// columns past cols are returned as spaces before the rest of line.
//
// Parameters:
//   - line: Markdown line without its line ending
//   - cols: Required leading column count to strip
//
// Returns:
//   - string: Remainder of line with leftover leading indent as spaces
//   - bool: True when line has at least cols columns of leading indent
func stripIndentColumns(line string, cols int) (string, bool) {
	col, i := measureIndent(line, 0)
	if col < cols {
		return "", false
	}
	return strings.Repeat(token.Space, col-cols) + line[i:], true
}
