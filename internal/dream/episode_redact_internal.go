//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package dream

import (
	"strings"
	"unicode"
	"unicode/utf8"

	cfgDream "github.com/ActiveMemory/ctx/internal/config/dream"
	"github.com/ActiveMemory/ctx/internal/config/regex"
	cfgSanitize "github.com/ActiveMemory/ctx/internal/config/sanitize"
	cfgToken "github.com/ActiveMemory/ctx/internal/config/token"
	"github.com/ActiveMemory/ctx/internal/parse"
)

// redactText runs the shared redaction pipeline without a length
// bound: it strips Claude Code boilerplate, rewrites the project root
// and then the home directory to portable placeholders, masks secrets,
// and trims surrounding whitespace.
//
// Parameters:
//   - text: raw text to redact
//   - projectRoot: absolute project root path replaced with <project>
//   - homeDir: absolute user home directory replaced with ~
//
// Returns:
//   - string: the redacted, whitespace-trimmed text
func redactText(text, projectRoot, homeDir string) string {
	cleaned, _ := parse.ExtractSystemReminders(text)
	cleaned = parse.StripLineNumbers(cleaned)
	cleaned = replaceRootPath(
		cleaned, projectRoot, cfgDream.TokenProjectRoot,
	)
	cleaned = replaceRootPath(
		cleaned, homeDir, cfgDream.TokenHomeDir,
	)
	return strings.TrimSpace(maskSecrets(cleaned))
}

// replaceRootPath replaces every cross-platform spelling of root
// (JSON-escaped double-backslash, single-backslash, forward-slash, and
// raw) inside text with placeholder, normalizing trailing Windows path
// separators immediately following the replacement into forward
// slashes.
//
// Parameters:
//   - text: input text to normalize
//   - root: absolute directory prefix to replace
//   - placeholder: portable token (e.g. <project> or ~)
//
// Returns:
//   - string: text with matching root prefixes replaced
func replaceRootPath(text, root, placeholder string) string {
	trimmed := strings.TrimRight(
		strings.TrimSpace(root), cfgDream.PathSeparators,
	)
	if trimmed == "" || text == "" {
		return text
	}
	forms, doubled := rootPathForms(trimmed)
	out := text
	for i, form := range forms {
		foldCase := windowsDrivePath(form)
		out = replacePathForm(
			out, form, placeholder, foldCase, doubled[i],
		)
	}
	return out
}

// rootPathForms returns deduplicated replacement variants for a
// trimmed root path ordered from longest (JSON-escaped double
// backslash) to raw so longer forms match before shorter ones.
//
// Parameters:
//   - trimmed: root path with trailing separators removed
//
// Returns:
//   - []string: ordered unique path variants to match
//   - []bool: parallel flags marking JSON-escaped double-backslash forms
func rootPathForms(trimmed string) ([]string, []bool) {
	bs := strings.ReplaceAll(
		trimmed, cfgSanitize.ForwardSlash, cfgSanitize.Backslash,
	)
	dbl := strings.ReplaceAll(
		bs, cfgSanitize.Backslash, cfgDream.DoubleBackslash,
	)
	fwd := strings.ReplaceAll(
		trimmed, cfgSanitize.Backslash, cfgSanitize.ForwardSlash,
	)
	candidates := []string{dbl, bs, fwd, trimmed}
	isDbl := []bool{true, false, false, false}

	var forms []string
	var flags []bool
	seen := make(map[string]bool)
	for i, c := range candidates {
		if c == "" || seen[c] {
			continue
		}
		seen[c] = true
		forms = append(forms, c)
		flags = append(flags, isDbl[i])
	}
	return forms, flags
}

// replacePathForm scans text for boundary-valid matches of form,
// replacing each match with placeholder and normalizing any attached
// Windows path tail into forward slashes.
//
// Parameters:
//   - text: input text to scan
//   - form: specific path spelling to match
//   - placeholder: replacement token
//   - foldCase: true to match ASCII drive/path prefixes case-insensitively
//   - doubleEscaped: true when form uses JSON-escaped double backslashes
//
// Returns:
//   - string: rewritten text
func replacePathForm(
	text, form, placeholder string, foldCase, doubleEscaped bool,
) string {
	formRunes := utf8.RuneCountInString(form)
	var b strings.Builder
	pos := 0
	for pos < len(text) {
		idx, end := findPathMatch(text, pos, form, formRunes, foldCase)
		if idx < 0 {
			b.WriteString(text[pos:])
			break
		}
		if !leadingPathBoundary(text[:idx]) || !pathBoundary(text[end:]) {
			_, size := utf8.DecodeRuneInString(text[idx:])
			next := idx + size
			b.WriteString(text[pos:next])
			pos = next
			continue
		}
		b.WriteString(text[pos:idx])
		b.WriteString(placeholder)
		consumed, tail := normalizePathTail(text[end:], doubleEscaped)
		b.WriteString(tail)
		pos = end + consumed
	}
	return b.String()
}

