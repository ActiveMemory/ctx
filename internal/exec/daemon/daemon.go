//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package daemon

import (
	"errors"
	"os"
	"os/exec"
)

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

// StartLogged launches a detached background process like [Start]
// and sends its stdout and stderr to an open log file. It is for
// a parent that outlives the child and wants to show later what
// the child printed.
//
// The caller owns the log file and closes its copy once this
// returns: the child holds its own descriptor. The returned wait
// function blocks until the child exits; a long-lived parent
// calls it (in a goroutine) so the child is reaped and does not
// stay behind as a zombie.
//
// Parameters:
//   - binPath: absolute path to the executable
//   - args: command-line arguments
//   - log: open file that receives the child's output
//
// Returns:
//   - int: PID of the started process
//   - func() error: waits for the child to exit. A non-zero exit
//     status is the child's own business and is not returned;
//     only a failure to wait is
//   - error: non-nil if the process fails to start
func StartLogged(
	binPath string, args []string, log *os.File,
) (int, func() error, error) {
	proc := exec.Command( //nolint:gosec // caller-controlled
		binPath, args...,
	)
	proc.Stdin = nil
	proc.Stdout = log
	proc.Stderr = log
	proc.SysProcAttr = detachAttrs()

	if startErr := proc.Start(); startErr != nil {
		return 0, nil, startErr
	}
	return proc.Process.Pid, func() error {
		waitErr := proc.Wait()
		if _, exited := errors.AsType[*exec.ExitError](
			waitErr,
		); exited {
			return nil
		}
		return waitErr
	}, nil
}
