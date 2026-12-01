//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package opencode

import (
	"context"
	"errors"
	"os/exec"
	"time"

	cfgHook "github.com/ActiveMemory/ctx/internal/config/hook"
)

// Version runs `opencode --version` and returns its raw output.
//
// The PATH entry may be a launcher that starts the real binary. On
// timeout only the launcher is killed, so WaitDelay also bounds the
// wait for its output pipe: without it a hung grandchild holding the
// pipe would block the call past the timeout.
//
// Parameters:
//   - timeout: Upper bound on the probe, and again on the wait for
//     its output to close; a hung binary must not stall setup
//
// Returns:
//   - string: Version output (stdout)
//   - error: Non-nil if the binary is not on PATH, exits non-zero,
//     or exceeds the timeout. A clean exit whose output pipe a
//     descendant held open past the wait is not an error
func Version(timeout time.Duration) (string, error) {
	if _, lookErr := exec.LookPath(cfgHook.BinOpenCode); lookErr != nil {
		return "", lookErr
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	//nolint:gosec // G204: binary and flag are constants
	cmd := exec.CommandContext(
		ctx, cfgHook.BinOpenCode, cfgHook.FlagVersion,
	)
	cmd.WaitDelay = timeout
	out, runErr := cmd.Output()
	if errors.Is(runErr, exec.ErrWaitDelay) {
		// The binary exited 0 and its output was read; only a
		// lingering descendant kept the pipe open.
		return string(out), nil
	}
	return string(out), runErr
}
