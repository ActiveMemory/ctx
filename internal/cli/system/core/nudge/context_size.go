//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package nudge

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	"github.com/ActiveMemory/ctx/internal/cli/system/core/log"
	"github.com/ActiveMemory/ctx/internal/cli/system/core/message"
	coreSession "github.com/ActiveMemory/ctx/internal/cli/system/core/session"
	"github.com/ActiveMemory/ctx/internal/cli/system/core/state"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	"github.com/ActiveMemory/ctx/internal/config/hook"
	"github.com/ActiveMemory/ctx/internal/config/stats"
	"github.com/ActiveMemory/ctx/internal/config/token"
	"github.com/ActiveMemory/ctx/internal/config/warn"
	"github.com/ActiveMemory/ctx/internal/entity"
	"github.com/ActiveMemory/ctx/internal/io"
	ctxLog "github.com/ActiveMemory/ctx/internal/log/warn"
)

// EmitCheckpoint builds the standard checkpoint box with optional token usage.
//
// Parameters:
//   - logFile: absolute path to the log file
//   - sessionID: session identifier
//   - ctxDir: absolute path to the context directory (forwarded to
//     [oversizeContent] so it does not re-resolve)
//   - count: current prompt count
//   - tokens: token usage count
//   - pct: context window usage percentage
//   - windowSize: total context window size
//
// Returns:
//   - string: formatted nudge box, or empty string if silenced
//   - error: propagated from [EmitAndRelay] so callers can honour
//     the log-first principle and skip printing the box when the
//     relay audit entry could not be written.
func EmitCheckpoint(
	logFile, sessionID, ctxDir string,
	count, tokens, pct, windowSize int,
) (string, error) {
	fallback := desc.Text(text.DescKeyCheckContextSizeCheckpointFallback)
	content := message.Load(
		hook.CheckContextSize, hook.VariantCheckpoint,
		nil, fallback,
	)
	if content == "" {
		log.Message(logFile, sessionID,
			fmt.Sprintf(
				desc.Text(text.DescKeyCheckContextSizeSilencedCheckpointLog),
				count,
			),
		)
		return "", nil
	}
	// Append optional token usage and oversize nudge to content
	if tokens > 0 {
		content += token.NewlineLF + TokenUsageLine(tokens, pct, windowSize)
	}
	extra, oversizeErr := oversizeContent(ctxDir)
	if oversizeErr != nil {
		return "", oversizeErr
	}
	if extra != "" {
		content += token.NewlineLF + extra
	}
	box := message.NudgeBox(
		desc.Text(text.DescKeyCheckContextSizeRelayPrefix),
		fmt.Sprintf(desc.Text(text.DescKeyCheckContextSizeCheckpointBoxTitle), count),
		content)
	log.Message(logFile, sessionID,
		fmt.Sprintf(
			desc.Text(text.DescKeyCheckContextSizeCheckpointLogFormat),
			count, tokens, pct,
		),
	)
	ref := entity.NewTemplateRef(
		hook.CheckContextSize, hook.VariantCheckpoint, nil,
	)
	checkpointMsg := fmt.Sprintf(
		desc.Text(text.DescKeyRelayPrefixFormat),
		hook.CheckContextSize,
		fmt.Sprintf(
			desc.Text(text.DescKeyCheckContextSizeCheckpointRelayFormat),
			count,
		),
	)
	if err := EmitAndRelay(checkpointMsg, sessionID, ref); err != nil {
		return "", err
	}
	return box, nil
}

