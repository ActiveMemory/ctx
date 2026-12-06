//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package setup

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/agy"
	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	cfgAgy "github.com/ActiveMemory/ctx/internal/config/agy"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	cfgFreeHand "github.com/ActiveMemory/ctx/internal/config/freehand"
	"github.com/ActiveMemory/ctx/internal/config/hook"
	"github.com/ActiveMemory/ctx/internal/config/warn"
	"github.com/ActiveMemory/ctx/internal/entity"
	logWarn "github.com/ActiveMemory/ctx/internal/log/warn"
)

// Nudge prints a pre-built nudge box to stdout.
//
// Used by system hooks to emit nudge messages through the write layer
// rather than calling cmd.Println directly. In Antigravity mode the
// box is recorded for [AgyRespond].
//
// Parameters:
//   - cmd: Cobra command for output. Nil is a no-op.
//   - nudgeBox: fully formatted nudge box string.
func Nudge(cmd *cobra.Command, nudgeBox string) {
	if cmd == nil {
		return
	}
	if agy.Active() {
		agy.AddStep(nudgeBox)
		return
	}
	cmd.Println(nudgeBox)
}

// NudgeBlock prints a nudge box followed by an empty line.
// Empty box or nil cmd is a no-op. In Antigravity mode the box is
// recorded for [AgyRespond].
//
// Parameters:
//   - cmd: Cobra command for output. Nil is a no-op.
//   - nudgeBox: fully formatted nudge box string.
func NudgeBlock(cmd *cobra.Command, nudgeBox string) {
	if cmd == nil || nudgeBox == "" {
		return
	}
	if agy.Active() {
		agy.AddStep(nudgeBox)
		return
	}
	cmd.Println(nudgeBox)
	cmd.Println()
}

// Context delivers a message the agent must process. Nil cmd is a
// no-op.
//
// Claude Code and Codex get one JSON hook response line carrying
// msg as additionalContext (plain text would be ignored). In
// Antigravity mode msg is recorded for [AgyRespond].
//
// Parameters:
//   - cmd: Cobra command for output. Nil is a no-op.
//   - event: Claude hook event name, such as hook.EventPostToolUse
//   - msg: message text
func Context(cmd *cobra.Command, event, msg string) {
	if cmd == nil {
		return
	}
	if agy.Active() {
		agy.AddStep(msg)
		return
	}
	data, marshalErr := json.Marshal(response{
		Output: &responseOutput{HookEventName: event, AdditionalContext: msg},
	})
	if marshalErr != nil {
		logWarn.Warn(warn.Marshal, marshalErr)
		return
	}
	cmd.Println(string(data))
}

// Block blocks the tool call the hook checks. Nil cmd is a no-op.
//
// Claude Code gets a block response line at once. In Antigravity
// mode the deny is recorded for [AgyRespond].
//
// Parameters:
//   - cmd: Cobra command for output. Nil is a no-op.
//   - reason: explanation shown to the agent
func Block(cmd *cobra.Command, reason string) {
	if cmd == nil {
		return
	}
	if agy.Active() {
		agy.Deny(reason)
		return
	}
	data, marshalErr := json.Marshal(entity.BlockResponse{
		Decision: hook.DecisionBlock, Reason: reason,
	})
	if marshalErr != nil {
		logWarn.Warn(warn.Marshal, marshalErr)
		return
	}
	cmd.Println(string(data))
}

// Deny denies the tool call of a GitHub Copilot CLI tool event. Nil
// cmd is a no-op.
//
// Copilot CLI's preToolUse reads permissionDecision and not the keys
// of a block response, so it gets an [entity.PermissionResponse]
// line. In Antigravity mode the deny is recorded for [AgyRespond],
// as in [Block].
//
// Parameters:
//   - cmd: Cobra command for output. Nil is a no-op.
//   - reason: explanation shown to the agent
func Deny(cmd *cobra.Command, reason string) {
	if cmd == nil {
		return
	}
	if agy.Active() {
		agy.Deny(reason)
		return
	}
	data, marshalErr := json.Marshal(entity.PermissionResponse{
		Decision: hook.DecisionDeny, Reason: reason,
	})
	if marshalErr != nil {
		logWarn.Warn(warn.Marshal, marshalErr)
		return
	}
	cmd.Println(string(data))
}

