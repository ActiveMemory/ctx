//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package dispose

import (
	"os"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/cli/add/core/example"
	"github.com/ActiveMemory/ctx/internal/cli/add/core/jsonpayload"
	"github.com/ActiveMemory/ctx/internal/cli/add/core/run"
	dreamPaths "github.com/ActiveMemory/ctx/internal/cli/dream/core/paths"
	"github.com/ActiveMemory/ctx/internal/cli/system/core/state"
	cfgDream "github.com/ActiveMemory/ctx/internal/config/dream"
	cfgEntry "github.com/ActiveMemory/ctx/internal/config/entry"
	cFlag "github.com/ActiveMemory/ctx/internal/config/flag"
	engine "github.com/ActiveMemory/ctx/internal/dream"
	"github.com/ActiveMemory/ctx/internal/entity"
	"github.com/ActiveMemory/ctx/internal/entry"
	errAdd "github.com/ActiveMemory/ctx/internal/err/add"
	errDream "github.com/ActiveMemory/ctx/internal/err/dream"
	"github.com/ActiveMemory/ctx/internal/sanitize"
	"github.com/ActiveMemory/ctx/internal/validate"
	writeAdd "github.com/ActiveMemory/ctx/internal/write/add"
	writeDream "github.com/ActiveMemory/ctx/internal/write/dream"
	"github.com/ActiveMemory/ctx/internal/write/theme"
)

// load resolves the dream working locations, refuses an id the ledger
// already records (also once its run is gone), and finds the live
// proposal with id across all run directories.
//
// Parameters:
//   - id: the proposal ID to locate
//
// Returns:
//   - dreamPaths.Resolved: the resolved working locations
//   - engine.Proposal: the matching proposal
//   - error: a resolution or ledger read failure, AlreadyDecided, or
//     proposal-not-found
func load(id string) (dreamPaths.Resolved, engine.Proposal, error) {
	loc, locErr := dreamPaths.Resolve()
	if locErr != nil {
		return dreamPaths.Resolved{}, engine.Proposal{}, locErr
	}
	ledger, ledgerErr := engine.ReadLedger(loc.Dreams)
	if ledgerErr != nil {
		return loc, engine.Proposal{}, ledgerErr
	}
	if engine.Seen(ledger, id) {
		return loc, engine.Proposal{}, errDream.AlreadyDecided(id)
	}
	p, findErr := engine.FindProposalAcrossRuns(loc.Root, loc.Dreams, id)
	if findErr != nil {
		return loc, engine.Proposal{}, findErr
	}
	return loc, p, nil
}

// fit refuses completion flags that do not fit action, before the
// engine runs: --json-file completes an entry-backed promote-* action,
// --file a promote, promote-skill, or merge, and --dry-run needs
// --json-file. Any other action takes none of them.
//
// Parameters:
//   - id: the proposal ID
//   - action: the action being applied
//   - opts: the completion flags
//
// Returns:
//   - error: DraftAction on a mismatch; nil otherwise
func fit(id string, action cfgDream.ProposalAction, opts Options) error {
	_, entryBacked := entryType(action)
	artifact := action == cfgDream.ActionPromote ||
		action == cfgDream.ActionPromoteSkill ||
		action == cfgDream.ActionMerge
	if (opts.JSONFile != "" && !entryBacked) ||
		(opts.File != "" && !artifact) ||
		(opts.DryRun && opts.JSONFile == "") {
		return errDream.DraftAction(id, action)
	}
	return nil
}

// entryType maps an entry-backed generative action to the entry type
// it adds.
//
// Parameters:
//   - action: the action being applied
//
// Returns:
//   - string: the entry type (learning, decision, convention, task)
//   - bool: false when the action does not add an entry
func entryType(action cfgDream.ProposalAction) (string, bool) {
	switch action {
	case cfgDream.ActionPromoteLearning:
		return cfgEntry.Learning, true
	case cfgDream.ActionPromoteDecision:
		return cfgEntry.Decision, true
	case cfgDream.ActionPromoteConvention:
		return cfgEntry.Convention, true
	case cfgDream.ActionPromoteTask:
		return cfgEntry.Task, true
	default:
		return "", false
	}
}

