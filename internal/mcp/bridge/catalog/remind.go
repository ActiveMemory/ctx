//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package catalog

import (
	remindAdd "github.com/ActiveMemory/ctx/internal/cli/remind/cmd/add"
	remindDismiss "github.com/ActiveMemory/ctx/internal/cli/remind/cmd/dismiss"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	cFlag "github.com/ActiveMemory/ctx/internal/config/flag"
	"github.com/ActiveMemory/ctx/internal/config/mcp/cfg"
	"github.com/ActiveMemory/ctx/internal/config/mcp/field"
	"github.com/ActiveMemory/ctx/internal/config/mcp/schema"
	"github.com/ActiveMemory/ctx/internal/config/mcp/tool"
	"github.com/ActiveMemory/ctx/internal/mcp/bridge"
)

// remind declares the reminder tools that complete ctx_remind,
// which only lists.
//
// Returns:
//   - []bridge.Tool: the reminder add and dismiss tools
func remind() []bridge.Tool {
	return []bridge.Tool{
		{
			Name:    tool.RemindAdd,
			DescKey: text.DescKeyMCPToolRemindAddDesc,
			Cmd:     remindAdd.Cmd,
			Params: []bridge.Param{
				{
					Name: field.Text, Type: schema.String,
					DescKey:  text.DescKeyMCPToolPropRemindText,
					Required: true, Content: true,
				},
				{
					Name: field.After, Flag: cFlag.After,
					Type:    schema.String,
					DescKey: text.DescKeyMCPToolPropRemindAfter,
					MaxLen:  cfg.MaxNameLen,
				},
			},
		},
		{
			Name:    tool.RemindDismiss,
			DescKey: text.DescKeyMCPToolRemindDismissDesc,
			Cmd:     remindDismiss.Cmd,
			Params: []bridge.Param{
				{
					Name: field.ID, Type: schema.Integer,
					DescKey: text.DescKeyMCPToolPropRemindID,
				},
				{
					Name: field.All, Flag: cFlag.All,
					Type:    schema.Boolean,
					DescKey: text.DescKeyMCPToolPropRemindAll,
				},
			},
			OneOf:       []string{field.ID, field.All},
			Conflicts:   []string{field.ID, field.All},
			Destructive: true,
		},
	}
}
