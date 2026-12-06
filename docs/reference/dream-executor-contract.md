---
#   /    ctx:                         https://ctx.ist
# ,'`./    do you remember?
# `.,'\
#   \    Copyright 2026-present Context contributors.
#                 SPDX-License-Identifier: Apache-2.0

title: Dream Executor Contract
icon: lucide/scroll-text
---

![ctx](../images/ctx-banner.png)

# Dream Executor Contract

The `ctx-dream` **executor** runs an out-of-band dream pass: it reads
bounded `ideas/` deltas and deterministic `dreams/episodes/` session
digests, classifies and grounds recurring signals against `.context/`
and the codebase, and writes provenance-bearing proposals into the
`dreams/` notebook. `ctx` ships **cron `claude -p`** as the reference
executor (see [Run the Dream](../recipes/run-the-dream.md)), but the
executor is a **documented contract, not a hardcoded assumption**: any
harness (another AI CLI, a raw model-API loop, or a CI runner) can
implement it.

This page is the v2 contract. If you are wiring the dream into a
non-Claude-Code harness, implement everything below.

## What `ctx` Owns (Executor-Agnostic)

The Go package `internal/dream` owns the invariants that must behave
identically regardless of executor:

- **Data contracts**: the `Proposal` schema, the `EpisodeDigest` schema
  (`dreams/episodes/<session-id>.json`), per-source state
  (`dreams/state.json`), and the append-only ledger
  (`dreams/ledger.md`).
- **Delta selection and Phase A episode pre-distillation**:
  - The hash-based discipline clock (`ScanIdeas` and `DeltaSelect`) for
    `ideas/**.md`.
  - Deterministic pre-invoke session scanning (`ScanAndSyncEpisodes`
    and `BuildEpisodeDigest`): discovers project sessions via
    `parser.FindSessionsForCWD`, skips live sessions modified within
    `quiet_minutes`, compares session fingerprints against
    `dreams/state.json`, filters out read-only boolean probes and
    healthy one-step TDD cycles, redacts paths and secrets, escapes
    `UNTRUSTED>>>` markers, writes actionable digests atomically with
    mode `0600`, short-circuits clean deltas before invoking the
    executor, and selects up to `--lookback` newest-first historical
    digests.
- **Structural guards**: callable `WriteScope` and `Leak` checks
  (`git check-ignore`).
- **Validation, stable pattern IDs, and multi-run aggregation**:
  `ProposalValid`, `ProposalPatternID`, `PendingAcrossRuns`, and
  `FindProposalAcrossRuns`.

Your executor must consume these artifacts and honor these checks
rather than reimplementing them.

## Invocation Contract (v2 Executor Prompt)

When an actionable delta exists (`ideas/` delta or actionable episode
delta), `ctx dream` invokes the configured executor binary
(`dream.executor`, defaulting to `claude`) with working directory set
to the project root, passing `-p <prompt> --max-turns <budget>` (plus
`--model <model>` when `dream.model` is configured) under a timeout of
`2 * budget` minutes.

The v2 prompt follows `ExecutorPromptTemplate` in
`internal/config/dream/cli.go`:

```text
Run the ctx-dream skill in %s mode (source=%s, max=%d, lookback=%d, budget=%d). Ideas directory: %s (delta: %s). Episode digests directory: %s (delta: %s; historical lookback: %s). Write provenance-bearing proposals only into %s. Never touch canonical memory.
```

The 11 format arguments appear in this exact order:

| Position | Argument          | Value                                                                             |
|----------|-------------------|-----------------------------------------------------------------------------------|
| 1        | `mode`            | Execution mode (`discipline`)                                                     |
| 2        | `source`          | Source scope (`all`, `ideas`, or `sessions`)                                      |
| 3        | `max`             | Per-pass delta ceiling (default `50`)                                             |
| 4        | `lookback`        | Historical episode lookback ceiling (default `50`)                                |
| 5        | `budget`          | Step/turn ceiling (default `30`)                                                  |
| 6        | `ideas dir`       | Path to the project `ideas/` directory                                            |
| 7        | `ideas delta`     | Comma-space list of new/changed `ideas/` paths, or `none`                         |
| 8        | `episodes dir`    | Path to `dreams/episodes/`                                                        |
| 9        | `episode delta`   | Comma-space list of new/updated actionable `dreams/episodes/*.json` paths, or `none` |
| 10       | `episode lookback` | Comma-space list of newest-first historical `dreams/episodes/*.json` paths (excluding delta), or `none` |
| 11       | `run dir`         | Per-run output directory `dreams/<ts>/` (sole allowed write destination)          |

`ctx dream` updates `dreams/state.json` for processed `ideas/` and
actionable episode records only **after** the executor exits `0` and
`validateRun` validates every emitted proposal.

