---
#   /    ctx:                         https://ctx.ist
# ,'`./    do you remember?
# `.,'\
#   \    Copyright 2026-present Context contributors.
#                 SPDX-License-Identifier: Apache-2.0

title: Run the Dream
icon: lucide/moon
---

![ctx](../images/ctx-banner.png)

## The Problem

Two kinds of project signal quietly decay between coding sessions:

- Notes in your gitignored `ideas/` folder go stale, duplicate existing
  specs, or describe features that have already shipped.
- Early-session dead ends, repeated command failures, flag pivots,
  high-churn file edits, and working verification commands get
  compressed away before `/ctx-wrap-up` or vanish completely when a
  session closes without a wrap-up ceremony.

The **dream** is a scheduled, out-of-band pass that consolidates
`ideas/` and, when you opt in, session traces without polluting your
live coding context. Under **Option B**, it only ever proposes: it
never writes canonical `.context/` files autonomously and never acts
on a proposal. You review pending proposals
in a ~15-minute `/ctx-serendipity` garden walk and decide what to
accept, reject, amend, or skip.

The dream is **opt-in and off by default**. Nothing runs until you turn
it on, and session traces are a second opt-in: a pass reads them only
when `--source` or `dream.source` names `sessions` or `all`. This
recipe wires it up for Claude Code (the reference executor).
To run it under a different harness, see the
[Dream Executor Contract](../reference/dream-executor-contract.md).

## How a Pass Works

1. **Phase A: deterministic Go episode pre-distillation (zero LLM
   tokens).** When you opt in with `--source sessions` or `all`,
   `ctx dream` scans local project transcripts directly via
   `parser.FindSessionsForCWDFiltered` (no prior `ctx journal import`
   required; matching `.context/journal/*.md` frontmatter attaches
   optional `summary`, `topics`, and `outcome`). Unchanged transcripts
   that held no session of this project are skipped without parsing
   (`dreams/sessions-index.json`; the first opted-in pass parses every
   local transcript once). The dream's own executor sessions and
   active sessions modified within `quiet_minutes` are skipped, and a
   transcript that cannot be stat'ed is skipped with a stderr warning
   and retried on the next pass instead of failing the run. History that a
   forked or continued session copied from an earlier one counts once.
   Go filters out read-only boolean probes
   (`rg`/`grep` exit 1, `git check-ignore`, `git diff --quiet`,
   `test -f`) and healthy one-step TDD loops, redacts paths and secret
   patterns, escapes `UNTRUSTED>>>` markers, and writes compact
   `dreams/episodes/<session-id>.json` digests; a session that lost
   its last friction signal loses its earlier digest. If new sessions
   are clean and no `ideas/` delta exists, `ctx dream` records state
   and exits `0` without calling the LLM.
2. **Phase B: headless semantic clustering.** When an actionable delta
   exists, `ctx dream` invokes the configured executor over the new
   `ideas/` delta, new `dreams/episodes/` digests, up to `--lookback`
   historical friction-bearing digests, `.context/`, and the codebase.
   The executor can read and search the project but write only inside
   its staging run directory `dreams/staging/<ts>/` (step 3 below).
   Surviving proposals are written to its `proposals.json`, and
   `ctx dream` finalizes them: it
   assigns every ID (a session proposal's ID derives from its
   `pattern_key` alone), merges proposals that share an ID, and drops
   each one that fails validation, cites a missing digest, or falls
   below the session threshold, with a printed reason, into the run's
   `proposals.invalid.json`. The threshold is `N >= 2`
   distinct sessions, with a single-session exception for an unwrapped
   session that hit a high-cost pivot chain (3 or more failed calls
   before the pivot, or churned files and a green verification
   command). The digests each kept proposal cites are copied into the
   run's `episodes/`, and the rest stay for review. Only then does
   `ctx dream` publish the run as `dreams/<ts>/`, with one rename, so
   review never lists a run before it is validated.
