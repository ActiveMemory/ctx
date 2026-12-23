//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package catalog

import (
	taskArchive "github.com/ActiveMemory/ctx/internal/cli/task/cmd/archive"
	taskSnapshot "github.com/ActiveMemory/ctx/internal/cli/task/cmd/snapshot"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	cFlag "github.com/ActiveMemory/ctx/internal/config/flag"
	"github.com/ActiveMemory/ctx/internal/config/mcp/cfg"
	"github.com/ActiveMemory/ctx/internal/config/mcp/field"
	"github.com/ActiveMemory/ctx/internal/config/mcp/schema"
	"github.com/ActiveMemory/ctx/internal/config/mcp/tool"
	"github.com/ActiveMemory/ctx/internal/mcp/bridge"
)

// task declares the task tools beyond adding and completing,
// which ctx_add and ctx_complete cover.
//
// Returns:
//   - []bridge.Tool: the task archive and snapshot tools
func task() []bridge.Tool {
	return []bridge.Tool{
		{
			Name:    tool.TaskArchive,
			DescKey: text.DescKeyMCPToolTaskArchiveDesc,
			Cmd:     taskArchive.Cmd,
			Params: []bridge.Param{{
				Name: field.DryRun, Flag: cFlag.DryRun,
				Type:    schema.Boolean,
				DescKey: text.DescKeyMCPToolPropDryRun,
			}},
			Writes: true,
		},
		{
			Name:    tool.TaskSnapshot,
			DescKey: text.DescKeyMCPToolTaskSnapshotDesc,
			Cmd:     taskSnapshot.Cmd,
			Params: []bridge.Param{{
				Name: field.Name, Type: schema.String,
				DescKey: text.DescKeyMCPToolPropSnapshotName,
				MaxLen:  cfg.MaxNameLen,
			}},
			Writes: true,
		},
	}
}