// EmitWindowWarning builds an independent context window warning (>80%).
//
// Parameters:
//   - logFile: absolute path to the log file
//   - sessionID: session identifier
//   - count: current prompt count
//   - tokens: token usage count
//   - pct: context window usage percentage
//
// Returns:
//   - string: formatted nudge box, or empty string if silenced
//   - error: propagated from [EmitAndRelay] so callers can honor
//     the log-first principle and skip printing the box when the
//     relay audit entry could not be written.
func EmitWindowWarning(
	logFile, sessionID string,
	count, tokens, pct int,
) (string, error) {
	fallback := fmt.Sprintf(
		desc.Text(text.DescKeyCheckContextSizeWindowFallback),
		pct, coreSession.FormatTokenCount(tokens),
	)
	content := message.Load(hook.CheckContextSize, hook.VariantWindow,
		map[string]any{
			stats.VarPercentage: pct,
			stats.VarTokenCount: coreSession.FormatTokenCount(tokens),
		}, fallback)
	if content == "" {
		log.Message(
			logFile, sessionID,
			fmt.Sprintf(desc.Text(text.DescKeyCheckContextSizeSilencedWindowLog),
				count, pct,
			),
		)
		return "", nil
	}
	box := message.NudgeBox(
		desc.Text(text.DescKeyCheckContextSizeRelayPrefix),
		desc.Text(text.DescKeyCheckContextSizeWindowBoxTitle),
		content)
	log.Message(
		logFile, sessionID,
		fmt.Sprintf(desc.Text(text.DescKeyCheckContextSizeWindowLogFormat),
			count, tokens, pct,
		),
	)
	ref := entity.NewTemplateRef(hook.CheckContextSize, hook.VariantWindow,
		map[string]any{
			stats.VarPercentage: pct,
			stats.VarTokenCount: coreSession.FormatTokenCount(tokens),
		},
	)
	windowMsg := fmt.Sprintf(desc.Text(text.DescKeyRelayPrefixFormat),
		hook.CheckContextSize,
		fmt.Sprintf(desc.Text(text.DescKeyCheckContextSizeWindowRelayFormat), pct))
	if err := EmitAndRelay(windowMsg, sessionID, ref); err != nil {
		return "", err
	}
	return box, nil
}

// EmitBillingWarning builds a one-shot warning when token usage crosses the
// billing_token_warn threshold.
//
// Parameters:
//   - logFile: absolute path to the log file
//   - sessionID: session identifier
//   - count: current prompt count
//   - tokens: token usage count
//   - threshold: billing token warning threshold
//
// Returns:
//   - string: formatted nudge box, or empty string if silenced or already fired
//   - error: propagated from [EmitAndRelay] so callers can honour the
//     log-first principle. The one-shot "warned" marker is touched
//     only on successful emit, so a failed relay will retry next
//     invocation rather than silently burn the one-shot chance.
func EmitBillingWarning(
	logFile, sessionID string,
	count, tokens, threshold int,
) (string, error) {
	stateDir, dirErr := state.Dir()
	if dirErr != nil {
		return "", dirErr
	}
	// One-shot guard: skip if already warned this session.
	warnedFile := filepath.Join(
		stateDir, stats.ContextSizeBillingWarnedPrefix+sessionID,
	)
	if _, statErr := os.Stat(warnedFile); statErr == nil {
		return "", nil // already fired
	}

	fallback := fmt.Sprintf(desc.Text(text.DescKeyCheckContextSizeBillingFallback),
		coreSession.FormatTokenCount(tokens), coreSession.FormatTokenCount(threshold))
	content := message.Load(hook.CheckContextSize, hook.VariantBilling,
		map[string]any{
			stats.VarTokenCount: coreSession.FormatTokenCount(tokens),
			stats.VarThreshold:  coreSession.FormatTokenCount(threshold),
		}, fallback)
	if content == "" {
		log.Message(
			logFile, sessionID,
			fmt.Sprintf(
				desc.Text(text.DescKeyCheckContextSizeSilencedBillingLog),
				count, tokens, threshold,
			),
		)
		io.TouchFile(warnedFile) // silenced counts as fired
		return "", nil
	}

	box := message.NudgeBox(
		desc.Text(text.DescKeyCheckContextSizeBillingRelayPrefix),
		desc.Text(text.DescKeyCheckContextSizeBillingBoxTitle),
		content)

	log.Message(
		logFile, sessionID, fmt.Sprintf(
			desc.Text(text.DescKeyCheckContextSizeBillingLogFormat),
			count, tokens, threshold),
	)
	ref := entity.NewTemplateRef(
		hook.CheckContextSize, hook.VariantBilling,
		map[string]any{
			stats.VarTokenCount: coreSession.FormatTokenCount(tokens),
			stats.VarThreshold:  coreSession.FormatTokenCount(threshold),
		},
	)
	billingMsg := fmt.Sprintf(desc.Text(text.DescKeyRelayPrefixFormat),
		hook.CheckContextSize,
		fmt.Sprintf(
			desc.Text(text.DescKeyCheckContextSizeBillingRelayFormat),
			coreSession.FormatTokenCount(tokens),
			coreSession.FormatTokenCount(threshold),
		),
	)
	if err := EmitAndRelay(billingMsg, sessionID, ref); err != nil {
		return "", err
	}
	io.TouchFile(warnedFile) // one-shot: mark as fired only on success
	return box, nil
}

