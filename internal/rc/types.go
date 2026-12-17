//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package rc

import cfgMemory "github.com/ActiveMemory/ctx/internal/config/memory"

// CtxRC represents the configuration from the .ctxrc file.
//
// Fields:
//   - TokenBudget: Default token budget for context assembly (default 8000)
//   - PriorityOrder: Custom file loading priority order
//   - AutoArchive: Whether to auto-archive completed tasks (default true)
//   - ArchiveAfterDays: Days before archiving completed tasks (default 7)
//   - ScratchpadEncrypt: Whether to encrypt the scratchpad (default true)
//   - InjectionTokenWarn: Token threshold for oversize
//     injection warning (default 15000, 0 = disabled)
//   - ContextWindow: Context window size in tokens for
//     usage reporting (default 200000). No-op for Claude
//     Code users: auto-detected from settings.json.
//     Only needed for non-Claude AI tools.
//   - BillingTokenWarn: Absolute token threshold for
//     billing nudge (default 0 = disabled). When set,
//     a one-shot VERBATIM warning fires the first time
//     session tokens exceed this value. Useful for Claude
//     Pro users with 1M context where tokens beyond the
//     included allowance incur extra cost.
//   - EoCCThresholdTokens: Token threshold for the
//     End-of-Conversation Compaction (EoCC) nudge, Claude Code
//     only (reads the session transcript); the nudge asks for an
//     execution brief, and the next session resumes from it with
//     /ctx-remember (or agent_include_handover). Default 0 =
//     disabled; skipped, and logged, if the session starts at or
//     above it; re-arms after usage drops back under it (for
//     example after /compact)
//   - EventLog: Whether to log hook events locally
//     (default false)
//   - KeyRotationDays: Days before encryption key
//     rotation nudge (default 90)
//   - TaskNudgeInterval: Edit/Write calls between task
//     completion nudges (default 5, 0 = disabled)
//   - KeyPathOverride: Explicit encryption key file
//     path (default: auto-resolved)
//   - SessionPrefixes: Recognized session header
//     prefixes for Markdown parser (default: Session:)
//   - StaleAgeDays: Days before a context file is
//     flagged as stale by drift detection
//     (default 30, 0 = disabled)
//   - FreshnessFiles: Files to track for
//     technology-dependent constant staleness (opt-in)
//   - CompanionCheck: Check companion tool availability
//     during /ctx-remember (default true)
//   - ClassifyRules: Custom keyword rules for memory
//     entry classification (overrides defaults when set)
//   - SpecSignalWords: Terms that trigger a spec nudge
//     when adding tasks (overrides defaults when set)
//   - SpecNudgeMinLen: Task content length threshold
//     for spec nudge (default 150)
//   - Placeholders: Extra placeholder strings rejected by
//     `ctx decision add` / `ctx learning add` body-flag
//     validators. EXTEND semantics — appended to the
//     shipped defaults (loaded from
//     `internal/assets/i18n/placeholders/en.yaml`)
//     rather than replacing them. Useful for project
//     vocabulary like Tarzan Turkish ("iptal",
//     "yapılacak") where the user wants the shipped
//     English list to keep applying.
//   - Tool: Active AI tool identifier (e.g., claude,
//     cursor, cline, kiro, codex, agy)
//   - Steering: Steering layer configuration overrides
//   - Hooks: Hook system configuration overrides
//   - ProvenanceRequired: Per-project relaxation of
//     provenance flags for ctx add (default: all required)
//   - AutoPruneDays: Days after which session state files
//     are eligible for auto-pruning during context load
//     (default 7; zero or negative means "unset" → default)
//   - AgentCooldownMinutes: Minutes to suppress repeated
//     `ctx agent` context packet emissions. Pointer type
//     distinguishes unset (nil → default 10) from an explicit
//     0, which disables the cooldown (matches `--cooldown 0`).
//   - AgentIncludeHandover: Whether `ctx agent` includes the
//     newest handover from .context/handovers/ when
//     --include-handover is not given (default false)
//   - TaskBudgetPct: Fraction of the token budget allocated
//     to tasks in the agent context packet. Pointer type: nil
//     → default 0.40; an explicit 0 zeroes the section;
//     values clamp to [0, 1].
//   - ConventionBudgetPct: Fraction of the token budget
//     allocated to conventions in the agent context packet.
//     Pointer type: nil → default 0.20; explicit 0 zeroes the
//     section; values clamp to [0, 1].
//   - TitleSlugMaxLen: Maximum character length for
//     title-derived slugs used in journal filenames
//     (default 50; zero or negative means "unset" → default)
//   - RecallListLimit: Default number of sessions listed by
//     `ctx journal source` when --limit is omitted
//     (default 20; zero or negative means "unset" → default)
type CtxRC struct {
	Profile              string                   `yaml:"profile"`
	Tool                 string                   `yaml:"tool"`
	TokenBudget          int                      `yaml:"token_budget"`
	PriorityOrder        []string                 `yaml:"priority_order"`
	AutoArchive          bool                     `yaml:"auto_archive"`
	ArchiveAfterDays     int                      `yaml:"archive_after_days"`
	ScratchpadEncrypt    *bool                    `yaml:"scratchpad_encrypt"`
	EntryCountLearnings  int                      `yaml:"entry_count_learnings"`
	EntryCountDecisions  int                      `yaml:"entry_count_decisions"`
	ConventionSections   int                      `yaml:"convention_section_count"`
	ThemePageByteCeiling int                      `yaml:"theme_page_byte_ceiling"`
	InjectionTokenWarn   int                      `yaml:"injection_token_warn"`
	ContextWindow        int                      `yaml:"context_window"`
	BillingTokenWarn     int                      `yaml:"billing_token_warn"`
	EoCCThresholdTokens  int                      `yaml:"eocc_threshold_tokens"`
	EventLog             bool                     `yaml:"event_log"`
	KeyRotationDays      int                      `yaml:"key_rotation_days"`
	TaskNudgeInterval    int                      `yaml:"task_nudge_interval"`
	KeyPathOverride      string                   `yaml:"key_path"`
	StaleAgeDays         int                      `yaml:"stale_age_days"`
	SessionPrefixes      []string                 `yaml:"session_prefixes"`
	FreshnessFiles       []FreshnessFile          `yaml:"freshness_files"`
	CompanionCheck       *bool                    `yaml:"companion_check"`
	ClassifyRules        []cfgMemory.ClassifyRule `yaml:"classify_rules"`
	SpecSignalWords      []string                 `yaml:"spec_signal_words"`
	SpecNudgeMinLen      int                      `yaml:"spec_nudge_min_len"`
	Placeholders         []string                 `yaml:"placeholders"`
	Notify               *NotifyConfig            `yaml:"notify"`
	Steering             *SteeringRC              `yaml:"steering"`
	Hooks                *HooksRC                 `yaml:"hooks"`
	Statusline           *StatuslineRC            `yaml:"statusline"`
	ProvenanceRequired   *ProvenanceConfig        `yaml:"provenance_required"`
	Dream                *DreamRC                 `yaml:"dream"`
	AutoPruneDays        int                      `yaml:"auto_prune_days"`
	AgentCooldownMinutes *int                     `yaml:"agent_cooldown_minutes"`
	AgentIncludeHandover bool                     `yaml:"agent_include_handover"`
	TaskBudgetPct        *float64                 `yaml:"task_budget_pct"`
	ConventionBudgetPct  *float64                 `yaml:"convention_budget_pct"`
	TitleSlugMaxLen      int                      `yaml:"title_slug_max_len"`
	RecallListLimit      int                      `yaml:"recall_list_limit"`
}