// AgyRespond writes the one Antigravity response of a hook run, when
// the `ctx system` command returns (error paths included). Outside
// Antigravity mode it does nothing.
//
// A recorded deny is written as a decision, also after a failed run,
// so a blocked call never fails open. Otherwise the recorded steps
// become injectSteps when the run succeeded and the payload's event
// accepts them ([cfgAgy.InjectEvents]). Stdout stays empty in every
// other case: Antigravity reads that as no opinion, whereas `{}`
// would deny a PreToolUse call.
//
// Parameters:
//   - cmd: Cobra command for output. Nil is a no-op.
//   - runErr: error the hook run returned, or nil
//
// Returns:
//   - []string: recorded steps that were not written, for the caller
//     to queue for the next inject event; nil when there are none
func AgyRespond(cmd *cobra.Command, runErr error) []string {
	if cmd == nil || !agy.Active() {
		return nil
	}
	steps := agy.DrainSteps()
	if deny := agy.DenyReason(); deny != "" {
		cmd.Println(agy.FormatDecision(cfgAgy.DecisionDeny, deny))
		return steps
	}
	if runErr != nil || !cfgAgy.InjectEvents[agy.Event()] {
		return steps
	}
	if len(steps) > 0 {
		cmd.Println(agy.FormatInjectSteps(steps))
	}
	return nil
}

// InfoTool prints a tool integration section to stdout.
//
// The content is a pre-formatted multi-line text block loaded from
// commands.yaml. A trailing newline is not added: the content is
// expected to include its own formatting.
//
// Parameters:
//   - cmd: Cobra command for output
//   - content: Pre-formatted text block
func InfoTool(cmd *cobra.Command, content string) {
	cmd.Print(content)
}

// InfoCopilotSkipped reports that copilot instructions were skipped
// because the ctx marker already exists in the target file.
//
// Parameters:
//   - cmd: Cobra command for output
//   - targetFile: Path to the existing file
func InfoCopilotSkipped(cmd *cobra.Command, targetFile string) {
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteHookCopilotSkipped),
		targetFile))
	cmd.Println(desc.Text(text.DescKeyWriteHookCopilotForceHint))
}

// InfoCopilotMerged reports that copilot instructions were merged
// into an existing file.
//
// Parameters:
//   - cmd: Cobra command for output
//   - targetFile: Path to the merged file
func InfoCopilotMerged(cmd *cobra.Command, targetFile string) {
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteHookCopilotMerged),
		targetFile))
}

// InfoCopilotCreated reports that copilot instructions were created.
//
// Parameters:
//   - cmd: Cobra command for output
//   - targetFile: Path to the created file
func InfoCopilotCreated(cmd *cobra.Command, targetFile string) {
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteHookCopilotCreated),
		targetFile))
}

// InfoCopilotSessionsDir reports that the sessions directory was created.
//
// Parameters:
//   - cmd: Cobra command for output
//   - sessionsDir: Path to the sessions directory
func InfoCopilotSessionsDir(cmd *cobra.Command, sessionsDir string) {
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteHookCopilotSessionsDir),
		sessionsDir))
}

// InfoCopilotSummary prints the post-write summary for copilot.
//
// Parameters:
//   - cmd: Cobra command for output
func InfoCopilotSummary(cmd *cobra.Command) {
	cmd.Println()
	cmd.Println(desc.Text(text.DescKeyWriteHookCopilotSummary))
}

// InfoCopilotCLICreated reports that copilot-cli hook files were created.
//
// Parameters:
//   - cmd: Cobra command for output
//   - targetFile: Path to the created file
func InfoCopilotCLICreated(cmd *cobra.Command, targetFile string) {
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteHookCopilotCLICreated),
		targetFile))
}

// InfoAgentsSummary prints the post-write summary for AGENTS.md.
//
// Parameters:
//   - cmd: Cobra command for output
func InfoAgentsSummary(cmd *cobra.Command) {
	cmd.Println()
	cmd.Println(desc.Text(text.DescKeyWriteHookAgentsSummary))
}

// InfoOpenCodeCreated reports that an OpenCode integration file was
// created.
//
// Parameters:
//   - cmd: Cobra command for output
//   - targetFile: Path to the created file
func InfoOpenCodeCreated(cmd *cobra.Command, targetFile string) {
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteHookOpenCodeCreated),
		targetFile))
}

