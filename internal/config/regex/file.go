//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package regex

import "regexp"

// FileNameChar matches characters not allowed in file names.
var FileNameChar = regexp.MustCompile(`[^a-zA-Z0-9-]+`)

// UUID matches a UUID (v4) anywhere in a string.
var UUID = regexp.MustCompile(
	`[0-9a-f]{8}-[0-9a-f]{4}-` +
		`[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`,
)

// OpenCodeSessionID matches an OpenCode 2 session id ("ses_" plus an
// alphanumeric tail) anywhere in a string.
var OpenCodeSessionID = regexp.MustCompile(`ses_[0-9A-Za-z]{16,}`)

// SessionFileID matches a session id of either form (a UUID or an
// OpenCode 2 id) in a state file name. Session-scoped state files
// carry one; global state files carry neither.
var SessionFileID = regexp.MustCompile(
	UUID.String() + `|` + OpenCodeSessionID.String(),
)

// SlugUnsafe matches characters replaced during slug
// generation (slash, dot). Glob star (*) is handled
// separately as it maps to a different replacement.
var SlugUnsafe = regexp.MustCompile(`[/.]`)

// FilenamePathUnsafe matches the characters that are a path separator
// or that Windows rejects in a file name: / and \, : * ? " < > |, and
// ASCII control characters.
var FilenamePathUnsafe = regexp.MustCompile(`[/\\:*?"<>|[:cntrl:]]`)
