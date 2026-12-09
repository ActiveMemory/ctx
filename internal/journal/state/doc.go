//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

// Package state manages the **journal processing state**
// stored in `.context/journal/.state.json`, a denormalized
// JSON index that tracks, for each raw session source, where
// it is in the import → normalize → enrich → wrap pipeline
// and whether it is locked against re-import.
//
// # Why an External State File
//
// The original design embedded markers in the journal files
// themselves (`<!-- normalized: ... -->`, etc.). That broke
// when a journal entry's body legitimately contained one of
// those marker strings; the parser saw a false positive and
// concluded the entry had been processed when it had not.
//
// Moving state out of the file body fixes the false-positive
// problem and gives the importer a fast index it can scan
// without parsing every entry.
//
// # The State File Shape
//
// `.state.json` is a `map[sourceID]Record` where each
// [Record] tracks:
//
//   - **stage**: current pipeline stage (one of
//     [ValidStages]: imported, normalized, enriched,
//     wrapped, indexed).
//   - **locked**: true when the entry is protected
//     from re-import regeneration.
//   - **part**: for multipart entries, which part this
//     record refers to.
//   - **filename**: the on-disk filename the importer
//     produced for this source.
//
// # Public Surface
//
//   - **[Load](journalDir)**: reads `.state.json` and
//     returns the deserialized map. Returns an empty
//     map (not an error) when the file is missing;
//     fresh projects have no state yet.
//   - **[ValidStages]**: canonical stage names in
//     pipeline order. Stage advancement is forward-only
//     in normal flow; re-import (`--regenerate`) resets
//     to "imported".
//
// # Sync With Frontmatter
//
// Frontmatter is the source of truth for `locked:`; the
// state file is a denormalized cache. `ctx journal sync`
// reconciles drift between the two so users who edit
// frontmatter directly see the importer respect the
// change on next run.
//
// # Concurrency
//
// File reads are scoped per call. [State.Save] writes a
// unique temp file in the journal directory, syncs it,
// and renames it over `.state.json`, so concurrent
// writers never share a temp file and a reader sees the
// previous or the new document, never a torn one. On
// Windows a [Load] that overlaps the rename can fail
// with a sharing violation; it never returns a partial
// document.
// This package does not serialize writers: when two
// processes load, modify, and save, the later save wins.
// The importer serializes its own runs: it holds the
// .import.lock file in the journal directory from [Load]
// to [State.Save], so a second import cannot save state
// it loaded before the first one saved. On Windows the
// rename can fail while another process renames or reads
// the file; Save then returns the error and the previous
// document stays in place.
package state
