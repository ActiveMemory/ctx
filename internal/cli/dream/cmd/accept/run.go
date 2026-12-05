//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package accept

import (
	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/cli/dream/core/dispose"
)

// Run delegates to the dispose core Accept logic.
//
// Parameters:
//   - cmd: cobra command for output
//   - id: the proposal ID to accept
//   - opts: the note and the completion flags
//
// Returns:
//   - error: non-nil on a resolution, already-decided, not-found,
//     flag-mismatch, completion-required, draft, artifact, guard,
//     mutation, write, or ledger failure
func Run(cmd *cobra.Command, id string, opts dispose.Options) error {
	return dispose.Accept(cmd, id, opts)
}
