//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package entity

// ImportAction describes what will happen to a given file.
type ImportAction int

const (
	// ActionNew means the file does not exist yet.
	ActionNew ImportAction = iota
	// ActionRegenerate means the file will be rewritten.
	ActionRegenerate
	// ActionSkip means the file will be left alone.
	ActionSkip
	// ActionLocked means the file is locked and never overwritten.
	ActionLocked
	// ActionForeignEdit means the source grew but the file's body was
	// edited outside ctx, so it is left untouched and the user is warned.
	ActionForeignEdit
	// ActionRemove means the file is a part past the session's new part
	// count, left over after its source switched to a shorter
	// transcript, and ctx still owns it, so it is deleted.
	ActionRemove
)

// ImportOpts holds all flag values for the import command.
//
// Fields:
//   - All, AllProjects, Regenerate, Yes, DryRun: Boolean flags
//   - KeepFrontmatter: Preserve enriched YAML frontmatter during regen
type ImportOpts struct {
	All, AllProjects, Regenerate, Yes, DryRun bool
	KeepFrontmatter                           bool
}

// DiscardFrontmatter reports whether frontmatter should be discarded
// during regeneration.
//
// Returns:
//   - bool: True if frontmatter should be discarded
func (o ImportOpts) DiscardFrontmatter() bool {
	return !o.KeepFrontmatter
}

// FileAction describes the planned action for a single import file (one part
// of one session).
//
// Fields:
//   - Session: Source session metadata
//   - Filename: Output markdown filename
//   - Path: Full output path
//   - Part: Part number (1-based) for split sessions
//   - TotalParts: Total parts for this session
//   - StartIdx: First message index in this part
//   - EndIdx: Last message index (exclusive)
//   - Action: Planned action (new, regenerate, skip, locked)
//   - Messages: Messages belonging to this part
//   - Slug: URL-safe session identifier
//   - Title: Human-readable session title
//   - BaseName: Filename without extension
type FileAction struct {
	Session    *Session
	Filename   string
	Path       string
	Part       int
	TotalParts int
	StartIdx   int
	EndIdx     int
	Action     ImportAction
	Messages   []Message
	Slug       string
	Title      string
	BaseName   string
}

// ImportPlan is the result of plan.Import: a list of per-file actions plus
// aggregate counters and any renames that need to happen first.
//
// Fields:
//   - Actions: Per-file planned actions
//   - NewCount: Files that will be created
//   - RegenCount: Files that will be regenerated on explicit request
//     (--regenerate, --discard-frontmatter, or single-session import)
//     or because their source transcript shrank (a rewrite: the
//     re-render drops content the entry holds)
//   - GrownCount: Files re-rendered because their source transcript
//     grew. Counted separately from RegenCount so a routine
//     growth-aware sweep does not trip the regenerate confirmation
//     prompt: growth is a non-destructive, frontmatter-preserving
//     splice, not a discard.
//   - SkipCount: Files that will be skipped
//   - LockedCount: Files that are locked
//   - RemoveCount: Stale part files that will be deleted (ActionRemove)
//   - RenameOps: Dedup renames to execute before import
//   - Sources: Per-session source-transcript stats observed at plan
//     time, keyed by session ID. execute stamps these into journal
//     state only after a session's writes succeed, so a failed or
//     partial render never advances the recorded source stat (which
//     would strand the un-rendered growth).
type ImportPlan struct {
	Actions     []FileAction
	NewCount    int
	RegenCount  int
	GrownCount  int
	SkipCount   int
	LockedCount int
	RemoveCount int
	RenameOps   []RenameOp
	Sources     map[string]SourceObservation
}

// SourceObservation records a session's source-transcript stats as
// stat'd just before the transcript was parsed (at plan time for a
// session no parser stamped).
//
// Fields:
//   - SourceFile: Absolute path to the transcript parsed
//   - Mtime: Unix mtime (seconds) of the transcript
//   - Size: Byte size of the transcript
type SourceObservation struct {
	SourceFile string
	Mtime      int64
	Size       int64
}

// RenameOp describes a dedup rename (old slug → new slug).
//
// Fields:
//   - OldBase: Original filename base
//   - NewBase: Deduplicated filename base
//   - NumParts: Number of parts to rename
type RenameOp struct {
	OldBase  string
	NewBase  string
	NumParts int
}

// ImportResult tracks per-type counts for memory import operations.
//
// Fields:
//   - Conventions: convention entries imported
//   - Decisions: decision entries imported
//   - Learnings: learning entries imported
//   - Tasks: task entries imported
//   - Skipped: entries skipped (unclassified)
//   - Dupes: duplicate entries skipped
type ImportResult struct {
	Conventions int
	Decisions   int
	Learnings   int
	Tasks       int
	Skipped     int
	Dupes       int
}

// Total returns the number of entries actually imported (excludes
// skips and duplicates).
//
// Returns:
//   - int: sum of conventions, decisions, learnings, and tasks
func (r ImportResult) Total() int {
	return r.Conventions + r.Decisions + r.Learnings + r.Tasks
}
