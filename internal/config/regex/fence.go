//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package regex

import "regexp"

// CodeFenceInline matches code fences that appear inline after text.
// E.g., "some text: ```code" where fence should be on its own line.
// Groups:
//   - 1: preceding non-whitespace character
//   - 2: the code fence (3+ backticks)
var CodeFenceInline = regexp.MustCompile("(\\S) *(```+)")

// CodeFenceClose matches code fences immediately followed by text.
// E.g., "```text" where text should be on its own line after the fence.
// Groups:
//   - 1: the code fence (3+ backticks)
//   - 2: following non-whitespace character
var CodeFenceClose = regexp.MustCompile("(```+) *(\\S)")

// CodeFenceLine matches lines that are code fence markers (3+ backticks or
// tildes, optionally followed by a language tag).
var CodeFenceLine = regexp.MustCompile("^\\s*(`{3,}|~{3,})(.*)$")

// CodeFenceOpener matches a CommonMark code fence opener whose
// structural tabs have already been expanded to 4-column tab stops:
// up to three spaces and an optional list item marker with one to
// four spaces after it, then 3+ backticks whose info string holds no
// backtick, or 3+ tildes. A line such as "```make test``` passed" is
// not one.
//
// Groups:
//   - 1: the indent, list item marker and spaces, or empty
//   - 2: the backtick run, or empty
//   - 3: the tilde run, or empty
var CodeFenceOpener = regexp.MustCompile(
	"^(?:( {0,3}(?:[-*+]|[0-9]{1,9}[.)]) {1,4})| {0,3})" +
		"(?:(`{3,})[^`]*|(~{3,}).*)$",
)

// CodeFenceCloser matches a line that can close a CommonMark code
// fence: up to three spaces, 3+ backticks or tildes, then only spaces
// or tabs. It closes an open fence of the same character that is no
// longer than its run.
//
// Groups:
//   - 1: the fence run
var CodeFenceCloser = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})[ \t]*$")

// CodeFencePath matches file paths in Markdown backticks.
//
// Groups:
//   - 1: file path
var CodeFencePath = regexp.MustCompile("`([^`]+\\.[a-zA-Z]{1,5})`")
