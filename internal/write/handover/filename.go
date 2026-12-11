//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package handover

import (
	"strings"
	"time"

	cfgFile "github.com/ActiveMemory/ctx/internal/config/file"
	cfgHandover "github.com/ActiveMemory/ctx/internal/config/handover"
	"github.com/ActiveMemory/ctx/internal/config/regex"
	cfgTime "github.com/ActiveMemory/ctx/internal/config/time"
	"github.com/ActiveMemory/ctx/internal/config/token"
	"github.com/ActiveMemory/ctx/internal/i18n"
)

// buildFilename derives a handover's on-disk name. Shape:
// `<TS>-<slug>.md` where `<TS>` is the UTC compact RFC-3339
// form with milliseconds (`20260517T021837.123Z`; colons
// stripped, fixed width so name order is write order) and
// `<slug>` is the kebab-case normalisation of the caller's
// title.
//
// Parameters:
//   - now: GeneratedAt timestamp.
//   - title: caller-supplied title.
//
// Returns:
//   - string: filename portion only (no directory).
func buildFilename(now time.Time, title string) string {
	slug := titleToSlug(title)
	if slug == "" {
		slug = cfgHandover.DefaultSlug
	}
	var sb strings.Builder
	sb.WriteString(now.UTC().Format(cfgTime.RFC3339CompactMilli))
	sb.WriteString(token.Dash)
	sb.WriteString(slug)
	sb.WriteString(cfgFile.ExtMarkdown)
	return sb.String()
}

// titleToSlug normalises a free-text title into a kebab-case
// slug-safe form.
//
// Parameters:
//   - s: free text.
//
// Returns:
//   - string: lowercase, hyphen-separated, with non-alnum
//     characters stripped and leading / trailing hyphens
//     trimmed.
func titleToSlug(s string) string {
	low := i18n.Fold(strings.TrimSpace(s))
	low = strings.ReplaceAll(low, token.Space, token.Dash)
	low = regex.Slug.ReplaceAllString(low, "")
	low = strings.Trim(low, token.Dash)
	return low
}

// hasTimestampPrefix reports whether a file name starts the way
// [buildFilename] names handovers: the part before the first dash
// parses as the millisecond timestamp or as the second-precision
// one that ctx releases before millisecond names wrote.
//
// Parameters:
//   - name: base name of a file in the handovers directory.
//
// Returns:
//   - bool: true when the name carries a handover timestamp.
func hasTimestampPrefix(name string) bool {
	prefix, _, found := strings.Cut(name, token.Dash)
	if !found {
		return false
	}
	for _, layout := range []string{
		cfgTime.RFC3339CompactMilli, cfgTime.RFC3339Compact,
	} {
		if _, parseErr := time.Parse(layout, prefix); parseErr == nil {
			return true
		}
	}
	return false
}
