//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package dream

import (
	"errors"
	"fmt"

	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
)

// CheckIgnore wraps a failure to run git check-ignore (a real exec
// failure, not the normal exit-1 "path is not ignored" answer).
//
// Parameters:
//   - path: the path being checked
//   - cause: the underlying exec error
//
// Returns:
//   - error: "dream: git check-ignore <path>: <cause>"
func CheckIgnore(path string, cause error) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrDreamCheckIgnore), path, cause,
	)
}

// WriteScope returns an error when a write target resolves outside
// the dream's allowed write scope (dreams/, ideas/, or specs/ only
// via an accepted promote).
//
// Parameters:
//   - path: the refused write target
//
// Returns:
//   - error: "ctx-dream guard: write outside dream scope refused: <path>"
func WriteScope(path string) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrDreamWriteScope), path,
	)
}

// Leak returns an error when a write target resolves to a git-tracked
// path, violating the don't-leak invariant.
//
// Parameters:
//   - path: the refused write target
//
// Returns:
//   - error: "ctx-dream guard: write to tracked path refused: <path>"
func Leak(path string) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrDreamLeak), path,
	)
}

// ResolveRoot wraps a failure to resolve the project root.
//
// Parameters:
//   - cause: the underlying error
//
// Returns:
//   - error: "dream: resolve project root: <cause>"
func ResolveRoot(cause error) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrDreamResolveRoot), cause,
	)
}

// ResolveHome wraps a failure to resolve the user home directory that
// session-trace redaction replaces with ~.
//
// Parameters:
//   - cause: the underlying os.UserHomeDir error
//
// Returns:
//   - error: "dream: resolve home directory to redact session traces:
//     <cause> (set HOME, ...)"
func ResolveHome(cause error) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrDreamResolveHome), cause,
	)
}

// RelPath wraps a failure to compute a relative path.
//
// Parameters:
//   - cause: the underlying error
//
// Returns:
//   - error: "dream: compute relative path: <cause>"
func RelPath(cause error) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrDreamRelPath), cause,
	)
}

// ReadState wraps a failure to read the state file.
//
// Parameters:
//   - path: the state file path
//   - cause: the underlying error
//
// Returns:
//   - error: "dream: read state <path>: <cause>"
func ReadState(path string, cause error) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrDreamReadState), path, cause,
	)
}

// WriteState wraps a failure to write the state file.
//
// Parameters:
//   - path: the state file path
//   - cause: the underlying error
//
// Returns:
//   - error: "dream: write state <path>: <cause>"
func WriteState(path string, cause error) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrDreamWriteState), path, cause,
	)
}

// MarshalState wraps a failure to marshal the state slice to JSON.
//
// Parameters:
//   - cause: the underlying error
//
// Returns:
//   - error: "dream: marshal state: <cause>"
func MarshalState(cause error) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrDreamMarshalState), cause,
	)
}

// UnmarshalState wraps a failure to unmarshal the state file JSON.
//
// Parameters:
//   - path: the state file path
//   - cause: the underlying error
//
// Returns:
//   - error: "dream: unmarshal state <path>: <cause>"
func UnmarshalState(path string, cause error) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrDreamUnmarshalState), path, cause,
	)
}

// AppendLedger wraps a failure to append to the ledger file.
//
// Parameters:
//   - path: the ledger file path
//   - cause: the underlying error
//
// Returns:
//   - error: "dream: append ledger <path>: <cause>"
func AppendLedger(path string, cause error) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrDreamAppendLedger), path, cause,
	)
}

// ReadLedger wraps a failure to read the ledger file.
//
// Parameters:
//   - path: the ledger file path
//   - cause: the underlying error
//
// Returns:
//   - error: "dream: read ledger <path>: <cause>"
func ReadLedger(path string, cause error) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrDreamReadLedger), path, cause,
	)
}

// MarshalEntry wraps a failure to marshal a ledger entry to JSON.
//
// Parameters:
//   - cause: the underlying error
//
// Returns:
//   - error: "dream: marshal ledger entry: <cause>"
func MarshalEntry(cause error) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrDreamMarshalEntry), cause,
	)
}

