//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

// Package plan builds the import plan for journal import
// operations.
//
// When the user runs "ctx journal source", sessions must
// be matched against existing journal files to decide
// what to create, regenerate, skip, or rename. [Import]
// plans without writing any files; [Rename] applies a
// planned rename.
//
// # Import Function
//
// [Import] accepts a list of sessions, the journal
// output directory, an index mapping session IDs to
// existing filenames, the journal processing state,
// import flags, and a flag indicating single-session
// mode.
//
// # Planning Algorithm
//
// For each session, Import:
//
//  1. Filters out empty messages (no text, tool uses,
//     or tool results).
//  2. Splits long sessions into multiple parts using
//     MaxMessagesPerPart from the journal config.
//  3. Resolves a title-based slug by checking the
//     existing file for a frontmatter title, falling
//     back to slug generation. A filename another
//     session already holds (in the index or earlier
//     in the batch) takes the full session ID instead
//     of its short prefix.
//  4. Detects renames when an old slug differs from
//     the new one, recording a RenameOp. The rename is
//     applied later, so step 5 judges each part by the
//     file under its old name and targets the new one.
//  5. Assigns each part an action: ActionNew for files
//     that do not exist, ActionLocked for entries
//     locked in state or frontmatter, ActionRegenerate
//     when forced by flags (RegenCount) or when the
//     source transcript changed since the last import
//     (GrownCount; RegenCount when the same transcript
//     shrank, a rewrite), ActionForeignEdit when a
//     changed source meets an entry edited outside ctx,
//     or ActionSkip otherwise.
//  6. After a switch to another source transcript,
//     plans ActionRemove for parts past the new part
//     count that ctx still owns (RemoveCount).
//
// The result is an ImportPlan containing all FileAction
// items, RenameOps, and counters (NewCount, GrownCount,
// LockedCount, RegenCount, SkipCount, RemoveCount).
//
// # Rename Function
//
// [Rename] moves an entry's part files and, for each part
// that moved or was absent on disk, its state entry to the
// new name. Moving the files rewrites the links between
// renamed parts, so each such part whose body was still
// ctx's last write gets the hash of its rewritten body; a
// part whose move fails keeps its state under the old name.
//
// # Connection to Other Layers
//
// The cmd/journal package calls [Import] and then hands
// the plan to the write/journal package for execution.
// Locked entries are never overwritten; frontmatter
// locks are promoted to persistent state so future
// operations skip re-parsing.
package plan
