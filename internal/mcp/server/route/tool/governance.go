//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package tool

import (
	cfgFmt "github.com/ActiveMemory/ctx/internal/config/fmt"
	"github.com/ActiveMemory/ctx/internal/config/mcp/field"
	"github.com/ActiveMemory/ctx/internal/entity"
	"github.com/ActiveMemory/ctx/internal/mcp/bridge/catalog"
	"github.com/ActiveMemory/ctx/internal/mcp/handler"
	"github.com/ActiveMemory/ctx/internal/mcp/proto"
)

// appendGovernance appends governance advisory warnings to a tool
// response. It modifies the response in-place by appending warning
// text to the first content item.
//
// Parameters:
//   - resp: the MCP response to augment
//   - toolName: name of the tool that was called
//   - d: runtime dependencies carrying the session state
func appendGovernance(
	resp *proto.Response, toolName string, d *entity.MCPDeps,
) {
	warning := handler.CheckGovernance(d, toolName)
	if warning == "" {
		return
	}
	result, ok := resp.Result.(proto.CallToolResult)
	if !ok || len(result.Content) == 0 {
		return
	}
	result.Content[0].Text += warning
	resp.Result = result
}

// structured reports whether a call to a bridged tool asked for
// machine-readable output: the tool declares a json or format
// argument and the call set it to JSON. Only a declared argument
// counts, so an undeclared one cannot be used to switch another
// tool's advisories off.
//
// Parameters:
//   - name: MCP tool name
//   - args: MCP tool arguments
//
// Returns:
//   - bool: true when the result is meant to be parsed
func structured(name string, args map[string]interface{}) bool {
	t, bridgedTool := catalog.Find(name)
	if !bridgedTool {
		return false
	}
	for _, p := range t.Params {
		switch p.Name {
		case field.JSON:
			if asJSON, _ := args[field.JSON].(bool); asJSON {
				return true
			}
		case field.Format:
			if format, _ := args[field.Format].(string); format ==
				cfgFmt.FormatJSON {
				return true
			}
		}
	}
	return false
}
