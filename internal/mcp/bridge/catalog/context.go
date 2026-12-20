//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package catalog

import (
	inspect "github.com/ActiveMemory/ctx/internal/cli/disclosure/cmd/inspect"
	indexRoot "github.com/ActiveMemory/ctx/internal/cli/index/cmd/root"
	loadRoot "github.com/ActiveMemory/ctx/internal/cli/load/cmd/root"
	syncRoot "github.com/ActiveMemory/ctx/internal/cli/sync/cmd/root"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	cFlag "github.com/ActiveMemory/ctx/internal/config/flag"
	"github.com/ActiveMemory/ctx/internal/config/mcp/field"
	"github.com/ActiveMemory/ctx/internal/config/mcp/schema"
	"github.com/ActiveMemory/ctx/internal/config/mcp/tool"
	"github.com/ActiveMemory/ctx/internal/mcp/bridge"
)

// context declares the tools that read the context files
// themselves: ctx_load, ctx_sync, ctx_index, and
// ctx_disclosure_inspect. ctx_sync is read-only: the command
// reports what is out of step and never writes. The file
// arguments are confined to the project.
//
// Returns:
//   - []bridge.Tool: the context-file tools
func context() []bridge.Tool {
	jsonOut := bridge.Param{
		Name: field.JSON, Flag: cFlag.JSON, Type: schema.Boolean,
		DescKey: text.DescKeyMCPToolPropJSON,
	}
	return []bridge.Tool{
		{
			Name:    tool.Load,
			DescKey: text.DescKeyMCPToolLoadDesc,
			Cmd:     loadRoot.Cmd,
			Params: []bridge.Param{
				{
					Name: field.Budget, Flag: cFlag.Budget,
					Type:    schema.Integer,
					DescKey: text.DescKeyMCPToolPropLoadBudget,
				},
				{
					Name: field.Raw, Flag: cFlag.Raw,
					Type:    schema.Boolean,
					DescKey: text.DescKeyMCPToolPropLoadRaw,
				},
			},
			ReadOnly: true,
			Loads:    true,
		},
		{
			Name:    tool.Sync,
			DescKey: text.DescKeyMCPToolSyncDesc,
			Cmd:     syncRoot.Cmd,
			Params: []bridge.Param{{
				Name: field.DryRun, Flag: cFlag.DryRun,
				Type:    schema.Boolean,
				DescKey: text.DescKeyMCPToolPropDryRun,
			}},
			ReadOnly: true,
		},
		{
			Name:    tool.Index,
			DescKey: text.DescKeyMCPToolIndexDesc,
			Cmd:     indexRoot.Cmd,
			Params: []bridge.Param{
				{
					Name: field.File, Type: schema.String,
					DescKey:  text.DescKeyMCPToolPropIndexFile,
					Required: true, InProject: true,
				},
				{
					Name: field.Depth, Flag: cFlag.Depth,
					Type:    schema.Integer,
					DescKey: text.DescKeyMCPToolPropIndexDepth,
				},
				jsonOut,
			},
			ReadOnly: true,
		},
		{
			Name:    tool.DisclosureInspect,
			DescKey: text.DescKeyMCPToolDisclosureInspectDesc,
			Cmd:     inspect.Cmd,
			Params: []bridge.Param{
				{
					Name: field.File, Type: schema.String,
					DescKey: text.
						DescKeyMCPToolPropDisclosureFile,
					Required: true, InProject: true,
				},
				jsonOut,
			},
			ReadOnly: true,
		},
	}
}
