//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

// Package dream provides terminal output for the ctx-dream commands
// (ctx dream, dream review, dream accept/reject/amend).
//
// All user-facing strings route through this package so the audit's
// no-cmd.Print-outside-write rule holds. Output is substance-forward:
// the review renders each proposal's id, targets, the frozen copies
// of the episode digests it cites, status, action, evidence,
// confidence, rationale, and optional draft_hint, with the three
// executor-written free-text fields (evidence, rationale, draft_hint)
// inside the untrusted envelope and stripped of control characters;
// the run pass prints a short counts digest; the dispositions confirm
// the action recorded; and a dry run previews the entry a draft would
// add, without writing or recording it.
package dream
