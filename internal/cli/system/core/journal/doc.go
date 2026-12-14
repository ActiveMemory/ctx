//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

// Package journal holds the **shared helpers** that the
// `checkjournal` hook calls when deciding whether to nudge
// the user about unimported or unenriched session entries.
//
// The package is the *measurement layer*; the hook decides
// when the numbers warrant a nudge.
//
// # Public Surface
//
//   - **[NewestMtime](dir)**: returns the modification
//     time of the most recently changed file in `dir`,
//     or zero time when the directory is empty/missing.
//     Used to compare the journal directory's freshness
//     to the raw-source directory.
//   - **[CountNewerFiles](dir, since)**: counts files
//     in `dir` modified strictly after `since`. The
//     hook calls this with the last-known-import
//     timestamp to surface "N new sessions to import".
//   - **[CountNewerAgyTranscripts](since)**: the
//     Antigravity counterpart; stats only each
//     conversation's canonical transcript.jsonl
//     instead of walking the brain tree.
//   - **[CountUnenriched](journalDir)**: counts entries
//     in `journalDir` that have not been enriched
//     (frontmatter `enriched: false` or missing).
//     Surfaces the "N entries waiting for enrichment"
//     nudge.
//   - **[CheckStage](path, stage)**: predicate; is
//     `path`'s frontmatter at or past `stage`?
//     [internal/journal/state] supplies the canonical
//     stage strings.
//   - **[MarkStage](path, stage)**: atomically updates
//     the frontmatter `stage:` field. Used by the
//     enrichment pipeline to advance an entry through
//     normalize → enrich → wrap.
//   - **[StartImport]()**: starts a detached
//     `ctx journal import --all --yes` in the current
//     directory with the running binary. The
//     Antigravity Stop hook (`session-event`) calls it
//     at the end of every turn.
//
// # Concurrency
//
// All functions are filesystem-bound and stateless.
// [MarkStage] uses the same atomic-rename pattern as
// the rest of the journal pipeline so a partial write
// never leaves an entry in an undefined state.
package journal