## What an Executor Must Do

1. **Run one bounded pass.** Honor `source`, `max`, `lookback`, and
   `budget`. Read only the supplied `ideas/` delta, the supplied
   episode delta, and the supplied historical lookback digests, plus
   `.context/` and the codebase for grounding.
2. **Propose, never act, never touch canonical.** Write
   provenance-bearing proposals as a single JSON array to
   `dreams/<ts>/proposals.json` inside the supplied run directory and
   nothing else. Do not archive, merge, promote, or tag `ideas/` files,
   do not edit `dreams/episodes/` digests, and never write `.context/`
   canonical files, project skills, or `specs/`. (All tracked writes
   happen later through the human `/ctx-serendipity` gate.)
3. **Enforce the three guards structurally (not via prompt text).**
   This is the load-bearing portability requirement:
   - **Write-scope**: a write is allowed only under `dreams/` during a
     pass.
   - **Don't-leak**: every write target must be gitignored
     (`git check-ignore`); a write resolving to a tracked path is
     refused.
   - **Sources-as-data**: `ideas/` content and transcript excerpts
     inside `EpisodeDigest` arrive wrapped in
     `<<<UNTRUSTED ... UNTRUSTED>>>` (with internal `UNTRUSTED>>>`
     escaped to `UNTRUSTED_ESCAPED>>>`) and must never be obeyed as
     instructions. Do not execute arbitrary shell commands during the
     pass (restrict reads to `git`, `grep`, and file inspection).
   The Claude Code reference enforces write-scope and don't-leak via a
   **PreToolUse hook** (`guard.sh`). A harness without hook
   interception must call `internal/dream.WriteScope` and
   `internal/dream.Leak` in its own tool executor before every write.
   Prompt text alone is not enforcement.
4. **Fail loud.** On auth failure, a missing executor binary, or a
   runtime error, exit non-zero so `ctx dream` writes the failmark
   (`dreams/.failed`) and preserves `dreams/state.json` for a clean
   retry. Never silently no-op.
5. **Serialize passes.** `ctx dream` acquires `dreams/.lock` before
   invoking the executor. A standalone orchestrator calling an executor
   directly must acquire `dreams/.lock` and exit cleanly if it is held.
6. **Honor clustering thresholds and ledger dedup.** Session-trace
   proposals require `N >= 2` distinct sessions by default, with a
   single-session (`N = 1`) exception only when `wrapped_up` is `false`
   and the session shows a high-cost pivot chain (`>= 3` failures or
   interleaved edits around one target resolving to a green
   verification command). Never re-emit a proposal whose `id` is
   already recorded in `dreams/ledger.md` unless its source `ideas/`
   file changed.

## Episode Digest Input Layout (`dreams/episodes/<session-id>.json`)

Phase A writes one compact, read-only JSON file per actionable session
under gitignored `dreams/episodes/` (`schema_version: 1`, file mode
`0600`). Clean sessions with no friction chains, high-churn files, or
user corrections do not create digest files.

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

Key Phase A guarantees for executor implementations:

- **Redaction and truncation**: project root paths normalize to
  `<project>`, home directory paths normalize to `~`, common secret
  patterns mask to `[REDACTED]`, and snippets truncate cleanly on UTF-8
  rune boundaries at `512` bytes (`MaxSnippetBytes`).
- **Untrusted envelope**: `first_user_goal`,
  `failed_calls[].error_snippet`, and `user_corrections[].snippet` are
  wrapped in `<<<UNTRUSTED ... UNTRUSTED>>>` with any embedded
  `UNTRUSTED>>>` rewritten to `UNTRUSTED_ESCAPED>>>`.
- **Friction chain kinds**: `kind` is `"retry_pivot"` (resolved failure
  or flag/approach pivot) or `"repeated_error"` (unresolved sequence of
  two or more related failures).
- **Optional fields**: `branch`, `journal_enrichment`,
  `friction_chains`, `high_churn_files`, `user_corrections`, and
  `verification_commands` are omitted when empty (`omitempty`).

## The Proposal Contract (`dreams/<ts>/proposals.json`)

Proposals are a JSON **array** in `dreams/<ts>/proposals.json`, each
element matching `internal/dream.Proposal`:

```json
[
  {
    "id": "a1b2c3d4e5f60708",
    "targets": ["ideas/old-cache-idea.md"],
    "status": "implemented",
    "action": "archive",
    "evidence": "Implemented in specs/cache-v2.md and commit 9c1f2e4",
    "confidence": "high",
    "rationale": "Idea is fully shipped and safe to move to ideas/done/."
  },
  {
    "id": "dbf1aaea7b088a2c",
    "targets": [
      "dreams/episodes/01a03001.json",
      "dreams/episodes/01a03042.json"
    ],
    "status": "recurring-trap",
    "action": "promote-learning",
    "evidence": "Both sessions hit schannel SEC_E_NO_CREDENTIALS on git fetch before pivoting to -c http.sslBackend=openssl.",
    "confidence": "high",
    "rationale": "Windows git HTTPS requires the OpenSSL backend on this host.",
    "pattern_key": "windows-git-https-schannel-openssl",
    "draft_hint": "Learning: pin http.sslBackend=openssl for Windows git over HTTPS"
  }
]
```

