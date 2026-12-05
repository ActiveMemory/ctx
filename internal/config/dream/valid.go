//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package dream

// KnownSources enumerates every valid Source scope accepted by ctx
// dream (--source and dream.source).
var KnownSources = []Source{
	SourceAll,
	SourceIdeas,
	SourceSessions,
}

// KnownStatuses enumerates every valid ProposalStatus. It is the
// single source of truth a validator checks an observed classification
// against, and it keeps every status constant referenced from
// production code.
var KnownStatuses = []ProposalStatus{
	StatusImplemented,
	StatusDuplicate,
	StatusMeritorious,
	StatusSidenote,
	StatusBlogCandidate,
	StatusRecurringTrap,
	StatusRecurringWorkflow,
	StatusToolingGap,
}

// KnownActions enumerates every valid ProposalAction. Callers also
// match generative promotion actions directly; listing every action
// here keeps all action constants referenced from production code.
var KnownActions = []ProposalAction{
	ActionArchive,
	ActionMerge,
	ActionPromote,
	ActionMarkBlog,
	ActionKeep,
	ActionPromoteLearning,
	ActionPromoteConvention,
	ActionPromoteDecision,
	ActionPromoteSkill,
	ActionPromoteTask,
}

// KnownConfidences enumerates every valid Confidence level.
var KnownConfidences = []Confidence{
	ConfidenceHigh,
	ConfidenceMed,
	ConfidenceLow,
}

// KnownSourceStatuses enumerates every valid SourceStatus lifecycle
// state a per-source record may hold.
var KnownSourceStatuses = []SourceStatus{
	SourceActive,
	SourceArchived,
	SourcePromoted,
	SourceMerged,
}

// KnownDecisions enumerates every valid review Decision recorded in the
// ledger, including rejections and skips so dedup-against-seen has the
// full vocabulary.
var KnownDecisions = []Decision{
	DecisionAccepted,
	DecisionRejected,
	DecisionAmended,
	DecisionSkipped,
}
