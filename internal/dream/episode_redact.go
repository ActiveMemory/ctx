//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package dream

import (
	"strings"

	cfgDream "github.com/ActiveMemory/ctx/internal/config/dream"
	cfgToken "github.com/ActiveMemory/ctx/internal/config/token"
	errDream "github.com/ActiveMemory/ctx/internal/err/dream"
	"github.com/ActiveMemory/ctx/internal/sanitize"
)

// RedactEpisodeText strips Claude Code boilerplate, normalizes project
// and home paths to portable placeholders (<project> before ~), masks
// common secret and credential patterns, trims surrounding whitespace,
// and bounds the result to cfgDream.MaxSnippetBytes: longer text keeps
// its head and tail around cfgDream.SnippetElision, cut on valid UTF-8
// rune boundaries.
//
// Parameters:
//   - text: raw transcript, command, or tool error text
//   - projectRoot: absolute project root path replaced with <project>
//   - homeDir: absolute user home directory replaced with ~
//
// Returns:
//   - string: redacted, normalized, UTF-8-valid snippet within the
//     configured byte ceiling
func RedactEpisodeText(text, projectRoot, homeDir string) string {
	return truncateUTF8(
		redactText(text, projectRoot, homeDir), cfgDream.MaxSnippetBytes,
	)
}

// SanitizeDraft prepares agent-written text for a tracked write: it
// drops terminal control characters, a carriage return outside a CRLF
// line end included, so a preview shows what lands; refuses text that
// holds an untrusted-envelope marker copied from review output; and
// runs the RedactEpisodeText pipeline without the snippet bound. A
// blank project root or home directory fails closed, because the path
// rewrite would silently do nothing.
//
// Parameters:
//   - text: a drafted entry field or a finished artifact body
//   - projectRoot: absolute project root path replaced with <project>
//   - homeDir: absolute user home directory replaced with ~
//
// Returns:
//   - string: the redacted, whitespace-trimmed text
//   - error: DraftUnresolved for a blank root or home; DraftMarker
//     when text holds an untrusted-envelope marker
func SanitizeDraft(text, projectRoot, homeDir string) (string, error) {
	for _, dir := range []string{projectRoot, homeDir} {
		if strings.TrimRight(
			strings.TrimSpace(dir), cfgDream.PathSeparators,
		) == "" {
			return "", errDream.DraftUnresolved()
		}
	}
	text = strings.NewReplacer(
		cfgToken.NewlineCRLF, cfgToken.NewlineCRLF,
		cfgToken.CarriageReturn, "",
	).Replace(sanitize.StripControl(text))
	for _, marker := range []string{
		strings.TrimSpace(cfgDream.UntrustedOpen),
		cfgDream.UntrustedCloseMarker,
		cfgDream.UntrustedEscapedClose,
	} {
		if strings.Contains(text, marker) {
			return "", errDream.DraftMarker(marker)
		}
	}
	return redactText(text, projectRoot, homeDir), nil
}

// WrapUntrusted escapes every literal closing delimiter inside text
// and wraps non-blank payloads in the untrusted data envelope so raw
// transcript excerpts cannot break out of prompt boundaries.
//
// Parameters:
//   - text: sanitized transcript excerpt to wrap
//
// Returns:
//   - string: empty string for blank input, otherwise the wrapped
//     untrusted envelope with all internal closing markers escaped
func WrapUntrusted(text string) string {
	if strings.TrimSpace(text) == "" {
		return ""
	}
	escaped := strings.ReplaceAll(
		text,
		cfgDream.UntrustedCloseMarker,
		cfgDream.UntrustedEscapedClose,
	)
	return cfgDream.UntrustedOpen + escaped + cfgDream.UntrustedClose
}