// findPathMatch locates the next occurrence of form in text starting
// at byte offset start, using rune-safe case-insensitive matching when
// foldCase is true.
//
// Parameters:
//   - text: full input string
//   - start: byte offset where scanning begins
//   - form: path spelling to search for
//   - formRunes: precomputed rune count of form
//   - foldCase: true for case-insensitive Windows drive path matching
//
// Returns:
//   - int: start byte index of the match, or -1 if not found
//   - int: exclusive end byte index of the match, or -1 if not found
func findPathMatch(
	text string, start int, form string, formRunes int, foldCase bool,
) (int, int) {
	if !foldCase {
		rel := strings.Index(text[start:], form)
		if rel < 0 {
			return -1, -1
		}
		idx := start + rel
		return idx, idx + len(form)
	}
	colonByte := cfgToken.Colon[0]
	for idx := start; idx+1 < len(text); idx++ {
		if text[idx+1] != colonByte ||
			!asciiEqualFoldByte(text[idx], form[0]) {
			continue
		}
		end, ok := advanceRunes(text, idx, formRunes)
		if ok && strings.EqualFold(text[idx:end], form) {
			return idx, end
		}
	}
	return -1, -1
}

// windowsDrivePath reports whether s begins with a Windows drive
// prefix such as C:\ or C:/.
//
// Parameters:
//   - s: candidate path prefix
//
// Returns:
//   - bool: true when s starts with an ASCII drive letter, colon, and
//     path separator
func windowsDrivePath(s string) bool {
	if len(s) < 3 {
		return false
	}
	return asciiLetter(s[0]) &&
		s[1] == cfgToken.Colon[0] &&
		(s[2] == cfgSanitize.ForwardSlash[0] ||
			s[2] == cfgSanitize.Backslash[0])
}

