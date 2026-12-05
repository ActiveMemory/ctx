//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package token

// Constants for whitespace tokens.
const (
	// NewlineCRLF is the Windows new line.
	//
	// We check NewlineCRLF first, then NewlineLF to handle both formats.
	NewlineCRLF = "\r\n"
	// NewlineLF is Unix new line.
	NewlineLF = "\n"
	// CarriageReturn is a carriage return outside NewlineCRLF, which
	// redraws the current terminal line.
	CarriageReturn = "\r"
	// Whitespace is the set of inline whitespace characters (space and tab).
	Whitespace = " \t"
	// Space is a single space character.
	Space = " "
	// Tab is a horizontal tab character.
	Tab = "\t"
	// DoubleNewline is two consecutive Unix newlines,
	// used as a paragraph separator.
	DoubleNewline = "\n\n"
	// TrimCR is the line-ending character set (LF and CR),
	// trimmed to normalize line endings: at the start of raw
	// frontmatter, and at the seams of a merged file.
	TrimCR = "\n\r"
	// Indent2 is a two-space indent.
	Indent2 = "  "
	// Indent4 is a four-space indent.
	Indent4 = "    "
)
