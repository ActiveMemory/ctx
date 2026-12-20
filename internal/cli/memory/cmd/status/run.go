//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package status

import (
	"os"

	"github.com/spf13/cobra"

	coreStatus "github.com/ActiveMemory/ctx/internal/cli/memory/core/status"
)

// Run prints the memory bridge status and exits the process with
// code 2 when the source has drifted from the mirror.
//
// Parameters:
//   - cmd: Cobra command for output routing.
//
// Returns:
//   - error: on discovery failure.
func Run(cmd *cobra.Command) error {
	drift, reportErr := coreStatus.Report(cmd)
	if reportErr != nil {
		return reportErr
	}
	if drift {
		// Exit code 2 for drift
		cmd.SilenceUsage = true
		cmd.SilenceErrors = true
		os.Exit(2) //nolint:revive // spec-defined exit code
	}
	return nil
}
