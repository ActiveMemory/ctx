//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

// Package dream holds configuration constants and lookup tables for the
// ctx-dream memory-consolidation feature: execution modes, source
// scopes (SourceAll, SourceIdeas, SourceSessions), proposal status and
// action enums, confidence levels, per-source state statuses, ledger
// disposition decisions, and the dreams/ notebook file names.
//
// For v2 session-trace distillation, this package defines the three
// episode proposal statuses (recurring-trap, recurring-workflow,
// tooling-gap), the five generative ActionPromote* actions
// (ActionPromoteLearning, ActionPromoteConvention,
// ActionPromoteDecision, ActionPromoteSkill, ActionPromoteTask),
// numeric and layout defaults (DefaultLookback, DefaultRetentionDays,
// DirEpisodes, DirDrafts, DirStaging, MaxSnippetBytes, SnippetElision),
// untrusted data envelope delimiters (UntrustedOpen, UntrustedClose,
// UntrustedEscapedClose, UntrustedCloseMarker), redaction placeholder
// tokens, and deterministic episode filter and verification tables.
// Compiled episode regexes live in internal/config/regex.
//
// These are structural constants and static tables only — no logic. The
// dream engine lives in internal/dream; the CLI in internal/cli/dream.
// Top-level directory names (dreams, ideas, specs, done) live in
// internal/config/dir.
package dream
