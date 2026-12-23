//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package catalog

import (
	journalImporter "github.com/ActiveMemory/ctx/internal/cli/journal/cmd/importer"
	journalLock "github.com/ActiveMemory/ctx/internal/cli/journal/cmd/lock"
	journalSource "github.com/ActiveMemory/ctx/internal/cli/journal/cmd/source"
	journalUnlock "github.com/ActiveMemory/ctx/internal/cli/journal/cmd/unlock"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	cFlag "github.com/ActiveMemory/ctx/internal/config/flag"
	"github.com/ActiveMemory/ctx/internal/config/mcp/cfg"
	"github.com/ActiveMemory/ctx/internal/config/mcp/field"
	"github.com/ActiveMemory/ctx/internal/config/mcp/schema"
	"github.com/ActiveMemory/ctx/internal/config/mcp/tool"
	"github.com/ActiveMemory/ctx/internal/mcp/bridge"
)

// journal declares the journal tools. ctx_journal_get and
// ctx_journal_search are both `ctx journal source --show`: one
// pages through a session, the other finds text in it.
//
// Returns:
//   - []bridge.Tool: the journal get, search, import, lock, and
//     unlock tools
func journal() []bridge.Tool {
	session := bridge.Param{
		Name: field.Session, Flag: cFlag.Show, Type: schema.String,
		DescKey:  text.DescKeyMCPToolPropJournalSession,
		Required: true, MaxLen: cfg.MaxNameLen,
	}
	selection := []bridge.Param{
		{
			Name: field.Pattern, Type: schema.String,
			DescKey: text.DescKeyMCPToolPropJournalPattern,
			MaxLen:  cfg.MaxNameLen,
		},
		{
			Name: field.All, Flag: cFlag.All, Type: schema.Boolean,
			DescKey: text.DescKeyMCPToolPropJournalAll,
		},
	}
	return []bridge.Tool{
		{
			Name:    tool.JournalGet,
			DescKey: text.DescKeyMCPToolJournalGetDesc,
			Cmd:     journalSource.Cmd,
			Params: []bridge.Param{
				session,
				{
					Name: field.Turns, Flag: cFlag.Turns,
					Type:    schema.String,
					DescKey: text.DescKeyMCPToolPropJournalTurns,
					MaxLen:  cfg.MaxNameLen,
				},
				{
					Name: field.MaxChars, Flag: cFlag.MaxChars,
					Type: schema.Integer,
					DescKey: text.
						DescKeyMCPToolPropJournalMaxChars,
				},
				{
					Name: field.Full, Flag: cFlag.Full,
					Type:    schema.Boolean,
					DescKey: text.DescKeyMCPToolPropJournalFull,
				},
			},
			ReadOnly: true,
		},
		{
			Name:    tool.JournalSearch,
			DescKey: text.DescKeyMCPToolJournalSearchDesc,
			Cmd:     journalSource.Cmd,
			Params: []bridge.Param{
				session,
				{
					Name: field.Query, Flag: cFlag.Grep,
					Type:     schema.String,
					DescKey:  text.DescKeyMCPToolPropJournalQuery,
					Required: true, MaxLen: cfg.MaxQueryLen,
				},
			},
			ReadOnly: true,
		},
		journalImport(),
		{
			Name:       tool.JournalLock,
			DescKey:    text.DescKeyMCPToolJournalLockDesc,
			Cmd:        journalLock.Cmd,
			Params:     selection,
			OneOf:      []string{field.Pattern, field.All},
			Conflicts:  []string{field.Pattern, field.All},
			Idempotent: true,
		},
		{
			Name:       tool.JournalUnlock,
			DescKey:    text.DescKeyMCPToolJournalUnlockDesc,
			Cmd:        journalUnlock.Cmd,
			Params:     selection,
			OneOf:      []string{field.Pattern, field.All},
			Conflicts:  []string{field.Pattern, field.All},
			Idempotent: true,
		},
	}
}

// journalImport declares ctx_journal_import as it runs
// in-process: one session, or a dry run. The confirmation prompt
// is answered up front, since the command's stdin is empty.
//
// Returns:
//   - bridge.Tool: the in-process journal import tool
func journalImport() bridge.Tool {
	return bridge.Tool{
		Name:    tool.JournalImport,
		DescKey: text.DescKeyMCPToolJournalImportDesc,
		Cmd:     journalImporter.Cmd,
		Params: []bridge.Param{
			{
				Name: field.Session, Type: schema.String,
				DescKey: text.
					DescKeyMCPToolPropJournalImportSession,
				MaxLen: cfg.MaxNameLen,
			},
			{
				Name: field.All, Flag: cFlag.All,
				Type: schema.Boolean,
				DescKey: text.
					DescKeyMCPToolPropJournalImportAll,
			},
			{
				Name: field.DryRun, Flag: cFlag.DryRun,
				Type:    schema.Boolean,
				DescKey: text.DescKeyMCPToolPropDryRun,
			},
			{
				Name: field.Regenerate, Flag: cFlag.Regenerate,
				Type: schema.Boolean,
				DescKey: text.
					DescKeyMCPToolPropJournalRegenerate,
			},
		},
		Fixed:     []string{cFlag.PrefixLong + cFlag.Yes},
		OneOf:     []string{field.Session, field.All},
		Conflicts: []string{field.Session, field.All},
		// Regenerating rewrites entries that already exist, with the
		// confirmation answered up front.
		Destructive: true,
		Writes:      true,
	}
}
