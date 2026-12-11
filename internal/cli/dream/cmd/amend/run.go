//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package amend

import (
	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/cli/dream/core/dispose"
)

// Run delegates to the dispose core Amend logic.
//
// Parameters:
//   - cmd: cobra command for output
//   - id: the proposal ID to amend
//   - action: the action to apply instead of the recommendation
//   - opts: the note and the completion flags
//
// Returns:
//   - error: non-nil on a resolution, already-decided, not-found,
//     unknown-action, flag-mismatch, completion-required, draft,
//     artifact, guard, mutation, write, or ledger failure
func Run(
	cmd *cobra.Command, id, action string, opts dispose.Options,
) error {
	return dispose.Amend(cmd, id, action, opts)
}
