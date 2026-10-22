//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package claude

import (
	"strings"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/assets/read/agent"
	readClaude "github.com/ActiveMemory/ctx/internal/assets/read/claude"
	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	"github.com/ActiveMemory/ctx/internal/claude"
	"github.com/ActiveMemory/ctx/internal/cli/initialize/core/merge"
	cfgClaude "github.com/ActiveMemory/ctx/internal/config/claude"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	cfgHook "github.com/ActiveMemory/ctx/internal/config/hook"
	"github.com/ActiveMemory/ctx/internal/config/marker"
	"github.com/ActiveMemory/ctx/internal/entity"
	errFs "github.com/ActiveMemory/ctx/internal/err/fs"
	errInit "github.com/ActiveMemory/ctx/internal/err/initialize"
	ctxIo "github.com/ActiveMemory/ctx/internal/io"
	"github.com/ActiveMemory/ctx/internal/validate"
	"github.com/ActiveMemory/ctx/internal/write/initialize"
)

// HandleMd creates or merges CLAUDE.md with the @AGENTS.md bridge.
//
// Run it after the AGENTS.md step: the bridge is written only when
// AGENTS.md is a regular file that holds the current ctx block, so
// CLAUDE.md never imports a file ctx refused, one without the
// instructions, or an outdated block that init left alone or could
// not refresh. A CLAUDE.md that holds the AGENTS.md block (a hard
// link or a copy of AGENTS.md) or that already imports AGENTS.md
// without a ctx block is left alone too. Each skip is reported;
// ctx init --merge is named only where it would write the block.
//
// Parameters:
//   - cmd: Cobra command for output
//   - backupDir: Directory for the backup of a file it rewrites
//     (ctx init's per-run backup directory)
//   - force: If true, refresh an outdated ctx section (backed up
//     first)
//   - autoMerge: If true, skip interactive confirmation
//   - noPrompt: If true and autoMerge is not, skip a file without
//     ctx content instead of asking (a --caller run)
//
// Returns:
//   - error: Non-nil if CLAUDE.md is a symlink or not a regular
//     file, cannot be read, or a write fails
func HandleMd(
	cmd *cobra.Command, backupDir string, force, autoMerge, noPrompt bool,
) error {
	agentsExists, agentsErr := validate.ManagedTarget(cfgHook.FileAgentsMd)
	var agents []byte
	if agentsErr == nil && agentsExists {
		agents, agentsErr = ctxIo.SafeReadUserFile(cfgHook.FileAgentsMd)
	}
	// A refused or unreadable AGENTS.md was reported by its own step.
	if agentsErr != nil {
		initialize.BridgeSkippedUnmanaged(
			cmd, cfgClaude.Md, cfgHook.FileAgentsMd,
		)
		return nil
	}
	agentsTemplate, tplErr := agent.AgentsMd()
	if tplErr != nil {
		return errInit.ReadTemplate(cfgHook.FileAgentsMd, tplErr)
	}
	if !merge.SectionCurrent(entity.MergeParams{
		Filename:        cfgHook.FileAgentsMd,
		MarkerStart:     marker.AgentsStart,
		MarkerEnd:       marker.AgentsEnd,
		TemplateContent: agentsTemplate,
	}, string(agents)) {
		// Under --merge the AGENTS.md step writes the current block,
		// so its absence means that write failed and the step said
		// why: advising --merge again would loop.
		if autoMerge {
			initialize.BridgeSkippedUnmanaged(
				cmd, cfgClaude.Md, cfgHook.FileAgentsMd,
			)
			return nil
		}
		initialize.BridgeSkipped(cmd, cfgClaude.Md, cfgHook.FileAgentsMd)
		return nil
	}

	claudeExists, claudeErr := validate.ManagedTarget(cfgClaude.Md)
	if claudeErr != nil {
		return claudeErr
	}
	if claudeExists {
		existing, readErr := ctxIo.SafeReadUserFile(cfgClaude.Md)
		if readErr != nil {
			return errFs.FileRead(cfgClaude.Md, readErr)
		}
		content := string(existing)
		// The same file as AGENTS.md: a bridge would import itself.
		if strings.Contains(content, marker.AgentsStart) {
			initialize.CtxContentExists(cmd, cfgClaude.Md)
			return nil
		}
		if !strings.Contains(content, marker.CtxStart) &&
			claude.Imports(content, cfgHook.FileAgentsMd) {
			initialize.AlreadyImports(cmd, cfgClaude.Md, cfgHook.FileAgentsMd)
			return nil
		}
	}

	templateContent, err := readClaude.Md()
	if err != nil {
		return errInit.ReadTemplate(cfgClaude.Md, err)
	}

	created, mergeErr := merge.OrCreate(cmd, entity.MergeParams{
		Filename:        cfgClaude.Md,
		MarkerStart:     marker.CtxStart,
		MarkerEnd:       marker.CtxEnd,
		TemplateContent: templateContent,
		Force:           force,
		AutoMerge:       autoMerge,
		NoPrompt:        noPrompt,
		ConfirmPrompt:   desc.Text(text.DescKeyInitConfirmClaude),
		UpdateTextKey:   text.DescKeyWriteInitUpdatedCtxSection,
		BackupDir:       backupDir,
	})

	if mergeErr != nil {
		return mergeErr
	}

	if created {
		initialize.Created(cmd, cfgClaude.Md)
	}

	return nil
}
