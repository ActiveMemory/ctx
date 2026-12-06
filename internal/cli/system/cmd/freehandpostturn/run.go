//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package freehandpostturn

import (
	"github.com/spf13/cobra"

	coreFH "github.com/ActiveMemory/ctx/internal/cli/system/core/freehandpostturn"
)

// Run executes the post-turn hook or its detached worker.
//
// With a session ID (worker mode) it imports that FreeHand session
// into the journal of the project in the working directory and never
// reads stdin. Without one (hook mode) it reads the FreeHand
// post_turn JSON payload from the command's input stream and spawns
// the detached worker for the payload's session.
//
// Parameters:
//   - cmd: Cobra command providing the input and output streams
//   - sessionID: value of --session-id; empty selects hook mode
//
// Returns:
//   - error: Always nil (observational hook contract)
func Run(cmd *cobra.Command, sessionID string) error {
	if sessionID != "" {
		return coreFH.ImportSession(cmd, sessionID)
	}
	return coreFH.Run(cmd.InOrStdin(), nil)
}
