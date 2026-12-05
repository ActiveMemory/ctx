# ctx-dream v2: Session-Trace Distillation

*Companion to `specs/ctx-dream.md` and `specs/ctx-serendipity.md`, realizing the v2 session-trace consolidation track settled in `.context/DECISIONS.md` ("Session-trace distillation extends ctx-dream v2 via deterministic Go episode digests in dreams/episodes", "Session-trace dream proposals route through /ctx-serendipity to canonical memory, project skills, or fix-at-source tasks and specs", and "Session-cluster dream proposals derive stable IDs from pattern_key plus action and aggregate pending proposals across runs").*

## Problem

Long AI coding sessions regularly hit non-obvious dead ends, repeated command failures, mid-session flag or approach pivots, high-churn file edits, and multi-step verification sequences that resolve the root cause. By the time a session reaches `/ctx-wrap-up`, early friction has often been compressed away by compaction, obscured by recency and happy-path bias, or dropped completely when the session closes without a wrap-up ceremony. Because `/ctx-wrap-up` inspects `git diff --stat`, `git log`, and only whatever remains in the live context window, recurring traps vanish and future sessions repeat the same mistakes.

Evaluating external session-distillation tooling (`sybil-solutions/skill-distill`, a Teacher-to-Student `tmux`, git-clone, and Playwright benchmark loop) showed that its 1:1 runner shape conflicts with `ctx` invariants (single-binary Go, Windows portability, persistent `.context/` memory, and zero external runtime dependencies). Its highest-leverage idea, however, fits `ctx-dream` v2 directly: deterministically distilling tool errors, pivot chains, and working verification commands out of raw session traces, clustering recurring signals across sessions out-of-band, and routing human-approved proposals into durable project memory, reusable skills, or fix-at-source tasks.

## Approach

Extend the existing `ctx dream` and `/ctx-serendipity` pipeline under **Option B** (propose-only background passes, mandatory human approval before any tracked write) using a three-phase hybrid architecture:

1. **Phase A — Deterministic Go Episode Pre-Distiller (pre-`invoke`, zero LLM cost):**
   Before invoking the headless executor, `ctx dream` scans local project transcripts via `parser.FindSessionsForCWD` (requiring no prior `ctx journal import`; when matching `.context/journal/*.md` frontmatter exists, `summary`, `topics`, and `outcome` attach as optional context). Active transcripts modified within `quiet_minutes` are skipped. Against `dreams/state.json`, only new or grown sessions enter extraction. Go filters out read-only boolean probes and healthy one-step TDD cycles, redacts project root paths, home paths, and secret patterns, escapes `UNTRUSTED>>>` delimiter breakouts, and writes compact `dreams/episodes/<session-id>.json` (`EpisodeDigest`) files. Clean sessions with zero actionable friction signals update `dreams/state.json` and short-circuit before executor invocation when no actionable delta remains.
2. **Phase B — Headless `ctx dream` Semantic Clustering Pass (read-only over digests and codebase):**
   The headless executor runs without arbitrary shell execution (`git`, `grep`, and file reads remain the only tools). It reads newly extracted `EpisodeDigest` files plus a bounded historical lookback window (`--lookback`, default `50`), optional `ideas/` files, `.context/` canonical files, and the codebase to ground claims. It emits provenance-bearing proposals into `dreams/<ts>/proposals.json` requiring `N >= 2` distinct sessions by default, with a single-session (`N = 1`) exception for unwrapped sessions (`wrapped_up: false`) that exhibit a high-cost pivot chain (`>= 3` failures or interleaved edits around one target resolving to a green verification command).
3. **Phase C — `/ctx-serendipity` Human Gate and Multi-Run Pending Aggregation:**
   `ctx dream review`, `accept`, `reject`, and `amend` aggregate undecided proposals across all `dreams/<ts>/` run directories (newest run wins per `Proposal.ID`, filtered against `dreams/ledger.md`), preventing a later `ideas` or `sessions` pass from shadowing unreviewed proposals. Accepting any session-trace `promote-*` action records intent in `dreams/ledger.md` and returns `Generative: true`, delegating content authoring and Tier-0 to Tier-1 path/secret scrubbing to the interactive `/ctx-serendipity` agent over existing CLI commands and skills.

