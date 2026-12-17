//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package budget

import (
	"strings"

	"github.com/ActiveMemory/ctx/internal/config/regex"
	"github.com/ActiveMemory/ctx/internal/config/token"
	"github.com/ActiveMemory/ctx/internal/parse"
)

// nestHeadings moves every ATX heading in body one level deeper,
// so a handover's own "## Summary" ... "## Next session" render as
// subsections of the packet's "## Latest Handover" section rather
// than as packet-level siblings. Lines inside fenced code blocks
// (read as parse.FenceAfter reads them) are left alone; a level-6
// heading stays at level 6.
//
// Parameters:
//   - body: Handover Markdown body
//
// Returns:
//   - string: body with each heading one level deeper
func nestHeadings(body string) string {
	lines := strings.Split(body, token.NewlineLF)
	open := ""
	for i, line := range lines {
		open = parse.FenceAfter(open, line)
		if open == "" && regex.NestableHeading.MatchString(line) {
			lines[i] = token.PrefixHeading + line
		}
	}
	return strings.Join(lines, token.NewlineLF)
}
