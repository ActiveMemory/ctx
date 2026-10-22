//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package entry

import (
	"strings"

	"github.com/ActiveMemory/ctx/internal/config/token"
)

// FindInsertionPoint finds where to insert ctx content in an existing file.
//
// Parameters:
//   - content: Existing file content
//
// Returns:
//   - int: Byte offset to insert at, at most len(content)
func FindInsertionPoint(content string) int {
	// SplitAfter keeps each line's newline, so the summed lengths
	// are exact offsets, also when the last line has none.
	lines := strings.SplitAfter(content, token.NewlineLF)
	pos := 0
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			pos += len(line)
			continue
		}
		if strings.HasPrefix(trimmed, token.PrefixHeading) {
			level := 0
			for _, ch := range trimmed {
				if ch == rune(token.PrefixHeading[0]) {
					level++
				} else {
					break
				}
			}
			if level == 1 {
				pos += len(line)
				for j := i + 1; j < len(lines); j++ {
					if strings.TrimSpace(lines[j]) == "" {
						pos += len(lines[j])
					} else {
						break
					}
				}
				return pos
			}
			return 0
		}
		return 0
	}
	return 0
}