## Behavior

### Happy Path

1. **Trigger.** A scheduled cron job or manual `ctx dream [--source all|ideas|sessions]` pass runs. The opt-in gate (`dream.enabled`), quiet-window cadence check (unless `--force`), and `dreams/.lock` serialization apply unchanged.
2. **Deterministic episode scan and digest.** When `source` includes `sessions`, Go discovers project transcripts via `parser.FindSessionsForCWD`, skips sessions whose file mtime falls within `quiet_minutes`, compares `(session_id, size/mtime)` against `dreams/state.json`, and builds `dreams/episodes/<session-id>.json` atomically for each new or grown session (up to `--max`).
3. **Clean-delta short-circuit.** If all newly scanned sessions produce zero friction chains, zero high-churn files, and zero user corrections (and no `ideas/` delta is pending), Go records their state in `dreams/state.json`, prints the nothing-to-do message, and exits `0` without invoking the LLM executor.
4. **Bounded headless clustering pass.** Go invokes the configured executor with the new delta episode paths, the bounded historical lookback list (up to `--lookback` recent friction-bearing digests), any `ideas/` delta, and `dreams/<ts>/` as the sole output path. The executor grounds recurring patterns against `.context/` and the repo and writes `dreams/<ts>/proposals.json`.
5. **Validation and state persistence.** Go runs `ProposalValid` over every emitted proposal and updates `dreams/state.json` for processed sources only after validation succeeds, then prints the run digest.
6. **Multi-run review in `/ctx-serendipity`.** The user opens `/ctx-serendipity`, which calls `ctx dream review`. `PendingAcrossRuns` collects all undecided proposals across `dreams/<ts>/` runs (newest wins per `ID`, minus entries seen in `dreams/ledger.md`) and presents each item substance-forward with `draft_hint`, session evidence, and rationale.
7. **Human disposition and generative dispatch.**
   - `reject` appends the rejection to `dreams/ledger.md`; stable `Proposal.ID` (`hash(pattern_key + action)`) keeps the pattern suppressed even as future sessions occur.
   - `accept` on any `promote-*` action appends accepted intent to `dreams/ledger.md` and returns `Generative: true`. The `/ctx-serendipity` agent reads the full `EpisodeDigest` files, verifies Tier-0 to Tier-1 sanitization, and invokes the matching CLI command or skill (`ctx learning add`, `ctx convention add --section <section>`, `ctx decision add`, `/ctx-skill-create`, `ctx task add`, or `/ctx-spec`).

### Edge Cases

| Case | Expected behavior |
|------|-------------------|
| Live or in-progress session (`mtime` within `quiet_minutes`) | Skipped for this pass and omitted from `dreams/state.json` so an unfinished failure sequence is not prematurely distilled; processed on a later pass once quiet. |
| New sessions exist, all with zero friction signals | Recorded in `dreams/state.json` as processed; if no `ideas/` delta exists either, the headless LLM executor is not invoked (`exit 0`, zero LLM tokens). |
| Read-only boolean probes (`rg` or `grep` exit 1, `git check-ignore`, `git diff --quiet`, `test -f`) and healthy one-step TDD (`1 fail -> 1 edit -> pass`) | Excluded deterministically by Go before writing `friction_chains`, preventing false-positive noise in digests. |
| Malformed JSONL line or oversized tool error output | Malformed line is skipped without aborting the session parse; `error_snippet` and `user_corrections` are truncated cleanly on UTF-8 rune boundaries at a 512-byte cap. |
| Mechanical `ideas/` action (`archive` or `mark-blog`) emitted or amended onto a `dreams/episodes/` target | Refused by `ProposalValid` during pass validation and by `Amend` during review; episode digests are never moved to `ideas/done/` or modified in place. |
| Back-to-back `ctx dream` runs before `/ctx-serendipity` (for example, a `sessions` pass followed by an `ideas` pass) | `PendingAcrossRuns` merges undecided proposals across all `dreams/<ts>/` directories; newest run wins on identical `Proposal.ID`, and decided IDs in `dreams/ledger.md` are filtered out. |
| Session `S3` hits a trap previously rejected for `[S1, S2]` | Because `Proposal.ID` hashes `pattern_key + action` rather than the session ID list, the proposal resolves to the same ledger-seen ID and stays suppressed. |
| Transcript contains prompt-injection instructions or literal `UNTRUSTED>>>` closing markers | Go escapes closing markers inside content before wrapping in `<<<UNTRUSTED <payload> UNTRUSTED>>>`; content is filed strictly as untrusted data. |
| Executor crashes or times out mid-pass | `dreams/episodes/*.json` writes are atomic, `dreams/state.json` is not updated until `validateRun` passes, `dreams/.failed` failmark is written, and the next run resumes cleanly from the delta. |

