//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package skill

import (
	"io"
	"os"
	"path/filepath"

	"github.com/ActiveMemory/ctx/internal/config/fs"
	cfgWarn "github.com/ActiveMemory/ctx/internal/config/warn"
	ctxIo "github.com/ActiveMemory/ctx/internal/io"
	logWarn "github.com/ActiveMemory/ctx/internal/log/warn"
)

// copyDir recursively copies the contents of src into dst.
// Both directories must already exist.
//
// Parameters:
//   - src: source directory to copy from
//   - dst: destination directory to copy into
//
// Returns:
//   - error: read, mkdir, or file-copy failure
func copyDir(src, dst string) error {
	entries, readErr := os.ReadDir(src)
	if readErr != nil {
		return readErr
	}

	for _, entry := range entries {
		srcPath := filepath.Join(src, entry.Name())
		dstPath := filepath.Join(dst, entry.Name())

		// A link in the source can point anywhere on the machine;
		// its target is not part of the skill.
		if entry.Type()&os.ModeSymlink != 0 {
			logWarn.Warn(cfgWarn.SkillSkipSymlink, srcPath)
			continue
		}

		if entry.IsDir() {
			if mkdirErr := ctxIo.SafeMkdirAll(
				dstPath, fs.PermRestrictedDir,
			); mkdirErr != nil {
				return mkdirErr
			}
			if recurseErr := copyDir(srcPath, dstPath); recurseErr != nil {
				return recurseErr
			}
			continue
		}

		if cpErr := copyFile(srcPath, dstPath); cpErr != nil {
			return cpErr
		}
	}
	return nil
}

// copyFile copies a single file from src to dst, preserving
// permissions.
//
// Parameters:
//   - src: path to the source file
//   - dst: path to the destination file
//
// Returns:
//   - error: stat, open, create, or copy failure
func copyFile(src, dst string) (err error) {
	info, statErr := ctxIo.SafeStat(src)
	if statErr != nil {
		return statErr
	}

	in, openErr := ctxIo.SafeOpenUserFile(src)
	if openErr != nil {
		return openErr
	}
	defer func() {
		if cerr := in.Close(); cerr != nil {
			logWarn.Warn(cfgWarn.Close, src, cerr)
		}
	}()

	out, createErr := ctxIo.SafeCreateFile(dst, info.Mode().Perm())
	if createErr != nil {
		return createErr
	}
	defer func() {
		if cerr := out.Close(); cerr != nil && err == nil {
			err = cerr
		}
	}()

	_, copyErr := io.Copy(out, in)
	return copyErr
}
