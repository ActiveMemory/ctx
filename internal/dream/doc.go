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
// discovers project sessions (via parser.FindSessionsForCWD or an
// injected SessionFinder), skips active transcripts modified within the
// quiet_minutes window and unchanged fingerprints in state.json, and
// calls BuildEpisodeDigest to produce compact EpisodeDigest JSON files
// under gitignored dreams/episodes/. Extraction filters benign boolean
// probes and healthy 1-step TDD loops, strips boilerplate and secrets
// via RedactEpisodeText, wraps raw transcript excerpts in
// delimiter-escaped envelopes via WrapUntrusted, and guards every digest
// write with WriteScope and Leak. Clean sessions record their
// fingerprints without creating digest files.
//
// # Proposals, Guards, and Multi-Run Aggregation
//
// Proposal carries optional PatternKey and DraftHint fields for
// session-cluster proposals; ProposalPatternID hashes normalized
// pattern_key plus action for stable ledger suppression as new sessions
// accumulate, and SourceKnown validates dream source scopes.
// ProposalValid and Amend require a non-empty pattern_key for
// dreams/episodes/ targets and reject mechanical ideas-only actions
// (archive, mark-blog) on episode targets. All generative promotion
// actions (promote, merge, and promote-{learning,convention,decision,
// skill,task}) record accepted intent in dreams/ledger.md and defer
// canonical authoring to /ctx-serendipity. RunDirs, PendingAcrossRuns,
// and FindProposalAcrossRuns aggregate undecided proposals across run
// directories (newest run wins on ID collision) so ideas-only and
// session-only passes do not shadow one another.
package dream
