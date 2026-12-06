//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package text

// DescKeys for hook messages.
const (
	// DescKeyHookAgy is the text key for hook agy messages.
	DescKeyHookAgy = "hook.agy"
	// DescKeyHookAgyBothRoutes is the text key for the session-start
	// warning when the ctx Antigravity plugin and the project-local
	// hooks are both active.
	DescKeyHookAgyBothRoutes = "hook.agy-both-routes"
	// DescKeyHookAider is the text key for hook aider messages.
	DescKeyHookAider = "hook.aider"
	// DescKeyHookAgents is the text key for hook agents messages.
	DescKeyHookAgents = "hook.agents"
	// DescKeyHookCodex is the text key for hook codex messages.
	DescKeyHookCodex = "hook.codex"
	// DescKeyHookCopilot is the text key for hook copilot messages.
	DescKeyHookCopilot = "hook.copilot"
	// DescKeyHookCopilotCLI is the text key for hook copilot cli messages.
	DescKeyHookCopilotCLI = "hook.copilot-cli"
	// DescKeyHookFreeHand is the text key for hook freehand messages.
	DescKeyHookFreeHand = "hook.freehand"
	// DescKeyHookOpenCode is the text key for hook opencode messages.
	DescKeyHookOpenCode = "hook.opencode"
	// DescKeyHookPi is the text key for hook pi messages.
	DescKeyHookPi = "hook.pi"
	// DescKeyHookSupportedTools is the text key for hook supported tools messages.
	DescKeyHookSupportedTools = "hook.supported-tools"
	// DescKeyHookWindsurf is the text key for hook windsurf messages.
	DescKeyHookWindsurf = "hook.windsurf"
)

