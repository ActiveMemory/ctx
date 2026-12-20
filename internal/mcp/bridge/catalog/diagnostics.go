//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package catalog

import (
	doctorRoot "github.com/ActiveMemory/ctx/internal/cli/doctor/cmd/root"
	cliSysinfo "github.com/ActiveMemory/ctx/internal/cli/sysinfo"
	cliUsage "github.com/ActiveMemory/ctx/internal/cli/usage"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	cFlag "github.com/ActiveMemory/ctx/internal/config/flag"
	"github.com/ActiveMemory/ctx/internal/config/mcp/cfg"
	"github.com/ActiveMemory/ctx/internal/config/mcp/field"
	"github.com/ActiveMemory/ctx/internal/config/mcp/schema"
	"github.com/ActiveMemory/ctx/internal/config/mcp/tool"
	"github.com/ActiveMemory/ctx/internal/mcp/bridge"
)

// diagnostics declares ctx_usage, ctx_doctor, and ctx_sysinfo.
// The --follow flag of `ctx usage` streams forever and is not
// declared.
//
// Returns:
//   - []bridge.Tool: the usage, doctor, and sysinfo tools
func diagnostics() []bridge.Tool {
	jsonOut := bridge.Param{
		Name: field.JSON, Flag: cFlag.JSON, Type: schema.Boolean,
		DescKey: text.DescKeyMCPToolPropJSON,
	}
	return []bridge.Tool{
		{
			Name:    tool.Usage,
			DescKey: text.DescKeyMCPToolUsageDesc,
			Cmd:     cliUsage.Cmd,
			Params: []bridge.Param{
				{
					Name: field.Session, Flag: cFlag.Session,
					Type:    schema.String,
					DescKey: text.DescKeyMCPToolPropUsageSession,
					MaxLen:  cfg.MaxNameLen,
				},
				{
					Name: field.Last, Flag: cFlag.Last,
					Type:    schema.Integer,
					DescKey: text.DescKeyMCPToolPropUsageLast,
				},
				{
					Name: field.JSON, Flag: cFlag.JSON,
					Type:    schema.Boolean,
					DescKey: text.DescKeyMCPToolPropUsageJSON,
				},
			},
			ReadOnly: true,
		},
		{
			Name:     tool.Doctor,
			DescKey:  text.DescKeyMCPToolDoctorDesc,
			Cmd:      doctorRoot.Cmd,
			Params:   []bridge.Param{jsonOut},
			ReadOnly: true,
		},
		{
			Name:     tool.Sysinfo,
			DescKey:  text.DescKeyMCPToolSysinfoDesc,
			Cmd:      cliSysinfo.Cmd,
			Params:   []bridge.Param{jsonOut},
			ReadOnly: true,
		},
	}
}
