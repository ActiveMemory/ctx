//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package dispose

// Options carries the accept and amend flags.
//
// Fields:
//   - Note: optional human note recorded in the ledger
//   - JSONFile: draft that completes promote-learning,
//     promote-decision, promote-convention, or promote-task, in the
//     ctx <noun> add --json-file shape
//   - File: finished artifact that completes promote, promote-skill,
//     or merge
//   - DryRun: print the entry the draft would add; write and record
//     nothing
type Options struct {
	Note     string
	JSONFile string
	File     string
	DryRun   bool
}
