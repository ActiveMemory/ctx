//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package text

// DescKeys for the descriptions of MCP tools added for CLI parity.
const (
	// DescKeyMCPToolAgentDesc is the text key for the
	// ctx_agent tool description.
	DescKeyMCPToolAgentDesc = "mcp.tool-agent-desc"
	// DescKeyMCPToolDreamRunDesc is the text key for the
	// ctx_dream_run tool description.
	DescKeyMCPToolDreamRunDesc = "mcp.tool-dream-run-desc"
	// DescKeyMCPToolDreamStatusDesc is the text key for the
	// ctx_dream_status tool description.
	DescKeyMCPToolDreamStatusDesc = "mcp.tool-dream-status-desc"
	// DescKeyMCPToolDreamReviewDesc is the text key for the
	// ctx_dream_review tool description.
	DescKeyMCPToolDreamReviewDesc = "mcp.tool-dream-review-desc"
	// DescKeyMCPToolDreamPreviewDesc is the text key for the
	// ctx_dream_preview tool description.
	DescKeyMCPToolDreamPreviewDesc = "mcp.tool-dream-preview-desc"
	// DescKeyMCPToolDreamAcceptDesc is the text key for the
	// ctx_dream_accept tool description.
	DescKeyMCPToolDreamAcceptDesc = "mcp.tool-dream-accept-desc"
	// DescKeyMCPToolDreamRejectDesc is the text key for the
	// ctx_dream_reject tool description.
	DescKeyMCPToolDreamRejectDesc = "mcp.tool-dream-reject-desc"
	// DescKeyMCPToolDreamAmendDesc is the text key for the
	// ctx_dream_amend tool description.
	DescKeyMCPToolDreamAmendDesc = "mcp.tool-dream-amend-desc"
	// DescKeyMCPToolHandoverWriteDesc is the text key for the
	// ctx_handover_write tool description.
	DescKeyMCPToolHandoverWriteDesc = "mcp.tool-handover-write-desc"
	// DescKeyMCPToolHandoverLatestDesc is the text key for the
	// ctx_handover_latest tool description.
	DescKeyMCPToolHandoverLatestDesc = "mcp.tool-handover-latest-desc"
	// DescKeyMCPToolHandoverListDesc is the text key for the
	// ctx_handover_list tool description.
	DescKeyMCPToolHandoverListDesc = "mcp.tool-handover-list-desc"
	// DescKeyMCPToolKBTopicsDesc is the text key for the
	// ctx_kb_topics tool description.
	DescKeyMCPToolKBTopicsDesc = "mcp.tool-kb-topics-desc"
	// DescKeyMCPToolKBReadDesc is the text key for the
	// ctx_kb_read tool description.
	DescKeyMCPToolKBReadDesc = "mcp.tool-kb-read-desc"
	// DescKeyMCPToolKBSearchDesc is the text key for the
	// ctx_kb_search tool description.
	DescKeyMCPToolKBSearchDesc = "mcp.tool-kb-search-desc"
	// DescKeyMCPToolKBNoteDesc is the text key for the
	// ctx_kb_note tool description.
	DescKeyMCPToolKBNoteDesc = "mcp.tool-kb-note-desc"
	// DescKeyMCPToolKBReindexDesc is the text key for the
	// ctx_kb_reindex tool description.
	DescKeyMCPToolKBReindexDesc = "mcp.tool-kb-reindex-desc"
	// DescKeyMCPToolSkillListDesc is the text key for the
	// ctx_skill_list tool description.
	DescKeyMCPToolSkillListDesc = "mcp.tool-skill-list-desc"
	// DescKeyMCPToolSkillGetDesc is the text key for the
	// ctx_skill_get tool description.
	DescKeyMCPToolSkillGetDesc = "mcp.tool-skill-get-desc"
	// DescKeyMCPToolSkillInstallDesc is the text key for the
	// ctx_skill_install tool description.
	DescKeyMCPToolSkillInstallDesc = "mcp.tool-skill-install-desc"
	// DescKeyMCPToolSkillRemoveDesc is the text key for the
	// ctx_skill_remove tool description.
	DescKeyMCPToolSkillRemoveDesc = "mcp.tool-skill-remove-desc"
	// DescKeyMCPToolMemoryStatusDesc is the text key for the
	// ctx_memory_status tool description.
	DescKeyMCPToolMemoryStatusDesc = "mcp.tool-memory-status-desc"
	// DescKeyMCPToolMemoryDiffDesc is the text key for the
	// ctx_memory_diff tool description.
	DescKeyMCPToolMemoryDiffDesc = "mcp.tool-memory-diff-desc"
	// DescKeyMCPToolMemorySyncDesc is the text key for the
	// ctx_memory_sync tool description.
	DescKeyMCPToolMemorySyncDesc = "mcp.tool-memory-sync-desc"
	// DescKeyMCPToolMemoryImportDesc is the text key for the
	// ctx_memory_import tool description.
	DescKeyMCPToolMemoryImportDesc = "mcp.tool-memory-import-desc"
	// DescKeyMCPToolConnectionStatusDesc is the text key for the
	// ctx_connection_status tool description.
	DescKeyMCPToolConnectionStatusDesc = "mcp.tool-connection-status-desc"
	// DescKeyMCPToolConnectionPublishDesc is the text key for the
	// ctx_connection_publish tool description.
	DescKeyMCPToolConnectionPublishDesc = "mcp.tool-connection-publish-desc"
	// DescKeyMCPToolConnectionSyncDesc is the text key for the
	// ctx_connection_sync tool description.
	DescKeyMCPToolConnectionSyncDesc = "mcp.tool-connection-sync-desc"
	// DescKeyMCPToolConnectionSubscribeDesc is the text key for the
	// ctx_connection_subscribe tool description.
	DescKeyMCPToolConnectionSubscribeDesc = "mcp.tool-connection-subscribe-desc"
	// DescKeyMCPToolJournalGetDesc is the text key for the
	// ctx_journal_get tool description.
	DescKeyMCPToolJournalGetDesc = "mcp.tool-journal-get-desc"
	// DescKeyMCPToolJournalSearchDesc is the text key for the
	// ctx_journal_search tool description.
	DescKeyMCPToolJournalSearchDesc = "mcp.tool-journal-search-desc"
	// DescKeyMCPToolJournalImportDesc is the text key for the
	// ctx_journal_import tool description.
	DescKeyMCPToolJournalImportDesc = "mcp.tool-journal-import-desc"
	// DescKeyMCPToolJournalLockDesc is the text key for the
	// ctx_journal_lock tool description.
	DescKeyMCPToolJournalLockDesc = "mcp.tool-journal-lock-desc"
	// DescKeyMCPToolJournalUnlockDesc is the text key for the
	// ctx_journal_unlock tool description.
	DescKeyMCPToolJournalUnlockDesc = "mcp.tool-journal-unlock-desc"
	// DescKeyMCPToolTraceDesc is the text key for the
	// ctx_trace tool description.
	DescKeyMCPToolTraceDesc = "mcp.tool-trace-desc"
	// DescKeyMCPToolTraceFileDesc is the text key for the
	// ctx_trace_file tool description.
	DescKeyMCPToolTraceFileDesc = "mcp.tool-trace-file-desc"
	// DescKeyMCPToolChangeDesc is the text key for the
	// ctx_change tool description.
	DescKeyMCPToolChangeDesc = "mcp.tool-change-desc"
	// DescKeyMCPToolUsageDesc is the text key for the
	// ctx_usage tool description.
	DescKeyMCPToolUsageDesc = "mcp.tool-usage-desc"
	// DescKeyMCPToolDoctorDesc is the text key for the
	// ctx_doctor tool description.
	DescKeyMCPToolDoctorDesc = "mcp.tool-doctor-desc"
	// DescKeyMCPToolRemindAddDesc is the text key for the
	// ctx_remind_add tool description.
	DescKeyMCPToolRemindAddDesc = "mcp.tool-remind-add-desc"
	// DescKeyMCPToolRemindDismissDesc is the text key for the
	// ctx_remind_dismiss tool description.
	DescKeyMCPToolRemindDismissDesc = "mcp.tool-remind-dismiss-desc"
	// DescKeyMCPToolTaskArchiveDesc is the text key for the
	// ctx_task_archive tool description.
	DescKeyMCPToolTaskArchiveDesc = "mcp.tool-task-archive-desc"
	// DescKeyMCPToolTaskSnapshotDesc is the text key for the
	// ctx_task_snapshot tool description.
	DescKeyMCPToolTaskSnapshotDesc = "mcp.tool-task-snapshot-desc"
	// DescKeyMCPToolSteeringListDesc is the text key for the
	// ctx_steering_list tool description.
	DescKeyMCPToolSteeringListDesc = "mcp.tool-steering-list-desc"
	// DescKeyMCPToolSteeringPreviewDesc is the text key for the
	// ctx_steering_preview tool description.
	DescKeyMCPToolSteeringPreviewDesc = "mcp.tool-steering-preview-desc"
)

