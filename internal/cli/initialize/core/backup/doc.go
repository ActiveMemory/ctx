//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

// Package backup handles file backup during the ctx
// init pipeline.
//
// # Overview
//
// Before overwriting or rewriting an existing file, the
// init command copies it to a backup so the user can
// recover their previous content. Each run has one
// backup directory, [Dir]:
// .context/.backup-init-<UTC-ISO>/, created only when
// something is backed up. ctx init lists the pattern in
// .gitignore, so the backups are never committed by
// accident.
//
// # Behavior
//
// [WriteSnapshot] copies every context file and entry
// template ctx init --reset overwrites into the run's
// directory, keeping templates/.
//
// [File] copies one root file (AGENTS.md, CLAUDE.md,
// GETTING_STARTED.md) into the same directory as
// name.bak before init rewrites it, and reports the
// copy's path. The suffix keeps an agent that opens a
// file in that directory from loading an old CLAUDE.md
// or AGENTS.md as its instructions. ctx setup passes
// the directory when .context/ exists and none before
// ctx init has created it: the copy is then a
// timestamped name.<unix>.bak next to the file.
package backup
