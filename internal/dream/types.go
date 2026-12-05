//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package dream

import (
	"time"

	cfgDream "github.com/ActiveMemory/ctx/internal/config/dream"
	"github.com/ActiveMemory/ctx/internal/entity"
)

// SessionFinder discovers raw conversation sessions associated with
// projectRoot without requiring a prior journal import.
type SessionFinder func(projectRoot string) ([]*entity.Session, error)

// Proposal is one atomic, provenance-bearing triage proposal the dream
// emits into the gitignored dreams/ notebook for human review. The dream
// never acts on a proposal; the serendipity gate does.
type Proposal struct {
	// ID is the stable identifier for accept/reject/amend and ledger
	// reference. ctx dream assigns it when it validates a run; a value
	// the executor wrote is replaced.
	ID string `json:"id"`
	// Targets are the idea or episode file path(s) the proposal
	// concerns (more than one for a merge or multi-session cluster).
	Targets []string `json:"targets"`
	// Status is the observed classification of the idea or session
	// cluster.
	Status cfgDream.ProposalStatus `json:"status"`
	// Action is the recommended disposition.
	Action cfgDream.ProposalAction `json:"action"`
	// Evidence is the grounding citation (commit, spec, or near-neighbor
	// + similarity) that justifies the classification. Required: a
	// proposal with no evidence is not surfaced.
	Evidence string `json:"evidence"`
	// Confidence drives attention triage during review.
	Confidence cfgDream.Confidence `json:"confidence"`
	// Rationale is a one-line, human-readable why.
	Rationale string `json:"rationale"`
	// PatternKey is the canonical normalized slug identifying the
	// underlying friction or workflow pattern (required for
	// dreams/episodes/ targets).
	PatternKey string `json:"pattern_key,omitempty"`
	// DraftHint is a single-line preview of the proposed title, target
	// --section, or verification command shown during /ctx-serendipity.
	DraftHint string `json:"draft_hint,omitempty"`
	// Run is the dreams/<ts>/ directory name the proposal was read
	// from. ReadProposals sets it; it is never serialized.
	Run string `json:"-"`
}

// EpisodeDigest is the deterministic, sanitized per-session trace
// digest written to dreams/episodes/<session-id>.json prior to a
// semantic dream clustering pass.
type EpisodeDigest struct {
	// SchemaVersion identifies the EpisodeDigest JSON schema version.
	SchemaVersion int `json:"schema_version"`
	// SessionID is the unique identifier of the source session.
	SessionID string `json:"session_id"`
	// Tool names the AI coding harness that produced the transcript.
	Tool string `json:"tool"`
	// StartedAt is the UTC timestamp when the session began.
	StartedAt time.Time `json:"started_at"`
	// DurationSec is the elapsed session duration in whole seconds.
	DurationSec int64 `json:"duration_sec"`
	// Branch is the active git branch recorded for the session, if any.
	Branch string `json:"branch,omitempty"`
	// WrappedUp reports whether the session ran a /ctx-wrap-up ceremony.
	WrappedUp bool `json:"wrapped_up"`
	// FirstUserGoal holds the redacted, untrusted-wrapped preview of the
	// opening user prompt.
	FirstUserGoal string `json:"first_user_goal"`
	// JournalEnrichment attaches optional metadata from a matching
	// .context/journal/*.md frontmatter record when present.
	JournalEnrichment *JournalEnrichment `json:"journal_enrichment,omitempty"`
	// FrictionChains lists multi-failure sequences and mid-session
	// pivots extracted from tool history.
	FrictionChains []FrictionChain `json:"friction_chains,omitempty"`
	// HighChurnFiles lists files edited repeatedly alongside interleaved
	// tool errors.
	HighChurnFiles []ChurnFile `json:"high_churn_files,omitempty"`
	// UserCorrections lists mid-session user turns that redirected or
	// corrected the agent.
	UserCorrections []UserCorrection `json:"user_corrections,omitempty"`
	// VerificationCommands lists green test, build, or lint commands
	// observed resolving session work.
	VerificationCommands []string `json:"verification_commands,omitempty"`
}

// JournalEnrichment carries optional metadata attached from a matching
// .context/journal/*.md frontmatter entry when one exists.
type JournalEnrichment struct {
	// Summary is the enriched human-readable session summary.
	Summary string `json:"summary,omitempty"`
	// Topics lists the enriched topic tags for the session.
	Topics []string `json:"topics,omitempty"`
	// Outcome records the enriched session completion status.
	Outcome string `json:"outcome,omitempty"`
}

// FrictionChain captures a contiguous sequence of tool failures and any
// subsequent pivot or verification step that resolved them.
type FrictionChain struct {
	// Kind classifies the friction sequence (for example, retry_pivot).
	Kind string `json:"kind"`
	// TurnRange holds the inclusive [start, end] turn indices.
	TurnRange [2]int `json:"turn_range"`
	// FailedCalls lists the failing tool invocations in the chain.
	FailedCalls []FailedCall `json:"failed_calls"`
	// PivotAction summarizes the approach or flag change that broke the
	// failure loop, when observed.
	PivotAction string `json:"pivot_action,omitempty"`
	// ResolvedBy records how the chain terminated (for example, exit 0
	// on a later turn), when observed.
	ResolvedBy string `json:"resolved_by,omitempty"`
}