// DescKeys for the argument descriptions of MCP tools added for
// CLI parity.
const (
	// DescKeyMCPToolPropAgentBudget is the text key for the
	// agent budget argument description.
	DescKeyMCPToolPropAgentBudget = "mcp.tool-prop-agent-budget"
	// DescKeyMCPToolPropAgentFormat is the text key for the
	// agent format argument description.
	DescKeyMCPToolPropAgentFormat = "mcp.tool-prop-agent-format"
	// DescKeyMCPToolPropIncludeHub is the text key for the
	// include hub argument description.
	DescKeyMCPToolPropIncludeHub = "mcp.tool-prop-include-hub"
	// DescKeyMCPToolPropIncludeHandover is the text key for the
	// include handover argument description.
	DescKeyMCPToolPropIncludeHandover = "mcp.tool-prop-include-handover"
	// DescKeyMCPToolPropAgentSkill is the text key for the
	// agent skill argument description.
	DescKeyMCPToolPropAgentSkill = "mcp.tool-prop-agent-skill"
	// DescKeyMCPToolPropDreamSource is the text key for the
	// dream source argument description.
	DescKeyMCPToolPropDreamSource = "mcp.tool-prop-dream-source"
	// DescKeyMCPToolPropDreamLookback is the text key for the
	// dream lookback argument description.
	DescKeyMCPToolPropDreamLookback = "mcp.tool-prop-dream-lookback"
	// DescKeyMCPToolPropDreamMax is the text key for the
	// dream max argument description.
	DescKeyMCPToolPropDreamMax = "mcp.tool-prop-dream-max"
	// DescKeyMCPToolPropDreamBudget is the text key for the
	// dream budget argument description.
	DescKeyMCPToolPropDreamBudget = "mcp.tool-prop-dream-budget"
	// DescKeyMCPToolPropDreamForce is the text key for the
	// dream force argument description.
	DescKeyMCPToolPropDreamForce = "mcp.tool-prop-dream-force"
	// DescKeyMCPToolPropDreamID is the text key for the
	// dream id argument description.
	DescKeyMCPToolPropDreamID = "mcp.tool-prop-dream-id"
	// DescKeyMCPToolPropDreamNote is the text key for the
	// dream note argument description.
	DescKeyMCPToolPropDreamNote = "mcp.tool-prop-dream-note"
	// DescKeyMCPToolPropDreamJSONFile is the text key for the
	// dream json file argument description.
	DescKeyMCPToolPropDreamJSONFile = "mcp.tool-prop-dream-json-file"
	// DescKeyMCPToolPropDreamFile is the text key for the
	// dream file argument description.
	DescKeyMCPToolPropDreamFile = "mcp.tool-prop-dream-file"
	// DescKeyMCPToolPropDreamAction is the text key for the
	// dream action argument description.
	DescKeyMCPToolPropDreamAction = "mcp.tool-prop-dream-action"
	// DescKeyMCPToolPropDreamDryRun is the text key for the
	// dream dry run argument description.
	DescKeyMCPToolPropDreamDryRun = "mcp.tool-prop-dream-dry-run"
	// DescKeyMCPToolPropHandoverTitle is the text key for the
	// handover title argument description.
	DescKeyMCPToolPropHandoverTitle = "mcp.tool-prop-handover-title"
	// DescKeyMCPToolPropHandoverSummary is the text key for the
	// handover summary argument description.
	DescKeyMCPToolPropHandoverSummary = "mcp.tool-prop-handover-summary"
	// DescKeyMCPToolPropHandoverNext is the text key for the
	// handover next argument description.
	DescKeyMCPToolPropHandoverNext = "mcp.tool-prop-handover-next"
	// DescKeyMCPToolPropHandoverFacts is the text key for the
	// handover facts argument description.
	DescKeyMCPToolPropHandoverFacts = "mcp.tool-prop-handover-facts"
	// DescKeyMCPToolPropHandoverVerified is the text key for the
	// handover verified argument description.
	DescKeyMCPToolPropHandoverVerified = "mcp.tool-prop-handover-verified"
	// DescKeyMCPToolPropHandoverDeadEnds is the text key for the
	// handover dead ends argument description.
	DescKeyMCPToolPropHandoverDeadEnds = "mcp.tool-prop-handover-dead-ends"
	// DescKeyMCPToolPropHandoverHighlights is the text key for the
	// handover highlights argument description.
	DescKeyMCPToolPropHandoverHighlights = "mcp.tool-prop-handover-highlights"
	// DescKeyMCPToolPropHandoverQuestions is the text key for the
	// handover open questions argument description.
	DescKeyMCPToolPropHandoverQuestions = "mcp.tool-prop-handover-questions"
	// DescKeyMCPToolPropHandoverNoFold is the text key for the
	// handover no fold argument description.
	DescKeyMCPToolPropHandoverNoFold = "mcp.tool-prop-handover-no-fold"
	// DescKeyMCPToolPropKBTopic is the text key for the
	// kb topic argument description.
	DescKeyMCPToolPropKBTopic = "mcp.tool-prop-kb-topic"
	// DescKeyMCPToolPropKBQuery is the text key for the
	// kb query argument description.
	DescKeyMCPToolPropKBQuery = "mcp.tool-prop-kb-query"
	// DescKeyMCPToolPropKBNoteText is the text key for the
	// kb note text argument description.
	DescKeyMCPToolPropKBNoteText = "mcp.tool-prop-kb-note-text"
	// DescKeyMCPToolPropSkillName is the text key for the
	// skill name argument description.
	DescKeyMCPToolPropSkillName = "mcp.tool-prop-skill-name"
	// DescKeyMCPToolPropSkillSource is the text key for the
	// skill source argument description.
	DescKeyMCPToolPropSkillSource = "mcp.tool-prop-skill-source"
	// DescKeyMCPToolPropDryRun is the text key for the
	// dry run argument description.
	DescKeyMCPToolPropDryRun = "mcp.tool-prop-dry-run"
	// DescKeyMCPToolPropConnectionType is the text key for the
	// connection type argument description.
	DescKeyMCPToolPropConnectionType = "mcp.tool-prop-connection-type"
	// DescKeyMCPToolPropConnectionContent is the text key for the
	// connection content argument description.
	DescKeyMCPToolPropConnectionContent = "mcp.tool-prop-connection-content"
	// DescKeyMCPToolPropConnectionTypes is the text key for the
	// connection types argument description.
	DescKeyMCPToolPropConnectionTypes = "mcp.tool-prop-connection-types"
	// DescKeyMCPToolPropJournalSession is the text key for the
	// journal session argument description.
	DescKeyMCPToolPropJournalSession = "mcp.tool-prop-journal-session"
	// DescKeyMCPToolPropJournalTurns is the text key for the
	// journal turns argument description.
	DescKeyMCPToolPropJournalTurns = "mcp.tool-prop-journal-turns"
	// DescKeyMCPToolPropJournalMaxChars is the text key for the
	// journal max chars argument description.
	DescKeyMCPToolPropJournalMaxChars = "mcp.tool-prop-journal-max-chars"
	// DescKeyMCPToolPropJournalFull is the text key for the
	// journal full argument description.
	DescKeyMCPToolPropJournalFull = "mcp.tool-prop-journal-full"
	// DescKeyMCPToolPropJournalQuery is the text key for the
	// journal query argument description.
	DescKeyMCPToolPropJournalQuery = "mcp.tool-prop-journal-query"
	// DescKeyMCPToolPropJournalImportSession is the text key for the
	// journal import session argument description.
	DescKeyMCPToolPropJournalImportSession = "mcp.tool-prop-journal-import-session"
	// DescKeyMCPToolPropJournalImportAll is the text key for the
	// journal import all argument description.
	DescKeyMCPToolPropJournalImportAll = "mcp.tool-prop-journal-import-all"
	// DescKeyMCPToolPropJournalRegenerate is the text key for the
	// journal regenerate argument description.
	DescKeyMCPToolPropJournalRegenerate = "mcp.tool-prop-journal-regenerate"
	// DescKeyMCPToolPropJournalPattern is the text key for the
	// journal pattern argument description.
	DescKeyMCPToolPropJournalPattern = "mcp.tool-prop-journal-pattern"
	// DescKeyMCPToolPropJournalAll is the text key for the
	// journal all argument description.
	DescKeyMCPToolPropJournalAll = "mcp.tool-prop-journal-all"
	// DescKeyMCPToolPropTraceCommit is the text key for the
	// trace commit argument description.
	DescKeyMCPToolPropTraceCommit = "mcp.tool-prop-trace-commit"
	// DescKeyMCPToolPropTraceLast is the text key for the
	// trace last argument description.
	DescKeyMCPToolPropTraceLast = "mcp.tool-prop-trace-last"
	// DescKeyMCPToolPropTracePath is the text key for the
	// trace path argument description.
	DescKeyMCPToolPropTracePath = "mcp.tool-prop-trace-path"
	// DescKeyMCPToolPropTraceFileLast is the text key for the
	// trace file last argument description.
	DescKeyMCPToolPropTraceFileLast = "mcp.tool-prop-trace-file-last"
	// DescKeyMCPToolPropJSON is the text key for the
	// json argument description.
	DescKeyMCPToolPropJSON = "mcp.tool-prop-json"
	// DescKeyMCPToolPropChangeSince is the text key for the
	// change since argument description.
	DescKeyMCPToolPropChangeSince = "mcp.tool-prop-change-since"
	// DescKeyMCPToolPropUsageSession is the text key for the
	// usage session argument description.
	DescKeyMCPToolPropUsageSession = "mcp.tool-prop-usage-session"
	// DescKeyMCPToolPropUsageLast is the text key for the
	// usage last argument description.
	DescKeyMCPToolPropUsageLast = "mcp.tool-prop-usage-last"
	// DescKeyMCPToolPropRemindText is the text key for the
	// remind text argument description.
	DescKeyMCPToolPropRemindText = "mcp.tool-prop-remind-text"
	// DescKeyMCPToolPropRemindAfter is the text key for the
	// remind after argument description.
	DescKeyMCPToolPropRemindAfter = "mcp.tool-prop-remind-after"
	// DescKeyMCPToolPropRemindID is the text key for the
	// remind id argument description.
	DescKeyMCPToolPropRemindID = "mcp.tool-prop-remind-id"
	// DescKeyMCPToolPropRemindAll is the text key for the
	// remind all argument description.
	DescKeyMCPToolPropRemindAll = "mcp.tool-prop-remind-all"
	// DescKeyMCPToolPropSnapshotName is the text key for the
	// snapshot name argument description.
	DescKeyMCPToolPropSnapshotName = "mcp.tool-prop-snapshot-name"
	// DescKeyMCPToolPropSteeringPrompt is the text key for the
	// steering prompt argument description.
	DescKeyMCPToolPropSteeringPrompt = "mcp.tool-prop-steering-prompt"
)

