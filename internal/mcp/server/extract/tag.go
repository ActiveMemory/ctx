//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package extract

import (
	"strings"
	"unicode"

	"github.com/ActiveMemory/ctx/internal/config/mcp/cfg"
	errMcp "github.com/ActiveMemory/ctx/internal/err/mcp"
	"github.com/ActiveMemory/ctx/internal/sanitize"
)

// tagValue prepares a priority, branch, or commit value: surrounding
// whitespace is trimmed, and when the entry writes the value as a
// "#name:value" tag in a task line (tagged), inner whitespace, a tab
// or line break included, is rejected, because it would end the tag
// and let the rest read as another tag. An entry that ignores the
// field takes any value. [sanitize.Line] then drops any other control
// character and caps the length.
//
// Parameters:
//   - name: field name, reported in the error
//   - v: raw field value
//   - tagged: whether the entry writes v as a tag
//
// Returns:
//   - string: v trimmed, without control characters, length-capped
//   - error: non-nil if tagged and v contains inner whitespace
func tagValue(name, v string, tagged bool) (string, error) {
	v = strings.TrimSpace(v)
	if tagged && strings.ContainsFunc(v, unicode.IsSpace) {
		return "", errMcp.InputWhitespace(name)
	}
	return sanitize.Line(v, cfg.MaxOptsLineLen), nil
}
