//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package dispose

import (
	"github.com/spf13/cobra"

	cfgDream "github.com/ActiveMemory/ctx/internal/config/dream"
	engine "github.com/ActiveMemory/ctx/internal/dream"
	errDream "github.com/ActiveMemory/ctx/internal/err/dream"
	writeDream "github.com/ActiveMemory/ctx/internal/write/dream"
)

// Accept loads the live proposal with id across all dream run
// directories and applies its recommended action. A mechanical action
// is performed and recorded by the engine. A generative action is
// completed from opts: a draft (opts.JSONFile) adds the canonical
// entry, or a finished artifact (opts.File) is checked; the decision
// is recorded only after that succeeds. An id the ledger already
// records is refused.
//
// Parameters:
//   - cmd: cobra command for output
//   - id: the proposal ID
//   - opts: the note and the completion flags
//
// Returns:
//   - error: a resolution, already-decided, not-found, flag-mismatch,
//     completion-required, draft, artifact, guard, mutation, write,
//     or ledger failure
func Accept(cmd *cobra.Command, id string, opts Options) error {
	loc, p, loadErr := load(id)
	if loadErr != nil {
		cmd.SilenceUsage = true
		return loadErr
	}
	if fitErr := fit(p.ID, p.Action, opts); fitErr != nil {
		cmd.SilenceUsage = true
		return fitErr
	}
	res, applyErr := engine.Accept(loc.Root, loc.Dreams, p, opts.Note)
	if applyErr != nil {
		cmd.SilenceUsage = true
		return applyErr
	}
	if finishErr := finish(
		cmd, loc, p, cfgDream.DecisionAccepted, res, opts,
	); finishErr != nil {
		cmd.SilenceUsage = true
		return finishErr
	}
	return nil
}

// Reject loads the live proposal with id across all dream run
// directories and records a rejection (no mutation), then prints the
// disposition. An id the ledger already records is refused.
//
// Parameters:
//   - cmd: cobra command for output
//   - id: the proposal ID
//   - note: optional human note
//
// Returns:
//   - error: a resolution, already-decided, not-found, or ledger
//     failure
func Reject(cmd *cobra.Command, id, note string) error {
	loc, p, loadErr := load(id)
	if loadErr != nil {
		cmd.SilenceUsage = true
		return loadErr
	}
	res, applyErr := engine.Reject(loc.Dreams, p, note)
	if applyErr != nil {
		cmd.SilenceUsage = true
		return applyErr
	}
	writeDream.Disposition(cmd, id, cfgDream.DecisionRejected, res)
	return nil
}

// Amend loads the live proposal with id across all dream run
// directories and applies action in place of its recommendation. A
// mechanical action is performed and recorded by the engine; a
// generative one is completed from opts and recorded only after that
// succeeds, as in Accept. An id the ledger already records is refused.
//
// Parameters:
//   - cmd: cobra command for output
//   - id: the proposal ID
//   - action: the action to apply instead of the recommendation
//   - opts: the note and the completion flags
//
// Returns:
//   - error: a resolution, already-decided, not-found,
//     unknown-action, flag-mismatch, completion-required, draft,
//     artifact, guard, mutation, write, or ledger failure
func Amend(cmd *cobra.Command, id, action string, opts Options) error {
	if action == "" {
		cmd.SilenceUsage = true
		return errDream.UnknownAction(action, id)
	}
	loc, p, loadErr := load(id)
	if loadErr != nil {
		cmd.SilenceUsage = true
		return loadErr
	}
	if fitErr := fit(p.ID, action, opts); fitErr != nil {
		cmd.SilenceUsage = true
		return fitErr
	}
	res, applyErr := engine.Amend(
		loc.Root, loc.Dreams, p, action, opts.Note,
	)
	if applyErr != nil {
		cmd.SilenceUsage = true
		return applyErr
	}
	if finishErr := finish(
		cmd, loc, p, cfgDream.DecisionAmended, res, opts,
	); finishErr != nil {
		cmd.SilenceUsage = true
		return finishErr
	}
	return nil
}
