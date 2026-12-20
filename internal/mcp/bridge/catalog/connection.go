//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package catalog

import (
	connPublish "github.com/ActiveMemory/ctx/internal/cli/connection/cmd/publish"
	connStatus "github.com/ActiveMemory/ctx/internal/cli/connection/cmd/status"
	connSub "github.com/ActiveMemory/ctx/internal/cli/connection/cmd/subscribe"
	connSync "github.com/ActiveMemory/ctx/internal/cli/connection/cmd/sync"
	"github.com/ActiveMemory/ctx/internal/config/cli"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	"github.com/ActiveMemory/ctx/internal/config/mcp/cfg"
	"github.com/ActiveMemory/ctx/internal/config/mcp/field"
	"github.com/ActiveMemory/ctx/internal/config/mcp/schema"
	"github.com/ActiveMemory/ctx/internal/config/mcp/tool"
	"github.com/ActiveMemory/ctx/internal/mcp/bridge"
)

// connection declares the hub-connection tools. Registering with
// a hub takes the admin token and listening never returns, so
// neither is exposed. The tools that call the hub are bounded by
// [cfg.HubTimeout]: the server handles one request at a time, so
// a stalled hub must not hold it.
//
// Returns:
//   - []bridge.Tool: the connection status, publish, sync, and
//     subscribe tools
func connection() []bridge.Tool {
	return []bridge.Tool{
		{
			Name:     tool.ConnectionStatus,
			DescKey:  text.DescKeyMCPToolConnectionStatusDesc,
			Cmd:      connStatus.Cmd,
			ReadOnly: true,
		},
		{
			Name:    tool.ConnectionPublish,
			DescKey: text.DescKeyMCPToolConnectionPublishDesc,
			Cmd:     connPublish.Cmd,
			Params: []bridge.Param{
				{
					Name: cli.AttrType, Type: schema.String,
					DescKey: text.
						DescKeyMCPToolPropConnectionType,
					Required: true, MaxLen: cfg.MaxNameLen,
				},
				{
					Name: field.Content, Type: schema.String,
					DescKey: text.
						DescKeyMCPToolPropConnectionContent,
					Required: true, MaxLen: cfg.MaxContentLen,
					Content: true,
				},
			},
			Timeout: cfg.HubTimeout,
		},
		{
			Name:    tool.ConnectionSync,
			DescKey: text.DescKeyMCPToolConnectionSyncDesc,
			Cmd:     connSync.Cmd,
			Timeout: cfg.HubTimeout,
			Writes:  true,
		},
		{
			Name:    tool.ConnectionSubscribe,
			DescKey: text.DescKeyMCPToolConnectionSubscribeDesc,
			Cmd:     connSub.Cmd,
			Params: []bridge.Param{{
				Name: field.Types, Type: schema.String,
				DescKey: text.
					DescKeyMCPToolPropConnectionTypes,
				Required: true, MaxLen: cfg.MaxNameLen,
				Split: true,
			}},
		},
	}
}
