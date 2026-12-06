---
#   /    ctx:                         https://ctx.ist
# ,'`./    do you remember?
# `.,'\
#   \    Copyright 2026-present Context contributors.
#                 SPDX-License-Identifier: Apache-2.0

title: Configuration
icon: lucide/settings
---

![ctx](../images/ctx-banner.png)

## Configuration

`ctx` uses three layers of configuration. Each layer overrides the one below it:

1. **CLI flags**: Per-invocation overrides (*highest priority*)
2. **Environment variables**: Shell or CI/CD overrides
3. **The `.ctxrc` file**: Project-level defaults (*YAML*)
4. **Built-in defaults**: Hardcoded fallbacks (*lowest priority*)

All settings are optional: If nothing is configured, `ctx` works out of the box
with sensible defaults.

---

## The `.ctxrc` File

The `.ctxrc` file is an optional YAML file placed in the **project root**
(*next to your `.context/` directory*). It lets you set project-level defaults
that apply to every `ctx` command.

### Location

```
my-project/
├── .ctxrc              ← configuration file
├── .context/
│   ├── TASKS.md
│   ├── DECISIONS.md
│   └── ...
└── src/
```

`ctx` reads `.ctxrc` from the **current working directory** (the
project root, sibling of `.context/`). It does not walk up. `ctx`
commands must be run from the project root; subdirectories are
not supported by design (see [Getting Started](getting-started.md)).
There is no global or user-level config file: configuration is
always per-project.

