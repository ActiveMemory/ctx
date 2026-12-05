---
#   /    ctx:                         https://ctx.ist
# ,'`./    do you remember?
# `.,'\
#   \    Copyright 2026-present Context contributors.
#                 SPDX-License-Identifier: Apache-2.0

title: Dream
icon: lucide/moon
---

![ctx](../images/ctx-banner.png)

## `ctx dream`

Run a disciplined, out-of-band **dream** pass over the gitignored
`ideas/` folder and local project session transcripts: classify new or
changed ideas against the codebase and specs, distill recurring session
friction into compact digests, and emit gated, provenance-bearing
disposition **proposals** into the `dreams/` notebook for human review.
The dream only ever proposes: it never writes canonical `.context/`
memory autonomously and never acts on a proposal.

The dream is **opt-in and off by default**. Nothing runs until you set
`dream.enabled: true` in `.ctxrc`. See the
[Run the Dream](../recipes/run-the-dream.md) recipe for setup and
`/ctx-serendipity` workflows, and the
[Dream Executor Contract](../reference/dream-executor-contract.md) to
run it under a non-Claude-Code harness.

Invoked with no subcommand, `ctx dream` runs one bounded pass:

1. Validates `--source` (`all`, `ideas`, or `sessions`) before touching
   disk or evaluating cadence.
2. Checks the opt-in and quiet-window trigger gate (unless `--force`)
   and acquires an exclusive lock (`dreams/.lock`).
3. Runs **Phase A** deterministic Go episode pre-distillation (when
   `--source` includes `sessions`), scanning local project transcripts
   via `parser.FindSessionsForCWD` (no prior `ctx journal import`
   required; optional `.context/journal/*.md` frontmatter attaches
   `summary`, `topics`, and `outcome` when present).
   - Active sessions modified within `dream.quiet_minutes` are skipped
     and omitted from `dreams/state.json` so unfinished sessions are
     not distilled prematurely.
   - Read-only boolean probes (`rg`/`grep` exit 1, `git check-ignore`,
     `git diff --quiet`, `test -f`) and healthy one-step TDD cycles
     (`1 fail -> 1 edit -> pass`) are filtered out deterministically.
   - Paths (`<project>`, `~`) and secret patterns are redacted, literal
     `UNTRUSTED>>>` markers are escaped, and actionable digests are
     written atomically to gitignored
     `dreams/episodes/<session-id>.json` after passing both
     `WriteScope` and `Leak` guards.
   - Clean sessions with zero friction chains, zero high-churn files,
     and zero user corrections record their fingerprint in
     `dreams/state.json` without creating empty digest files. If no
     actionable session delta and no `ideas/` delta remain, the pass
     short-circuits (`nothing to dream`, exit `0`) with zero LLM tokens
     spent.
4. Invokes the configured executor (default `claude -p` with the
   `ctx-dream` skill), passing the `ideas/` delta, actionable episode
   delta, and up to `--lookback` historical friction-bearing episode
   digests for cross-session clustering. Fails **loud** (writing
   `dreams/.failed`) if the executor is missing or errors: it never
   silently no-ops.
5. Validates every emitted proposal with `ProposalValid` before
   updating `dreams/state.json` for processed sources.

```bash
ctx dream [flags]
ctx dream <subcommand>
```

**Flags**:

| Flag         | Default              | Description                                                                                         |
|--------------|----------------------|-----------------------------------------------------------------------------------------------------|
| `--source`   | `all` (`dream.source`) | Source scope: `all` (`ideas/` when present plus sessions), `ideas` (v1 behavior), or `sessions`   |
| `--lookback` | `50` (`dream.lookback`) | Maximum historical friction-bearing `dreams/episodes/*.json` digests provided for clustering      |
| `--mode`     | `discipline` (`dream.mode`) | Pass mode (`discipline`; `creative` is deferred)                                               |
| `--max`      | `50` (`dream.max`)   | Maximum new or changed sources processed per pass                                                   |
| `--budget`   | `30` (`dream.budget`) | Step/turn ceiling passed to the executor                                                           |
| `--force`    | `false`              | Bypass the opt-in (`dream.enabled`) and cadence trigger gate for a manual pass                      |

**Examples**:

```bash
ctx dream
ctx dream --source sessions --lookback 30
ctx dream --source ideas --max 20 --force
```

### Configuration in `.ctxrc`

Configure the `dream:` block in `.ctxrc` (all values below show the
shipped defaults):

```yaml
dream:
  enabled: false        # opt-in master switch
  mode: discipline      # discipline (only built mode; creative deferred)
  source: all           # all | ideas | sessions
  lookback: 50          # max historical friction-bearing episode digests
  max: 50               # max new or changed sources processed per pass
  cadence: "30 2 * * *" # cron schedule for cadence gating
  quiet_minutes: 60     # cadence quiet window and live-session skip window
  model: ""             # empty = session default model
  budget: 30            # step/turn ceiling per pass
  executor: ""          # empty = claude -p reference executor
```

