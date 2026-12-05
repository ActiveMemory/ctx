//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package run

import (
	"path/filepath"

	"github.com/spf13/cobra"

	coreEntry "github.com/ActiveMemory/ctx/internal/cli/add/core/entry"
	"github.com/ActiveMemory/ctx/internal/cli/add/core/example"
	"github.com/ActiveMemory/ctx/internal/cli/add/core/extract"
	corePub "github.com/ActiveMemory/ctx/internal/cli/connection/core/publish"
	"github.com/ActiveMemory/ctx/internal/cli/system/core/state"
	cfgEntry "github.com/ActiveMemory/ctx/internal/config/entry"
	cfgTrace "github.com/ActiveMemory/ctx/internal/config/trace"
	"github.com/ActiveMemory/ctx/internal/entity"
	"github.com/ActiveMemory/ctx/internal/entry"
	errAdd "github.com/ActiveMemory/ctx/internal/err/add"
	"github.com/ActiveMemory/ctx/internal/hub"
	"github.com/ActiveMemory/ctx/internal/i18n"
	"github.com/ActiveMemory/ctx/internal/rc"
	"github.com/ActiveMemory/ctx/internal/trace"
	writeAdd "github.com/ActiveMemory/ctx/internal/write/add"
	writeConnect "github.com/ActiveMemory/ctx/internal/write/connect"
)

// Run executes the add command logic for the four noun-first
// add subcommands.
//
// Reads content from the specified source (argument, file, or
// stdin), validates the entry, and writes it to the appropriate
// context file.
//
// Parameters:
//   - cmd: Cobra command for output
//   - args: Command arguments; args[0] is the entry type
//     (task/decision/learning/convention) and args[1:] is content
//   - flags: All flag values from the command
//
// Returns:
//   - error: Non-nil if content is missing, type is invalid,
//     required flags are missing, or file operations fail
func Run(cmd *cobra.Command, args []string, flags entity.AddConfig) error {
	if _, ctxErr := rc.RequireContextDir(); ctxErr != nil {
		cmd.SilenceUsage = true
		return ctxErr
	}
	fType := i18n.Fold(args[0])

	content, extractErr := extract.Content(args, flags)
	if extractErr != nil || content == "" {
		return errAdd.NoContentProvided(fType, example.ForType(fType))
	}

	params := entity.EntryParams{
		Type:        fType,
		Content:     content,
		Section:     flags.Section,
		Priority:    flags.Priority,
		SessionID:   flags.SessionID,
		Branch:      flags.Branch,
		Commit:      flags.Commit,
		Context:     flags.Context,
		Rationale:   flags.Rationale,
		Consequence: flags.Consequence,
		Lesson:      flags.Lesson,
		Application: flags.Application,
	}

	if validateErr := entry.Validate(
		params, example.ForType,
	); validateErr != nil {
		return validateErr
	}

	fName, ok := cfgEntry.CtxFile(fType)
	if !ok {
		return errAdd.UnknownType(fType)
	}

	if writeErr := entry.Write(params); writeErr != nil {
		return writeErr
	}

	writeAdd.Added(cmd, fName)

	stateDir, dirErr := state.Dir()
	if dirErr != nil {
		return dirErr
	}

	if flags.Share {
		pubEntry := hub.PublishEntry{
			Type:    fType,
			Content: content,
			Origin:  filepath.Base(stateDir),
		}
		if pubErr := corePub.Run(
			cmd, []hub.PublishEntry{pubEntry},
		); pubErr != nil {
			writeConnect.PublishFailed(cmd, pubErr)
		}
	}

	AfterWrite(cmd, fType, content, stateDir)

	return nil
}

// AfterWrite runs the steps that follow a written entry: the spec
// nudge for a task that needs a spec, and the best-effort first-entry
// trace ref for a decision or a learning, which the commit hook turns
// into the context trailer.
//
// Parameters:
//   - cmd: Cobra command for output
//   - fType: the entry type written
//   - content: the entry content
//   - stateDir: the state directory that holds the pending trace refs
func AfterWrite(cmd *cobra.Command, fType, content, stateDir string) {
	if fType == cfgEntry.Task && coreEntry.NeedsSpec(content) {
		writeAdd.SpecNudge(cmd)
	}

	if fType == cfgEntry.Decision || fType == cfgEntry.Learning {
		// Acceptable discard: trace provenance is best-effort and must
		// never fail the add; a missed first-entry ref is tolerable.
		_ = trace.Record(fType+cfgTrace.RefFirstEntry, stateDir)
	}
}
