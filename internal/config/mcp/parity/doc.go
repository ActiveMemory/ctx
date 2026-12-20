//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

// Package parity records how every ctx CLI command relates
// to the MCP server: which MCP tools cover it, or why it is
// deliberately left out.
//
// The MCP tool set fell behind the CLI once because nothing
// noticed a CLI command shipping without an MCP equivalent.
// This package is the ledger that makes the gap visible: the
// coverage test in internal/compliance walks the real command
// tree and fails for any visible, runnable command that is in
// neither [Covered] nor [Excluded], and for any entry that
// names a command or tool that no longer exists.
//
// # Key Declarations
//
//   - [Covered]: CLI command path to the MCP tools that
//     expose it. One command may back several tools
//     (`journal source` backs ctx_journal_source,
//     ctx_journal_get, and ctx_journal_search).
//   - [Excluded]: CLI command path to the reason it has no
//     MCP tool, one of the Reason constants.
//   - [MCPOnly]: MCP tools that have no CLI command: the
//     session lifecycle tools and the read-only tools the
//     handler package implements itself.
//
// # Adding a CLI Command
//
// A new command needs one line here. Either add an MCP tool
// for it (usually a declaration in
// internal/mcp/bridge/catalog) and list it in [Covered], or
// add it to [Excluded] with the Reason that applies. If no
// Reason applies, the command probably should be covered.
package parity
