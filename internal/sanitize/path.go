//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package sanitize

import (
	"strings"

	"github.com/ActiveMemory/ctx/internal/config/regex"
	cfgSan "github.com/ActiveMemory/ctx/internal/config/sanitize"
)

// SessionID converts an arbitrary string into a path-safe session
// identifier by stripping dangerous characters and truncating to
// [cfgSan.MaxSessionIDLen].
//
// Separators go before "..", so they cannot join dots into a new
// "..", and the trim runs after the truncation. The result never
// contains "..", and sanitizing it again returns it unchanged.
//
// Parameters:
//   - s: raw session identifier from untrusted input
//
// Returns:
//   - string: safe session identifier suitable for use in file paths
func SessionID(s string) string {
	s = strings.ReplaceAll(s, cfgSan.NullByte, "")
	s = strings.ReplaceAll(s, cfgSan.ForwardSlash, "")
	s = strings.ReplaceAll(s, cfgSan.Backslash, "")
	s = strings.ReplaceAll(s, cfgSan.DotDot, "")
	s = regex.SanSessionIDUnsafe.ReplaceAllString(s, cfgSan.HyphenReplace)
	s = truncate(s, cfgSan.MaxSessionIDLen)
	return strings.Trim(s, cfgSan.HyphenReplace)
}