// InfoOpenCodeSkipped reports that an OpenCode integration file was
// skipped because it already exists.
//
// Parameters:
//   - cmd: Cobra command for output
//   - targetFile: Path to the existing file
func InfoOpenCodeSkipped(cmd *cobra.Command, targetFile string) {
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteHookOpenCodeSkipped),
		targetFile))
}

// InfoOpenCodeSummary prints the post-write summary for OpenCode.
//
// Parameters:
//   - cmd: Cobra command for output
func InfoOpenCodeSummary(cmd *cobra.Command) {
	cmd.Println()
	cmd.Println(desc.Text(text.DescKeyWriteHookOpenCodeSummary))
}

// InfoOpenCodeVersion reports the OpenCode major version that setup
// detected on PATH and is deploying for.
//
// Parameters:
//   - cmd: Cobra command for output
//   - installed: Major version the OpenCode binary reported
//   - deploy: OpenCode generation setup deploys for
func InfoOpenCodeVersion(cmd *cobra.Command, installed, deploy int) {
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteHookOpenCodeVersion), installed, deploy))
}

// InfoOpenCodeVersionKept reports that the OpenCode version could
// not be detected and setup kept the generation of the plugin
// already deployed in the project.
//
// Parameters:
//   - cmd: Cobra command for output
//   - major: OpenCode generation being kept
//   - env: Name of the override environment variable
func InfoOpenCodeVersionKept(cmd *cobra.Command, major int, env string) {
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteHookOpenCodeVersionKept), major, env))
}

// InfoOpenCodeVersionOverride reports that an environment override,
// not detection, selected the OpenCode major version.
//
// Parameters:
//   - cmd: Cobra command for output
//   - major: Selected OpenCode major version
//   - env: Name of the override environment variable
func InfoOpenCodeVersionOverride(cmd *cobra.Command, major int, env string) {
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteHookOpenCodeVersionOverride), major, env))
}

// InfoOpenCodeVersionAssumed reports that the OpenCode version could
// not be detected and no earlier OpenCode 2 setup was found, so setup
// fell back to OpenCode 1.
//
// Parameters:
//   - cmd: Cobra command for output
//   - env: Name of the override environment variable
func InfoOpenCodeVersionAssumed(cmd *cobra.Command, env string) {
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteHookOpenCodeVersionAssumed), env))
}

// InfoOpenCodeProbeFailed reports why `opencode --version` gave no
// version, ahead of the line that says which fallback was used.
//
// Parameters:
//   - cmd: Cobra command for output
//   - cause: Error the version probe returned
func InfoOpenCodeProbeFailed(cmd *cobra.Command, cause error) {
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteHookOpenCodeVersionProbe), cause))
}

// InfoOpenCodeDuplicateRemoved reports that setup removed a ctx
// entry from OpenCode 2's mcp.servers container, because the legacy
// mcp.ctx entry already serves both OpenCode generations.
//
// Parameters:
//   - cmd: Cobra command for output
func InfoOpenCodeDuplicateRemoved(cmd *cobra.Command) {
	cmd.Println(desc.Text(text.DescKeyWriteHookOpenCodeMCPDuplicate))
}

// InfoAgyCreated reports that an Antigravity integration file was created.
//
// Parameters:
//   - cmd: Cobra command for output
//   - targetFile: Path to the created file
func InfoAgyCreated(cmd *cobra.Command, targetFile string) {
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteHookAgyCreated),
		targetFile))
}

// InfoAgyMerged reports that ctx content was merged into an
// existing Antigravity integration file.
//
// Parameters:
//   - cmd: Cobra command for output
//   - targetFile: Path to the merged file
func InfoAgyMerged(cmd *cobra.Command, targetFile string) {
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteHookAgyMerged),
		targetFile))
}

// InfoAgySkipped reports that an Antigravity integration file was
// skipped because it is already up to date.
//
// Parameters:
//   - cmd: Cobra command for output
//   - targetFile: Path to the existing file
func InfoAgySkipped(cmd *cobra.Command, targetFile string) {
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteHookAgySkipped),
		targetFile))
}

