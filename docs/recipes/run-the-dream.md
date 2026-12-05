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

The **dream** is a scheduled, out-of-band pass that consolidates both
sources without polluting your live coding context. Under **Option B**,
it only ever proposes: it never writes canonical `.context/` files
autonomously and never acts on a proposal. You review pending proposals
in a ~15-minute `/ctx-serendipity` garden walk and decide what to
accept, reject, amend, or skip.

The dream is **opt-in and off by default**. Nothing runs until you turn
it on. This recipe wires it up for Claude Code (the reference executor).
To run it under a different harness, see the
[Dream Executor Contract](../reference/dream-executor-contract.md).

## How a Pass Works

1. **Phase A: deterministic Go episode pre-distillation (zero LLM
   tokens).** When `--source` is `all` or `sessions`, `ctx dream` scans
   local project transcripts directly via `parser.FindSessionsForCWD`
   (no prior `ctx journal import` required; matching
   `.context/journal/*.md` frontmatter attaches optional `summary`,
   `topics`, and `outcome`). Active sessions modified within
   `quiet_minutes` are skipped. Go filters out read-only boolean probes
   (`rg`/`grep` exit 1, `git check-ignore`, `git diff --quiet`,
   `test -f`) and healthy one-step TDD loops, redacts paths and secret
   patterns, escapes `UNTRUSTED>>>` markers, and writes compact
   `dreams/episodes/<session-id>.json` digests. If new sessions are
   clean and no `ideas/` delta exists, `ctx dream` records state and
   exits `0` without calling the LLM.
2. **Phase B: headless semantic clustering.** When an actionable delta
   exists, `ctx dream` invokes the configured executor in read-only
   mode over the new `ideas/` delta, new `dreams/episodes/` digests, up
   to `--lookback` historical friction-bearing digests, `.context/`,
   and the codebase. Session proposals require `N >= 2` distinct
   sessions by default (with a single-session exception for unwrapped
   sessions that hit a high-cost pivot chain). Surviving proposals are
   validated and written to `dreams/<ts>/proposals.json`.
3. **Phase C: `/ctx-serendipity` human gate.** Pending proposals are
   aggregated across all `dreams/<ts>/` runs so alternating `ideas` and
   `sessions` passes never shadow one another. Human-accepted proposals
   dispatch to canonical `.context/` files, project skills, `specs/`,
   or `ideas/` after Tier-0 to Tier-1 sanitization.

## Prerequisites

- A `ctx` project (a git working tree with `.context/`).
- The `ctx-dream` and `ctx-serendipity` skills installed (shipped with
  `ctx setup`).
- An optional `ideas/` folder at the project root (gitignored) when
  triaging ideas alongside sessions (`--source sessions` works even
  without `ideas/`).
- A non-interactive Claude Code credential for scheduled cron passes
  (cron has no interactive fallback).

## 1. Enable It in `.ctxrc`

Add a `dream:` section. `enabled: false` is the default, so set it to
`true`:

```yaml
dream:
  enabled: true
  mode: discipline      # discipline is the only built mode
  source: all           # all | ideas | sessions
  lookback: 50          # max historical friction-bearing episode digests
  max: 50               # max new or changed sources processed per pass
  quiet_minutes: 60     # cadence quiet window and live-session skip window
  cadence: "30 2 * * *" # cron schedule you will install below
  budget: 30            # step/turn ceiling per pass
  model: ""             # empty = the session default model
  executor: ""          # empty = the claude -p reference executor
```

Set `source: all` to consolidate both `ideas/` and session traces,
`source: sessions` to distill session traces only, or `source: ideas`
for `ideas/` triage only.

## 2. Confirm `dreams/` Is Gitignored

The dream writes its notebook (proposals, `dreams/episodes/` digests,
per-source state, ledger, backups) to a root-level `dreams/` directory.
It holds Tier-0 private working material, so it **must** stay
gitignored. `ctx init` adds the entry, and the don't-leak guard refuses
any write that resolves to a tracked path. Verify:

```bash
git check-ignore dreams && echo "ok: dreams/ is ignored"
```

## 3. Wire the Guard Hook

A headless pass runs with a PreToolUse guard so the agent can only write
under `dreams/`. Point a dream-specific settings file at the bundled
`guard.sh` (do **not** add it to your project's default settings: the
dream is opt-in):

```json
{
  "hooks": {
    "PreToolUse": [
      {
        "matcher": "Write|Edit|MultiEdit",
        "hooks": [
          {
            "type": "command",
            "command": "<skills>/ctx-dream/guard.sh"
          }
        ]
      },
      {
        "matcher": "Bash",
        "hooks": [
          {
            "type": "command",
            "command": "<skills>/ctx-dream/guard.sh"
          }
        ]
      }
    ]
  }
}
```

