//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

// Package pass orchestrates one executor-agnostic ctx dream run.
//
// Run normalizes options, validates the source scope (ideas, sessions,
// or all) before touching disk, resolves notebook and source paths,
// honors the opt-in and quiet-window trigger gate unless forced, and
// serializes execution under an OS lock on dreams/.lock via
// SafeLockFile. The OS drops the lock if the pass dies, so a killed
// pass never blocks the next one. The default scope is ideas; session
// traces are read only when the scope names them, and forcing never
// widens it.
//
// Under the lock, Run first prunes run directories and episode digests
// older than dream.retention_days with engine.Prune; a prune failure
// only warns. selectSources then routes scanning by source scope:
// ideas/ files are selected by the discipline clock, while project
// session traces run Phase A deterministic pre-distillation via
// engine.ScanAndSyncEpisodes, which skips the dream's own executor
// sessions. --max bounds the combined delta: ideas/ first, sessions
// get the remainder. When both the ideas delta and actionable episode
// delta are empty, Run persists clean session fingerprints and
// short-circuits with zero LLM tokens spent.
//
// Otherwise Run creates the staging directory dreams/staging/<ts>/,
// stages the ctx-dream skill into it, formats the v2 executor prompt
// with the staged skill path, the ideas delta, actionable episode
// delta, and historical --lookback digest paths, and invokes the
// configured executor. The executor gets only the Read, Grep, Glob,
// and Write tools in dontAsk permission mode, with writes approved
// only under the staging directory and no MCP servers; the same flags
// go to a custom dream.executor. Go snapshots git status and HEAD
// outside the staging directory before and after the executor, so any
// repository change fails the pass whatever the executor is.
// validateRun finalizes the emitted proposals with
// engine.FinalizeProposals: ctx dream assigns every ID, merges
// proposals that share one, and drops each proposal that is invalid,
// cites a missing digest, or falls below the session threshold, with
// a printed reason, into proposals.invalid.json. It then freezes the
// digests each kept proposal cites into the run's episodes/ folder and
// rewrites proposals.json with the kept proposals. Run then publishes
// the run by renaming the staging directory to dreams/<ts>/, so review
// never lists a run before it is validated. An executor failure, a
// repository change, a missing or unreadable proposals.json, a digest
// that cannot be frozen, or a failed publish goes through failRun:
// dreams/.failed is written and the staging directory moves to
// dreams/failed/<ts>/, with state untouched.
// Otherwise Run merges and persists dreams/state.json, clears the
// failmark, and prints a short counts digest.
package pass
