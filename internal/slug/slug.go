//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package slug

import (
	"strings"
	"unicode/utf8"

	"github.com/ActiveMemory/ctx/internal/config/journal"
	"github.com/ActiveMemory/ctx/internal/config/regex"
	"github.com/ActiveMemory/ctx/internal/config/token"
	"github.com/ActiveMemory/ctx/internal/entity"
	"github.com/ActiveMemory/ctx/internal/i18n"
	"github.com/ActiveMemory/ctx/internal/rc"
)

// Path returns a slug that preserves `/` so vendor-namespaced
// inputs (e.g. `cursor/hooks`) survive normalisation. Lowercases,
// trims whitespace, replaces spaces with hyphens, strips any
// remaining non-allowed runes via [regex.TopicSlug], and trims
// leading / trailing `-` and `/`.
//
// Parameters:
//   - s: free-text input.
//
// Returns:
//   - string: kebab-case slug; lowercase; hyphen / slash
//     separated; no other non-alnum runes.
func Path(s string) string {
	low := i18n.Fold(strings.TrimSpace(s))
	low = strings.ReplaceAll(low, token.Space, token.Dash)
	low = regex.TopicSlug.ReplaceAllString(low, "")
	low = strings.Trim(low, token.Dash+token.Slash)
	return low
}

// FromTitle converts a human-readable title into a URL-friendly slug.
//
// Lowercases the input, replaces non-alphanumeric characters with hyphens,
// collapses consecutive hyphens, trims leading/trailing hyphens, and
// truncates on a word boundary at rc.TitleSlugMaxLen() characters
// (configurable via .ctxrc title_slug_max_len; default 50).
//
// Parameters:
//   - title: Human-readable title string
//
// Returns:
//   - string: Slugified string (may be empty if input
//     is empty or all punctuation)
func FromTitle(title string) string {
	// Strip the "..." truncation suffix from FirstUserMsg if present.
	title = strings.TrimSuffix(title, token.Ellipsis)

	var sb strings.Builder
	prevHyphen := false

	for _, r := range i18n.Fold(title) {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9'):
			sb.WriteRune(r)
			prevHyphen = false
		default:
			// Replace any non-alphanumeric character with a single hyphen.
			if !prevHyphen && sb.Len() > 0 {
				sb.WriteString(token.Dash)
				prevHyphen = true
			}
		}
	}

	slug := strings.TrimRight(sb.String(), token.Dash)

	maxLen := rc.TitleSlugMaxLen()
	if len(slug) <= maxLen {
		return slug
	}

	// Truncate on a word (hyphen) boundary.
	truncated := slug[:maxLen]
	if idx := strings.LastIndex(truncated, token.Dash); idx > 0 {
		truncated = truncated[:idx]
	}
	return truncated
}

// CleanTitle normalises a title for storage in YAML frontmatter.
//
// Replaces newlines, tabs, and consecutive whitespace with single spaces,
// trims the result, and strips the "..." truncation suffix that
// entity.Session.FirstUserMsg may carry.
//
// Parameters:
//   - s: Raw title string
//
// Returns:
//   - string: Cleaned title string
func CleanTitle(s string) string {
	s = strings.TrimSuffix(s, token.Ellipsis)
	s = regex.SystemClaudeTag.ReplaceAllString(s, "")
	var sb strings.Builder
	prevSpace := false
	for _, r := range s {
		if r == rune(token.NewlineLF[0]) ||
			r == rune(token.NewlineCRLF[0]) || r == rune(token.Tab[0]) {
			r = ' '
		}
		if r == ' ' {
			if !prevSpace && sb.Len() > 0 {
				sb.WriteRune(r)
			}
			prevSpace = true
			continue
		}
		sb.WriteRune(r)
		prevSpace = false
	}
	out := strings.TrimSpace(sb.String())

	// Truncate to MaxTitleLen on a word boundary.
	if utf8.RuneCountInString(out) > journal.MaxTitleLen {
		runes := []rune(out)
		truncated := string(runes[:journal.MaxTitleLen])
		if idx := strings.LastIndex(truncated, token.Space); idx > 0 {
			truncated = truncated[:idx]
		}
		out = truncated
	}

	return out
}

// ForTitle returns the best available slug for a session, following a
// fallback hierarchy:
//
//  1. existingTitle: enriched title from previously exported frontmatter
//  2. s.FirstUserMsg: first user message text
//  3. s.Slug: the tool's session slug (Claude Code's random slug, a
//     Copilot custom title, a Markdown session's file name)
//  4. s.ID[:8]: short ID prefix
//
// The chosen source (except s.Slug and s.ID[:8]) is passed through
// FromTitle. s.Slug and s.ID[:8] are kept as is except that every
// character matched by [regex.FilenamePathUnsafe] becomes a hyphen: a
// free-form title or session ID cannot put a path separator or a
// character Windows rejects into the journal filename, and a slug that
// is already safe keeps its name. A sanitized s.Slug fallback longer
// than [rc.TitleSlugMaxLen] runes is truncated to fit (preferring the
// last hyphen boundary) so long titles cannot produce over-long names.
//
// Parameters:
//   - s: Session to derive the slug from
//   - existingTitle: Title from enriched YAML frontmatter (may be empty)
//
// Returns:
//   - slug: URL-friendly slug for the filename
//   - title: Human-readable title for the H1 heading (empty when falling
//     back to s.Slug or s.ID)
func ForTitle(s *entity.Session, existingTitle string) (slug, title string) {
	if existingTitle != "" {
		clean := CleanTitle(existingTitle)
		sl := FromTitle(clean)
		if sl != "" {
			return sl, clean
		}
	}

	if s.FirstUserMsg != "" {
		clean := CleanTitle(s.FirstUserMsg)
		sl := FromTitle(clean)
		if sl != "" {
			return sl, clean
		}
	}

	if s.Slug != "" {
		safe := regex.FilenamePathUnsafe.ReplaceAllString(s.Slug, token.Dash)
		return truncateRunes(safe, rc.TitleSlugMaxLen()), ""
	}

	short := s.ID
	if len(short) > journal.ShortIDLen {
		short = short[:journal.ShortIDLen]
	}
	return regex.FilenamePathUnsafe.ReplaceAllString(short, token.Dash), ""
}
