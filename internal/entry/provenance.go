//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package entry

import (
	"github.com/ActiveMemory/ctx/internal/config/entry"
	"github.com/ActiveMemory/ctx/internal/rc"
	"github.com/ActiveMemory/ctx/internal/write/theme"
)

// NeedsGitProvenance reports whether an entry uses a branch and
// commit. [Write] stores them on tasks only; decisions and learnings
// need them just to pass [Validate], which requires them unless
// .ctxrc provenance_required relaxes both. Conventions and theme
// declarations take neither.
//
// Parameters:
//   - entryType: entry type key (task, decision, learning, convention)
//   - section: target section; a Themes section declares a theme
//
// Returns:
//   - bool: true if the entry stores or requires a branch and commit
func NeedsGitProvenance(entryType, section string) bool {
	if theme.IsTarget(section) {
		return false
	}
	switch entryType {
	case entry.Task:
		return true
	case entry.Decision, entry.Learning:
		return rc.ProvenanceBranchRequired() ||
			rc.ProvenanceCommitRequired()
	default:
		return false
	}
}
