//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package field

// MCP tool input field names (JSON property keys).
const (
	// Content is the main text body of an entry.
	Content = "content"
	// Priority is the task priority level (high, medium, low).
	Priority = "priority"
	// Section is the target section: required for tasks, optional
	// for conventions.
	Section = "section"
	// Query is the search text or task number for completion.
	Query = "query"
	// Archive controls whether completed tasks are written to archive.
	Archive = "archive"
	// RecentAction is a description of what was just done (task nudge).
	RecentAction = "recent_action"
	// Caller identifies the MCP client (cursor, vscode, etc.).
	Caller = "caller"
	// Limit is the maximum number of results to return.
	Limit = "limit"
	// Since is an ISO date filter for session recall.
	Since = "since"
	// AttrFile is the metadata key on PendingUpdate recording which
	// context file was written to (e.g., "DECISIONS.md").
	AttrFile = "file"
	// Prompt is the optional prompt text for steering file matching.
	Prompt = "prompt"
	// Summary is the optional session summary for session-end hooks.
	Summary = "summary"
	// SessionID is the AI session identifier for entry provenance.
	SessionID = "session_id"
	// Branch is the git branch name for entry provenance.
	Branch = "branch"
	// Commit is the git commit hash for entry provenance.
	Commit = "commit"
)

// MCP tool input field names for the tools that run a CLI command.
// Each mirrors a CLI flag or positional argument, in snake_case.
const (
	// Action is the dream action applied when amending a proposal.
	Action = "action"
	// After is the date before which a reminder stays hidden.
	After = "after"
	// All selects every entry instead of a named one.
	All = "all"
	// Budget is a token or step budget.
	Budget = "budget"
	// Depth is the deepest heading level to include.
	Depth = "depth"
	// DeadEnds lists failed approaches in a handover.
	DeadEnds = "dead_ends"
	// Draft is a dream entry draft given inline as JSON.
	Draft = "draft"
	// DryRun previews an operation without writing.
	DryRun = "dry_run"
	// Facts lists established facts in a handover.
	Facts = "facts"
	// File is the path of a finished artifact.
	File = "file"
	// Force bypasses the dream trigger gate.
	Force = "force"
	// Format selects an output format.
	Format = "format"
	// Full requests complete message content.
	Full = "full"
	// Highlights lists notable artifacts in a handover.
	Highlights = "highlights"
	// ID identifies a dream proposal or a reminder.
	ID = "id"
	// IncludeHandover adds the newest handover to the agent packet.
	IncludeHandover = "include_handover"
	// IncludeHub adds hub entries to the agent packet.
	IncludeHub = "include_hub"
	// JSON requests machine-readable output.
	JSON = "json"
	// JSONFile is the path of a draft in the add --json-file shape.
	JSONFile = "json_file"
	// Last bounds a listing to the most recent N items.
	Last = "last"
	// Lookback bounds the episode digests given to a dream pass.
	Lookback = "lookback"
	// Max bounds the sources a dream pass processes.
	Max = "max"
	// MaxChars bounds the characters of a session slice.
	MaxChars = "max_chars"
	// Name is a skill or snapshot name.
	Name = "name"
	// Next is what the next agent should do first.
	Next = "next"
	// NoFold skips closeout consumption in a handover.
	NoFold = "no_fold"
	// Note is a human note recorded with a dream disposition.
	Note = "note"
	// OpenQuestions lists undecided items in a handover.
	OpenQuestions = "open_questions"
	// Path is a file path, optionally with a line range.
	Path = "path"
	// Pattern selects journal entries by slug, date, or ID.
	Pattern = "pattern"
	// Raw requests file contents without assembly.
	Raw = "raw"
	// Regenerate re-imports journal entries that already exist.
	Regenerate = "regenerate"
	// Session identifies a session by slug or ID.
	Session = "session"
	// Skill names a skill to include in the agent packet.
	Skill = "skill"
	// Source is a dream source scope or a skill directory.
	Source = "source"
	// Text is free text for a note or a reminder.
	Text = "text"
	// Title is the handover title.
	Title = "title"
	// Topic names a kb topic page.
	Topic = "topic"
	// Turns is a 1-based inclusive turn range.
	Turns = "turns"
	// Types lists hub entry types, comma-separated.
	Types = "types"
	// Verified lists applied changes and checks in a handover.
	Verified = "verified"
)
