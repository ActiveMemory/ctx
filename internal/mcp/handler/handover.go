//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package handler

import (
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	cfgFile "github.com/ActiveMemory/ctx/internal/config/file"
	cfgHandover "github.com/ActiveMemory/ctx/internal/config/handover"
	"github.com/ActiveMemory/ctx/internal/config/mcp/cfg"
	"github.com/ActiveMemory/ctx/internal/entity"
	ctxIo "github.com/ActiveMemory/ctx/internal/io"
	writeHandover "github.com/ActiveMemory/ctx/internal/write/handover"
)

// HandoverLatest returns the newest handover under
// .context/handovers/ in full: the file as written, frontmatter
// included, under a line naming its path. Unlike the agent packet
// it does not skip a handover written on another branch; the
// frontmatter says which branch and commit it came from.
//
// Parameters:
//   - d: runtime dependencies carrying the context directory
//
// Returns:
//   - string: path line and file content, or a no-handovers message
//   - error: directory read, parse, or file read error
func HandoverLatest(d *entity.MCPDeps) (string, error) {
	dir := filepath.Join(d.ContextDir, cfgHandover.Subdir)
	f, ok, latestErr := writeHandover.LatestFile(dir)
	if latestErr != nil {
		return "", latestErr
	}
	if !ok {
		return desc.Text(text.DescKeyMCPHandoverNone), nil
	}
	data, readErr := ctxIo.SafeReadUserFile(f.Path)
	if readErr != nil {
		return "", readErr
	}
	var sb strings.Builder
	ctxIo.SafeFprintf(
		&sb, desc.Text(text.DescKeyMCPHandoverLatestFormat),
		filepath.ToSlash(filepath.Join(
			filepath.Base(d.ContextDir),
			cfgHandover.Subdir, filepath.Base(f.Path),
		)),
		string(data),
	)
	return sb.String(), nil
}

// HandoverList lists the handover files under .context/handovers/,
// newest first. File names start with a timestamp, so name order
// is time order.
//
// Parameters:
//   - d: runtime dependencies carrying the context directory
//
// Returns:
//   - string: file names, capped at [cfg.MaxListItems], or a
//     no-handovers message
//   - error: directory read error
func HandoverList(d *entity.MCPDeps) (string, error) {
	dir := filepath.Join(d.ContextDir, cfgHandover.Subdir)
	entries, readErr := os.ReadDir(dir)
	if readErr != nil && !errors.Is(readErr, os.ErrNotExist) {
		return "", readErr
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() &&
			strings.HasSuffix(e.Name(), cfgFile.ExtMarkdown) {
			names = append(names, e.Name())
		}
	}
	if len(names) == 0 {
		return desc.Text(text.DescKeyMCPHandoverNone), nil
	}
	sort.Sort(sort.Reverse(sort.StringSlice(names)))

	var sb strings.Builder
	ctxIo.SafeFprintf(
		&sb, desc.Text(text.DescKeyMCPHandoverListHeader), len(names),
	)
	writeList(&sb, names, cfg.MaxListItems)
	return sb.String(), nil
}
