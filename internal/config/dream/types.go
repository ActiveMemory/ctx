//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package dream

// Mode is an execution mode for a dream pass. v1 builds only
// discipline; creative is sketched and deferred.
type Mode = string

// Source selects which raw inputs a dream pass consolidates (ideas,
// sessions, or all).
type Source = string

// ProposalStatus is the observed classification the dream assigns to
// an idea or session cluster during triage.
type ProposalStatus = string

// Proposal status constants — what the dream observed about an idea
// or recurring session pattern.
const (
	// StatusImplemented means the idea is already realized in code/specs
	// (the dream cites the commit or spec as evidence).
	StatusImplemented ProposalStatus = "implemented"
	// StatusDuplicate means the idea restates a near-neighbor already
	// captured elsewhere (the dream cites the neighbor).
	StatusDuplicate ProposalStatus = "duplicate"
	// StatusMeritorious means the idea is still live and worth keeping
	// or acting on.
	StatusMeritorious ProposalStatus = "meritorious"
	// StatusSidenote means the idea is a throwaway aside with little
	// standalone merit.
	StatusSidenote ProposalStatus = "sidenote"
	// StatusBlogCandidate means the idea reads as publishable material.
	StatusBlogCandidate ProposalStatus = "blog-candidate"
	// StatusRecurringTrap means a repeated session dead end or error
	// pattern with a verified pivot resolution.
	StatusRecurringTrap ProposalStatus = "recurring-trap"
	// StatusRecurringWorkflow means a repeated multi-step session
	// procedure paired with deterministic verification commands.
	StatusRecurringWorkflow ProposalStatus = "recurring-workflow"
	// StatusToolingGap means chronic agent friction rooted in a
	// misleading CLI flag, missing linter rule, or code defect.
	StatusToolingGap ProposalStatus = "tooling-gap"
)

// ProposalAction is the disposition the dream recommends for a
// proposal.
type ProposalAction = string

// Proposal action constants — the recommended disposition. Mechanical
// actions (archive, mark-blog, keep) apply with no LLM cost; generative
// actions (merge, promote, promote-*) hand off to the agent reading the
// full source after human acceptance.
const (
	// ActionArchive moves the idea to ideas/done/ (reversible by relocation).
	ActionArchive ProposalAction = "archive"
	// ActionMerge folds the idea into another (destructive: backup first).
	ActionMerge ProposalAction = "merge"
	// ActionPromote drafts specs/<name>.md from the full source — the one
	// sanctioned declassification across the don't-leak boundary.
	ActionPromote ProposalAction = "promote"
	// ActionMarkBlog tags the idea as blog material in place.
	ActionMarkBlog ProposalAction = "mark-blog"
	// ActionKeep leaves the idea untouched.
	ActionKeep ProposalAction = "keep"
	// ActionPromoteLearning routes an accepted session trap to
	// LEARNINGS.md via ctx learning add.
	ActionPromoteLearning ProposalAction = "promote-learning"
	// ActionPromoteConvention routes an accepted session convention to
	// CONVENTIONS.md via ctx convention add.
	ActionPromoteConvention ProposalAction = "promote-convention"
	// ActionPromoteDecision routes an accepted architectural rationale
	// to DECISIONS.md via ctx decision add.
	ActionPromoteDecision ProposalAction = "promote-decision"
	// ActionPromoteSkill routes an accepted multi-step workflow to a
	// project-local SKILL.md written by /ctx-serendipity.
	ActionPromoteSkill ProposalAction = "promote-skill"
	// ActionPromoteTask routes an accepted tooling or code gap to
	// TASKS.md via ctx task add.
	ActionPromoteTask ProposalAction = "promote-task"
)

// Confidence is the dream's self-assessed confidence in a proposal,
// driving attention triage during review.
type Confidence = string

// Confidence level constants.
const (
	// ConfidenceHigh is a high-confidence proposal.
	ConfidenceHigh Confidence = "high"
	// ConfidenceMed is a medium-confidence proposal.
	ConfidenceMed Confidence = "med"
	// ConfidenceLow is a low-confidence proposal.
	ConfidenceLow Confidence = "low"
)

// SourceStatus is the lifecycle state of a triaged idea, tracked in the
// per-source state record.
type SourceStatus = string

// Source status constants.
const (
	// SourceActive means the idea is live and eligible for triage.
	SourceActive SourceStatus = "active"
	// SourceArchived means the idea was moved to ideas/done/.
	SourceArchived SourceStatus = "archived"
	// SourcePromoted means the idea was drafted into specs/.
	SourcePromoted SourceStatus = "promoted"
	// SourceMerged means the idea was folded into another.
	SourceMerged SourceStatus = "merged"
)

// Decision is the human's disposition recorded in the ledger during a
// serendipity review.
type Decision = string

// Ledger decision constants — every review outcome, including rejections,
// so dedup-against-seen keeps decided items from re-surfacing.
const (
	// DecisionAccepted means the human accepted the proposed action.
	DecisionAccepted Decision = "accepted"
	// DecisionRejected means the human rejected the proposal; it is not
	// re-surfaced unless the source content changes.
	DecisionRejected Decision = "rejected"
	// DecisionAmended means the human changed the action before applying.
	DecisionAmended Decision = "amended"
	// DecisionSkipped means the human deferred; the proposal may re-surface.
	DecisionSkipped Decision = "skipped"
)

// Notebook file names within the gitignored dreams/ directory.
const (
	// FileState is the per-source state record file under dreams/.
	FileState = "state.json"
	// FileLedger is the append-only disposition ledger under dreams/.
	FileLedger = "ledger.md"
	// FileSessionIndex is the session-discovery cache under dreams/:
	// files under the transcript directories that held no session of
	// this project, keyed by a hash of their path, with the size and
	// mtime they had then.
	FileSessionIndex = "sessions-index.json"
)

// Proposal field labels used in validation diagnostics — the field
// name plus the offending value form an invalid-proposal reason.
const (
	// FieldID labels the ID field in a validation reason.
	FieldID = "id"
	// FieldStatus labels the Status field in a validation reason.
	FieldStatus = "status"
	// FieldAction labels the Action field in a validation reason.
	FieldAction = "action"
	// FieldConfidence labels the Confidence field in a validation
	// reason.
	FieldConfidence = "confidence"
	// FieldEvidence labels the Evidence field in a validation reason.
	FieldEvidence = "evidence"
	// FieldTargets labels the Targets field in a validation reason.
	FieldTargets = "targets"
	// FieldPatternKey labels the PatternKey field in a validation
	// reason.
	FieldPatternKey = "pattern_key"
)

// ReasonUnknownValue is the format for an invalid-proposal reason:
// "<field> has unknown value %q". The field label and the offending
// value are filled by the validator.
const ReasonUnknownValue = "%s has unknown value %q"

// ReasonMissing is the format for an invalid-proposal reason when a
// required, provenance-bearing field is absent: "<field> is required".
// The field label is filled by the validator.
const ReasonMissing = "%s is required"

// ReasonSessionThreshold is the invalid-proposal reason for an
// episode proposal below the session threshold. The distinct-session
// minimum is filled by the validator.
const ReasonSessionThreshold = "needs %d distinct sessions or one " +
	"unwrapped session with a high-cost pivot chain"

// JSONIndent is the indent unit used when encoding the state file as
// human-readable JSON (the notebook is meant to be inspectable).
const JSONIndent = "  "
