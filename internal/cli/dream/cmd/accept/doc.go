//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

// Package accept wires the "ctx dream accept <id>" subcommand.
//
// It builds the cobra command and delegates to the dispose core
// logic, which loads the proposal by id and applies its recommended
// action through the engine. Mechanical actions complete there;
// generative ones complete from the --json-file draft (with optional
// --dry-run) or the --file artifact and are recorded only after that
// succeeds.
package accept
