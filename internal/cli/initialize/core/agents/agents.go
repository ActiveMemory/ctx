//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package agents

import (
	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/assets/read/agent"
	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	"github.com/ActiveMemory/ctx/internal/cli/initialize/core/merge"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	cfgHook "github.com/ActiveMemory/ctx/internal/config/hook"
	"github.com/ActiveMemory/ctx/internal/config/marker"
	"github.com/ActiveMemory/ctx/internal/entity"
	errInit "github.com/ActiveMemory/ctx/internal/err/initialize"
	"github.com/ActiveMemory/ctx/internal/write/initialize"
)

// HandleMd creates or merges AGENTS.md with ctx content.
//
// AGENTS.md is the tool-neutral instruction file read by Claude Code,
// Codex, Copilot, Cursor, OpenCode, Pi and others, so it carries the
// full ctx instructions; CLAUDE.md only imports it. The ctx block sits
// between marker.AgentsStart and marker.AgentsEnd. ctx setup
// agents|codex|copilot|opencode|pi --write writes the file through
// this function too, with force off and autoMerge on, so setup and
// init produce the same file (specs/init-agents-md.md).
//
// Parameters:
//   - cmd: Cobra command for output
//   - backupDir: Directory for the backup of a file it rewrites
//     (ctx init's per-run backup directory), or empty for a .bak
//     next to the file (ctx setup before ctx init)
//   - force: If true, refresh an outdated ctx section (backed up
//     first)
//   - autoMerge: If true, skip interactive confirmation
//   - noPrompt: If true and autoMerge is not, skip a file without
//     ctx content instead of asking (a --caller run)
//
// Returns:
//   - error: Non-nil if file operations fail
func HandleMd(
	cmd *cobra.Command, backupDir string, force, autoMerge, noPrompt bool,
) error {
	templateContent, err := agent.AgentsMd()
	if err != nil {
		return errInit.ReadTemplate(cfgHook.FileAgentsMd, err)
	}

	created, mergeErr := merge.OrCreate(cmd, entity.MergeParams{
		Filename:        cfgHook.FileAgentsMd,
		MarkerStart:     marker.AgentsStart,
		MarkerEnd:       marker.AgentsEnd,
		TemplateContent: templateContent,
		Force:           force,
		AutoMerge:       autoMerge,
		NoPrompt:        noPrompt,
		ConfirmPrompt:   desc.Text(text.DescKeyInitConfirmAgents),
		UpdateTextKey:   text.DescKeyWriteInitUpdatedCtxSection,
		BackupDir:       backupDir,
	})

	if mergeErr != nil {
		return mergeErr
	}

	if created {
		initialize.Created(cmd, cfgHook.FileAgentsMd)
	}

	return nil
}