// InfoAgyRejected reports that a foreign (not ctx-managed) file
// occupies an Antigravity integration path and was left untouched.
//
// Parameters:
//   - cmd: Cobra command for output
//   - targetFile: Path to the foreign file
func InfoAgyRejected(cmd *cobra.Command, targetFile string) {
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteHookAgyRejected),
		targetFile))
}

// InfoAgyPluginActive reports that the ctx Antigravity plugin is
// enabled, so hooks, MCP, and skills are not deployed per project.
//
// Parameters:
//   - cmd: Cobra command for output
func InfoAgyPluginActive(cmd *cobra.Command) {
	cmd.Println(desc.Text(text.DescKeyWriteHookAgyPluginActive))
}

// InfoAgyProjectAlso warns that a project-local .agents/hooks.json
// coexists with the enabled plugin, which would run every hook
// twice; names the file to remove.
//
// Parameters:
//   - cmd: Cobra command for output
func InfoAgyProjectAlso(cmd *cobra.Command) {
	cmd.Println(desc.Text(text.DescKeyWriteHookAgyProjectAlso))
}

// InfoAgySummary prints the post-write summary for Antigravity.
//
// Parameters:
//   - cmd: Cobra command for output
func InfoAgySummary(cmd *cobra.Command) {
	cmd.Println()
	cmd.Println(desc.Text(text.DescKeyWriteHookAgySummary))
}

// InfoAgySummaryPlugin prints the post-write summary for the
// plugin-enabled short-circuit: hooks, MCP, and skills come from
// the installed plugin, so only AGENTS.md was deployed.
//
// Parameters:
//   - cmd: Cobra command for output
func InfoAgySummaryPlugin(cmd *cobra.Command) {
	cmd.Println()
	cmd.Println(desc.Text(text.DescKeyWriteHookAgySummaryPlugin))
}

// InfoAgyState prints the detection state line for
// `ctx setup agy`.
//
// Parameters:
//   - cmd: Cobra command for output
//   - stateLabel: human-readable detection state
func InfoAgyState(cmd *cobra.Command, stateLabel string) {
	cmd.Println()
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteHookAgyState), stateLabel))
}

// InfoAgyPluginPreview reports where `ctx setup agy --plugin` would
// install the embedded plugin, without writing it.
//
// Parameters:
//   - cmd: Cobra command for output
//   - dir: target plugin directory
//   - files: number of embedded plugin files
func InfoAgyPluginPreview(cmd *cobra.Command, dir string, files int) {
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteHookAgyPluginPreview), files, dir))
}

// InfoAgyPluginWritten reports the result of installing the
// embedded plugin.
//
// Parameters:
//   - cmd: Cobra command for output
//   - dir: plugin directory written
//   - written: files created or updated
//   - unchanged: files already up to date
//   - removed: stale skill files removed
func InfoAgyPluginWritten(
	cmd *cobra.Command, dir string, written, unchanged, removed int,
) {
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteHookAgyPluginWritten),
		dir, written, unchanged, removed))
}

// InfoAgyUnguarded warns that the Antigravity hooks just deployed
// carry no ctx-absent guard, which setup cannot write on Windows.
//
// Parameters:
//   - cmd: Cobra command for output
func InfoAgyUnguarded(cmd *cobra.Command) {
	cmd.Println(desc.Text(text.DescKeyWriteHookAgyUnguarded))
}

// InfoCodexCreated reports that a Codex integration file was created.
//
// Parameters:
//   - cmd: Cobra command for output
//   - targetFile: Path to the created file
func InfoCodexCreated(cmd *cobra.Command, targetFile string) {
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteHookCodexCreated),
		targetFile))
}

// InfoCodexMerged reports that ctx content was merged into an
// existing Codex integration file.
//
// Parameters:
//   - cmd: Cobra command for output
//   - targetFile: Path to the merged file
func InfoCodexMerged(cmd *cobra.Command, targetFile string) {
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteHookCodexMerged),
		targetFile))
}

// InfoCodexSkipped reports that a Codex integration file was
// skipped because it is already up to date.
//
// Parameters:
//   - cmd: Cobra command for output
//   - targetFile: Path to the existing file
func InfoCodexSkipped(cmd *cobra.Command, targetFile string) {
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteHookCodexSkipped),
		targetFile))
}

