//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

// Package dispose resolves a proposal by id across all dream run
// directories via engine.FindProposalAcrossRuns, which returns only a
// live proposal (the newest copy of the id, not superseded by a newer
// run, its targets present), and applies a review decision through the
// engine: accept, reject, or amend. An id dreams/ledger.md already
// records is refused before any run is read, so a decided proposal is
// never dispositioned twice, also after its run is pruned.
//
// Mechanical dispositions (archive, mark-blog, keep, reject) complete
// here and pass both structural guards in the engine before any write;
// amending a dreams/episodes/ proposal to a mechanical ideas-only
// action (archive or mark-blog) is rejected without touching disk.
// Generative dispositions write a tracked file, so they complete here
// before dreams/ledger.md records them: promote-learning,
// promote-decision, promote-convention, and promote-task add the
// entry a --json-file draft describes, after redacting every field
// and applying the ctx <noun> add checks (--dry-run prints the entry
// and writes and records nothing); promote, promote-skill, and merge
// take a finished artifact with --file that must fit the action. A
// generative disposition without either is refused, and completion
// flags that do not fit the action are refused before the engine
// runs.
package dispose
