//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package catalog

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/ActiveMemory/ctx/internal/cli/system/core/state"
	cfgDream "github.com/ActiveMemory/ctx/internal/config/dream"
	cfgFs "github.com/ActiveMemory/ctx/internal/config/fs"
	"github.com/ActiveMemory/ctx/internal/config/mcp/cfg"
	"github.com/ActiveMemory/ctx/internal/config/mcp/field"
	"github.com/ActiveMemory/ctx/internal/config/token"
	cfgWarn "github.com/ActiveMemory/ctx/internal/config/warn"
	errMcp "github.com/ActiveMemory/ctx/internal/err/mcp"
	ctxIo "github.com/ActiveMemory/ctx/internal/io"
	logWarn "github.com/ActiveMemory/ctx/internal/log/warn"
)

// stageDraft writes an inline dream draft to a scratch file under
// .context/state/ and returns its path for --json-file, so a
// client that cannot create files can complete a promote action.
// The command reads the draft while it runs; the cleanup removes
// the file afterwards, so a preview leaves nothing behind.
//
// The proposal id is part of the file name, so an id that is not
// a single plain path element ("/" and "." included) is refused
// before anything is written.
//
// Parameters:
//   - value: the draft, a JSON document
//   - args: the call's arguments; the proposal id is read from it
//
// Returns:
//   - string: path of the staged draft
//   - func(): removes the staged draft
//   - error: the draft is not valid JSON, the id is missing or
//     cannot name a file, or the write failed
func stageDraft(
	value string, args map[string]interface{},
) (string, func(), error) {
	if !json.Valid([]byte(value)) {
		return "", nil, errMcp.DraftInvalid(field.Draft)
	}
	id, _ := args[field.ID].(string)
	if id == "" {
		return "", nil, errMcp.ArgRequired(field.ID)
	}
	if id == token.Dot || !filepath.IsLocal(id) ||
		filepath.Base(id) != id {
		return "", nil, errMcp.ArgInvalid(field.ID, id)
	}
	stateDir, dirErr := state.Dir()
	if dirErr != nil {
		return "", nil, dirErr
	}
	if mkErr := ctxIo.SafeMkdirAll(
		stateDir, cfgFs.PermRestrictedDir,
	); mkErr != nil {
		return "", nil, mkErr
	}
	path := filepath.Join(
		stateDir, cfg.DraftPrefix+id+cfgDream.ExtJSON,
	)
	if writeErr := ctxIo.SafeWriteFileAtomic(
		path, []byte(value), cfgFs.PermSecret,
	); writeErr != nil {
		return "", nil, writeErr
	}
	return path, func() {
		if rmErr := os.Remove(path); rmErr != nil {
			logWarn.Warn(cfgWarn.Remove, path, rmErr)
		}
	}, nil
}
