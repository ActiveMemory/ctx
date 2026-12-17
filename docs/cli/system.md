---
#   /    ctx:                         https://ctx.ist
# ,'`./    do you remember?
# `.,'\
#   \    Copyright 2026-present Context contributors.
#                 SPDX-License-Identifier: Apache-2.0

title: System
icon: lucide/settings
---

![ctx](../images/ctx-banner.png)

### `ctx system`

Hidden parent command that hosts Claude Code, Codex, and FreeHand hook
plumbing and a small set of session-lifecycle plumbing subcommands used by
skills and editor integrations. The parent is registered without a visible
group in `ctx --help`; run `ctx system --help` to see its subcommands.

```bash
ctx system <subcommand>
```

!!! note "Commands Previously under `ctx system`"
    Several user-facing maintenance commands used to live under
    `ctx system` and were promoted to top-level:

    - `ctx system events` → **`ctx hook event`**
    - `ctx system message` → **`ctx hook message`**
    - `ctx system prune` → **`ctx prune`**
    - `ctx system resources` → **`ctx sysinfo`**
    - `ctx system stats` → **`ctx usage`**

    `ctx system bootstrap` remains under `ctx system` as a hidden,
    agent-only command. Update any scripts or personal docs that
    reference the old paths.

## Plumbing Subcommands

These are not Claude Code hook handlers; apart from
`freehand-post-turn`, which FreeHand's global `post_turn` hook runs (see
`ctx setup freehand`), they're called by skills and editor integrations
during the session lifecycle. Safe to run manually.

#### `ctx system freehand-post-turn`

FreeHand `post_turn` hook handler wired into `$FREEHAND_HOME/config.json`
by `ctx setup freehand --write`. Reads FreeHand's hook JSON payload from
stdin (`{"event": "post_turn", "session": "...", "cwd": "..."}`) and exits
`0` without doing anything when the payload names no session or the
session has no `$FREEHAND_HOME/sessions/<id>/log/journal.jsonl`.

Uses the `project` path in `$FREEHAND_HOME/sessions/<id>/session.json`
for worktree sessions so journals import into the main repository rather
than a temporary worktree, falling back to the payload `cwd`. Walks
upward from the resolved directory to locate the repository root
containing `.context/`. When no `.context/` directory exists, exits `0`
immediately without spawning a child process so non-`ctx` repositories
are unaffected. When `.context/` is present, spawns a detached background
`ctx system freehand-post-turn --session-id <id>` worker with its working
directory set to the repository root and closed stdio handles, and exits
`0` immediately so interactive turns never block and command outputs
(`log/outputs/tNNN_cK.txt`) are archived ahead of any later manual
`freehand gc` cleanup (`--days 30` default).

With `--session-id <id>`, the command runs as that worker and never reads
stdin: it imports only that session's `log/journal.jsonl` into
`.context/journal/`, incrementally, as `ctx journal import --all` does (a
grown session is re-rendered; locked and hand-edited entries are left as
they are), and reads no other session and no other tool's transcripts.
It acquires `.context/journal/.import.lock` around loading state through
saving it (matching `ctx journal import`: skipping cleanly when held and
reclaiming a lock older than 10 minutes; `.state.json` is saved atomically).
Like every other hook, the worker writes nothing when `.context/` is not
initialized (`ctx init` has not run there).

```bash
echo '{"event":"post_turn","session":"20260412-143022-a1b2c3","cwd":"/path/to/repo"}' | ctx system freehand-post-turn
ctx system freehand-post-turn --session-id 20260412-143022-a1b2c3
```

See [FreeHand](../home/freehand.md).

#### `ctx system mark-journal`

Update processing state for a journal entry. Records the current date
in `.context/journal/.state.json`. Used by journal skills to record
pipeline progress.

```bash
ctx system mark-journal <filename> <stage>
```

**Stages**: `exported`, `enriched`, `normalized`, `fences_verified`

| Flag      | Description                           |
|-----------|---------------------------------------|
| `--check` | Check if stage is set (exit 1 if not) |

**Example**:

```bash
ctx system mark-journal 2026-01-21-session-abc12345.md enriched
ctx system mark-journal 2026-01-21-session-abc12345.md normalized
ctx system mark-journal --check 2026-01-21-session-abc12345.md fences_verified
```

#### `ctx system mark-wrapped-up`

Suppress context checkpoint nudges after a wrap-up ceremony. Writes a
marker file that `check-context-size` checks before emitting checkpoint
boxes. The marker expires after 2 hours.

Called automatically by `/ctx-wrap-up` after persisting context
(*not intended for direct use*).

```bash
ctx system mark-wrapped-up
```

No flags, no arguments. Idempotent: running it again updates the
marker timestamp.

#### `ctx system pause` / `ctx system resume`

Session-scoped hook suppression. `ctx system pause` writes a marker
file that causes hook plumbing to no-op for the current session;
`ctx system resume` removes it. These are the hook-plumbing
counterparts to the `ctx hook pause` / `ctx hook resume` commands
(which call them internally).

Read the session ID from stdin JSON (same as hooks) or pass
`--session-id`.

#### `ctx system session-event`

Records a session lifecycle event (start or end) to the event log.
Called by editor integrations when a workspace is opened or closed.

With `--caller agy` (Antigravity `Stop`, once per turn because it has no
session-end event) or `--caller claude`, `claude-code`, or `codex`
(`SessionEnd`), it records nothing and prints nothing: `--type end` starts
a detached `ctx journal import --all --yes` in the workspace instead. Only
`--caller agy` reads stdin to anchor the workspace; the Claude Code and
Codex callers run in the anchored workspace directory and never read stdin.

```bash
ctx system session-event --type start --caller vscode
ctx system session-event --type end --caller vscode
```

#### `ctx system statusline`

Renders the Claude Code status line. Claude Code pipes a JSON
payload to the configured statusLine command after each assistant
message; this command turns it into one line:

```
user@host ~/project | Opus | ctx: 42% | $1.23
```

`ctx init` wires it into `.claude/settings.local.json`, backing up
any pre-existing statusLine entry to
`.context/state/previous-statusline.json` (restored when
`statusline.enabled: false` is set in `.ctxrc`; a statusLine that
is not ctx's is never removed).

Missing payload fields drop their segment. Output is sanitized to
bounded printable ASCII, and the command always exits zero: a
non-zero exit would blank the status line. The line is
informational only; there is no cost gating and no model-switch
nudging (see `specs/statusline.md` for the rationale).

```bash
ctx system statusline < payload.json
```

Config (`.ctxrc`): `statusline.enabled` (default `true`) and
`statusline.show_cost` (render the `$` segment, default `true`;
disable for screen-sharing or demos). Setting `enabled: false`
blanks the rendered line immediately; the settings entry itself
is restored/removed the next time the init merge runs.

## Hook Subcommands

Hidden hook handlers implementing the Claude Code hook contract: read
JSON from stdin, perform logic, emit output on stdout, exit 0. Block
commands output JSON with a `decision` field. Codex uses the same
contract, so the same handlers serve both tools; only the manifest that
registers them differs.

UserPromptSubmit hooks: `check-context-size`,
`check-persistence`, `check-ceremony`, `check-journal`, `check-version`,
`check-resource`, `check-knowledge`, `check-map-staleness`,
`check-memory-drift`, `check-reminder`, `check-freshness`,
`check-hub-sync`, `check-skill-discovery`,
`heartbeat`.

PreToolUse hooks: `context-load-gate`, `block-non-path-ctx`,
`qa-reminder`, `specs-nudge`.

PostToolUse hooks: `post-commit`, `check-task-completion`.

See [AI Tools](../operations/integrations.md#plugin-hooks) for the
Claude Code manifest,
[OpenAI Codex](../operations/integrations.md#codex-hooks) for the Codex
manifest (same handlers; `SessionStart` carries `ctx agent`, the
planning matcher is `update_plan`, file edits match `apply_patch`), and
[Google Antigravity](../operations/integrations.md#google-antigravity-agy)
for the Antigravity hooks (the prompt checks run on `PreInvocation`,
`heartbeat` on `PostInvocation`, the planning matcher is
`enter_plan_mode`).
