//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package text

// DescKeys for journal source display.
const (
	// DescKeyJournalSourceMetaSummary is the text key for journal source meta
	// summary messages.
	DescKeyJournalSourceMetaSummary = "journal.source.meta-summary"
	// DescKeyJournalSourceTokenSummary is the text key for journal source token
	// summary messages.
	DescKeyJournalSourceTokenSummary = "journal.source.token-summary"
	// DescKeyJournalSourceToolCountLine is the text key for journal source tool
	// count line messages.
	DescKeyJournalSourceToolCountLine = "journal.source.tool-count-line"
)

// DescKeys for journal source display write output.
const (
	// DescKeyWriteJournalSourceAborted is the text key for write journal source
	// aborted messages.
	DescKeyWriteJournalSourceAborted = "write.journal-source-aborted"
	// DescKeyWriteJournalSourceAmbiguousHint is the text key for write journal
	// source ambiguous hint messages.
	DescKeyWriteJournalSourceAmbiguousHint = "write.journal-source-ambiguous-hint"
	// DescKeyWriteJournalSourceAmbiguousLine is the text key for write journal
	// source ambiguous line messages.
	DescKeyWriteJournalSourceAmbiguousLine = "write.journal-source-ambiguous-line"
	// DescKeyWriteJournalSourceAmbiguousMatch is the text key for write journal
	// source ambiguous match messages.
	DescKeyWriteJournalSourceAmbiguousMatch = "write.journal-source-ambiguous-match"
	// DescKeyWriteJournalSourceAmbiguousMatchStderr is the text key for write
	// journal source ambiguous match stderr messages.
	DescKeyWriteJournalSourceAmbiguousMatchStderr = "write.journal-source-ambiguous-match-stderr"
	// DescKeyWriteJournalSourceCodeBlock is the text key for write journal source
	// code block messages.
	DescKeyWriteJournalSourceCodeBlock = "write.journal-source-code-block"
	// DescKeyWriteJournalSourceConversationTurn is the text key for write journal
	// source conversation turn messages.
	DescKeyWriteJournalSourceConversationTurn = "write.journal-source-conversation-turn"
	// DescKeyWriteJournalSourceImportedNew is the text key for write journal
	// source imported new messages.
	DescKeyWriteJournalSourceImportedNew = "write.journal-source-imported-new"
	// DescKeyWriteJournalSourceImportedOK is the text key for write journal
	// source imported ok messages.
	DescKeyWriteJournalSourceImportedOK = "write.journal-source-imported-ok"
	// DescKeyWriteJournalSourceImportedOKSuffix is the text key for write journal
	// source imported ok suffix messages.
	DescKeyWriteJournalSourceImportedOKSuffix = "write.journal-source-imported-ok-suffix"
	// DescKeyWriteJournalSourceFooterLimit is the text key for write journal
	// source footer limit messages.
	DescKeyWriteJournalSourceFooterLimit = "write.journal-source-footer-limit"
	// DescKeyWriteJournalSourceListHeader is the text key for write journal
	// source list header messages.
	DescKeyWriteJournalSourceListHeader = "write.journal-source-list-header"
	// DescKeyWriteJournalSourceListHeaderFiltered is the text key for write
	// journal source list header filtered messages.
	DescKeyWriteJournalSourceListHeaderFiltered = "write.journal-source-list-header-filtered"
	// DescKeyWriteJournalSourceMoreTurns is the text key for write journal source
	// more turns messages.
	DescKeyWriteJournalSourceMoreTurns = "write.journal-source-more-turns"
	// DescKeyWriteJournalSourceNoFiltersMatch is the text key for write journal
	// source no filters match messages.
	DescKeyWriteJournalSourceNoFiltersMatch = "write.journal-source-no-filters-match"
	// DescKeyWriteJournalSourceNoSessions is the text key for write journal
	// source no sessions messages.
	DescKeyWriteJournalSourceNoSessions = "write.journal-source-no-sessions"
	// DescKeyWriteJournalSourceNoSessionsHintAll is the text key for write
	// journal source no sessions hint all messages.
	DescKeyWriteJournalSourceNoSessionsHintAll = "write.journal-source-no-sessions-hint-all"
	// DescKeyWriteJournalSourceNoSessionsProject is the text key for write
	// journal source no sessions project messages.
	DescKeyWriteJournalSourceNoSessionsProject = "write.journal-source-no-sessions-project"
	// DescKeyWriteJournalSourceNoSessionsProjectHint is the text key for write
	// journal source no sessions project hint messages.
	DescKeyWriteJournalSourceNoSessionsProjectHint = "write.journal-source-no-sessions-project-hint"
	// DescKeyWriteJournalSourceNumberedItem is the text key for write journal
	// source numbered item messages.
	DescKeyWriteJournalSourceNumberedItem = "write.journal-source-numbered-item"
	// DescKeyWriteJournalSourceRenamed is the text key for write journal source
	// renamed messages.
	DescKeyWriteJournalSourceRenamed = "write.journal-source-renamed"
	// DescKeyWriteJournalSourceSkip is the text key for write journal source skip
	// messages.
	DescKeyWriteJournalSourceSkip = "write.journal-source-skip"
	// DescKeyWriteJournalSourceSkipped is the text key for write journal source
	// skipped messages.
	DescKeyWriteJournalSourceSkipped = "write.journal-source-skipped"
	// DescKeyWriteJournalSourceStorageHint is the text key for write journal
	// source storage hint messages.
	DescKeyWriteJournalSourceStorageHint = "write.journal-source-storage-hint"
	// DescKeyWriteJournalSourceUpdated is the text key for write journal source
	// updated messages.
	DescKeyWriteJournalSourceUpdated = "write.journal-source-updated"
	// DescKeyWriteJournalSourceDetailString is the text key for write journal
	// source detail string messages.
	DescKeyWriteJournalSourceDetailString = "write.journal-source-detail-string"
	// DescKeyWriteJournalSourceDetailInt is the text key for write journal source
	// detail int messages.
	DescKeyWriteJournalSourceDetailInt = "write.journal-source-detail-int"
	// DescKeyWriteJournalSourceSectionHeading is the text key for write journal
	// source section heading messages.
	DescKeyWriteJournalSourceSectionHeading = "write.journal-source-section-heading"
	// DescKeyWriteJournalSourceTurnRangeHeader is the text key for bounded
	// turn range banners with a next-slice continuation command.
	DescKeyWriteJournalSourceTurnRangeHeader = "write.journal-source-turn-range-header"
	// DescKeyWriteJournalSourceTurnRangeEnd is the text key for bounded
	// turn range banners at the end of a session.
	DescKeyWriteJournalSourceTurnRangeEnd = "write.journal-source-turn-range-end"
	// DescKeyWriteJournalSourceTurnRangePastEnd is the text key for an
	// out-of-bounds turn range start notice.
	DescKeyWriteJournalSourceTurnRangePastEnd = "write.journal-source-turn-range-past-end"
	// DescKeyWriteJournalSourceTruncatedChars is the text key for the
	// character-budget truncation marker.
	DescKeyWriteJournalSourceTruncatedChars = "write.journal-source-truncated-chars"
	// DescKeyWriteJournalSourceGrepHeader is the text key for the grep
	// match summary header.
	DescKeyWriteJournalSourceGrepHeader = "write.journal-source-grep-header"
	// DescKeyWriteJournalSourceGrepLine is the text key for a single grep
	// match line.
	DescKeyWriteJournalSourceGrepLine = "write.journal-source-grep-line"
	// DescKeyWriteJournalSourceGrepTruncated is the text key for the notice
	// that closes a --grep listing cut at the --max-chars budget.
	DescKeyWriteJournalSourceGrepTruncated = "write.journal-source-grep-truncated"
	// DescKeyWriteJournalSourceGrepHint is the text key for the grep
	// follow-up --turns hint.
	DescKeyWriteJournalSourceGrepHint = "write.journal-source-grep-hint"
	// DescKeyWriteJournalSourceGrepEmpty is the text key for a grep query
	// that matched zero turns.
	DescKeyWriteJournalSourceGrepEmpty = "write.journal-source-grep-empty"
)
