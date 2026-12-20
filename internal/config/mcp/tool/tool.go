//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package tool

// MCP tool name constants.
const (
	// Status is the MCP tool name for context status.
	Status = "ctx_status"
	// Add is the MCP tool name for adding entries.
	Add = "ctx_add"
	// Complete is the MCP tool name for completing tasks.
	Complete = "ctx_complete"
	// Drift is the MCP tool name for drift detection.
	Drift = "ctx_drift"
	// JournalSource is the MCP tool name for querying session history.
	JournalSource = "ctx_journal_source"
	// WatchUpdate is the MCP tool name for structured context updates.
	WatchUpdate = "ctx_watch_update"
	// Compact is the MCP tool name for compacting tasks.
	Compact = "ctx_compact"
	// Next is the MCP tool name for suggesting the next task.
	Next = "ctx_next"
	// CheckTaskCompletion is the MCP tool name for task completion nudge.
	CheckTaskCompletion = "ctx_checktaskcompletion"
	// SessionEvent is the MCP tool name for session lifecycle events.
	SessionEvent = "ctx_sessionevent"
	// Remind is the MCP tool name for listing reminders.
	Remind = "ctx_remind"
	// SteeringGet is the MCP tool name for retrieving steering files.
	SteeringGet = "ctx_steering_get"
	// Search is the MCP tool name for searching context files.
	Search = "ctx_search"
	// SessionStart is the MCP tool name for session start hooks.
	SessionStart = "ctx_session_start"
	// SessionEnd is the MCP tool name for session end hooks.
	SessionEnd = "ctx_session_end"
)

// MCP tool names that run a ctx CLI command through the command
// bridge. Each name is "ctx_" plus the command path with
// underscores.
const (
	// Agent is the MCP tool name for the token-budgeted packet.
	Agent = "ctx_agent"
	// DreamRun is the MCP tool name for starting a dream pass.
	DreamRun = "ctx_dream_run"
	// DreamReview is the MCP tool name for listing pending
	// dream proposals.
	DreamReview = "ctx_dream_review"
	// DreamPreview is the MCP tool name for previewing the entry
	// a dream draft would add.
	DreamPreview = "ctx_dream_preview"
	// DreamAccept is the MCP tool name for accepting a proposal.
	DreamAccept = "ctx_dream_accept"
	// DreamReject is the MCP tool name for rejecting a proposal.
	DreamReject = "ctx_dream_reject"
	// DreamAmend is the MCP tool name for accepting a proposal
	// with a different action.
	DreamAmend = "ctx_dream_amend"
	// HandoverWrite is the MCP tool name for writing a handover.
	HandoverWrite = "ctx_handover_write"
	// KBNote is the MCP tool name for parking a kb finding.
	KBNote = "ctx_kb_note"
	// KBTopicNew is the MCP tool name for scaffolding a kb topic.
	KBTopicNew = "ctx_kb_topic_new"
	// KBReindex is the MCP tool name for rebuilding the kb index.
	KBReindex = "ctx_kb_reindex"
	// SkillList is the MCP tool name for listing installed skills.
	SkillList = "ctx_skill_list"
	// SkillInstall is the MCP tool name for installing a skill.
	SkillInstall = "ctx_skill_install"
	// SkillRemove is the MCP tool name for removing a skill.
	SkillRemove = "ctx_skill_remove"
	// MemoryStatus is the MCP tool name for memory bridge status.
	MemoryStatus = "ctx_memory_status"
	// MemoryDiff is the MCP tool name for the memory mirror diff.
	MemoryDiff = "ctx_memory_diff"
	// MemorySync is the MCP tool name for syncing the mirror.
	MemorySync = "ctx_memory_sync"
	// MemoryImport is the MCP tool name for importing memory
	// entries into context files.
	MemoryImport = "ctx_memory_import"
	// ConnectionStatus is the MCP tool name for hub connection
	// status.
	ConnectionStatus = "ctx_connection_status"
	// ConnectionPublish is the MCP tool name for publishing an
	// entry to the hub.
	ConnectionPublish = "ctx_connection_publish"
	// ConnectionSync is the MCP tool name for pulling hub entries.
	ConnectionSync = "ctx_connection_sync"
	// ConnectionSubscribe is the MCP tool name for choosing the
	// entry types to receive from the hub.
	ConnectionSubscribe = "ctx_connection_subscribe"
	// JournalGet is the MCP tool name for reading one session.
	JournalGet = "ctx_journal_get"
	// JournalSearch is the MCP tool name for finding text in one
	// session.
	JournalSearch = "ctx_journal_search"
	// JournalImport is the MCP tool name for importing sessions
	// into the journal.
	JournalImport = "ctx_journal_import"
	// JournalLock is the MCP tool name for locking journal entries.
	JournalLock = "ctx_journal_lock"
	// JournalUnlock is the MCP tool name for unlocking journal
	// entries.
	JournalUnlock = "ctx_journal_unlock"
	// Trace is the MCP tool name for the context behind commits.
	Trace = "ctx_trace"
	// TraceFile is the MCP tool name for a file's context trail.
	TraceFile = "ctx_trace_file"
	// TraceTag is the MCP tool name for attaching a context note
	// to a commit.
	TraceTag = "ctx_trace_tag"
	// Change is the MCP tool name for changes since last session.
	Change = "ctx_change"
	// Usage is the MCP tool name for session token usage.
	Usage = "ctx_usage"
	// Doctor is the MCP tool name for the structural health check.
	Doctor = "ctx_doctor"
	// RemindAdd is the MCP tool name for adding a reminder.
	RemindAdd = "ctx_remind_add"
	// RemindDismiss is the MCP tool name for dismissing reminders.
	RemindDismiss = "ctx_remind_dismiss"
	// TaskArchive is the MCP tool name for archiving completed
	// tasks.
	TaskArchive = "ctx_task_archive"
	// TaskSnapshot is the MCP tool name for snapshotting TASKS.md.
	TaskSnapshot = "ctx_task_snapshot"
	// SteeringList is the MCP tool name for listing steering files.
	SteeringList = "ctx_steering_list"
	// SteeringPreview is the MCP tool name for previewing which
	// steering files a prompt matches.
	SteeringPreview = "ctx_steering_preview"
	// Load is the MCP tool name for the assembled context.
	Load = "ctx_load"
	// Sync is the MCP tool name for reconciling context with code.
	Sync = "ctx_sync"
	// Index is the MCP tool name for a file's table of contents.
	Index = "ctx_index"
	// DisclosureInspect is the MCP tool name for inspecting a
	// knowledge file under progressive disclosure.
	DisclosureInspect = "ctx_disclosure_inspect"
	// Sysinfo is the MCP tool name for system resource usage.
	Sysinfo = "ctx_sysinfo"
)

// MCP tool names for read-only operations that have no CLI
// command and are implemented in the handler package.
const (
	// DreamStatus is the MCP tool name for dream notebook status.
	DreamStatus = "ctx_dream_status"
	// HandoverLatest is the MCP tool name for the newest handover.
	HandoverLatest = "ctx_handover_latest"
	// HandoverList is the MCP tool name for listing handovers.
	HandoverList = "ctx_handover_list"
	// KBTopics is the MCP tool name for listing kb topic pages.
	KBTopics = "ctx_kb_topics"
	// KBRead is the MCP tool name for reading one kb topic page.
	KBRead = "ctx_kb_read"
	// KBSearch is the MCP tool name for searching the kb.
	KBSearch = "ctx_kb_search"
	// SkillGet is the MCP tool name for reading one skill.
	SkillGet = "ctx_skill_get"
)
