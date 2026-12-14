//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package regex

import "regexp"

// HookCommandKey matches the "command" key of a hooks manifest, up to
// and including the quote that opens its string value. In raw JSON a
// quoted name followed by a colon is always an object key, since a
// quote inside a string value is escaped, so a "command" that is a
// value never matches. agy.GuardHooks inserts the ctx-absent guard
// after each match.
var HookCommandKey = regexp.MustCompile(`"command"\s*:\s*"`)
