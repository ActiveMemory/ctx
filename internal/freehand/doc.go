//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

// Package freehand holds the pure (cobra-free) helpers behind the
// Microsoft FreeHand integration.
//
// [Home] resolves the FreeHand home directory the way FreeHand
// itself does: `$FREEHAND_HOME` when set, used verbatim, otherwise
// `~/.freehand`. The setup deployer, the journal parser, and the
// `ctx system freehand-post-turn` hook resolve every FreeHand path
// through it, so they cannot disagree about where config.json and
// the sessions live.
package freehand
