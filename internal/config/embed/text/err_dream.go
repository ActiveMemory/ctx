//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package text

// DescKeys for dream engine errors.
const (
	// DescKeyErrDreamCheckIgnore is the text key for err dream
	// check-ignore exec failure messages.
	DescKeyErrDreamCheckIgnore = "err.dream.check-ignore"
	// DescKeyErrDreamWriteScope is the text key for err dream
	// write-scope guard refusal messages.
	DescKeyErrDreamWriteScope = "err.dream.write-scope"
	// DescKeyErrDreamLeak is the text key for err dream don't-leak
	// guard refusal (tracked path) messages.
	DescKeyErrDreamLeak = "err.dream.leak"
	// DescKeyErrDreamResolveRoot is the text key for err dream
	// project-root resolution failure messages.
	DescKeyErrDreamResolveRoot = "err.dream.resolve-root"
	// DescKeyErrDreamResolveHome is the text key for err dream
	// home-directory resolution failure messages raised before
	// session-trace redaction.
	DescKeyErrDreamResolveHome = "err.dream.resolve-home"
	// DescKeyErrDreamRelPath is the text key for err dream relative
	// path computation failure messages.
	DescKeyErrDreamRelPath = "err.dream.rel-path"
	// DescKeyErrDreamReadState is the text key for err dream state
	// file read failure messages.
	DescKeyErrDreamReadState = "err.dream.read-state"
	// DescKeyErrDreamWriteState is the text key for err dream state
	// file write failure messages.
	DescKeyErrDreamWriteState = "err.dream.write-state"
	// DescKeyErrDreamMarshalState is the text key for err dream state
	// JSON marshal failure messages.
	DescKeyErrDreamMarshalState = "err.dream.marshal-state"
	// DescKeyErrDreamUnmarshalState is the text key for err dream
	// state JSON unmarshal failure messages.
	DescKeyErrDreamUnmarshalState = "err.dream.unmarshal-state"
	// DescKeyErrDreamAppendLedger is the text key for err dream
	// ledger append failure messages.
	DescKeyErrDreamAppendLedger = "err.dream.append-ledger"
	// DescKeyErrDreamReadLedger is the text key for err dream ledger
	// read failure messages.
	DescKeyErrDreamReadLedger = "err.dream.read-ledger"
	// DescKeyErrDreamMarshalEntry is the text key for err dream
	// ledger entry JSON marshal failure messages.
	DescKeyErrDreamMarshalEntry = "err.dream.marshal-entry"
	// DescKeyErrDreamMkdir is the text key for err dream notebook
	// directory creation failure messages.
	DescKeyErrDreamMkdir = "err.dream.mkdir"
	// DescKeyErrDreamInvalidProposal is the text key for err dream
	// invalid-proposal validation messages.
	DescKeyErrDreamInvalidProposal = "err.dream.invalid-proposal"
	// DescKeyErrDreamInvalidSource is the text key for err dream
	// invalid-source flag or config validation messages.
	DescKeyErrDreamInvalidSource = "err.dream.invalid-source"
	// DescKeyErrDreamBackupFailed is the text key for err dream
	// backup-before-mutate failure messages.
	DescKeyErrDreamBackupFailed = "err.dream.backup-failed"
	// DescKeyErrDreamEpisodeAction is the text key for err dream
	// disallowed episode-target action messages.
	DescKeyErrDreamEpisodeAction = "err.dream.episode-action"
	// DescKeyErrDreamExecutorNotFound is the text key for err dream
	// executor-not-on-PATH fail-loud messages.
	DescKeyErrDreamExecutorNotFound = "err.dream.executor-not-found"
	// DescKeyErrDreamExecutorRun is the text key for err dream
	// executor-run-failure fail-loud messages.
	DescKeyErrDreamExecutorRun = "err.dream.executor-run"
	// DescKeyErrDreamExecutorChangedRepo is the text key for err dream
	// executor-changed-the-repository fail-loud messages.
	DescKeyErrDreamExecutorChangedRepo = "err.dream.executor-changed-repo"
	// DescKeyErrDreamExecutorNoProposals is the text key for err dream
	// executor-wrote-no-proposals fail-loud messages.
	DescKeyErrDreamExecutorNoProposals = "err.dream.executor-no-proposals"
	// DescKeyErrDreamStageSkill is the text key for err dream
	// executor-instructions staging failure messages.
	DescKeyErrDreamStageSkill = "err.dream.stage-skill"
	// DescKeyErrDreamTreeSnapshot is the text key for err dream git
	// work tree snapshot failure messages.
	DescKeyErrDreamTreeSnapshot = "err.dream.tree-snapshot"
	// DescKeyErrDreamGuardRefused is the text key for err dream
	// guard-refusal messages (the registry-sourced reason verbatim).
	DescKeyErrDreamGuardRefused = "err.dream.guard-refused"
	// DescKeyErrDreamLockAcquire is the text key for err dream lock
	// acquisition failure messages.
	DescKeyErrDreamLockAcquire = "err.dream.lock-acquire"
	// DescKeyErrDreamMoveSource is the text key for err dream
	// source-relocation failure messages.
	DescKeyErrDreamMoveSource = "err.dream.move-source"
	// DescKeyErrDreamArchiveExists is the text key for err dream
	// archive onto an existing ideas/done/ file messages.
	DescKeyErrDreamArchiveExists = "err.dream.archive-exists"
	// DescKeyErrDreamProposalNotFound is the text key for err dream
	// proposal-not-found messages.
	DescKeyErrDreamProposalNotFound = "err.dream.proposal-not-found"
	// DescKeyErrDreamPublishRun is the text key for err dream
	// run-publication failure messages.
	DescKeyErrDreamPublishRun = "err.dream.publish-run"
	// DescKeyErrDreamAlreadyDecided is the text key for err dream
	// already-decided proposal messages.
	DescKeyErrDreamAlreadyDecided = "err.dream.already-decided"
	// DescKeyErrDreamReadProposals is the text key for err dream
	// proposals read failure messages.
	DescKeyErrDreamReadProposals = "err.dream.read-proposals"
	// DescKeyErrDreamReadSource is the text key for err dream source
	// read failure messages.
	DescKeyErrDreamReadSource = "err.dream.read-source"
	// DescKeyErrDreamScanEpisodes is the text key for err dream
	// episodes-scan failure messages.
	DescKeyErrDreamScanEpisodes = "err.dream.scan-episodes"
	// DescKeyErrDreamScanIdeas is the text key for err dream
	// ideas-scan failure messages.
	DescKeyErrDreamScanIdeas = "err.dream.scan-ideas"
	// DescKeyErrDreamUnknownAction is the text key for err dream
	// unknown-action messages.
	DescKeyErrDreamUnknownAction = "err.dream.unknown-action"
	// DescKeyErrDreamWriteEpisode is the text key for err dream
	// episode digest write failure messages.
	DescKeyErrDreamWriteEpisode = "err.dream.write-episode"
	// DescKeyErrDreamWriteProposals is the text key for err dream
	// proposals file write failure messages.
	DescKeyErrDreamWriteProposals = "err.dream.write-proposals"
	// DescKeyErrDreamCompletionRequired is the text key for err dream
	// generative accept without a draft or artifact messages.
	DescKeyErrDreamCompletionRequired = "err.dream.completion-required"
	// DescKeyErrDreamDraftAction is the text key for err dream
	// completion flags that do not fit the action messages.
	DescKeyErrDreamDraftAction = "err.dream.draft-action"
	// DescKeyErrDreamDraftMarker is the text key for err dream draft
	// untrusted-marker refusal messages.
	DescKeyErrDreamDraftMarker = "err.dream.draft-marker"
	// DescKeyErrDreamDraftUnresolved is the text key for err dream
	// draft sanitization without root or home messages.
	DescKeyErrDreamDraftUnresolved = "err.dream.draft-unresolved"
	// DescKeyErrDreamDraftHome is the text key for err dream draft
	// home-directory resolution failure messages.
	DescKeyErrDreamDraftHome = "err.dream.draft-home"
	// DescKeyErrDreamDraftThemes is the text key for err dream draft
	// themes-section refusal messages.
	DescKeyErrDreamDraftThemes = "err.dream.draft-themes"
	// DescKeyErrDreamArtifactScope is the text key for err dream
	// artifact path that does not fit the action messages.
	DescKeyErrDreamArtifactScope = "err.dream.artifact-scope"
	// DescKeyErrDreamArtifactUnsanitized is the text key for err
	// dream artifact not ready for a tracked write messages.
	DescKeyErrDreamArtifactUnsanitized = "err.dream.artifact-unsanitized"
	// DescKeyErrDreamLedgerAfterWrite is the text key for err dream
	// ledger failure after a canonical write messages.
	DescKeyErrDreamLedgerAfterWrite = "err.dream.ledger-after-write"
)
