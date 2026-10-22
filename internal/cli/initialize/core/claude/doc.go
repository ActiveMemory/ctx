//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

// Package claude handles CLAUDE.md creation and merging
// during the ctx init pipeline.
//
// # Overview
//
// CLAUDE.md is the project-level instruction file Claude
// Code reads. The ctx instructions themselves live in
// AGENTS.md (see the sibling agents package), so the
// ctx-managed section of CLAUDE.md is a bridge: an
// "@AGENTS.md" import line that Claude Code expands at
// launch. The bridge keeps Claude Code releases before
// 2.1.277, sessions that cannot read AGENTS.md directly,
// and hand-written CLAUDE.md files (which by default
// stop Claude Code reading AGENTS.md) on the same
// instructions (specs/init-agents-md.md).
//
// # Behavior
//
// [HandleMd] creates a new CLAUDE.md from the embedded
// bridge template, or merges the ctx-managed section into
// an existing file using marker-delimited regions. It
// bridges only to an AGENTS.md that holds the current ctx
// block, so init runs the AGENTS.md step first.
//
// # Data Flow
//
// When [HandleMd] is called it:
//
//  1. Checks AGENTS.md: when it is refused (a symlink or
//     not a regular file) or unreadable, or when it lacks
//     the current ctx block after --merge (whose write
//     failed), CLAUDE.md is left alone and a notice says
//     AGENTS.md was not updated; when it is missing, has
//     no ctx block or an outdated one without --merge,
//     CLAUDE.md is left alone and a notice names
//     ctx init --merge.
//  2. Leaves alone a CLAUDE.md that holds the AGENTS.md
//     ctx block (a hard link or a copy of AGENTS.md), or
//     one with no ctx block that already imports
//     AGENTS.md the way Claude Code reads an import
//     (an @AGENTS.md word outside code), and says so.
//  3. Reads the embedded CLAUDE.md template from the
//     assets package and delegates to the merge
//     sub-package via merge.OrCreate, passing marker
//     boundaries that delimit the ctx-managed section.
//  4. If no CLAUDE.md exists, the template is written
//     as a new file and a creation message is printed.
//  5. If CLAUDE.md has no ctx section, the section is
//     inserted after confirmation (or auto-merge); with
//     no-prompt (a --caller run) and no auto-merge it is
//     left alone with a notice to run ctx init --merge.
//  6. A current ctx section is left alone. Force mode
//     replaces an outdated one (after a backup to the
//     init run's backup directory); without force it is
//     left alone with a notice.
package claude
