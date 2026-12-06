//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

// Package paths resolves the ctx dream working locations from the
// cwd-anchored project root into a Resolved bundle: Root (parent of
// .context, by contract), Dreams (the gitignored dreams/ notebook),
// Ideas (the ideas/ source directory), Journal (the .context/journal/
// enrichment directory), and Episodes (the gitignored dreams/episodes/
// digest directory). Resolution is pure path computation — it does not
// create directories or read their contents, leaving those side effects
// to the caller.
package paths