// Mkdir wraps a failure to create a dream notebook directory.
//
// Parameters:
//   - path: the directory path
//   - cause: the underlying error
//
// Returns:
//   - error: "dream: create notebook directory <path>: <cause>"
func Mkdir(path string, cause error) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrDreamMkdir), path, cause,
	)
}

// InvalidProposal returns an error when a proposal carries an unknown
// status, action, or confidence value, lacks a required field, cites
// a target that is not an existing episode digest, or falls below the
// session threshold.
//
// Parameters:
//   - id: the proposal ID
//   - reason: why the proposal was rejected
//
// Returns:
//   - error: "dream: invalid proposal <id>: <reason>"
func InvalidProposal(id, reason string) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrDreamInvalidProposal), id, reason,
	)
}

// BackupFailed wraps a failure to back up a source file before a
// destructive mutation. The mutation must abort when this fires.
//
// Parameters:
//   - path: the source file that could not be backed up
//   - cause: the underlying error
//
// Returns:
//   - error: "dream: backup failed for <path>: <cause>"
func BackupFailed(path string, cause error) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrDreamBackupFailed), path, cause,
	)
}

// ExecutorNotFound returns a fail-loud error when the configured
// executor binary is not on PATH.
//
// Parameters:
//   - name: the executor binary name
//   - cause: the underlying lookup error
//
// Returns:
//   - error: "[dream] FAIL: executor <name> not on PATH: <cause>"
func ExecutorNotFound(name string, cause error) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrDreamExecutorNotFound), name, cause,
	)
}

// ExecutorRun returns a fail-loud error when the executor ran but
// exited non-zero.
//
// Parameters:
//   - name: the executor binary name
//   - cause: the underlying run error
//
// Returns:
//   - error: "[dream] FAIL: executor <name> failed: <cause>"
func ExecutorRun(name string, cause error) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrDreamExecutorRun), name, cause,
	)
}

// ExecutorChangedRepo returns a fail-loud error when the git work tree
// or HEAD changed outside the run directory while the executor ran.
//
// Parameters:
//   - name: the executor binary name
//   - paths: the changed repository paths (HEAD when the commit moved),
//     comma-separated
//
// Returns:
//   - error: "[dream] FAIL: executor <name> changed the repository
//     outside its run directory: <paths>"
func ExecutorChangedRepo(name, paths string) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrDreamExecutorChangedRepo), name, paths,
	)
}

// ExecutorNoProposals returns a fail-loud error when the executor
// exited cleanly without writing the run's proposals file.
//
// Parameters:
//   - name: the executor binary name
//   - file: the proposals file name
//   - cause: the underlying stat error
//
// Returns:
//   - error: "[dream] FAIL: executor <name> exited without writing
//     <file>: <cause>"
func ExecutorNoProposals(name, file string, cause error) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrDreamExecutorNoProposals),
		name, file, cause,
	)
}

// StageSkill wraps a failure to copy the executor's skill instructions
// into the run directory.
//
// Parameters:
//   - path: the staged SKILL.md path
//   - cause: the underlying read or write error
//
// Returns:
//   - error: "[dream] FAIL: cannot stage executor instructions at
//     <path>: <cause>"
func StageSkill(path string, cause error) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrDreamStageSkill), path, cause,
	)
}

// TreeSnapshot wraps a failure to snapshot the git work tree around
// the executor.
//
// Parameters:
//   - cause: the underlying git error
//
// Returns:
//   - error: "[dream] FAIL: cannot snapshot the git work tree: <cause>"
func TreeSnapshot(cause error) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrDreamTreeSnapshot), cause,
	)
}

// GuardRefused wraps a guard refusal reason as an error so a
// disposition applier can abort a refused write.
//
// Parameters:
//   - reason: the registry-sourced refusal reason from a GuardDecision
//
// Returns:
//   - error: the reason verbatim
func GuardRefused(reason string) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrDreamGuardRefused), reason,
	)
}

// LockAcquire wraps a failure to acquire the dream pass lock.
//
// Parameters:
//   - path: the lock file path
//   - cause: the underlying error
//
// Returns:
//   - error: "dream: acquire lock <path>: <cause>"
func LockAcquire(path string, cause error) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrDreamLockAcquire), path, cause,
	)
}

