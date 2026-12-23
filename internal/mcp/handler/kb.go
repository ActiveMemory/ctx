//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package handler

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	stdpath "path"
	"path/filepath"
	"strings"

	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	kbPath "github.com/ActiveMemory/ctx/internal/cli/kb/core/path"
	"github.com/ActiveMemory/ctx/internal/cli/kb/core/reindex"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	cfgFile "github.com/ActiveMemory/ctx/internal/config/file"
	"github.com/ActiveMemory/ctx/internal/config/mcp/cfg"
	"github.com/ActiveMemory/ctx/internal/config/token"
	"github.com/ActiveMemory/ctx/internal/entity"
	errMcp "github.com/ActiveMemory/ctx/internal/err/mcp"
	"github.com/ActiveMemory/ctx/internal/i18n"
	ctxIo "github.com/ActiveMemory/ctx/internal/io"
)

// KBTopics lists the topic pages of the knowledge base: every
// folder under .context/kb/topics/ that holds a topic page, at
// any depth, so a grouped topic is listed as "<group>/<topic>".
// The names are the ones [KBRead] takes.
//
// Parameters:
//   - d: runtime dependencies (unused, kept for signature uniformity)
//
// Returns:
//   - string: topic names, capped at [cfg.MaxListItems], or a
//     message when there is no kb or no topic yet
//   - error: path resolution or directory read error
func KBTopics(_ *entity.MCPDeps) (string, error) {
	topicsDir, dirErr := kbPath.KBTopicsDir()
	if dirErr != nil {
		return "", dirErr
	}
	names, listErr := reindex.ListTopics(topicsDir)
	if listErr != nil {
		return "", listErr
	}
	if len(names) == 0 {
		present, presentErr := kbPresent()
		if presentErr != nil {
			return "", presentErr
		}
		if !present {
			return desc.Text(text.DescKeyMCPKBNone), nil
		}
		return desc.Text(text.DescKeyMCPKBTopicsEmpty), nil
	}

	var sb strings.Builder
	ctxIo.SafeFprintf(
		&sb, desc.Text(text.DescKeyMCPKBTopicsHeader), len(names),
	)
	writeList(&sb, names, cfg.MaxListItems)
	return sb.String(), nil
}

// KBRead returns one page of the knowledge base: the index page
// of the named topic, or the kb's own index when topic is empty.
//
// A topic is a slash-separated path under the topics folder, as
// [KBTopics] lists it: "<topic>", or "<group>/<topic>" for a
// grouped one. A name that is not such a path in its plain form
// (".", "..", an absolute path, a doubled or trailing slash) is
// rejected before any file is touched.
//
// Parameters:
//   - d: runtime dependencies (unused, kept for signature uniformity)
//   - topic: topic path; empty for the kb index
//
// Returns:
//   - string: the page content
//   - error: invalid topic name, topic not found, or read error
func KBRead(_ *entity.MCPDeps, topic string) (string, error) {
	topic = strings.TrimSpace(topic)
	var (
		path    string
		pathErr error
	)
	if topic == "" {
		path, pathErr = kbPath.KBIndexFile()
	} else {
		local := filepath.FromSlash(topic)
		if topic == token.Dot || stdpath.Clean(topic) != topic ||
			!filepath.IsLocal(local) {
			return "", errMcp.TopicInvalid(topic)
		}
		path, pathErr = kbPath.KBTopicIndexFile(local)
	}
	if pathErr != nil {
		return "", pathErr
	}
	data, readErr := ctxIo.SafeReadUserFile(path)
	if errors.Is(readErr, os.ErrNotExist) {
		if topic == "" {
			return desc.Text(text.DescKeyMCPKBNone), nil
		}
		return "", errMcp.TopicNotFound(topic)
	}
	if readErr != nil {
		return "", readErr
	}
	return string(data), nil
}

// KBSearch searches every Markdown file under .context/kb/ for a
// literal, case-folded query and returns the matching lines with
// their kb-relative path and line number.
//
// Parameters:
//   - d: runtime dependencies (unused, kept for signature uniformity)
//   - query: text to find
//
// Returns:
//   - string: hit lines, capped at [cfg.MaxSearchHits], or a
//     no-match message
//   - error: empty query, path resolution, or walk error
func KBSearch(_ *entity.MCPDeps, query string) (string, error) {
	if strings.TrimSpace(query) == "" {
		return "", errMcp.QueryRequired()
	}
	kbDir, dirErr := kbPath.KBDir()
	if dirErr != nil {
		return "", dirErr
	}
	present, presentErr := kbPresent()
	if presentErr != nil {
		return "", presentErr
	}
	if !present {
		return desc.Text(text.DescKeyMCPKBNone), nil
	}

	queryFold := i18n.Fold(query)
	var sb strings.Builder
	hits := 0
	walkErr := filepath.WalkDir(kbDir, func(
		path string, entry fs.DirEntry, entryErr error,
	) error {
		if entryErr != nil {
			return entryErr
		}
		if hits >= cfg.MaxSearchHits {
			return filepath.SkipAll
		}
		if entry.IsDir() ||
			!strings.HasSuffix(entry.Name(), cfgFile.ExtMarkdown) {
			return nil
		}
		data, readErr := ctxIo.SafeReadUserFile(path)
		if readErr != nil {
			return nil
		}
		rel, relErr := filepath.Rel(kbDir, path)
		if relErr != nil {
			rel = path
		}
		hits += scanMatches(
			&sb, filepath.ToSlash(rel), data, queryFold,
			cfg.MaxSearchHits-hits,
		)
		return nil
	})
	if walkErr != nil {
		return "", errMcp.SearchRead(kbDir, walkErr)
	}
	if hits == 0 {
		return fmt.Sprintf(
			desc.Text(text.DescKeyMCPSearchNoMatch), query, kbDir,
		), nil
	}
	if hits >= cfg.MaxSearchHits {
		ctxIo.SafeFprintf(
			&sb, desc.Text(text.DescKeyMCPSearchCapped),
			cfg.MaxSearchHits,
		)
	}
	return sb.String(), nil
}
