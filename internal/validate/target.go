//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package validate

import (
	"os"

	errFs "github.com/ActiveMemory/ctx/internal/err/fs"
)

// ManagedTarget checks a file that ctx is about to read and
// rewrite. A missing file is not an error, so the caller can
// create it. A symlink, directory, pipe or device is rejected,
// so a write never lands outside the path the caller named.
//
// Parameters:
//   - path: File path to check
//
// Returns:
//   - bool: True when the path exists and is a regular file
//   - error: Non-nil when lstat fails or the path is not a
//     regular file
func ManagedTarget(path string) (bool, error) {
	fi, lstatErr := os.Lstat(path)
	if lstatErr != nil {
		if os.IsNotExist(lstatErr) {
			return false, nil
		}
		return false, errFs.StatPath(path, lstatErr)
	}
	if !fi.Mode().IsRegular() {
		return false, errFs.NotRegularFile(path)
	}
	return true, nil
}
