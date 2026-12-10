//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

// Package confirm reads the y/N answers of the ctx init
// prompts.
//
// # Overview
//
// One init run can ask up to three questions in a row:
// the --reset confirmation, then the AGENTS.md and the
// CLAUDE.md merge prompts. Answers piped or redirected
// into the command arrive together, so every prompt must
// read from one shared buffer.
//
// # Behavior
//
// [Yes] reads one line from the command's input stream
// and reports whether it is "y" or "yes". Its first call
// installs a bufio.Reader on the command with SetIn; later
// calls reuse it, so no answer is buffered by a reader
// that is then dropped.
package confirm
