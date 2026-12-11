//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package freehand

import (
	"github.com/spf13/cobra"

	coreAgents "github.com/ActiveMemory/ctx/internal/cli/setup/core/agents"
	cfgHook "github.com/ActiveMemory/ctx/internal/config/hook"
	cfgSetup "github.com/ActiveMemory/ctx/internal/config/setup"
	writeErr "github.com/ActiveMemory/ctx/internal/write/err"
	writeSetup "github.com/ActiveMemory/ctx/internal/write/setup"
)

// Deploy generates all Microsoft FreeHand integration artifacts.
//
// Merges the global post_turn hook into `$FREEHAND_HOME/config.json`
// (default `~/.freehand/config.json`), marker-merges `AGENTS.md`, and
// deploys `.freehand/skills/ctx-*/SKILL.md` plus `references/`.
// AGENTS.md and skills failures emit a warning. A config.json failure
// does not stop those steps, but it suppresses the summary and is
// returned once they finish.
//
// Parameters:
//   - cmd: Cobra command for output messages
//
// Returns:
//   - error: non-nil when config.json could not be updated
func Deploy(cmd *cobra.Command) error {
	cfgErr := ensureConfig(cmd)

	if agentsErr := coreAgents.Deploy(cmd); agentsErr != nil {
		writeErr.WarnFile(cmd, cfgHook.FileAgentsMd, agentsErr)
	}

	if skillErr := deploySkills(cmd); skillErr != nil {
		writeErr.WarnFile(cmd, cfgSetup.SkillsPathFreeHand, skillErr)
	}

	if cfgErr != nil {
		// A runtime failure, not a usage error: keep cobra's help
		// dump from burying it.
		cmd.SilenceUsage = true
		return cfgErr
	}
	writeSetup.InfoFreeHandSummary(cmd)
	return nil
}