// DescKeys for command-bridge and native-tool output.
const (
	// DescKeyMCPBridgeDetached is the text key for
	// bridge detached messages.
	DescKeyMCPBridgeDetached = "mcp.bridge-detached"
	// DescKeyMCPErrArgRequired is the text key for
	// err arg required messages.
	DescKeyMCPErrArgRequired = "mcp.err-arg-required"
	// DescKeyMCPErrArgType is the text key for
	// err arg type messages.
	DescKeyMCPErrArgType = "mcp.err-arg-type"
	// DescKeyMCPErrCommandFailed is the text key for
	// err command failed messages.
	DescKeyMCPErrCommandFailed = "mcp.err-command-failed"
	// DescKeyMCPErrDetach is the text key for
	// err detach messages.
	DescKeyMCPErrDetach = "mcp.err-detach"
	// DescKeyMCPErrTopicInvalid is the text key for
	// err topic invalid messages.
	DescKeyMCPErrTopicInvalid = "mcp.err-topic-invalid"
	// DescKeyMCPErrTopicNotFound is the text key for
	// err topic not found messages.
	DescKeyMCPErrTopicNotFound = "mcp.err-topic-not-found"
	// DescKeyMCPDreamStatusNone is the text key for
	// dream status none messages.
	DescKeyMCPDreamStatusNone = "mcp.dream-status-none"
	// DescKeyMCPDreamStatusNoRun is the text key for
	// dream status no run messages.
	DescKeyMCPDreamStatusNoRun = "mcp.dream-status-no-run"
	// DescKeyMCPDreamStatusFormat is the text key for
	// dream status format messages.
	DescKeyMCPDreamStatusFormat = "mcp.dream-status-format"
	// DescKeyMCPHandoverNone is the text key for
	// handover none messages.
	DescKeyMCPHandoverNone = "mcp.handover-none"
	// DescKeyMCPHandoverLatestFormat is the text key for
	// handover latest format messages.
	DescKeyMCPHandoverLatestFormat = "mcp.handover-latest-format"
	// DescKeyMCPHandoverListHeader is the text key for
	// handover list header messages.
	DescKeyMCPHandoverListHeader = "mcp.handover-list-header"
	// DescKeyMCPKBNone is the text key for
	// kb none messages.
	DescKeyMCPKBNone = "mcp.kb-none"
	// DescKeyMCPKBTopicsEmpty is the text key for
	// kb topics empty messages.
	DescKeyMCPKBTopicsEmpty = "mcp.kb-topics-empty"
	// DescKeyMCPKBTopicsHeader is the text key for
	// kb topics header messages.
	DescKeyMCPKBTopicsHeader = "mcp.kb-topics-header"
	// DescKeyMCPListItem is the text key for
	// list item messages.
	DescKeyMCPListItem = "mcp.list-item"
	// DescKeyMCPListOmitted is the text key for
	// list omitted messages.
	DescKeyMCPListOmitted = "mcp.list-omitted"
	// DescKeyMCPSearchCapped is the text key for
	// search capped messages.
	DescKeyMCPSearchCapped = "mcp.search-capped"
)

