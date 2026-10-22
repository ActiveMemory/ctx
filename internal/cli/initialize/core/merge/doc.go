//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

// Package merge implements the **create-or-merge** file
// operations that make `ctx init` safely idempotent: each
// foundation file is either created from a template or, if
// already present, has only its **ctx-managed marker
// section** updated, never the user-edited surrounding
// content.
//
// The package solves the "I edited my CONSTITUTION.md and
// re-ran `ctx init`: did I lose my edits?" problem by
// making "yes, you keep them" the only possible answer.
//
// # Public Surface
//
//   - **[OrCreate](cmd, params)**: file does not exist →
//     write the template. File has the markers → leave a
//     current block alone; refresh an outdated one with
//     force through [UpdateMarkedSection], or without
//     force leave it and name `ctx init --merge` in a
//     notice. File has no markers → after
//     a prompt (or with auto-merge) back it up and insert
//     only the marker-bounded block after its opening H1,
//     or at the top: one blank line at each seam, in
//     the line ending most of the file's lines use
//     ([LineEnding]), so a CRLF file stays CRLF and no
//     stray CR is left; with no-prompt (and no
//     auto-merge) leave it and name `ctx init --merge`.
//     A symlink or non-regular file is refused before it
//     is read ([validate.ManagedTarget]), so a write never
//     follows a link out of the file; an existing file
//     that cannot be read is reported and left unchanged.
//   - **[UpdateMarkedSection](cmd, backupDir, filename,
//     existing, template, start, end)**: backs the file
//     up, then replaces the block from the `start`
//     marker through the `end` marker (or the end of the
//     file when `end` is missing) with the template's
//     block. The block and the blank lines around it take
//     the line ending of the lines that stay (outside the
//     old block, its seams and a dropped title, the line
//     above that title with its own line ending), so a
//     CRLF file an earlier ctx wrote its LF template into
//     stays CRLF. The template's title right above the
//     block of a file that has its own H1 above that
//     title, outside fenced code (left there by an
//     earlier ctx, which inserted the whole template), is
//     dropped. A
//     missing `start` marker is an error.
//   - **[SectionCurrent](params, existing)**: whether a
//     file's marked block equals the template's, line
//     endings aside; the CLAUDE.md step bridges only to
//     an AGENTS.md whose block is current.
//   - **[SettingsPermissions](path, allow, deny)**:
//     specialized merger for Claude Code permission
//     lists; preserves user-added entries while ensuring
//     the ctx-required entries are present.
//   - **[Permissions](existing, additions)**:
//     deduplicating list union used by the settings
//     merger and by `_ctx-permission-sanitize`.
//
// # Marker Convention
//
// ctx-managed sections are bracketed by HTML-comment
// markers:
//
//	<!-- ctx:section-name -->
//	... ctx-managed content ...
//	<!-- ctx:section-name:end -->
//
// The markers are invisible in rendered Markdown but
// trivially greppable. Constants for the well-known
// pairs live in [internal/config/marker].
//
// # Backup Policy
//
// Every rewrite of an existing file is preceded by a
// backup through backup.File: into
// entity.MergeParams.BackupDir as `<path>.bak` (ctx
// init, and ctx setup once .context/ exists, pass the
// gitignored per-run .context/.backup-init-<UTC-ISO>/),
// or, with no directory (ctx setup before ctx init), a
// timestamped `<path>.<unix>.bak` next to the file. Backups
// accumulate until the user removes them.
//
// # Concurrency
//
// Filesystem-bound and stateless; serialized through
// process-level execution.
package merge