!!! note "Contributors: Dev Configuration Profile"
    The `ctx` repo ships two `.ctxrc` source profiles (`.ctxrc.base` and
    `.ctxrc.dev`). The working copy is gitignored and swapped between them
    via `ctx config switch dev` / `ctx config switch base`.
    See [Contributing: Configuration Profiles](contributing.md#configuration-profiles).

<!-- drift-check: diff <(grep 'yaml:' internal/rc/types.go | grep -oP '"[a-z_]+"' | tr -d '"' | sort -u | grep -v 'desc\|events\|path\|review_url\|profile\|key_path') <(sed -n '/^# \.ctxrc:/,/^```$/p' docs/home/configuration.md | grep -oP '^# ([a-z_]+):' | sed 's/^# //;s/://' | sort -u) -->
### Full Reference

A commented `.ctxrc` showing all options and their defaults:

```yaml
# .ctxrc: ctx runtime configuration
# https://ctx.ist/home/configuration/
#
# All settings are optional. Missing values use defaults.
# Priority: CLI flags > environment variables > .ctxrc > defaults
#
# token_budget: 8000
# auto_archive: true
# archive_after_days: 7
# scratchpad_encrypt: true
# event_log: false
# entry_count_learnings: 30
# entry_count_decisions: 20
# convention_line_count: 200
# injection_token_warn: 15000
# context_window: 200000      # auto-detected for Claude Code and Gemini; override for other tools
# billing_token_warn: 0       # one-shot warning at this token count (0 = disabled)
# eocc_threshold_tokens: 0    # End-of-Conversation Compaction (EoCC) nudge threshold in tokens (0 = disabled)
#
# stale_age_days: 30      # days before drift flags a context file as stale (0 = disabled)
# key_rotation_days: 90
# task_nudge_interval: 5   # Edit/Write calls between task completion nudges
#
# auto_prune_days: 7            # days before stale session-state files are pruned on load (0/negative = default)
# agent_cooldown_minutes: 10    # minutes between repeated `ctx agent` emissions (0 = disable the cooldown)
# agent_include_handover: false # include the newest handover in `ctx agent` packets (same as --include-handover)
# task_budget_pct: 0.40         # fraction of the `ctx agent` token budget for tasks (0-1; 0 = none)
# convention_budget_pct: 0.20   # fraction of the `ctx agent` token budget for conventions (0-1; 0 = none)
# title_slug_max_len: 50        # max characters in title-derived journal filename slugs (0/negative = default)
# recall_list_limit: 20         # default `ctx journal source` list size when --limit is omitted (0/negative = default)
#
# notify:               # requires: ctx hook notify setup
#   events:             # required: no events sent unless listed
#     - loop
#     - nudge
#     - relay
#
# tool: ""              # Active AI tool: claude, cursor, cline, kiro, codex, agy, freehand (claude/codex/agy/freehand: steering sync is a no-op)
#
# steering:             # Steering layer configuration
#   dir: .context/steering
#   default_inclusion: manual
#   default_tools: []
#
# hooks:                # Hook system configuration
#   dir: .context/hooks
#   timeout: 10
#   enabled: true
#
# statusline:           # Claude Code status line (informational only)
#   enabled: true       # Deploy statusLine via ctx init
#   show_cost: true     # Render the $ session-cost segment
#
# provenance_required:  # Relax provenance flags for ctx add
#   session_id: true    # Require --session-id (default: true)
#   branch: true        # Require --branch (default: true)
#   commit: true        # Require --commit (default: true)
#
# priority_order:
#   - CONSTITUTION.md
#   - TASKS.md
#   - CONVENTIONS.md
#   - ARCHITECTURE.md
#   - DECISIONS.md
#   - LEARNINGS.md
#   - GLOSSARY.md
#   - AGENT_PLAYBOOK.md
```

<!-- drift-check: diff <(grep 'yaml:' internal/rc/types.go | grep -oP '"[a-z_]+"' | tr -d '"' | sort -u | grep -v 'desc\|events\|path\|review_url\|profile\|key_path') <(sed -n '/Option Reference/,/^\*\*Default/p' docs/home/configuration.md | grep -oP '`([a-z_.]+)`' | tr -d '`' | sed 's/notify\.events/notify/' | sort -u | grep -v 'string\|int\|bool\|\[\]') -->
### Option Reference

| Option                  | Type       | Default       | Description                                                                                                                               |
|-------------------------|------------|---------------|-------------------------------------------------------------------------------------------------------------------------------------------|
| `token_budget`          | `int`      | `8000`        | Default token budget for `ctx agent` and `ctx load`                                                                                       |
| `auto_archive`          | `bool`     | `true`        | Auto-archive completed tasks during `ctx compact`                                                                                         |
| `archive_after_days`    | `int`      | `7`           | Days before completed tasks are archived                                                                                                  |
| `scratchpad_encrypt`    | `bool`     | `true`        | Encrypt scratchpad with AES-256-GCM                                                                                                       |
| `event_log`             | `bool`     | `false`       | Enable local hook event logging to `.context/state/events.jsonl`                                                                          |
| `entry_count_learnings` | `int`      | `30`          | Drift warning when `LEARNINGS.md` exceeds this entry count (0 = disable)                                                                  |
| `entry_count_decisions` | `int`      | `20`          | Drift warning when `DECISIONS.md` exceeds this entry count (0 = disable)                                                                  |
| `convention_line_count` | `int`      | `200`         | Drift warning when `CONVENTIONS.md` exceeds this line count (0 = disable)                                                                 |
| `injection_token_warn`  | `int`      | `15000`       | Warn when auto-injected context exceeds this token count (0 = disable)                                                                    |
| `context_window`        | `int`      | `200000`      | Context window size in tokens. Auto-detected for Claude Code (200k/1M) and Gemini (1M); override for other AI tools                       |
| `billing_token_warn`    | `int`      | `0` *(off)*   | One-shot warning when session tokens exceed this threshold (0 = disabled). For plans where tokens beyond an included allowance cost extra |
| `eocc_threshold_tokens` | `int`      | `0` *(off)*   | Token threshold for the End-of-Conversation Compaction (EoCC) nudge, Claude Code only (reads the session transcript). The nudge asks for an execution brief, and the next session resumes from it with `/ctx-remember` (or `agent_include_handover`). 0 = disabled; skipped, and logged, if the session starts at or above it; re-arms after usage drops back under it (for example after `/compact`) |
| `stale_age_days`        | `int`      | `30`          | Days before `ctx drift` flags a context file as stale (0 = disable)                                                                       |
| `key_rotation_days`     | `int`      | `90`          | Days before encryption key rotation nudge                                                                                                 |
| `task_nudge_interval`   | `int`      | `5`           | Edit/Write calls between task completion nudges                                                                                           |
| `notify.events`         | `[]string` | *(all)*       | Event filter for webhook notifications (empty = all)                                                                                      |
| `priority_order`        | `[]string` | *(see below)* | Custom file loading priority for context assembly                                                                                         |
| `tool`                  | `string`   | *(empty)*     | Active AI tool identifier (`claude`, `cursor`, `cline`, `kiro`, `codex`, `agy`, `freehand`). Used by steering sync and hook dispatch; for `claude`, `codex`, `agy`, and `freehand`, `ctx steering sync` prints an info line and exits 0 |
| `steering.dir`          | `string`   | `.context/steering` | Steering files directory                                                                                                             |
| `steering.default_inclusion` | `string` | `manual` | Default inclusion mode for new steering files (`always`, `auto`, `manual`)                                                                |
| `steering.default_tools` | `[]string` | *(all)*  | Default tool filter for new steering files (empty = all tools)                                                                            |
| `hooks.dir`             | `string`   | `.context/hooks` | Hook scripts directory                                                                                                                |
| `hooks.timeout`         | `int`      | `10`          | Per-hook execution timeout in seconds                                                                                                     |
| `hooks.enabled`         | `bool`     | `true`        | Whether hook execution is enabled                                                                                                         |
| `statusline.enabled`    | `bool`     | `true`        | Whether `ctx init` deploys the Claude Code status line (`ctx system statusline`)                                                          |
| `statusline.show_cost`  | `bool`     | `true`        | Whether the status line renders the session-cost (`$`) segment                                                                            |
| `provenance_required.session_id` | `bool` | `true` | Require `--session-id` on `ctx task add`, `ctx decision add` and `ctx learning add`, and `session_id` on the MCP entry tools for tasks, decisions, learnings |
| `provenance_required.branch` | `bool` | `true`     | Require `--branch` on `ctx task add`, `ctx decision add` and `ctx learning add`; the MCP entry tools fill it from git (or `unknown`) when branch and commit are both omitted, blank, or `unknown` |
| `provenance_required.commit` | `bool` | `true`     | Require `--commit` on `ctx task add`, `ctx decision add` and `ctx learning add`; the MCP entry tools fill it from git (or `unknown`) when branch and commit are both omitted, blank, or `unknown` |
| `auto_prune_days`        | `int`      | `7`           | Days before stale session-state files are auto-pruned on context load. Non-positive values fall back to the default (never prunes on `0` or negative) |
| `agent_cooldown_minutes` | `int`      | `10`          | Minutes between repeated `ctx agent` context-packet emissions. An explicit `0` disables the cooldown (matches `--cooldown 0`); unset uses the default |
| `agent_include_handover` | `bool`     | `false`       | Include the newest handover from `.context/handovers/`, headed by its source line, in `ctx agent` packets when `--include-handover` is not given. A handover written on another branch is skipped with a warning |
| `task_budget_pct`        | `number`   | `0.40`        | Fraction of the `ctx agent` token budget reserved for tasks (clamped to `0`–`1`; explicit `0` allocates none; unset uses the default)                 |
| `convention_budget_pct`  | `number`   | `0.20`        | Fraction of the `ctx agent` token budget reserved for conventions (clamped to `0`–`1`; explicit `0` allocates none; unset uses the default)           |
| `title_slug_max_len`     | `int`      | `50`          | Maximum characters in title-derived journal filename slugs. Non-positive values fall back to the default                                              |
| `recall_list_limit`      | `int`      | `20`          | Default number of sessions `ctx journal source` lists when `--limit` is omitted. Non-positive values fall back to the default                          |

**Default priority order** (*used when `priority_order` is not set*):

1. `CONSTITUTION.md`
2. `TASKS.md`
3. `CONVENTIONS.md`
4. `ARCHITECTURE.md`
5. `DECISIONS.md`
6. `LEARNINGS.md`
7. `GLOSSARY.md`
8. `AGENT_PLAYBOOK.md`

See [Context Files](context-files.md#read-order-rationale) for the rationale
behind this ordering.

---

<!-- drift-check: diff <(grep -oP 'os\.Getenv\("[A-Z_]+"\)' internal/rc/rc.go | grep -oP '"[A-Z_]+"' | tr -d '"' | sort) <(sed -n '/Environment Variables/,/^---$/p' docs/home/configuration.md | grep -oP '`CTX_[A-Z_]+`' | tr -d '`' | sort -u) -->
## Environment Variables

Environment variables override `.ctxrc` values but are overridden by CLI flags.

| Variable           | Description                       | Equivalent `.ctxrc` key |
|--------------------|-----------------------------------|-------------------------|
| `CTX_TOKEN_BUDGET` | Override the default token budget | `token_budget`          |

### Examples

```bash
# Increase token budget for a single run
CTX_TOKEN_BUDGET=16000 ctx agent
```

---

<!-- drift-check: diff <(`ctx` --help 2>&1 | grep -oP '^\s+--[a-z-]+' | sed 's/^\s*//' | sort) <(sed -n '/CLI Global Flags/,/^---$/p' docs/home/configuration.md | grep -oP '`(--[a-z-]+)`' | tr -d '`' | sort -u) -->
## CLI Global Flags

CLI flags have the highest priority and override both environment variables and
`.ctxrc` settings. These flags are available on every `ctx` command.

| Flag            | Description                                                |
|-----------------|------------------------------------------------------------|
| `--tool <name>` | Override active AI tool identifier (e.g. `kiro`, `cursor`) |
| `--version`     | Show version and exit                                      |
| `--help`        | Show command help and exit                                 |

---

## Priority Order

When the same setting is configured in multiple layers, the highest-priority
layer wins:

```
CLI flags  >  Environment variables  >  .ctxrc  >  Built-in defaults
(highest)                                          (lowest)
```

The context directory itself is resolved differently: it lives *outside*
this priority chain. `ctx` always reads `$PWD/.context/`; if that path
does not exist, the command refuses with a clear error.

**Example resolution for `token_budget`:**

| Layer              | Value  | Wins? |
|--------------------|--------|-------|
| `CTX_TOKEN_BUDGET` | `4000` | Yes   |
| `.ctxrc`           | `8000` | No    |
| Default            | `8000` | No    |

---

## Examples

### Custom Token Budget

Increase the token budget for projects with large context:

```yaml
# .ctxrc
token_budget: 16000
```

This affects the default budget for `ctx agent` and `ctx load`. You can still
override per-invocation with `ctx agent --budget 4000`.

### Disabled Scratchpad Encryption

Turn off encryption for the scratchpad (*useful in ephemeral environments
where key management is unnecessary*):

```yaml
# .ctxrc
scratchpad_encrypt: false
```

!!! danger "Unencrypted Scratchpads Store Secrets in Plaintext"
    Only disable encryption if you understand the security implications.

    The scratchpad may contain sensitive data such as API keys, database
    URLs, or deployment credentials.

### Custom Priority Order

Reorder context files to prioritize architecture over conventions:

```yaml
# .ctxrc
priority_order:
  - CONSTITUTION.md
  - TASKS.md
  - ARCHITECTURE.md
  - DECISIONS.md
  - CONVENTIONS.md
  - LEARNINGS.md
  - GLOSSARY.md
  - AGENT_PLAYBOOK.md
```

Files not listed in `priority_order` receive the lowest priority (100).
The order affects `ctx agent`, `ctx load`, and drift's file-priority
calculations.

### Billing Token Threshold

Get a one-shot warning when your session crosses a token threshold where
extra charges begin (*e.g., Claude Pro includes 200k tokens; beyond that
costs extra*):

```yaml
# .ctxrc
billing_token_warn: 180000   # warn before hitting the 200k paid boundary
```

The warning fires once per session the first time token usage exceeds
the threshold. Set to `0` (or omit) to disable.

### Adjusted Drift Thresholds

Raise or lower the entry-count thresholds that trigger drift warnings:

```yaml
# .ctxrc
entry_count_learnings: 50   # warn above 50 learnings (default: 30)
entry_count_decisions: 10   # warn above 10 decisions (default: 20)
convention_line_count: 300  # warn above 300 lines (default: 200)
```

Set any threshold to `0` to disable that specific check.

### Webhook Notifications

Get notified when loops complete, hooks fire, or agents reach milestones:

```bash
# Configure the webhook URL (encrypted, safe to commit)
ctx hook notify setup

# Test delivery
ctx hook notify test
```

Filter which events reach your webhook:

```yaml
# .ctxrc
notify:
  events:
    - loop      # loop completion/max-iteration
    - nudge     # VERBATIM relay hooks fired
    # - relay   # all hook output (verbose, for debugging)
    # - heartbeat  # every-prompt session-alive signal
```

Notifications are **opt-in**: No events are sent unless explicitly listed.

See [Webhook Notifications](../recipes/webhook-notifications.md) for a
step-by-step recipe.

---

## Hook Message Overrides

Hook messages control what text hooks emit when they fire. Each message
can be overridden per-project by placing a text file at the matching
path under `.context/`:

```
.context/hooks/messages/{hook}/{variant}.txt
```

The override takes priority over the embedded default compiled into the
`ctx` binary. An empty file silences the message while preserving the
hook's logic (counting, state tracking, cooldowns).

Use `ctx hook message` to discover and manage overrides:

```bash
ctx hook message list                      # see all messages
ctx hook message show qa-reminder gate     # view the current template
ctx hook message edit qa-reminder gate     # copy default for editing
ctx hook message reset qa-reminder gate    # revert to default
```

See [Customizing Hook Messages](../recipes/customizing-hook-messages.md)
for detailed examples including Python, JavaScript, and silence
configurations.

---

## Agent Bootstrapping

AI agents need to know the resolved context directory at session start.
The `ctx system bootstrap` command prints the context path, file list,
and operating rules in both text and JSON formats:

```bash
ctx system bootstrap          # text output for agents
ctx system bootstrap -q       # just the context directory path
ctx system bootstrap --json   # structured output for automation
```

The `AGENTS.md` template instructs the agent to run this as its first action.
Every nudge (*context checkpoint, persistence reminder, etc.*) also includes a
`Context: <dir>` footer that re-anchors the agent to the correct directory
throughout the session.

This replaces the previous approach of hardcoding `.context/` paths in agent
instructions. 

See [CLI Reference: bootstrap](../cli/bootstrap.md#ctx-system-bootstrap)
for full details.

---

**See also**: [CLI Reference](../cli/index.md) | [Context Files](context-files.md) | [Scratchpad](../reference/scratchpad.md)