3. **Phase C: `/ctx-serendipity` human gate.** Pending proposals are
   aggregated across the retained `dreams/<ts>/` runs so alternating
   `ideas` and `sessions` passes never shadow one another; each pass
   prunes runs older than `dream.retention_days` (default `30`), which
   keeps the queue bounded. Human-accepted proposals
   dispatch to canonical `.context/` files, project skills, `specs/`,
   or `ideas/` after Tier-0 to Tier-1 sanitization.

## Prerequisites

- A `ctx` project (a git working tree with `.context/`) and git 2.18
  or newer.
- The `ctx-serendipity` skill installed (shipped with `ctx setup`).
  `ctx dream` stages its own copy of the `ctx-dream` skill for each
  pass.
- An `ideas/` folder at the project root (gitignored): the default
  source. Without it a default pass has nothing to do; an opted-in
  `--source sessions` pass does not need it.
- A non-interactive Claude Code credential for scheduled cron passes
  (cron has no interactive fallback).

## 1. Enable It in `.ctxrc`

Add a `dream:` section. `enabled: false` is the default, so set it to
`true`:

```yaml
dream:
  enabled: true
  mode: discipline      # discipline is the only built mode
  source: ideas         # ideas | sessions | all (sessions/all opt in)
  lookback: 50          # max historical friction-bearing episode digests
  max: 50               # max new or changed sources per pass (ideas/ first)
  quiet_minutes: 60     # cadence quiet window and live-session skip window
  cadence: "30 2 * * *" # cron schedule you will install below
  budget: 30            # step/turn ceiling per pass
  model: ""             # empty = the session default model
  executor: ""          # empty = the claude -p reference executor
  retention_days: 30    # days a run, digest, or draft is kept
```

`source: ideas` (the default, also when the line is absent) triages
`ideas/` only. Set `source: sessions` to distill session traces only,
or `source: all` to consolidate both; these two read your local AI
session transcripts, so they are an explicit opt-in.

