//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package source

import (
	"strings"
	"unicode/utf8"

	"github.com/ActiveMemory/ctx/internal/entity"
	"github.com/ActiveMemory/ctx/internal/i18n"
	"github.com/ActiveMemory/ctx/internal/journal/parser"
)

// matchSessions returns the sessions a --show query selects: those whose
// ID starts with the query, whose [parser.ShortID] matches it exactly,
// or whose slug contains it, case-folded. An exact ID match wins
// outright, so a printed full ID always resolves even when it is a
// prefix of another session's ID.
//
// Parameters:
//   - sessions: Candidate sessions
//   - query: Session ID, ID prefix, or slug fragment
//
// Returns:
//   - []*entity.Session: Matching sessions; exactly one on an exact ID match
func matchSessions(
	sessions []*entity.Session, query string,
) []*entity.Session {
	q := i18n.Fold(query)
	var matches []*entity.Session
	for _, s := range sessions {
		id := i18n.Fold(s.ID)
		if id == q {
			return []*entity.Session{s}
		}
		if strings.HasPrefix(id, q) ||
			i18n.Fold(parser.ShortID(s)) == q ||
			strings.Contains(i18n.Fold(s.Slug), q) {
			matches = append(matches, s)
		}
	}
	return matches
}

// indexFold returns the byte offsets of the first case-insensitive
// occurrence of q in h, comparing each window of h that holds as many
// runes as q with strings.EqualFold (Unicode simple case folding).
//
// Parameters:
//   - h: Text to search
//   - q: Literal text to find
//
// Returns:
//   - []int: Byte offsets [start, end) of the match in h; nil if absent
func indexFold(h, q string) []int {
	n := utf8.RuneCountInString(q)
	for i := range h {
		j := i
		for k := 0; k < n && j < len(h); k++ {
			_, w := utf8.DecodeRuneInString(h[j:])
			j += w
		}
		if strings.EqualFold(h[i:j], q) {
			return []int{i, j}
		}
	}
	return nil
}
