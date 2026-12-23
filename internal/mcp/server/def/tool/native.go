//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package tool

import (
	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	"github.com/ActiveMemory/ctx/internal/config/mcp/field"
	"github.com/ActiveMemory/ctx/internal/config/mcp/schema"
	cfgMcpTool "github.com/ActiveMemory/ctx/internal/config/mcp/tool"
	"github.com/ActiveMemory/ctx/internal/mcp/proto"
)

// Native returns the definitions of the read-only tools that have
// no CLI command to run: each reads files ctx already maintains
// (the dream notebook, handovers, the knowledge base, installed
// skills) and is implemented in the handler package.
//
// Returns:
//   - []proto.Tool: the native read-only tool definitions
func Native() []proto.Tool {
	readOnly := &proto.ToolAnnotations{ReadOnlyHint: true}
	return []proto.Tool{
		{
			Name: cfgMcpTool.DreamStatus,
			Description: desc.Text(
				text.DescKeyMCPToolDreamStatusDesc),
			InputSchema: proto.InputSchema{Type: schema.Object},
			Annotations: readOnly,
		},
		{
			Name: cfgMcpTool.HandoverLatest,
			Description: desc.Text(
				text.DescKeyMCPToolHandoverLatestDesc),
			InputSchema: proto.InputSchema{Type: schema.Object},
			Annotations: readOnly,
		},
		{
			Name: cfgMcpTool.HandoverList,
			Description: desc.Text(
				text.DescKeyMCPToolHandoverListDesc),
			InputSchema: proto.InputSchema{Type: schema.Object},
			Annotations: readOnly,
		},
		{
			Name: cfgMcpTool.KBTopics,
			Description: desc.Text(
				text.DescKeyMCPToolKBTopicsDesc),
			InputSchema: proto.InputSchema{Type: schema.Object},
			Annotations: readOnly,
		},
		{
			Name: cfgMcpTool.KBRead,
			Description: desc.Text(
				text.DescKeyMCPToolKBReadDesc),
			InputSchema: proto.InputSchema{
				Type: schema.Object,
				Properties: map[string]proto.Property{
					field.Topic: {
						Type: schema.String,
						Description: desc.Text(
							text.DescKeyMCPToolPropKBTopic),
					},
				},
			},
			Annotations: readOnly,
		},
		{
			Name: cfgMcpTool.KBSearch,
			Description: desc.Text(
				text.DescKeyMCPToolKBSearchDesc),
			InputSchema: proto.InputSchema{
				Type: schema.Object,
				Properties: map[string]proto.Property{
					field.Query: {
						Type: schema.String,
						Description: desc.Text(
							text.DescKeyMCPToolPropKBQuery),
					},
				},
				Required: []string{field.Query},
			},
			Annotations: readOnly,
		},
		{
			Name: cfgMcpTool.SkillGet,
			Description: desc.Text(
				text.DescKeyMCPToolSkillGetDesc),
			InputSchema: proto.InputSchema{
				Type: schema.Object,
				Properties: map[string]proto.Property{
					field.Name: {
						Type: schema.String,
						Description: desc.Text(
							text.DescKeyMCPToolPropSkillName),
					},
				},
				Required: []string{field.Name},
			},
			Annotations: readOnly,
		},
	}
}
