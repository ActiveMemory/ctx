//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

// Package freehandpostturn implements the core logic for the hidden
// "ctx system freehand-post-turn" FreeHand hook endpoint.
//
// FreeHand invokes the global post_turn hook after each completed
// interactive turn and pipes a JSON payload naming the session and
// its working directory to stdin. [Run] spawns a detached
// `ctx system freehand-post-turn --session-id <id>` worker only when that
// session's `log/journal.jsonl` exists and its repository holds a
// .context/ directory: FreeHand hooks are user-global across all
// repositories. The worker runs [ImportSession], which imports that
// one session into the project journal and scans nothing else.
//
// The repository is the `"project"` recorded in the session's
// `session.json` (the real root for worktree sessions), else the
// payload working directory, else the process working directory.
// Resolution walks upward in pure Go and stops at the first git
// repository boundary so non-ctx repositories nested inside a
// workspace never match an outer .context/ directory.
//
// All error paths honor the observational hook contract: stdin read
// timeouts, malformed JSON, unsafe session IDs, missing .context/,
// child spawn errors and import failures never fail the hook or
// return a non-zero exit code.
package freehandpostturn
