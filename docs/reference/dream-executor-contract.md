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
bounded `ideas/` deltas and, when the user opted in, deterministic
`dreams/episodes/` session digests, classifies and grounds recurring
signals against `.context/` and the codebase, and writes
provenance-bearing proposals into the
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
    `parser.FindSessionsForCWDFiltered`, skipping unchanged transcripts
    that held no session of this project (`dreams/sessions-index.json`),
    keeps history copied into a forked or continued session in the
    earlier session only, skips the dream's own executor sessions (a
    typed user turn that starts with the executor prompt lead-in, see
    below), live sessions modified within `quiet_minutes`, and
    transcripts it cannot stat (warned on stderr, retried next pass),
    compares session fingerprints against
    `dreams/state.json`, filters out read-only boolean probes and
    healthy one-step TDD cycles, redacts paths and secrets, escapes
    `UNTRUSTED>>>` markers, writes actionable digests atomically with
    mode `0600`, removes the earlier digest of a session that lost its
    last friction signal, short-circuits clean deltas before invoking
    the executor, and selects up to `--lookback` newest-first
    historical digests.
- **Structural guards**: callable `WriteScope` and `Leak` checks
  (`git check-ignore`).
- **Validation, stable pattern IDs, and multi-run aggregation**:
  `ProposalValid`, `ProposalPatternID`, `PendingAcrossRuns`, and
  `FindProposalAcrossRuns`.
- **Retention**: `Prune` removes run directories, episode digests, and
  the review's completion drafts (`dreams/drafts/`) older than
  `dream.retention_days` at the start of each pass.

Your executor must consume these artifacts and honor these checks
rather than reimplementing them.

## Invocation Contract (v2 Executor Prompt)

When an actionable delta exists (`ideas/` delta or actionable episode
delta), `ctx dream` creates the pass's run directory
`dreams/staging/<ts>/`, writes its embedded `ctx-dream` skill to
`SKILL.md` there, and invokes the configured executor binary
(`dream.executor`, defaulting to `claude`) with working directory set
to the project root under a timeout of `2 * budget` minutes, passing
these arguments:

| Argument                                        | Effect on the Claude Code reference                                       |
|-------------------------------------------------|---------------------------------------------------------------------------|
| `-p <prompt>`                                   | Headless run of the prompt below                                          |
| `--max-turns <budget>`                          | Step/turn ceiling                                                         |
| `--model <model>`                               | Only when `dream.model` is configured                                     |
| `--tools Read,Grep,Glob,Write`                  | The only tools that exist: no shell, web, subagent, or skill tools        |
| `--permission-mode dontAsk`                     | Never prompts: denies a call no `--allowedTools` or settings rule allows  |
| `--allowedTools Edit(./dreams/staging/<ts>/**)` | Pre-approves writes under the run directory only (Edit rules cover Write) |
| `--strict-mcp-config`                           | Loads no MCP servers                                                      |

The write rule names the run directory relative to the project root
with forward slashes; the arguments are the same on Linux, macOS, and
Windows. A custom `dream.executor` receives exactly these arguments,
so it must accept or ignore Claude Code's flags.

