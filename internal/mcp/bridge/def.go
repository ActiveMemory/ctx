//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package bridge

import (
	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	"github.com/ActiveMemory/ctx/internal/config/mcp/schema"
	"github.com/ActiveMemory/ctx/internal/mcp/proto"
)

// Def builds the MCP tool definition for a bridged tool: its
// description, a JSON Schema generated from its parameters, and
// its annotations.
//
// A tool that is not read-only always states destructiveHint,
// true or false: MCP reads an omitted hint as true, so leaving it
// out would mark every writing tool as destructive.
//
// Parameters:
//   - t: the tool declaration
//
// Returns:
//   - proto.Tool: definition for the tools/list response
func Def(t Tool) proto.Tool {
	input := proto.InputSchema{Type: schema.Object}
	if len(t.Params) > 0 {
		input.Properties = make(
			map[string]proto.Property, len(t.Params),
		)
	}
	for _, p := range t.Params {
		input.Properties[p.Name] = proto.Property{
			Type:        p.Type,
			Description: desc.Text(p.DescKey),
			Enum:        p.Enum,
		}
		if p.Required {
			input.Required = append(input.Required, p.Name)
		}
	}
	annotations := &proto.ToolAnnotations{
		ReadOnlyHint:   t.ReadOnly,
		IdempotentHint: t.Idempotent,
	}
	if !t.ReadOnly {
		destructive := t.Destructive
		annotations.DestructiveHint = &destructive
	}
	return proto.Tool{
		Name:        t.Name,
		Description: desc.Text(t.DescKey),
		InputSchema: input,
		Annotations: annotations,
	}
}
