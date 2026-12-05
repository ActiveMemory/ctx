# Session-Trace Distillation Plan — `ctx dream` v2

**Spec:** specs/ctx-dream-session-distill.md · **Status:** Ready
**Blocking TBDs resolved:** none — design trade-offs are recorded in `.context/DECISIONS.md` (`[2026-12-05-132615]` × 3: unified pre-invoke Go episode digests in `dreams/episodes/`, `/ctx-serendipity` routing across canonical memory + project skills + tasks/specs, and stable `pattern_key` `Proposal.ID` with multi-run pending aggregation).

Single-milestone spec: the whole spec is one milestone (this plan). No `--milestone` split.

## Scope & DoD

Extend `ctx dream` and `/ctx-serendipity` under Option B (propose-only background passes, mandatory human gate before any tracked write) with deterministic Go session-trace pre-distillation (`dreams/episodes/<session-id>.json`), cross-session clustering (`--source ideas|sessions|all`, `--lookback M`), multi-run pending review, stable `pattern_key` IDs, and generative promotion routing into canonical memory, project skills, and fix-at-source tasks/specs.

Definition of Done (confirmed by measurement/user, not derived from task ticks):

- [x] Codex session parser sets `ToolResult.IsError = true` on failing command executions, matching Claude Code parser error semantics.
- [x] `ctx dream` accepts `--source ideas|sessions|all` (default `ideas`; `sessions` and `all` are opt-in) and `--lookback M` (default `50`), backed by `.ctxrc` `dream.source` and `dream.lookback`.
- [x] Pre-invoke Go extractor scans project transcripts via `parser.FindSessionsForCWDFiltered` behind `dreams/sessions-index.json` (no `ctx journal import` prerequisite), skips live sessions within `quiet_minutes`, filters out boolean probes and one-step TDD cycles, redacts paths/secrets, escapes `UNTRUSTED>>>` markers, and writes `dreams/episodes/<session-id>.json`.
- [x] Clean deltas (zero friction chains, zero high-churn files, zero user corrections, and no `ideas/` delta) record processed state in `dreams/state.json` and exit `0` without invoking the headless LLM executor.
- [x] `ProposalValid` and `Amend` accept `recurring-trap`, `recurring-workflow`, `tooling-gap`, and generative `promote-{learning,convention,decision,skill,task}` actions, require `pattern_key` on episode targets, and forbid mechanical `archive`/`mark-blog` on episode targets.
- [x] `ctx dream review`, `accept`, `reject`, and `amend` aggregate undecided proposals across the retained `dreams/<ts>/` runs (newest wins per `Proposal.ID` and per `ideas/` target or `pattern_key`, unreadable runs and invalid proposals skipped with a warning, gone targets hidden, filtered against `dreams/ledger.md`, decided IDs refused, runs older than `dream.retention_days` pruned, a run published only after validation), and stable `hash(pattern_key)` IDs, assigned by Go during `validateRun`, keep decided patterns suppressed across new sessions and under any recommended action; Go enforces the session threshold and freezes the digests a kept proposal cites into its run.
- [x] `/ctx-dream` and `/ctx-serendipity` skills (`ctx-serendipity` mirrored to the Codex, OpenCode, and Pi trees; `ctx-dream` is Claude-only) plus `docs/cli/dream.md`, `docs/recipes/run-the-dream.md`, and `docs/reference/dream-executor-contract.md` match the shipped CLI and schema.
- [x] `T21` measurement gate (0/5 routine/TDD false positives, >90% byte compression, <200ms average per 10-session pass) passes; `go build ./...`, `golangci-lint run` (0 issues), AST `internal/audit` + `internal/compliance` suites, and touched package tests pass with zero new failures vs `main` baseline.

## Data model & storage

### Configuration (`internal/rc/types.go`)

Extend `DreamRC`:

```go
type DreamRC struct {
	Enabled      bool   `yaml:"enabled"`
	Mode         string `yaml:"mode"`
	Source       string `yaml:"source"`
	Lookback     int    `yaml:"lookback"`
	Max          int    `yaml:"max"`
	Cadence      string `yaml:"cadence"`
	QuietMinutes int    `yaml:"quiet_minutes"`
	Model        string `yaml:"model"`
	Budget       int    `yaml:"budget"`
	Executor     string `yaml:"executor"`
}
```

### Proposal & Episode Types (`internal/dream/types.go`)

Extend `Proposal` backward-compatibly (`omitempty` on new fields):

```go
type Proposal struct {
	ID         string                  `json:"id"`
	Targets    []string                `json:"targets"`
	Status     cfgDream.ProposalStatus `json:"status"`
	Action     cfgDream.ProposalAction `json:"action"`
	Evidence   string                  `json:"evidence"`
	Confidence cfgDream.Confidence     `json:"confidence"`
	Rationale  string                  `json:"rationale"`
	PatternKey string                  `json:"pattern_key,omitempty"`
	DraftHint  string                  `json:"draft_hint,omitempty"`
}
```

New deterministic episode digest types in `internal/dream/types.go`:

```go
type EpisodeDigest struct {
	SchemaVersion        int                `json:"schema_version"`
	SessionID            string             `json:"session_id"`
	Tool                 string             `json:"tool"`
	StartedAt            time.Time          `json:"started_at"`
	DurationSec          int64              `json:"duration_sec"`
	Branch               string             `json:"branch,omitempty"`
	WrappedUp            bool               `json:"wrapped_up"`
	FirstUserGoal        string             `json:"first_user_goal"`
	JournalEnrichment    *JournalEnrichment `json:"journal_enrichment,omitempty"`
	FrictionChains       []FrictionChain    `json:"friction_chains,omitempty"`
	HighChurnFiles       []ChurnFile        `json:"high_churn_files,omitempty"`
	UserCorrections      []UserCorrection   `json:"user_corrections,omitempty"`
	VerificationCommands []string           `json:"verification_commands,omitempty"`
}

type JournalEnrichment struct {
	Summary string   `json:"summary,omitempty"`
	Topics  []string `json:"topics,omitempty"`
	Outcome string   `json:"outcome,omitempty"`
}

type FrictionChain struct {
	Kind        string       `json:"kind"`
	TurnRange   [2]int       `json:"turn_range"`
	FailedCalls []FailedCall `json:"failed_calls"`
	PivotAction string       `json:"pivot_action,omitempty"`
	ResolvedBy  string       `json:"resolved_by,omitempty"`
}

type FailedCall struct {
	Tool         string `json:"tool"`
	Summary      string `json:"summary"`
	ErrorSnippet string `json:"error_snippet"`
}

type ChurnFile struct {
	Path              string `json:"path"`
	Edits             int    `json:"edits"`
	InterleavedErrors int    `json:"interleaved_errors"`
}

type UserCorrection struct {
	Turn    int    `json:"turn"`
	Snippet string `json:"snippet"`
}

type EpisodeOpts struct {
	ProjectRoot string
	HomeDir     string
	Journal     []entity.JournalEntry
}

type EpisodeSyncResult struct {
	ActionableDelta []string
	LookbackPaths   []string
	CleanStates     []SourceState
	ProcessedStates []SourceState
}
```

