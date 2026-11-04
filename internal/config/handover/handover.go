//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package handover

// Subdir is the per-session handover artifact subdirectory
// under `.context/`. Files inside are named
// `<TS>-<slug>.md` so concurrent agent runs never overwrite
// each other.
const Subdir = "handovers"

// Section header constants used when composing the handover
// markdown body. These are structural identifiers, not
// localizable prose: the read side matches them exactly.
const (
	// SectionSummary headers the past-tense session summary.
	SectionSummary = "## Summary"
	// SectionFacts headers the established facts separated
	// from unverified assumptions.
	SectionFacts = "## Established facts"
	// SectionVerified headers the applied changes and
	// verification outcomes.
	SectionVerified = "## Applied changes and verification"
	// SectionDeadEnds headers the failed approaches that must
	// not be repeated.
	SectionDeadEnds = "## Dead ends"
	// SectionNext headers the future-tense first action for
	// the next session.
	SectionNext = "## Next session"
	// SectionHighlights headers the optional highlights list.
	SectionHighlights = "## Highlights"
	// SectionOpenQuestions headers the optional
	// open-questions list.
	SectionOpenQuestions = "## Open questions"
	// SectionFoldedCloseouts headers the auto-generated list
	// of closeouts folded into the new handover.
	SectionFoldedCloseouts = "## Folded closeouts"
)

// BriefSections lists the execution-brief section headers in
// the order they keep their share when the latest handover is
// fitted into a small budget: the first is dropped last.
var BriefSections = []string{
	SectionNext,
	SectionDeadEnds,
	SectionSummary,
	SectionFacts,
	SectionVerified,
}

// Sections lists every section header ctx handover write emits.
// In an older or hand-edited handover, ctx agent ends a code fence
// that no later line closes before the first of them inside it, so
// a pasted log left open does not hide the sections after it. A
// fence closed later keeps them as code.
var Sections = []string{
	SectionSummary,
	SectionFacts,
	SectionVerified,
	SectionDeadEnds,
	SectionNext,
	SectionHighlights,
	SectionOpenQuestions,
	SectionFoldedCloseouts,
}

// BranchDetached is the literal branch label written into
// handovers when git HEAD is not on a symbolic ref.
const BranchDetached = "detached"

// DefaultSlug is the fallback slug for titles that reduce to
// an empty string after kebab-case normalisation.
const DefaultSlug = "handover"

// FoldEntryPrefix is the marker that opens each `## Folded
// closeouts` list item.
const FoldEntryPrefix = "- `"

// FoldEntryModePrefix opens the metadata section in a folded
// entry by closing the filename backtick and introducing the
// mode field with a colon.
const FoldEntryModePrefix = "`: mode="

// FoldEntryModeAttrPrefix opens the optional pass-mode field
// in a folded entry's metadata section.
const FoldEntryModeAttrPrefix = ", pass-mode="

// FoldEntryGeneratedAtPrefix opens the generated-at timestamp
// in a folded entry's metadata section.
const FoldEntryGeneratedAtPrefix = ", generated-at="
