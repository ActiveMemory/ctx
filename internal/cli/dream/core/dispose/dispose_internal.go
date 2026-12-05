//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package dispose

import (
	dreamPaths "github.com/ActiveMemory/ctx/internal/cli/dream/core/paths"
	engine "github.com/ActiveMemory/ctx/internal/dream"
)

// load resolves the dream working locations and finds the proposal
// with id across all run directories, preferring the newest run when
// an id appears more than once.
//
// Parameters:
//   - id: the proposal ID to locate
//
// Returns:
//   - dreamPaths.Resolved: the resolved working locations
//   - engine.Proposal: the matching proposal
//   - error: a resolution failure, read failure, or proposal-not-found
func load(id string) (dreamPaths.Resolved, engine.Proposal, error) {
	loc, locErr := dreamPaths.Resolve()
	if locErr != nil {
		return dreamPaths.Resolved{}, engine.Proposal{}, locErr
	}
	p, findErr := engine.FindProposalAcrossRuns(loc.Dreams, id)
	if findErr != nil {
		return loc, engine.Proposal{}, findErr
	}
	return loc, p, nil
}
