//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package server

import (
	"os"
	"path/filepath"
	"sync"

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
// Parameters:
//   - contextDir: absolute path to the .context/ directory
//
// Returns:
//   - func(args []string) (int, error): starts the command path
//     and arguments in args and returns the child's process ID
func spawner(contextDir string) func(args []string) (int, error) {
	return spawnWith(os.Executable, contextDir)
}

// spawnWith is [spawner] with the binary to run supplied by the
// caller.
//
// A command's log holds its latest run: a start empties it, unless
// a run of that command this server started is still going. That
// run is still writing, so the new one is added below it instead;
// `ctx dream` started twice has the second process report the lock
// and exit while the first carries on. Every run appends, so two
// that overlap never write over each other.
//
// The server outlives its children, so each one is waited for in
// the background and does not stay behind as a zombie.
//
// Parameters:
//   - executable: returns the path of the binary to start
//   - contextDir: absolute path to the .context/ directory
//
// Returns:
//   - func(args []string) (int, error): starts the command path
//     and arguments in args and returns the child's process ID
func spawnWith(
	executable func() (string, error), contextDir string,
) func(args []string) (int, error) {
	var (
		mu      sync.Mutex
		running = map[string]int{}
	)
	return func(args []string) (int, error) {
		bin, exeErr := executable()
		if exeErr != nil {
			return 0, exeErr
		}
		command := args[0]
		logPath := handler.SpawnLogPath(contextDir, command)
		if mkErr := ctxIo.SafeMkdirAll(
			filepath.Dir(logPath), fs.PermRestrictedDir,
		); mkErr != nil {
			return 0, mkErr
		}
		mu.Lock()
		defer mu.Unlock()
		// The log is emptied through a descriptor of its own: one
		// opened for appending cannot truncate on Windows.
		if running[command] == 0 {
			fresh, createErr := ctxIo.SafeCreateFile(
				logPath, fs.PermSecret,
			)
			if createErr != nil {
				return 0, createErr
			}
			if closeErr := fresh.Close(); closeErr != nil {
				return 0, closeErr
			}
		}
		logFile, openErr := ctxIo.SafeAppendFile(
			logPath, fs.PermSecret,
		)
		if openErr != nil {
			return 0, openErr
		}
		defer func() {
			if closeErr := logFile.Close(); closeErr != nil {
				logWarn.Warn(cfgWarn.Close, logPath, closeErr)
			}
		}()

		pid, wait, startErr := execDaemon.StartLogged(
			bin, args, logFile,
		)
		if startErr != nil {
			return 0, startErr
		}
		running[command]++
		go func() {
			waitErr := wait()
			mu.Lock()
			running[command]--
			mu.Unlock()
			if waitErr != nil {
				logWarn.Warn(cfgWarn.Close, logPath, waitErr)
			}
		}()
		return pid, nil
	}
}
