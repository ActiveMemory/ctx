//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

// Package catalog declares the MCP tools that run a ctx CLI
// command through the command bridge.
//
// Each declaration is a [bridge.Tool]: the MCP tool name, the
// constructor of the cobra command it runs, and the mapping
// from MCP arguments to that command's flags and positional
// arguments. This is the only package that imports the CLI
// command packages on the MCP side, which keeps the bridge
// mechanism itself free of them.
//
// # Layout
//
// [Tools] returns every declaration, grouped by area in the
// order clients list them. Each area has its own file (agent,
// context, dream, handover, kb, skill, memory, connection,
// journal, provenance, diagnostics, remind, task, steering)
// holding one unexported function that returns that area's
// tools. [Find] looks a tool up by name for dispatch.
//
// # Adding a Tool
//
// Add a declaration to the area file, add its name to
// internal/config/mcp/tool, its texts to the mcp.yaml asset,
// and its command path to internal/config/mcp/parity. The
// catalog tests then check that every declared flag exists on
// the command with a matching type and that the positionals
// satisfy the command's argument validator, so a CLI flag
// rename fails a test instead of a tool call.
//
// # Special Cases
//
//   - ctx_dream_run is Detached: a pass runs for minutes.
//   - [JournalImportAll] is the detached variant that
//     ctx_journal_import switches to for a full import.
//   - ctx_memory_status replaces the command's run step with
//     the non-exiting report, because the CLI step exits the
//     process on drift.
//   - ctx_agent passes --cooldown=0 on every call.
//   - The dream tools take a draft inline (draft) as well as
//     by path (json_file); the inline form is staged under
//     dreams/drafts/ by stageDraft.
//   - Every argument that names a file is InProject.
//   - The tools that call a hub carry a Timeout.
//
// See specs/mcp-cli-parity.md.
package catalog