// DescKeys for the context-reading tools added for CLI parity.
const (
	// DescKeyMCPToolLoadDesc is the text key for the
	// ctx_load tool description.
	DescKeyMCPToolLoadDesc = "mcp.tool-load-desc"
	// DescKeyMCPToolSyncDesc is the text key for the
	// ctx_sync tool description.
	DescKeyMCPToolSyncDesc = "mcp.tool-sync-desc"
	// DescKeyMCPToolIndexDesc is the text key for the
	// ctx_index tool description.
	DescKeyMCPToolIndexDesc = "mcp.tool-index-desc"
	// DescKeyMCPToolDisclosureInspectDesc is the text key for the
	// ctx_disclosure_inspect tool description.
	DescKeyMCPToolDisclosureInspectDesc = "mcp.tool-disclosure-inspect-desc"
	// DescKeyMCPToolSysinfoDesc is the text key for the
	// ctx_sysinfo tool description.
	DescKeyMCPToolSysinfoDesc = "mcp.tool-sysinfo-desc"
	// DescKeyMCPToolPropLoadBudget is the text key for the
	// load budget argument description.
	DescKeyMCPToolPropLoadBudget = "mcp.tool-prop-load-budget"
	// DescKeyMCPToolPropLoadRaw is the text key for the
	// load raw argument description.
	DescKeyMCPToolPropLoadRaw = "mcp.tool-prop-load-raw"
	// DescKeyMCPToolPropIndexFile is the text key for the
	// index file argument description.
	DescKeyMCPToolPropIndexFile = "mcp.tool-prop-index-file"
	// DescKeyMCPToolPropIndexDepth is the text key for the
	// index depth argument description.
	DescKeyMCPToolPropIndexDepth = "mcp.tool-prop-index-depth"
	// DescKeyMCPToolPropDisclosureFile is the text key for the
	// disclosure file argument description.
	DescKeyMCPToolPropDisclosureFile = "mcp.tool-prop-disclosure-file"
	// DescKeyMCPToolKBTopicNewDesc is the text key for the
	// ctx_kb_topic_new tool description.
	DescKeyMCPToolKBTopicNewDesc = "mcp.tool-kb-topic-new-desc"
	// DescKeyMCPToolPropKBTopicName is the text key for the
	// kb topic name argument description.
	DescKeyMCPToolPropKBTopicName = "mcp.tool-prop-kb-topic-name"
	// DescKeyMCPErrArgEnum is the text key for
	// err arg enum messages.
	DescKeyMCPErrArgEnum = "mcp.err-arg-enum"
	// DescKeyMCPErrArgOutsideProject is the text key for
	// err arg outside project messages.
	DescKeyMCPErrArgOutsideProject = "mcp.err-arg-outside-project"
	// DescKeyMCPErrArgOneOf is the text key for
	// err arg one of messages.
	DescKeyMCPErrArgOneOf = "mcp.err-arg-one-of"
	// DescKeyMCPErrArgConflict is the text key for
	// err arg conflict messages.
	DescKeyMCPErrArgConflict = "mcp.err-arg-conflict"
	// DescKeyMCPErrCommandPanic is the text key for
	// err command panic messages.
	DescKeyMCPErrCommandPanic = "mcp.err-command-panic"
	// DescKeyMCPToolTraceTagDesc is the text key for the
	// ctx_trace_tag tool description.
	DescKeyMCPToolTraceTagDesc = "mcp.tool-trace-tag-desc"
	// DescKeyMCPToolPropTraceTagCommit is the text key for the
	// trace tag commit argument description.
	DescKeyMCPToolPropTraceTagCommit = "mcp.tool-prop-trace-tag-commit"
	// DescKeyMCPToolPropTraceTagNote is the text key for the
	// trace tag note argument description.
	DescKeyMCPToolPropTraceTagNote = "mcp.tool-prop-trace-tag-note"
	// DescKeyMCPToolPropDreamDraft is the text key for the
	// dream draft argument description.
	DescKeyMCPToolPropDreamDraft = "mcp.tool-prop-dream-draft"
	// DescKeyMCPErrDraftInvalid is the text key for
	// err draft invalid messages.
	DescKeyMCPErrDraftInvalid = "mcp.err-draft-invalid"
	// DescKeyMCPErrArgInvalid is the text key for
	// err arg invalid messages.
	DescKeyMCPErrArgInvalid = "mcp.err-arg-invalid"
	// DescKeyMCPDreamStatusLog is the text key for
	// dream status log messages.
	DescKeyMCPDreamStatusLog = "mcp.dream-status-log"
	// DescKeyMCPErrArgNegative is the text key for
	// err arg negative messages.
	DescKeyMCPErrArgNegative = "mcp.err-arg-negative"
	// DescKeyMCPToolPropUsageJSON is the text key for the
	// usage json argument description.
	DescKeyMCPToolPropUsageJSON = "mcp.tool-prop-usage-json"
)