// MoveSource wraps a failure to relocate a source file (archive).
//
// Parameters:
//   - path: the source file path
//   - cause: the underlying error
//
// Returns:
//   - error: "dream: move source <path>: <cause>"
func MoveSource(path string, cause error) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrDreamMoveSource), path, cause,
	)
}

// ArchiveExists returns an error when an archive would replace a file
// already in ideas/done/. Nothing is moved or recorded.
//
// Parameters:
//   - path: the source file path
//   - dst: the ideas/done/ file that already exists
//
// Returns:
//   - error: "dream: archive <path>: <dst> already exists; ..."
func ArchiveExists(path, dst string) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrDreamArchiveExists), path, dst,
	)
}

// ProposalNotFound returns an error when no proposal with the given
// id exists in the scanned run directory.
//
// Parameters:
//   - id: the requested proposal ID
//   - dir: the run directory searched
//
// Returns:
//   - error: "dream: proposal <id> not found in <dir>"
func ProposalNotFound(id, dir string) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrDreamProposalNotFound), id, dir,
	)
}

// PublishRun wraps a failure to move a validated run from
// dreams/staging/ to its published run directory.
//
// Parameters:
//   - path: the published run directory
//   - cause: the underlying error
//
// Returns:
//   - error: "dream: publish run <path>: <cause>"
func PublishRun(path string, cause error) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrDreamPublishRun), path, cause,
	)
}

// AlreadyDecided returns an error when a proposal ID already has a
// ledger entry, so a decided proposal is never dispositioned twice.
//
// Parameters:
//   - id: the requested proposal ID
//
// Returns:
//   - error: "dream: proposal <id> is already decided"
func AlreadyDecided(id string) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrDreamAlreadyDecided), id,
	)
}

// ReadProposals wraps a failure to read a proposals file.
//
// Parameters:
//   - path: the proposals file path
//   - cause: the underlying error
//
// Returns:
//   - error: "dream: read proposals <path>: <cause>"
func ReadProposals(path string, cause error) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrDreamReadProposals), path, cause,
	)
}

// ReadSource wraps a failure to read a source idea file.
//
// Parameters:
//   - path: the source file path
//   - cause: the underlying error
//
// Returns:
//   - error: "dream: read source <path>: <cause>"
func ReadSource(path string, cause error) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrDreamReadSource), path, cause,
	)
}

// ScanIdeas wraps a failure to walk the ideas/ directory.
//
// Parameters:
//   - path: the ideas directory path
//   - cause: the underlying error
//
// Returns:
//   - error: "dream: scan ideas <path>: <cause>"
func ScanIdeas(path string, cause error) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrDreamScanIdeas), path, cause,
	)
}

// UnknownAction returns an error when a disposition names an action
// the applier does not recognize.
//
// Parameters:
//   - action: the unrecognized action
//   - id: the proposal ID
//
// Returns:
//   - error: "dream: unknown action <action> for proposal <id>"
func UnknownAction(action, id string) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrDreamUnknownAction), action, id,
	)
}

// InvalidSource returns an error when --source or dream.source holds an
// unrecognized value.
//
// Parameters:
//   - value: the unrecognized source value
//
// Returns:
//   - error: "dream: invalid dream source <value>: expected all, ideas,
//     or sessions"
func InvalidSource(value string) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrDreamInvalidSource), value,
	)
}

// EpisodeAction returns an error when a mechanical ideas-only action is
// proposed or amended onto an episode target.
//
// Parameters:
//   - id: the proposal ID
//   - action: the disallowed action name
//
// Returns:
//   - error: "dream: invalid proposal <id>: action <action> is not
//     allowed for episode targets"
func EpisodeAction(id, action string) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrDreamEpisodeAction), id, action,
	)
}

// ScanEpisodes wraps a failure to scan or discover session episodes.
//
// Parameters:
//   - dir: the directory or project root scanned
//   - cause: the underlying error
//
// Returns:
//   - error: "dream: scan episodes <dir>: <cause>"
func ScanEpisodes(dir string, cause error) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrDreamScanEpisodes), dir, cause,
	)
}