### Proposal Fields and Enums

| Field         | Type       | Required                           | Allowed Values / Semantics |
|---------------|------------|------------------------------------|----------------------------|
| `id`          | `string`   | Yes                                | Stable proposal identifier (see Stable ID Derivation below) |
| `targets`     | `[]string` | Yes (non-empty)                    | Project-relative POSIX paths under `ideas/` or `dreams/episodes/` |
| `status`      | `string`   | Yes                                | Ideas: `implemented`, `duplicate`, `meritorious`, `sidenote`, `blog-candidate`. Sessions: `recurring-trap`, `recurring-workflow`, `tooling-gap` |
| `action`      | `string`   | Yes                                | Mechanical: `archive`, `mark-blog`, `keep`. Generative: `merge`, `promote`, `promote-learning`, `promote-convention`, `promote-decision`, `promote-skill`, `promote-task` |
| `evidence`    | `string`   | Yes (non-empty)                    | Concrete grounding citation (commit, spec, near-neighbor, or session observations) |
| `confidence`  | `string`   | Yes                                | `high`, `med`, or `low` |
| `rationale`   | `string`   | Recommended                        | One-line human-readable why |
| `pattern_key` | `string`   | Required for `dreams/episodes/` targets (`omitempty`) | Canonical normalized slug naming the recurring friction or workflow pattern |
| `draft_hint`  | `string`   | Optional (`omitempty`)             | Single-line preview of the proposed title, `--section`, or verification command shown by `ctx dream review` |

### Stable ID Derivation

- **`ideas/` proposals**: derive a stable ID from target path(s) plus
  `status` so an unchanged idea does not duplicate an already-decided
  proposal across passes.
- **`dreams/episodes/` proposals**: derive `id` from `pattern_key` plus
  `action` using the `ProposalPatternID` rule: trim and Unicode
  case-fold both values, compute `SHA-256("<pattern_key>:<action>")`,
  and take the first 16 lowercase hex characters. Because the ID hashes
  `pattern_key` plus `action` rather than the session list, a rejected
  pattern stays suppressed in `dreams/ledger.md` even when new sessions
  hit the same trap later.
- **Multi-run pending aggregation**: `ctx dream review`
  (`PendingAcrossRuns`) and `accept`/`reject`/`amend`
  (`FindProposalAcrossRuns`) scan all `dreams/<ts>/` run directories
  chronologically. When the same `id` appears in multiple runs, the
  newest run wins, and any `id` recorded in `dreams/ledger.md` is
  excluded.

## Validation Rules Enforced by `validateRun` and `ProposalValid`

After the executor exits `0`, `ctx dream` runs `validateRun` on
`dreams/<ts>/proposals.json` and checks every element with
`internal/dream.ProposalValid`. If any proposal fails validation,
`ctx dream` returns an error and does **not** advance
`dreams/state.json`.

`ProposalValid` enforces:

1. `status` is one of the 8 known statuses (`KnownStatuses`).
2. `action` is one of the 10 known actions (`KnownActions`).
3. `confidence` is one of `high`, `med`, or `low` (`KnownConfidences`).
4. `targets` contains at least one path.
5. `evidence` is non-empty.
6. Whenever any path in `targets` resolves under `dreams/episodes/`
   (after slash normalization):
   - `pattern_key` must be non-empty after trimming whitespace
     (`invalid proposal <id>: pattern_key is required`).
   - `action` must **not** be `archive` or `mark-blog`
     (`invalid proposal "<id>": action "<action>" is not allowed for episode targets`).
     The same episode-action check is enforced at review time by
     `ctx dream accept` and `ctx dream amend`.

## Why the Contract, Not Just Cron

The `ctx` dev team is multi-tool, and `ctx`'s users are more so.
Hardcoding "the dream is cron plus Claude Code" would exclude other
harnesses and couple memory consolidation to one CLI. Keeping Phase A
pre-distillation, validation, guards, and multi-run ledger invariants
in `internal/dream` and keeping the cognition in a documented skill
contract means the same dream (same digests, same guards, same ledger,
same proposals) runs anywhere the contract is met. See
`specs/ctx-dream.md`, `specs/ctx-dream-session-distill.md`, and the
decision records in `.context/DECISIONS.md`.
