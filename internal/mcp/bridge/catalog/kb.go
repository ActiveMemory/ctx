//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package catalog

import (
	kbNote "github.com/ActiveMemory/ctx/internal/cli/kb/cmd/note"
	kbReindex "github.com/ActiveMemory/ctx/internal/cli/kb/cmd/reindex"
	kbTopicNew "github.com/ActiveMemory/ctx/internal/cli/kb/cmd/topic/cmd/newcmd"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	"github.com/ActiveMemory/ctx/internal/config/mcp/cfg"
	"github.com/ActiveMemory/ctx/internal/config/mcp/field"
	"github.com/ActiveMemory/ctx/internal/config/mcp/schema"
	"github.com/ActiveMemory/ctx/internal/config/mcp/tool"
	"github.com/ActiveMemory/ctx/internal/mcp/bridge"
)

// kb declares the knowledge-base tools that have a CLI command.
// Listing, reading, and searching are native handler tools.
//
// Returns:
//   - []bridge.Tool: the kb note, topic scaffold, and reindex tools
func kb() []bridge.Tool {
	return []bridge.Tool{
		{
			Name:    tool.KBNote,
			DescKey: text.DescKeyMCPToolKBNoteDesc,
			Cmd:     kbNote.Cmd,
			Params: []bridge.Param{{
				Name: field.Text, Type: schema.String,
				DescKey:  text.DescKeyMCPToolPropKBNoteText,
				Required: true, MaxLen: cfg.MaxContentLen,
				Content: true,
			}},
			Writes: true,
		},
		{
			Name:    tool.KBTopicNew,
			DescKey: text.DescKeyMCPToolKBTopicNewDesc,
			Cmd:     kbTopicNew.Cmd,
			Params: []bridge.Param{{
				Name: field.Name, Type: schema.String,
				DescKey:  text.DescKeyMCPToolPropKBTopicName,
				Required: true, MaxLen: cfg.MaxNameLen,
			}},
			Writes: true,
		},
		{
			Name:    tool.KBReindex,
			DescKey: text.DescKeyMCPToolKBReindexDesc,
			Cmd:     kbReindex.Cmd,
			Writes:  true,
		},
	}
}