// WriteEpisode wraps a failure to write an episode digest file.
//
// Parameters:
//   - path: the episode digest file path
//   - cause: the underlying error
//
// Returns:
//   - error: "dream: write episode <path>: <cause>"
func WriteEpisode(path string, cause error) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrDreamWriteEpisode), path, cause,
	)
}

// WriteProposals wraps a failure to encode or write a run's proposals
// file (proposals.json or proposals.invalid.json).
//
// Parameters:
//   - path: the proposals file path
//   - cause: the underlying error
//
// Returns:
//   - error: "dream: write proposals <path>: <cause>"
func WriteProposals(path string, cause error) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrDreamWriteProposals), path, cause,
	)
}

// CompletionRequired returns an error when a generative action is
// accepted or amended without the draft or artifact that completes it.
// Nothing is written or recorded, so the proposal stays pending.
//
// Parameters:
//   - id: the proposal ID
//   - action: the generative action
//
// Returns:
//   - error: "dream: proposal <id>: action <action> completes only
//     with its finished draft or artifact: rerun with --json-file ...
//     or --file ..."
func CompletionRequired(id, action string) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrDreamCompletionRequired), id, action,
	)
}

// DraftAction returns an error when the completion flags do not fit
// the action being applied.
//
// Parameters:
//   - id: the proposal ID
//   - action: the action being applied
//
// Returns:
//   - error: "dream: proposal <id>: flags do not fit action <action>:
//     ..."
func DraftAction(id, action string) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrDreamDraftAction), id, action,
	)
}

// DraftMarker returns an error when a draft or artifact carries an
// untrusted-data envelope marker copied from review output.
//
// Parameters:
//   - marker: the marker found
//
// Returns:
//   - error: "dream: draft contains the untrusted-data marker
//     <marker>: ..."
func DraftMarker(marker string) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrDreamDraftMarker), marker,
	)
}

// DraftUnresolved returns an error when a draft cannot be sanitized
// because the project root or the home directory is unknown.
//
// Returns:
//   - error: "dream: cannot sanitize a draft without the project root
//     and home directory"
func DraftUnresolved() error {
	return errors.New(desc.Text(text.DescKeyErrDreamDraftUnresolved))
}

// DraftHome wraps a failure to resolve the user home directory that a
// draft or artifact check needs before a tracked write.
//
// Parameters:
//   - cause: the underlying os.UserHomeDir error
//
// Returns:
//   - error: "dream: resolve home directory to sanitize the draft:
//     <cause> (...)"
func DraftHome(cause error) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrDreamDraftHome), cause,
	)
}

// DraftThemes returns an error when a draft targets the themes index
// section instead of a regular section.
//
// Parameters:
//   - section: the section the draft named
//
// Returns:
//   - error: "dream: draft section <section> is the themes index: ..."
func DraftThemes(section string) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrDreamDraftThemes), section,
	)
}

// ArtifactScope returns an error when a finished artifact does not fit
// the generative action it should complete.
//
// Parameters:
//   - path: the artifact path as given
//   - action: the generative action
//
// Returns:
//   - error: "dream: <path> does not fit action <action>: ..."
func ArtifactScope(path, action string) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrDreamArtifactScope), path, action,
	)
}

// ArtifactUnsanitized returns an error when a tracked artifact still
// holds text that draft sanitization would change.
//
// Parameters:
//   - path: the artifact path as given
//
// Returns:
//   - error: "dream: <path> is not ready for a tracked write: ..."
func ArtifactUnsanitized(path string) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrDreamArtifactUnsanitized), path,
	)
}

// LedgerAfterWrite wraps a ledger failure that follows a successful
// canonical write, naming the way to close the proposal without
// writing the entry twice.
//
// Parameters:
//   - file: the context file that was written
//   - id: the proposal ID
//   - cause: the underlying ledger error
//
// Returns:
//   - error: "dream: wrote <file> but could not record proposal <id>
//     in the ledger: <cause>; ..."
func LedgerAfterWrite(file, id string, cause error) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrDreamLedgerAfterWrite),
		file, id, cause, id,
	)
}
