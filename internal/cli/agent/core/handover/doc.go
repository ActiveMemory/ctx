//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

// Package handover loads the newest session handover from
// .context/handovers/ for inclusion in agent context packets.
//
// # Opt-In
//
// The cmd/ layer calls [Load] only when `ctx agent` runs with
// --include-handover or `.ctxrc` sets agent_include_handover:
// true. The ctx loop script for the eocc and sac regimes passes
// the flag, and so does /ctx-remember, which then reads in full
// the file the source line names. A handover this package skips
// is therefore skipped by both.
//
// # Checks
//
// [Load] reads only the newest timestamp-named handover. When
// that file cannot be read, it warns on stderr and leaves the
// handover out instead of falling back to an older one. It
// resolves git HEAD and skips, with a warning, a handover
// written on another branch. When HEAD cannot be resolved it
// warns and keeps the handover.
//
// # Source Line
//
// [Compose] heads the body with a source line naming the file,
// its generation time, branch and commit, plus the current HEAD
// when it moved past that commit. The line sits above the body,
// so the budget fitter keeps it and both the Markdown and the
// JSON packet carry it.
package handover