// EmitEoCCWarning builds the compaction nudge when token usage crosses
// the eocc_threshold_tokens threshold. It fires once per climb over
// the threshold: a guard file silences it until [RearmEoCC] clears it.
//
// Parameters:
//   - logFile: absolute path to the log file
//   - sessionID: session identifier
//   - count: current prompt count
//   - tokens: token usage count
//   - threshold: EoCC token compaction threshold
//
// Returns:
//   - string: formatted nudge box, or empty string if silenced, already
//     fired, or skipped because the session started at or above the
//     threshold
//   - error: propagated from [EmitAndRelay] so callers can honour the
//     log-first principle
func EmitEoCCWarning(
	logFile, sessionID string,
	count, tokens, threshold int,
) (string, error) {
	stateDir, dirErr := state.Dir()
	if dirErr != nil {
		return "", dirErr
	}
	nudgedFile := filepath.Join(
		stateDir, stats.ContextSizeEoCCNudgedPrefix+sessionID,
	)
	if _, statErr := os.Stat(nudgedFile); statErr == nil {
		return "", nil
	}

	// A fresh session starts from about this session's first request,
	// so a threshold at or below it cannot be met by a reset: nudging
	// would only repeat in every new session. An unknown start (0)
	// keeps the nudge. The first request precedes the startup tool
	// calls and the context they load, so a threshold just above it
	// can still fire again after a reset.
	start, startErr := coreSession.StartTokens(sessionID)
	if startErr != nil {
		ctxLog.Warn(warn.ReadStartTokens, startErr)
	}
	if start >= threshold {
		log.Message(
			logFile, sessionID,
			fmt.Sprintf(
				desc.Text(text.DescKeyCheckContextSizeSkippedEoCCLog),
				count, tokens, start, threshold,
			),
		)
		io.TouchFile(nudgedFile)
		return "", nil
	}

	tokStr := coreSession.FormatTokenCount(tokens)
	threshStr := coreSession.FormatTokenCount(threshold)
	fallback := fmt.Sprintf(
		desc.Text(text.DescKeyCheckContextSizeEoCCFallback),
		tokStr, threshStr,
	)
	vars := map[string]any{
		stats.VarTokenCount: tokStr,
		stats.VarThreshold:  threshStr,
	}
	content := message.Load(
		hook.CheckContextSize, hook.VariantEoCC, vars, fallback,
	)
	if content == "" {
		log.Message(
			logFile, sessionID,
			fmt.Sprintf(
				desc.Text(text.DescKeyCheckContextSizeSilencedEoCCLog),
				count, tokens, threshold,
			),
		)
		io.TouchFile(nudgedFile)
		return "", nil
	}

	box := message.NudgeBox(
		desc.Text(text.DescKeyCheckContextSizeEoCCRelayPrefix),
		desc.Text(text.DescKeyCheckContextSizeEoCCBoxTitle),
		content,
	)
	log.Message(
		logFile, sessionID,
		fmt.Sprintf(
			desc.Text(text.DescKeyCheckContextSizeEoCCLogFormat),
			count, tokens, threshold,
		),
	)
	ref := entity.NewTemplateRef(
		hook.CheckContextSize, hook.VariantEoCC, vars,
	)
	eoccMsg := fmt.Sprintf(
		desc.Text(text.DescKeyRelayPrefixFormat),
		hook.CheckContextSize,
		fmt.Sprintf(
			desc.Text(text.DescKeyCheckContextSizeEoCCRelayFormat),
			tokStr, threshStr,
		),
	)
	if err := EmitAndRelay(eoccMsg, sessionID, ref); err != nil {
		return "", err
	}
	io.TouchFile(nudgedFile)
	return box, nil
}

// RearmEoCC removes the EoCC guard so the nudge can fire again the
// next time usage climbs over the threshold. Compaction keeps the
// session ID, so without this the nudge fires at most once per
// session. A missing guard is a no-op; other remove failures are
// logged and otherwise ignored.
//
// Parameters:
//   - sessionID: session identifier
func RearmEoCC(sessionID string) {
	stateDir, dirErr := state.Dir()
	if dirErr != nil {
		return
	}
	nudgedFile := filepath.Join(
		stateDir, stats.ContextSizeEoCCNudgedPrefix+sessionID,
	)
	removeErr := os.Remove(nudgedFile)
	if removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
		ctxLog.Warn(warn.Remove, nudgedFile, removeErr)
	}
}
