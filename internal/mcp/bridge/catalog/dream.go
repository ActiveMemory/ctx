//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package catalog

import (
	cliDream "github.com/ActiveMemory/ctx/internal/cli/dream"
	dreamAccept "github.com/ActiveMemory/ctx/internal/cli/dream/cmd/accept"
	dreamAmend "github.com/ActiveMemory/ctx/internal/cli/dream/cmd/amend"
	dreamReject "github.com/ActiveMemory/ctx/internal/cli/dream/cmd/reject"
	dreamReview "github.com/ActiveMemory/ctx/internal/cli/dream/cmd/review"
	cfgDream "github.com/ActiveMemory/ctx/internal/config/dream"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	cFlag "github.com/ActiveMemory/ctx/internal/config/flag"
	"github.com/ActiveMemory/ctx/internal/config/mcp/cfg"
	"github.com/ActiveMemory/ctx/internal/config/mcp/field"
	"github.com/ActiveMemory/ctx/internal/config/mcp/schema"
	"github.com/ActiveMemory/ctx/internal/config/mcp/tool"
	"github.com/ActiveMemory/ctx/internal/mcp/bridge"
)

// dream declares the dream tools. ctx_dream_run is detached: a
// pass runs an LLM executor for minutes. ctx_dream_preview is
// `ctx dream accept --dry-run`.
//
// A promote action is completed by a draft. The CLI takes it as a
// file (json_file); a client that cannot write files passes the
// JSON itself (draft), which is staged under dreams/drafts/ and
// handed to the same flag.
//
// Returns:
//   - []bridge.Tool: the dream tools
func dream() []bridge.Tool {
	id := bridge.Param{
		Name: field.ID, Type: schema.String,
		DescKey:  text.DescKeyMCPToolPropDreamID,
		Required: true, MaxLen: cfg.MaxNameLen,
	}
	note := bridge.Param{
		Name: field.Note, Flag: cFlag.Note, Type: schema.String,
		DescKey: text.DescKeyMCPToolPropDreamNote,
	}
	jsonFile := bridge.Param{
		Name: field.JSONFile, Flag: cFlag.JSONFile,
		Type:      schema.String,
		DescKey:   text.DescKeyMCPToolPropDreamJSONFile,
		InProject: true,
	}
	draft := bridge.Param{
		Name: field.Draft, Flag: cFlag.JSONFile,
		Type:    schema.String,
		DescKey: text.DescKeyMCPToolPropDreamDraft,
		MaxLen:  cfg.MaxContentLen,
		Stage:   stageDraft,
	}
	file := bridge.Param{
		Name: field.File, Flag: cFlag.File, Type: schema.String,
		DescKey:   text.DescKeyMCPToolPropDreamFile,
		InProject: true,
	}
	drafts := []string{field.JSONFile, field.Draft}

	return []bridge.Tool{
		{
			Name:     tool.DreamRun,
			DescKey:  text.DescKeyMCPToolDreamRunDesc,
			Cmd:      cliDream.Cmd,
			Detached: []string{cfgDream.ArgDream},
			Params: []bridge.Param{
				{
					Name: field.Source, Flag: cFlag.Source,
					Type:    schema.String,
					DescKey: text.DescKeyMCPToolPropDreamSource,
					Enum: []string{
						cfgDream.SourceIdeas,
						cfgDream.SourceSessions,
						cfgDream.SourceAll,
					},
				},
				{
					Name: field.Lookback, Flag: cFlag.Lookback,
					Type:    schema.Integer,
					DescKey: text.DescKeyMCPToolPropDreamLookback,
				},
				{
					Name: field.Max, Flag: cFlag.Max,
					Type:    schema.Integer,
					DescKey: text.DescKeyMCPToolPropDreamMax,
				},
				{
					Name: field.Budget, Flag: cFlag.Budget,
					Type:    schema.Integer,
					DescKey: text.DescKeyMCPToolPropDreamBudget,
				},
				{
					Name: field.Force, Flag: cFlag.Force,
					Type:    schema.Boolean,
					DescKey: text.DescKeyMCPToolPropDreamForce,
				},
			},
		},
		{
			Name:     tool.DreamReview,
			DescKey:  text.DescKeyMCPToolDreamReviewDesc,
			Cmd:      dreamReview.Cmd,
			ReadOnly: true,
		},
		{
			Name:    tool.DreamPreview,
			DescKey: text.DescKeyMCPToolDreamPreviewDesc,
			Cmd:     dreamAccept.Cmd,
			Params:  []bridge.Param{id, jsonFile, draft},
			Fixed: []string{
				cFlag.PrefixLong + cFlag.DryRun,
			},
			OneOf:     drafts,
			Conflicts: drafts,
			ReadOnly:  true,
		},
		{
			Name:      tool.DreamAccept,
			DescKey:   text.DescKeyMCPToolDreamAcceptDesc,
			Cmd:       dreamAccept.Cmd,
			Params:    []bridge.Param{id, note, jsonFile, draft, file},
			Conflicts: drafts,
			Writes:    true,
		},
		{
			Name:    tool.DreamReject,
			DescKey: text.DescKeyMCPToolDreamRejectDesc,
			Cmd:     dreamReject.Cmd,
			Params:  []bridge.Param{id, note},
			Writes:  true,
		},
		{
			Name:    tool.DreamAmend,
			DescKey: text.DescKeyMCPToolDreamAmendDesc,
			Cmd:     dreamAmend.Cmd,
			Params: []bridge.Param{
				id,
				{
					Name: field.Action, Flag: cFlag.Action,
					Type:     schema.String,
					DescKey:  text.DescKeyMCPToolPropDreamAction,
					Required: true, MaxLen: cfg.MaxNameLen,
				},
				note, jsonFile, draft, file,
				{
					Name: field.DryRun, Flag: cFlag.DryRun,
					Type:    schema.Boolean,
					DescKey: text.DescKeyMCPToolPropDreamDryRun,
				},
			},
			Conflicts: drafts,
			Writes:    true,
		},
	}
}
