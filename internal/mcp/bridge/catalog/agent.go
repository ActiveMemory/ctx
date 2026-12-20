//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package catalog

import (
	agentRoot "github.com/ActiveMemory/ctx/internal/cli/agent/cmd/root"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	cFlag "github.com/ActiveMemory/ctx/internal/config/flag"
	cfgFmt "github.com/ActiveMemory/ctx/internal/config/fmt"
	"github.com/ActiveMemory/ctx/internal/config/mcp/cfg"
	"github.com/ActiveMemory/ctx/internal/config/mcp/field"
	"github.com/ActiveMemory/ctx/internal/config/mcp/schema"
	"github.com/ActiveMemory/ctx/internal/config/mcp/tool"
	"github.com/ActiveMemory/ctx/internal/config/token"
	"github.com/ActiveMemory/ctx/internal/mcp/bridge"
)

// agent declares ctx_agent. The cooldown is forced off: it exists
// to quiet repeated hook output, and a tool call that returns
// nothing would look like a failure to its caller.
//
// Returns:
//   - []bridge.Tool: the agent-packet tool
func agent() []bridge.Tool {
	return []bridge.Tool{{
		Name:    tool.Agent,
		DescKey: text.DescKeyMCPToolAgentDesc,
		Cmd:     agentRoot.Cmd,
		Params: []bridge.Param{
			{
				Name: field.Budget, Flag: cFlag.Budget,
				Type:    schema.Integer,
				DescKey: text.DescKeyMCPToolPropAgentBudget,
			},
			{
				Name: field.Format, Flag: cFlag.Format,
				Type:    schema.String,
				DescKey: text.DescKeyMCPToolPropAgentFormat,
				Enum: []string{
					cfgFmt.FormatMarkdown, cfgFmt.FormatJSON,
				},
			},
			{
				Name: field.IncludeHub, Flag: cFlag.IncludeHub,
				Type:    schema.Boolean,
				DescKey: text.DescKeyMCPToolPropIncludeHub,
			},
			{
				Name: field.IncludeHandover,
				Flag: cFlag.IncludeHandover,
				Type: schema.Boolean,
				DescKey: text.
					DescKeyMCPToolPropIncludeHandover,
			},
			{
				Name: field.Skill, Flag: cFlag.Skill,
				Type:    schema.String,
				DescKey: text.DescKeyMCPToolPropAgentSkill,
				MaxLen:  cfg.MaxNameLen,
			},
		},
		Fixed: []string{
			cFlag.PrefixLong + cFlag.Cooldown +
				token.KeyValueSep + cfg.CooldownOff,
		},
		ReadOnly: true,
		Loads:    true,
	}}
}
