//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package catalog

import (
	"github.com/spf13/cobra"

	memoryDiff "github.com/ActiveMemory/ctx/internal/cli/memory/cmd/diff"
	memoryImport "github.com/ActiveMemory/ctx/internal/cli/memory/cmd/importer"
	memoryStatus "github.com/ActiveMemory/ctx/internal/cli/memory/cmd/status"
	memorySync "github.com/ActiveMemory/ctx/internal/cli/memory/cmd/sync"
	coreStatus "github.com/ActiveMemory/ctx/internal/cli/memory/core/status"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	cFlag "github.com/ActiveMemory/ctx/internal/config/flag"
	"github.com/ActiveMemory/ctx/internal/config/mcp/field"
	"github.com/ActiveMemory/ctx/internal/config/mcp/schema"
	"github.com/ActiveMemory/ctx/internal/config/mcp/tool"
	"github.com/ActiveMemory/ctx/internal/mcp/bridge"
)

// memory declares the memory-bridge tools.
//
// Returns:
//   - []bridge.Tool: the memory status, diff, sync, and import tools
func memory() []bridge.Tool {
	dryRun := bridge.Param{
		Name: field.DryRun, Flag: cFlag.DryRun,
		Type:    schema.Boolean,
		DescKey: text.DescKeyMCPToolPropDryRun,
	}
	return []bridge.Tool{
		{
			Name:     tool.MemoryStatus,
			DescKey:  text.DescKeyMCPToolMemoryStatusDesc,
			Cmd:      memoryStatusCmd,
			ReadOnly: true,
		},
		{
			Name:     tool.MemoryDiff,
			DescKey:  text.DescKeyMCPToolMemoryDiffDesc,
			Cmd:      memoryDiff.Cmd,
			ReadOnly: true,
		},
		{
			Name:    tool.MemorySync,
			DescKey: text.DescKeyMCPToolMemorySyncDesc,
			Cmd:     memorySync.Cmd,
			Params:  []bridge.Param{dryRun},
			Writes:  true,
		},
		{
			Name:    tool.MemoryImport,
			DescKey: text.DescKeyMCPToolMemoryImportDesc,
			Cmd:     memoryImport.Cmd,
			Params:  []bridge.Param{dryRun},
			Writes:  true,
		},
	}
}

// memoryStatusCmd builds `ctx memory status` with its run step
// replaced by [coreStatus.Report]. The CLI's own run step exits
// the process with code 2 on drift, which would end the MCP
// server; the report prints the same text and the drift line is
// part of it.
//
// Returns:
//   - *cobra.Command: the status command, safe to run in-process
func memoryStatusCmd() *cobra.Command {
	c := memoryStatus.Cmd()
	c.RunE = func(cmd *cobra.Command, _ []string) error {
		_, reportErr := coreStatus.Report(cmd)
		return reportErr
	}
	return c
}