// FailedCall summarizes one failing tool invocation inside a
// FrictionChain.
type FailedCall struct {
	// Tool names the tool or harness surface that failed.
	Tool string `json:"tool"`
	// Summary is a compact redacted description of the invocation.
	Summary string `json:"summary"`
	// ErrorSnippet holds the redacted, rune-truncated, untrusted-wrapped
	// error excerpt.
	ErrorSnippet string `json:"error_snippet"`
}

// ChurnFile records a file that underwent repeated edits interleaved
// with tool errors within a single session.
type ChurnFile struct {
	// Path is the redacted file path (<project>/... or ~/...).
	Path string `json:"path"`
	// Edits is the total number of mutating file edits observed.
	Edits int `json:"edits"`
	// InterleavedErrors counts tool failures occurring between edits to
	// Path.
	InterleavedErrors int `json:"interleaved_errors"`
}

// UserCorrection captures a user turn that redirects or corrects the
// agent mid-session.
type UserCorrection struct {
	// Turn is the 1-based user turn index in the session.
	Turn int `json:"turn"`
	// Snippet holds the redacted, rune-truncated, untrusted-wrapped user
	// message excerpt.
	Snippet string `json:"snippet"`
}

// EpisodeOpts configures path redaction and optional journal lookup
// during deterministic episode digest construction.
type EpisodeOpts struct {
	// ProjectRoot is the absolute path to the project root, replaced
	// with <project> during redaction.
	ProjectRoot string
	// HomeDir is the user home directory, replaced with ~ during
	// redaction.
	HomeDir string
	// Journal holds the journal entries read once per pass for
	// frontmatter enrichment; nil disables enrichment.
	Journal []entity.JournalEntry
}

// EpisodeSyncResult reports the outcome of scanning and syncing
// per-session episode digests prior to a dream pass.
type EpisodeSyncResult struct {
	// ActionableDelta lists newly written or updated episode digest
	// paths that contain actionable friction signals.
	ActionableDelta []string
	// LookbackPaths lists historical friction-bearing episode digest
	// paths surfaced for cross-session clustering.
	LookbackPaths []string
	// CleanStates holds SourceState records for newly scanned sessions
	// with zero actionable signals, persisted even on short-circuit.
	CleanStates []SourceState
	// ProcessedStates holds SourceState records for actionable delta
	// sessions, persisted only after pass validation succeeds.
	ProcessedStates []SourceState
}

// SourceState is the per-idea record the dream tracks across passes
// (persisted in dreams/state.json). It drives the discipline clock:
// re-triage only when the content hash changes.
type SourceState struct {
	// Path is the idea file path, relative to the project root.
	Path string `json:"path"`
	// Hash is the content hash; an unchanged hash means skip re-triage.
	Hash string `json:"hash"`
	// SummaryRef points at the cached summary for this source; it is
	// regenerated when Hash changes.
	SummaryRef string `json:"summary_ref,omitempty"`
	// LastModified is the source file's last-modified time at last triage.
	LastModified time.Time `json:"last_modified"`
	// LastSurfaced is when this source was last shown in a review round.
	LastSurfaced time.Time `json:"last_surfaced,omitempty"`
	// Merit is the attention-ranking score (0..1) feeding ruthless
	// self-rejection — never an autonomous promote threshold.
	Merit float64 `json:"merit"`
	// Status is the lifecycle state of the idea.
	Status cfgDream.SourceStatus `json:"status"`
	// History is the chronological list of dispositions decided for this
	// source's proposals.
	History []LedgerEntry `json:"history,omitempty"`
}

// GuardDecision is the structured result of a guard check: whether a
// write target is allowed and, when refused, a human-readable reason
// sourced from the dream error/text registry (never an inline English
// literal). It is returned by the executor-agnostic guard logic so a
// Claude Code PreToolUse hook and a raw-API tool executor enforce the
// same invariant the same way.
type GuardDecision struct {
	// Allowed reports whether the write target passed the guard.
	Allowed bool
	// Reason explains a refusal (empty when Allowed is true). The text
	// originates from internal/err/dream, so guards carry no inline
	// English string literals.
	Reason string
}

// ApplyResult reports the outcome of applying a decision to a
// proposal: either the disposition was completed and recorded, or it
// is generative (promote, merge, promote-*) and nothing was written or
// recorded until the caller completes it.
type ApplyResult struct {
	// Performed is true when the disposition was applied and recorded
	// (archive, mark-blog, keep, reject, or a completed generative
	// action).
	Performed bool
	// Generative is true when the action needs content written from
	// the full source (promote, merge, promote-*); nothing was written
	// or recorded, and the proposal stays pending.
	Generative bool
	// Action is the action actually recorded (the amended action when
	// the decision amended, otherwise the proposal's action).
	Action cfgDream.ProposalAction
}

