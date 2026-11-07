//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package check

import (
	"os"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/cli/system/core/nudge"
	coreSession "github.com/ActiveMemory/ctx/internal/cli/system/core/session"
	cFlag "github.com/ActiveMemory/ctx/internal/config/flag"
	cfgSession "github.com/ActiveMemory/ctx/internal/config/session"
	"github.com/ActiveMemory/ctx/internal/entity"
)

// ReadInput reads hook input from stdin and normalizes it. The
// hidden --caller flag of `ctx system` selects the hook protocol.
// For an Antigravity caller the hook then moves into its ctx
// project (see [anchor]), before any state lookup.
//
// Parameters:
//   - cmd: hook command whose --caller flag names the hook runner
//   - stdin: standard input for hook JSON
//
// Returns:
//   - entity.HookInput: parsed hook input
func ReadInput(cmd *cobra.Command, stdin *os.File) entity.HookInput {
	// Acceptable discard: commands outside `ctx system` (ctxctl) and
	// bare test commands define no --caller flag; the "" this yields
	// selects the Claude protocol.
	caller, _ := cmd.Flags().GetString(cFlag.Caller)
	input := coreSession.ReadInput(stdin, caller)
	if coreSession.Agy() {
		anchor(input)
	}
	return input
}

// Preamble reads hook input, resolves the session ID, and checks the
// pause state. Most hooks share this exact preamble sequence.
//
// Parameters:
//   - cmd: hook command whose --caller flag names the hook runner
//   - stdin: standard input for hook JSON
//
// Returns:
//   - input: parsed hook input
//   - sessionID: resolved session identifier
//     (falls back to config.IDSessionUnknown)
//   - paused: true if the session is currently paused
func Preamble(cmd *cobra.Command, stdin *os.File) (
	input entity.HookInput, sessionID string, paused bool,
) {
	input = ReadInput(cmd, stdin)
	sessionID = input.SessionID
	if sessionID == "" {
		sessionID = cfgSession.IDUnknown
	}
	paused = nudge.Paused(sessionID) > 0
	return
}
