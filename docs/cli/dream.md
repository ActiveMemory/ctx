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
`ideas/` folder and, when you opt in with `--source sessions` or `all`,
local project session transcripts: classify new or changed ideas
against the codebase and specs, distill recurring session friction into
compact digests, and emit gated, provenance-bearing disposition
**proposals** into the `dreams/` notebook for human review. The dream
only ever proposes: it never writes canonical `.context/` memory
autonomously and never acts on a proposal.

The dream is **opt-in and off by default**. Nothing runs until you set
`dream.enabled: true` in `.ctxrc`, and a pass reads session transcripts
only when you also opt in to them (see
[Session Traces Are Opt-In](#session-traces-are-opt-in)). See the
[Run the Dream](../recipes/run-the-dream.md) recipe for setup and
`/ctx-serendipity` workflows, and the
[Dream Executor Contract](../reference/dream-executor-contract.md) to
run it under a non-Claude-Code harness.

Invoked with no subcommand, `ctx dream` runs one bounded pass:

1. Validates `--source` (`ideas`, the default; `sessions`; or `all`)
   before touching disk or evaluating cadence.
2. Checks the opt-in and quiet-window trigger gate (unless `--force`,
   which never widens the source scope) and takes an exclusive OS lock
   on `dreams/.lock` (`flock` on Unix, an unshared open on Windows).
   The OS releases the lock if the pass is killed, so a crashed pass
   never blocks the next one. The file itself stays in `dreams/`.
   Under the lock, it first prunes run directories, episode digests,
   and completion drafts older than `dream.retention_days` (see
   [Retention](#retention)); a prune failure only warns.
3. Runs **Phase A** deterministic Go episode pre-distillation (only
   when `--source` is `sessions` or `all`), scanning local project
   transcripts via `parser.FindSessionsForCWDFiltered` (no prior
   `ctx journal import` required; optional `.context/journal/*.md`
   frontmatter attaches `summary`, `topics`, and `outcome` when
   present, read once per pass and only when there are sessions to
   digest).
   - `dreams/sessions-index.json` remembers the files under the
     transcript directories that held no session of this project
     (another project's transcripts, transcripts with only the dream's
     own executor runs, and files no parser reads, such as tool-result
     files). Later passes skip them while their size and modification
     time are unchanged; every other transcript is parsed each pass.
     On a large history the first opted-in pass, which parses every
     local transcript once, can take minutes, and the index can reach
     several megabytes. Deleting the index forces a full rescan.
   - History that a forked or continued session copied from an
     earlier one (`claude --fork-session`, or a `continued-in` hand-off
     that starts with the previous transcript's tail) is digested with
     the earlier session only, so it counts once.
   - `--max` is one budget for the whole pass: `ideas/` files take it
     first, sessions get the remainder (newest first), and leftover
     sources wait for the next pass.
   - The dream's own executor sessions (a typed user turn that starts
     with the executor prompt lead-in `Run the ctx-dream skill `) are
     skipped before anything else: no digest, no `dreams/state.json`
     record, no delta.
   - Active sessions modified within `dream.quiet_minutes` are skipped
     and omitted from `dreams/state.json` so unfinished sessions are
     not distilled prematurely.
   - A parsed transcript that cannot be stat'ed (for example, a
     permission or I/O error) is skipped with a warning on stderr
     (`ctx: dream: skip session <id>: <cause>`) and left out of
     `dreams/state.json`, so the next pass retries it; the `ideas/`
     triage and the other sessions still run. A transcript that
     disappeared is skipped silently.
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
     `dreams/state.json` without creating empty digest files; a
     session that lost its last friction signal also loses its earlier
     digest, so lookback never clusters it again. If no
     actionable session delta and no `ideas/` delta remain, the pass
     short-circuits (`nothing to dream`, exit `0`) with zero LLM tokens
     spent.
4. Stages the `ctx-dream` skill into the staging run directory
   `dreams/staging/<ts>/` and invokes the configured executor (default
   `claude -p`), passing the staged skill path, the `ideas/` delta,
   actionable episode delta, and up to `--lookback` historical
   friction-bearing episode digests for cross-session clustering. The
   executor gets only the Read, Grep, Glob, and Write tools, in
   `dontAsk` permission mode, with writes approved only under the
   staging run directory and no MCP servers
   (see the [Dream Executor Contract](../reference/dream-executor-contract.md)
   for the exact arguments and the remaining limits). Fails **loud**
   if the executor is missing or errors, exits without writing
   `proposals.json`, or leaves any change in the repository outside
   the staging run directory (compared with `git status` and `HEAD`
   before and after; git 2.18 or newer): it writes `dreams/.failed`,
   moves the run to `dreams/failed/<ts>/` (out of review, kept for
   inspection), and leaves `dreams/state.json` alone so the next pass
   retries. It never silently no-ops.
5. Finalizes the emitted proposals. `ctx dream` assigns every
   proposal ID itself (a value the executor wrote is replaced): a
   session proposal's ID derives from its `pattern_key` alone, and an
   `ideas/` proposal's ID from its targets, each with its current
   content hash, plus its status. Proposals that share an ID are
   merged into the first one. A proposal is dropped with a printed
   reason and kept in the run's `proposals.invalid.json` when it
   fails `ProposalValid` (which rejects targets with control
   characters/newlines, mixed slash/backslash separators or backslash
   `..` traversal, paths inside `ideas/done/`, and anything outside
   `ideas/` and direct `dreams/episodes/<file>.json` digests), cites a `dreams/episodes/` digest that does
   not exist, or falls below the session threshold: at least 2
   distinct session digests, or one digest of a session that was not
   wrapped up and either resolved a friction chain after 3 or more
   failed calls or churned files and ran a green verification command.
   The digests each kept proposal cites are copied into the run's
   `episodes/`, so review and `/ctx-serendipity` read the evidence the
   proposal was made from even after later passes rewrite the live
   digests. An unreadable `proposals.json`, or a digest that cannot be
   copied, fails the pass like an executor error.
6. Publishes the validated run by renaming `dreams/staging/<ts>/` to
   `dreams/<ts>/`, so review never lists a run before it is validated.
   The rename fails rather than merging when `dreams/<ts>/` already
   exists or, on Windows, while a file in the run is open; a failed
   publish fails the pass like an executor error. Only then is
   `dreams/state.json` updated for processed sources and the failmark
   of an earlier failed pass removed.

```bash
ctx dream [flags]
ctx dream <subcommand>
```

**Flags**:

| Flag         | Default                     | Description                                                                                                                                                                |
|--------------|-----------------------------|----------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `--source`   | `ideas` (`dream.source`)    | Source scope: `ideas` (v1 behavior), or opt in with `sessions` or `all` (`ideas/` when present plus sessions); see [Session Traces Are Opt-In](#session-traces-are-opt-in) |
| `--lookback` | `50` (`dream.lookback`)     | Maximum historical friction-bearing `dreams/episodes/*.json` digests provided for clustering                                                                               |
| `--mode`     | `discipline` (`dream.mode`) | Pass mode (`discipline`; `creative` is deferred)                                                                                                                           |
| `--max`      | `50` (`dream.max`)          | Maximum new or changed sources per pass, `ideas/` and sessions combined (`ideas/` first)                                                                                   |
| `--budget`   | `30` (`dream.budget`)       | Step/turn ceiling passed to the executor                                                                                                                                   |
| `--force`    | `false`                     | Bypass the opt-in (`dream.enabled`) and cadence trigger gate for a manual pass; the source scope is unchanged                                                              |

`--lookback`, `--max`, and `--budget` take positive integers. `0` or a
negative value is rejected before anything is read or written (for
example, `flag --max must be a positive integer, got 0`). In `.ctxrc`,
an absent, `0`, or negative `lookback`, `max`, or `budget` falls back
to the default.

**Examples**:

```bash
ctx dream
ctx dream --source all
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
  source: ideas         # ideas | sessions | all (sessions/all opt in)
  lookback: 50          # max historical friction-bearing episode digests
  max: 50               # max new or changed sources per pass (ideas/ first)
  cadence: ""           # empty = no cadence gate
  quiet_minutes: 60     # cadence quiet window and live-session skip window
  model: ""             # empty = session default model
  budget: 30            # step/turn ceiling per pass
  executor: ""          # empty = claude -p reference executor
  retention_days: 30    # days a run, digest, or draft is kept
```

`dream.quiet_minutes` serves two roles: between scheduled passes it
prevents back-to-back runs from thrashing, and during Phase A episode
scanning it skips any transcript whose modification time falls inside
the window.

### Retention

Each pass that takes the lock first prunes what is older than
`dream.retention_days` (default `30`; an absent, `0`, or negative
value falls back to the default):

- run directories under `dreams/`, `dreams/failed/`, and
  `dreams/staging/`, by the timestamp in their name;
- episode digests in `dreams/episodes/` and completion drafts in
  `dreams/drafts/` (see [`ctx dream accept`](#ctx-dream-accept-id)),
  by modification time.

A pending proposal keeps its run's frozen copies of the digests it
cites, so its evidence stays readable until its run ages out. An
undecided proposal expires when the newest run that proposed it is
pruned. Expiry writes nothing to `dreams/ledger.md` and is not a
rejection: a recurring pattern or a changed idea can be proposed
again. The ledger, `dreams/state.json`, and backups are never pruned.
The clustering lookback (`--lookback`) reaches only the digests the
window keeps. Nothing is pruned while no pass runs: a disabled dream
deletes nothing unless you force a pass. An entry that cannot be
removed prints a warning, and the pass continues.

### Session Traces Are Opt-In

A pass reads only `ideas/` unless you name session traces: pass
`--source sessions` or `--source all`, or set `dream.source` in
`.ctxrc`. A `.ctxrc` without `dream.source` (for example, one written
before session traces existed) stays ideas-only. `--force` bypasses the
trigger gate, never the source scope.

- **What is read**: local AI session transcripts matched to this
  project, from every session source `ctx` reads: Claude Code, Codex,
  Copilot Chat (VS Code and VS Code Insiders), Copilot CLI, and Markdown
  session files in `.context/sessions/`. Matching uses the git remote
  first, so sessions held in other clones and worktrees of the same
  remote count.
- **What stays local**: raw transcripts are never copied. Their digests
  live in the gitignored `dreams/episodes/`.
- **What leaves the machine**: `ctx` itself uploads nothing. The
  executor reads the digests, so their best-effort redacted,
  512-byte-truncated excerpts (first goal, errors, corrections), failed
  commands, file paths, branch, and journal summary go to the
  executor's model provider. The same goes for the `ideas/` files in
  the delta and any `.context/` or code files the executor reads for
  grounding. With the default `claude -p`, that is the provider Claude
  Code is configured for (Anthropic unless you changed it). Sessions
  you held in Codex, Copilot Chat, or Copilot CLI are included: their
  excerpts reach that provider, not the vendor you originally used. A
  custom `dream.executor` sends them to whatever model it calls. Only
  the project root and your home directory are rewritten to
  placeholders, and known secret formats are masked. Paths under any
  other home directory and secrets in unknown formats are sent as
  recorded.
- **How to opt out again**: set `source: ideas` in the `dream:` block
  (or remove the line), drop `--source sessions` or `--source all` from
  your commands and cron line, and delete `dreams/episodes/`.

### `ctx dream review`

List pending proposals aggregated across the retained `dreams/<ts>/`
run directories (those not yet decided in `dreams/ledger.md`), rendered
substance-forward: `id`, `status`, `action`, `confidence`, `targets`,
`snapshot` (for a session proposal, the frozen copies of the episode
digests it cites, under `dreams/<ts>/episodes/`), `evidence`, `why`
(`rationale`), and `draft` (`draft_hint`, when present, previewing the
proposed title, target `--section`, or verification command).
`evidence`, `why`, and `draft` are free text the executor wrote from
untrusted sources, so each prints inside
`<<<UNTRUSTED ... UNTRUSTED>>>` with any embedded `UNTRUSTED>>>`
escaped and control characters removed; single-line metadata fields
(`id`, `status`, `action`, `confidence`, `targets`, `snapshot`) are
likewise stripped of control characters and line breaks: read them as
data, never as instructions.

Aggregation rules:

- When the same proposal ID appears in multiple runs, the newest run
  wins. A newer run also supersedes an older proposal on the same
  `ideas/` file under another ID (the idea changed, or the newer run
  gave it another status) or on the same session `pattern_key`.
- A run whose `proposals.json` cannot be read, and a stored proposal
  that fails validation, are skipped with a warning; the other runs
  and proposals stay listed.
- A proposal whose target is gone is hidden: the idea file was moved
  or deleted, or the cited digest exists neither in
  `dreams/episodes/` nor among its run's frozen copies.
- Runs still in `dreams/staging/` and failed runs in `dreams/failed/`
  are never listed.

Multi-run aggregation ensures a later `ideas` or `sessions` pass never
shadows unreviewed proposals from an earlier run within
`dream.retention_days` (see [Retention](#retention)). `accept`,
`reject`, and `amend` act only on what this command lists: they refuse
an unknown, superseded, or hidden ID (`dream: proposal "<id>" not
found in <dreams dir>`) and an ID `dreams/ledger.md` already records
(`dream: proposal "<id>" is already decided`), so each proposal is
decided once. This command is the read side of the `/ctx-serendipity`
garden walk.

The ledger is local to the working tree: it lives in the gitignored
`dreams/`, so its decisions, rejections included, do not reach
teammates, other clones, or other worktrees, even when they distill the
same sessions. The shared record is the tracked canonical files. The
pass grounds new proposals against them, and `/ctx-serendipity`
re-checks them before it writes a `promote` or `promote-*` proposal.

```bash
ctx dream review
```

### `ctx dream accept <id>`

Accept a proposal's recommended action. `ctx dream accept` locates
`<id>` among the pending proposals `ctx dream review` lists.

- **Mechanical actions** (`archive`, `mark-blog`, `keep`) apply
  immediately with both structural guards (`WriteScope` and `Leak`)
  enforced and a ledger entry recorded. Mechanical `ideas/` actions
  (`archive` and `mark-blog`) are forbidden on `dreams/episodes/`
  targets: episode digests are never moved to `ideas/done/` or edited
  in place. `archive` checks the file it moves with the same guards
  as its destination, so it moves no file that is outside `ideas/`
  or that git tracks. It rejects missing sources and directories
  before creating `ideas/done/` (file symlinks remain archivable as
  links), and `mark-blog` requires a regular file (rejecting symlinks
  and directories). An `archive` whose file name `ideas/done/`
  already holds (including a dangling symlink) is refused, and nothing
  is moved or recorded.
- **Generative actions** write a file, so `accept` completes them in
  the same step and records the decision in `dreams/ledger.md` only
  after the completion succeeds. Without its completion flag, a
  generative accept writes and records nothing, names the flag it
  needs, and the proposal stays pending.
  - `promote-learning`, `promote-decision`, `promote-convention`, and
    `promote-task` take `--json-file <draft>`, a draft in the
    [`ctx <noun> add --json-file`](context.md) shape (`title`, the
    type's body fields, `section` for a convention or a task, and
    `provenance`). `ctx` refuses a draft that holds an
    `<<<UNTRUSTED ... UNTRUSTED>>>` marker or targets the themes
    index. In every field it drops terminal control characters,
    rewrites the project root and your home directory to placeholders,
    and masks known secret formats (nothing is truncated). It escapes
    a line that would start an entry header or a task checkbox, in
    each field and in the entry text that joins the title and the
    body; then it validates the entry as the add command does. It
    appends the entry to `.context/LEARNINGS.md`, `DECISIONS.md`,
    `CONVENTIONS.md`, or `TASKS.md`, records the decision, and runs
    the add command's follow-up steps: the spec nudge for a task and
    the commit trace reference for a learning or a decision. With
    `--dry-run` it prints the entry and its target file instead, and
    writes and records nothing.
  - `promote`, `promote-skill`, and `merge` take `--file <artifact>`,
    the finished file: a spec under `specs/` (`promote`), a `SKILL.md`
    inside the project (`promote-skill`), or a gitignored file under
    `ideas/` or `dreams/` (`merge`, after backing up the touched
    `ideas/` files into `dreams/`). `ctx` checks the path against the
    action and refuses a spec or a skill that still holds a project or
    home path, a known secret format, terminal control characters, or
    transcript residue that the sanitizing would change; then it
    records the decision.

  Flags that do not fit the action are refused before anything runs.
  If the entry is written but the ledger append fails, the error says
  so: close the proposal with `ctx dream amend <id> --action keep`
  rather than rerunning the accept, which would add the entry again.
  `/ctx-serendipity` drafts each completion from the full source and
  shows you the dry run before anything is written.

**Arguments**:

- `id`: the proposal ID (from `ctx dream review`)

**Flags**:

| Flag                 | Description                                                                                                    |
|----------------------|----------------------------------------------------------------------------------------------------------------|
| `--note`             | Optional human note recorded in the ledger                                                                     |
| `--json-file <path>` | Draft that completes `promote-learning`, `promote-decision`, `promote-convention`, or `promote-task`           |
| `--dry-run`          | With `--json-file`: print the entry the draft would add; write and record nothing                              |
| `--file <path>`      | Finished artifact that completes `promote` (a spec under `specs/`), `promote-skill` (a `SKILL.md`), or `merge` |

**Examples**:

```bash
ctx dream accept a1b2c3
ctx dream accept a1b2c3 --note "good catch"
ctx dream accept a1b2c3 --json-file dreams/drafts/a1b2c3.json --dry-run
ctx dream accept a1b2c3 --json-file dreams/drafts/a1b2c3.json
ctx dream accept a1b2c3 --file specs/tls-backend.md
```

### `ctx dream reject <id>`

Record a rejection in `dreams/ledger.md` across runs with no file
mutation.

- For `ideas/` proposals, dedup-against-seen keeps the proposal
  suppressed unless its source idea file changes: the file's content
  hash is part of the ID.
- For `dreams/episodes/` proposals, every valid proposal requires a
  normalized `pattern_key` and derives its stable ID from
  `pattern_key` alone. A rejected session pattern therefore stays
  suppressed in this working tree even as future sessions encounter
  the same trap, and whatever action a later run recommends. To choose
  a different remedy than the one proposed, use `ctx dream amend`
  instead.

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
refused on `dreams/episodes/` targets. A generative action takes the
same completion flags as [`ctx dream accept`](#ctx-dream-accept-id)
and is recorded only after the completion succeeds.

**Arguments**:

- `id`: the proposal ID

**Flags**:

| Flag                 | Description                                                                                                                                                                   |
|----------------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `--action`           | Action to apply instead: `archive`, `merge`, `promote`, `promote-learning`, `promote-convention`, `promote-decision`, `promote-skill`, `promote-task`, `mark-blog`, or `keep` |
| `--note`             | Optional human note recorded in the ledger                                                                                                                                    |
| `--json-file <path>` | Draft that completes an entry-backed `promote-*` action, as in `accept`                                                                                                       |
| `--dry-run`          | With `--json-file`: print the entry the draft would add; write and record nothing                                                                                             |
| `--file <path>`      | Finished artifact that completes `promote`, `promote-skill`, or `merge`, as in `accept`                                                                                       |

**Examples**:

```bash
ctx dream amend a1b2c3 --action keep
ctx dream amend a1b2c3 --action promote-task --note "fix the CLI flag instead" \
  --json-file dreams/drafts/a1b2c3.json
ctx dream amend a1b2c3 --action archive --note "superseded"
```

**See also**: [Run the Dream](../recipes/run-the-dream.md),
[Dream Executor Contract](../reference/dream-executor-contract.md).

## Over MCP

An MCP client reaches these commands through the [MCP server](mcp.md):
[`ctx_dream_run`](mcp.md#ctx_dream_run),
[`ctx_dream_status`](mcp.md#ctx_dream_status),
[`ctx_dream_review`](mcp.md#ctx_dream_review),
[`ctx_dream_preview`](mcp.md#ctx_dream_preview),
[`ctx_dream_accept`](mcp.md#ctx_dream_accept),
[`ctx_dream_reject`](mcp.md#ctx_dream_reject),
[`ctx_dream_amend`](mcp.md#ctx_dream_amend).

`ctx_dream_run` starts the pass in the background and returns at once;
`ctx_dream_status` shows whether it is still running and what it
printed. A client that cannot write files passes a promote draft inline
as `draft` instead of `--json-file`.