// LedgerEntry is one disposition recorded in the append-only ledger
// (dreams/ledger.md). Rejections are recorded too, so dedup-against-seen
// keeps decided proposals from re-surfacing unless the source changes.
type LedgerEntry struct {
	// ProposalID links back to the Proposal this disposition resolved.
	ProposalID string `json:"proposal_id"`
	// Decision is the human's review outcome.
	Decision cfgDream.Decision `json:"decision"`
	// Action is the disposition that was applied (may differ from the
	// proposed action when the decision was amended).
	Action cfgDream.ProposalAction `json:"action"`
	// At is when the disposition was recorded.
	At time.Time `json:"at"`
	// Note is an optional human note captured at decision time.
	Note string `json:"note,omitempty"`
	// PatternKey is the pattern_key of a dreams/episodes/ proposal, so
	// the executor can reuse a decided slug and skip a decided pattern.
	// Ideas entries and ledger lines written before it existed omit it.
	PatternKey string `json:"pattern_key,omitempty"`
}

// toolResultRef binds one ToolResult to its source message index and
// tracks whether it has already been correlated with a ToolUse.
//
// Fields:
//   - msgIdx: 0-based index of the message holding the ToolResult
//   - result: tool result payload from the session transcript
//   - used: true once correlated with a ToolUse block
type toolResultRef struct {
	msgIdx int
	result entity.ToolResult
	used   bool
}

// toolEvent is one chronologically correlated tool invocation and its
// outcome used during deterministic episode extraction.
//
// Fields:
//   - turn: 1-based message index where the tool was invoked
//   - toolName: raw tool name from the ToolUse block
//   - command: extracted shell command string when toolName is a shell
//   - editPaths: redacted target file paths when toolName is an edit
//   - rawSummary: fallback compact invocation description for other tools
//   - isError: true when the correlated ToolResult reported a failure
//   - errText: raw error text from the correlated ToolResult
type toolEvent struct {
	turn       int
	toolName   string
	command    string
	editPaths  []string
	rawSummary string
	isError    bool
	errText    string
}

// frictionWindow tracks an open sequence of related non-probe tool
// failures until a resolving command passes or the session ends.
//
// Fields:
//   - startTurn: 1-based turn index of the first failure in the window
//   - lastTurn: 1-based turn index of the most recent failure
//   - failedCalls: bounded list of failing call summaries in order
//   - editsBetween: count of non-error edit calls seen while open
//   - firstFailCmd: raw shell command of the initial failing call
//   - lastFailCmd: raw shell command of the most recent failing call
//   - failEditPaths: redacted paths touched by failing edit calls
type frictionWindow struct {
	startTurn     int
	lastTurn      int
	failedCalls   []FailedCall
	editsBetween  int
	firstFailCmd  string
	lastFailCmd   string
	failEditPaths map[string]bool
}

// fileChurnState tracks edit frequency and interleaved non-probe error
// counts for a single redacted file path within one session.
//
// Fields:
//   - edits: total non-error edit calls targeting the file
//   - interleavedErrors: non-probe errors committed between edits
//   - pendingErrors: non-probe errors seen since the most recent edit
type fileChurnState struct {
	edits             int
	interleavedErrors int
	pendingErrors     int
}

// episodeCandidate pairs a discovered session with its normalized
// episode path metadata and fingerprint for delta selection.
//
// Fields:
//   - sess: parsed conversation session
//   - relKey: project-relative POSIX path dreams/episodes/<id>.json
//   - absTarget: absolute on-disk target path for the digest JSON
//   - modTime: source modification timestamp used for quiet-window and
//     sorting checks
//   - fingerprint: SHA-256 fingerprint compared against dreams/state.json
type episodeCandidate struct {
	sess        *entity.Session
	relKey      string
	absTarget   string
	modTime     time.Time
	fingerprint string
}

// episodeHistoryEntry pairs an existing on-disk episode digest key
// with its modification time for newest-first lookback sorting.
//
// Fields:
//   - relKey: project-relative POSIX path dreams/episodes/<name>.json
//   - modTime: on-disk modification time of the digest file
type episodeHistoryEntry struct {
	relKey  string
	modTime time.Time
}

// sessionIndex is the decoded dreams/sessions-index.json: the files
// under the transcript directories that held no session of this
// project when they were last scanned, so session discovery can skip
// them while they stay unchanged.
//
// Fields:
//   - Version: cfgDream.SessionIndexVersion when written
//   - Project: hash of the project root and its git origin; another
//     value discards the index
//   - Files: size and mtime per file, keyed by a hash of its path
type sessionIndex struct {
	Version int                    `json:"version"`
	Project string                 `json:"project"`
	Files   map[string]indexedFile `json:"files"`
}

// indexedFile is the size and modification time a transcript file had
// when it was last parsed.
//
// Fields:
//   - Size: file size in bytes
//   - ModTimeNs: modification time in Unix nanoseconds
type indexedFile struct {
	Size      int64 `json:"size"`
	ModTimeNs int64 `json:"mod_time_ns"`
}
