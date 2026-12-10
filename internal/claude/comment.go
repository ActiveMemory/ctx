//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package claude

import (
	"strings"

	"github.com/ActiveMemory/ctx/internal/config/marker"
	"github.com/ActiveMemory/ctx/internal/config/token"
)

// uncommented removes the HTML comments that open on a line.
//
// Parameters:
//   - line: One line, outside a comment at its start
//
// Returns:
//   - string: The line without its comments, a space in place of
//     each closed one
//   - bool: True when the last comment is still open at the end of
//     the line
func uncommented(line string) (string, bool) {
	var prose strings.Builder
	for {
		before, after, opened := strings.Cut(line, marker.CommentOpen)
		prose.WriteString(before)
		if !opened {
			return prose.String(), false
		}
		_, rest, closed := strings.Cut(after, marker.CommentClose)
		if !closed {
			return prose.String(), true
		}
		prose.WriteString(token.Space)
		line = rest
	}
}