// InfoCodexRejected reports that a foreign (not ctx-managed) file
// occupies a Codex integration path and was left untouched.
//
// Parameters:
//   - cmd: Cobra command for output
//   - targetFile: Path to the foreign file
func InfoCodexRejected(cmd *cobra.Command, targetFile string) {
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteHookCodexRejected),
		targetFile))
}

// InfoCodexPluginActive reports that the ctx Codex plugin is
// enabled, so hooks, MCP, and skills are not deployed per project.
//
// Parameters:
//   - cmd: Cobra command for output
func InfoCodexPluginActive(cmd *cobra.Command) {
	cmd.Println(desc.Text(text.DescKeyWriteHookCodexPluginActive))
}

// InfoCodexPluginWrongVariant warns that the enabled ctx Codex
// plugin is the legacy Claude Code variant and that the
// project-local route is being deployed instead.
//
// Parameters:
//   - cmd: Cobra command for output
func InfoCodexPluginWrongVariant(cmd *cobra.Command) {
	cmd.Println(desc.Text(text.DescKeyWriteHookCodexPluginWrongVariant))
	cmd.Println()
}

// InfoCodexProjectAlso warns that a project-local .codex/hooks.json
// coexists with the enabled plugin, which would run every hook
// twice; names the file to remove.
//
// Parameters:
//   - cmd: Cobra command for output
func InfoCodexProjectAlso(cmd *cobra.Command) {
	cmd.Println(desc.Text(text.DescKeyWriteHookCodexProjectAlso))
}

// InfoCodexSummary prints the post-write summary for Codex,
// ending with the /hooks trust reminder.
//
// Parameters:
//   - cmd: Cobra command for output
func InfoCodexSummary(cmd *cobra.Command) {
	cmd.Println()
	cmd.Println(desc.Text(text.DescKeyWriteHookCodexSummary))
}

// InfoCodexSummaryPlugin prints the post-write summary for the
// plugin-enabled short-circuit: hooks, MCP, and skills come from
// the installed plugin, so only AGENTS.md was deployed and no
// project-local trust step applies.
//
// Parameters:
//   - cmd: Cobra command for output
func InfoCodexSummaryPlugin(cmd *cobra.Command) {
	cmd.Println()
	cmd.Println(desc.Text(text.DescKeyWriteHookCodexSummaryPlugin))
}

// InfoCodexState prints the detection state line for
// `ctx setup codex`.
//
// Parameters:
//   - cmd: Cobra command for output
//   - stateLabel: human-readable detection state
func InfoCodexState(cmd *cobra.Command, stateLabel string) {
	cmd.Println()
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteHookCodexState), stateLabel))
}

// InfoFreeHandCreated reports that a FreeHand integration file was
// created.
//
// Parameters:
//   - cmd: Cobra command for output
//   - targetFile: Path to the created file
func InfoFreeHandCreated(cmd *cobra.Command, targetFile string) {
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteHookFreeHandCreated),
		targetFile))
}

// InfoFreeHandMerged reports that ctx content was merged into an
// existing FreeHand integration file.
//
// Parameters:
//   - cmd: Cobra command for output
//   - targetFile: Path to the merged file
func InfoFreeHandMerged(cmd *cobra.Command, targetFile string) {
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteHookFreeHandMerged),
		targetFile))
}

// InfoFreeHandSkipped reports that a FreeHand integration file was
// skipped because it is already up to date.
//
// Parameters:
//   - cmd: Cobra command for output
//   - targetFile: Path to the existing file
func InfoFreeHandSkipped(cmd *cobra.Command, targetFile string) {
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteHookFreeHandSkipped),
		targetFile))
}

// InfoFreeHandRejected reports that a foreign (not ctx-managed) file
// occupies a FreeHand integration path and was left untouched.
//
// Parameters:
//   - cmd: Cobra command for output
//   - targetFile: Path to the foreign file
func InfoFreeHandRejected(cmd *cobra.Command, targetFile string) {
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteHookFreeHandRejected),
		targetFile))
}