!!! warning "Session Traces Leave the Machine"
    With `source: sessions` or `all`, the pass reads every session
    `ctx` finds for this project (Claude Code, Codex, Copilot Chat,
    Copilot CLI, and `.context/sessions/`), and excerpts from their
    digests reach the executor's model provider (Anthropic for the
    default `claude -p`), whichever tool wrote the transcript. Only the
    project root and your home directory are rewritten to placeholders,
    and known secret formats are masked. Paths under any other home
    directory and secrets in unknown formats are sent as recorded. See
    [Session Traces Are Opt-In](../cli/dream.md#session-traces-are-opt-in).

`max` is one budget for the whole pass: `ideas/` files take it first
and sessions get the remainder, newest first. Anything left over waits
for the next pass.

`lookback`, `max`, and `budget` are positive integers; leave one out to
keep its default. On the command line, `--lookback`, `--max`, and
`--budget` reject `0` and negative values instead of silently using the
default.

## 2. Confirm `dreams/` Is Gitignored

The dream writes its notebook (proposals, `dreams/episodes/` digests,
per-source state, ledger, backups) to a root-level `dreams/` directory.
It holds Tier-0 private working material, so it **must** stay
gitignored. `ctx init` adds the entry, and the don't-leak guard refuses
any write that resolves to a tracked path. Verify:

```bash
git check-ignore dreams && echo "ok: dreams/ is ignored"
```

## 3. Know What the Pass Enforces

`ctx dream` bounds the executor itself; there is no hook or settings
file to wire. Every pass:

- stages the `ctx-dream` skill into its staging run directory
  `dreams/staging/<ts>/` and points the prompt at the staged copy;
- runs the executor with only the Read, Grep, Glob, and Write tools,
  in `dontAsk` permission mode, with writes approved only under the
  staging run directory, and without MCP servers;
- compares `git status` and `HEAD` outside the staging run directory
  before and after the executor, and fails the pass, naming the
  changed paths, if anything else in the repository changed;
- fails the pass if the executor exits without writing
  `proposals.json` in the staging run directory;
- publishes the validated run as `dreams/<ts>/` with one rename, and
  fails the pass if the rename fails.

A failed pass writes `dreams/.failed`, keeps the run under
`dreams/failed/<ts>/`, and leaves `dreams/state.json` alone.

Two limits remain. The executor may read any file in the project, and
a write to a gitignored path outside the staging run directory is
invisible to the `git status` check; a broad Write or Edit rule in
your own Claude Code settings still applies under `dontAsk`. Anything
else that changes
the repository while the executor runs, such as your own edits or a
hook, also fails the pass.

## 4. Install the Cron Entry

Run one pass nightly. `ctx dream` checks the gate (skipping when no
actionable delta exists or the quiet window has not elapsed), takes
an OS lock on `dreams/.lock` (released even if the pass is killed),
runs Phase A episode pre-distillation when you opted in to session
traces, and invokes the executor only when an actionable delta
remains:

```cron
30 2 * * *  cd /path/to/project && PATH=/usr/local/bin:$PATH ctx dream >> ~/.ctx/dream.cron.log 2>&1
```

You can also run manual passes scoped to a specific source or lookback
window:

```bash
ctx dream --force                             # ideas/ only (the default)
ctx dream --source all --force                # opt in: ideas plus session traces
ctx dream --source sessions --lookback 30 --force
ctx dream --source ideas --max 20 --force
```

!!! warning "Cron's PATH Is Minimal"
    Cron will not see a node/nvm-managed `claude` or even `ctx` unless
    you set `PATH` in the entry (as above). If the executor binary is
    not found, `ctx dream` fails **loud**: it writes `dreams/.failed`,
    keeps the failed run under `dreams/failed/<ts>/`, and leaves
    `dreams/state.json` alone so the next pass retries. It never
    silently no-ops.

## 5. Review and Route Findings in `/ctx-serendipity`

Walk the garden when pending proposals are waiting:

```text
/ctx-serendipity
```

`/ctx-serendipity` calls `ctx dream review`, which merges undecided
proposals across the retained `dreams/<ts>/` runs: the newest run wins
per ID and per `ideas/` file or session `pattern_key`, unreadable runs
and invalid proposals are skipped with a warning, proposals whose
target is gone are hidden, and decisions already recorded in
`dreams/ledger.md` are filtered out. Each item is
presented substance-forward with its targets, status, recommended
action, evidence, confidence, rationale, and optional `draft_hint`
preview. A session proposal also lists its `snapshot`: the frozen
copies of the episode digests it cites, under `dreams/<ts>/episodes/`.
The evidence, rationale, and `draft_hint` text prints inside
`<<<UNTRUSTED ... UNTRUSTED>>>`, with control characters removed: the
executor wrote it from untrusted sources, so `/ctx-serendipity` reads it
as data and never copies the markers into a draft.

Choose **accept**, **reject**, **amend**, or **skip** per proposal with
no pressure to clear the list:

- **Mechanical dispositions (`ideas/` only):** `archive`, `mark-blog`,
  and `keep` apply immediately via `ctx dream accept`. Mechanical
  `archive` and `mark-blog` actions are rejected on `dreams/episodes/`
  targets.
- **Generative dispositions:** these write a file, so the accept (or
  amend) completes them in the same step, and `dreams/ledger.md`
  records the decision only after the write succeeds; a bare
  `ctx dream accept <id>` writes and records nothing.
  `/ctx-serendipity` drafts the completion from the full source idea,
  or from the frozen `EpisodeDigest` copies on the `snapshot` line,
  which keep the evidence the proposal was made from after later
  passes rewrite the live digest. For an entry it shows you the
  `--dry-run` output and writes only on your explicit yes:

| Accepted Action      | Completion                                                        | Artifact Written               |
|----------------------|-------------------------------------------------------------------|--------------------------------|
| `promote-learning`   | `--json-file <draft>`                                             | `.context/LEARNINGS.md`        |
| `promote-convention` | `--json-file <draft>` with a `section`                            | `.context/CONVENTIONS.md`      |
| `promote-decision`   | `--json-file <draft>`                                             | `.context/DECISIONS.md`        |
| `promote-skill`      | `--file <SKILL.md>` written directly (`Steps`, `Don't`, `Verify`) | Project-local `SKILL.md`       |
| `promote-task`       | `--json-file <draft>` with a `section`                            | `.context/TASKS.md`            |
| `promote`            | `--file specs/<name>.md` drafted with `/ctx-spec`                 | `specs/<name>.md`              |
| `merge`              | `--file <ideas file>`, merged after a backup                      | `ideas/<file>.md` (gitignored) |

A draft is a JSON file in the `ctx <noun> add --json-file` shape under
the gitignored `dreams/drafts/`; a pass prunes drafts older than
`dream.retention_days`.

Before crossing the Tier-0 (`dreams/`, `ideas/`) to Tier-1 (tracked
`.context/`, skills, `specs/`) boundary on any accepted `promote-*` or
`promote` action, `/ctx-serendipity` verifies sanitization: no absolute
user paths, no secrets or tokens, and generalized project-relative
phrasing rather than verbatim private transcript excerpts. `ctx dream`
enforces the mechanical part: in every draft field it drops terminal
control characters, rewrites the project root and your home
directory, masks known secret formats, and escapes a line that would
start an entry header or a task checkbox; it refuses a draft that
copies the `<<<UNTRUSTED ... UNTRUSTED>>>` markers, and refuses a spec
or a skill that still holds a project or home path, a known secret
format, terminal control characters, or transcript residue.

Rejections are recorded in `dreams/ledger.md`. Because session-cluster
proposals derive their stable ID from `pattern_key` alone, a rejected
session pattern stays suppressed even when later sessions hit the same
trap, whatever action a later run recommends. To pick a different
remedy than the one proposed, amend the proposal instead of rejecting
it.

The ledger is local to this working tree (it lives in the gitignored
`dreams/`). Teammates, other clones, and other worktrees keep their own,
so a rejection here does not suppress the pattern there. The shared
record is the tracked canonical files: before it writes a `promote` or
`promote-*` proposal, `/ctx-serendipity` checks them and offers `keep`
instead when the pattern is already captured.

Each ID is decided once: `accept`, `reject`, and `amend` refuse an ID
the ledger already records. A skipped proposal stays pending until the
newest run that proposed it is older than `dream.retention_days`
(default `30`); it then expires without a ledger entry, which is not a
rejection.

You can also drive the review CLI directly:

```bash
ctx dream review
ctx dream accept <id>
ctx dream accept <id> --json-file dreams/drafts/<id>.json --dry-run
ctx dream accept <id> --json-file dreams/drafts/<id>.json
ctx dream accept <id> --file specs/<name>.md
ctx dream reject <id>
ctx dream amend <id> --action promote-task --json-file dreams/drafts/<id>.json
```

## What It Will Never Do

- Write canonical `.context/` files (`DECISIONS.md`, `LEARNINGS.md`,
  `CONVENTIONS.md`, `CONSTITUTION.md`, `TASKS.md`), project skills, or
  `specs/` during a background dream pass. Ever.
- Read your session transcripts unless you opt in with
  `--source sessions` or `all` (or `dream.source`). `--force` does not
  change the source scope.
- Act on a proposal without explicit human approval. Every tracked write
  passes through the `/ctx-serendipity` gate and Tier-0 to Tier-1
  sanitization.
- Run shell commands during the headless clustering pass: the executor
  gets only Read, Grep, Glob, and Write, with writes approved only
  inside its staging run directory. A repository change `git status` sees
  outside that directory fails the pass (see step 3 for the limits).
- Apply destructive `ideas/` actions (`archive`, `mark-blog`) to
  `dreams/episodes/` digests.

**See also**: [`ctx dream` CLI Reference](../cli/dream.md),
[Dream Executor Contract](../reference/dream-executor-contract.md).
