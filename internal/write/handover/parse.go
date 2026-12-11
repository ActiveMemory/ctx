//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package handover

import (
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/ActiveMemory/ctx/internal/config/token"
	errHandover "github.com/ActiveMemory/ctx/internal/err/handover"
	"github.com/ActiveMemory/ctx/internal/io"
)

// readFile reads + parses a handover file at path.
//
// Parameters:
//   - path: absolute path to a handover markdown file.
//
// Returns:
//   - File: parsed frontmatter + body.
//   - error: wrapped errors on I/O or YAML parse failures.
func readFile(path string) (File, error) {
	raw, ioErr := io.SafeReadUserFile(path)
	if ioErr != nil {
		return File{}, errHandover.ReadFailed(ioErr)
	}
	lines := strings.SplitN(string(raw), token.NewlineLF, 2)
	if len(lines) < 2 || strings.TrimSpace(lines[0]) != token.Separator {
		return File{}, errHandover.ErrMissingFrontmatter
	}
	openClose := token.NewlineLF + token.Separator + token.NewlineLF
	idx := strings.Index(lines[1], openClose)
	if idx < 0 {
		idx = strings.Index(lines[1], token.NewlineLF+token.Separator)
		if idx < 0 {
			return File{}, errHandover.ErrMissingClosingDelim
		}
	}
	header := lines[1][:idx]
	bodyStart := idx + len(openClose)
	if bodyStart > len(lines[1]) {
		bodyStart = len(lines[1])
	}
	body := strings.TrimLeft(lines[1][bodyStart:], token.NewlineLF)

	var fm Frontmatter
	if yamlErr := yaml.Unmarshal([]byte(header), &fm); yamlErr != nil {
		return File{}, errHandover.ParseFrontmatter(yamlErr)
	}
	if fm.GeneratedAt.IsZero() {
		return File{}, errHandover.ErrMissingGeneratedAt
	}
	return File{Path: path, Frontmatter: fm, Body: body}, nil
}