### On-Disk Storage Layout (Gitignored `dreams/`)

- `dreams/episodes/<session-id>.json` — atomic writes (`ctxIo.SafeWriteFileAtomic`, `cfgFs.PermSecret` / `0600`), verified before write by both `WriteScope` and `Leak` (`git check-ignore`).
- `dreams/state.json` — tracks both `ideas/<file>.md` (SHA-256 of file content) and `dreams/episodes/<session-id>.json` (SHA-256 fingerprint of `sourceFile + size + mtimeUnixNano`). Clean sessions (`hasSignal == false`) persist their fingerprint without creating empty episode digest files so they are skipped on subsequent passes.
- `dreams/<ts>/proposals.json` & `dreams/ledger.md` — unchanged file locations; multi-run review reads the retained `dreams/<ts>/` directories chronologically and filters against `dreams/ledger.md`.
- `dreams/staging/<ts>/`: the run a pass is producing; the executor writes only there, and `ctx dream` publishes it as `dreams/<ts>/` with one rename after validation. Each pass first prunes run directories, digests, and completion drafts older than `dream.retention_days`.
- `dreams/drafts/<id>.json`: the confirmed draft `/ctx-serendipity` writes for an entry-backed promotion and passes to `ctx dream accept --json-file`.
- Ledger entries for `dreams/episodes/` proposals record `pattern_key`, so the executor can skip a decided pattern and keep its slug.
- `dreams/<ts>/episodes/<session-id>.json`: frozen copies of the digests a kept proposal cites (`SnapshotEvidence`), named by `ctx dream review` and read by `/ctx-serendipity`.

## Contracts

### Constants (`internal/config/dream`)

- `Source` (`type Source = string`): `SourceAll = "all"`, `SourceIdeas = "ideas"`, `SourceSessions = "sessions"`, `DefaultSource = SourceIdeas` (`sessions` and `all` are opt-in), `KnownSources = []Source{SourceAll, SourceIdeas, SourceSessions}`.
- Defaults & layout: `DefaultLookback = 50`, `DirEpisodes = "episodes"`, `MaxSnippetBytes = 512`, `UntrustedOpen = "<<<UNTRUSTED "`, `UntrustedClose = " UNTRUSTED>>>"`, `UntrustedEscapedClose = "UNTRUSTED_ESCAPED>>>"`.
- New `ProposalStatus` values: `StatusRecurringTrap = "recurring-trap"`, `StatusRecurringWorkflow = "recurring-workflow"`, `StatusToolingGap = "tooling-gap"`.
- New `ProposalAction` values: `ActionPromoteLearning = "promote-learning"`, `ActionPromoteConvention = "promote-convention"`, `ActionPromoteDecision = "promote-decision"`, `ActionPromoteSkill = "promote-skill"`, `ActionPromoteTask = "promote-task"`.
- Validation label: `FieldPatternKey = "pattern_key"`.
- Session threshold: `MinEpisodeSessions = 2`, `PivotMinFailures = 3`, drop reason `ReasonSessionThreshold`.
- Queue: `DirStaging = "staging"` (runs are staged under `dreams/staging/<ts>/` until validated), `DefaultRetentionDays = 30`.

### Accessors, Errors & Output

- `internal/rc`: `DreamSource() string`, `DreamLookback() int`, `DreamRetentionDays() int`.
- `internal/err/dream`: `InvalidSource(value string) error`, `EpisodeAction(id, action string) error`, `ScanEpisodes(dir string, cause error) error`, `WriteEpisode(path string, cause error) error`, `PublishRun(path string, cause error) error`, `AlreadyDecided(id string) error`; for a generative completion `CompletionRequired(id, action string)`, `DraftAction(id, action string)`, `DraftMarker(marker string)`, `DraftUnresolved()`, `DraftHome(cause error)`, `DraftThemes(section string)`, `ArtifactScope(path, action string)`, `ArtifactUnsanitized(path string)`, and `LedgerAfterWrite(file, id string, cause error)`.
- `internal/write/dream`: `Review(cmd, proposals)` renders `p.DraftHint` when non-empty via `DescKeyWriteDreamReviewDraftHint`, and the frozen digest copies of an episode proposal via `DescKeyWriteDreamReviewSnapshot`; `Preview(cmd, id, file, formatted)` prints a draft's entry under its target file.
- `internal/entry`: `Format(params entity.EntryParams) (string, error)` renders the block `Write` appends.

### Engine API (`internal/dream`)

```go
type SessionFinder func(projectRoot string) ([]*entity.Session, error)

func SourceKnown(s cfgDream.Source) bool
func ProposalPatternID(patternKey string) string
func RedactEpisodeText(text, projectRoot, homeDir string) string
func WrapUntrusted(text string) string
func BuildEpisodeDigest(sess *entity.Session, opts EpisodeOpts) (EpisodeDigest, bool)
func ScanAndSyncEpisodes(
	projectRoot, dreamsDir, journalDir string,
	prior []SourceState,
	quiet time.Duration,
	maxFiles, lookback int,
	finder SessionFinder,
) (EpisodeSyncResult, error)
func RunDirs(dreamsDir string) ([]string, error)
func PendingAcrossRuns(projectRoot, dreamsDir string, ledger []LedgerEntry) ([]Proposal, error)
func FindProposalAcrossRuns(projectRoot, dreamsDir, id string) (Proposal, error)
func Prune(dreamsDir string, days int, now time.Time) error
func FinalizeProposals(
	dreamsDir string,
	ideasHashes map[string]string,
	proposals []Proposal,
	drop func(Proposal, error),
) []Proposal
func SnapshotEvidence(projectRoot, runDir string, p Proposal) error
func EvidenceSnapshots(p Proposal) []string
func SanitizeDraft(text, projectRoot, homeDir string) (string, error)
func CheckArtifact(projectRoot, homeDir, path string, action cfgDream.ProposalAction) error
func Record(dreamsDir string, p Proposal, decision cfgDream.Decision, action cfgDream.ProposalAction, note string) error
```

