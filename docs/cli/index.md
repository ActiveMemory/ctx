---
#   /    ctx:                         https://ctx.ist
# ,'`./    do you remember?
# `.,'\
#   \    Copyright 2026-present Context contributors.
#                 SPDX-License-Identifier: Apache-2.0

title: CLI
icon: lucide/terminal
---

![ctx](../images/ctx-banner.png)

## `ctx` CLI

Complete reference for all `ctx` commands, grouped by function.

## Global Options

All commands support these flags:

| Flag            | Description                                                |
|-----------------|------------------------------------------------------------|
| `--help`        | Show command help                                          |
| `--version`     | Show version                                               |
| `--tool <name>` | Override active AI tool identifier (e.g. `kiro`, `cursor`) |

**Tell `ctx` which `.context/` to use.** `ctx` reads
`$PWD/.context/` — run commands from the project root (the
directory that holds both `.git/` and `.context/`). There is no
env-var or walk-up resolution; `ctx` does not search the
filesystem. If `$PWD/.context/` is missing, commands fail fast
with a clear error pointing at `ctx init`. A handful of commands
run without that gate because they don't need a project:
`ctx init`, `ctx version`, `ctx help`, `ctx system bootstrap`,
`ctx doctor`, `ctx guide`, `ctx why`, `ctx config switch/status`,
and `ctx hub *`.

**Initialization required.** Once declared, the target must already
have been initialized by `ctx init` (otherwise commands return
`ctx: not initialized`).

<!-- drift-check: `ctx` --help | grep -c '  [a-z]' -->
## Getting Started

