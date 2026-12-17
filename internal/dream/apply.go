//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package dream

import (
	"path/filepath"
	"strings"
	"time"

	cfgDir "github.com/ActiveMemory/ctx/internal/config/dir"
	cfgDream "github.com/ActiveMemory/ctx/internal/config/dream"
	cfgFs "github.com/ActiveMemory/ctx/internal/config/fs"
	cfgSkill "github.com/ActiveMemory/ctx/internal/config/skill"
	cfgToken "github.com/ActiveMemory/ctx/internal/config/token"
	errDream "github.com/ActiveMemory/ctx/internal/err/dream"
	ctxIo "github.com/ActiveMemory/ctx/internal/io"
)

// Reject records a rejection in the ledger with no mutation. The
// rejected proposal is not re-surfaced unless its source changes.
//
// Parameters:
//   - dreamsDir: absolute path to the dreams/ notebook directory
//   - p: the proposal being rejected
//   - note: optional human note
//
// Returns:
//   - ApplyResult: Performed=true, Action=the proposal's action
//   - error: non-nil on a ledger append failure
func Reject(
	dreamsDir string, p Proposal, note string,
) (ApplyResult, error) {
	if recErr := Record(
		dreamsDir, p, cfgDream.DecisionRejected, p.Action, note,
	); recErr != nil {
		return ApplyResult{}, recErr
	}
	return ApplyResult{Performed: true, Action: p.Action}, nil
}

// Record appends one decision on p to the ledger. Reject and the
// mechanical Accept and Amend paths call it directly; a generative
// action is recorded by its caller only after the canonical entry is
// written or the finished artifact passes CheckArtifact, so a failed
// completion leaves the proposal pending.
//
// Parameters:
//   - dreamsDir: absolute path to the dreams/ notebook directory
//   - p: the proposal being decided
//   - decision: the review outcome to record
//   - action: the action applied (the amended one, when amended)
//   - note: optional human note
//
// Returns:
//   - error: non-nil on a ledger append failure
func Record(
	dreamsDir string, p Proposal,
	decision cfgDream.Decision, action cfgDream.ProposalAction,
	note string,
) error {
	return AppendLedger(dreamsDir, LedgerEntry{
		ProposalID: p.ID,
		Decision:   decision,
		Action:     action,
		At:         time.Now().UTC(),
		Note:       note,
		PatternKey: ledgerPatternKey(p),
	})
}

// Accept applies the proposal's own action. Mechanical actions
// (archive, mark-blog, keep) are performed here and recorded as
// accepted. A generative action (promote, merge, promote-*) writes
// and records nothing: the result reports Generative, and the caller
// completes it from a confirmed draft or a finished artifact, then
// calls Record.
//
// Parameters:
//   - projectRoot: absolute path to the project root
//   - dreamsDir: absolute path to the dreams/ notebook directory
//   - p: the proposal being accepted
//   - note: optional human note
//
// Returns:
//   - ApplyResult: how the action was dispatched
//   - error: a guard refusal, mutation failure, or ledger failure
func Accept(
	projectRoot, dreamsDir string, p Proposal, note string,
) (ApplyResult, error) {
	return dispatch(
		projectRoot, dreamsDir, p, p.Action,
		cfgDream.DecisionAccepted, note,
	)
}

// Amend applies action in place of the proposal's recommended action.
// A mechanical action is performed and recorded as amended; a
// generative action writes and records nothing and reports Generative,
// as in Accept.
//
// Parameters:
//   - projectRoot: absolute path to the project root
//   - dreamsDir: absolute path to the dreams/ notebook directory
//   - p: the proposal being amended
//   - action: the action to apply instead of p.Action
//   - note: optional human note
//
// Returns:
//   - ApplyResult: how the action was dispatched
//   - error: an unknown action, guard refusal, mutation failure, or
//     ledger failure
func Amend(
	projectRoot, dreamsDir string,
	p Proposal, action cfgDream.ProposalAction, note string,
) (ApplyResult, error) {
	if !actionKnown(action) {
		return ApplyResult{}, errDream.UnknownAction(action, p.ID)
	}
	return dispatch(
		projectRoot, dreamsDir, p, action,
		cfgDream.DecisionAmended, note,
	)
}