// InfoFreeHandState prints the detected FreeHand environment state
// for `ctx setup freehand`: binary availability, global post_turn
// hook status, and current repository trust state.
//
// Parameters:
//   - cmd: Cobra command for output
//   - binaryFound: true when `freehand` was found on PATH
//   - hookConfigured: true when config.json contains the ctx post_turn hook
//   - configErr: why `--write` cannot update config.json, or nil
//   - trustState: FreeHand projects map value ("trusted", "untrusted", or "")
func InfoFreeHandState(
	cmd *cobra.Command,
	binaryFound, hookConfigured bool,
	configErr error,
	trustState string,
) {
	binaryLabel := desc.Text(
		text.DescKeyWriteHookFreeHandBinaryAbsent,
	)
	if binaryFound {
		binaryLabel = desc.Text(
			text.DescKeyWriteHookFreeHandBinaryFound,
		)
	}
	hookLabel := desc.Text(
		text.DescKeyWriteHookFreeHandHookAbsent,
	)
	switch {
	case hookConfigured:
		hookLabel = desc.Text(
			text.DescKeyWriteHookFreeHandHookConfigured,
		)
	case configErr != nil:
		hookLabel = fmt.Sprintf(desc.Text(
			text.DescKeyWriteHookFreeHandHookBlocked,
		), configErr)
	}
	trustLabel := desc.Text(
		text.DescKeyWriteHookFreeHandTrustUnset,
	)
	switch trustState {
	case cfgFreeHand.TrustTrusted:
		trustLabel = desc.Text(
			text.DescKeyWriteHookFreeHandTrustTrusted,
		)
	case cfgFreeHand.TrustUntrusted:
		trustLabel = desc.Text(
			text.DescKeyWriteHookFreeHandTrustUntrusted,
		)
	}
	cmd.Println()
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteHookFreeHandState),
		binaryLabel, hookLabel, trustLabel,
	))
	if trustState != cfgFreeHand.TrustTrusted {
		cmd.Println(desc.Text(
			text.DescKeyWriteHookFreeHandTrustHint,
		))
	}
}

// InfoFreeHandSummary prints the post-write summary for FreeHand,
// ending with the folder-trust reminder.
//
// Parameters:
//   - cmd: Cobra command for output
func InfoFreeHandSummary(cmd *cobra.Command) {
	cmd.Println()
	cmd.Println(desc.Text(text.DescKeyWriteHookFreeHandSummary))
}

// InfoPiCreated reports that a Pi integration file was created.
//
// Parameters:
//   - cmd: Cobra command for output
//   - targetFile: Path to the created file
func InfoPiCreated(cmd *cobra.Command, targetFile string) {
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteHookPiCreated),
		targetFile))
}

// InfoPiSkipped reports that a Pi integration file was skipped
// because it already exists.
//
// Parameters:
//   - cmd: Cobra command for output
//   - targetFile: Path to the existing file
func InfoPiSkipped(cmd *cobra.Command, targetFile string) {
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteHookPiSkipped),
		targetFile))
}

// InfoPiSummary prints the post-write summary for Pi.
//
// Parameters:
//   - cmd: Cobra command for output
func InfoPiSummary(cmd *cobra.Command) {
	cmd.Println()
	cmd.Println(desc.Text(text.DescKeyWriteHookPiSummary))
}

// InfoCopilotCLISkipped reports that copilot-cli hooks were skipped
// because they already exist.
//
// Parameters:
//   - cmd: Cobra command for output
//   - targetFile: Path to the existing file
func InfoCopilotCLISkipped(cmd *cobra.Command, targetFile string) {
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteHookCopilotCLISkipped),
		targetFile))
}

// InfoCopilotCLIRefreshed reports that a copilot-cli skill that
// differed from the shipped copy was replaced by it.
//
// Parameters:
//   - cmd: Cobra command for output
//   - targetFile: Path to the refreshed file
func InfoCopilotCLIRefreshed(cmd *cobra.Command, targetFile string) {
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteHookCopilotCLIRefreshed),
		targetFile))
}

// InfoCopilotCLISummary prints the post-write summary for copilot-cli.
//
// Parameters:
//   - cmd: Cobra command for output
func InfoCopilotCLISummary(cmd *cobra.Command) {
	cmd.Println()
	cmd.Println(desc.Text(text.DescKeyWriteHookCopilotCLISummary))
}

