//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package merge

import (
	"strings"

	"github.com/ActiveMemory/ctx/internal/config/regex"
	"github.com/ActiveMemory/ctx/internal/config/token"
	errPrompt "github.com/ActiveMemory/ctx/internal/err/prompt"
)

// markedSection returns the ctx block of a template: the opening
// marker through the closing marker, inclusive.
//
// Parameters:
//   - filename: Target file name, for the error message
//   - template: Full template content
//   - markerStart: Opening marker string
//   - markerEnd: Closing marker string
//
// Returns:
//   - string: The block from markerStart through markerEnd
//   - error: Non-nil if the template lacks either marker
func markedSection(
	filename, template, markerStart, markerEnd string,
) (string, error) {
	start := strings.Index(template, markerStart)
	end := strings.Index(template, markerEnd)
	if start == -1 || end == -1 {
		return "", errPrompt.TemplateMissingMarkers(filename)
	}
	return template[start : end+len(markerEnd)], nil
}

// dropStrayTitle removes the template's title from the end of the
// text above a file's ctx block when that text has the file's own H1
// ([hasH1]). An earlier ctx left it there as a second H1: its setup
// writer appended the whole template, title included, and its init
// merge put the whole template below the file's H1. A title that is
// the file's only H1 stays.
//
// Parameters:
//   - head: File content before the block's opening marker
//   - title: Template content before its opening marker, trimmed
//
// Returns:
//   - string: head, or the text above the title followed by one
//     blank line in LF (the caller sets the line ending)
func dropStrayTitle(head, title string) string {
	above, found := strings.CutSuffix(
		strings.TrimRight(head, token.TrimCR), title,
	)
	if !found || !strings.HasSuffix(above, token.NewlineLF) ||
		!hasH1(above) {
		return head
	}
	return strings.TrimRight(above, token.TrimCR) +
		token.NewlineLF + token.NewlineLF
}

// hasH1 reports whether text holds a level-1 ATX heading outside
// fenced code blocks, wherever it stands: below a comment or a badge
// line, too.
//
// Parameters:
//   - text: Markdown text
//
// Returns:
//   - bool: True when a line outside a fence is an H1
func hasH1(text string) bool {
	inFence := false
	for _, line := range strings.Split(text, token.NewlineLF) {
		if regex.CodeFenceLine.MatchString(line) {
			inFence = !inFence
			continue
		}
		m := regex.MarkdownHeading.FindStringSubmatch(
			strings.TrimSpace(line),
		)
		if !inFence && m != nil && m[1] == token.PrefixHeading {
			return true
		}
	}
	return false
}
