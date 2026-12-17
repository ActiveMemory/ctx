//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package index

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/ActiveMemory/ctx/internal/assets/tpl"
	"github.com/ActiveMemory/ctx/internal/config/file"
	"github.com/ActiveMemory/ctx/internal/config/fs"
	"github.com/ActiveMemory/ctx/internal/config/warn"
	"github.com/ActiveMemory/ctx/internal/io"
	ctxLog "github.com/ActiveMemory/ctx/internal/log/warn"
)

// updateMovedNavLinks replaces references to oldBase with newBase only
// inside part files whose corresponding moved entry is true.
//
// Parameters:
//   - journalDir: Path to the journal directory
//   - newBase: New base filename without extension
//   - oldBase: Old base filename without extension
//   - moved: 0-indexed slice indicating which parts succeeded moving
func updateMovedNavLinks(journalDir, newBase, oldBase string, moved []bool) {
	if len(moved) <= 1 {
		return
	}

	for i, ok := range moved {
		if !ok {
			continue
		}
		p := i + 1
		name := newBase + file.ExtMarkdown
		if p > 1 {
			name = fmt.Sprintf(tpl.RecallPartFilename, newBase, p)
		}
		f := filepath.Join(journalDir, name)
		data, readErr := io.SafeReadUserFile(filepath.Clean(f))
		if readErr != nil {
			continue
		}
		updated := strings.ReplaceAll(string(data), oldBase, newBase)
		if updated != string(data) {
			if writeErr := io.SafeWriteFile(
				f, []byte(updated), fs.PermFile,
			); writeErr != nil {
				ctxLog.Warn(warn.Write, f, writeErr)
			}
		}
	}
}
