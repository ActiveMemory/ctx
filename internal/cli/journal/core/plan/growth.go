//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package plan

import (
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/ActiveMemory/ctx/internal/cli/journal/core/extract"
	"github.com/ActiveMemory/ctx/internal/cli/journal/core/lock"
	"github.com/ActiveMemory/ctx/internal/config/file"
	"github.com/ActiveMemory/ctx/internal/config/journal"
	"github.com/ActiveMemory/ctx/internal/entity"
	"github.com/ActiveMemory/ctx/internal/io"
	"github.com/ActiveMemory/ctx/internal/journal/state"
)

// sourceStat returns the mtime (Unix seconds) and byte size of a
// session's source transcript, and whether the stat succeeded. It
// prefers the stat the parser took just before reading the file
// (entity.Session.SourceStat), so growth that lands mid-parse is never
// recorded as imported; an unstamped session is stat'd now. A missing
// or unreadable source disables growth detection for that session,
// which then degrades to skip-existing.
//
// Parameters:
//   - s: the parsed session
//
// Returns:
//   - mtime: Unix mtime in seconds (0 when ok is false)
//   - size: byte size (0 when ok is false)
//   - ok: true if the file was stat-able
func sourceStat(s *entity.Session) (mtime, size int64, ok bool) {
	if st := s.SourceStat; st != nil {
		return st.Mtime, st.Size, true
	}
	if s.SourceFile == "" {
		return 0, 0, false
	}
	info, err := os.Stat(s.SourceFile)
	if err != nil {
		return 0, 0, false
	}
	return info.ModTime().Unix(), info.Size(), true
}

// adoptRenderHash computes the render hash of an existing entry's body,
// used to adopt a session imported before source tracking existed (v1).
// Recording this hash at adoption time lets a later growth sweep prove
// the entry is still ctx-owned and re-render it, instead of treating
// the empty recorded hash as a hand edit and stranding the growth.
//
// Parameters:
//   - path: absolute path to the existing entry file
//
// Returns:
//   - string: render hash of the body, or "" if the file is unreadable
func adoptRenderHash(path string) string {
	data, err := io.SafeReadUserFile(filepath.Clean(path))
	if err != nil {
		return ""
	}
	return state.HashRender(extract.StripFrontmatter(string(data)))
}

// bodyEdited reports whether an existing entry's body differs from the
// hash ctx recorded for its last authored write. An entry with no
// recorded hash (pre-v2, or never written under v2) is treated as
// edited: ctx cannot prove it owns the body, so it must not clobber it.
//
// Parameters:
//   - path: absolute path to the existing entry file
//   - recordedHash: the render hash ctx recorded for this entry
//
// Returns:
//   - bool: true if the body was edited outside ctx (or cannot be read)
func bodyEdited(path, recordedHash string) bool {
	if recordedHash == "" {
		return true
	}
	data, err := io.SafeReadUserFile(filepath.Clean(path))
	if err != nil {
		return true
	}
	body := extract.StripFrontmatter(string(data))
	return state.HashRender(body) != recordedHash
}

// staleParts plans the removal of an entry's part files past its new
// part count, which a re-render from a shorter source no longer
// writes or links. A locked or hand-edited part is left alone.
//
// The parts are found by listing the journal directory, not by
// counting up from the new part count: a removal that deleted part N
// and failed on part N+1 leaves a gap, and the retry on the next sweep
// has to find the part behind it.
//
// Parameters:
//   - s: session the entry belongs to
//   - journalDir: absolute path to the journal directory
//   - baseName: entry filename without extension
//   - numParts: the entry's new part count
//   - jstate: journal state for lock and render-hash checks
//
// Returns:
//   - []entity.FileAction: one ActionRemove per stale ctx-owned part,
//     in part order
func staleParts(
	s *entity.Session, journalDir, baseName string, numParts int,
	jstate *state.State,
) []entity.FileAction {
	entries, readErr := os.ReadDir(journalDir)
	if readErr != nil {
		return nil
	}
	prefix := baseName + journal.MultipartSuffix
	var stale []entity.FileAction
	for _, e := range entries {
		filename := e.Name()
		num, isPart := strings.CutPrefix(filename, prefix)
		if !isPart {
			continue
		}
		num, isPart = strings.CutSuffix(num, file.ExtMarkdown)
		if !isPart {
			continue
		}
		part, convErr := strconv.Atoi(num)
		if convErr != nil || part <= numParts {
			continue
		}
		path := filepath.Join(journalDir, filename)
		if jstate.Locked(filename) || lock.HasLocked(path) ||
			bodyEdited(path, jstate.RenderHash(filename)) {
			continue
		}
		stale = append(stale, entity.FileAction{
			Session:  s,
			Filename: filename,
			Path:     path,
			Part:     part,
			Action:   entity.ActionRemove,
		})
	}
	sort.Slice(stale, func(i, j int) bool {
		return stale[i].Part < stale[j].Part
	})
	return stale
}
