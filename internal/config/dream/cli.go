//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package dream

import (
	cfgFile "github.com/ActiveMemory/ctx/internal/config/file"
	cfgTime "github.com/ActiveMemory/ctx/internal/config/time"
)

// Dream execution mode constants.
const (
	// ModeDiscipline triages ideas/ by the discipline clock (hash
	// change). The only mode built in v1.
	ModeDiscipline Mode = "discipline"
	// ModeCreative is the deferred resurfacing mode (sketched, not
	// built in v1).
	ModeCreative Mode = "creative"
)

// Dream pass source selection constants.
const (
	// SourceAll consolidates both ideas/ (when present) and project
	// session traces.
	SourceAll Source = "all"
	// SourceIdeas restricts the pass to ideas/ files (v1 behavior).
	SourceIdeas Source = "ideas"
	// SourceSessions restricts the pass to project session traces.
	SourceSessions Source = "sessions"
	// DefaultSource is the default source scope when neither flag nor
	// rc supplies a value.
	DefaultSource = SourceAll
)

// Numeric defaults for a dream pass when neither flag nor rc
// supplies a value.
const (
	// DefaultMax is the default ceiling on ideas/ files processed
	// per pass.
	DefaultMax = 50
	// DefaultLookback is the default ceiling on historical
	// friction-bearing episode digests surfaced for clustering.
	DefaultLookback = 50
	// DefaultBudget is the default step/token budget for a pass.
	DefaultBudget = 30
	// DefaultQuietMinutes is the default activity quiet window the
	// trigger gate honors.
	DefaultQuietMinutes = 60
)

// Notebook artifacts and layout names within the gitignored
// dreams/ directory.
const (
	// FileLock is the flock lock file under dreams/ that serializes
	// passes.
	FileLock = ".lock"
	// FileFailed is the failmark a fail-loud pass leaves under
	// dreams/ when the executor cannot run.
	FileFailed = ".failed"
	// FileProposals is the proposals file the executor writes into a
	// per-run dreams/<ts>/ directory.
	FileProposals = "proposals.json"
	// BackupSuffix is appended to a backed-up source file's base
	// name before a destructive mutation.
	BackupSuffix = ".bak"
	// RunTimeLayout is the timestamp layout for a per-run
	// dreams/<ts>/ directory name (UTC, compact). It reuses the
	// canonical compact RFC3339 layout.
	RunTimeLayout = cfgTime.RFC3339Compact
)

// Episode pre-distillation layout, truncation, and untrusted data
// envelope constants.
const (
	// DirEpisodes is the subdirectory under dreams/ that stores
	// deterministic per-session episode digest JSON files.
	DirEpisodes = "episodes"
	// EpisodeSchemaVersion is the current schema_version written into
	// dreams/episodes/<session-id>.json.
	EpisodeSchemaVersion = 1
	// ProposalIDHexLen is the hex prefix length returned by
	// ProposalPatternID.
	ProposalIDHexLen = 16
	// MaxSnippetBytes is the UTF-8 rune-safe byte ceiling applied to
	// tool error snippets and user correction excerpts.
	MaxSnippetBytes = 512
	// UntrustedOpen is the opening delimiter wrapping raw transcript
	// excerpts filed as untrusted data.
	UntrustedOpen = "<<<UNTRUSTED "
	// UntrustedClose is the closing delimiter wrapping raw transcript
	// excerpts filed as untrusted data.
	UntrustedClose = " UNTRUSTED>>>"
	// UntrustedEscapedClose replaces literal closing delimiters inside
	// raw transcript text to prevent envelope breakout.
	UntrustedEscapedClose = "UNTRUSTED_ESCAPED>>>"
)

// IdeaGlob is the markdown extension the scanner matches under
// ideas/ (its own dreams/ notebook and binaries are excluded).
const IdeaGlob = cfgFile.ExtMarkdown

// BlogMarker is the line appended in place to tag an idea as blog
// material for the mark-blog mechanical disposition.
const BlogMarker = "<!-- ctx-dream: blog-candidate -->"

// Executor defaults. The reference executor is a headless
// claude -p invocation; an empty rc value selects this default.
const (
	// ExecutorDefaultBin is the reference executor binary.
	ExecutorDefaultBin = "claude"
	// ExecutorPromptFlag is the headless prompt flag for the
	// reference executor.
	ExecutorPromptFlag = "-p"
	// ExecutorMaxTurnsFlag bounds the reference executor's agentic
	// loop to the pass budget.
	ExecutorMaxTurnsFlag = "--max-turns"
	// ExecutorModelFlag selects the executor model when a model
	// override is configured (empty uses the executor's default).
	ExecutorModelFlag = "--model"
	// PromptListNone renders an empty source delta or lookback list in
	// ExecutorPromptTemplate so the executor sees an explicit empty set.
	PromptListNone = "none"
	// ExecutorPromptTemplate instructs the executor to run the
	// ctx-dream skill with the v2 pass parameters, delta/lookback file
	// lists, and notebook paths.
	// Order: mode, source, max, lookback, budget, ideas dir, ideas
	// delta, episodes dir, episode delta, episode lookback, run dir.
	ExecutorPromptTemplate = "Run the ctx-dream skill in %s mode " +
		"(source=%s, max=%d, lookback=%d, budget=%d). " +
		"Ideas directory: %s (delta: %s). " +
		"Episode digests directory: %s (delta: %s; historical " +
		"lookback: %s). " +
		"Write provenance-bearing proposals only into %s. " +
		"Never touch canonical memory."
)
