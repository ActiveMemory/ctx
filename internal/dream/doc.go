//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

// Package dream is the executor-agnostic engine for the ctx-dream
// memory-consolidation feature. It owns the data contract — proposals,
// deterministic episode digests, per-source state, the append-only
// ledger — and the structural safety guards (WriteScope, Leak) that any
// executor must enforce.
//
// The dream only ever PROPOSES (Option B): nothing here writes canonical
// memory. Cognition (classify, ground, cluster, propose) runs in the
// ctx-dream skill under an executor (cron `claude -p` is the reference);
// this package provides the types, pre-distillation pipeline,
// persistence, and guards those passes build on, so a Claude Code hook
// and a raw-API loop enforce the same invariants. See specs/ctx-dream.md
// and specs/ctx-dream-session-distill.md.
//
// # Phase A: Deterministic Episode Pre-Distillation
//
// Before invoking an LLM executor on session traces, ScanAndSyncEpisodes
// resolves the home directory that redaction masks (failing closed
// before any transcript is read), discovers project sessions (via
// parser.FindSessionsForCWDFiltered behind dreams/sessions-index.json,
// which skips unchanged transcripts that held no session of this
// project, or an injected SessionFinder), keeps history a forked or
// continued session copied in the earlier session only, skips the
// dream's own executor sessions, active transcripts modified within
// the quiet_minutes window, transcripts it cannot stat (warned and
// retried next pass), and unchanged fingerprints in state.json, reads
// .context/journal/ once when there is anything to digest, and
// calls BuildEpisodeDigest to produce compact EpisodeDigest JSON files
// under gitignored dreams/episodes/. Extraction reads only typed user
// turns, filters benign boolean
// probes and healthy 1-step TDD loops, strips boilerplate and secrets
// via RedactEpisodeText, wraps raw transcript excerpts in
// delimiter-escaped envelopes via WrapUntrusted, and guards every digest
// write with WriteScope and Leak. Clean sessions record their
// fingerprints without creating digest files and lose any digest an
// earlier pass wrote.
//
// # Proposals, Guards, and Multi-Run Aggregation
//
// Proposal carries optional PatternKey and DraftHint fields for
// session-cluster proposals. FinalizeProposals assigns every ID when a
// run is validated: ProposalPatternID hashes the normalized
// pattern_key alone, so one ledger decision suppresses the pattern
// under any action as new sessions accumulate, and an ideas proposal
// hashes its canonical targets with their content hashes plus its
// status. It merges proposals that share an ID and drops each one that
// fails ProposalValid, cites a missing digest, or falls below the
// session threshold. SnapshotEvidence freezes the digests a kept
// proposal cites into its run directory and EvidenceSnapshots names
// those copies for review. SourceKnown validates dream source scopes.
// ProposalValid and Amend require a non-empty pattern_key for
// dreams/episodes/ targets and reject mechanical ideas-only actions
// (archive, mark-blog) on episode targets. Accept and Amend perform
// and record mechanical actions; a generative action (promote, merge,
// and promote-{learning,convention,decision,skill,task}) writes and
// records nothing. Its caller completes it from a confirmed draft or a
// finished artifact (SanitizeDraft, CheckArtifact) and only then calls
// Record, so the ledger never runs ahead of the canonical write.
// RunDirs, PendingAcrossRuns,
// and FindProposalAcrossRuns aggregate undecided proposals across the
// published run directories so ideas-only and session-only passes do
// not shadow one another: an unreadable run and an invalid proposal
// are skipped with a warning, the newest run wins per ID and per ideas
// target or pattern_key, and a proposal whose target is gone is
// hidden. Prune keeps that queue bounded: each pass removes run
// directories and episode digests older than dream.retention_days, so
// an undecided proposal expires with its run.
package dream
