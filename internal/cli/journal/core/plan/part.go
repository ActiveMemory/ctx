//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package plan

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/ActiveMemory/ctx/internal/assets/tpl"
	"github.com/ActiveMemory/ctx/internal/config/file"
	"github.com/ActiveMemory/ctx/internal/io"
)

// partFilename returns the file name of one part of a journal entry:
// base.md for part 1, base-pN.md for part N.
//
// Parameters:
//   - base: entry base name without extension
//   - part: part number (1-indexed)
//
// Returns:
//   - string: the part's file name
func partFilename(base string, part int) string {
	if part == 1 {
		return base + file.ExtMarkdown
	}
	return fmt.Sprintf(tpl.RecallPartFilename, base, part)
}

// heldByOtherFile reports whether renaming an entry from oldBase to
// newBase would replace a file that is not the entry itself: a part's
// new name exists and is not the same file as that part's old name.
// os.SameFile keeps a rename that changes only letter case possible on
// a case-insensitive file system, where the new name resolves to the
// old file.
//
// Parameters:
//   - journalDir: absolute path to the journal directory
//   - oldBase: the entry's current base name without extension
//   - newBase: the planned base name without extension
//   - numParts: number of parts the rename would move
//
// Returns:
//   - bool: true if another file holds the new name of any part
func heldByOtherFile(
	journalDir, oldBase, newBase string, numParts int,
) bool {
	for p := 1; p <= numParts; p++ {
		target, targetErr := io.SafeStat(
			filepath.Join(journalDir, partFilename(newBase, p)),
		)
		if targetErr != nil {
			continue
		}
		cur, curErr := io.SafeStat(
			filepath.Join(journalDir, partFilename(oldBase, p)),
		)
		if curErr != nil || !os.SameFile(cur, target) {
			return true
		}
	}
	return false
}
