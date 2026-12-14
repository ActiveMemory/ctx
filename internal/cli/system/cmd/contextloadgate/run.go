//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package contextloadgate

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/agy"
	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	coreBudget "github.com/ActiveMemory/ctx/internal/cli/agent/core/budget"
	coreSteering "github.com/ActiveMemory/ctx/internal/cli/agent/core/steering"
	"github.com/ActiveMemory/ctx/internal/cli/change/core/detect"
	"github.com/ActiveMemory/ctx/internal/cli/change/core/render"
	changeCore "github.com/ActiveMemory/ctx/internal/cli/change/core/scan"
	coreCheck "github.com/ActiveMemory/ctx/internal/cli/system/core/check"
	"github.com/ActiveMemory/ctx/internal/cli/system/core/health"
	"github.com/ActiveMemory/ctx/internal/cli/system/core/load"
	"github.com/ActiveMemory/ctx/internal/cli/system/core/nudge"
	coreSession "github.com/ActiveMemory/ctx/internal/cli/system/core/session"
	"github.com/ActiveMemory/ctx/internal/cli/system/core/state"
	"github.com/ActiveMemory/ctx/internal/config/ctx"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	"github.com/ActiveMemory/ctx/internal/config/hook"
	"github.com/ActiveMemory/ctx/internal/config/loadgate"
	"github.com/ActiveMemory/ctx/internal/config/token"
	"github.com/ActiveMemory/ctx/internal/config/warn"
	ctxLoad "github.com/ActiveMemory/ctx/internal/context/load"
	ctxToken "github.com/ActiveMemory/ctx/internal/context/token"
	"github.com/ActiveMemory/ctx/internal/entity"
	internalIo "github.com/ActiveMemory/ctx/internal/io"
	logWarn "github.com/ActiveMemory/ctx/internal/log/warn"
	"github.com/ActiveMemory/ctx/internal/rc"
	writeSetup "github.com/ActiveMemory/ctx/internal/write/setup"
)

