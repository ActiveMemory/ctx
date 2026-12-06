//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

// Package dream implements the "ctx dream" command: a gated,
// proposing memory-consolidation pass over the gitignored ideas/
// directory and project session traces distilled into dreams/episodes/.
//
// Invoked with no subcommand, it runs one executor-agnostic pass —
// validate source scope, acquire the lock, scan ideas/ by the
// discipline clock and/or deterministically pre-distill session traces,
// short-circuit on clean deltas, invoke the configured executor to
// classify, cluster, and ground deltas, validate the proposals written
// into the gitignored dreams/ notebook, persist state, and print a
// digest. It never autonomously mutates canonical memory.
//
// # Flags
//
//	--source all|ideas|sessions  source scope to consolidate
//	--lookback M                 historical episode digest lookback cap
//	--mode discipline            execution mode
//	--max N                      maximum delta items processed per pass
//	--budget STEPS               executor turn budget for the pass
//	--force                      bypass opt-in and quiet-window gating
//
// # Subcommands
//
//   - review: list pending proposals across runs for serendipity
//   - accept: accept a proposal's recommended disposition
//   - reject: reject a proposal (recorded; not re-surfaced)
//   - amend: accept a proposal with a different action
//
// Mechanical dispositions (archive, mark-blog, keep, reject) apply
// instantly and pass both structural guards before any write (archive
// and mark-blog are refused on dreams/episodes/ targets); generative
// ones (promote, merge, and promote-*) are recorded as intent and
// completed by /ctx-serendipity from the full source.
//
// # Subpackages
//
//	cmd/review: pending-proposal listing
//	cmd/accept, cmd/reject, cmd/amend: disposition primitives
//	core/paths: project-root, notebook, journal, and episodes resolution
//	core/pass: one executor-agnostic run
//	core/dispose: multi-run lookup and decision application
//	core/review: multi-run pending aggregation and rendering
package dream
