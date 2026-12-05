//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package dream

import (
	"strings"

	cfgDream "github.com/ActiveMemory/ctx/internal/config/dream"
	"github.com/ActiveMemory/ctx/internal/parse"
)

// RedactEpisodeText strips Claude Code boilerplate, normalizes project
// and home paths to portable placeholders (<project> before ~), masks
// common secret and credential patterns, trims surrounding whitespace,
// and truncates the result to cfgDream.MaxSnippetBytes on a valid
// UTF-8 rune boundary.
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
	cleaned, _ := parse.ExtractSystemReminders(text)
	cleaned = parse.StripLineNumbers(cleaned)
	cleaned = replaceRootPath(
		cleaned, projectRoot, cfgDream.TokenProjectRoot,
	)
	cleaned = replaceRootPath(
		cleaned, homeDir, cfgDream.TokenHomeDir,
	)
	cleaned = maskSecrets(cleaned)
	cleaned = strings.TrimSpace(cleaned)
	return truncateUTF8(cleaned, cfgDream.MaxSnippetBytes)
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
