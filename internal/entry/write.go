//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package entry

import (
	"os"
	"path/filepath"

	"github.com/ActiveMemory/ctx/internal/cli/add/core/format"
	coreAppend "github.com/ActiveMemory/ctx/internal/cli/add/core/insert"
	"github.com/ActiveMemory/ctx/internal/config/entry"
	"github.com/ActiveMemory/ctx/internal/config/fs"
	"github.com/ActiveMemory/ctx/internal/entity"
	errAdd "github.com/ActiveMemory/ctx/internal/err/add"
	errFs "github.com/ActiveMemory/ctx/internal/err/fs"
	"github.com/ActiveMemory/ctx/internal/i18n"
	"github.com/ActiveMemory/ctx/internal/io"
	"github.com/ActiveMemory/ctx/internal/rc"
	"github.com/ActiveMemory/ctx/internal/write/theme"
)

// Write formats and writes an entry to the appropriate context file.
//
// Handles the complete write cycle: read existing content,
// format the entry, append it, and write back. No index is
// maintained in the file; a table of contents is projected on
// demand by `ctx index <file>`.
//
// Parameters:
//   - params: Params containing type, content, and optional fields
//
// Returns:
//   - error: Non-nil if the type is unknown, the file
//     doesn't exist, or write fails
func Write(params entity.EntryParams) error {
	fType := i18n.Fold(params.Type)

	fileName, ok := entry.CtxFile(fType)
	if !ok {
		return errAdd.UnknownType(fType)
	}

	contextDir := params.ContextDir
	if contextDir == "" {
		declared, ctxErr := rc.ContextDir()
		if ctxErr != nil {
			return ctxErr
		}
		contextDir = declared
	}
	filePath := filepath.Join(contextDir, fileName)

	if _, statErr := os.Stat(filePath); os.IsNotExist(statErr) {
		return errAdd.FileNotFound(filePath)
	}

	existing, readErr := io.SafeReadUserFile(filepath.Clean(filePath))
	if readErr != nil {
		return errFs.FileRead(filePath, readErr)
	}

	// `--section Themes` declares a theme rather than adding an entry: the
	// content is a "<name> — <gist>" spec, not a formatted entry body.
	if theme.IsTarget(params.Section) {
		newRoot, themeErr := theme.Apply(
			contextDir, fileName, string(existing), params.Content,
		)
		if themeErr != nil {
			return themeErr
		}
		if writeErr := io.SafeWriteFile(
			filePath, newRoot, fs.PermFile,
		); writeErr != nil {
			return errFs.FileWrite(filePath, writeErr)
		}
		return nil
	}

	formatted, fmtErr := Format(params)
	if fmtErr != nil {
		return fmtErr
	}

	newContent := coreAppend.AppendEntry(
		existing, formatted, fType, params.Section,
	)

	if writeErr := io.SafeWriteFile(
		filePath, newContent, fs.PermFile,
	); writeErr != nil {
		return errFs.FileWrite(filePath, writeErr)
	}

	return nil
}

// Format renders the entry block Write appends for params, so a
// preview shows the exact text that lands in the context file (the
// timestamp in its heading is taken at render time).
//
// Parameters:
//   - params: entry parameters with type, content, and the type's
//     fields
//
// Returns:
//   - string: the formatted entry block
//   - error: non-nil for an unknown type or a formatting failure
func Format(params entity.EntryParams) (string, error) {
	switch fType := i18n.Fold(params.Type); fType {
	case entry.Decision:
		return format.Decision(
			params.Content, params.Context, params.Rationale, params.Consequence,
		)
	case entry.Task:
		return format.Task(
			params.Content, params.Priority,
			params.SessionID, params.Branch, params.Commit,
		), nil
	case entry.Learning:
		return format.Learning(
			params.Content, params.Context, params.Lesson, params.Application,
		)
	case entry.Convention:
		return format.Convention(params.Content), nil
	default:
		return "", errAdd.UnknownType(fType)
	}
}

// ValidateAndWrite validates the entry params and writes the entry.
//
// Parameters:
//   - params: entry parameters with type, content, and optional fields
//
// Returns:
//   - error: validation or write error
func ValidateAndWrite(params entity.EntryParams) error {
	if vErr := Validate(params, nil); vErr != nil {
		return vErr
	}
	return Write(params)
}
