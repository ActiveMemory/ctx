//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package catalog

import (
	steeringList "github.com/ActiveMemory/ctx/internal/cli/steering/cmd/list"
	steeringPreview "github.com/ActiveMemory/ctx/internal/cli/steering/cmd/preview"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	"github.com/ActiveMemory/ctx/internal/config/mcp/field"
	"github.com/ActiveMemory/ctx/internal/config/mcp/schema"
	"github.com/ActiveMemory/ctx/internal/config/mcp/tool"
	"github.com/ActiveMemory/ctx/internal/mcp/bridge"
)

// steering declares the read-only steering tools beside
// ctx_steering_get. Adding, initializing, and syncing steering
// files configure the machine's AI tools and are not exposed.
//
// Returns:
//   - []bridge.Tool: the steering list and preview tools
func steering() []bridge.Tool {
	return []bridge.Tool{
		{
			Name:     tool.SteeringList,
			DescKey:  text.DescKeyMCPToolSteeringListDesc,
			Cmd:      steeringList.Cmd,
			ReadOnly: true,
		},
		{
			Name:    tool.SteeringPreview,
			DescKey: text.DescKeyMCPToolSteeringPreviewDesc,
			Cmd:     steeringPreview.Cmd,
			Params: []bridge.Param{{
				Name: field.Prompt, Type: schema.String,
				DescKey:  text.DescKeyMCPToolPropSteeringPrompt,
				Required: true,
			}},
			ReadOnly: true,
		},
	}
}
