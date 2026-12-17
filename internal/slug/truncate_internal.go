//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package slug

import (
	"strings"
	"unicode/utf8"

	"github.com/ActiveMemory/ctx/internal/config/token"
)

// truncateRunes caps s to at most maxLen runes, cutting at the last
// hyphen within the prefix when one leaves a non-empty string and
// trimming trailing hyphens unless that would empty the result.
//
// Parameters:
//   - s: sanitized fallback slug string
//   - maxLen: maximum number of runes to keep (non-positive returns s)
//
// Returns:
//   - string: s truncated to at most maxLen runes
func truncateRunes(s string, maxLen int) string {
	if maxLen <= 0 || utf8.RuneCountInString(s) <= maxLen {
		return s
	}
	truncated := string([]rune(s)[:maxLen])
	if idx := strings.LastIndex(truncated, token.Dash); idx > 0 {
		if candidate := strings.TrimRight(
			truncated[:idx], token.Dash,
		); candidate != "" {
			return candidate
		}
	}
	if trimmed := strings.TrimRight(truncated, token.Dash); trimmed != "" {
		return trimmed
	}
	return truncated
}