// finish prints a mechanical result. A generative result is completed
// from the draft or the artifact in opts, and recorded only once that
// succeeds; with neither, it is refused and nothing is recorded.
//
// Parameters:
//   - cmd: cobra command for output
//   - loc: the resolved working locations
//   - p: the proposal being decided
//   - decision: accepted or amended
//   - res: what the engine did
//   - opts: the note and the completion flags
//
// Returns:
//   - error: CompletionRequired, DraftHome, or a completion failure
func finish(
	cmd *cobra.Command, loc dreamPaths.Resolved, p engine.Proposal,
	decision cfgDream.Decision, res engine.ApplyResult, opts Options,
) error {
	if !res.Generative {
		writeDream.Disposition(cmd, p.ID, decision, res)
		return nil
	}
	if opts.JSONFile == "" && opts.File == "" {
		return errDream.CompletionRequired(p.ID, res.Action)
	}
	home, homeErr := os.UserHomeDir()
	if homeErr != nil {
		return errDream.DraftHome(homeErr)
	}
	if opts.File != "" {
		return completeArtifact(cmd, loc, home, p, decision, res.Action, opts)
	}
	return completeEntry(cmd, loc, home, p, decision, res.Action, opts)
}

// completeEntry adds the canonical entry the draft at opts.JSONFile
// describes, records the decision, then runs the post-write steps of
// ctx <noun> add (the spec nudge and the first-entry trace ref). With
// opts.DryRun it prints the entry instead and writes and records
// nothing.
//
// Parameters:
//   - cmd: cobra command for output
//   - loc: the resolved working locations
//   - home: the user home directory, for the path rewrite
//   - p: the proposal being decided
//   - decision: accepted or amended
//   - action: the entry-backed action applied
//   - opts: the note, the draft path, and the dry-run flag
//
// Returns:
//   - error: a draft, validation, format, state-directory, or write
//     failure, or LedgerAfterWrite when the entry was written but not
//     recorded
func completeEntry(
	cmd *cobra.Command, loc dreamPaths.Resolved, home string,
	p engine.Proposal, decision cfgDream.Decision,
	action cfgDream.ProposalAction, opts Options,
) error {
	params, paramsErr := draftParams(opts.JSONFile, action, loc.Root, home)
	if paramsErr != nil {
		return paramsErr
	}
	fName, ok := cfgEntry.CtxFile(params.Type)
	if !ok {
		return errAdd.UnknownType(params.Type)
	}
	if opts.DryRun {
		formatted, formatErr := entry.Format(params)
		if formatErr != nil {
			return formatErr
		}
		writeDream.Preview(cmd, p.ID, fName, formatted)
		return nil
	}
	stateDir, dirErr := state.Dir()
	if dirErr != nil {
		return dirErr
	}
	if writeErr := entry.Write(params); writeErr != nil {
		return writeErr
	}
	if recErr := engine.Record(
		loc.Dreams, p, decision, action, opts.Note,
	); recErr != nil {
		return errDream.LedgerAfterWrite(fName, p.ID, recErr)
	}
	writeAdd.Added(cmd, fName)
	writeDream.Disposition(cmd, p.ID, decision, engine.ApplyResult{
		Performed: true, Action: action,
	})
	run.AfterWrite(cmd, params.Type, params.Content, stateDir)
	return nil
}

