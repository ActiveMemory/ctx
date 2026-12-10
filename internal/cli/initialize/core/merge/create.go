//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package merge

import (
	"strings"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/cli/initialize/core/backup"
	"github.com/ActiveMemory/ctx/internal/cli/initialize/core/confirm"
	"github.com/ActiveMemory/ctx/internal/cli/initialize/core/entry"
	"github.com/ActiveMemory/ctx/internal/config/fs"
	"github.com/ActiveMemory/ctx/internal/config/token"
	"github.com/ActiveMemory/ctx/internal/entity"
	errFs "github.com/ActiveMemory/ctx/internal/err/fs"
	errPrompt "github.com/ActiveMemory/ctx/internal/err/prompt"
	"github.com/ActiveMemory/ctx/internal/io"
	"github.com/ActiveMemory/ctx/internal/validate"
	"github.com/ActiveMemory/ctx/internal/write/initialize"
)

// OrCreate handles the common pattern of creating a new file or
// merging ctx content into an existing one.
//
// Parameters:
//   - cmd: Cobra command for output and input
//   - p: Merge parameters
//
// Returns:
//   - created: True if the file was created fresh (no existing file)
//   - error: Non-nil if the file is a symlink or not a regular
//     file, if an existing file cannot be read (either way it is
//     left unchanged), or if a write fails
func OrCreate(cmd *cobra.Command, p entity.MergeParams) (bool, error) {
	fileExists, validateErr := validate.ManagedTarget(p.Filename)
	if validateErr != nil {
		return false, validateErr
	}

	if !fileExists {
		if writeErr := io.SafeWriteFile(
			p.Filename, p.TemplateContent, fs.PermFile,
		); writeErr != nil {
			return false, errFs.FileWrite(p.Filename, writeErr)
		}
		return true, nil
	}

	existingContent, readErr := io.SafeReadUserFile(p.Filename)
	if readErr != nil {
		return false, errFs.FileRead(p.Filename, readErr)
	}

	existingStr := string(existingContent)
	hasCtxMarkers := strings.Contains(existingStr, p.MarkerStart)

	if hasCtxMarkers {
		if SectionCurrent(p, existingStr) {
			initialize.CtxContentExists(cmd, p.Filename)
			return false, nil
		}
		if !p.Force {
			initialize.CtxContentOutdated(cmd, p.Filename)
			return false, nil
		}
		updateErr := UpdateMarkedSection(
			cmd, p.BackupDir, p.Filename, existingStr, p.TemplateContent,
			p.MarkerStart, p.MarkerEnd,
		)
		if updateErr != nil {
			return false, updateErr
		}
		initialize.UpdatedSection(cmd, p.Filename, p.UpdateTextKey)
		return false, nil
	}

	if !p.AutoMerge {
		if p.NoPrompt {
			initialize.CtxContentMissing(cmd, p.Filename)
			return false, nil
		}
		initialize.FileExistsNoCtx(cmd, p.Filename)
		initialize.MergePrompt(cmd, p.ConfirmPrompt)
		yes, inputErr := confirm.Yes(cmd)
		if inputErr != nil {
			return false, inputErr
		}
		if !yes {
			initialize.SkippedPlain(cmd, p.Filename)
			return false, nil
		}
	}

	if bkErr := backup.File(
		cmd, p.BackupDir, p.Filename, existingContent,
	); bkErr != nil {
		return false, bkErr
	}

	// Insert only the marker-bounded ctx block: the template's own
	// title belongs to a fresh file, not to one that has a title.
	section, sectionErr := markedSection(
		p.Filename, string(p.TemplateContent), p.MarkerStart, p.MarkerEnd,
	)
	if sectionErr != nil {
		return false, sectionErr
	}
	insertPos := entry.FindInsertionPoint(existingStr)
	// The block and the seams take the file's line ending; trim CR
	// with LF so no stray CR is left at a seam.
	newline := LineEnding(existingStr)
	head := strings.TrimRight(existingStr[:insertPos], token.TrimCR)
	tail := strings.TrimLeft(existingStr[insertPos:], token.TrimCR)
	mergedContent := ToLineEnding(section, newline) + newline
	if head != "" {
		mergedContent = head + newline + newline + mergedContent
	}
	if tail != "" {
		mergedContent += newline + tail
	}

	if writeErr := io.SafeWriteFile(
		p.Filename, []byte(mergedContent), fs.PermFile,
	); writeErr != nil {
		return false, errFs.WriteMerged(p.Filename, writeErr)
	}
	initialize.Merged(cmd, p.Filename)
	return false, nil
}