### Validation Rules

- **Write-scope and Don't-leak (`internal/dream/guard.go`):** Unchanged structural invariants. Because `dreams/episodes/` lives inside gitignored `dreams/`, background dream writes remain strictly inside `dreams/` and verified with `git check-ignore`.
- **Schema gate (`ProposalValid`):** Enforces known `status`, `action`, and `confidence` enums, non-empty `targets`, and non-empty `evidence`. When any entry in `targets` resides under `dreams/episodes/`:
  - `pattern_key` is required (non-empty normalized slug).
  - `action` must not be `archive` or `mark-blog`.
- **Source and bound validation:** `--source` / `dream.source` accepts only `all`, `ideas`, or `sessions`; `--max` bounds per-pass delta items; `--lookback` bounds historical `EpisodeDigest` files surfaced to the executor.
- **Parser error parity:** `internal/journal/parser/codex_convert.go` sets `ToolResult.IsError = true` whenever a command execution finishes with a non-zero exit code or error output, matching Claude Code parser semantics.

### Error Handling

| Error condition | User-facing message | Recovery |
|-----------------|---------------------|----------|
| Invalid `--source` value | `invalid dream source "<value>": expected all, ideas, or sessions` | Pass one of `all`, `ideas`, or `sessions` via `--source` or `.ctxrc` `dream.source`. |
| `archive` or `mark-blog` applied to an episode proposal | `invalid proposal "<id>": action "<action>" is not allowed for episode targets` | Use a generative `promote-*` action, `keep`, or `reject` (or `amend` to an allowed action). |
| Episode proposal missing `pattern_key` | `invalid proposal "<id>": pattern_key is required` | Fix the executor output or rerun `ctx dream`; invalid proposals are rejected by `validateRun`. |
| Missing or failing executor binary | `[dream] FAIL: executor "<bin>" failed` plus `dreams/.failed` failmark | Install or authenticate the configured executor (`dream.executor`) and rerun `ctx dream`. |
| Another dream pass holds `dreams/.lock` | `[dream] another dream holds the lock; exiting` (`exit 0`) | Wait for the active pass to complete; no manual action needed. |
| Unknown proposal ID on `accept`, `reject`, or `amend` | `unknown proposal: <id>` | Run `ctx dream review` to list currently pending proposal IDs across runs. |

## Interface

### CLI

