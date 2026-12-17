//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package dream

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"strings"

	cfgDream "github.com/ActiveMemory/ctx/internal/config/dream"
	cfgFs "github.com/ActiveMemory/ctx/internal/config/fs"
	cfgToken "github.com/ActiveMemory/ctx/internal/config/token"
	"github.com/ActiveMemory/ctx/internal/entity"
	errDream "github.com/ActiveMemory/ctx/internal/err/dream"
	execGit "github.com/ActiveMemory/ctx/internal/exec/git"
	ctxIo "github.com/ActiveMemory/ctx/internal/io"
)

// indexedSessionFinder builds the default session finder: a transcript
// scan whose pre-parse filter is backed by dreams/sessions-index.json.
//
// The scan skips a file the index lists with its current size and
// modification time. After the scan, every other file it visited that
// holds none of the returned non-executor sessions is recorded: a file
// no parser reads (such as a tool-result file), another project's
// transcript, an executor-only transcript, a copy that lost the
// richest-copy dedupe, or a file that failed to parse. Files
// holding this project's sessions are never recorded, so they are
// parsed on every pass. Entries for files not seen this pass are
// dropped. A missing, unreadable, other-version or other-project index
// starts empty.
//
// Parameters:
//   - dreamsDir: absolute path to the dreams/ notebook directory
//   - scan: transcript scan with a pre-parse file filter, such as
//     parser.FindSessionsForCWDFiltered
//
// Returns:
//   - SessionFinder: discovers project sessions and saves the index;
//     fails on a scan error, a guard refusal, or an index write error
func indexedSessionFinder(
	dreamsDir string,
	scan func(
		cwd string,
		keep func(path string, info os.FileInfo) bool,
		additionalDirs ...string,
	) ([]*entity.Session, error),
) SessionFinder {
	return func(projectRoot string) ([]*entity.Session, error) {
		project := Hash([]byte(strings.Join([]string{
			projectRoot, execGit.RemoteURL(projectRoot),
		}, cfgToken.Colon)))
		prior := loadSessionIndex(dreamsDir, project)
		next := sessionIndex{
			Version: cfgDream.SessionIndexVersion,
			Project: project,
			Files:   make(map[string]indexedFile),
		}
		parsed := make(map[string]indexedFile)
		keep := func(path string, info os.FileInfo) bool {
			key := Hash([]byte(path))
			seen := indexedFile{
				Size:      info.Size(),
				ModTimeNs: info.ModTime().UnixNano(),
			}
			if was, ok := prior.Files[key]; ok && was == seen {
				next.Files[key] = seen
				return false
			}
			parsed[key] = seen
			return true
		}
		sessions, scanErr := scan(projectRoot, keep)
		if scanErr != nil {
			return nil, scanErr
		}
		for _, s := range sessions {
			if s != nil && !executorSession(s) {
				delete(parsed, Hash([]byte(s.SourceFile)))
			}
		}
		maps.Copy(next.Files, parsed)
		if saveErr := saveSessionIndex(
			projectRoot, dreamsDir, next,
		); saveErr != nil {
			return nil, saveErr
		}
		return sessions, nil
	}
}

// loadSessionIndex reads dreams/sessions-index.json. The index is a
// cache, so a missing, unreadable or undecodable file, another
// version, or another project's index yields an empty index.
//
// Parameters:
//   - dreamsDir: absolute path to the dreams/ notebook directory
//   - project: hash of the project root and its git origin
//
// Returns:
//   - sessionIndex: the stored index, or an empty one
func loadSessionIndex(dreamsDir, project string) sessionIndex {
	data, readErr := ctxIo.SafeReadUserFile(
		filepath.Join(dreamsDir, cfgDream.FileSessionIndex),
	)
	if readErr != nil {
		return sessionIndex{}
	}
	var idx sessionIndex
	if decodeErr := json.Unmarshal(data, &idx); decodeErr != nil {
		return sessionIndex{}
	}
	if idx.Version != cfgDream.SessionIndexVersion ||
		idx.Project != project {
		return sessionIndex{}
	}
	return idx
}

// saveSessionIndex writes idx to dreams/sessions-index.json through
// the dream's structural guards, as indented JSON with owner-only
// permissions.
//
// Parameters:
//   - projectRoot: absolute path to the project root
//   - dreamsDir: absolute path to the dreams/ notebook directory
//   - idx: index to persist
//
// Returns:
//   - error: guard refusal, directory creation, marshal, or atomic
//     write failure
func saveSessionIndex(
	projectRoot, dreamsDir string, idx sessionIndex,
) error {
	path := filepath.Join(dreamsDir, cfgDream.FileSessionIndex)
	if guardErr := guard(
		projectRoot, path, cfgDream.ActionKeep,
	); guardErr != nil {
		return guardErr
	}
	if mkErr := ctxIo.SafeMkdirAll(
		dreamsDir, cfgFs.PermRestrictedDir,
	); mkErr != nil {
		return errDream.Mkdir(dreamsDir, mkErr)
	}
	data, marshalErr := json.MarshalIndent(idx, "", cfgDream.JSONIndent)
	if marshalErr != nil {
		return errDream.MarshalState(marshalErr)
	}
	data = append(data, cfgToken.NewlineLF...)
	if writeErr := ctxIo.SafeWriteFileAtomic(
		path, data, cfgFs.PermSecret,
	); writeErr != nil {
		return errDream.WriteState(path, writeErr)
	}
	return nil
}
