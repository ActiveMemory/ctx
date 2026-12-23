//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package handler

import (
	"bufio"
	"strings"

	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	"github.com/ActiveMemory/ctx/internal/i18n"
	ctxIo "github.com/ActiveMemory/ctx/internal/io"
)

// scanMatches writes one hit line per line of data that contains
// the folded query, as "<label>:<line number>: <line>".
//
// Parameters:
//   - sb: builder to write hit lines to
//   - label: file label shown on each hit line
//   - data: file content to scan
//   - queryFold: the query, already case-folded with [i18n.Fold]
//   - room: hits still allowed; negative means no limit
//
// Returns:
//   - int: hits written
func scanMatches(
	sb *strings.Builder, label string, data []byte,
	queryFold string, room int,
) int {
	scanner := bufio.NewScanner(strings.NewReader(string(data)))
	lineNum, hits := 0, 0
	for scanner.Scan() {
		if room >= 0 && hits >= room {
			break
		}
		lineNum++
		line := scanner.Text()
		if strings.Contains(i18n.Fold(line), queryFold) {
			ctxIo.SafeFprintf(sb,
				desc.Text(text.DescKeyMCPSearchHitLine),
				label, lineNum, line)
			hits++
		}
	}
	return hits
}
