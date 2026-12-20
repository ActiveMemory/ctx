---
#   /    ctx:                         https://ctx.ist
# ,'`./    do you remember?
# `.,'\
#   \    Copyright 2026-present Context contributors.
#                 SPDX-License-Identifier: Apache-2.0

title: "ctx for OpenCode"
icon: lucide/terminal
---

![ctx](../images/ctx-banner.png)

## The Problem

Every OpenCode session starts from zero. You re-explain your architecture,
the AI repeats mistakes it made yesterday, and decisions get rediscovered
instead of remembered.

**Without `ctx`:**

```
> "Add the validation middleware we discussed"

I don't have context about previous discussions. Could you describe
what validation middleware you're referring to?
```

**With `ctx`:**

```
> "Add the validation middleware we discussed"

Yes. From the Jan 15 session. You decided on Zod schemas at the
route level (DECISIONS.md #12), and the pattern is in
CONVENTIONS.md. I'll follow the existing middleware in
src/middleware/auth.ts as a reference.
```

That's the whole pitch: **your AI remembers**.

## Setup (One Command)

Install the `ctx` binary first ([installation docs](getting-started.md#installation)),
then run from your project root:

```bash
ctx setup opencode --write && ctx init
```

This does two things:

1. **`ctx setup opencode --write`**: generates the project-local OpenCode plugin,
   skills, and `AGENTS.md`, then merges the `ctx` MCP server into OpenCode's
   global config (`~/.config/opencode/opencode.json` or
   `$OPENCODE_HOME/opencode.json`). This writes outside the project root
   because non-interactive shells (like MCP subprocesses) cannot discover
   project-local config; the same reason the Copilot CLI integration
   writes to `~/.copilot/mcp-config.json`.
2. **`ctx init`**: creates the `.context/` directory with template files.

### OpenCode 1 and OpenCode 2

OpenCode 2 cannot load OpenCode 1 plugins, so `ctx setup opencode`
deploys the plugin for the OpenCode you have installed. It runs
`opencode --version` and prints what it chose:

```text
  OpenCode 2.x detected: deploying the OpenCode 2 plugin
```

| | OpenCode 1 | OpenCode 2 |
|---|---|---|
| Plugin | OpenCode 1 plugin API | OpenCode 2 plugin API (`Plugin.define`) |
| MCP entry | `mcp.ctx` with `"enabled": true` | same entry: OpenCode 2 reads it too |
| Context across compaction | Re-added on every compaction | Stored once per session as an instruction entry |
| Skills, `AGENTS.md` | same | same |

If setup cannot detect the version (`opencode` is not on your `PATH`,
or `opencode --version` prints no version), `ctx` keeps the OpenCode 2
plugin when this project already has it and otherwise assumes
OpenCode 1. It says which, and when `opencode --version` itself
failed it prints the error first. Set `CTX_OPENCODE_MAJOR` to choose
explicitly:

```bash
CTX_OPENCODE_MAJOR=2 ctx setup opencode --write
```

**Upgrading from OpenCode 1 to 2:** re-run `ctx setup opencode --write`
after upgrading. It replaces the plugin in place. The plugin is per
project, so re-run setup from the root of each project you use with
OpenCode. Then restart OpenCode 2's background service, which holds
the loaded plugins: `opencode service restart`. Going back to
OpenCode 1 works the same way.

The MCP entry needs no migration. Both OpenCode generations read the
same global config, and `ctx` writes the entry in the shape both
accept, so a machine can run OpenCode 1 and OpenCode 2 side by side.
(OpenCode 1 before 1.18.24 rejects a config that contains OpenCode 2's
`mcp.servers` container, so `ctx` never creates it. If your config
already has a `ctx` entry in that container, setup removes it and says
so: the one `mcp.ctx` entry serves both, and a second copy makes newer
OpenCode 1 releases log a conflict on every start.)

**Start OpenCode from the project root.** `ctx` looks for `.context/`
in the directory OpenCode was started in and does not search parent
directories. Started from a subdirectory, OpenCode still finds the
plugin, but every `ctx` call fails and the integration does nothing.

**How the plugins find `ctx`.** OpenCode 2's background
service keeps the `PATH` it was started with, so the plugin does not
rely on it. It runs the same `ctx` binary as the MCP entry, whose
absolute path setup wrote, and falls back to the service's `PATH` only
when that entry is missing, disabled, does not start `ctx` directly,
or points at a file that is gone. If you move `ctx`, re-run
`ctx setup opencode --write` to refresh the entry; the running service
picks the change up. The OpenCode 1 plugin uses the first `ctx` in
the absolute directories of your `PATH`. Neither plugin picks up a
`ctx` file merely because it sits in the working directory: relative
`PATH` entries are skipped.

The agent's own shell is separate: commands the agent types, such as
the `ctx hook pause` behind `/ctx-pause`, need `ctx` on your `PATH`
as with any other agent.

### What Gets Created

| File | Purpose |
|------|---------|
| `.opencode/plugins/ctx.ts` | Lifecycle plugin (hooks into `ctx system` commands) |
| `~/.config/opencode/opencode.json` | Global MCP server registration (or `$OPENCODE_HOME/opencode.json`) |
| `AGENTS.md` | Agent instructions (OpenCode reads this natively) |
| `.opencode/skills/ctx-*/SKILL.md` | Slash command skills (plus each skill's `references/` files) |

The plugin is a single file with no runtime dependencies; no `bun install`
or `npm install` needed. OpenCode loads it automatically: OpenCode 1
on launch, OpenCode 2 the first time its background service serves
the project.

## What Happens Automatically

The plugin wires OpenCode lifecycle events to `ctx`. You don't need to
do anything; it just works.

| Event | OpenCode 1 hook | OpenCode 2 hook | What it does |
|-------|-----------------|-----------------|--------------|
| New session | `session.created` event | `prompt` session hook, on a session's first prompt | OpenCode 1: warms `ctx` state in the background (bootstrap + agent packet) so MCP queries are fast on first use. OpenCode 2: runs `ctx system bootstrap` before the first model request and stores its output as the session's `ctx` instruction entry, then warms the agent packet in the background |
| Agent idle | `session.idle` event | `experimental.idle` session hook | Runs persistence and task-completion checks (silent: output is discarded, not surfaced to the TUI) |
| After `git commit` | `tool.execute.after` | `execute.after` tool hook | Runs `ctx system post-commit` to capture context state (OpenCode 2: only when the shell call containing `git commit` exited 0) |
| After file edit | `tool.execute.after` | `execute.after` tool hook | Runs `ctx system check-task-completion` to detect silent task completions |
| Context compaction | `experimental.session.compacting` | none | OpenCode 1: adds `ctx system bootstrap` output and the `ctx agent --budget 4000` packet to the compaction context. OpenCode 2: nothing runs, because the instruction entry stored on the first prompt survives compaction; the entry tells the agent to run `ctx agent` |

Surviving compaction matters most. When OpenCode compresses your context
window to free up tokens, the agent keeps a pointer back to your
`.context/` directory and its file inventory, so it can re-read tasks,
decisions, and learnings on demand, even though the original messages
are gone.

### How Compaction Works

When your conversation exceeds the context window, OpenCode runs a
compaction pass (you can trigger one manually with `/compact`). The
compaction agent summarizes older messages and drops the originals. Without
`ctx`, all accumulated knowledge disappears. With `ctx`, the
`ctx system bootstrap` output (context directory path and file
inventory) stays available:

- **OpenCode 1**: the plugin hooks `experimental.session.compacting` and
  appends the bootstrap output and the `ctx agent --budget 4000` packet
  to the compaction context on every compaction, so the compressed
  summary retains them.
- **OpenCode 2**: the plugin stores the bootstrap output once per
  session as a session instruction entry under the key `ctx`. OpenCode 2
  keeps instruction entries in the session's instructions and carries
  them across compaction and into forked sessions itself. The plugin
  runs nothing when a session compacts, and the pointer does not depend
  on what the summary kept. The packet is not pushed: the entry tells
  the agent to run `ctx agent`.

The packet carries the newest handover (the note a session leaves for
the next one) only when `.ctxrc` sets `agent_include_handover: true`;
`/ctx-remember` reads it in full.

The result: the agent keeps the breadcrumbs it needs to re-read tasks,
decisions, learnings, and conventions on demand, even though the
original messages that loaded them are gone.

### What Is *Not* Included

Note: dangerous-command blocking is Claude Code-specific and is not part of
the OpenCode integration. OpenCode's execution model (explicit user
approval for every shell command) makes a pre-execution blocklist
unnecessary.

## Slash Commands

The full canonical ctx skill tree ships as OpenCode skills, generated
at build time (`hack/sync-opencode-skills.sh` strips the Claude-only
`allowed-tools:` frontmatter), so skill names and behavior match the
Claude Code integration one-to-one. Four skills are Claude Code-only
and are not shipped: `ctx-permission-sanitize` (audits
`.claude/settings.local.json`), `ctx-plan-import` (reads
`~/.claude/plans/`), `ctx-dream` (headless `claude -p` cron), and
`ctx-skill-create` (authors Claude Code skills). Skills that cite
`references/` files ship those files alongside `SKILL.md`.

The ones you'll reach for most, by workflow. Session lifecycle:

| Command | When to use |
|---------|-------------|
| `/ctx-agent` | Load full context packet. Use at session start or when context feels stale. |
| `/ctx-remember` | "Do you remember?"; reads tasks, decisions, learnings, and recent journal entries. Returns a structured readback. |
| `/ctx-status` | Context summary at a glance: file count, token estimate, recent activity. |
| `/ctx-wrap-up` | End-of-session ceremony. Captures learnings, decisions, conventions, and outstanding tasks to `.context/` files. |
| `/ctx-handover` | Write a per-session handover note for the next agent (invoked by `/ctx-wrap-up`). |

The planning arc from the
[Design Before Coding](../recipes/design-before-coding.md)
recipe:

| Command | When to use |
|---------|-------------|
| `/ctx-brainstorm` | Design before implementation: turn a vague idea into a validated design. |
| `/ctx-plan` | Stress-test a plan through adversarial interview; produces a debated brief. |
| `/ctx-spec` | Scaffold a feature spec from the project template. |
| `/ctx-task-out` | Decompose a committed spec into a per-milestone implementation plan. |
| `/ctx-implement` | Execute a plan step-by-step with verification. |

Capture:

| Command | When to use |
|---------|-------------|
| `/ctx-task-add` | Add a task when follow-up work is identified. |
| `/ctx-decision-add` | Record an architectural decision with rationale. |
| `/ctx-learning-add` | Record a gotcha or lesson future sessions should know. |
| `/ctx-convention-add` | Codify a repeated pattern as a project convention. |

Knowledge-base editorial pipeline (active when `.context/kb/` exists):

| Command | When to use |
|---------|-------------|
| `/ctx-kb-ingest` | Editorial knowledge-ingestion pass over supplied sources. |
| `/ctx-kb-ask` | Q&A grounded in the existing kb. |
| `/ctx-kb-note` | Park a finding for the next ingest pass. |
| `/ctx-kb-site-review` | Mechanical structural audit of the kb. |
| `/ctx-kb-ground` | Read-only freshness audit over the kb's tracked sources. |

You don't need to use these often. The plugin handles most context loading
automatically. These are for when you want explicit control.

## MCP Tools

The `ctx` MCP server exposes tools directly to the agent. These let the AI
read and write your context files without shell commands:

| Tool | Purpose |
|------|---------|
| `ctx_add` | Add a task, decision, learning, or convention |
| `ctx_complete` | Mark a task done by number or text match |
| `ctx_search` | Full-text search across all `.context/` files |
| `ctx_next` | Suggest the next pending task by priority |
| `ctx_drift` | Detect stale context: dead paths, missing files |
| `ctx_compact` | Archive completed tasks, clean empty sections |
| `ctx_remind` | List pending session-scoped reminders |
| `ctx_status` | Context health: file count, token estimate |
| `ctx_steering_get` | Retrieve steering files applicable to the current prompt |
| `ctx_journal_source` | Query recent AI session history |
| `ctx_sessionevent` | Signal session start/end lifecycle events |
| `ctx_watch_update` | Apply structured updates to `.context/` files |
| `ctx_checktaskcompletion` | After a write, detect silently completed tasks |

Those are the core tools. The server exposes about fifty more, each
named after the `ctx` command it runs and behaving exactly like it:

| Area | Tools |
|------|-------|
| Context packets | `ctx_agent`, `ctx_load`, `ctx_index` |
| Dream | `ctx_dream_run`, `ctx_dream_status`, `ctx_dream_review`, `ctx_dream_accept` |
| Handover | `ctx_handover_write`, `ctx_handover_latest`, `ctx_handover_list` |
| Knowledge base | `ctx_kb_topics`, `ctx_kb_read`, `ctx_kb_search`, `ctx_kb_note` |
| Skills | `ctx_skill_list`, `ctx_skill_get`, `ctx_skill_install` |
| Memory bridge | `ctx_memory_status`, `ctx_memory_diff`, `ctx_memory_sync`, `ctx_memory_import` |
| Hub connection | `ctx_connection_status`, `ctx_connection_sync`, `ctx_connection_publish` |
| Journal | `ctx_journal_get`, `ctx_journal_search`, `ctx_journal_import` |
| Provenance | `ctx_trace`, `ctx_trace_file`, `ctx_change` |
| Diagnostics | `ctx_usage`, `ctx_doctor`, `ctx_sysinfo` |

The [MCP server reference](../cli/mcp.md#tools) lists every tool with
its arguments, and says which are read-only.

You don't invoke these yourself. The agent uses them as needed.

## Refreshing the Integration

If you re-run `ctx setup opencode --write` (e.g., after updating `ctx`), the
plugin and skills are rewritten in place. **Restart OpenCode to pick up the
refreshed plugin**. OpenCode 1 only loads plugins at launch, not
mid-session. OpenCode 2 keeps loaded plugins in its background service,
so restart that: `opencode service restart`.

## Troubleshooting

| Symptom | Cause | Fix |
|---------|-------|-----|
| `opencode mcp list` shows `ctx ✗ failed MCP error -32000: Connection closed` | MCP subprocess started outside the project root | Re-run `ctx setup opencode --write` to regenerate the sh-wrapper that `cd`s to the project root before invoking `ctx` |
| Plugin installed but no hooks fire | Flat-file vs. subdirectory discovery mismatch (OpenCode requires `.opencode/plugins/<name>.ts`, not a subfolder) | Verify the plugin is at `.opencode/plugins/ctx.ts`. Check with `opencode --print-logs --log-level DEBUG` |
| `ctx agent` Markdown leaking into the TUI | BunShell command missing `.nothrow().quiet()` | Update to the latest plugin: `ctx setup opencode --write` and restart |
| `opencode plugin list` shows the plugin with ID `-` (OpenCode 2) | An OpenCode 1 plugin deployed to OpenCode 2; the server log says "Plugin must export a default definition" | Re-run `ctx setup opencode --write` with OpenCode 2 on `PATH`, or with `CTX_OPENCODE_MAJOR=2` |
| MCP tools work but no hooks fire (OpenCode 2) | The MCP entry's command is not `<absolute path to ctx> mcp serve` (for example it goes through `env` or a shell) and `ctx` is not on the `PATH` the background service was started with | Re-run `ctx setup opencode --write`, or run `opencode service restart` from a shell that has `ctx` on `PATH` |
| Setup says "OpenCode version not detected" | `opencode` was not on `PATH` when setup ran, or `opencode --version` printed no version; the line above it gives the error when the command failed | Set `CTX_OPENCODE_MAJOR` to `1` or `2` and re-run setup |

## Verify It Works

Start a new OpenCode session and ask:

```
Do you remember?
```

The AI should cite specific context: current tasks, recent decisions, or
previous session topics. If it says "I don't have memory" or "Let me
check," something went wrong; check that the plugin installed correctly
and `.context/` has files in it.

## What's Next

- [Your First Session](first-session.md): step-by-step walkthrough from
  `ctx init` to verified recall.
- [Common Workflows](common-workflows.md): day-to-day commands for
  tracking context, checking health, and browsing history.
- [Context Files](context-files.md): what lives in `.context/` and how
  each file is used.