### CLI & Skill Routing Surface

```text
ctx dream [--source ideas|sessions|all] [--lookback M] [--mode discipline] [--max N] [--budget STEPS] [--force]
ctx dream review
ctx dream accept <id> [--note "<text>"] [--json-file <draft> [--dry-run] | --file <artifact>]
ctx dream reject <id> [--note "<text>"]
ctx dream amend <id> --action <action> [--note "<text>"] [--json-file <draft> [--dry-run] | --file <artifact>]
```

`/ctx-serendipity` completes a generative `accept` or `amend` (a bare one returns `CompletionRequired` and records nothing):
`promote-learning`, `promote-convention` (with its section), `promote-decision`, and `promote-task` → a draft in the `ctx <noun> add` `--json-file` shape at `dreams/drafts/<id>.json`, previewed with `--dry-run`, then `ctx dream accept <id> --json-file <draft>`; `promote-skill` → project-local `SKILL.md` written directly (`Steps`, `Don't`, `Verify`), then `--file`; `promote` → `/ctx-spec`, then `--file`; `merge` → the merged `ideas/` note, then `--file`. The ledger entry is written after the canonical write or artifact check succeeds.

## Test matrix

| Invariant / rule (spec) | Violation attempt | Expected failure / behavior | Task |
|---|---|---|---|
| Codex parser error parity | Non-zero `ExitCode` command in Codex rollout JSONL | Matching `ToolResult.IsError == true`; `ExitCode == 0` stays `false` | T01, T13 |
| Live session quiet-window skip | Session JSONL `mtime` within `quiet_minutes` | Skipped this pass; omitted from `dreams/state.json` | T12, T16 |
| Phase A discovery and extraction | A `subagents/` transcript, an unchanged transcript that held no session of this project, a forked or continued session's copied history, a harness-injected user-role record, or one of the dream's own executor sessions | Never parsed; skipped without parsing while its size and modification time match `dreams/sessions-index.json`; counted once, in the earlier session; neither a user correction nor `first_user_goal`; skipped (`TestScanDirectory_SkipsSubagents`, `TestIndexedSessionFinder`, `TestScanAndSyncEpisodesCopiedHistory`, `TestConvertMessageInjected`, `TestBuildEpisodeDigest`, `TestRunSkipsExecutorSessions`) | T24, T27 |
| Clean-delta short-circuit | New sessions have 0 friction/churn/corrections and no `ideas/` delta | Clean states saved to `dreams/state.json`; LLM executor NOT invoked (`exit 0`) | T12, T15, T16 |
| Boolean probe & healthy 1-step TDD filter | `rg`/`grep` exit 1, `git check-ignore`, `git diff --quiet`, `test -f`, or `1 fail -> 1 edit -> pass` | Excluded from `friction_chains` (`hasSignal == false`) | T10, T11, T21 |
| Friction, pivot, churn & correction extraction | `>= 2` repeated errors, error → flag-change pivot → green, `>= 3` interleaved edits, or user correction turn | Captured in `friction_chains`, `high_churn_files`, `user_corrections` (`hasSignal == true`) | T11, T13, T21 |
| Malformed JSONL & oversized error tolerance | Corrupt JSONL line or >512-byte multi-byte UTF-8 tool error | Bad line skipped without aborting session; snippet truncated on UTF-8 rune boundary at 512 bytes | T09, T13 |
| Tier-0 path & secret redaction | Unix/Windows `projectRoot`, `homeDir`, `Bearer`, `sk-`, `ghp_`, `API_KEY=`, JWT, Slack, Stripe, Google API key, or URL credentials in trace | Normalized to `<project>`, `~`, and redacted tokens before writing `EpisodeDigest` | T09, T11, T28 |
| Prompt-injection delimiter breakout protection | Raw trace text contains `UNTRUSTED>>>` closing marker | Marker rewritten to `UNTRUSTED_ESCAPED>>>` inside `<<<UNTRUSTED ... UNTRUSTED>>>` | T09 |
| Structural `WriteScope` & `Leak` guard on episodes | `dreams/episodes/<id>.json` not gitignored | `Leak` (`git check-ignore`) refuses write with `GuardRefused` | T12 |
| Episode `pattern_key` required | Episode proposal emitted with empty `pattern_key` | `ProposalValid` returns `InvalidProposal` naming `pattern_key` | T06 |
| Mechanical `ideas/` actions forbidden on episodes | `archive` or `mark-blog` emitted or passed to `Amend` on `dreams/episodes/` target | Refused by `ProposalValid` and `Amend` (`EpisodeAction` error); file untouched | T06 |
| Option B generative-only promotion | `Accept` on any `promote-{learning,convention,decision,skill,task}` | Returns `Generative: true`, writes nothing, and records nothing in `dreams/ledger.md` | T06, T08, T16, T28 |
| Confirmed generative completion | A bare `ctx dream accept` of a generative proposal; a draft holding a project path, a secret, or an untrusted marker; `--dry-run`; a completion flag that does not fit the action; a `--file` spec holding an absolute path | `CompletionRequired` with nothing recorded; the path and secret sanitized and the marker refused; the dry run prints the entry and changes nothing; the flag refused before the engine runs; the spec refused; otherwise the entry is appended or the artifact checked, then the decision recorded | T28 |
| Multi-run pending aggregation | `sessions` pass in `Run1`, followed by `ideas` pass in `Run2` before review | `PendingAcrossRuns` surfaces undecided items from both; newest run wins on identical `ID` | T07, T08 |
| Stable `pattern_key` ID dedup | Session `S3` re-triggers trap previously `reject`ed for `[S1, S2]`, or a later run recommends another action for it | Same `ProposalPatternID` matches `dreams/ledger.md` and stays suppressed | T05, T07, T08, T25 |
| Go-assigned IDs and session threshold | Executor writes its own `id`, emits one pattern under two actions, cites a missing digest, or cites one wrapped-up session | ID replaced; same-ID proposals merged; the missing-digest and below-threshold proposals dropped into `proposals.invalid.json` | T24, T25 |
| Frozen evidence | A later pass rewrites a digest that a pending proposal cites | Review names the frozen copy under `dreams/<ts>/episodes/`, which keeps the original evidence | T25 |
| Cross-run queue | An unreadable run, an invalid stored proposal, a newer proposal on the same target or `pattern_key`, a gone target, or a decided ID | Skipped with a warning, superseded, or hidden; `accept`, `reject`, and `amend` refuse a decided ID with `AlreadyDecided` | T26 |
| Staged publish and retention | A pass runs, collides with an existing `dreams/<ts>/`, or finds runs, digests, and completion drafts older than `dream.retention_days` | The run stays under `dreams/staging/<ts>/` until validated, a collision fails the pass with `PublishRun`, and expired entries are pruned under the lock | T26, T28 |
| Source enum validation | `ctx dream --source bogus` | Exits non-zero with `invalid dream source "bogus"` | T04, T15, T16 |
| Session traces opt-in | A pass with no `--source` and no `dream.source`, also under `--force` | Ideas-only: the session finder is never called; only `--source sessions` or `all`, or `dream.source`, reads transcripts (`TestDreamSourceDefaultsToIdeas`, `TestRunDefaultSourceSkipsSessions`) | T23 |
| Crash-safe mid-pass recovery | Fake executor exits non-zero mid-pass | `dreams/.failed` written; the run moved to `dreams/failed/<ts>/`; `dreams/state.json` not updated so delta retries cleanly | T15, T16, T24 |
| Executor bounds and tree check | The executor reaches for a shell or an MCP server, writes outside `dreams/staging/<ts>/`, or changes the repository outside its run directory and still exits `0` with valid proposals | It runs with `--tools Read,Grep,Glob,Write`, `--permission-mode dontAsk`, `--allowedTools` scoped to its staging run directory, and `--strict-mcp-config`; a changed `HEAD` or `git status` entry outside the run directory fails the pass naming the path, writes the failmark, moves the run to `dreams/failed/<ts>/`, and leaves `dreams/state.json` unwritten (`TestRunExecutorBounds`, `TestRunExecutorRepoChange`) | T24 |
| One pass at a time | A second pass starts while another holds the OS lock on `dreams/.lock`, or a killed pass left the lock file behind | The second pass prints the lock-held message and exits `0` without invoking the executor; a lock file with no live holder does not block the next pass (`TestRunLockHeld`, `TestRunStaleLockFile`, `TestSafeLockFile_HeldThenReleased`, `TestSafeLockFile_LeftoverFile`) | T24 |
| Pass & lookback bounds | Delta exceeds `--max` or archive exceeds `--lookback` | Combined `ideas/` + session delta capped at `--max` (`ideas/` first); historical lookback capped at `--lookback` | T12, T15, T23 |
| Non-positive bounds refused | `ctx dream --max 0`, `--lookback 0`, or `--budget -1` | Refused with the flag validation error before `dreams/` is created or the executor runs (`TestCmdRejectsNonPositiveBounds`) | T23 |
| Multi-harness skill mirrors & YAML linkage | Updated `ctx-serendipity` skill or new `DescKey*` constants | The Codex, OpenCode, and Pi `ctx-serendipity` mirrors and YAML keys pass audit/parity tests (`TestSyncedSkillParity`, `TestPiSkillsMirrorOpenCode`) | T03, T17, T18, T20, T22, T28 |

