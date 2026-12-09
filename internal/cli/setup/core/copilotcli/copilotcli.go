//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package copilotcli

import (
	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/assets/read/agent"
	cfgHook "github.com/ActiveMemory/ctx/internal/config/hook"
	writeErr "github.com/ActiveMemory/ctx/internal/write/err"
	writeSetup "github.com/ActiveMemory/ctx/internal/write/setup"
)

// Deploy generates .github/hooks/ctx-hooks.json for GitHub
// Copilot CLI integration.
//
// The manifest invokes `ctx system ...` commands directly (with a
// repo-root cwd), so no wrapper scripts are shipped. Also writes
// .github/agents/ctx.md and
// .github/instructions/context.instructions.md for Copilot CLI.
// Each file that already exists is skipped, except the ctx skills,
// which are refreshed when they differ from the shipped copy.
//
// Parameters:
//   - cmd: Cobra command for output messages
//
// Returns:
//   - error: Non-nil if directory creation or file write fails
func Deploy(cmd *cobra.Command) error {
	// Write .github/hooks/ctx-hooks.json
	if hooksErr := deployGithubAsset(
		cmd,
		cfgHook.DirGitHubHooks, cfgHook.FileCopilotCLIHooksJSON,
		agent.CopilotCLIHooksJSON,
	); hooksErr != nil {
		return hooksErr
	}

	// Write .github/agents/ctx.md
	if agentErr := deployGithubAsset(
		cmd,
		cfgHook.DirGitHubAgents, cfgHook.FileAgentsCtxMd,
		agent.AgentsCtxMd,
	); agentErr != nil {
		writeErr.WarnFile(cmd, cfgHook.DirGitHubAgents, agentErr)
	}

	// Write .github/instructions/context.instructions.md
	if instrErr := deployGithubAsset(
		cmd,
		cfgHook.DirGitHubInstructions, cfgHook.FileInstructionsCtxMd,
		agent.InstructionsCtxMd,
	); instrErr != nil {
		writeErr.WarnFile(
			cmd, cfgHook.DirGitHubInstructions, instrErr,
		)
	}

	// Register ctx MCP server in ~/.copilot/mcp-config.json
	if mcpErr := ensureMCPConfig(cmd); mcpErr != nil {
		writeErr.WarnFile(
			cmd, cfgHook.FileMCPConfigJSON, mcpErr,
		)
	}

	// Write .github/skills/<name>/SKILL.md for Copilot CLI skills
	if skillErr := deploySkills(cmd); skillErr != nil {
		writeErr.WarnFile(cmd, cfgHook.DirGitHubSkills, skillErr)
	}

	writeSetup.InfoCopilotCLISummary(cmd)
	return nil
}
