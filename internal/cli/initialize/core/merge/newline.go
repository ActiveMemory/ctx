//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package merge

import (
	"strings"

	"github.com/ActiveMemory/ctx/internal/config/token"
)

// LineEnding returns the line ending most of an existing file's
// lines use, so the lines ctx writes into it match: CRLF when more
// line breaks are CRLF than bare LF, LF otherwise (also for a file
// without a line break).
//
// Parameters:
//   - content: Existing file content
//
// Returns:
//   - string: token.NewlineCRLF or token.NewlineLF
func LineEnding(content string) string {
	crlf := strings.Count(content, token.NewlineCRLF)
	if crlf > strings.Count(content, token.NewlineLF)-crlf {
		return token.NewlineCRLF
	}
	return token.NewlineLF
}

// ToLineEnding returns text with every line ending, LF or CRLF,
// replaced by newline. The embedded templates end their lines in
// LF, or in CRLF when built from a Windows checkout with
// core.autocrlf=true.
//
// Parameters:
//   - text: Text written by ctx
//   - newline: Line ending to use (see [LineEnding])
//
// Returns:
//   - string: text with newline line endings
func ToLineEnding(text, newline string) string {
	lf := strings.ReplaceAll(text, token.NewlineCRLF, token.NewlineLF)
	return strings.ReplaceAll(lf, token.NewlineLF, newline)
}