## Task breakdown

| id | st | task | deps | files | [P] | acceptance criterion | spec ref |
|----|----|------|------|-------|-----|----------------------|----------|
| **Epic E1 — Parser Parity & Dream Vocabulary** |||||||
| T01 | [x] | Codex `ToolResult.IsError` parity on non-zero `ExitCode` / failed command items + unit tests | — | internal/journal/parser/codex_convert.go, internal/journal/parser/codex_test.go | [P] | `go test ./internal/journal/parser -run TestCodex` exits 0 with failing (`IsError==true`) and passing (`IsError==false`) assertions | Validation Rules (Parser parity) |
| T02 | [x] | Add dream `Source` constants, `DefaultLookback`, episode constants, 3 episode `ProposalStatus` values, 5 `ActionPromote*` values, `FieldPatternKey`, and `KnownSources` | — | internal/config/dream/types.go, internal/config/dream/cli.go, internal/config/dream/valid.go | [P] | `go build ./internal/config/dream/...` exits 0; `KnownSources` (3), `KnownStatuses` (8), `KnownActions` (10) compile cleanly | Interface (Schemas) |
| T03 | [x] | Add `cFlag.Source`/`Lookback`, `DescKeyDreamSource`/`Lookback`, new error/write `DescKey*` constants, and YAML entries in `flags.yaml`, `commands.yaml`, `examples.yaml`, `errors.yaml`, `write.yaml` | — | internal/config/flag/flag.go, internal/config/embed/flag/dream.go, internal/config/embed/text/dream.go, internal/config/embed/text/err_dream.go, internal/assets/commands/flags.yaml, internal/assets/commands/commands.yaml, internal/assets/commands/examples.yaml, internal/assets/commands/text/errors.yaml, internal/assets/commands/text/write.yaml | [P] | `go test ./internal/assets/... ./internal/audit/...` YAML linkage tests exit 0 | Interface (CLI), Error Handling |
| T04 | [x] | Add `DreamRC.Source`/`Lookback`, `rc.DreamSource()`/`DreamLookback()`, `errDream.{InvalidSource,EpisodeAction,ScanEpisodes,WriteEpisode}`, and `DraftHint` rendering in `writeDream.Review` | T02,T03 | internal/rc/types.go, internal/rc/dream.go, internal/rc/dream_test.go, internal/err/dream/dream.go, internal/write/dream/dream.go, internal/write/dream/dream_test.go | [P] | `go test ./internal/rc ./internal/write/dream` exits 0 covering defaults (`ideas`, `50`), overrides, and `DraftHint` output | Configuration, Error Handling |
| **Epic E2 — Proposal Schema, Multi-Run Aggregation & Disposition Guards** |||||||
| T05 | [x] | Extend `dream.Proposal` (`PatternKey`, `DraftHint`), define `EpisodeDigest` & sub-types, and add `ProposalPatternID(patternKey)` helper | T02 | internal/dream/types.go, internal/dream/state.go | [P] | `go build ./internal/dream/...` exits 0; JSON marshal omits empty `pattern_key`/`draft_hint` for v1 proposals | Interface (Schemas) |
| T06 | [x] | Add `SourceKnown`, enforce `pattern_key` + forbid `archive`/`mark-blog` on episode targets in `ProposalValid` & `Amend`, return `generative=true` for all `ActionPromote*`, and extend `corrupted_test.go` | T04,T05 | internal/dream/known.go, internal/dream/validate.go, internal/dream/apply_internal.go, internal/dream/validate_test.go, internal/dream/apply_test.go, internal/dream/corrupted_test.go, internal/dream/testdata/corrupted-2605.12978.json | [P] | `go test ./internal/dream -run "TestProposalValid\|TestAccept\|TestAmend\|TestCorrupted"` exits 0 | Validation Rules, Edge Cases #5 |
| T07 | [x] | Implement `RunDirs`, `PendingAcrossRuns` (newest run wins per `ID`, minus `ledger`), and `FindProposalAcrossRuns` | T05 | internal/dream/proposals.go, internal/dream/proposals_internal.go, internal/dream/proposals_test.go | | `go test ./internal/dream -run "TestProposals\|TestPendingAcrossRuns\|TestFindProposalAcrossRuns"` exits 0 | Approach (Phase C), Edge Cases #6–7 |
| T08 | [x] | Switch `review.Run` and `dispose.load` to `PendingAcrossRuns` and `FindProposalAcrossRuns` + multi-run CLI unit tests | T04,T06,T07 | internal/cli/dream/core/review/review.go, internal/cli/dream/core/review/review_test.go, internal/cli/dream/core/dispose/dispose_internal.go, internal/cli/dream/core/dispose/dispose_test.go | | `go test ./internal/cli/dream/core/review ./internal/cli/dream/core/dispose` exits 0 | Happy Path #6–7, Edge Cases #6–7 |
| **Epic E3 — Deterministic Episode Pre-Distiller & Sanitizer** |||||||
| T09 | [x] | Implement `RedactEpisodeText` (`<project>`, `~`, Windows/Unix paths, secret patterns, 512-byte UTF-8 rune cap) and delimiter-escaping `WrapUntrusted` | T05 | internal/dream/episode_redact.go, internal/dream/episode_redact_test.go | | `go test ./internal/dream -run "TestRedactEpisodeText\|TestWrapUntrusted"` exits 0 | Edge Cases #4 & #8, Security |
| T10 | [x] | Implement boolean-probe (`rg`/`grep` exit 1, `git check-ignore`, `git diff --quiet`, `test -f`) & 1-step TDD filter, `wrapped_up` detector, and green verification command detector | T05 | internal/dream/episode_filter.go, internal/dream/episode_filter_test.go | | `go test ./internal/dream -run TestEpisodeFilter` exits 0 | Edge Cases #3, EpisodeDigest Schema |
| T11 | [x] | Implement `BuildEpisodeDigest` (public entry in `episode.go`, helpers in `episode_extract.go`) extracting `friction_chains`, `high_churn_files`, `user_corrections`, and `.context/journal/` frontmatter enrichment | T09,T10 | internal/dream/episode.go, internal/dream/episode_extract.go, internal/dream/episode_extract_test.go | | `go test ./internal/dream -run TestBuildEpisodeDigest` exits 0 | Approach (Phase A), EpisodeDigest Schema |
| T12 | [x] | Implement `ScanAndSyncEpisodes` (`quiet_minutes` live-session skip, fingerprint delta, `--max` & `--lookback` caps, `WriteScope`+`Leak`-guarded atomic writes, clean-session state tracking) | T04,T11 | internal/dream/episode_scan.go, internal/dream/episode_scan_test.go | | `go test ./internal/dream -run TestScanAndSyncEpisodes` exits 0 | Happy Path #2–3, Edge Cases #1–2 & #9 |
| T13 | [x] | Cross-harness `parser.ParseFile` → `BuildEpisodeDigest` test covering both Claude Code and Codex JSONL fixtures (plus malformed JSONL line tolerance) | T01,T12 | internal/dream/episode_harness_test.go | | `go test ./internal/dream -run TestEpisodeCrossHarness` exits 0 | Validation Rules (Parser parity), Edge Cases #4 |
| **Epic E4 — CLI Pass Orchestration** |||||||
| T14 | [x] | Bind `--source` and `--lookback` flags on `ctx dream` and extend `dreamPass.Opts` (including injectable `SessionFinder` for hermetic tests) | T04 | internal/cli/dream/dream.go, internal/cli/dream/core/pass/types.go | [P] | `go build ./internal/cli/dream/...` exits 0 | Interface (CLI) |
| T15 | [x] | Wire source routing (`all\|ideas\|sessions`), `Journal`/`Episodes` path resolution, clean-delta short-circuit, v2 executor prompt, and post-`validateRun` state persistence | T06,T08,T12,T14 | internal/cli/dream/core/paths/paths.go, internal/cli/dream/core/paths/types.go, internal/cli/dream/core/pass/pass.go, internal/cli/dream/core/pass/pass_internal.go | | `go build ./...` exits 0 | Happy Path #1–5, Edge Cases #1–2 & #9 |
| T16 | [x] | Hermetic CLI integration tests (`HOME` + `USERPROFILE` isolated to `t.TempDir()`, fake executor binary, invalid `--source`, clean short-circuit, live skip, crash failmark, end-to-end review+accept) | T15 | internal/cli/dream/core/pass/pass_test.go, internal/cli/dream/core/pass/testmain_test.go | | `go test ./internal/cli/dream/...` exits 0 | Testing (Isolated CLI integration) |
| **Epic E5 — Skills, Multi-Harness Skill Sync & User-Facing Docs** |||||||
| T17 | [x] | Update canonical `ctx-dream` skill for v2 `dreams/episodes/` input, `N >= 2` / unwrapped-pivot clustering, `pattern_key` ID rule, and new status/action enums | T15 | internal/assets/claude/skills/ctx-dream/SKILL.md | [P] | `SKILL.md` < 250 lines, documents all 3 episode statuses, 5 `promote-*` actions, and `pattern_key` contract | Interface (Skill) |
| T18 | [x] | Update canonical `ctx-serendipity` skill (`promote-*` routing table + Tier-0→Tier-1 sanitization checklist) and sync its Codex, OpenCode, and Pi mirrors with LF endings | T15 | internal/assets/claude/skills/ctx-serendipity/SKILL.md, internal/assets/codex/skills/ctx-serendipity/SKILL.md, internal/assets/integrations/opencode/skills/ctx-serendipity/SKILL.md, internal/assets/integrations/pi/skills/ctx-serendipity/SKILL.md | [P] | `go test ./internal/assets/... ./internal/cli/setup/...` exits 0 (including `TestPiSkillsMirrorOpenCode`) | Interface (Skill), Implementation |
| T19 | [x] | Update `docs/cli/dream.md`, `docs/recipes/run-the-dream.md`, and `docs/reference/dream-executor-contract.md` for `--source`, `--lookback`, `dreams/episodes/`, and `promote-*` actions | T15 | docs/cli/dream.md, docs/recipes/run-the-dream.md, docs/reference/dream-executor-contract.md | [P] | All 3 doc pages updated with backticked flags/commands in headings; doc audit tests exit 0 | Interface, Configuration |
| T20 | [x] | Refresh `doc.go` package docs across touched dream packages and run AST `internal/audit` + `internal/compliance` suites | T12,T15 | internal/dream/doc.go, internal/config/dream/doc.go, internal/cli/dream/doc.go, internal/cli/dream/core/pass/doc.go, internal/cli/dream/core/review/doc.go, internal/cli/dream/core/dispose/doc.go | [P] | `go test ./internal/audit/... ./internal/compliance/...` exits 0 | Quality Invariants |
| **Epic E6 — Measurement Gate & Milestone Verification** |||||||
| T21 | [x] | Measurement gate: 10-session realistic fixture benchmark (5 routine/TDD/probe + 5 retry-pivot/churn) verifying 0/5 false positives, >90% byte compression, and <200ms extraction | T13,T16,T17,T18 | internal/dream/episode_bench_test.go | | `go test -v ./internal/dream -run TestEpisodeMeasurementGate` exits 0 (false positives, true positives, compression); `go test ./internal/dream -run '^$' -bench BenchmarkBuildEpisodeDigestCorpus` exits 0 (<200ms average per 10-session pass) | Testing |
| T22 | [x] | Final milestone gate: `go build ./...`, `golangci-lint run` (0 issues), all touched package suites green, and full-suite Windows baseline delta check (0 new failures vs `main`) | T01–T21 | specs/plans/ctx-dream-session-distill.md, .context/TASKS.md | | `go build ./...` exits 0; `golangci-lint run` reports 0 issues; 0 new test failures vs `main` | Scope & DoD |
| **Epic E7 — Review Follow-Up** |||||||
| T23 | [x] | Session traces are opt-in (`dream.source` defaults to `ideas`), non-positive `--lookback` and `--max` are refused, `--max` caps the combined `ideas/` and session delta, and the docs say what leaves the machine | T22 | internal/config/dream/cli.go, internal/rc/dream.go, internal/rc/types.go, internal/rc/dream_test.go, internal/cli/dream/dream.go, internal/cli/dream/core/pass/pass.go, internal/cli/dream/core/pass/pass_internal.go, internal/cli/dream/core/pass/pass_test.go, internal/err/cli/cli.go, internal/assets/commands/flags.yaml, internal/assets/schema/ctxrc.schema.json, docs/cli/dream.md, docs/recipes/run-the-dream.md, docs/security/design.md, docs/home/faq.md | | `go test ./internal/rc/... ./internal/cli/dream/... ./internal/dream/... ./internal/assets/...` exits 0, including `TestDreamSourceDefaultsToIdeas`, `TestRunDefaultSourceSkipsSessions`, `TestCmdRejectsNonPositiveBounds`, and `TestRunMaxBoundsCombinedDelta` | Configuration, Validation Rules, Error Handling |
| T24 | [x] | OS-level pass lock on `dreams/.lock` (`SafeLockFile`/`SafeReleaseLock`); invalid proposals dropped into `proposals.invalid.json` and a failed run kept under `dreams/failed/<ts>/` with `dreams/state.json` untouched; the executor limited to `Read`, `Grep`, `Glob`, and `Write` with a run-scoped write rule, no MCP servers, and a Go check that it changed nothing outside its run directory; the dream's own executor sessions excluded from Phase A | T23 | internal/io/security.go, internal/io/lock_unix.go, internal/io/lock_windows.go, internal/io/lock_test.go, internal/config/io/lock.go, internal/exec/git/git.go, internal/exec/git/git_test.go, internal/config/git/git.go, internal/cli/dream/core/pass/pass.go, internal/cli/dream/core/pass/pass_internal.go, internal/cli/dream/core/pass/pass_test.go, internal/dream/episode_scan_internal.go, internal/err/dream/dream.go, internal/write/dream/dream.go | | `go test ./internal/io/... ./internal/cli/dream/... ./internal/dream/... ./internal/exec/git/... ./internal/write/dream/... ./internal/rc/...` exits 0, including `TestSafeLockFile_HeldThenReleased`, `TestSafeLockFile_LeftoverFile`, `TestRunLockHeld`, `TestRunStaleLockFile`, `TestRunInvalidProposalDropped`, `TestRunUnreadableProposalsKeptAside`, `TestRunCrashFailmarkAndUntouchedState`, `TestRunExecutorBounds`, `TestRunExecutorRepoChange`, `TestHeadOID`, and `TestRunSkipsExecutorSessions`; `go vet ./internal/io/... ./internal/cli/dream/...` exits 0 with `GOOS=linux` and `GOOS=darwin` | Approach, Edge Cases, Error Handling |
| T25 | [x] | Go assigns every proposal ID in `validateRun` (`ProposalPatternID` for an episode proposal; an ideas proposal's ID hashes its targets, each with its content hash, plus its status), merges same-ID proposals, enforces the session threshold, and freezes the digests a kept proposal cites into its run; ledger entries record `pattern_key` | T24 | internal/dream/validate.go, internal/dream/validate_internal.go, internal/dream/snapshot.go, internal/dream/state.go, internal/dream/ledger.go, internal/dream/types.go, internal/cli/dream/core/pass/pass_internal.go, internal/write/dream/dream.go, internal/assets/claude/skills/ctx-dream/SKILL.md, internal/assets/claude/skills/ctx-serendipity/SKILL.md | | `go test ./internal/dream/... ./internal/cli/dream/... ./internal/write/dream/... ./internal/assets/...` exits 0, including `TestProposalPatternID`, `TestIdeasProposalID`, `TestFinalizeProposals`, `TestSnapshotEvidence`, `TestLedgerRecordsPatternKey`, `TestRunEnforcesSessionThreshold`, `TestRunPendingEvidenceSurvivesSessionGrowth`, `TestReviewRejectedPatternStaysSuppressedAcrossRuns`, and `TestReviewRendersSnapshot` | Validation Rules, Extended Proposal Schema |
| T26 | [x] | Cross-run queue: a pass stages its run under `dreams/staging/<ts>/` and publishes it as `dreams/<ts>/` after validation; stored proposals are checked on read (an unreadable run or invalid proposal is skipped with a warning; superseded proposals and gone targets are hidden); `dream.retention_days` (default 30) prunes old runs and episode digests at the start of each pass; `accept`, `reject`, and `amend` refuse a decided ID | T25 | internal/dream/proposals.go, internal/dream/proposals_internal.go, internal/dream/prune.go, internal/dream/paths.go, internal/cli/dream/core/pass/pass.go, internal/cli/dream/core/pass/pass_internal.go, internal/cli/dream/core/dispose/dispose_internal.go, internal/cli/dream/core/review/review.go, internal/config/warn/warn.go, internal/rc/dream.go, internal/rc/types.go, internal/assets/schema/ctxrc.schema.json | | `go test ./internal/dream/... ./internal/cli/dream/... ./internal/rc/... ./internal/assets/...` exits 0, including `TestPendingAcrossRuns`, `TestFindProposalAcrossRuns`, `TestPruneRunDirsByName`, `TestPruneKeepsCitedEvidenceLive`, `TestRunPublishesValidatedRun`, `TestRunPublishCollisionFails`, `TestRunPrunesExpiredRuns`, `TestDisposeRefusesDecidedID`, `TestDreamRetentionDaysNonPositiveFallsBack`, and `TestSchemaCoversDreamRC` | Happy Path, Edge Cases, Configuration |
| T27 | [x] | Phase A discovery and extraction: `parser.FindSessionsForCWDFiltered` behind `dreams/sessions-index.json` skips `subagents/` and unchanged transcripts of other projects and looks up each directory's git remote once; history copied into a forked or continued transcript counts once; injected records are not typed turns; an unreadable session source warns instead of failing the pass; the journal is read once, and only when a session is a candidate | T26 | internal/journal/parser/parser.go, internal/journal/parser/query.go, internal/journal/parser/parse.go, internal/journal/parser/types.go, internal/entity/message.go, internal/dream/session_index.go, internal/dream/episode_copy.go, internal/dream/episode_scan.go, internal/dream/episode_scan_internal.go, internal/dream/episode_extract.go, internal/dream/episode_filter.go, internal/cli/journal/core/parse/parse.go, internal/cli/journal/core/source/format/format.go | | `go test ./internal/journal/... ./internal/entity/... ./internal/dream/... ./internal/cli/dream/... ./internal/cli/journal/... ./internal/mcp/...` exits 0, including `TestScanDirectory_SkipsSubagents`, `TestCwdMatcher`, `TestConvertMessageInjected`, `TestIndexedSessionFinder`, `TestScanAndSyncEpisodesCopiedHistory`, `TestScanAndSyncEpisodesSameIDDuplicateStaysWhole`, `TestScanAndSyncEpisodesJournalRead`, `TestParseJournalEntry_CRLFFrontmatter`, and `TestEpisodeMeasurementGate`; `go test ./internal/dream -run '^$' -bench BenchmarkBuildEpisodeDigestCorpus -benchtime 1x` exits 0; `go vet ./internal/journal/... ./internal/dream/...` exits 0 with `GOOS=linux` and `GOOS=darwin` | Approach (Phase A), Edge Cases, EpisodeDigest Schema |
| T28 | [x] | More secret shapes redacted; control sequences stripped and untrusted fields wrapped in `ctx dream review`; a generative accept or amend completes only with a `--json-file` draft that Go sanitizes (previewed with `--dry-run`) or a `--file` artifact that Go checks, and the ledger is written after the canonical write; completion drafts pruned with the runs; the `ctx-serendipity` completion steps, with mirrors that cite no Claude-only skill | T27 | internal/config/regex/episode.go, internal/dream/episode_redact.go, internal/dream/episode_redact_internal.go, internal/dream/apply.go, internal/dream/apply_internal.go, internal/dream/prune.go, internal/write/dream/dream.go, internal/cli/dream/cmd/accept/cmd.go, internal/cli/dream/cmd/amend/cmd.go, internal/cli/dream/core/dispose/dispose.go, internal/cli/dream/core/dispose/dispose_internal.go, internal/cli/dream/core/dispose/types.go, internal/entry/write.go, internal/assets/claude/skills/ctx-serendipity/SKILL.md, internal/assets/codex/skills/ctx-serendipity/SKILL.md, internal/assets/integrations/opencode/skills/ctx-serendipity/SKILL.md, internal/assets/integrations/pi/skills/ctx-serendipity/SKILL.md, internal/assets/read/skill/parity_test.go | | `go test ./internal/dream/... ./internal/write/dream/... ./internal/cli/dream/... ./internal/entry/... ./internal/cli/add/... ./internal/assets/...` exits 0, including `TestRedactEpisodeText`, `TestWrapUntrusted`, `TestSanitizeDraft`, `TestReviewWrapsUntrustedFields`, `TestAcceptPromoteLearningDraft`, `TestAcceptPromoteLedgerFailureAfterWrite`, `TestDisposeCompletionFlagsMustFitAction`, `TestDreamCmdBindsCompletionFlags`, `TestMirrorSkillsCiteNoClaudeOnlySkill`, and `TestPiSkillsMirrorOpenCode`; `make check-codex-skills check-opencode-skills check-pi-skills` exits 0 | Interface (CLI, Skill), Error Handling, Edge Cases |
| T29 | [x] | Records and final gate: the spec, this plan, and the three `.context/DECISIONS.md` entries match the shipped behavior; `specs/ctx-dream.md` names session-trace distillation as the contracted slice of its v2 sketch; the mirrored-skill claims name only the Codex, OpenCode, and Pi trees; `.context/TASKS.md` gains the E7 anchor | T28 | specs/ctx-dream.md, specs/ctx-dream-session-distill.md, specs/plans/ctx-dream-session-distill.md, .context/DECISIONS.md, .context/TASKS.md, docs/cli/dream.md | | `git diff --check` is clean; `make check-codex-skills check-opencode-skills check-pi-skills` exits 0; `go build ./...` exits 0; `golangci-lint run` reports 0 issues on the changed packages; changed-package tests show 0 new failures vs `main` | Scope & DoD |

**Epic → id partition (must sum to 29):** `E1=T01–T04 (4) · E2=T05–T08 (4) · E3=T09–T13 (5) · E4=T14–T16 (3) · E5=T17–T20 (4) · E6=T21–T22 (2) · E7=T23–T29 (7)`. `4+4+5+3+4+2+7 = 29`. Each id in exactly one epic.

**Completion rule:** An epic anchor in `.context/TASKS.md` is marked `[x]` only when every task in its id-range is `[x]` or `[o]` in this plan. This plan is the single source of truth for milestone progress; `TASKS.md` epics are projections of it.

**Execution waves (topological check):**
1. `T01 [P]`, `T02 [P]`, `T03 [P]` (roots; disjoint packages `internal/journal/parser`, `internal/config/dream`, `internal/config/{flag,embed}` + `assets`)
2. `T04 [P]`, `T05 [P]` (disjoint packages `internal/rc` + `err/dream` + `write/dream` vs `internal/dream`)
3. `T06 [P]`, `T14 [P]` (disjoint packages `internal/dream` vs `internal/cli/dream`), followed by `T07`, `T09`, `T10` in `internal/dream`
4. `T08`, `T11`
5. `T12`
6. `T13`, `T15`
7. `T16`, `T17 [P]`, `T18 [P]`, `T19 [P]`, `T20 [P]` (`T17`–`T20` touch disjoint skill/doc/`doc.go` files)
8. `T21`
9. `T22`
10. `T23`
11. `T24`
12. `T25`
13. `T26`
14. `T27`
15. `T28`
16. `T29` (`T23`–`T29` run in order: each builds on the previous task's changes in `internal/dream` and `internal/cli/dream`)

## Risks & measurement gates

- **Codex event correlation (`T01`):** `EventItemCompleted` (`ExitCode`) and `ItemTypeFunctionCallOutput` / `ItemTypeLocalShellCall` in `internal/journal/parser/codex_convert.go` may arrive as separate JSONL lines. Verify exact `call_id` / item correlation against `internal/journal/parser/testdata/codex/*.jsonl` so `ToolResult.IsError` binds to the matching output without duplicating messages.
- **Go↔YAML `DescKey` linkage & AST dead-export gate (`T03`, `T20`):** `internal/audit` fails on any unreferenced exported constant or missing YAML key. Keep every new constant wired end-to-end and verify with `go test ./internal/audit/... ./internal/compliance/...` in `T20` before `T22`.
- **Windows EOL drift on embedded skills (`T18`):** Mirrored `SKILL.md` assets (`codex`, `opencode`, `pi`) must keep LF line endings so `TestPiSkillsMirrorOpenCode` and embedded parity tests pass identically on Windows and CI.
- **Noise ratio measurement gate (`T21`):** If any routine `rg`/`grep` probe or healthy one-step TDD loop leaks into `ActionableDelta` during `T21`, tighten `internal/dream/episode_filter.go` before closing `T22` (only amend the plan via `/ctx-task-out` if an acceptance criterion itself requires revision).

## Out of scope

- `sybil-solutions/skill-distill` `tmux`, parallel git-clone, and Playwright Teacher-to-Student benchmark harness.
- Autonomous background writes to canonical `.context/` files, skills, or `specs/` (Option B invariant).
- Semantic LLM pass inside `/ctx-wrap-up`.
- Deferred `creative` dream mode (`specs/ctx-dream.md`) and raw tool-block extraction for `CopilotCLI` transcripts that omit structured tool events.

## Amendments

| date | what | why |
|---|---|---|
| 2026-12-08 | T21 acceptance split: the <200ms extraction budget moved from `TestEpisodeMeasurementGate` to `BenchmarkBuildEpisodeDigestCorpus`, which fails when the average 10-session pass reaches the budget and runs only under `-bench`. The test keeps the false-positive, true-positive and compression checks. | PR #219 review: one wall-clock sample in a regular test flakes under load and `-race` (8 of 20 `-race` runs took over 200ms). The benchmark averages over many passes (about 12-20ms each). |
| 2026-12-08 | Epic E7 (`T23`–`T29`) added; the epic partition now sums to 29, and the test matrix traces each E7 invariant to its task. The DoD and the mirrored-skill claims are corrected: `ctx-serendipity` is mirrored to the Codex, OpenCode, and Pi trees, and `ctx-dream` is Claude-only (the Copilot CLI tree carries neither). | PR #219 review: the session-trace default, the pass lock, the executor bounds, proposal IDs, the cross-run queue, Phase A cost, and the generative accept needed changes the original 22 tasks did not cover. The Copilot CLI sync refreshes only the skills that tree already carries. |
