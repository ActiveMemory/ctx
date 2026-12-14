//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package parser

import (
	"os"

	"github.com/ActiveMemory/ctx/internal/entity"
)

// parseStamped parses path with p and stamps every session read from
// it with the file's stat taken BEFORE reading. A live transcript that
// grows mid-parse therefore records a size that never covers unparsed
// bytes, and the next import sweep sees the tail as growth.
//
// Parameters:
//   - p: Parser that matched path
//   - path: Session file to parse
//
// Returns:
//   - []*entity.Session: Sessions parsed from path
//   - error: Non-nil if parsing fails
func parseStamped(p Session, path string) ([]*entity.Session, error) {
	info, statErr := os.Stat(path)
	sessions, err := p.ParseFile(path)
	if err != nil || statErr != nil {
		return sessions, err
	}
	for _, s := range sessions {
		if s.SourceFile == path {
			s.SourceStat = &entity.SourceObservation{
				SourceFile: path,
				Mtime:      info.ModTime().Unix(),
				Size:       info.Size(),
			}
		}
	}
	return sessions, nil
}
