//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package catalog

import (
	changeRoot "github.com/ActiveMemory/ctx/internal/cli/change/cmd/root"
	traceFile "github.com/ActiveMemory/ctx/internal/cli/trace/cmd/file"
	traceShow "github.com/ActiveMemory/ctx/internal/cli/trace/cmd/show"
	traceTag "github.com/ActiveMemory/ctx/internal/cli/trace/cmd/tag"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	cFlag "github.com/ActiveMemory/ctx/internal/config/flag"
	"github.com/ActiveMemory/ctx/internal/config/mcp/cfg"
	"github.com/ActiveMemory/ctx/internal/config/mcp/field"
	"github.com/ActiveMemory/ctx/internal/config/mcp/schema"
	"github.com/ActiveMemory/ctx/internal/config/mcp/tool"
	"github.com/ActiveMemory/ctx/internal/mcp/bridge"
)

// provenance declares the tools that answer where a change or a
// piece of context came from: ctx_trace, ctx_trace_file,
// ctx_trace_tag, and ctx_change. Installing the commit hook
// changes the repository's git hooks and is not exposed.
//
// Returns:
//   - []bridge.Tool: the trace and change tools
func provenance() []bridge.Tool {
	return []bridge.Tool{
		{
			Name:    tool.Trace,
			DescKey: text.DescKeyMCPToolTraceDesc,
			Cmd:     traceShow.Cmd,
			Params: []bridge.Param{
				{
					Name: field.Commit, Type: schema.String,
					DescKey: text.DescKeyMCPToolPropTraceCommit,
					MaxLen:  cfg.MaxNameLen,
				},
				{
					Name: field.Last, Flag: cFlag.Last,
					Type:    schema.Integer,
					DescKey: text.DescKeyMCPToolPropTraceLast,
				},
				{
					Name: field.JSON, Flag: cFlag.JSON,
					Type:    schema.Boolean,
					DescKey: text.DescKeyMCPToolPropJSON,
				},
			},
			ReadOnly: true,
		},
		{
			Name:    tool.TraceFile,
			DescKey: text.DescKeyMCPToolTraceFileDesc,
			Cmd:     traceFile.Cmd,
			Params: []bridge.Param{
				{
					Name: field.Path, Type: schema.String,
					DescKey:  text.DescKeyMCPToolPropTracePath,
					Required: true, InProject: true,
				},
				{
					Name: field.Last, Flag: cFlag.Last,
					Type: schema.Integer,
					DescKey: text.
						DescKeyMCPToolPropTraceFileLast,
				},
			},
			ReadOnly: true,
		},
		{
			Name:    tool.TraceTag,
			DescKey: text.DescKeyMCPToolTraceTagDesc,
			Cmd:     traceTag.Cmd,
			Params: []bridge.Param{
				{
					Name: field.Commit, Type: schema.String,
					DescKey:  text.DescKeyMCPToolPropTraceTagCommit,
					Required: true, MaxLen: cfg.MaxNameLen,
				},
				{
					Name: field.Note, Flag: cFlag.Note,
					Type:     schema.String,
					DescKey:  text.DescKeyMCPToolPropTraceTagNote,
					Required: true, Content: true,
				},
			},
			Writes: true,
		},
		{
			Name:    tool.Change,
			DescKey: text.DescKeyMCPToolChangeDesc,
			Cmd:     changeRoot.Cmd,
			Params: []bridge.Param{{
				Name: field.Since, Flag: cFlag.Since,
				Type:    schema.String,
				DescKey: text.DescKeyMCPToolPropChangeSince,
				MaxLen:  cfg.MaxNameLen,
			}},
			ReadOnly: true,
		},
	}
}
