//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package dream

import (
	"os"
	"path/filepath"

	cfgDir "github.com/ActiveMemory/ctx/internal/config/dir"
	cfgDream "github.com/ActiveMemory/ctx/internal/config/dream"
	cfgFs "github.com/ActiveMemory/ctx/internal/config/fs"
	cfgToken "github.com/ActiveMemory/ctx/internal/config/token"
	errDream "github.com/ActiveMemory/ctx/internal/err/dream"
	errFs "github.com/ActiveMemory/ctx/internal/err/fs"
	ctxIo "github.com/ActiveMemory/ctx/internal/io"
)

// dispatch performs a mechanical action and records the decision, or
// reports a generative one without recording it. Mechanical actions
// mutate here, then append the ledger, and report Performed; a
// generative action writes and records nothing and reports Generative
// for the caller to complete and record. Every mutation passes both
// guards before any ledger entry is written.
//
// Parameters:
//   - projectRoot: absolute path to the project root
//   - dreamsDir: absolute path to the dreams/ notebook directory
//   - p: the proposal being dispositioned
//   - action: the action to apply (proposal's own, or an amendment)
//   - decision: the recorded review outcome
//   - note: optional human note
//
// Returns:
//   - ApplyResult: how the action was dispatched
//   - error: an unknown action, an episode-action refusal, a guard
//     refusal, a mutation failure, or a ledger failure
func dispatch(
	projectRoot, dreamsDir string,
	p Proposal,
	action cfgDream.ProposalAction,
	decision cfgDream.Decision,
	note string,
) (ApplyResult, error) {
	generative, mutateErr := mutate(projectRoot, dreamsDir, p, action)
	if mutateErr != nil {
		return ApplyResult{}, mutateErr
	}
	if generative {
		return ApplyResult{Generative: true, Action: action}, nil
	}
	if recErr := Record(
		dreamsDir, p, decision, action, note,
	); recErr != nil {
		return ApplyResult{}, recErr
	}
	return ApplyResult{Performed: true, Action: action}, nil
}

// mutate carries out the file-system effect of an action. It refuses
// mechanical ideas-only actions on episode targets, returns
// generative=true for promote/merge/promote-* without touching disk
// (the caller completes them from a draft or an artifact), and
// performs archive/mark-blog/keep mechanically.
//
// Parameters:
//   - projectRoot: absolute path to the project root
//   - dreamsDir: absolute path to the dreams/ notebook directory
//   - p: the proposal being dispositioned
//   - action: the action to apply
//
// Returns:
//   - bool: true when the action is generative (nothing was written)
//   - error: an unknown action, episode-action refusal, guard refusal,
//     or mutation failure
func mutate(
	projectRoot, dreamsDir string,
	p Proposal, action cfgDream.ProposalAction,
) (bool, error) {
	if targetsEpisodeUnderRoot(projectRoot, p.Targets) &&
		episodeDisallowedAction(action) {
		return false, errDream.EpisodeAction(p.ID, action)
	}
	if generativeAction(action) {
		return true, nil
	}
	switch action {
	case cfgDream.ActionArchive:
		return false, archive(projectRoot, p)
	case cfgDream.ActionMarkBlog:
		return false, markBlog(projectRoot, p)
	case cfgDream.ActionKeep:
		return false, nil
	default:
		return false, errDream.UnknownAction(action, p.ID)
	}
}

// guard runs both structural guards (write-scope then don't-leak) for
// a write target under the given action, returning an error built from
// the first refusal's registry-sourced reason. Every dream file
// mutation flows through here before touching disk.
//
// Parameters:
//   - projectRoot: absolute path to the project root
//   - target: the write target (absolute or relative to projectRoot)
//   - action: the disposition driving the write
//
// Returns:
//   - error: a GuardRefused error on refusal; a real exec/resolve
//     error; or nil when both guards allow the write
func guard(
	projectRoot, target string, action cfgDream.ProposalAction,
) error {
	scope, scopeErr := WriteScope(projectRoot, target, action)
	if scopeErr != nil {
		return scopeErr
	}
	if !scope.Allowed {
		return errDream.GuardRefused(scope.Reason)
	}
	leak, leakErr := Leak(projectRoot, target, action)
	if leakErr != nil {
		return leakErr
	}
	if !leak.Allowed {
		return errDream.GuardRefused(leak.Reason)
	}
	return nil
}

