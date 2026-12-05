//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

// Package review aggregates pending proposals across all dream run
// directories and renders them for a serendipity round.
//
// Run loads the append-only ledger and delegates to
// engine.PendingAcrossRuns, which scans every published run directory
// under dreams/ in chronological order, skips an unreadable run or an
// invalid proposal with a warning, lets the newest run win per proposal
// ID, ideas target and episode pattern_key, hides a proposal whose
// target is gone, and drops proposals already recorded in the ledger
// (dedup-against-seen). Each surviving proposal is
// rendered substance-forward: id, status, action, confidence, targets,
// the frozen copies of the episode digests it cites, evidence,
// rationale, and optional draft_hint preview.
package review