| Command                                             | Description                                              |
|-----------------------------------------------------|----------------------------------------------------------|
| [`ctx init`](init-status.md#ctx-init)               | Initialize `.context/` directory with templates          |
| [`ctx status`](init-status.md#ctx-status)           | Show context summary (files, tokens, drift)              |
| [`ctx guide`](guide.md#ctx-guide)                   | Quick-reference cheat sheet                              |
| [`ctx why`](why.md#ctx-why)                         | Read the philosophy behind `ctx`                         |

## Context

| Command                                       | Description                                              |
|-----------------------------------------------|----------------------------------------------------------|
| [`ctx load`](init-status.md#ctx-load)         | Output assembled context in read order                   |
| [`ctx agent`](init-status.md#ctx-agent)       | Print token-budgeted context packet for AI consumption   |
| [`ctx sync`](context.md#ctx-sync)             | Reconcile context with codebase state                    |
| [`ctx drift`](context.md#ctx-drift)           | Detect stale paths, secrets, missing files               |
| [`ctx compact`](context.md#ctx-compact)       | Archive completed tasks, clean up files                  |
| [`ctx fmt`](context.md#ctx-fmt)               | Format context files to 80-char line width               |
| [`ctx task`](context.md#ctx-task)             | Add tasks, mark complete, archive, snapshot              |
| [`ctx decision`](context.md#ctx-decision)     | Add decisions to `DECISIONS.md`                          |
| [`ctx learning`](context.md#ctx-learning)     | Add learnings to `LEARNINGS.md`                          |
| [`ctx convention`](context.md#adding-entries) | Add conventions to `CONVENTIONS.md`                      |
| [`ctx index`](context.md#ctx-index)           | Project a file's headings as a table of contents         |
| [`ctx permission`](context.md#ctx-permission) | Permission snapshots (golden image)                      |
| [`ctx change`](change.md#ctx-change)          | Show what changed since last session                     |
| [`ctx memory`](memory.md#ctx-memory)          | Bridge Claude Code auto memory into `.context/`          |
| [`ctx watch`](watch.md#ctx-watch)             | Auto-apply context updates from AI output                |
| [`ctx kb`](kb.md#ctx-kb)                      | Knowledge-base editorial pipeline (Phase KB)             |
| [`ctx handover`](handover.md#ctx-handover)    | Write the per-session handover that the next session reads |

## Sessions

| Command                                       | Description                                              |
|-----------------------------------------------|----------------------------------------------------------|
| [`ctx journal`](journal.md#ctx-journal)       | Browse, import, enrich, and lock session history         |
| [`ctx dream`](dream.md#ctx-dream)             | Triage `ideas/` into gated proposals for review (opt-in) |
| [`ctx pad`](pad.md#ctx-pad)                   | Encrypted scratchpad for sensitive one-liners            |
| [`ctx remind`](remind.md#ctx-remind)          | Session-scoped reminders that surface at session start   |
| [`ctx hook pause`](pause.md)                  | Pause context hooks for the current session              |
| [`ctx hook resume`](resume.md)                | Resume paused context hooks                              |

## Integrations

| Command                                       | Description                                              |
|-----------------------------------------------|----------------------------------------------------------|
| [`ctx setup`](setup.md#ctx-setup)             | Generate AI tool integration configs                     |
| [`ctx steering`](steering.md#ctx-steering)    | Manage steering files (behavioral rules for AI tools)    |
| [`ctx trigger`](trigger.md#ctx-trigger)       | Manage lifecycle triggers (scripts for automation)       |
| [`ctx skill`](skill.md#ctx-skill)             | Manage reusable instruction bundles                      |
| [`ctx mcp`](mcp.md#ctx-mcp)                   | MCP server for AI tool integration (stdin/stdout)        |
| [`ctx hook notify`](notify.md)                | Webhook notifications (setup, test, send)                |
| [`ctx loop`](loop.md#ctx-loop)                | Generate autonomous loop script                          |
| [`ctx connection`](connection.md)             | Client-side commands for connecting to a `ctx` Hub      |
| [`ctx hub`](hub.md#ctx-hub)                   | Operate a `ctx` Hub server or cluster                    |
| [`ctx serve`](serve.md#ctx-serve)             | Serve a static site locally via zensical                 |
| [`ctx site`](site.md#ctx-site)                | Site management (feed generation)                        |

## Diagnostics

| Command                                       | Description                                              |
|-----------------------------------------------|----------------------------------------------------------|
| [`ctx doctor`](doctor.md#ctx-doctor)          | Structural health check (hooks, drift, config)           |
| [`ctx trace`](trace.md#ctx-trace)             | Show context behind git commits                          |
| [`ctx sysinfo`](sysinfo.md#ctx-sysinfo)       | Show system resource usage (memory, swap, disk, load)    |
| [`ctx usage`](usage.md#ctx-usage)             | Show session token usage stats                           |

## Runtime

| Command                                       | Description                                              |
|-----------------------------------------------|----------------------------------------------------------|
| [`ctx config`](config.md#ctx-config)          | Manage runtime configuration profiles                    |
| [`ctx prune`](prune.md#ctx-prune)             | Clean stale per-session state files                      |
| [`ctx hook`](hook.md#ctx-hook)                | Hook message, notification, and lifecycle controls       |
| [`ctx system`](system.md#ctx-system)          | Hook plumbing and agent-only commands (not user-facing)  |

## Shell

| Command                                       | Description                                              |
|-----------------------------------------------|----------------------------------------------------------|
| [`ctx completion`](completion.md#ctx-completion) | Generate shell autocompletion scripts                 |

---

## Exit Codes

| Code | Meaning                                |
|------|----------------------------------------|
| 0    | Success                                |
| 1    | General error / warnings (e.g. drift)  |
| 2    | Context not found                      |
| 3    | Violations found (e.g. drift)          |
| 4    | File operation error                   |

## Environment Variables

| Variable                | Description                                         |
|-------------------------|-----------------------------------------------------|
| `CTX_TOKEN_BUDGET`      | Override default token budget                       |
| `CTX_SESSION_ID`        | Active AI session ID (used by `ctx trace` for context linking) |
| `CTX_OPENCODE_MAJOR`    | OpenCode generation `ctx setup opencode` deploys for (`1` or `2`); overrides detection |
| `FREEHAND_HOME`         | Override FreeHand's home directory for `ctx setup freehand` and journal discovery (default: `~/.freehand`) |

<!-- drift-check: diff <(grep 'yaml:' internal/rc/types.go | grep -oP '"[a-z_]+"' | tr -d '"' | sort) <(sed -n '/Configuration File/,/^##[^#]/p' docs/cli/index.md | grep -oP '`[a-z_]+`' | tr -d '`' | sort -u) -->
## Configuration File

Optional `.ctxrc` (*YAML format*) at project root:

```yaml
# .ctxrc
token_budget: 8000           # Default token budget
priority_order:              # File loading priority
  - TASKS.md
  - DECISIONS.md
  - CONVENTIONS.md
auto_archive: true           # Auto-archive old items
archive_after_days: 7        # Days before archiving tasks
scratchpad_encrypt: true     # Encrypt scratchpad (default: true)
event_log: false             # Enable local hook event logging
companion_check: true        # Check companion tools at session start
entry_count_learnings: 30    # Drift warning threshold (0 = disable)
entry_count_decisions: 20    # Drift warning threshold (0 = disable)
convention_line_count: 200   # Line count warning for CONVENTIONS.md (0 = disable)
injection_token_warn: 15000  # Oversize injection warning (0 = disable)
context_window: 200000       # Auto-detected for Claude Code and Gemini; override for other tools
billing_token_warn: 0        # One-shot billing warning at this token count (0 = disabled)
eocc_threshold_tokens: 0     # End-of-Conversation Compaction (EoCC) nudge threshold in tokens (0 = disabled)
key_rotation_days: 90        # Days before key rotation nudge
auto_prune_days: 7           # Days before stale session-state files are pruned on load (0/neg = default)
agent_cooldown_minutes: 10   # Minutes between repeated `ctx agent` emissions (0 = disable)
agent_include_handover: false # Include the newest handover in `ctx agent` packets
task_budget_pct: 0.40        # Fraction of the agent token budget for tasks (0-1; 0 = none)
convention_budget_pct: 0.20  # Fraction of the agent token budget for conventions (0-1; 0 = none)
title_slug_max_len: 50       # Max characters in journal filename slugs (0/neg = default)
recall_list_limit: 20        # Default `ctx journal source` list size (0/neg = default)
session_prefixes:            # Recognized session header prefixes (extend for i18n)
  - "Session:"               # English (default)
  # - "Oturum:"              # Turkish (add as needed)
  # - "セッション:"             # Japanese (add as needed)
freshness_files:             # Files with technology-dependent constants (opt-in)
  - path: config/thresholds.yaml
    desc: Model token limits and batch sizes
    review_url: https://docs.example.com/limits  # Optional
notify:                      # Webhook notification settings
  events:                    # Required: only listed events fire
    - loop
    - nudge
    - relay
    # - heartbeat            # Every-prompt session-alive signal
tool: ""                     # Active AI tool: claude, cursor, cline, kiro, codex, agy, freehand
steering:                    # Steering layer configuration
  dir: .context/steering     # Steering files directory
  default_inclusion: manual  # Default inclusion mode (always, auto, manual)
  default_tools: []          # Default tool filter for new steering files
hooks:                       # Hook system configuration
  dir: .context/hooks        # Hook scripts directory
  timeout: 10                # Per-hook execution timeout in seconds
  enabled: true              # Whether hook execution is enabled
dream:                       # ctx-dream config (opt-in; off by default)
  enabled: false             # Master switch — nothing runs until true
  mode: discipline           # Pass mode (v1: discipline)
  source: ideas              # Pass scope; sessions/all opt in to transcripts
  lookback: 50               # Max historical episode digests for clustering
  max: 50                    # Max new or changed sources per pass (ideas/ first)
  cadence: "30 2 * * *"      # Cron schedule for the nightly pass
  quiet_minutes: 60          # Skip a pass if active within this window
  budget: 30                 # Step/token ceiling per pass
  model: ""                  # Executor model ("" = session default)
  executor: ""               # Executor command ("" = claude -p reference)
  retention_days: 30         # Days a run, digest, or draft is kept
```

| Field                   | Type       | Default        | Description                                                                                                    |
|-------------------------|------------|----------------|----------------------------------------------------------------------------------------------------------------|
| `token_budget`          | `int`      | `8000`         | Default token budget for `ctx agent`                                                                           |
| `priority_order`        | `[]string` | *(all files)*  | File loading priority for context packets                                                                      |
| `auto_archive`          | `bool`     | `true`         | Auto-archive completed tasks                                                                                   |
| `archive_after_days`    | `int`      | `7`            | Days before completed tasks are archived                                                                       |
| `scratchpad_encrypt`    | `bool`     | `true`         | Encrypt scratchpad with AES-256-GCM                                                                            |
| `event_log`             | `bool`     | `false`        | Enable local hook event logging to `.context/state/events.jsonl`                                               |
| `companion_check`       | `bool`     | `true`         | Check companion tool availability (canonical: Gemini Search, GitNexus; equivalents work) during `/ctx-remember`|
| `entry_count_learnings` | `int`      | `30`           | Drift warning when `LEARNINGS.md` exceeds this count                                                           |
| `entry_count_decisions` | `int`      | `20`           | Drift warning when `DECISIONS.md` exceeds this count                                                           |
| `convention_line_count` | `int`      | `200`          | Line count warning for `CONVENTIONS.md`                                                                        |
| `injection_token_warn`  | `int`      | `15000`        | Warn when auto-injected context exceeds this token count (0 = disable)                                         |
| `context_window`        | `int`      | `200000`       | Context window size in tokens. Auto-detected for Claude (200k/1M) and Gemini (1M); override for other tools    |
| `billing_token_warn`    | `int`      | `0` *(off)*    | One-shot warning when session tokens exceed this threshold (0 = disabled)                                      |
| `eocc_threshold_tokens` | `int`      | `0` *(off)*    | Token threshold for the End-of-Conversation Compaction (EoCC) nudge, Claude Code only (reads the session transcript). The nudge asks for an execution brief, and the next session resumes from it with `/ctx-remember` (or `agent_include_handover`). 0 = disabled; skipped, and logged, if the session starts at or above it; re-arms after usage drops back under it (for example after `/compact`) |
| `key_rotation_days`     | `int`      | `90`           | Days before encryption key rotation nudge                                                                      |
| `session_prefixes`      | `[]string` | `["Session:"]` | Recognized Markdown session header prefixes. Extend to parse sessions written in other languages               |
| `freshness_files`       | `[]object` | *(none)*       | Files to track for staleness (path, desc, optional review_url). Hook warns after 6 months without modification |
| `notify.events`         | `[]string` | *(all)*        | Event filter for webhook notifications (empty = all)                                                           |
| `tool`                  | `string`   | *(empty)*      | Active AI tool identifier (`claude`, `cursor`, `cline`, `kiro`, `codex`, `agy`, `freehand`)                     |
| `steering.dir`          | `string`   | `.context/steering` | Steering files directory                                                                                  |
| `steering.default_inclusion` | `string` | `manual`    | Default inclusion mode for new steering files (`always`, `auto`, `manual`)                                     |
| `steering.default_tools` | `[]string` | *(all)*       | Default tool filter for new steering files (empty = all tools)                                                 |
| `hooks.dir`             | `string`   | `.context/hooks` | Hook scripts directory                                                                                      |
| `hooks.timeout`         | `int`      | `10`           | Per-hook execution timeout in seconds                                                                          |
| `hooks.enabled`         | `bool`     | `true`         | Whether hook execution is enabled                                                                              |
| `auto_prune_days`       | `int`      | `7`            | Days before stale session-state files are auto-pruned on load (non-positive falls back to the default)         |
| `agent_cooldown_minutes`| `int`      | `10`           | Minutes between repeated `ctx agent` emissions; an explicit `0` disables the cooldown                          |
| `agent_include_handover`| `bool`     | `false`        | Include the newest handover in `ctx agent` packets when `--include-handover` is not given                     |
| `task_budget_pct`       | `number`   | `0.40`         | Fraction of the `ctx agent` token budget for tasks (clamped `0`–`1`; explicit `0` = none)                     |
| `convention_budget_pct` | `number`   | `0.20`         | Fraction of the `ctx agent` token budget for conventions (clamped `0`–`1`; explicit `0` = none)               |
| `title_slug_max_len`    | `int`      | `50`           | Maximum characters in title-derived journal filename slugs (non-positive falls back to the default)            |
| `recall_list_limit`     | `int`      | `20`           | Default `ctx journal source` list size when `--limit` is omitted (non-positive falls back to the default)      |

**Priority order:** CLI flags > Environment variables > `.ctxrc` > Defaults

All settings are optional. Missing values use defaults.