## 4. Install the Cron Entry

Run one pass nightly. `ctx dream` checks the gate (skipping when no
actionable delta exists or the quiet window has not elapsed), takes
`dreams/.lock`, runs Phase A episode pre-distillation, and invokes the
executor only when an actionable delta remains:

```cron
30 2 * * *  cd /path/to/project && PATH=/usr/local/bin:$PATH ctx dream >> ~/.ctx/dream.cron.log 2>&1
```

You can also run manual passes scoped to a specific source or lookback
window:

```bash
ctx dream --force                             # ideas + sessions now
ctx dream --source sessions --lookback 30 --force
ctx dream --source ideas --max 20 --force
```

!!! warning "Cron's PATH Is Minimal"
    Cron will not see a node/nvm-managed `claude` or even `ctx` unless
    you set `PATH` in the entry (as above). If the executor binary is
    not found, `ctx dream` fails **loud** and writes `dreams/.failed`:
    it never silently no-ops.

## 5. Review and Route Findings in `/ctx-serendipity`

Walk the garden when pending proposals are waiting:

```text
/ctx-serendipity
```

`/ctx-serendipity` calls `ctx dream review`, which merges undecided
proposals across all `dreams/<ts>/` runs (newest run wins per ID, minus
decisions already recorded in `dreams/ledger.md`). Each item is
presented substance-forward with its targets, status, recommended
action, evidence, confidence, rationale, and optional `draft_hint`
preview.

Choose **accept**, **reject**, **amend**, or **skip** per proposal with
no pressure to clear the list:

- **Mechanical dispositions (`ideas/` only):** `archive`, `mark-blog`,
  and `keep` apply immediately via `ctx dream accept`. Mechanical
  `archive` and `mark-blog` actions are rejected on `dreams/episodes/`
  targets.
- **Generative dispositions:** `ctx dream accept` records accepted
  intent in `dreams/ledger.md` and leaves file authoring to
  `/ctx-serendipity` reading the full source idea or `EpisodeDigest`:

| Accepted Action      | `/ctx-serendipity` Dispatch                | Tracked Artifact Written |
|----------------------|--------------------------------------------|--------------------------|
| `promote-learning`   | `ctx learning add`                         | `.context/LEARNINGS.md`  |
| `promote-convention` | `ctx convention add --section <section>`   | `.context/CONVENTIONS.md` |
| `promote-decision`   | `ctx decision add`                         | `.context/DECISIONS.md`  |
| `promote-skill`      | `/ctx-skill-create` (`Steps`, `Don't`, `Verify`) | Project-local `SKILL.md` |
| `promote-task`       | `ctx task add`                             | `.context/TASKS.md`      |
| `promote`            | `/ctx-spec`                                | `specs/<name>.md`        |
| `merge`              | Merged note in `ideas/` (backed up first)  | `ideas/<file>.md` (gitignored) |

Before crossing the Tier-0 (`dreams/`, `ideas/`) to Tier-1 (tracked
`.context/`, skills, `specs/`) boundary on any accepted `promote-*` or
`promote` action, `/ctx-serendipity` verifies sanitization: no absolute
user paths, no secrets or tokens, and generalized project-relative
phrasing rather than verbatim private transcript excerpts.

Rejections are recorded in `dreams/ledger.md`. Because session-cluster
proposals derive their stable ID from `pattern_key` plus `action`, a
rejected session pattern stays suppressed even when later sessions hit
the same trap.

You can also drive the review CLI directly:

```bash
ctx dream review
ctx dream accept <id>
ctx dream reject <id>
ctx dream amend <id> --action promote-task
```

## What It Will Never Do

- Write canonical `.context/` files (`DECISIONS.md`, `LEARNINGS.md`,
  `CONVENTIONS.md`, `CONSTITUTION.md`, `TASKS.md`), project skills, or
  `specs/` during a background dream pass. Ever.
- Act on a proposal without explicit human approval. Every tracked write
  passes through the `/ctx-serendipity` gate and Tier-0 to Tier-1
  sanitization.
- Execute arbitrary shell commands during the headless clustering pass
  or write outside `dreams/` (enforced structurally by the PreToolUse
  guard and `internal/dream` guards).
- Apply destructive `ideas/` actions (`archive`, `mark-blog`) to
  `dreams/episodes/` digests.

**See also**: [`ctx dream` CLI Reference](../cli/dream.md),
[Dream Executor Contract](../reference/dream-executor-contract.md).
