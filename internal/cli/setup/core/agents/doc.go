//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

// Package agents deploys AGENTS.md for universal agent
// instructions during project setup.
//
// AGENTS.md provides baseline instructions that any AI
// coding agent can follow, regardless of vendor. This
// ensures consistent behavior across tools like Claude
// Code, Cursor, Cline, and Kiro.
//
// # Deploy Algorithm
//
// [Deploy] rejects a symlinked or non-regular AGENTS.md,
// then hands the file to the ctx init writer
// (initialize/core/agents.HandleMd) without a prompt
// and without a refresh, so setup and init produce the
// same file:
//
//  1. If the file exists and contains the ctx:agents
//     marker, it is left alone; an outdated ctx block
//     gets a notice to run ctx init --merge.
//  2. If the file exists without the marker, it is
//     backed up and the marked ctx block is inserted
//     after its H1. The backup goes to ctx init's
//     gitignored .context/.backup-init-*/ when
//     .context/ exists, next to the file otherwise.
//  3. If the file does not exist, it is created from
//     the embedded template.
//
// # Data Flow
//
// ctx setup agents, codex, copilot, opencode and pi with
// --write call [Deploy]; ctx init calls the same writer
// directly. Deploy adds the AGENTS.md summary after
// creating the file.
package agents