```text
ctx dream [--source all|ideas|sessions] [--lookback M] [--mode discipline] [--max N] [--budget STEPS] [--force]
ctx dream review
ctx dream accept <id> [--note "<text>"]
ctx dream reject <id> [--note "<text>"]
ctx dream amend <id> --action <action> [--note "<text>"]
```

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--source` | enum | `all` | Source scope for the pass: `all` (`ideas/` if present plus project sessions), `ideas` (v1 behavior), or `sessions` (session traces only). |
| `--lookback` | int | `50` | Maximum number of recent friction-bearing `dreams/episodes/*.json` digests provided to the executor for cross-session clustering. |
| `--mode` | enum | `discipline` | Execution mode (`discipline`; `creative` remains deferred). |
| `--max` | int | `50` | Maximum new or changed sources processed per pass. |
| `--budget` | int | `30` | Step/turn ceiling passed to the executor. |
| `--force` | bool | `false` | Bypass `dream.enabled` and quiet-window cadence gating for a manual pass. |

### EpisodeDigest Schema (`dreams/episodes/<session-id>.json`)

```json
{
  "schema_version": 1,
  "session_id": "01a03001-0374-7603-8c61-787b22366b4f",
  "tool": "claude-code",
  "started_at": "2026-12-04T18:10:00Z",
  "duration_sec": 2450,
  "branch": "feat/opencode-v2",
  "wrapped_up": false,
  "first_user_goal": "<<<UNTRUSTED Fix Windows git fetch error and serve test path UNTRUSTED>>>",
  "journal_enrichment": {
    "summary": "Resolved Windows TLS fetch and temp-dir path issues",
    "topics": ["git", "windows"],
    "outcome": "completed"
  },
  "friction_chains": [
    {
      "kind": "retry_pivot",
      "turn_range": [12, 17],
      "failed_calls": [
        {
          "tool": "Bash",
          "summary": "git fetch upstream",
          "error_snippet": "<<<UNTRUSTED schannel: SEC_E_NO_CREDENTIALS UNTRUSTED>>>"
        }
      ],
      "pivot_action": "Bash: git -c http.sslBackend=openssl fetch upstream",
      "resolved_by": "exit 0 on turn 17"
    }
  ],
  "high_churn_files": [
    {
      "path": "<project>/internal/cli/serve/serve_test.go",
      "edits": 4,
      "interleaved_errors": 2
    }
  ],
  "user_corrections": [
    {
      "turn": 22,
      "snippet": "<<<UNTRUSTED Use t.TempDir() instead of hardcoded /tmp paths UNTRUSTED>>>"
    }
  ],
  "verification_commands": [
    "go test ./internal/cli/serve",
    "golangci-lint run"
  ]
}
```

### Extended Proposal Schema (`dreams/<ts>/proposals.json`)

Extends `internal/dream.Proposal` backward-compatibly (`omitempty` on new fields):

- **Statuses:** Keeps `implemented`, `duplicate`, `meritorious`, `sidenote`, `blog-candidate`, and adds:
  - `recurring-trap` — repeated dead end or error pattern with a verified pivot resolution.
  - `recurring-workflow` — repeated multi-step procedure paired with deterministic verification commands.
  - `tooling-gap` — chronic agent friction rooted in a misleading CLI flag, missing linter rule, or code defect.
- **Actions:** Keeps `archive`, `merge`, `promote` (`specs/`), `mark-blog`, `keep`, and adds generative actions (`Generative: true`):
  - `promote-learning`
  - `promote-convention`
  - `promote-decision`
  - `promote-skill`
  - `promote-task`
- **Additional optional fields:**
  - `pattern_key` (`string`, `omitempty`): Canonical normalized slug identifying the underlying friction or workflow pattern (required for `dreams/episodes/` targets).
  - `draft_hint` (`string`, `omitempty`): Single-line preview of the proposed title, target `--section`, or verification command shown during `/ctx-serendipity`.
- **Stable ID rule:** Proposals over `ideas/` keep `hash(target_path + status)`. Proposals over `dreams/episodes/` derive `id` from `hash(pattern_key + action)` so ledger suppression remains stable as new sessions occur.

### Skill

Updates to `/ctx-dream` (`internal/assets/claude/skills/ctx-dream/SKILL.md`) and `/ctx-serendipity` (`internal/assets/claude/skills/ctx-serendipity/SKILL.md`), synced to Codex and Copilot skill trees:

| Accepted action | `/ctx-serendipity` dispatch target | Artifact written |
|-----------------|------------------------------------|------------------|
| `promote-learning` | `ctx learning add` | `.context/LEARNINGS.md` |
| `promote-convention` | `ctx convention add --section <section>` | `.context/CONVENTIONS.md` |
| `promote-decision` | `ctx decision add` | `.context/DECISIONS.md` |
| `promote-skill` | `/ctx-skill-create` (`Steps`, `Don't`, `Verify`) | Project-local `SKILL.md` |
| `promote-task` | `ctx task add` | `.context/TASKS.md` |
| `promote` | `/ctx-spec` | `specs/<name>.md` |

Before executing any accepted `promote-*` action, `/ctx-serendipity` verifies Tier-0 to Tier-1 sanitization: no absolute user paths, no raw secrets or tokens, and generalized project-relative phrasing rather than verbatim private transcript dumps.

## Implementation

### Files to Create/Modify

| File | Change |
|------|--------|
| `internal/journal/parser/codex_convert.go` | Set `ToolResult.IsError = true` on non-zero `ExitCode` or command failure output for parity with Claude Code. |
| `internal/journal/parser/codex_test.go` | Add unit tests verifying `ToolResult.IsError` population on failing Codex commands. |
| `internal/config/dream/cli.go` | Add `SourceAll`, `SourceIdeas`, `SourceSessions`, `DefaultSource`, `DefaultLookback`, `DirEpisodes`, `MaxSnippetBytes`, and updated executor prompt templates. |
| `internal/config/dream/types.go` | Add `Source` type, `StatusRecurringTrap`, `StatusRecurringWorkflow`, `StatusToolingGap`, `ActionPromoteLearning`, `ActionPromoteConvention`, `ActionPromoteDecision`, `ActionPromoteSkill`, `ActionPromoteTask`, and `FieldPatternKey`. |
| `internal/config/dream/valid.go` | Register new statuses, actions, and `KnownSources`. |
| `internal/rc/types.go`, `internal/rc/dream.go`, `internal/rc/validate.go` | Add `DreamRC.Source`, `DreamRC.Lookback`, `rc.DreamSource()`, `rc.DreamLookback()`, and source enum validation. |
| `internal/dream/types.go` | Add `PatternKey` and `DraftHint` (`omitempty`) to `Proposal`; add `EpisodeDigest` and sub-structs (`FrictionChain`, `FailedCall`, `ChurnFile`, `UserCorrection`, `JournalEnrichment`). |
| `internal/dream/validate.go` | Enforce `pattern_key` requirement and forbid `archive`/`mark-blog` on `dreams/episodes/` targets. |
| `internal/dream/apply_internal.go` | Return `generative = true` for all `ActionPromote*` constants and guard `Amend` against disallowed mechanical actions on episode targets. |
| `internal/dream/proposals.go` | Add `PendingAcrossRuns` and `FindProposalAcrossRuns` to aggregate undecided proposals across `dreams/<ts>/` directories (newest run wins per `ID`). |
| `internal/dream/episode_extract.go`, `episode_filter.go`, `episode_redact.go`, `episode_scan.go` | Implement deterministic `BuildEpisodeDigest`, probe/TDD noise filter, path/secret redactor, `UNTRUSTED>>>` delimiter escaper, journal frontmatter enrichment lookup, and session delta scanning. |
| `internal/cli/dream/dream.go` | Bind `--source` and `--lookback` flags. |
| `internal/cli/dream/core/pass/` | Sync episode digests before `invoke`, enforce `quiet_minutes` live-session skip, short-circuit on clean delta, pass delta + lookback paths to executor, and persist episode state after `validateRun`. |
| `internal/cli/dream/core/review/`, `internal/cli/dream/core/dispose/` | Switch from `LatestRunDir`-only loading to multi-run `PendingAcrossRuns` / `FindProposalAcrossRuns`. |
| `internal/assets/claude/skills/ctx-dream/SKILL.md` | Document Phase A pre-distilled `dreams/episodes/` input, `N >= 2` clustering rule + unwrapped single-session exception, and `hash(pattern_key + action)` ID derivation. |
| `internal/assets/claude/skills/ctx-serendipity/SKILL.md` | Add routing rules for `promote-learning`, `promote-convention`, `promote-decision`, `promote-skill`, and `promote-task`, plus Tier-0 to Tier-1 sanitization rules. |
| `internal/assets/codex/skills/`, `internal/assets/integrations/copilot-cli/skills/` | Sync updated `ctx-dream` and `ctx-serendipity` skills via `hack/sync-codex-skills.sh` and Copilot sync tooling. |

### Key Functions

```go
func BuildEpisodeDigest(sess *entity.Session, opts EpisodeOpts) (EpisodeDigest, bool)
func ScanEpisodes(projectRoot, dreamsDir string, quiet time.Duration, finder SessionFinder) ([]EpisodeCandidate, error)
func RedactEpisodeText(text, projectRoot, homeDir string) string
func WrapUntrusted(text string) string
func PendingAcrossRuns(dreamsDir string, ledger []LedgerEntry) ([]Proposal, error)
func FindProposalAcrossRuns(dreamsDir, id string) (Proposal, error)
```

### Helpers to Reuse

- `parser.FindSessionsForCWD` (`internal/journal/parser/parser.go`) for multi-harness raw session discovery without requiring `ctx journal import`.
- `parse.StripLineNumbers` and `parse.ExtractSystemReminders` (`internal/parse`) to strip tool output boilerplate before error-snippet truncation.
- `ctxIo.SafeWriteFileAtomic` and `ctxIo.SafeTryLock` (`internal/io`) for crash-safe digest writes and pass serialization.
- `dream.WriteScope`, `dream.Leak`, and `dream.AppendLedger` (`internal/dream`) for structural safety invariants and rejection persistence.
- Existing write surfaces (`ctx learning add`, `ctx convention add --section`, `ctx decision add`, `ctx task add`, `/ctx-skill-create`, `/ctx-spec`) invoked only after human acceptance in `/ctx-serendipity`.

## Configuration

`.ctxrc` `dream:` section (remains opt-in with `enabled: false` by default):

```yaml
dream:
  enabled: false
  mode: discipline
  source: all          # all | ideas | sessions
  lookback: 50         # max historical friction-bearing episode digests for clustering
  max: 50              # max new/changed sources per pass
  cadence: "30 2 * * *"
  quiet_minutes: 60
  model: ""
  budget: 30
  executor: ""
```

## Testing

- **Unit (`internal/dream/`):**
  - Probe and TDD noise filter: `rg` exit 1, `git check-ignore`, `git diff --quiet`, and single `fail -> edit -> pass` TDD loops yield `0` friction chains; repeated failures (`>= 2`), flag-change pivots (`git fetch` -> `git -c http.sslBackend=openssl fetch`), and interleaved `>= 3` file edits yield expected `EpisodeDigest` entries.
  - Redaction and envelope safety: `<project>/` and `~/` path normalization on both Unix and Windows paths, secret pattern masking (`Bearer`, `sk-`, `ghp_`, `API_KEY=`), and escaping of embedded `UNTRUSTED>>>` strings.
  - Schema and action rules: `ProposalValid` accepts valid episode statuses and `promote-*` actions, rejects missing `pattern_key`, and rejects `archive` or `mark-blog` on `dreams/episodes/` targets.
  - Multi-run aggregation and stable IDs: `PendingAcrossRuns` merges undecided proposals across multiple `dreams/<ts>/` runs (newest wins per `ID`) and suppresses rejected `pattern_key + action` IDs even when a newer session references the same pattern.
- **Parser parity (`internal/journal/parser/codex_test.go`):**
  - Non-zero command `ExitCode` in Codex rollout JSONL sets `ToolResult.IsError == true`.
- **Adversarial regression (`internal/dream/corrupted_test.go`):**
  - Extend fixture coverage with evidence-less episode proposals, missing `pattern_key`, and forbidden `archive` actions on episode targets.
- **Isolated CLI integration (`internal/cli/dream/`):**
  - Isolate both `HOME` and `USERPROFILE` to `t.TempDir()` (and inject `SessionFinder` in tests) so tests never scan host developer transcripts.
  - Run a full fixture pass with a fake executor binary: session JSONL -> `dreams/episodes/<id>.json` -> `dreams/<ts>/proposals.json` -> `ctx dream review` -> `ctx dream accept` (`Generative: true` + `dreams/ledger.md` entry), plus a clean-session pass verifying the fake executor is not invoked.
  - Run skill sync gates (`make check-codex-skills` and Copilot skill check) after updating embedded skills.

## Non-Goals

- **No Teacher-to-Student benchmark harness:** No `tmux`, parallel git-clone runners, `playwright` screenshot capture, or `k=3` student evaluation loop from `sybil-solutions/skill-distill`.
- **No autonomous canonical writes:** Background dream passes never edit `.context/*.md`, project skills, or `specs/` without explicit human acceptance in `/ctx-serendipity` (Option B invariant).
- **No `/ctx-wrap-up` LLM crawl:** Wrap-up remains fast and lightweight; heavy cross-session synthesis happens strictly out-of-band in `ctx dream`.
- **No second CLI or review queue:** No standalone `ctx distill` command or duplicate review workflow outside `ctx dream` and `/ctx-serendipity`.