// UpdateMarkedSection replaces content between start/end markers in a file.
//
// Backs the file up before writing. If the end marker is missing,
// replaces it from the start marker to the end of the file. The new
// block and the blank lines around it take the line ending most of
// the lines outside the block use ([LineEnding]), or the whole
// file's when there are none. A second H1 that an earlier ctx left
// above the block, the template's title, is dropped
// ([dropStrayTitle]).
//
// Parameters:
//   - cmd: Cobra command for output
//   - backupDir: Backup directory, or empty for a .bak next to the
//     file (see [backup.File])
//   - filename: Path to the file being updated
//   - existing: Current file content
//   - newTemplate: New template content (must contain both markers)
//   - markerStart: Opening marker string
//   - markerEnd: Closing marker string
//
// Returns:
//   - error: Non-nil if markers are missing or file operations fail
func UpdateMarkedSection(
	cmd *cobra.Command,
	backupDir, filename, existing string,
	newTemplate []byte,
	markerStart, markerEnd string,
) error {
	startIdx := strings.Index(existing, markerStart)
	if startIdx == -1 {
		return errPrompt.MarkerNotFound(filename)
	}

	endIdx := strings.Index(existing, markerEnd)
	if endIdx == -1 {
		endIdx = len(existing)
	} else {
		endIdx += len(markerEnd)
	}

	template := string(newTemplate)
	sectionContent, sectionErr := markedSection(
		filename, template, markerStart, markerEnd,
	)
	if sectionErr != nil {
		return sectionErr
	}
	title, _, _ := strings.Cut(template, markerStart)
	before := existing[:startIdx]
	head := dropStrayTitle(before, strings.TrimSpace(title))
	tail := existing[endIdx:]
	headText := strings.TrimRight(head, token.TrimCR)
	tailText := strings.TrimLeft(tail, token.TrimCR)
	// The line ending comes from the lines that stay, not from the
	// old block, the dropped title or the blank lines around the
	// block: an earlier ctx wrote those, LF into a CRLF file. The
	// line above a dropped title keeps its own line ending in the
	// count.
	kept := headText + tailText
	if head != before {
		rest := before[len(headText):]
		lineEnd := rest[:strings.Index(rest, token.NewlineLF)+1]
		kept = headText + lineEnd + tailText
	}
	if !strings.Contains(kept, token.NewlineLF) {
		kept = existing
	}
	newline := LineEnding(kept)
	newContent := headText + ToLineEnding(head[len(headText):], newline) +
		ToLineEnding(sectionContent, newline) +
		ToLineEnding(tail[:len(tail)-len(tailText)], newline) + tailText

	if bkErr := backup.File(
		cmd, backupDir, filename, []byte(existing),
	); bkErr != nil {
		return bkErr
	}

	if writeErr := io.SafeWriteFile(
		filename, []byte(newContent), fs.PermFile,
	); writeErr != nil {
		return errFs.FileUpdate(filename, writeErr)
	}

	return nil
}

// SectionCurrent reports whether the ctx block of an existing file
// already matches the template's block, line endings aside, so a
// refresh would change nothing and needs no backup. The CLAUDE.md
// step also uses it: it bridges only to an AGENTS.md whose block is
// current.
//
// Parameters:
//   - p: Merge parameters (markers and template content)
//   - existing: Current file content
//
// Returns:
//   - bool: True if the file holds both markers and the block
//     between them equals the template's
func SectionCurrent(p entity.MergeParams, existing string) bool {
	start := strings.Index(existing, p.MarkerStart)
	if start == -1 {
		return false
	}
	end := strings.Index(existing[start:], p.MarkerEnd)
	if end == -1 {
		return false
	}
	have := existing[start : start+end+len(p.MarkerEnd)]
	want, wantErr := markedSection(
		p.Filename, string(p.TemplateContent), p.MarkerStart, p.MarkerEnd,
	)
	if wantErr != nil {
		return false
	}
	lf := strings.NewReplacer(token.NewlineCRLF, token.NewlineLF)
	return lf.Replace(have) == lf.Replace(want)
}
