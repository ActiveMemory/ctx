//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

// Package backup writes a timestamped copy of every file ctx init
// is about to overwrite or rewrite.
//
// The backup directory lives inside the project's .context/ tree
// (.context/.backup-init-<UTC-ISO>/), one per run, so it is easy
// to recover from; ctx init adds it to .gitignore, so a
// `git add -A` after an upgrade does not commit it. The
// timestamp suffix makes every run uniquely identifiable.
package backup

import (
	"os"
	"path/filepath"
	"time"

	"github.com/ActiveMemory/ctx/internal/config/dir"
	"github.com/ActiveMemory/ctx/internal/config/fs"
	cfgInit "github.com/ActiveMemory/ctx/internal/config/initialize"
	errInit "github.com/ActiveMemory/ctx/internal/err/initialize"
	ctxIo "github.com/ActiveMemory/ctx/internal/io"
)

// Dir returns the backup directory of a ctx init run,
// .context/.backup-init-<UTC-ISO>, relative to the project root.
// Nothing is created until a file is backed up.
//
// Returns:
//   - string: the run's backup directory
func Dir() string {
	stamp := time.Now().UTC().Format(cfgInit.BackupTimestampLayout)
	return filepath.Join(dir.Context, cfgInit.BackupDirPrefix+stamp)
}

// WriteSnapshot copies each named file from contextDir into
// backupDir, keeping its path relative to contextDir.
//
// Best-effort: a file that has disappeared between the
// existing-files probe and the snapshot call is skipped (no
// error). Any other read or write failure aborts and surfaces
// the cause to the caller; init must not proceed with an
// incomplete backup.
//
// Parameters:
//   - contextDir: absolute path to the .context/ directory
//   - backupDir:  the run's backup directory (see [Dir])
//   - files:      paths relative to contextDir to copy; a
//     subdirectory (templates/) is recreated in the backup
//
// Returns:
//   - error: non-nil on mkdir, read, or write failure
func WriteSnapshot(contextDir, backupDir string, files []string) error {
	if mkErr := ctxIo.SafeMkdirAll(backupDir, fs.PermExec); mkErr != nil {
		return errInit.BackupMkdir(backupDir, mkErr)
	}

	for _, name := range files {
		src := filepath.Join(contextDir, name)
		data, readErr := ctxIo.SafeReadUserFile(src)
		if readErr != nil {
			if os.IsNotExist(readErr) {
				continue
			}
			return errInit.BackupRead(src, readErr)
		}
		dst := filepath.Join(backupDir, name)
		dstDir := filepath.Dir(dst)
		if mkErr := ctxIo.SafeMkdirAll(dstDir, fs.PermExec); mkErr != nil {
			return errInit.BackupMkdir(dstDir, mkErr)
		}
		if writeErr := ctxIo.SafeWriteFile(dst, data, fs.PermFile); writeErr != nil {
			return errInit.BackupWrite(dst, writeErr)
		}
	}

	return nil
}