// draftParams loads the draft at path in the ctx <noun> add
// --json-file shape, sanitizes every field for a tracked write,
// escapes the entry headers and task checkboxes a field, or the entry
// text the title and body join into, could forge (as the MCP ctx_add
// tool does), and builds the entry it adds for action. It refuses
// what the add command refuses: an empty or placeholder required
// field and an entry that fails validation; and it refuses the themes
// index.
//
// Parameters:
//   - path: the draft path
//   - action: the entry-backed action applied
//   - root: the project root, for the path rewrite
//   - home: the user home directory, for the path rewrite
//
// Returns:
//   - entity.EntryParams: the sanitized entry
//   - error: a read, decode, sanitize, themes, placeholder, or
//     validation failure
func draftParams(
	path string, action cfgDream.ProposalAction, root, home string,
) (entity.EntryParams, error) {
	// fit admits a draft only for an entry-backed action.
	fType, _ := entryType(action)
	draft, loadErr := jsonpayload.Load(path)
	if loadErr != nil {
		return entity.EntryParams{}, loadErr
	}
	for _, field := range []*string{
		&draft.Title, &draft.Body, &draft.Context, &draft.Rationale,
		&draft.Consequence, &draft.Lesson, &draft.Application,
		&draft.Priority, &draft.Section, &draft.Provenance.SessionID,
		&draft.Provenance.Branch, &draft.Provenance.Commit,
	} {
		clean, cleanErr := engine.SanitizeDraft(*field, root, home)
		if cleanErr != nil {
			return entity.EntryParams{}, cleanErr
		}
		*field = sanitize.Content(clean)
	}
	draft.Provenance.SessionID = sanitize.SessionID(
		draft.Provenance.SessionID,
	)
	if theme.IsTarget(draft.Section) {
		return entity.EntryParams{}, errDream.DraftThemes(draft.Section)
	}
	params := entity.EntryParams{
		Type:        fType,
		Content:     sanitize.Content(draft.Content()),
		Section:     draft.Section,
		Priority:    draft.Priority,
		SessionID:   draft.Provenance.SessionID,
		Branch:      draft.Provenance.Branch,
		Commit:      draft.Provenance.Commit,
		Context:     draft.Context,
		Rationale:   draft.Rationale,
		Consequence: draft.Consequence,
		Lesson:      draft.Lesson,
		Application: draft.Application,
	}
	for _, field := range requiredFields(params) {
		if rejectErr := validate.RejectPlaceholder(
			field[0], field[1],
		); rejectErr != nil {
			return entity.EntryParams{}, rejectErr
		}
	}
	if validErr := entry.Validate(params, example.ForType); validErr != nil {
		return entity.EntryParams{}, validErr
	}
	return params, nil
}

// requiredFields lists the flag name and value of each field the
// ctx <noun> add command refuses when empty or a placeholder: the
// body of a learning or a decision, and the section of a convention.
//
// Parameters:
//   - params: the entry being added
//
// Returns:
//   - [][2]string: flag name and value pairs; nil for a task
func requiredFields(params entity.EntryParams) [][2]string {
	switch params.Type {
	case cfgEntry.Learning:
		return [][2]string{
			{cFlag.Context, params.Context},
			{cFlag.Lesson, params.Lesson},
			{cFlag.Application, params.Application},
		}
	case cfgEntry.Decision:
		return [][2]string{
			{cFlag.Context, params.Context},
			{cFlag.Rationale, params.Rationale},
			{cFlag.Consequence, params.Consequence},
		}
	case cfgEntry.Convention:
		return [][2]string{{cFlag.Section, params.Section}}
	default:
		return nil
	}
}

// completeArtifact checks the finished artifact at opts.File against
// the action, then records the decision.
//
// Parameters:
//   - cmd: cobra command for output
//   - loc: the resolved working locations
//   - home: the user home directory, for the path check
//   - p: the proposal being decided
//   - decision: accepted or amended
//   - action: the artifact-backed action applied
//   - opts: the note and the artifact path
//
// Returns:
//   - error: an artifact check failure or a ledger failure
func completeArtifact(
	cmd *cobra.Command, loc dreamPaths.Resolved, home string,
	p engine.Proposal, decision cfgDream.Decision,
	action cfgDream.ProposalAction, opts Options,
) error {
	if checkErr := engine.CheckArtifact(
		loc.Root, home, opts.File, action,
	); checkErr != nil {
		return checkErr
	}
	if recErr := engine.Record(
		loc.Dreams, p, decision, action, opts.Note,
	); recErr != nil {
		return recErr
	}
	writeDream.Disposition(cmd, p.ID, decision, engine.ApplyResult{
		Performed: true, Action: action,
	})
	return nil
}
