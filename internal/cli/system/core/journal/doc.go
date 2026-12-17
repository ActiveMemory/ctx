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
//   - **[NewestMtime](dir, ext)**: returns the mtime
//     (Unix seconds) of the newest file with extension
//     `ext` directly in `dir`, or 0 when there is none.
//     The hook uses it for the newest journal entry.
//   - **[CountNewerFiles](dir, ext, refTime)**: resolves a
//     symlinked `dir` first and counts files with extension
//     `ext` beneath it modified strictly after `refTime`,
//     skipping `subagents/` directories and Codex sub-agent
//     rollouts ([parser.IsSubagentTranscript]) as the journal
//     parser does. The hook passes the mtime of the newest
//     journal entry to surface "N new sessions to import".
//   - **[CountNewerAgyTranscripts](refTime)**: the
//     Antigravity counterpart; stats only each
//     conversation's canonical transcript.jsonl
//     instead of walking the brain tree.
//   - **[CountUnenriched](dir)**: counts journal `.md`
//     files in `dir` that have no enriched date in the
//     journal state file. Surfaces the "N entries
//     waiting for enrichment" nudge.
//   - **[CheckStage](filename, stage)**: reads the
//     value of a processing stage for a journal file
//     from the journal state; [internal/journal/state]
//     supplies the canonical stage names.
//   - **[MarkStage](filename, stage)**: sets a
//     processing stage for a journal file and saves
//     the journal state. Both back
//     `ctx system mark-journal`.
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