`dream.quiet_minutes` serves two roles: between scheduled passes it
prevents back-to-back runs from thrashing, and during Phase A episode
scanning it skips any transcript whose modification time falls inside
the window.

### `ctx dream review`

List pending proposals aggregated across all `dreams/<ts>/` run
directories (those not yet decided in `dreams/ledger.md`), rendered
substance-forward: `id`, `status`, `action`, `confidence`, `targets`,
`evidence`, `why` (`rationale`), and `draft` (`draft_hint`, when
present, previewing the proposed title, target `--section`, or
verification command).

When the same proposal ID appears in multiple runs, the newest run wins.
Multi-run aggregation ensures a later `ideas` or `sessions` pass never
shadows unreviewed proposals from an earlier run. This command is the
read side of the `/ctx-serendipity` garden walk.

```bash
ctx dream review
```

### `ctx dream accept <id>`

Accept a proposal's recommended action. `ctx dream accept` locates
`<id>` across all `dreams/<ts>/` run directories (newest run wins).

- **Mechanical actions** (`archive`, `mark-blog`, `keep`) apply
  immediately with both structural guards (`WriteScope` and `Leak`)
  enforced and a ledger entry recorded. Mechanical `ideas/` actions
  (`archive` and `mark-blog`) are forbidden on `dreams/episodes/`
  targets: episode digests are never moved to `ideas/done/` or edited
  in place.
- **Generative actions** record accepted intent in `dreams/ledger.md`
  without mutating tracked files and hand off completion from the full
  source to `/ctx-serendipity`:
  - `promote`: draft `specs/<name>.md` via `/ctx-spec`.
  - `merge`: merge `ideas/` notes after backing up touched files into
    `dreams/`.
  - `promote-learning`: record a verified trap in
    `.context/LEARNINGS.md` via `ctx learning add`.
  - `promote-convention`: record a project rule in
    `.context/CONVENTIONS.md` via
    `ctx convention add --section <section>`.
  - `promote-decision`: record an architectural rationale in
    `.context/DECISIONS.md` via `ctx decision add`.
  - `promote-skill`: author a reusable workflow in a project-local
    `SKILL.md` via `/ctx-skill-create`.
  - `promote-task`: log a fix-at-source item in `.context/TASKS.md` via
    `ctx task add`.

**Arguments**:

- `id`: the proposal ID (from `ctx dream review`)

**Flags**:

| Flag     | Description                                |
|----------|--------------------------------------------|
| `--note` | Optional human note recorded in the ledger |

**Examples**:

```bash
ctx dream accept a1b2c3
ctx dream accept a1b2c3 --note "good catch"
```

### `ctx dream reject <id>`

Record a rejection in `dreams/ledger.md` across runs with no file
mutation.

- For `ideas/` proposals, dedup-against-seen keeps the proposal
  suppressed unless its source idea file changes.
- For `dreams/episodes/` proposals, every valid proposal requires a
  normalized `pattern_key` and derives its stable ID from
  `pattern_key` plus `action`. A rejected session pattern therefore
  stays suppressed even as future sessions encounter the same trap.

**Arguments**:

- `id`: the proposal ID

**Flags**:

| Flag     | Description                                |
|----------|--------------------------------------------|
| `--note` | Optional human note recorded in the ledger |

**Examples**:

```bash
ctx dream reject a1b2c3
ctx dream reject a1b2c3 --note "still relevant"
```

### `ctx dream amend <id> --action <action>`

Apply a different action than the one proposed, locating `<id>` across
all runs and recording the decision as `amended` (original provenance
preserved). Mechanical `ideas/` actions (`archive` and `mark-blog`) are
refused on `dreams/episodes/` targets.

**Arguments**:

- `id`: the proposal ID

**Flags**:

| Flag       | Description                                                                                                                                    |
|------------|------------------------------------------------------------------------------------------------------------------------------------------------|
| `--action` | Action to apply instead: `archive`, `merge`, `promote`, `promote-learning`, `promote-convention`, `promote-decision`, `promote-skill`, `promote-task`, `mark-blog`, or `keep` |
| `--note`   | Optional human note recorded in the ledger                                                                                                     |

**Examples**:

```bash
ctx dream amend a1b2c3 --action keep
ctx dream amend a1b2c3 --action promote-task --note "fix the CLI flag instead"
ctx dream amend a1b2c3 --action archive --note "superseded"
```

**See also**: [Run the Dream](../recipes/run-the-dream.md),
[Dream Executor Contract](../reference/dream-executor-contract.md).
