//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

// Package review aggregates pending proposals across all dream run
// directories and renders them for a serendipity round.
//
// Run loads the append-only ledger and delegates to
// engine.PendingAcrossRuns, which scans every per-run directory under
// dreams/ in chronological order, drops proposals already recorded in
// the ledger (dedup-against-seen), and lets the newest run win when a
// proposal ID appears more than once. Each surviving proposal is
// rendered substance-forward — id, status, action, confidence, targets,
// evidence, rationale, and optional draft_hint preview.
package review
