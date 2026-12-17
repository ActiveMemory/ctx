//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

// Package write implements `ctx handover write <title>`.
//
// Required flags: --summary, --next (placeholder values
// rejected at the CLI layer per Phase SK).
// Execution-brief flags: --facts, --verified, --dead-ends
// (optional and written verbatim; each omitted one is named
// in a warning on stderr).
// Optional flags: --highlights, --open-questions, --commit,
// --no-fold.
package write
