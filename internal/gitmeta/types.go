//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package gitmeta

// HeadRef pairs a short commit SHA with the current branch
// name. When HEAD points at a commit instead of a symbolic
// ref, [ResolveHead] sets Branch to the literal "detached" (see
// [github.com/ActiveMemory/ctx/internal/config/gitmeta.BranchDetached])
// and [CurrentHead] sets it to "unknown".
//
// Fields:
//   - SHA: Short commit SHA of HEAD
//   - Branch: Current branch name, or "detached"/"unknown" when
//     HEAD is detached
type HeadRef struct {
	SHA    string
	Branch string
}
