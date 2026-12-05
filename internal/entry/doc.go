//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

// Package entry is the **shared write-side API** for
// adding entries to context files (DECISIONS.md,
// LEARNINGS.md, CONVENTIONS.md). Both the CLI add
// commands and the MCP `ctx_add` tool route through here
// so the validation rules and the on-disk format are
// applied uniformly regardless of caller.
//
// # Public Surface
//
//   - **[Validate](params)**: applies the rules a
//     new entry must satisfy before it can be
//     written (see Validation Rules). Returns a
//     typed error per failure for actionable
//     messages.
//   - **[Format](params)**: renders the entry block
//     [Write] appends: the timestamped header and
//     the body with the canonical attribute order,
//     so a preview shows the exact text.
//   - **[Write](params)**: reads the target file,
//     appends the formatted entry (or applies a
//     theme declaration for the Themes section),
//     and writes it back. No index is maintained;
//     `ctx index <file>` projects one on demand.
//   - **[ValidateAndWrite](params)**: convenience
//     wrapper that runs [Validate] and then [Write]
//     when validation passes; this is the function
//     the CLI commands and the MCP handler actually
//     call.
//   - **[NeedsGitProvenance](entryType, section)**:
//     reports whether an entry stores or requires a
//     branch and commit, so a caller that resolves
//     them from git (the MCP handler) starts git only
//     for those entries.
//
// # Validation Rules
//
// Validation is presence checks only:
//
//   - **Content**: non-empty.
//   - **Provenance**: `--session-id`, `--branch`,
//     and `--commit` are required for tasks,
//     decisions, and learnings unless
//     `provenance_required` relaxes them in
//     `.ctxrc`.
//   - **Per-type fields**: a task names a section;
//     a decision carries context, rationale, and
//     consequence; a learning carries context,
//     lesson, and application.
//
// A theme declaration skips the per-type checks.
// Nothing here scans for secrets: a caller that
// writes text taken from untrusted sources redacts
// it first.
//
// # On-Disk Format
//
// Entries follow the canonical shape:
//
//	## [YYYY-MM-DD-HHMMSS] Title text here
//
//	Body paragraph(s)...
//
//	**Attribute**: value
//	**Attribute**: value
//
// Attributes are emitted in a fixed order so re-runs
// produce stable diffs.
//
// # Concurrency
//
// Single-process write assumption. Concurrent writes
// to the same file would race on the append; ctx
// CLI is single-process by design.
package entry
