//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package agents

import (
	"github.com/spf13/cobra"

	initAgents "github.com/ActiveMemory/ctx/internal/cli/initialize/core/agents"
	"github.com/ActiveMemory/ctx/internal/cli/initialize/core/backup"
	"github.com/ActiveMemory/ctx/internal/config/dir"
	cfgHook "github.com/ActiveMemory/ctx/internal/config/hook"
	ctxContext "github.com/ActiveMemory/ctx/internal/context/validate"
	"github.com/ActiveMemory/ctx/internal/validate"
	writeSetup "github.com/ActiveMemory/ctx/internal/write/setup"
)

// Deploy generates AGENTS.md in the project root.
//
// It goes through the same writer as ctx init
// (initialize/core/agents.HandleMd), so both commands produce the
// same file: a missing AGENTS.md is created from the template, one
// without ctx:agents markers is backed up and gets only the marked
// block after its H1, and one with markers is left alone (an
// outdated block gets a notice to run ctx init --merge). Setup never
// prompts and never refreshes an existing block. The backup goes to
// ctx init's per-run .context/.backup-init-*/ when .context/ exists,
// next to the file otherwise.
//
// Parameters:
//   - cmd: Cobra command for output messages
//
// Returns:
//   - error: Non-nil if the target is a symlink or not a regular file,
//     if .context/ cannot be checked, or if a file operation fails
func Deploy(cmd *cobra.Command) error {
	fileExists, validateErr := validate.ManagedTarget(cfgHook.FileAgentsMd)
	if validateErr != nil {
		return validateErr
	}

	// In a project with .context/ the backup joins ctx init's, in the
	// gitignored .context/.backup-init-*/. Setup can also run before
	// ctx init: with no .context/ the backup is a .bak next to the
	// file.
	hasContext, existsErr := ctxContext.Exists(dir.Context)
	if existsErr != nil {
		return existsErr
	}
	var backupDir string
	if hasContext {
		backupDir = backup.Dir()
	}
	if mdErr := initAgents.HandleMd(
		cmd, backupDir, false, true, true,
	); mdErr != nil {
		return mdErr
	}

	if !fileExists {
		writeSetup.InfoAgentsSummary(cmd)
	}
	return nil
}