// CheckArtifact verifies the finished artifact that completes a
// generative promote, promote-skill, or merge before the decision is
// recorded. The path must fit the action: promote takes a file under
// specs/, promote-skill a SKILL.md inside the project, and merge a
// gitignored file under ideas/ or dreams/ (both dream guards). The
// file must exist, and a promote or promote-skill artifact, which git
// tracks, must already be clean: SanitizeDraft must accept its trimmed
// content and leave it unchanged.
//
// Parameters:
//   - projectRoot: absolute path to the project root
//   - homeDir: absolute user home directory, for the path check
//   - path: the artifact path (absolute or relative to projectRoot)
//   - action: the generative action the artifact completes
//
// Returns:
//   - error: ArtifactScope when the path does not fit the action, a
//     guard refusal, ReadSource for an unreadable file, a SanitizeDraft
//     error, or ArtifactUnsanitized; nil when the artifact is ready
func CheckArtifact(
	projectRoot, homeDir, path string, action cfgDream.ProposalAction,
) error {
	rel, relErr := relUnderRoot(projectRoot, path)
	if relErr != nil {
		return relErr
	}
	switch action {
	case cfgDream.ActionPromote:
		if !underDir(rel, cfgDir.Specs) {
			return errDream.ArtifactScope(path, action)
		}
	case cfgDream.ActionPromoteSkill:
		if underDir(rel, cfgToken.ParentDir) ||
			filepath.Base(rel) != cfgSkill.SkillManifest {
			return errDream.ArtifactScope(path, action)
		}
	case cfgDream.ActionMerge:
		if guardErr := guard(projectRoot, path, action); guardErr != nil {
			return guardErr
		}
	default:
		return errDream.ArtifactScope(path, action)
	}
	data, readErr := ctxIo.SafeReadUserFile(
		targetPath(projectRoot, path),
	)
	if readErr != nil {
		return errDream.ReadSource(path, readErr)
	}
	if action == cfgDream.ActionMerge {
		return nil
	}
	content := strings.TrimSpace(string(data))
	clean, cleanErr := SanitizeDraft(content, projectRoot, homeDir)
	if cleanErr != nil {
		return cleanErr
	}
	if clean != content {
		return errDream.ArtifactUnsanitized(path)
	}
	return nil
}

// Backup snapshots an existing source .md into the dreams/ notebook
// before a destructive mutation. The backup target is itself guarded.
// Backup-before-mutate: a destructive op (merge/overwrite, completed by
// the agent from the full source) must call this and abort the mutation
// when it fails.
//
// Parameters:
//   - projectRoot: absolute path to the project root
//   - dreamsDir: absolute path to the dreams/ notebook directory
//   - source: relative or absolute path to the source .md
//
// Returns:
//   - error: BackupFailed wrapping a guard refusal or copy failure
func Backup(projectRoot, dreamsDir, source string) error {
	abs := source
	if !filepath.IsAbs(abs) {
		abs = filepath.Join(projectRoot, source)
	}
	dst := filepath.Join(
		dreamsDir, filepath.Base(source)+cfgDream.BackupSuffix,
	)
	if guardErr := guard(
		projectRoot, dst, cfgDream.ActionMerge,
	); guardErr != nil {
		return errDream.BackupFailed(source, guardErr)
	}
	data, readErr := ctxIo.SafeReadUserFile(abs)
	if readErr != nil {
		return errDream.BackupFailed(source, readErr)
	}
	if writeErr := ctxIo.SafeWriteFileAtomic(
		dst, data, cfgFs.PermSecret,
	); writeErr != nil {
		return errDream.BackupFailed(source, writeErr)
	}
	return nil
}
