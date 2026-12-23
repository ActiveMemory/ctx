//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package catalog

import (
	skillInstall "github.com/ActiveMemory/ctx/internal/cli/skill/cmd/install"
	skillList "github.com/ActiveMemory/ctx/internal/cli/skill/cmd/list"
	skillRemove "github.com/ActiveMemory/ctx/internal/cli/skill/cmd/remove"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	"github.com/ActiveMemory/ctx/internal/config/mcp/cfg"
	"github.com/ActiveMemory/ctx/internal/config/mcp/field"
	"github.com/ActiveMemory/ctx/internal/config/mcp/schema"
	"github.com/ActiveMemory/ctx/internal/config/mcp/tool"
	"github.com/ActiveMemory/ctx/internal/mcp/bridge"
)

// skill declares the skill tools that have a CLI command. Reading
// one skill is a native handler tool.
//
// Returns:
//   - []bridge.Tool: the skill list, install, and remove tools
func skill() []bridge.Tool {
	return []bridge.Tool{
		{
			Name:     tool.SkillList,
			DescKey:  text.DescKeyMCPToolSkillListDesc,
			Cmd:      skillList.Cmd,
			ReadOnly: true,
		},
		{
			Name:    tool.SkillInstall,
			DescKey: text.DescKeyMCPToolSkillInstallDesc,
			Cmd:     skillInstall.Cmd,
			Params: []bridge.Param{{
				Name: field.Source, Type: schema.String,
				DescKey:  text.DescKeyMCPToolPropSkillSource,
				Required: true, InProject: true,
			}},
			// Installing over a skill of the same name replaces its
			// files.
			Destructive: true,
			Writes:      true,
		},
		{
			Name:    tool.SkillRemove,
			DescKey: text.DescKeyMCPToolSkillRemoveDesc,
			Cmd:     skillRemove.Cmd,
			Params: []bridge.Param{{
				Name: field.Name, Type: schema.String,
				DescKey:  text.DescKeyMCPToolPropSkillName,
				Required: true, MaxLen: cfg.MaxNameLen,
			}},
			Destructive: true,
			Writes:      true,
		},
	}
}
