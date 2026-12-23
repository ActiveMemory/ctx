//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package dream

import (
	cfgFile "github.com/ActiveMemory/ctx/internal/config/file"
	cfgTime "github.com/ActiveMemory/ctx/internal/config/time"
	cfgToken "github.com/ActiveMemory/ctx/internal/config/token"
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
	// session traces. Opt-in: reads local AI session transcripts for
	// this project and hands redacted digests to the executor.
	SourceAll Source = "all"
	// SourceIdeas restricts the pass to ideas/ files (v1 behavior and
	// the default).
	SourceIdeas Source = "ideas"
	// SourceSessions restricts the pass to project session traces.
	// Opt-in: reads local AI session transcripts for this project and
	// hands redacted digests to the executor.
	SourceSessions Source = "sessions"
	// DefaultSource is the default source scope when neither flag nor
	// rc supplies a value: ideas-only; session transcripts are read
	// only when --source or dream.source names sessions or all.
	DefaultSource = SourceIdeas
)

// Numeric defaults for a dream pass when neither flag nor rc
// supplies a value.
const (
	// DefaultMax is the default ceiling on new or changed sources
	// (ideas/ files plus sessions) processed per pass.
	DefaultMax = 50
	// DefaultLookback is the default ceiling on historical
	// friction-bearing episode digests surfaced for clustering.
	DefaultLookback = 50
	// DefaultBudget is the default step/token budget for a pass.
	DefaultBudget = 30
	// DefaultQuietMinutes is the default activity quiet window the
	// trigger gate honors.
	DefaultQuietMinutes = 60
	// DefaultRetentionDays is the default number of days a run
	// directory, episode digest, or completion draft is kept before a
	// pass prunes it.
	DefaultRetentionDays = 30
)

// ArgDream is the dream subcommand token when re-execing ctx to
// run a pass as a detached process.
const ArgDream = "dream"

// Notebook artifacts and layout names within the gitignored
// dreams/ directory.
const (
	// FileLock is the lock file under dreams/ that serializes passes.
	// A pass holds an OS lock on it (flock on Unix, an unshared open
	// on Windows) that the OS drops if the pass dies; the file stays.
	FileLock = ".lock"
	// FileFailed is the failmark a fail-loud pass leaves under
	// dreams/ when the pass fails; the next successful pass removes it.
	FileFailed = ".failed"
	// FileProposals is the proposals file the executor writes into a
	// per-run dreams/<ts>/ directory.
	FileProposals = "proposals.json"
	// FileInvalidProposals keeps the proposals a pass dropped as
	// invalid, beside proposals.json in the same run directory.
	FileInvalidProposals = "proposals.invalid.json"
	// DirFailedRuns is the subdirectory under dreams/ that a failed
	// pass moves its run directory into (dreams/failed/<ts>/), out of
	// review's reach.
	DirFailedRuns = "failed"
	// DirStaging is the subdirectory under dreams/ where a pass
	// stages its run (dreams/staging/<ts>/) until validation
	// publishes it as dreams/<ts>/.
	DirStaging = "staging"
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
	// DirDrafts is the subdirectory under dreams/ where
	// /ctx-serendipity writes the entry draft (<id>.json) that
	// completes a generative accept; prune expires stale drafts.
	DirDrafts = "drafts"
	// EpisodeSchemaVersion is the current schema_version written into
	// dreams/episodes/<session-id>.json.
	EpisodeSchemaVersion = 1
	// SessionIndexVersion is the version written into
	// dreams/sessions-index.json; an index with another version is
	// discarded and rebuilt. Bump it when the index format or the rule
	// for which transcripts it records changes.
	SessionIndexVersion = 1
	// ProposalIDHexLen is the hex prefix length of every proposal ID
	// ctx dream assigns.
	ProposalIDHexLen = 16
	// MaxSnippetBytes is the UTF-8 rune-safe byte ceiling applied to
	// every redacted episode excerpt (goal, commands, tool error
	// snippets, user corrections).
	MaxSnippetBytes = 512
	// SnippetElision joins the kept head and tail of an excerpt longer
	// than MaxSnippetBytes, so a failure verdict at the end of tool
	// output (Go FAIL lines, Python exceptions) survives.
	SnippetElision = cfgToken.NewlineLF + cfgToken.Ellipsis +
		cfgToken.NewlineLF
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
	// ExecutorToolsFlag sets the only built-in tools the reference
	// executor has.
	ExecutorToolsFlag = "--tools"
	// ExecutorTools is the executor's whole toolset: Read, Grep, and
	// Glob to ground proposals, Write for proposals.json. There is no
	// shell, web, MCP, or skill tool.
	ExecutorTools = "Read,Grep,Glob,Write"
	// ExecutorPermissionModeFlag selects the executor's permission
	// mode.
	ExecutorPermissionModeFlag = "--permission-mode"
	// ExecutorPermissionMode denies every tool call that is not
	// pre-approved, whatever defaultMode the user's settings name.
	ExecutorPermissionMode = "dontAsk"
	// ExecutorAllowedToolsFlag pre-approves tool calls that match a
	// permission rule.
	ExecutorAllowedToolsFlag = "--allowedTools"
	// ExecutorWriteRule pre-approves writes inside the pass's staging
	// directory only (an Edit rule also covers Write). The argument is
	// dreams/staging/<ts> relative to the project root, the executor's
	// working directory, with forward slashes on every OS.
	ExecutorWriteRule = "Edit(./%s/**)"
	// ExecutorStrictMCPFlag loads only the MCP servers --mcp-config
	// names; the pass names none, so the executor gets no MCP tools.
	ExecutorStrictMCPFlag = "--strict-mcp-config"
	// SkillName is the embedded skill whose SKILL.md the pass stages
	// into the run directory for the executor to follow.
	SkillName = "ctx-dream"
	// PromptListNone renders an empty source delta or lookback list in
	// ExecutorPromptTemplate so the executor sees an explicit empty set.
	PromptListNone = "none"
	// ExecutorPromptPrefix opens every executor prompt the dream has
	// sent since v1. Phase A uses it to recognize the dream's own
	// executor sessions in the session history.
	ExecutorPromptPrefix = "Run the ctx-dream skill "
	// ExecutorPromptTemplate instructs the executor to follow the
	// staged ctx-dream skill with the v2 pass parameters, delta/lookback
	// file lists, and notebook paths.
	// Order: staged SKILL.md path, mode, source, max, lookback, budget,
	// ideas dir, ideas delta, episodes dir, episode delta, episode
	// lookback, run dir.
	ExecutorPromptTemplate = ExecutorPromptPrefix + "at %s in %s mode " +
		"(source=%s, max=%d, lookback=%d, budget=%d). " +
		"Ideas directory: %s (delta: %s). " +
		"Episode digests directory: %s (delta: %s; historical " +
		"lookback: %s). " +
		"Write provenance-bearing proposals only into %s. " +
		"Never touch canonical memory."
)
