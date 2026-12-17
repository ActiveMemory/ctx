//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

// Package freehand centralizes constants for the Microsoft FreeHand
// integration: user home layout, global configuration keys, hook
// invocation tokens, and the journal transcript vocabulary parsed by
// the session importer.
//
// # Home Layout
//
// FreeHand keeps user state under $FREEHAND_HOME (default ~/.freehand):
//
//   - [FileConfig]: global JSON config holding lifecycle hooks and
//     per-repository trust entries
//   - [DirSessions]: per-session directories containing [FileSessionJSON],
//     [DirState]/[FileMetaJSON], [DirLog]/[FileJournalJSONL],
//     [DirLog]/[DirOutputs], [DirImages], and [DirSnapshotsGit]
//
// # Hooks & Plumbing
//
// FreeHand forbids repository-defined hooks for security; ctx merges an
// idempotent [KeyPostTurn] hook entry under [KeyHooks] in [FileConfig]
// pointing at `ctx system freehand-post-turn`. The command constants
// ([CmdSystem], [CmdFreeHandPostTurn]) and stdin limits ([MaxStdinBytes],
// [StdinReadTimeoutSec]) keep the setup deployer and the hook
// handler free of magic strings and numbers.
//
// # Transcript Vocabulary
//
// The Kind*, Tool*, Tag*, Actor*, Key*, and Fmt* constants describe the
// append-only JSONL records in [FileJournalJSONL] and the concise
// fallback notes produced when outputs are reclaimed by `freehand gc`
// or when the model edits its own transcript.
//
// # Upstream Version
//
// [TestedVersion] names the FreeHand release the parser was verified
// against. The Kind* constants cover every event kind that release
// writes, rendered or recognized; the parser skips any other kind with
// one warning per kind per process. Moving to a new FreeHand release
// means diffing its `journal(` writers and `export._timeline` against
// this one, classifying each new kind, and bumping [TestedVersion]
// together with the fixtures, tests, spec, and user docs.
//
// # Concurrency
//
// All exports are immutable. Safe for any access pattern.
package freehand
