//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package plan

import (
	"fmt"

	"github.com/ActiveMemory/ctx/internal/assets/tpl"
	"github.com/ActiveMemory/ctx/internal/config/file"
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
