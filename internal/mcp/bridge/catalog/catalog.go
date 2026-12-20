//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package catalog

import (
	cfgJournal "github.com/ActiveMemory/ctx/internal/config/journal"
	"github.com/ActiveMemory/ctx/internal/mcp/bridge"
)

// Tools returns every MCP tool that runs a ctx CLI command
// through the command bridge, grouped by area in the order they
// are listed to clients.
//
// Returns:
//   - []bridge.Tool: the bridged tool declarations
func Tools() []bridge.Tool {
	var tools []bridge.Tool
	for _, area := range [][]bridge.Tool{
		agent(), context(), dream(), handover(), kb(), skill(),
		memory(), connection(), journal(), provenance(),
		diagnostics(), remind(), task(), steering(),
	} {
		tools = append(tools, area...)
	}
	return tools
}

// Find returns the bridged tool with the given MCP name.
//
// Parameters:
//   - name: MCP tool name from a tools/call request
//
// Returns:
//   - bridge.Tool: the declaration, zero when not found
//   - bool: true when a bridged tool has that name
func Find(name string) (bridge.Tool, bool) {
	for _, t := range Tools() {
		if t.Name == name {
			return t, true
		}
	}
	return bridge.Tool{}, false
}

// JournalImportAll returns the declaration ctx_journal_import
// runs under when asked to import every session for real: the
// same tool, started as a detached `ctx journal import` because
// a full import can outlive any client timeout.
//
// Returns:
//   - bridge.Tool: the detached variant of ctx_journal_import
func JournalImportAll() bridge.Tool {
	t := journalImport()
	t.Detached = []string{cfgJournal.ArgJournal, cfgJournal.ArgImport}
	return t
}
