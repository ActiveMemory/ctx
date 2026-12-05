//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

// Package pass orchestrates one executor-agnostic ctx dream run.
//
// Run normalizes options, validates the source scope (all, ideas, or
// sessions) before touching disk, resolves notebook and source paths,
// honors the opt-in and quiet-window trigger gate unless forced, and
// serializes execution under dreams/.lock via SafeTryLock.
//
// Under the lock, selectSources routes scanning by source scope:
// ideas/ files are selected by the discipline clock and bounded by
// --max, while project session traces run Phase A deterministic
// pre-distillation via engine.ScanAndSyncEpisodes. When both the ideas
// delta and actionable episode delta are empty, Run persists clean
// session fingerprints and short-circuits with zero LLM tokens spent.
//
// Otherwise Run formats the v2 executor prompt with the ideas delta,
// actionable episode delta, and historical --lookback digest paths,
// invokes the configured executor (writing dreams/.failed on failure),
// validates emitted proposals via validateRun, merges and persists
// dreams/state.json only after validation succeeds, and prints a short
// counts digest.
package pass
