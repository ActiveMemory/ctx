//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package text

// DescKeys for import operations.
const (
	// DescKeyImportCountConvention is the text key for import count convention
	// messages.
	DescKeyImportCountConvention = "import.count-convention"
	// DescKeyImportCountDecision is the text key for import count decision
	// messages.
	DescKeyImportCountDecision = "import.count-decision"
	// DescKeyImportCountLearning is the text key for import count learning
	// messages.
	DescKeyImportCountLearning = "import.count-learning"
	// DescKeyImportCountTask is the text key for import count task messages.
	DescKeyImportCountTask = "import.count-task"
)

// DescKeys for memory import write output.
const (
	// DescKeyWriteImportAdded is the text key for write import added messages.
	DescKeyWriteImportAdded = "write.import-added"
	// DescKeyWriteImportBreakdown is the text key for write import breakdown
	// messages.
	DescKeyWriteImportBreakdown = "write.import-breakdown"
	// DescKeyWriteImportClassified is the text key for write import classified
	// messages.
	DescKeyWriteImportClassified = "write.import-classified"
	// DescKeyWriteImportClassifiedSkip is the text key for write import
	// classified skip messages.
	DescKeyWriteImportClassifiedSkip = "write.import-classified-skip"
	// DescKeyWriteImportDuplicates is the text key for write import duplicates
	// messages.
	DescKeyWriteImportDuplicates = "write.import-duplicates"
	// DescKeyWriteImportEntry is the text key for write import entry messages.
	DescKeyWriteImportEntry = "write.import-entry"
	// DescKeyWriteImportFound is the text key for write import found messages.
	DescKeyWriteImportFound = "write.import-found"
	// DescKeyWriteImportNoEntries is the text key for write import no entries
	// messages.
	DescKeyWriteImportNoEntries = "write.import-no-entries"
	// DescKeyWriteImportScanning is the text key for write import scanning
	// messages.
	DescKeyWriteImportScanning = "write.import-scanning"
	// DescKeyWriteImportSkipped is the text key for write import skipped messages.
	DescKeyWriteImportSkipped = "write.import-skipped"
	// DescKeyWriteImportErrorPromote is the text key for write import error
	// promote messages.
	DescKeyWriteImportErrorPromote = "write.import-error-promote"
	// DescKeyWriteImportSummary is the text key for write import summary messages.
	DescKeyWriteImportSummary = "write.import-summary"
	// DescKeyWriteImportSummaryDryRun is the text key for write import summary
	// dry run messages.
	DescKeyWriteImportSummaryDryRun = "write.import-summary-dry-run"
)

// DescKeys for journal import write output.
const (
	// DescKeyWriteJournalImportNothing is the text key for write journal import
	// nothing messages.
	DescKeyWriteJournalImportNothing = "write.journal-import-nothing"
	// DescKeyWriteJournalImportLocked is the text key for the note an
	// import prints when another import holds the journal lock.
	DescKeyWriteJournalImportLocked = "write.journal-import-locked"
	// DescKeyWriteJournalImportPartNew is the text key for write journal import
	// part new messages.
	DescKeyWriteJournalImportPartNew = "write.journal-import-part-new"
	// DescKeyWriteJournalImportPartGrown is the text key for the count of
	// grown sessions completed by a growth-aware import sweep.
	DescKeyWriteJournalImportPartGrown = "write.journal-import-part-grown"
	// DescKeyWriteJournalImportPartRegen is the text key for write journal import
	// part regen messages.
	DescKeyWriteJournalImportPartRegen = "write.journal-import-part-regen"
	// DescKeyWriteJournalImportPartRemove is the text key for the count of
	// stale part files an import deletes after a source switch.
	DescKeyWriteJournalImportPartRemove = "write.journal-import-part-remove"
	// DescKeyWriteJournalImportPartRename is the text key for the count
	// of existing entries an import renames to their new filename.
	DescKeyWriteJournalImportPartRename = "write.journal-import-part-rename"
	// DescKeyWriteJournalImportPartSkip is the text key for write journal import
	// part skip messages.
	DescKeyWriteJournalImportPartSkip = "write.journal-import-part-skip"
	// DescKeyWriteJournalImportPartSkipLock is the text key for write journal
	// import part skip lock messages.
	DescKeyWriteJournalImportPartSkipLock = "write.journal-import-part-skip-locked"
	// DescKeyWriteJournalImportSummary is the text key for write journal import
	// summary messages.
	DescKeyWriteJournalImportSummary = "write.journal-import-summary"
	// DescKeyWriteJournalImportVerb is the text key for write journal import verb
	// messages.
	DescKeyWriteJournalImportVerb = "write.journal-import-verb"
	// DescKeyWriteJournalImportVerbDryRun is the text key for write journal
	// import verb dry run messages.
	DescKeyWriteJournalImportVerbDryRun = "write.journal-import-verb-dry-run"
)
