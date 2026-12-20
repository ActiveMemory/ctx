//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package server

import (
	"os"
	"path/filepath"

	"github.com/ActiveMemory/ctx/internal/config/fs"
	cfgWarn "github.com/ActiveMemory/ctx/internal/config/warn"
	execDaemon "github.com/ActiveMemory/ctx/internal/exec/daemon"
	ctxIo "github.com/ActiveMemory/ctx/internal/io"
	logWarn "github.com/ActiveMemory/ctx/internal/log/warn"
	"github.com/ActiveMemory/ctx/internal/mcp/handler"
)

// spawner returns the function that starts `ctx <args>` as a
// detached process: this same binary, in the server's working
// directory, with no stdin and its output sent to a log under
// .context/state/. The child never writes into the JSON-RPC
// stream and keeps running after the tool call that started it
// returns; the log is how a later call learns what it did.
//
// The server outlives its children, so each one is waited for in
// the background and does not stay behind as a zombie.
//
// Parameters:
//   - contextDir: absolute path to the .context/ directory
//
// Returns:
//   - func(args []string) (int, error): starts the command path
//     and arguments in args and returns the child's process ID
func spawner(contextDir string) func(args []string) (int, error) {
	return func(args []string) (int, error) {
		bin, exeErr := os.Executable()
		if exeErr != nil {
			return 0, exeErr
		}
		logPath := handler.SpawnLogPath(contextDir, args[0])
		if mkErr := ctxIo.SafeMkdirAll(
			filepath.Dir(logPath), fs.PermRestrictedDir,
		); mkErr != nil {
			return 0, mkErr
		}
		logFile, openErr := ctxIo.SafeCreateFile(
			logPath, fs.PermSecret,
		)
		if openErr != nil {
			return 0, openErr
		}
		pid, wait, startErr := execDaemon.StartLogged(
			bin, args, logFile,
		)
		if closeErr := logFile.Close(); closeErr != nil {
			logWarn.Warn(cfgWarn.Close, logPath, closeErr)
		}
		if startErr != nil {
			return 0, startErr
		}
		go func() {
			if waitErr := wait(); waitErr != nil {
				logWarn.Warn(cfgWarn.Close, logPath, waitErr)
			}
		}()
		return pid, nil
	}
}
