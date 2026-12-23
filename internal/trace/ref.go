//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package trace

import (
	"strings"

	cfgGit "github.com/ActiveMemory/ctx/internal/config/git"
)

// optionLike reports whether a commit reference would be read by
// git as an option. A reference comes from the user, and over MCP
// from a client; "--output=FILE" handed to git log truncates and
// rewrites FILE. No revision starts with a dash, so such a value
// is refused before git runs. The check is made here rather than
// with git's --end-of-options, which older supported git versions
// do not have.
//
// Parameters:
//   - ref: caller-supplied commit reference
//
// Returns:
//   - bool: true when ref must not be passed to git
func optionLike(ref string) bool {
	return strings.HasPrefix(strings.TrimSpace(ref), cfgGit.OptionPrefix)
}
