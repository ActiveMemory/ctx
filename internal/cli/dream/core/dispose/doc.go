//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

// Package dispose resolves a proposal by id across all dream run
// directories via engine.FindProposalAcrossRuns (newest run wins) and
// applies a review decision through the engine: accept, reject, or
// amend.
//
// Mechanical dispositions (archive, mark-blog, keep, reject) complete
// here and pass both structural guards in the engine before any write;
// amending a dreams/episodes/ proposal to a mechanical ideas-only
// action (archive or mark-blog) is rejected without touching disk.
// Generative dispositions (promote, merge, and every promote-* action)
// record accepted intent in dreams/ledger.md and defer canonical
// authoring to /ctx-serendipity.
package dispose
