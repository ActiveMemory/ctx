//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

// Package freehand generates and inspects the Microsoft FreeHand
// integration during `ctx setup freehand [--write]`.
//
// FreeHand reads AGENTS.md natively, discovers repo skills under
// `.freehand/skills/` as `/ctx-*` slash commands in trusted
// repositories, and runs global lifecycle hooks from
// `~/.freehand/config.json` (or `$FREEHAND_HOME/config.json`).
//
// # Deployment Steps
//
// [Deploy] performs four operations in sequence:
//  1. Global post_turn hook: atomically merges a ctx-owned
//     `post_turn` entry, which runs the ctx found on PATH, into
//     `$FREEHAND_HOME/config.json`. Only `hooks.post_turn` is
//     rewritten: user settings and foreign hooks keep their key
//     order, numbers, and string escapes in the one-space layout
//     FreeHand writes, and existing files keep their permissions
//     (new files are created 0600, a missing `$FREEHAND_HOME` 0700).
//     When ctx is not on PATH, and for malformed JSON, non-object
//     configs, and non-regular targets, the file is left untouched;
//     steps 2 and 3 still run, then [Deploy] returns the error.
//  2. AGENTS.md: marker-merges shared agent instructions via
//     core/agents.
//  3. Skills: deploys `.freehand/skills/<name>/SKILL.md` and
//     `references/` from the embedded Agent Skills mirror,
//     refreshing stale ctx-managed skills and leaving foreign
//     skills untouched.
//  4. Summary: prints the post-write summary and folder-trust
//     reminder, only when step 1 succeeded.
//
// # Detection
//
// [Detect] probes the local environment without mutating disk:
// whether `freehand` is on PATH, whether `hooks.post_turn` in
// `config.json` already contains a ctx-owned entry, whether
// `--write` could update `config.json` at all, and whether the
// current repository is marked trusted under `projects`.
package freehand