// archive moves the first target idea file into ideas/done/, a
// reversible relocation that needs no backup. The source and the
// destination are both guarded before the move, so a target outside
// ideas/ and dreams/, or one that git tracks, stays where it is.
// Existing destinations (including dangling symlinks) are refused via
// os.Lstat, and missing sources or directories are refused before
// creating ideas/done/. File symlinks remain archivable as links.
//
// Parameters:
//   - projectRoot: absolute path to the project root
//   - p: the proposal whose first target is archived
//
// Returns:
//   - error: a guard refusal, a missing or directory source, an
//     existing destination, or a move failure
func archive(projectRoot string, p Proposal) error {
	src, srcErr := firstTarget(p)
	if srcErr != nil {
		return srcErr
	}
	absSrc := targetPath(projectRoot, src)
	doneDir := filepath.Join(projectRoot, cfgDir.Ideas, cfgDir.Done)
	dst := filepath.Join(doneDir, filepath.Base(src))
	for _, path := range []string{absSrc, dst} {
		if guardErr := guard(
			projectRoot, path, cfgDream.ActionArchive,
		); guardErr != nil {
			return guardErr
		}
	}
	if _, statErr := os.Lstat(dst); statErr == nil {
		return errDream.ArchiveExists(src, dst)
	}
	fi, statErr := os.Lstat(absSrc)
	if statErr != nil {
		return errDream.MoveSource(src, statErr)
	}
	if fi.IsDir() {
		return errFs.NotRegularFile(absSrc)
	}
	if mkErr := ctxIo.SafeMkdirAll(
		doneDir, cfgFs.PermRestrictedDir,
	); mkErr != nil {
		return errDream.MoveSource(src, mkErr)
	}
	if mvErr := ctxIo.SafeRename(absSrc, dst); mvErr != nil {
		return errDream.MoveSource(src, mvErr)
	}
	return nil
}

// markBlog tags the first target idea file as blog material in place
// by appending a marker line. The in-place write passes both guards,
// and missing targets, symlinks, and directories are refused via
// os.Lstat before appending.
//
// Parameters:
//   - projectRoot: absolute path to the project root
//   - p: the proposal whose first target is tagged
//
// Returns:
//   - error: a guard refusal, a missing or non-regular target, or a
//     write failure
func markBlog(projectRoot string, p Proposal) error {
	src, srcErr := firstTarget(p)
	if srcErr != nil {
		return srcErr
	}
	absSrc := targetPath(projectRoot, src)
	if guardErr := guard(
		projectRoot, absSrc, cfgDream.ActionMarkBlog,
	); guardErr != nil {
		return guardErr
	}
	fi, statErr := os.Lstat(absSrc)
	if statErr != nil {
		return errDream.ReadSource(src, statErr)
	}
	if !fi.Mode().IsRegular() {
		return errFs.NotRegularFile(absSrc)
	}
	marker := cfgDream.BlogMarker + cfgToken.NewlineLF
	if appendErr := ctxIo.AppendBytes(
		absSrc, []byte(marker), cfgFs.PermSecret,
	); appendErr != nil {
		return errDream.MoveSource(src, appendErr)
	}
	return nil
}

// targetPath resolves a proposal target against the project root; an
// absolute target is returned as is.
//
// Parameters:
//   - projectRoot: absolute path to the project root
//   - target: a proposal target (relative to the root, or absolute)
//
// Returns:
//   - string: the absolute filesystem path of target
func targetPath(projectRoot, target string) string {
	if filepath.IsAbs(target) {
		return target
	}
	return filepath.Join(projectRoot, target)
}

// firstTarget returns the proposal's first target path, or an error
// when the proposal carries no target.
//
// Parameters:
//   - p: the proposal
//
// Returns:
//   - string: the first target path
//   - error: ProposalNotFound when Targets is empty
func firstTarget(p Proposal) (string, error) {
	if len(p.Targets) == 0 {
		return "", errDream.ProposalNotFound(p.ID, cfgDir.Ideas)
	}
	return p.Targets[0], nil
}

// ledgerPatternKey returns the pattern_key a ledger entry records for
// p: the proposal's own key for a dreams/episodes/ proposal, empty
// for an ideas proposal.
//
// Parameters:
//   - p: the proposal being dispositioned
//
// Returns:
//   - string: the pattern_key to record, or empty
func ledgerPatternKey(p Proposal) string {
	if !targetsEpisode(p.Targets) {
		return ""
	}
	return p.PatternKey
}