// InfoUnknownTool prints the unknown tool message.
//
// Parameters:
//   - cmd: Cobra command for output
//   - tool: The unrecognized tool name
func InfoUnknownTool(cmd *cobra.Command, tool string) {
	cmd.Println(fmt.Sprintf(desc.Text(text.DescKeyWriteHookUnknownTool), tool))
}

// Separator prints a blank line between hook output sections.
//
// Parameters:
//   - cmd: Cobra command for output. Nil is a no-op.
func Separator(cmd *cobra.Command) {
	if cmd == nil {
		return
	}
	cmd.Println()
}

// Content prints raw hook content to stdout.
//
// Parameters:
//   - cmd: Cobra command for output. Nil is a no-op.
//   - content: Pre-rendered content string.
func Content(cmd *cobra.Command, content string) {
	if cmd == nil {
		return
	}
	cmd.Print(content)
}

// InfoCursorIntegration prints Cursor integration instructions.
//
// Parameters:
//   - cmd: Cobra command for output
func InfoCursorIntegration(cmd *cobra.Command) {
	cmd.Println(desc.Text(text.DescKeyWriteSetupCursorHead))
	cmd.Println(desc.Text(text.DescKeyWriteSetupCursorRun))
	cmd.Println(desc.Text(text.DescKeyWriteSetupCursorMCP))
	cmd.Println(desc.Text(text.DescKeyWriteSetupCursorSync))
}

// InfoKiroIntegration prints Kiro integration instructions.
//
// Parameters:
//   - cmd: Cobra command for output
func InfoKiroIntegration(cmd *cobra.Command) {
	cmd.Println(desc.Text(text.DescKeyWriteSetupKiroHead))
	cmd.Println(desc.Text(text.DescKeyWriteSetupKiroRun))
	cmd.Println(desc.Text(text.DescKeyWriteSetupKiroMCP))
	cmd.Println(desc.Text(text.DescKeyWriteSetupKiroSync))
}

// InfoClineIntegration prints Cline integration instructions.
//
// Parameters:
//   - cmd: Cobra command for output
func InfoClineIntegration(cmd *cobra.Command) {
	cmd.Println(desc.Text(text.DescKeyWriteSetupClineHead))
	cmd.Println(desc.Text(text.DescKeyWriteSetupClineRun))
	cmd.Println(desc.Text(text.DescKeyWriteSetupClineMCP))
	cmd.Println(desc.Text(text.DescKeyWriteSetupClineSync))
}

// DeployComplete prints the completion message for a tool setup.
//
// Parameters:
//   - cmd: Cobra command for output
//   - tool: Tool name (e.g., "Cursor", "Kiro", "Cline")
//   - mcpPath: Path to the MCP config file
//   - steeringPath: Path to the steering directory
func DeployComplete(cmd *cobra.Command, tool, mcpPath, steeringPath string) {
	cmd.Println()
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteSetupDeployComplete), tool))
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteSetupDeployMCP), mcpPath))
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteSetupDeploySteering),
		steeringPath))
}

// DeployFileExists prints that a file already exists and was skipped.
//
// Parameters:
//   - cmd: Cobra command for output
//   - path: Path to the existing file
func DeployFileExists(cmd *cobra.Command, path string) {
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteSetupDeployExists), path))
}

// DeployFileCreated prints that a file was created.
//
// Parameters:
//   - cmd: Cobra command for output
//   - path: Path to the created file
func DeployFileCreated(cmd *cobra.Command, path string) {
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteSetupDeployCreated), path))
}

// DeploySteeringSynced prints that a steering file was synced.
//
// Parameters:
//   - cmd: Cobra command for output
//   - name: Name of the synced file
func DeploySteeringSynced(cmd *cobra.Command, name string) {
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteSetupDeploySynced), name))
}

// DeploySteeringSkipped prints that a steering file was skipped.
//
// Parameters:
//   - cmd: Cobra command for output
//   - name: Name of the skipped file
func DeploySteeringSkipped(cmd *cobra.Command, name string) {
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteSetupDeploySkipSteer),
		name))
}

// DeployNoSteering prints that no steering files are
// available to sync.
//
// Parameters:
//   - cmd: Cobra command for output
func DeployNoSteering(cmd *cobra.Command) {
	cmd.Println(desc.Text(
		text.DescKeyWriteSetupNoSteeringToSync))
}