// StatuslineRC holds status line configuration from .ctxrc.
//
// The status line is informational only: it renders model, context
// usage, and session cost from the payload Claude Code provides.
// There is deliberately no cost gating or model-switch nudging
// (see specs/statusline.md, Decisions).
//
// Fields:
//   - Enabled: Whether ctx init deploys (and keeps) the statusLine
//     entry in .claude/settings.local.json (default true). Pointer
//     type distinguishes unset (nil → true) from explicit false.
//   - ShowCost: Whether the $ segment is rendered (default true).
//     Disable for screen-sharing or recorded demos.
type StatuslineRC struct {
	Enabled  *bool `yaml:"enabled"`
	ShowCost *bool `yaml:"show_cost"`
}

// DreamRC holds the ctx-dream configuration from .ctxrc. The dream is
// opt-in: nothing runs until Enabled is set true and the cron entry is
// installed. An empty Executor selects the reference claude -p
// invocation.
//
// Fields:
//   - Enabled: master switch (default false; dream is opt-in)
//   - Mode: execution mode (default "discipline"; "creative" deferred)
//   - Source: source scope for a pass: "ideas" (default), "sessions",
//     or "all"; sessions and all opt in to reading local session
//     transcripts
//   - Lookback: ceiling on historical friction-bearing episode digests
//     surfaced for clustering (default 50)
//   - Max: ceiling on new or changed sources processed per pass
//     (ideas/ plus sessions; default 50)
//   - Cadence: cron schedule string (e.g. "30 2 * * *")
//   - QuietMinutes: activity quiet window the trigger gate honors
//     (default 60)
//   - RetentionDays: days a run directory, episode digest, or
//     completion draft is kept before a pass prunes it (default 30)
//   - Model: executor model override (empty = session default)
//   - Budget: step/token budget for a pass (default from config/dream)
//   - Executor: executor binary (empty = the claude -p reference
//     invocation); a custom binary receives the same arguments
type DreamRC struct {
	Enabled       bool   `yaml:"enabled"`
	Mode          string `yaml:"mode"`
	Source        string `yaml:"source"`
	Lookback      int    `yaml:"lookback"`
	Max           int    `yaml:"max"`
	Cadence       string `yaml:"cadence"`
	QuietMinutes  int    `yaml:"quiet_minutes"`
	RetentionDays int    `yaml:"retention_days"`
	Model         string `yaml:"model"`
	Budget        int    `yaml:"budget"`
	Executor      string `yaml:"executor"`
}

