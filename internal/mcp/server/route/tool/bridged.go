//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package tool

import (
	"encoding/json"

	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	"github.com/ActiveMemory/ctx/internal/config/mcp/cfg"
	"github.com/ActiveMemory/ctx/internal/config/mcp/field"
	"github.com/ActiveMemory/ctx/internal/config/mcp/tool"
	"github.com/ActiveMemory/ctx/internal/entity"
	"github.com/ActiveMemory/ctx/internal/mcp/bridge"
	"github.com/ActiveMemory/ctx/internal/mcp/bridge/catalog"
	"github.com/ActiveMemory/ctx/internal/mcp/handler"
	"github.com/ActiveMemory/ctx/internal/mcp/proto"
	"github.com/ActiveMemory/ctx/internal/mcp/server/out"
	"github.com/ActiveMemory/ctx/internal/sanitize"
)

// bridged runs a tool that maps to a CLI command through the
// command bridge and records its effect on session governance.
// Only a call that succeeded counts, and a dry run is not a
// write: the persist nudge must not be reset by a write that did
// not happen.
//
// ctx_journal_import switches to its detached declaration when it
// is asked to import every session for real: that run can outlive
// a tool call, so it is started in the background.
//
// Parameters:
//   - d: runtime dependencies
//   - id: JSON-RPC request ID
//   - name: MCP tool name
//   - args: MCP tool arguments
//
// Returns:
//   - *proto.Response: the command's output or its error; nil when
//     no bridged tool has that name
func bridged(
	d *entity.MCPDeps, id json.RawMessage,
	name string, args map[string]interface{},
) *proto.Response {
	t, ok := catalog.Find(name)
	if !ok {
		return nil
	}
	if name == tool.JournalImport {
		all, _ := args[field.All].(bool)
		dryRun, _ := args[field.DryRun].(bool)
		if all && !dryRun {
			t = catalog.JournalImportAll()
		}
	}

	result, callErr := bridge.Call(d, t, args)
	if callErr == nil {
		dryRun, _ := args[field.DryRun].(bool)
		if t.Writes && !dryRun {
			d.Session.RecordContextWrite()
		}
		if t.Loads {
			d.Session.RecordContextLoaded()
		}
	}
	return out.ToolResult(id, result, callErr)
}

// native runs a read-only tool that has no CLI command and is
// implemented in the handler package.
//
// Parameters:
//   - d: runtime dependencies
//   - id: JSON-RPC request ID
//   - name: MCP tool name
//   - args: MCP tool arguments
//
// Returns:
//   - *proto.Response: the tool result or error; nil when no
//     native tool has that name
func native(
	d *entity.MCPDeps, id json.RawMessage,
	name string, args map[string]interface{},
) *proto.Response {
	switch name {
	case tool.DreamStatus:
		return out.Call(id, func() (string, error) {
			return handler.DreamStatus(d)
		})
	case tool.HandoverLatest:
		return out.Call(id, func() (string, error) {
			return handler.HandoverLatest(d)
		})
	case tool.HandoverList:
		return out.Call(id, func() (string, error) {
			return handler.HandoverList(d)
		})
	case tool.KBTopics:
		return out.Call(id, func() (string, error) {
			return handler.KBTopics(d)
		})
	case tool.KBRead:
		topic, _ := args[field.Topic].(string)
		topic = sanitize.Reflect(topic, cfg.MaxNameLen)
		return out.Call(id, func() (string, error) {
			return handler.KBRead(d, topic)
		})
	case tool.KBSearch:
		query, _ := args[field.Query].(string)
		if query == "" {
			return out.ToolError(
				id, desc.Text(text.DescKeyMCPErrQueryRequired),
			)
		}
		query = sanitize.Reflect(query, cfg.MaxQueryLen)
		return out.Call(id, func() (string, error) {
			return handler.KBSearch(d, query)
		})
	case tool.SkillGet:
		skillName, _ := args[field.Name].(string)
		skillName = sanitize.Reflect(skillName, cfg.MaxNameLen)
		return out.Call(id, func() (string, error) {
			return handler.SkillGet(d, skillName)
		})
	}
	return nil
}
