//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package handler

import (
	"strings"

	cfgSession "github.com/ActiveMemory/ctx/internal/config/session"
	"github.com/ActiveMemory/ctx/internal/entity"
	"github.com/ActiveMemory/ctx/internal/entry"
	"github.com/ActiveMemory/ctx/internal/gitmeta"
)

// gitProvenance fills in branch and commit from
// [gitmeta.CurrentHead], the resolver the hook relay uses ("unknown"
// when git cannot answer), read at write time, when the entry uses
// them ([entry.NeedsGitProvenance]) and the caller left both unset.
// Other entries never start git. The pair is resolved as a whole, so
// one checkout never supplies the branch and another the commit: a
// caller that passes one passes both, and validation reports the
// other when it is missing, even when a lone branch names the
// server's branch.
//
// Parameters:
//   - entryType: entry type key (task, decision, learning, convention)
//   - opts: sanitized entry options from the caller
//
// Returns:
//   - entity.EntryOpts: opts, with branch and commit resolved when the
//     entry uses them and the caller gave neither
func gitProvenance(
	entryType string, opts entity.EntryOpts,
) entity.EntryOpts {
	if !entry.NeedsGitProvenance(entryType, opts.Section) {
		return opts
	}
	if unset(opts.Branch) && unset(opts.Commit) {
		head := gitmeta.CurrentHead()
		opts.Branch, opts.Commit = head.Branch, head.SHA
	}
	return opts
}

// unset reports whether a caller's branch or commit leaves the value
// to the server: empty, blank, or "unknown" in any letter case, the
// sentinel the hook relay emits when it has no value.
//
// Parameters:
//   - v: sanitized branch or commit argument
//
// Returns:
//   - bool: true when v names no branch or commit
func unset(v string) bool {
	v = strings.TrimSpace(v)
	return v == "" || strings.EqualFold(v, cfgSession.IDUnknown)
}
