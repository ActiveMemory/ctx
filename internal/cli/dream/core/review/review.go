//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package review

import (
	"github.com/spf13/cobra"

	dreamPaths "github.com/ActiveMemory/ctx/internal/cli/dream/core/paths"
	engine "github.com/ActiveMemory/ctx/internal/dream"
	writeDream "github.com/ActiveMemory/ctx/internal/write/dream"
)

// Run aggregates pending proposals across all dream run directories
// and renders them. An unreadable run or invalid proposal is skipped
// with a warning; the newest run wins per proposal ID, ideas target and
// episode pattern_key; a proposal whose target is gone is hidden; and
// proposals already recorded in the ledger are filtered out
// (dedup-against-seen). An absent run or empty pending set prints the
// no-pending message.
//
// Parameters:
//   - cmd: cobra command for output
//
// Returns:
//   - error: a resolution or read failure
func Run(cmd *cobra.Command) error {
	loc, locErr := dreamPaths.Resolve()
	if locErr != nil {
		return locErr
	}
	ledger, ledgerErr := engine.ReadLedger(loc.Dreams)
	if ledgerErr != nil {
		return ledgerErr
	}
	pending, pendingErr := engine.PendingAcrossRuns(
		loc.Root, loc.Dreams, ledger,
	)
	if pendingErr != nil {
		return pendingErr
	}
	if len(pending) == 0 {
		writeDream.ReviewNone(cmd)
		return nil
	}
	writeDream.Review(cmd, pending)
	return nil
}
