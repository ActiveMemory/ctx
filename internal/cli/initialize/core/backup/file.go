//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package backup

import (
	"fmt"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/config/file"
	"github.com/ActiveMemory/ctx/internal/config/fs"
	errBackup "github.com/ActiveMemory/ctx/internal/err/backup"
	errInit "github.com/ActiveMemory/ctx/internal/err/initialize"
	ctxIo "github.com/ActiveMemory/ctx/internal/io"
	"github.com/ActiveMemory/ctx/internal/write/initialize"
)

// File copies a file's content to backupDir as <relative path>.bak
// and reports the copy. The suffix keeps agents from loading a
// CLAUDE.md or AGENTS.md copy as the instructions of that directory.
// With an empty backupDir the copy is a timestamped .bak next to the
// file: ctx setup can run before ctx init has created .context/.
//
// Parameters:
//   - cmd: Cobra command for output
//   - backupDir: Backup directory (see [Dir]), or empty
//   - filename: Original file path, relative to the project root
//     when backupDir is set
//   - content: Content to back up
//
// Returns:
//   - error: Non-nil if the backup directory or file cannot be
//     written
func File(
	cmd *cobra.Command, backupDir, filename string, content []byte,
) error {
	backupName := filepath.Join(backupDir, filename+file.ExtBak)
	if backupDir == "" {
		backupName = fmt.Sprintf(
			file.BackupFormat, filename, time.Now().Unix(),
		)
	}
	dir := filepath.Dir(backupName)
	if mkErr := ctxIo.SafeMkdirAll(dir, fs.PermExec); mkErr != nil {
		return errInit.BackupMkdir(dir, mkErr)
	}
	if writeErr := ctxIo.SafeWriteFile(
		backupName, content, fs.PermFile,
	); writeErr != nil {
		return errBackup.Create(backupName, writeErr)
	}
	initialize.Backup(cmd, backupName)
	return nil
}