// Run executes the context-load-gate hook logic.
//
// Injects CONSTITUTION and distilled AGENT_PLAYBOOK_GATE into the
// agent's context window on the first tool call of each session.
// Appends a changes summary, emits a webhook notification with token
// counts, and writes an oversize flag when total injected tokens
// exceed the configured threshold. Full context files are loaded
// on-demand via CLAUDE.md instructions.
//
// In Antigravity mode it runs on SessionStart and PreInvocation and
// prepends the `ctx agent` packet (with `inclusion: always` steering,
// at the default budget); the packet's tokens count toward the totals.
//
// Parameters:
//   - cmd: Cobra command for output
//   - stdin: standard input for hook JSON
//
// Returns:
//   - error: Always nil (hook errors are non-fatal)
func Run(cmd *cobra.Command, stdin *os.File) error {
	input := coreCheck.ReadInput(cmd, stdin)

	initialized, initErr := state.Initialized()
	if initErr != nil {
		logWarn.Warn(warn.StateInitializedProbe, initErr)
		return nil
	}
	if !initialized {
		return nil
	}

	if input.SessionID == "" {
		return nil
	}

	if nudge.Paused(input.SessionID) > 0 {
		return nil
	}

	tmpDir, dirErr := state.Dir()
	if dirErr != nil {
		logWarn.Warn(warn.StateDirProbe, dirErr)
		return nil
	}
	marker := filepath.Join(tmpDir, loadgate.PrefixCtxLoaded+input.SessionID)

	if _, statErr := os.Stat(marker); statErr == nil {
		return nil // already fired this session
	}

	// Create the marker before emitting - ensures one-shot even if
	// the agent makes multiple parallel tool calls.
	internalIo.TouchFile(marker)

	// Auto-prune stale session state files (best-effort, silent).
	// Runs once per session at startup - fast directory scan.
	health.AutoPrune(rc.AutoPruneDays())

	// Unreachable under normal flow: state.Initialized() above already
	// proved ContextDir succeeds. Kept defensive so a future ContextDir
	// failure mode surfaces loudly instead of silently hanging the gate.
	dir, err := rc.ContextDir()
	if err != nil {
		logWarn.Warn(warn.ContextDirResolve, err)
		return nil
	}
	var content strings.Builder
	var totalTokens int
	var filesLoaded int
	var perFile []entity.FileTokenEntry

	if coreSession.Agy() {
		if ctxObj, ctxLoadErr := ctxLoad.Do(""); ctxLoadErr == nil {
			// Same inputs as `ctx agent`; the budget is pinned like the
			// Claude hook's `ctx agent --budget 8000`, because
			// token_budget sizes manual runs, not auto-injection.
			pkt := coreBudget.AssemblePacket(
				ctxObj, rc.DefaultTokenBudget,
				coreSteering.LoadBodies(), "", nil,
			)
			if pkt != nil {
				agentText := coreBudget.RenderMarkdownPacket(pkt)
				if agentText != "" {
					content.WriteString(agentText)
					content.WriteString(token.NewlineLF + token.NewlineLF)
					tokens := ctxToken.EstimateString(agentText)
					totalTokens += tokens
					perFile = append(perFile, entity.FileTokenEntry{
						Name: loadgate.AgentPacketEntry, Tokens: tokens,
					})
				}
			}
		}
	}

	content.WriteString(
		desc.Text(text.DescKeyContextLoadGateHeader) +
			strings.Repeat(
				loadgate.ContextLoadSeparatorChar,
				loadgate.ContextLoadSeparatorWidth,
			) +
			token.NewlineLF + token.NewlineLF,
	)

	// Inject only hard rules and distilled directives. Full context
	// files are loaded on-demand via CLAUDE.md instructions.
	gateFiles := []string{ctx.Constitution, ctx.AgentPlaybookGate}

	for _, f := range gateFiles {
		data, readErr := internalIo.SafeReadFile(dir, f)
		if readErr != nil {
			continue // file missing - skip gracefully
		}

		internalIo.SafeFprintf(&content, desc.Text(
			text.DescKeyContextLoadGateFileHeader,
		), f, string(data))
		tokens := ctxToken.Estimate(data)
		totalTokens += tokens
		perFile = append(perFile, entity.FileTokenEntry{Name: f, Tokens: tokens})
		filesLoaded++
	}

	// Best-effort changes summary - never blocks injection
	if refTime, refLabel, refErr := detect.ReferenceTime(""); refErr == nil {
		ctxChanges, _ := changeCore.FindContextChanges(refTime)
		codeChanges, _ := changeCore.SummarizeCodeChanges(refTime)
		if len(ctxChanges) > 0 || codeChanges.CommitCount > 0 {
			content.WriteString(token.NewlineLF + render.ChangesForHook(
				refLabel, ctxChanges, codeChanges))
		}
	}

	content.WriteString(
		strings.Repeat(
			loadgate.ContextLoadSeparatorChar, loadgate.ContextLoadSeparatorWidth,
		) + token.NewlineLF)
	internalIo.SafeFprintf(&content, desc.Text(text.DescKeyContextLoadGateFooter),
		filesLoaded, totalTokens)

	writeSetup.Context(cmd, hook.EventPreToolUse, content.String())
	if coreSession.Agy() && agy.BothRoutes() {
		writeSetup.Nudge(cmd, desc.Text(text.DescKeyHookAgyBothRoutes))
	}

	// Webhook: metadata only - never send file content externally.
	// Log-first: Relay writes the event log then sends the webhook;
	// if either fails, the oversize flag is NOT written; we do not
	// want an oversize nudge to fire for a gate event we never
	// recorded.
	webhookMsg := fmt.Sprintf(
		desc.Text(text.DescKeyContextLoadGateWebhook),
		filesLoaded, totalTokens)
	if relayErr := nudge.Relay(
		webhookMsg, input.SessionID, nil,
	); relayErr != nil {
		return relayErr
	}

	// Oversize nudge: write the flag for check-context-size to pick up
	load.WriteOversizeFlag(dir, totalTokens, perFile)

	return nil
}
