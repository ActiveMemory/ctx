//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

// Package extract pulls structured items from context
// file content for inclusion in agent context packets.
//
// # Bullet Extraction
//
// [BulletItems] parses Markdown content and returns up
// to a caller-specified limit of bullet list items. It
// strips the "- " prefix, skips empty items and lines
// that start with "#" (headers). The regex pattern comes
// from config/regex.BulletItem.
//
// # Checkbox Extraction
//
// [CheckboxItems] extracts text from both checked and
// unchecked Markdown checkbox items ("- [x]" and
// "- [ ]"). It applies config/regex.Task to one line at
// a time and uses task.Content for field extraction. A
// wrapped item keeps its continuation lines, joined with
// single spaces: lines indented deeper than its dash,
// and lazy continuation lines at any indent. A blank
// line ends it, and so does a line at or left of the
// dash that opens a new block (config/regex.BlockStart:
// heading, block quote, list item, code fence, thematic
// break, HTML). Lines inside an HTML comment block
// (<!-- ... -->) are skipped, so a rule commented out
// is not extracted; a comment that opens at or left of
// the dash ends the item like the other block starts.
//
// # Unchecked Task Filtering
//
// [UncheckedTasks] returns only pending tasks (those
// matching "- [ ]") with the checkbox prefix preserved
// for display. It applies regex.TaskMultiline to the
// whole file and keeps the first line of each task;
// task.Pending filters.
//
// # Context-Aware Helpers
//
// Two convenience functions operate on a loaded Context:
//
//   - [ActiveTasks] extracts unchecked tasks from the
//     TASKS.md file in the context.
//   - [ConstitutionRules] extracts checkbox items from
//     CONSTITUTION.md for inclusion as inviolable rules.
//
// Both return nil when the target file is absent.
//
// # Data Flow
//
// The budget subpackage calls these functions to populate
// individual sections of the context packet. BulletItems
// feeds into decisions, learnings, and conventions.
// ActiveTasks feeds into the tasks section. Constitution
// rules are emitted first as hard constraints.
package extract