// asciiLetter reports whether b is an ASCII uppercase or lowercase
// letter.
//
// Parameters:
//   - b: byte to test
//
// Returns:
//   - bool: true for 'A'..'Z' and 'a'..'z'
func asciiLetter(b byte) bool {
	return (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z')
}

// asciiEqualFoldByte reports whether two ASCII bytes match ignoring
// ASCII case.
//
// Parameters:
//   - a: first byte
//   - b: second byte
//
// Returns:
//   - bool: true when a and b are equal or differ only in ASCII case
func asciiEqualFoldByte(a, b byte) bool {
	if a == b {
		return true
	}
	if a >= 'A' && a <= 'Z' {
		a += 'a' - 'A'
	}
	if b >= 'A' && b <= 'Z' {
		b += 'a' - 'A'
	}
	return a == b
}

// advanceRunes advances count UTF-8 runes forward from byte index
// start inside s.
//
// Parameters:
//   - s: source string
//   - start: starting byte offset
//   - count: number of runes to advance
//
// Returns:
//   - int: resulting byte offset when ok is true
//   - bool: true if s contained at least count runes from start
func advanceRunes(s string, start, count int) (int, bool) {
	pos := start
	for n := 0; n < count; n++ {
		if pos >= len(s) {
			return 0, false
		}
		_, size := utf8.DecodeRuneInString(s[pos:])
		pos += size
	}
	return pos, true
}

// leadingPathBoundary reports whether prefix ends at a valid leading
// path boundary rather than inside a URL, identifier, or parent path
// (preventing /ctx from matching github.com/ActiveMemory/ctx or
// /var/ctx).
//
// Parameters:
//   - prefix: substring immediately preceding a candidate root match
//
// Returns:
//   - bool: true when prefix is empty or ends with whitespace or a
//     non-path delimiter
func leadingPathBoundary(prefix string) bool {
	if prefix == "" {
		return true
	}
	r, _ := utf8.DecodeLastRuneInString(prefix)
	if unicode.IsLetter(r) || unicode.IsDigit(r) {
		return false
	}
	return r != rune(cfgToken.Underscore[0]) &&
		r != rune(cfgToken.Dash[0]) &&
		r != rune(cfgToken.Dot[0]) &&
		r != rune(cfgToken.Slash[0]) &&
		r != rune(cfgSanitize.Backslash[0])
}

// pathBoundary reports whether rest begins at a valid path boundary
// rather than mid-identifier (preventing /home/alice from matching
// /home/alice2).
//
// Parameters:
//   - rest: substring immediately following a candidate root match
//
// Returns:
//   - bool: true when rest is empty or begins with a separator,
//     whitespace, or delimiter
func pathBoundary(rest string) bool {
	if rest == "" {
		return true
	}
	r, _ := utf8.DecodeRuneInString(rest)
	if unicode.IsLetter(r) || unicode.IsDigit(r) {
		return false
	}
	return r != rune(cfgToken.Underscore[0]) &&
		r != rune(cfgToken.Dash[0])
}

// normalizePathTail rewrites Windows backslash separators inside a
// contiguous path segment immediately following a replaced root token
// into forward slashes, stopping at whitespace, quotes, delimiters, or
// non-separator JSON escape sequences.
//
// Parameters:
//   - rest: substring immediately following the replaced root
//   - doubleEscaped: true when the matched root used JSON double
//     backslashes
//
// Returns:
//   - int: number of bytes consumed from rest
//   - string: normalized path tail with forward slashes
func normalizePathTail(rest string, doubleEscaped bool) (int, string) {
	if doubleEscaped {
		if !strings.HasPrefix(rest, cfgDream.DoubleBackslash) &&
			!strings.HasPrefix(rest, cfgSanitize.ForwardSlash) {
			return 0, ""
		}
	} else if !strings.HasPrefix(rest, cfgSanitize.Backslash) &&
		!strings.HasPrefix(rest, cfgSanitize.ForwardSlash) {
		return 0, ""
	}

	var b strings.Builder
	pos := 0
	for pos < len(rest) {
		if doubleEscaped {
			if strings.HasPrefix(rest[pos:], cfgDream.DoubleBackslash) {
				b.WriteString(cfgSanitize.ForwardSlash)
				pos += 2
				continue
			}
			if rest[pos] == cfgSanitize.Backslash[0] {
				break
			}
		} else if rest[pos] == cfgSanitize.Backslash[0] {
			b.WriteString(cfgSanitize.ForwardSlash)
			pos++
			continue
		}
		r, size := utf8.DecodeRuneInString(rest[pos:])
		if unicode.IsSpace(r) ||
			strings.ContainsRune(cfgDream.PathTailStopChars, r) {
			break
		}
		b.WriteRune(r)
		pos += size
	}
	return pos, b.String()
}

// maskSecrets replaces private keys, Bearer and Basic credentials,
// JWTs, vendor API keys and tokens, URL user:password@ credentials,
// and secret key-value assignments with redacted placeholders.
//
// Parameters:
//   - text: path-normalized text to scrub
//
// Returns:
//   - string: text with matched secret patterns redacted
func maskSecrets(text string) string {
	out := regex.EpisodeSecretPEM.ReplaceAllString(
		text, cfgDream.TokenRedacted,
	)
	out = regex.EpisodeSecretBearer.ReplaceAllString(
		out, cfgDream.TokenBearerRedacted,
	)
	out = regex.EpisodeSecretOpenAI.ReplaceAllString(
		out, cfgDream.TokenRedacted,
	)
	out = regex.EpisodeSecretGitHub.ReplaceAllString(
		out, cfgDream.TokenRedacted,
	)
	out = regex.EpisodeSecretAWS.ReplaceAllString(
		out, cfgDream.TokenRedacted,
	)
	out = regex.EpisodeSecretJWT.ReplaceAllString(
		out, cfgDream.TokenRedacted,
	)
	out = regex.EpisodeSecretSlack.ReplaceAllString(
		out, cfgDream.TokenRedacted,
	)
	out = regex.EpisodeSecretStripe.ReplaceAllString(
		out, cfgDream.TokenRedacted,
	)
	out = regex.EpisodeSecretGoogle.ReplaceAllString(
		out, cfgDream.TokenRedacted,
	)
	out = regex.EpisodeSecretGitLab.ReplaceAllString(
		out, cfgDream.TokenRedacted,
	)
	out = regex.EpisodeSecretBasic.ReplaceAllString(
		out, cfgDream.ReplaceSecretPrefix,
	)
	out = regex.EpisodeSecretURLUserinfo.ReplaceAllString(
		out, cfgDream.ReplaceURLUserinfo,
	)
	out = regex.EpisodeSecretAssign.ReplaceAllString(
		out, cfgDream.ReplaceSecretAssign,
	)
	return out
}

// truncateUTF8 bounds s to at most maxBytes bytes. Longer text keeps
// its head and tail joined by cfgDream.SnippetElision, because tool
// output often ends with the failure verdict (Go FAIL lines, Python
// exceptions). Both cuts fall on UTF-8 rune boundaries and invalid
// UTF-8 byte sequences are dropped.
//
// Parameters:
//   - s: text to bound
//   - maxBytes: maximum byte length of the returned string
//
// Returns:
//   - string: valid UTF-8 text with len <= maxBytes; empty when
//     maxBytes leaves no room beside the elision marker
func truncateUTF8(s string, maxBytes int) string {
	valid := strings.ToValidUTF8(s, "")
	if len(valid) <= maxBytes {
		return valid
	}
	half := (maxBytes - len(cfgDream.SnippetElision)) / 2
	if half <= 0 {
		return ""
	}
	head, tail := half, len(valid)-half
	for head > 0 && !utf8.RuneStart(valid[head]) {
		head--
	}
	for tail < len(valid) && !utf8.RuneStart(valid[tail]) {
		tail++
	}
	return valid[:head] + cfgDream.SnippetElision + valid[tail:]
}
