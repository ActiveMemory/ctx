//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package catalog

import (
	handoverWrite "github.com/ActiveMemory/ctx/internal/cli/handover/cmd/write"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	cFlag "github.com/ActiveMemory/ctx/internal/config/flag"
	"github.com/ActiveMemory/ctx/internal/config/mcp/cfg"
	"github.com/ActiveMemory/ctx/internal/config/mcp/field"
	"github.com/ActiveMemory/ctx/internal/config/mcp/schema"
	"github.com/ActiveMemory/ctx/internal/config/mcp/tool"
	"github.com/ActiveMemory/ctx/internal/mcp/bridge"
)

// handover declares ctx_handover_write. Its sections are free
// text, so they take the content cap rather than the qualifier
// cap.
//
// Returns:
//   - []bridge.Tool: the handover write tool
func handover() []bridge.Tool {
	return []bridge.Tool{{
		Name:    tool.HandoverWrite,
		DescKey: text.DescKeyMCPToolHandoverWriteDesc,
		Cmd:     handoverWrite.Cmd,
		Params: []bridge.Param{
			{
				Name: field.Title, Type: schema.String,
				DescKey:  text.DescKeyMCPToolPropHandoverTitle,
				Required: true, MaxLen: cfg.MaxNameLen,
			},
			{
				Name: field.Summary, Flag: cFlag.Summary,
				Type:     schema.String,
				DescKey:  text.DescKeyMCPToolPropHandoverSummary,
				Required: true,
				MaxLen:   cfg.MaxContentLen,
				Content:  true,
			},
			{
				Name: field.Next, Flag: cFlag.Next,
				Type:     schema.String,
				DescKey:  text.DescKeyMCPToolPropHandoverNext,
				Required: true,
				MaxLen:   cfg.MaxContentLen,
				Content:  true,
			},
			{
				Name: field.Facts, Flag: cFlag.Facts,
				Type:    schema.String,
				DescKey: text.DescKeyMCPToolPropHandoverFacts,
				MaxLen:  cfg.MaxContentLen,
				Content: true,
			},
			{
				Name: field.Verified, Flag: cFlag.Verified,
				Type:    schema.String,
				DescKey: text.DescKeyMCPToolPropHandoverVerified,
				MaxLen:  cfg.MaxContentLen,
				Content: true,
			},
			{
				Name: field.DeadEnds, Flag: cFlag.DeadEnds,
				Type:    schema.String,
				DescKey: text.DescKeyMCPToolPropHandoverDeadEnds,
				MaxLen:  cfg.MaxContentLen,
				Content: true,
			},
			{
				Name: field.Highlights, Flag: cFlag.Highlights,
				Type:    schema.String,
				DescKey: text.DescKeyMCPToolPropHandoverHighlights,
				MaxLen:  cfg.MaxContentLen,
				Content: true,
			},
			{
				Name: field.OpenQuestions, Flag: cFlag.OpenQuestions,
				Type:    schema.String,
				DescKey: text.DescKeyMCPToolPropHandoverQuestions,
				MaxLen:  cfg.MaxContentLen,
				Content: true,
			},
			{
				Name: field.NoFold, Flag: cFlag.NoFold,
				Type:    schema.Boolean,
				DescKey: text.DescKeyMCPToolPropHandoverNoFold,
			},
		},
		Writes: true,
	}}
}
