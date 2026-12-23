//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package handler

import (
	kbPath "github.com/ActiveMemory/ctx/internal/cli/kb/core/path"
	ctxIo "github.com/ActiveMemory/ctx/internal/io"
)

// kbPresent reports whether .context/kb/ exists.
//
// Returns:
//   - bool: true when the knowledge-base directory exists
//   - error: path resolution error
func kbPresent() (bool, error) {
	kbDir, dirErr := kbPath.KBDir()
	if dirErr != nil {
		return false, dirErr
	}
	_, statErr := ctxIo.SafeStat(kbDir)
	return statErr == nil, nil
}
