//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package checkversion

import (
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	coreCheck "github.com/ActiveMemory/ctx/internal/cli/system/core/check"
	coreVersion "github.com/ActiveMemory/ctx/internal/cli/system/core/version"
	"github.com/ActiveMemory/ctx/internal/config/version"
	internalIo "github.com/ActiveMemory/ctx/internal/io"
	writeSetup "github.com/ActiveMemory/ctx/internal/write/setup"
)

// Run executes the check-version hook logic.
//
// Compares the binary version against the embedded plugin version
// (under Antigravity, the installed plugin copy that fired the hook)
// and emits a version mismatch warning if they differ. Then checks
// the encryption key age, whatever the comparison found, and emits a
// rotation reminder for a key older than key_rotation_days.
// Throttled to once per day.
//
// Parameters:
//   - cmd: Cobra command for output
//   - stdin: standard input for hook JSON
//
// Returns:
//   - error: relay failure of the version or key-age nudge, or key
//     path resolution failure; nil otherwise
func Run(cmd *cobra.Command, stdin *os.File) error {
	input, _, _, tmpDir, ok := coreCheck.FullPreamble(cmd, stdin)
	bailSilently := !ok
	if bailSilently {
		return nil
	}
	markerFile := filepath.Join(tmpDir, version.ThrottleID)
	if coreCheck.DailyThrottled(markerFile) {
		return nil
	}

	if err := coreVersion.CheckMismatch(cmd, input.SessionID); err != nil {
		return err
	}

	internalIo.TouchFile(markerFile)

	// Key age check: runs on every non-throttled day, whatever the
	// version comparison found.
	keyBox, keyErr := coreVersion.CheckKeyAge(input.SessionID)
	if keyErr != nil {
		return keyErr
	}
	if keyBox != "" {
		writeSetup.Nudge(cmd, keyBox)
	}

	return nil
}