// ProvenanceConfig controls which provenance flags are
// required when adding tasks, decisions, and learnings.
// Default: all three required. Set individual fields to
// false to relax per-project.
//
// Fields:
//   - SessionID: Require --session-id (default true)
//   - Branch: Require --branch (default true)
//   - Commit: Require --commit (default true)
type ProvenanceConfig struct {
	SessionID *bool `yaml:"session_id"`
	Branch    *bool `yaml:"branch"`
	Commit    *bool `yaml:"commit"`
}

// FreshnessFile describes a source file containing technology-dependent
// constants that should be periodically reviewed.
//
// Fields:
//   - Path: File path relative to the project root
//   - Desc: Summary of what constants live in the file
//   - ReviewURL: Optional URL to check against when
//     reviewing (e.g., vendor docs)
type FreshnessFile struct {
	Path      string `yaml:"path"`
	Desc      string `yaml:"desc"`
	ReviewURL string `yaml:"review_url"`
}

// NotifyConfig holds webhook notification settings.
//
// KeyRotationDays is deprecated here; use the top-level CtxRC.KeyRotationDays
// instead. This field is retained for backwards compatibility with existing
// .ctxrc files that have key_rotation_days nested under notify.
// Fields:
//   - Events: Event filter list (loop, nudge, relay, heartbeat)
//   - KeyRotationDays: Deprecated; use top-level CtxRC.KeyRotationDays
type NotifyConfig struct {
	Events          []string `yaml:"events"`
	KeyRotationDays int      `yaml:"key_rotation_days"`
}

// SteeringRC holds steering layer configuration from .ctxrc.
//
// Fields:
//   - Dir: Path override for the steering directory
//     (default ".context/steering")
//   - DefaultInclusion: Default inclusion mode for new
//     steering files (default "manual")
//   - DefaultTools: Default tool identifier list for new
//     steering files (default: all tools)
type SteeringRC struct {
	Dir              string   `yaml:"dir"`
	DefaultInclusion string   `yaml:"default_inclusion"`
	DefaultTools     []string `yaml:"default_tools"`
}

// HooksRC holds hook system configuration from .ctxrc.
//
// Fields:
//   - Dir: Path override for the hooks directory
//     (default ".context/hooks")
//   - Timeout: Per-hook execution timeout in seconds
//     (default 10)
//   - Enabled: Whether hook execution is enabled
//     (default true). Pointer type distinguishes unset
//     (nil → true) from explicitly set to false.
type HooksRC struct {
	Dir     string `yaml:"dir"`
	Timeout int    `yaml:"timeout"`
	Enabled *bool  `yaml:"enabled"`
}
