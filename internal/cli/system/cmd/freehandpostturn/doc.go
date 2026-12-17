//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

// Package freehandpostturn implements the hidden
// "ctx system freehand-post-turn" cobra subcommand.
//
// FreeHand invokes the user-global post_turn hook configured in
// $FREEHAND_HOME/config.json after each completed interactive turn
// and pipes a JSON payload containing the session ID and working
// directory to stdin.
//
// # Behavior
//
// Without --session-id (hook mode) the command:
//
//   - Reads a bounded JSON payload from stdin with a timeout and exits
//     0 when stdin is empty, malformed, a TTY or names no session.
//   - Exits 0 without spawning a worker when the session has no
//     $FREEHAND_HOME/sessions/<id>/log/journal.jsonl.
//   - Walks upward in pure Go from the project recorded in the
//     session's session.json (else the payload working directory) to
//     the repository root containing .context/, stopping at the first
//     .git boundary so non-ctx repositories never match an outer
//     .context/ directory, and exits 0 when none is found.
//   - Spawns a detached `ctx system freehand-post-turn --session-id <id>`
//     worker anchored at that root with nil stdio so FreeHand's
//     temporary handles close immediately.
//
// With --session-id (worker mode) the command never reads stdin. It
// imports that one FreeHand session into the journal of the project
// in the working directory with the growth-aware plan of
// `ctx journal import --all`, which leaves locked and hand-edited
// entries as they are, and scans no other session or tool.
//
// # Flags
//
//	--session-id   FreeHand session to import (worker mode)
//
// # Output
//
// No stdout output in hook mode; the worker's stdout is the null
// device. Warnings go through the internal warning logger while
// preserving a zero exit status.
//
// # Delegation
//
// Payload decoding, root resolution, detached process spawning and
// the single-session import live in system/core/freehandpostturn.
package freehandpostturn
