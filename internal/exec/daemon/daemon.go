//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package daemon

import "os/exec"

// Start launches a detached background process with the
// given binary and arguments.
//
// Parameters:
//   - binPath: absolute path to the executable
//   - args: command-line arguments
//
// Returns:
//   - int: PID of the started process
//   - error: non-nil if the process fails to start
func Start(binPath string, args []string) (int, error) {
	return StartInDir("", binPath, args)
}

// StartInDir launches a detached background process in
// dir with the given binary and arguments. Stdin, stdout,
// and stderr are set to nil so the parent's descriptors
// close immediately without waiting for the child.
//
// Parameters:
//   - dir: working directory for the child (empty = cwd)
//   - binPath: absolute path to the executable
//   - args: command-line arguments
//
// Returns:
//   - int: PID of the started process
//   - error: non-nil if the process fails to start
func StartInDir(
	dir, binPath string, args []string,
) (int, error) {
	proc := exec.Command( //nolint:gosec // caller-controlled
		binPath, args...,
	)
	proc.Dir = dir
	proc.Stdin = nil
	proc.Stdout = nil
	proc.Stderr = nil
	proc.SysProcAttr = detachAttrs()

	if startErr := proc.Start(); startErr != nil {
		return 0, startErr
	}

	return proc.Process.Pid, nil
}
