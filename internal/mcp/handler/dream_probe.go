//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package handler

import (
	"path/filepath"
	"strings"
	"time"

	cfgDream "github.com/ActiveMemory/ctx/internal/config/dream"
	cfgFs "github.com/ActiveMemory/ctx/internal/config/fs"
	"github.com/ActiveMemory/ctx/internal/config/mcp/cfg"
	cfgWarn "github.com/ActiveMemory/ctx/internal/config/warn"
	ctxIo "github.com/ActiveMemory/ctx/internal/io"
	logWarn "github.com/ActiveMemory/ctx/internal/log/warn"
)

// dreamRunning reports whether a dream pass holds the notebook
// lock. A pass holds an OS lock on dreams/.lock for as long as it
// runs and the OS drops it when the pass dies, so the lock, not
// leftover files, says whether a pass is alive. The probe takes
// the lock for an instant and gives it straight back; it never
// creates the notebook.
//
// Parameters:
//   - dreamsDir: absolute path to the dreams/ notebook
//
// Returns:
//   - bool: true when another process holds the lock
//   - error: the lock file could not be opened or locked
func dreamRunning(dreamsDir string) (bool, error) {
	lockPath := filepath.Join(dreamsDir, cfgDream.FileLock)
	if _, statErr := ctxIo.SafeStat(lockPath); statErr != nil {
		return false, nil
	}
	lock, acquired, lockErr := ctxIo.SafeLockFile(
		lockPath, cfgFs.PermSecret,
	)
	if lockErr != nil {
		return false, lockErr
	}
	if !acquired {
		return true, nil
	}
	if releaseErr := ctxIo.SafeReleaseLock(lock); releaseErr != nil {
		logWarn.Warn(cfgWarn.Close, lockPath, releaseErr)
	}
	return false, nil
}

// spawnLog returns what the last background run of a command
// printed, trimmed, keeping the tail when it is long, together
// with the time the log was last written.
//
// Parameters:
//   - contextDir: absolute path to the .context/ directory
//   - command: the top-level command that was started
//
// Returns:
//   - string: the log text; empty when there is no log or it is
//     blank
//   - time.Time: the log's modification time
func spawnLog(contextDir, command string) (string, time.Time) {
	path := SpawnLogPath(contextDir, command)
	info, statErr := ctxIo.SafeStat(path)
	if statErr != nil {
		return "", time.Time{}
	}
	data, readErr := ctxIo.SafeReadUserFile(path)
	if readErr != nil {
		return "", time.Time{}
	}
	logText := strings.TrimSpace(string(data))
	if len(logText) > cfg.MaxSpawnLogLen {
		logText = logText[len(logText)-cfg.MaxSpawnLogLen:]
	}
	return logText, info.ModTime()
}