// DescKeys for hook write output.
const (
	// DescKeyWriteHookAgyCreated is the text key for write hook agy
	// created messages.
	DescKeyWriteHookAgyCreated = "write.hook-agy-created"
	// DescKeyWriteHookAgyMerged is the text key for write hook agy
	// merged messages.
	DescKeyWriteHookAgyMerged = "write.hook-agy-merged"
	// DescKeyWriteHookAgySkipped is the text key for write hook agy
	// skipped messages.
	DescKeyWriteHookAgySkipped = "write.hook-agy-skipped"
	// DescKeyWriteHookAgyRejected is the text key for write hook agy
	// rejected (foreign file) messages.
	DescKeyWriteHookAgyRejected = "write.hook-agy-rejected"
	// DescKeyWriteHookAgyPluginActive is the text key for the notice
	// printed when the ctx Antigravity plugin is already enabled.
	DescKeyWriteHookAgyPluginActive = "write.hook-agy-plugin-active"
	// DescKeyWriteHookAgyProjectAlso is the text key for the warning
	// that project-local hooks coexist with the enabled plugin.
	DescKeyWriteHookAgyProjectAlso = "write.hook-agy-project-also"
	// DescKeyWriteHookAgySummary is the text key for write hook agy
	// summary messages.
	DescKeyWriteHookAgySummary = "write.hook-agy-summary"
	// DescKeyWriteHookAgySummaryPlugin is the text key for the
	// summary printed when the ctx Antigravity plugin provides
	// hooks/MCP/skills and only AGENTS.md was deployed.
	DescKeyWriteHookAgySummaryPlugin = "write.hook-agy-summary-plugin"
	// DescKeyWriteHookAgyState is the text key for the detection state
	// line printed by `ctx setup agy`.
	DescKeyWriteHookAgyState = "write.hook-agy-state"
	// DescKeyWriteHookAgyStateConfigured is the state label used when
	// the project-local Antigravity integration is already deployed.
	DescKeyWriteHookAgyStateConfigured = "write.hook-agy-state-configured"
	// DescKeyWriteHookAgyStateAbsent labels the state where the agy
	// binary is not on PATH.
	DescKeyWriteHookAgyStateAbsent = "write.hook-agy-state-absent"
	// DescKeyWriteHookAgyStateNotInstalled labels the state where agy
	// is present but the ctx plugin is not installed.
	DescKeyWriteHookAgyStateNotInstalled = "write.hook-agy-state-not-installed"
	// DescKeyWriteHookAgyStateNotEnabled labels the state where the ctx
	// plugin is installed but not enabled.
	DescKeyWriteHookAgyStateNotEnabled = "write.hook-agy-state-not-enabled"
	// DescKeyWriteHookAgyStateReady labels the state where agy and the
	// ctx plugin are both present and enabled.
	DescKeyWriteHookAgyStateReady = "write.hook-agy-state-ready"
	// DescKeyWriteHookAgyPluginPreview previews the plugin install of
	// `ctx setup agy --plugin` without --write.
	DescKeyWriteHookAgyPluginPreview = "write.hook-agy-plugin-preview"
	// DescKeyWriteHookAgyPluginWritten reports the plugin install of
	// `ctx setup agy --plugin --write`.
	DescKeyWriteHookAgyPluginWritten = "write.hook-agy-plugin-written"
	// DescKeyWriteHookAgyPluginNotEnabled tells the user to enable an
	// installed plugin that is not enabled.
	DescKeyWriteHookAgyPluginNotEnabled = "write.hook-agy-plugin-not-enabled"
	// DescKeyWriteHookAgyUnguarded warns that hooks written on Windows
	// carry no ctx-absent guard.
	DescKeyWriteHookAgyUnguarded = "write.hook-agy-unguarded"
	// DescKeyWriteHookAgentsSummary is the text key for write hook agents summary
	// messages.
	DescKeyWriteHookAgentsSummary = "write.hook-agents-summary"
	// DescKeyWriteHookCodexCreated is the text key for write hook codex
	// created messages.
	DescKeyWriteHookCodexCreated = "write.hook-codex-created"
	// DescKeyWriteHookCodexMerged is the text key for write hook codex
	// merged messages.
	DescKeyWriteHookCodexMerged = "write.hook-codex-merged"
	// DescKeyWriteHookCodexSkipped is the text key for write hook codex
	// skipped messages.
	DescKeyWriteHookCodexSkipped = "write.hook-codex-skipped"
	// DescKeyWriteHookCodexRejected is the text key for write hook codex
	// rejected (foreign file) messages.
	DescKeyWriteHookCodexRejected = "write.hook-codex-rejected"
	// DescKeyWriteHookCodexPluginActive is the text key for the notice
	// printed when the ctx Codex plugin already provides hooks/skills/MCP.
	DescKeyWriteHookCodexPluginActive = "write.hook-codex-plugin-active"
	// DescKeyWriteHookCodexProjectAlso is the text key for the warning
	// that project-local hooks coexist with the enabled plugin.
	DescKeyWriteHookCodexProjectAlso = "write.hook-codex-project-also"
	// DescKeyWriteHookCodexPluginWrongVariant is the text key for the
	// warning printed when the enabled plugin is the legacy Claude
	// Code variant and the project-local route is deployed instead.
	DescKeyWriteHookCodexPluginWrongVariant = "write.hook-codex-plugin-wrong-variant"
	// DescKeyWriteHookCodexSummary is the text key for write hook codex
	// summary messages.
	DescKeyWriteHookCodexSummary = "write.hook-codex-summary"
	// DescKeyWriteHookCodexSummaryPlugin is the text key for the
	// summary printed when the ctx Codex plugin provides
	// hooks/MCP/skills and only AGENTS.md was deployed.
	DescKeyWriteHookCodexSummaryPlugin = "write.hook-codex-summary-plugin"
	// DescKeyWriteHookCodexState is the text key for the detection state
	// line printed by `ctx setup codex`.
	DescKeyWriteHookCodexState = "write.hook-codex-state"
	// DescKeyWriteHookCodexStateConfigured is the state label used when
	// the project-local Codex integration is already deployed.
	DescKeyWriteHookCodexStateConfigured = "write.hook-codex-state-configured"
	// DescKeyWriteHookCodexStateAbsent labels the state where the codex
	// binary is not on PATH.
	DescKeyWriteHookCodexStateAbsent = "write.hook-codex-state-absent"
	// DescKeyWriteHookCodexStateNotInstalled labels the state where codex
	// is present but the ctx plugin is not in its plugin cache.
	DescKeyWriteHookCodexStateNotInstalled = "write.hook-codex-state-not-installed"
	// DescKeyWriteHookCodexStateNotEnabled labels the state where the ctx
	// plugin is cached but not enabled in config.toml.
	DescKeyWriteHookCodexStateNotEnabled = "write.hook-codex-state-not-enabled"
	// DescKeyWriteHookCodexStateReady labels the state where codex and the
	// ctx plugin are both present and enabled.
	DescKeyWriteHookCodexStateReady = "write.hook-codex-state-ready"
	// DescKeyWriteHookCopilotCLICreated is the text key for write hook copilot
	// cli created messages.
	DescKeyWriteHookCopilotCLICreated = "write.hook-copilot-cli-created"
	// DescKeyWriteHookCopilotCLIRefreshed is the text key for write hook
	// copilot cli refreshed messages.
	DescKeyWriteHookCopilotCLIRefreshed = "write.hook-copilot-cli-refreshed"
	// DescKeyWriteHookCopilotCLISkipped is the text key for write hook copilot
	// cli skipped messages.
	DescKeyWriteHookCopilotCLISkipped = "write.hook-copilot-cli-skipped"
	// DescKeyWriteHookCopilotCLISummary is the text key for write hook copilot
	// cli summary messages.
	DescKeyWriteHookCopilotCLISummary = "write.hook-copilot-cli-summary"
	// DescKeyWriteHookCopilotCreated is the text key for write hook copilot
	// created messages.
	DescKeyWriteHookCopilotCreated = "write.hook-copilot-created"
	// DescKeyWriteHookCopilotForceHint is the text key for write hook copilot
	// force hint messages.
	DescKeyWriteHookCopilotForceHint = "write.hook-copilot-force-hint"
	// DescKeyWriteHookCopilotMerged is the text key for write hook copilot merged
	// messages.
	DescKeyWriteHookCopilotMerged = "write.hook-copilot-merged"
	// DescKeyWriteHookCopilotSessionsDir is the text key for write hook copilot
	// sessions dir messages.
	DescKeyWriteHookCopilotSessionsDir = "write.hook-copilot-sessions-dir"
	// DescKeyWriteHookCopilotSkipped is the text key for write hook copilot
	// skipped messages.
	DescKeyWriteHookCopilotSkipped = "write.hook-copilot-skipped"
	// DescKeyWriteHookCopilotSummary is the text key for write hook copilot
	// summary messages.
	DescKeyWriteHookCopilotSummary = "write.hook-copilot-summary"
	// DescKeyWriteHookFreeHandCreated is the text key for write hook
	// freehand created messages.
	DescKeyWriteHookFreeHandCreated = "write.hook-freehand-created"
	// DescKeyWriteHookFreeHandMerged is the text key for write hook
	// freehand merged messages.
	DescKeyWriteHookFreeHandMerged = "write.hook-freehand-merged"
	// DescKeyWriteHookFreeHandSkipped is the text key for write hook
	// freehand skipped messages.
	DescKeyWriteHookFreeHandSkipped = "write.hook-freehand-skipped"
	// DescKeyWriteHookFreeHandRejected is the text key for write hook
	// freehand rejected (foreign file) messages.
	DescKeyWriteHookFreeHandRejected = "write.hook-freehand-rejected"
	// DescKeyWriteHookFreeHandState is the text key for the FreeHand
	// detection status block printed by `ctx setup freehand`.
	DescKeyWriteHookFreeHandState = "write.hook-freehand-state"
	// DescKeyWriteHookFreeHandBinaryFound labels the state when the
	// freehand binary is on PATH.
	DescKeyWriteHookFreeHandBinaryFound = "write.hook-freehand-binary-found"
	// DescKeyWriteHookFreeHandBinaryAbsent labels the state when the
	// freehand binary is not on PATH.
	DescKeyWriteHookFreeHandBinaryAbsent = "write.hook-freehand-binary-absent"
	// DescKeyWriteHookFreeHandHookConfigured labels the state when the
	// ctx post_turn hook is present in config.json.
	DescKeyWriteHookFreeHandHookConfigured = "write.hook-freehand-hook-configured"
	// DescKeyWriteHookFreeHandHookAbsent labels the state when the ctx
	// post_turn hook is not yet present in config.json.
	DescKeyWriteHookFreeHandHookAbsent = "write.hook-freehand-hook-absent"
	// DescKeyWriteHookFreeHandHookBlocked labels the state when
	// `ctx setup freehand --write` cannot update config.json.
	DescKeyWriteHookFreeHandHookBlocked = "write.hook-freehand-hook-blocked"
	// DescKeyWriteHookFreeHandTrustTrusted labels a trusted repository.
	DescKeyWriteHookFreeHandTrustTrusted = "write.hook-freehand-trust-trusted"
	// DescKeyWriteHookFreeHandTrustUntrusted labels an untrusted
	// repository.
	DescKeyWriteHookFreeHandTrustUntrusted = "write.hook-freehand-trust-untrusted"
	// DescKeyWriteHookFreeHandTrustUnset labels a repository with no
	// trust entry yet in config.json.
	DescKeyWriteHookFreeHandTrustUnset = "write.hook-freehand-trust-unset"
	// DescKeyWriteHookFreeHandTrustHint prints the folder-trust
	// reminder when the current repository is not yet trusted.
	DescKeyWriteHookFreeHandTrustHint = "write.hook-freehand-trust-hint"
	// DescKeyWriteHookFreeHandSummary is the text key for write hook
	// freehand summary messages.
	DescKeyWriteHookFreeHandSummary = "write.hook-freehand-summary"
	// DescKeyWriteHookOpenCodeCreated is the text key for write hook opencode
	// created messages.
	DescKeyWriteHookOpenCodeCreated = "write.hook-opencode-created"
	// DescKeyWriteHookOpenCodeSkipped is the text key for write hook opencode
	// skipped messages.
	DescKeyWriteHookOpenCodeSkipped = "write.hook-opencode-skipped"
	// DescKeyWriteHookOpenCodeSummary is the text key for write hook opencode
	// summary messages.
	DescKeyWriteHookOpenCodeSummary = "write.hook-opencode-summary"
	// DescKeyWriteHookOpenCodeVersion is the text key for write hook opencode
	// version messages.
	DescKeyWriteHookOpenCodeVersion = "write.hook-opencode-version"
	// DescKeyWriteHookOpenCodeVersionOverride is the text key for write hook
	// opencode version override messages.
	DescKeyWriteHookOpenCodeVersionOverride = "write.hook-opencode-version-override"
	// DescKeyWriteHookOpenCodeVersionKept is the text key for write hook
	// opencode version kept messages.
	DescKeyWriteHookOpenCodeVersionKept = "write.hook-opencode-version-kept"
	// DescKeyWriteHookOpenCodeVersionAssumed is the text key for write hook
	// opencode version assumed messages.
	DescKeyWriteHookOpenCodeVersionAssumed = "write.hook-opencode-version-assumed"
	// DescKeyWriteHookOpenCodeVersionProbe is the text key for write hook
	// opencode version probe failure messages.
	DescKeyWriteHookOpenCodeVersionProbe = "write.hook-opencode-version-probe"
	// DescKeyWriteHookOpenCodeMCPDuplicate is the text key for write hook
	// opencode duplicate mcp entry messages.
	DescKeyWriteHookOpenCodeMCPDuplicate = "write.hook-opencode-mcp-duplicate"
	// DescKeyWriteHookPiCreated is the text key for write hook pi created
	// messages.
	DescKeyWriteHookPiCreated = "write.hook-pi-created"
	// DescKeyWriteHookPiSkipped is the text key for write hook pi skipped
	// messages.
	DescKeyWriteHookPiSkipped = "write.hook-pi-skipped"
	// DescKeyWriteHookPiSummary is the text key for write hook pi summary
	// messages.
	DescKeyWriteHookPiSummary = "write.hook-pi-summary"
	// DescKeyWriteHookUnknownTool is the text key for write hook unknown tool
	// messages.
	DescKeyWriteHookUnknownTool = "write.hook-unknown-tool"
)