The run directory stays under `dreams/staging/` while the executor
runs and `ctx dream` validates its output. Only then does `ctx dream`
publish it as `dreams/<ts>/`, with one rename, so review never lists a
run before it is validated (see
[Validation Rules](#validation-rules-enforced-by-validaterun-and-proposalvalid)).

The v2 prompt follows `ExecutorPromptTemplate` in
`internal/config/dream/cli.go`:

```text
Run the ctx-dream skill at %s in %s mode (source=%s, max=%d, lookback=%d, budget=%d). Ideas directory: %s (delta: %s). Episode digests directory: %s (delta: %s; historical lookback: %s). Write provenance-bearing proposals only into %s. Never touch canonical memory.
```

Every executor prompt since v1 starts with `Run the ctx-dream skill `
(`ExecutorPromptPrefix`). Phase A skips any session with a typed user
turn that starts with it, so pass the prompt to the model verbatim, or
the dream mines its own runs as friction.

The 12 format arguments appear in this exact order:

| Position | Argument           | Value                                                                                                                                      |
|----------|--------------------|--------------------------------------------------------------------------------------------------------------------------------------------|
| 1        | `skill`            | Path of the staged `SKILL.md` in the run directory                                                                                         |
| 2        | `mode`             | Execution mode (`discipline`)                                                                                                              |
| 3        | `source`           | Source scope: `ideas` by default; `sessions` or `all` only when the user opted in. With `ideas`, the episode delta and lookback are `none` |
| 4        | `max`              | Per-pass ceiling on the `ideas/` and episode deltas combined, `ideas/` first (default `50`)                                                |
| 5        | `lookback`         | Historical episode lookback ceiling (default `50`)                                                                                         |
| 6        | `budget`           | Step/turn ceiling (default `30`)                                                                                                           |
| 7        | `ideas dir`        | Path to the project `ideas/` directory                                                                                                     |
| 8        | `ideas delta`      | Comma-space list of new/changed `ideas/` paths, or `none`                                                                                  |
| 9        | `episodes dir`     | Path to `dreams/episodes/`                                                                                                                 |
| 10       | `episode delta`    | Comma-space list of new/updated actionable `dreams/episodes/*.json` paths, or `none`                                                       |
| 11       | `episode lookback` | Comma-space list of newest-first historical `dreams/episodes/*.json` paths (excluding delta), or `none`                                    |
| 12       | `run dir`          | Per-run output directory `dreams/staging/<ts>/` (sole allowed write destination), published as `dreams/<ts>/` after validation             |

`ctx dream` updates `dreams/state.json` for processed `ideas/` and
actionable episode records only **after** the executor exits `0`, the
repository outside the run directory is unchanged, `validateRun`
reads a parseable `proposals.json` and copies the digests the kept
proposals cite into the run directory, and the run is published as
`dreams/<ts>/`. A proposal that `validateRun`
drops is dropped on its own and does not hold state back (see
[Validation Rules](#validation-rules-enforced-by-validaterun-and-proposalvalid)).

## What an Executor Must Do

1. **Run one bounded pass.** Honor `source`, `max`, `lookback`, and
   `budget`. Read only the supplied `ideas/` delta, the supplied
   episode delta, and the supplied historical lookback digests, plus
   `.context/` and the codebase for grounding. Treat episode digests as
   Tier-0 private content. They carry excerpts from every supported
   session source (Claude Code, Codex, Copilot Chat, Copilot CLI, and
   `.context/sessions/`), not only from your harness. Everything the
   executor reads goes to the model it calls, so tell your users which
   provider that is.
2. **Propose, never act, never touch canonical.** Write
   provenance-bearing proposals as a single JSON array to
   `proposals.json` inside the supplied run directory and
   nothing else; write `[]` when nothing qualifies. Do not archive,
   merge, promote, or tag `ideas/` files, do not edit
   `dreams/episodes/` digests, and never write `.context/` canonical
   files, project skills, or `specs/`. (All tracked writes happen later
   through the human `/ctx-serendipity` gate.)
3. **Stay bounded structurally (not via prompt text).** This is the
   load-bearing portability requirement. `ctx dream` bounds a pass on
   two levels:
   - **Executor tools**: the arguments above give the Claude Code
     reference no shell and pre-approve writes only under the run
     directory. A custom executor receives the same arguments and must
     enforce the same bounds in its own tool layer: no shell, and a
     write only under the run directory that also passes
     `internal/dream.WriteScope` and `internal/dream.Leak` (the target
     must be gitignored, `git check-ignore`).
   - **Go tree check, for every executor**: `ctx dream` snapshots
     `HEAD` and `git status` outside the run directory (porcelain v1,
     untracked files included, renames off, with a content hash of each
     listed file) before and after the executor. Any difference fails
     the pass with an error that names the changed paths, never their
     content. A change from anything else during the run, such as the
     user's own edits or a hook, fails the pass the same way.
   - **Sources-as-data**: `ideas/` content and transcript excerpts
     inside `EpisodeDigest` arrive wrapped in
     `<<<UNTRUSTED ... UNTRUSTED>>>` (with internal `UNTRUSTED>>>`
     escaped to `UNTRUSTED_ESCAPED>>>`) and must never be obeyed as
     instructions. Your proposals' `evidence`, `rationale`, and
     `draft_hint` are derived from them, so `ctx dream review` prints
     those fields inside the same envelope, with control characters
     removed, for the reviewing agent.
   Residual limits: the executor may read any file inside the project,
   and a write to a gitignored path outside the run directory is
   invisible to the tree check (a broad Write or Edit rule in the
   user's own Claude Code settings still applies under `dontAsk`).
   The pass needs a git work tree and git 2.18 or newer
   (`--no-renames`).
4. **Fail loud.** On auth failure, a missing executor binary, or a
   runtime error, exit non-zero so `ctx dream` writes the failmark
   (`dreams/.failed`), moves the run to `dreams/failed/<ts>/` (out of
   review, kept for inspection), and preserves `dreams/state.json` for
   a clean retry. An exit `0` without `proposals.json` in the run
   directory, or with a repository change outside it, fails the pass
   the same way. The next successful pass removes the failmark. Never
   silently no-op.
5. **Serialize passes.** `ctx dream` holds an exclusive OS lock on
   `dreams/.lock` for the whole pass: `flock` on Unix, an open with no
   sharing on Windows. A standalone orchestrator calling an executor
   directly must take the same lock (on Linux, for example,
   `flock -n dreams/.lock <command>`) and exit cleanly if it is held.
   Never delete the file or treat its existence as the lock: the OS
   releases the lock when the holder exits, and the file stays.
6. **Honor clustering thresholds and ledger dedup.** Session-trace
   proposals require `N >= 2` distinct sessions, cited as digests in
   `targets`, with a single-session (`N = 1`) exception only when
   `wrapped_up` is `false` and the session shows a high-cost pivot
   chain: a friction chain with `>= 3` `failed_calls` that a pivot
   resolved (`resolved_by` set), or `high_churn_files` together with
   a green `verification_commands` entry. `ctx dream` enforces this
   threshold and drops a proposal below it. Leave `id` empty:
   `ctx dream` assigns it. Skip a session pattern whose `pattern_key`
   is already decided in `dreams/ledger.md`, whatever action you would
   now recommend, and keep a decided pattern's `pattern_key` rather
   than coining a new slug for it. Do not re-propose an `ideas/` file
   that is already decided unless it changed. The ledger only records
   decisions made in this working tree, so also ground every candidate
   against the tracked canonical files (`.context/`, `specs/`, project
   skills) and never propose a pattern they already record. Phase A
   digests history copied into a forked or continued session only
   once, so each digest's `session_id` is a distinct occurrence.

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
  `<project>`, the current user's home directory paths normalize to
  `~` (Phase A refuses to scan sessions when that directory cannot be
  resolved), common secret patterns mask to `[REDACTED]`, and snippets
  stay within `512` bytes (`MaxSnippetBytes`): a longer snippet keeps
  its head and its tail, joined by a `...` line and cut cleanly on
  UTF-8 rune boundaries, so the failure lines at the end of tool
  output (for example Go `FAIL` lines) survive. Masked patterns: PEM
  private keys, `Bearer` and `Authorization: Basic` credentials, JWTs,
  OpenAI/Anthropic (`sk-`), GitHub (`ghp_`, `github_pat_`), AWS
  (`AKIA`), Slack (`xox?-`, `xapp-`), Stripe (`sk_`/`rk_` live and
  test), Google (`AIza`) and GitLab (`glpat-`) keys, `user:password@`
  in URLs, and `KEY=value` / `Header: value` pairs whose name ends in
  `API_KEY`, `API-Key`, `apiKey`, `SECRET`, `TOKEN`, `PASSWORD` and
  similar. Redaction is best-effort pattern matching: credentials in
  other formats (for example `curl -u user:pass`) pass through
  unchanged.
- **Untrusted envelope**: `first_user_goal`,
  `failed_calls[].error_snippet`, and `user_corrections[].snippet` are
  wrapped in `<<<UNTRUSTED ... UNTRUSTED>>>` with any embedded
  `UNTRUSTED>>>` rewritten to `UNTRUSTED_ESCAPED>>>`. `ctx dream
  review` wraps a proposal's `evidence`, `rationale`, and `draft_hint`
  the same way, with control characters removed.
- **Friction chain kinds**: `kind` is `"retry_pivot"` (resolved failure
  or flag/approach pivot) or `"repeated_error"` (unresolved sequence of
  two or more related failures).
- **User text only**: `first_user_goal` and `user_corrections` come
  from turns the person typed; records the harness writes into the
  user role (skill and command bodies, compaction summaries, task
  notifications) are skipped. A turn counts as a correction only for
  redirecting phrasing such as "use X instead", "wrong", "revert",
  or a negative imperative ("don't", "do not", "never") that opens a
  sentence or clause or follows "please", "no", or "but";
  statements like "I don't see output" do not count.
- **Optional fields**: `branch`, `journal_enrichment`,
  `friction_chains`, `high_churn_files`, `user_corrections`, and
  `verification_commands` are omitted when empty (`omitempty`).

## The Proposal Contract (`dreams/<ts>/proposals.json`)

Proposals are a JSON **array** in the run directory's `proposals.json`
(`dreams/<ts>/proposals.json` once published), each
element matching `internal/dream.Proposal`:

```json
[
  {
    "id": "",
    "targets": ["ideas/old-cache-idea.md"],
    "status": "implemented",
    "action": "archive",
    "evidence": "Implemented in specs/cache-v2.md and internal/cache/store.go",
    "confidence": "high",
    "rationale": "Idea is fully shipped and safe to move to ideas/done/."
  },
  {
    "id": "",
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
| `id`          | `string`   | No: leave empty                    | Stable proposal identifier that `ctx dream` assigns, replacing any value written (see Stable ID Derivation below) |
| `targets`     | `[]string` | Yes (non-empty)                    | Project-relative POSIX paths under `ideas/` or `dreams/episodes/` |
| `status`      | `string`   | Yes                                | Ideas: `implemented`, `duplicate`, `meritorious`, `sidenote`, `blog-candidate`. Sessions: `recurring-trap`, `recurring-workflow`, `tooling-gap` |
| `action`      | `string`   | Yes                                | Mechanical: `archive`, `mark-blog`, `keep`. Generative: `merge`, `promote`, `promote-learning`, `promote-convention`, `promote-decision`, `promote-skill`, `promote-task` |
| `evidence`    | `string`   | Yes (non-empty)                    | Concrete grounding citation (file, spec, near-neighbor, or session observations) |
| `confidence`  | `string`   | Yes                                | `high`, `med`, or `low` |
| `rationale`   | `string`   | Recommended                        | One-line human-readable why |
| `pattern_key` | `string`   | Required for `dreams/episodes/` targets (`omitempty`) | Canonical normalized slug naming the recurring friction or workflow pattern |
| `draft_hint`  | `string`   | Optional (`omitempty`)             | Single-line preview of the proposed title, `--section`, or verification command shown (inside the untrusted envelope) by `ctx dream review` |

### Stable ID Derivation

`ctx dream` assigns every `id` in `validateRun`
(`FinalizeProposals`), so the same proposal gets the same ID whichever
executor wrote it. Each ID is the first 16 lowercase hex characters of
a SHA-256 hash:

- **`ideas/` proposals**: the hash covers the targets, normalized to
  POSIX paths, sorted, and deduplicated, each paired with the SHA-256
  hash of the file's current content (`<target>:<content-hash>`, one
  per line), followed by `status`. An unchanged idea keeps its ID, so
  a decided proposal is not re-surfaced; an edited idea gets a new ID
  and is reviewed again.
- **`dreams/episodes/` proposals**: the hash covers `pattern_key`
  alone, trimmed and Unicode case-folded (`ProposalPatternID`).
  Because the ID hashes neither the session list nor the action, a
  pattern decided in this working tree's `dreams/ledger.md` stays
  suppressed even when new sessions hit the same trap later, whatever
  action a later run recommends. To choose a different remedy than the
  one proposed, amend the proposal instead of rejecting it.
- **Merge**: proposals in one run that share an ID are merged into
  the first one: targets are unioned and sorted, differing `evidence`
  is joined, and the first proposal's other fields are kept.
- **Multi-run pending aggregation**: `ctx dream review`
  (`PendingAcrossRuns`) and `accept`/`reject`/`amend`
  (`FindProposalAcrossRuns`) scan all retained `dreams/<ts>/` run
  directories chronologically; runs older than `dream.retention_days`
  are pruned at the start of each pass. A run whose `proposals.json`
  cannot be read, and a stored proposal that fails `ProposalValid`,
  are skipped with a warning. When the same `id` appears in multiple
  runs, the newest run wins; a newer run also supersedes an older
  proposal on the same `ideas/` target or the same `pattern_key`. A
  proposal whose target is gone (an episode target counts while its
  run holds the frozen copy) is hidden. `ctx dream review` excludes
  any `id` recorded in `dreams/ledger.md`, and `accept`, `reject`, and
  `amend` refuse it (`dream: proposal "<id>" is already decided`).
  Runs under `dreams/staging/` and `dreams/failed/` are never read.

## Validation Rules Enforced by `validateRun` and `ProposalValid`

After the executor exits `0`, `ctx dream` runs `validateRun` on the
run directory's `proposals.json`. It assigns every ID (see
[Stable ID Derivation](#stable-id-derivation)), checks every element
with `internal/dream.ProposalValid` and the digest and threshold rules
below, and merges proposals that share an ID. A proposal that fails is
dropped on its own: `ctx dream` prints it with its reason, keeps it in
the run's `proposals.invalid.json`, rewrites `proposals.json` with
the kept ones (`[]` when none are left), and still advances
`dreams/state.json`, so the same delta is not sent again. It then
copies every digest a kept proposal cites to the run's
`episodes/<session-id>.json`: `ctx dream review` names
these frozen copies on a `snapshot:` line, and `/ctx-serendipity`
reads them, so the evidence stays as it was when the proposal was
made even after later passes rewrite the live digest. A
`proposals.json` that cannot be read or parsed, or a digest that
cannot be copied, fails the pass instead: `ctx dream` returns an
error, writes the failmark, moves the run to `dreams/failed/<ts>/`,
and does **not** advance `dreams/state.json`. A validated run is then
published by renaming `dreams/staging/<ts>/` to `dreams/<ts>/`; the
rename never merges into an existing `dreams/<ts>/`, and a failed
rename fails the pass the same way
(`dream: publish run <path>: <cause>`).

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

`validateRun` also enforces, for every proposal with
`dreams/episodes/` targets:

1. Each episode target names an existing digest
   `dreams/episodes/<session-id>.json`
   (`invalid proposal <id>: targets has unknown value "<target>"`).
2. After proposals that share an ID are merged, the targets cite
   at least 2 distinct session digests (`MinEpisodeSessions`), or one
   digest whose session was not wrapped up (`wrapped_up: false`) and
   either resolved a friction chain after `>= 3` failed calls
   (`PivotMinFailures`, with `resolved_by` set) or lists
   `high_churn_files` together with a green `verification_commands`
   entry
   (`invalid proposal <id>: needs 2 distinct sessions or one unwrapped session with a high-cost pivot chain`).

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
