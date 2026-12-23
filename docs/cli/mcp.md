---
#   /    ctx:                         https://ctx.ist
# ,'`./    do you remember?
# `.,'\
#   \    Copyright 2026-present Context contributors.
#                 SPDX-License-Identifier: Apache-2.0

title: MCP Server
icon: lucide/plug
---

![ctx](../images/ctx-banner.png)

## `ctx mcp`

Run `ctx` as a [Model Context Protocol](https://modelcontextprotocol.io)
(MCP) server. MCP is a standard protocol that lets AI tools discover
and consume context from external sources via JSON-RPC 2.0 over
stdin/stdout.

This makes `ctx` accessible to **any MCP-compatible AI tool** without
custom hooks or integrations:

- Claude Desktop
- Cursor
- Windsurf
- VS Code Copilot
- Any tool supporting MCP

### `ctx mcp serve`

Start the MCP server. This command reads JSON-RPC 2.0 requests from
stdin and writes responses to stdout. It is intended to be launched
by MCP clients (Claude Desktop, Cursor, VS Code Copilot), **not run
directly from a shell**. See [Configuration](#configuration) below
for how each host launches it.

**Flags:** None. The server resolves the context directory by
reading `$PWD/.context/`. The MCP host must launch the server
from the project root (or its launch wrapper must `cd` first).
There is no env-var or walk-up resolution.

**Examples**:

```bash
# Normal invocation (by an MCP client via stdio transport,
# from the project root)
ctx mcp serve

# Verify the binary starts without a client attached (Ctrl-C to exit)
ctx mcp serve < /dev/null
```

---

## Configuration

### Claude Desktop

Add to `~/Library/Application Support/Claude/claude_desktop_config.json`:

```json
{
  "mcpServers": {
    "ctx": {
      "command": "ctx",
      "args": ["mcp", "serve"]
    }
  }
}
```

### Cursor

Add to `.cursor/mcp.json` in your project:

```json
{
  "mcpServers": {
    "ctx": {
      "command": "ctx",
      "args": ["mcp", "serve"]
    }
  }
}
```

### VS Code (Copilot)

Add to `.vscode/mcp.json`:

```json
{
  "servers": {
    "ctx": {
      "command": "ctx",
      "args": ["mcp", "serve"]
    }
  }
}
```

---

## Resources

Resources expose context files as read-only content. Each resource
has a URI, name, and returns Markdown text.

| URI                          | Name           | Description                                  |
|------------------------------|----------------|----------------------------------------------|
| `ctx://context/constitution` | constitution   | Hard rules that must never be violated       |
| `ctx://context/tasks`        | tasks          | Current work items and their status          |
| `ctx://context/conventions`  | conventions    | Code patterns and standards                  |
| `ctx://context/architecture` | architecture   | System architecture documentation            |
| `ctx://context/decisions`    | decisions      | Architectural decisions with rationale       |
| `ctx://context/learnings`    | learnings      | Gotchas, tips, and lessons learned           |
| `ctx://context/glossary`     | glossary       | Project-specific terminology                 |
| `ctx://context/playbook`     | playbook       | How agents should use this system            |
| `ctx://context/agent`        | agent          | All files assembled in priority read order   |

The `agent` resource assembles all non-empty context files into a
single Markdown document, ordered by the configured read priority.

### Resource Subscriptions

Clients can subscribe to resource changes via `resources/subscribe`.
The server polls for file mtime changes (default: 5 seconds) and
emits `notifications/resources/updated` when a subscribed file
changes on disk.

---

## Tools

Tools expose `ctx` commands as callable operations. Each tool accepts
JSON arguments and returns text results.

Most tools run the `ctx` command they are named after and return what
it prints, so a tool takes the same options, applies the same `.ctxrc`
defaults, and fails with the same message as the command. Such a tool
is named `ctx_` plus the command path (`ctx dream review` is
`ctx_dream_review`) and its arguments are the command's flags in
snake_case. A few read-only tools have no command behind them; each
says so. Like the CLI, tools that run a command need an initialized
`.context/` inside a git working tree.

Tools marked **Read-only** never write. A client can approve those
once and keep asking before the rest. Tools marked **Destructive** can
delete or overwrite; the other writing tools only add or move.

Arguments that name a file (`file`, `json_file`, `path`, `source`)
must stay inside the project: a path with a `..` element, or one that
leads out of the project directly or through a symbolic link, is
rejected before the command runs.

When a call asks for JSON (`json: true`, or `format: "json"`), the
result is the command's JSON output alone. Every other result may end
with advisory lines after a `---` separator.

| Area                           | Tools |
|--------------------------------|-------|
| Core context                   | `ctx_status`, `ctx_add`, `ctx_complete`, `ctx_drift`, `ctx_compact`, `ctx_next`, `ctx_search`, `ctx_watch_update`, `ctx_journal_source`, `ctx_remind`, `ctx_steering_get` |
| Session lifecycle              | `ctx_sessionevent`, `ctx_session_start`, `ctx_session_end`, `ctx_checktaskcompletion` |
| Context packets and files      | `ctx_agent`, `ctx_load`, `ctx_index`, `ctx_disclosure_inspect`, `ctx_sync` |
| Dream                          | `ctx_dream_run`, `ctx_dream_status`, `ctx_dream_review`, `ctx_dream_preview`, `ctx_dream_accept`, `ctx_dream_reject`, `ctx_dream_amend` |
| Handover                       | `ctx_handover_write`, `ctx_handover_latest`, `ctx_handover_list` |
| Knowledge base                 | `ctx_kb_topics`, `ctx_kb_read`, `ctx_kb_search`, `ctx_kb_note`, `ctx_kb_topic_new`, `ctx_kb_reindex` |
| Skills                         | `ctx_skill_list`, `ctx_skill_get`, `ctx_skill_install`, `ctx_skill_remove` |
| Memory bridge                  | `ctx_memory_status`, `ctx_memory_diff`, `ctx_memory_sync`, `ctx_memory_import` |
| Hub connection                 | `ctx_connection_status`, `ctx_connection_publish`, `ctx_connection_sync`, `ctx_connection_subscribe` |
| Journal                        | `ctx_journal_get`, `ctx_journal_search`, `ctx_journal_import`, `ctx_journal_lock`, `ctx_journal_unlock` |
| Provenance and changes         | `ctx_trace`, `ctx_trace_file`, `ctx_trace_tag`, `ctx_change` |
| Usage and diagnostics          | `ctx_usage`, `ctx_doctor`, `ctx_sysinfo` |
| Reminders, tasks, and steering | `ctx_remind_add`, `ctx_remind_dismiss`, `ctx_task_archive`, `ctx_task_snapshot`, `ctx_steering_list`, `ctx_steering_preview` |

Commands that set up a machine, administer a hub, read the encrypted
scratchpad, stream forever, or rewrite files in bulk have no tool:
`ctx init`, `ctx setup`, `ctx config`, `ctx hook`, `ctx hub`,
`ctx pad`, `ctx watch`, and the like stay on the command line.

### `ctx_status`

Show context health: file count, token estimate, and per-file summary.

**Arguments:** None. **Read-only.**

### `ctx_add`

Add a task, decision, learning, or convention to the context.

| Argument      | Type   | Required    | Description                                      |
|---------------|--------|-------------|--------------------------------------------------|
| `type`        | string | Yes         | Entry type: task, decision, learning, convention |
| `content`     | string | Yes         | Title or main content                            |
| `priority`    | string | No          | Priority level (tasks only): high, medium, low   |
| `section`     | string | Conditional | Target section (required for tasks)              |
| `context`     | string | Conditional | Context field (decisions and learnings)          |
| `rationale`   | string | Conditional | Rationale (decisions only)                       |
| `consequence` | string | Conditional | Consequence (decisions only)                     |
| `lesson`      | string | Conditional | Lesson learned (learnings only)                  |
| `application` | string | Conditional | How to apply (learnings only)                    |
| `session_id`  | string | Conditional | AI session ID (tasks, decisions, learnings)      |
| `branch`      | string | No          | Git branch (default: resolved from git)          |
| `commit`      | string | No          | Git commit hash (default: resolved from git)     |

Tasks, decisions, and learnings require `session_id` unless `.ctxrc`
[`provenance_required`](../home/configuration.md#option-reference)
relaxes it: pass the `Session` value ctx relays into the agent's
context, or `unknown` when there is none. When both `branch` and
`commit` are omitted, blank, or `unknown` (in any letter case), the
server reads them from git, falling back to `unknown` when git cannot
answer. Pass both only when working in another checkout: the server
never fills one half of the pair. `section`, `priority`, `branch`, and
`commit` are trimmed, so a blank `section` counts as omitted. A task
writes `priority`, `branch`, and `commit` as tags and rejects one that
still contains whitespace; other entries do not store them and accept
whitespace in them.

### `ctx_complete`

Mark a task as done by number or text match.

| Argument | Type   | Required | Description                              |
|----------|--------|----------|------------------------------------------|
| `query`  | string | Yes      | Task number (e.g. "1") or search text    |

### `ctx_drift`

Detect stale or invalid context. Returns violations, warnings, and
passed checks.

**Arguments:** None. **Read-only.**

### `ctx_journal_source`

Query recent AI session history (summaries, decisions, topics).

| Argument | Type   | Required | Description                                            |
|----------|--------|----------|--------------------------------------------------------|
| `limit`  | number | No       | Max sessions to return (default: 5)                    |
| `since`  | string | No       | ISO date filter: sessions after this date (YYYY-MM-DD) |

**Read-only.**

### `ctx_watch_update`

Apply a structured context update to `.context/` files. Supports
task, decision, learning, convention, and complete entry types.
Human confirmation is required before calling.

| Argument      | Type   | Required    | Description                                                |
|---------------|--------|-------------|------------------------------------------------------------|
| `type`        | string | Yes         | Entry type: task, decision, learning, convention, complete |
| `content`     | string | Yes         | Main content                                               |
| `priority`    | string | No          | Priority level (tasks only): high, medium, low             |
| `section`     | string | Conditional | Target section (required for tasks)                        |
| `context`     | string | Conditional | Context background (decisions/learnings)                   |
| `rationale`   | string | Conditional | Rationale (decisions only)                                 |
| `consequence` | string | Conditional | Consequence (decisions only)                               |
| `lesson`      | string | Conditional | Lesson learned (learnings only)                            |
| `application` | string | Conditional | How to apply (learnings only)                              |
| `session_id`  | string | Conditional | AI session ID (tasks, decisions, learnings)                |
| `branch`      | string | No          | Git branch (default: resolved from git)                    |
| `commit`      | string | No          | Git commit hash (default: resolved from git)               |

Provenance works as for [`ctx_add`](#ctx_add).

### `ctx_compact`

Move completed tasks to the archive section and remove empty
sections from context files. Human confirmation required.

| Argument  | Type    | Required | Description                                              |
|-----------|---------|----------|----------------------------------------------------------|
| `archive` | boolean | No       | Also write tasks to `.context/archive/` (default: false) |

### `ctx_next`

Suggest the next pending task based on priority and position.

**Arguments:** None. **Read-only.**

### `ctx_checktaskcompletion`

Advisory check: after a write operation, detect if any pending tasks
were silently completed. Returns nudge text if a match is found.

| Argument        | Type   | Required | Description                             |
|-----------------|--------|----------|-----------------------------------------|
| `recent_action` | string | No       | Brief description of what was just done |

**Read-only.**

### `ctx_sessionevent`

Signal a session lifecycle event. Type `end` triggers the session-end
persistence ceremony - human confirmation required.

| Argument | Type   | Required | Description                                                  |
|----------|--------|----------|--------------------------------------------------------------|
| `type`   | string | Yes      | Event type: start, end                                       |
| `caller` | string | No       | Caller identifier (cursor, windsurf, vscode, claude-desktop) |

### `ctx_steering_get`

Retrieve applicable steering files for a prompt. Without a prompt,
returns always-included files only.

| Argument | Type   | Required | Description                                                |
|----------|--------|----------|------------------------------------------------------------|
| `prompt` | string | No       | Prompt text to match against steering file descriptions    |

**Read-only.**

### `ctx_search`

Search across `.context/` files for a query string. Returns matching
lines with file paths and line numbers.

| Argument | Type   | Required | Description                    |
|----------|--------|----------|--------------------------------|
| `query`  | string | Yes      | Search string to match against |

**Read-only.**

### `ctx_session_start`

Execute session-start hooks and return aggregated context from hook
outputs.

**Arguments:** None.

### `ctx_session_end`

Execute session-end hooks with an optional summary. Returns aggregated
context from hook outputs.

| Argument  | Type   | Required | Description                          |
|-----------|--------|----------|--------------------------------------|
| `summary` | string | No       | Session summary passed to hook scripts |

### `ctx_remind`

List pending session-scoped reminders.

**Arguments:** None. **Read-only.**
### `ctx_agent`

Print the AI-ready context packet: constitution rules, current tasks,
conventions, and the decisions and learnings scored most relevant,
fitted to a token budget. Use it to load project memory sized to your
context window.

| Argument           | Type    | Required | Description                                                                |
|--------------------|---------|----------|----------------------------------------------------------------------------|
| `budget`           | integer | No       | Token budget for the packet (default: token_budget from .ctxrc, else 8000) |
| `format`           | string  | No       | Output format: md (default) or json                                        |
| `include_handover` | boolean | No       | Include the newest handover (default: agent_include_handover from .ctxrc)  |
| `include_hub`      | boolean | No       | Include ctx Hub entries in the packet                                      |
| `skill`            | string  | No       | Name of an installed skill whose body is added to the packet               |

Runs `ctx agent`. **Read-only.**

The CLI's `--cooldown` is always off for this tool: a call always
returns the packet.

### `ctx_load`

Output the assembled context: every context file in read order, fitted
to a token budget. Use ctx_agent for the scored, compact packet; use
this for the full text.

| Argument | Type    | Required | Description                                                              |
|----------|---------|----------|--------------------------------------------------------------------------|
| `budget` | integer | No       | Token budget for assembly (default: token_budget from .ctxrc, else 8000) |
| `raw`    | boolean | No       | Return raw file contents without assembly                                |

Runs `ctx load`. **Read-only.**

### `ctx_index`

Project the Markdown headings of a knowledge file as a table of
contents. Read it before opening a long file to find the entry you need.

| Argument | Type    | Required | Description                                                                |
|----------|---------|----------|----------------------------------------------------------------------------|
| `file`   | string  | Yes      | Path, inside the project, of the Markdown file, e.g. .context/DECISIONS.md |
| `depth`  | integer | No       | Deepest heading level to include: 2 (default) shows ## only, 3 adds ###    |
| `json`   | boolean | No       | Return machine-readable JSON instead of text                               |

Runs `ctx index`. **Read-only.**

### `ctx_disclosure_inspect`

Report a knowledge file's staged entries and current themes under
progressive disclosure. Read-only.

| Argument | Type    | Required | Description                                                                        |
|----------|---------|----------|------------------------------------------------------------------------------------|
| `file`   | string  | Yes      | Path of the knowledge file: .context/LEARNINGS.md, DECISIONS.md, or CONVENTIONS.md |
| `json`   | boolean | No       | Return machine-readable JSON instead of text                                       |

Runs `ctx disclosure inspect`. **Read-only.**

### `ctx_sync`

Report where the context files are out of step with the codebase: new
directories, dependencies, and configuration that the context does not
mention yet, each with a suggestion. Read-only.

| Argument  | Type    | Required | Description                            |
|-----------|---------|----------|----------------------------------------|
| `dry_run` | boolean | No       | Show what would happen without writing |

Runs `ctx sync`. **Read-only.**

The command only reports; it changes no file with or without `dry_run`.

### `ctx_dream_run`

Start a dream pass in the background: a gated memory-consolidation run
that reads ideas/ (and, when source says so, local session transcripts)
and writes proposals into the gitignored dreams/ notebook. It never
changes canonical memory. Returns at once, before the pass has decided
whether it has anything to do; ctx_dream_status shows what the pass
printed, then ctx_dream_review lists its proposals.

| Argument   | Type    | Required | Description                                                                                                      |
|------------|---------|----------|------------------------------------------------------------------------------------------------------------------|
| `budget`   | integer | No       | Step/token budget for the pass (positive integer)                                                                |
| `force`    | boolean | No       | Bypass the dream.enabled and cadence gate for a manual pass                                                      |
| `lookback` | integer | No       | Maximum historical episode digests given to the pass for clustering (positive integer)                           |
| `max`      | integer | No       | Maximum new or changed sources processed in the pass (positive integer)                                          |
| `source`   | string  | No       | Source scope: ideas (default), sessions, or all. sessions and all opt in to reading local AI session transcripts |

Runs `ctx dream`.

The pass runs as a detached `ctx dream` process and this call returns as
soon as it has started, before the pass has decided whether it is due or
has anything to do. `ctx_dream_status` shows whether a pass is running
and what the last one printed; once it has finished, `ctx_dream_review`
lists its proposals.

Starting a pass while one is running does not disturb it: the second
process reports the lock and exits, and its output is added below the
running pass's in the log `ctx_dream_status` shows. The log starts
afresh with the next pass started after both have ended.

### `ctx_dream_status`

Show the dream notebook status: published runs, the newest run,
proposals awaiting review, whether a pass holds the lock right now,
whether the last pass failed, and the output of the last pass started
with ctx_dream_run.

**Arguments:** None. No CLI equivalent. **Read-only.**

### `ctx_dream_review`

List the dream proposals awaiting review, each with its id, targets,
recommended action, evidence, and rationale.

**Arguments:** None. Runs `ctx dream review`. **Read-only.**

### `ctx_dream_preview`

Print the entry a dream draft would add if the proposal were accepted.
Give the draft as json_file or inline as draft. Records nothing and
changes no context file.

| Argument    | Type   | Required | Description                                                                                                                                                                                                                   |
|-------------|--------|----------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `id`        | string | Yes      | Proposal id, as listed by ctx_dream_review                                                                                                                                                                                    |
| `draft`     | string | No       | The draft itself, as JSON in the 'ctx <noun> add --json-file' shape, for a client that cannot write files. Staged under dreams/drafts/ and used like json_file                                                                |
| `json_file` | string | No       | Path, inside the project, of a draft in the 'ctx <noun> add --json-file' shape that completes a promote-learning, promote-decision, promote-convention, or promote-task action. Use draft instead when you cannot write files |

Runs `ctx dream accept --dry-run`. **Read-only.**

Give the draft as `json_file` or as `draft`, not both.

### `ctx_dream_accept`

Accept a dream proposal's recommended action. Mechanical actions apply
at once; a promote action needs the finished draft (json_file, or draft
inline), and a promote, promote-skill, or merge action needs the
finished artifact (file).

| Argument    | Type   | Required | Description                                                                                                                                                                                                                   |
|-------------|--------|----------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `id`        | string | Yes      | Proposal id, as listed by ctx_dream_review                                                                                                                                                                                    |
| `draft`     | string | No       | The draft itself, as JSON in the 'ctx <noun> add --json-file' shape, for a client that cannot write files. Staged under dreams/drafts/ and used like json_file                                                                |
| `file`      | string | No       | Path, inside the project, of a finished artifact that completes a promote (a spec under specs/), promote-skill (a SKILL.md), or merge action                                                                                  |
| `json_file` | string | No       | Path, inside the project, of a draft in the 'ctx <noun> add --json-file' shape that completes a promote-learning, promote-decision, promote-convention, or promote-task action. Use draft instead when you cannot write files |
| `note`      | string | No       | Optional human note recorded with the disposition                                                                                                                                                                             |

Runs `ctx dream accept`.

A client that cannot write files passes the draft inline as `draft`; it
is handed to the command like `json_file`. `file` must name an artifact
that already exists in the project.

### `ctx_dream_reject`

Reject a dream proposal. The rejection is recorded so the proposal is
not surfaced again.

| Argument | Type   | Required | Description                                       |
|----------|--------|----------|---------------------------------------------------|
| `id`     | string | Yes      | Proposal id, as listed by ctx_dream_review        |
| `note`   | string | No       | Optional human note recorded with the disposition |

Runs `ctx dream reject`.

### `ctx_dream_amend`

Accept a dream proposal with a different action than the one it
recommends.

| Argument    | Type    | Required | Description                                                                                                                                                                                                                   |
|-------------|---------|----------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `action`    | string  | Yes      | Action to apply instead of the recommended one: archive, merge, promote, promote-learning, promote-convention, promote-decision, promote-skill, promote-task, mark-blog, or keep                                              |
| `id`        | string  | Yes      | Proposal id, as listed by ctx_dream_review                                                                                                                                                                                    |
| `draft`     | string  | No       | The draft itself, as JSON in the 'ctx <noun> add --json-file' shape, for a client that cannot write files. Staged under dreams/drafts/ and used like json_file                                                                |
| `dry_run`   | boolean | No       | Print the entry the draft would add; write and record nothing                                                                                                                                                                 |
| `file`      | string  | No       | Path, inside the project, of a finished artifact that completes a promote (a spec under specs/), promote-skill (a SKILL.md), or merge action                                                                                  |
| `json_file` | string  | No       | Path, inside the project, of a draft in the 'ctx <noun> add --json-file' shape that completes a promote-learning, promote-decision, promote-convention, or promote-task action. Use draft instead when you cannot write files |
| `note`      | string  | No       | Optional human note recorded with the disposition                                                                                                                                                                             |

Runs `ctx dream amend`.

### `ctx_handover_write`

Write the session handover: the note the next agent reads first. Give
what happened (summary) and what to do first (next); facts, verified,
and dead_ends make it an execution brief.

| Argument         | Type    | Required | Description                                                            |
|------------------|---------|----------|------------------------------------------------------------------------|
| `next`           | string  | Yes      | What the next agent should do first                                    |
| `summary`        | string  | Yes      | What happened this session, in the past tense                          |
| `title`          | string  | Yes      | Handover title; becomes the file slug                                  |
| `dead_ends`      | string  | No       | Failed approaches and obstacles not to repeat (recommended)            |
| `facts`          | string  | No       | Established facts, separated from assumptions (recommended)            |
| `highlights`     | string  | No       | Notable artifacts produced this session                                |
| `no_fold`        | boolean | No       | Skip closeout consumption: a mid-session checkpoint, not a session end |
| `open_questions` | string  | No       | Things that remain undecided                                           |
| `verified`       | string  | No       | File changes applied and the verification checks run (recommended)     |

Runs `ctx handover write`.

### `ctx_handover_latest`

Return the newest handover in full, with its frontmatter (branch,
commit, time). Read it at session start to resume the previous agent's
work.

**Arguments:** None. No CLI equivalent. **Read-only.**

### `ctx_handover_list`

List the handover files under .context/handovers/, newest first.

**Arguments:** None. No CLI equivalent. **Read-only.**

### `ctx_kb_topics`

List the topic pages of the knowledge base under .context/kb/topics/,
grouped topics as group/topic.

**Arguments:** None. No CLI equivalent. **Read-only.**

### `ctx_kb_read`

Read one knowledge-base page: the named topic's page, or the kb index
when no topic is given.

| Argument | Type   | Required | Description                                                                                                |
|----------|--------|----------|------------------------------------------------------------------------------------------------------------|
| `topic`  | string | No       | Topic as listed by ctx_kb_topics: a folder name, or group/topic for a grouped topic. Omit for the kb index |

No CLI equivalent. **Read-only.**

`topic` is a path under the topics folder in the form `ctx_kb_topics`
lists it: `cursor-hooks`, or `networking/dns-basics` for a topic in a
group. Anything else (`..`, an absolute path, a doubled or trailing
slash) is rejected. `ctx_kb_topics` lists the folders that hold a topic
page; a group folder is not a topic unless it has a page of its own and
no topic below it.

### `ctx_kb_search`

Search the knowledge base for a literal, case-insensitive query. Returns
matching lines with their kb-relative path and line number.

| Argument | Type   | Required | Description                        |
|----------|--------|----------|------------------------------------|
| `query`  | string | Yes      | Text to find in the knowledge base |

No CLI equivalent. **Read-only.**

### `ctx_kb_note`

Park a finding for the knowledge base: appends a timestamped note to the
kb findings file for a later ingest pass.

| Argument | Type   | Required | Description         |
|----------|--------|----------|---------------------|
| `text`   | string | Yes      | The finding to park |

Runs `ctx kb note`.

### `ctx_kb_topic_new`

Scaffold a new knowledge-base topic page from the template under
.context/kb/topics/.

| Argument | Type   | Required | Description                                    |
|----------|--------|----------|------------------------------------------------|
| `name`   | string | Yes      | Topic name; it is slugged into the folder name |

Runs `ctx kb topic new`.

### `ctx_kb_reindex`

Rebuild the managed topic index in the knowledge-base index page from
the topic folders on disk.

**Arguments:** None. Runs `ctx kb reindex`.

### `ctx_skill_list`

List the skills installed under .context/skills/, with their
descriptions.

**Arguments:** None. Runs `ctx skill list`. **Read-only.**

### `ctx_skill_get`

Return the full body of one installed skill.

| Argument | Type   | Required | Description                             |
|----------|--------|----------|-----------------------------------------|
| `name`   | string | Yes      | Skill name, as listed by ctx_skill_list |

No CLI equivalent. **Read-only.**

### `ctx_skill_install`

Install a skill from a local directory that contains a SKILL.md into
.context/skills/.

| Argument | Type   | Required | Description                                                     |
|----------|--------|----------|-----------------------------------------------------------------|
| `source` | string | Yes      | Path of a directory inside the project that contains a SKILL.md |

Runs `ctx skill install`. **Destructive.**

Over MCP the source directory must be inside the project. Install a
skill from elsewhere with `ctx skill install` on the command line.
Marked destructive because installing over a skill of the same name
replaces its files.

A skill already installed under the same name is replaced once the new
copy is complete. The project root, or the installed skill itself, is
refused as a source; see [Skill Names](skill.md#skill-names).

### `ctx_skill_remove`

Remove an installed skill from .context/skills/. The skill directory is
deleted.

| Argument | Type   | Required | Description                             |
|----------|--------|----------|-----------------------------------------|
| `name`   | string | Yes      | Skill name, as listed by ctx_skill_list |

Runs `ctx skill remove`. **Destructive.**

`name` is a single folder name; anything else is rejected.

### `ctx_memory_status`

Show the memory bridge status: the agent's native MEMORY.md, its mirror
under .context/memory/, the last sync, line counts, and whether the
source has drifted.

**Arguments:** None. Runs `ctx memory status`. **Read-only.**

The CLI exits with code 2 when the source has drifted. Over MCP drift is
reported in the text and the call succeeds.

### `ctx_memory_diff`

Show the diff between the agent's native MEMORY.md and its mirror in
.context/memory/.

**Arguments:** None. Runs `ctx memory diff`. **Read-only.**

### `ctx_memory_sync`

Copy the agent's native MEMORY.md into the .context/memory/ mirror,
archiving the previous mirror.

| Argument  | Type    | Required | Description                            |
|-----------|---------|----------|----------------------------------------|
| `dry_run` | boolean | No       | Show what would happen without writing |

Runs `ctx memory sync`.

### `ctx_memory_import`

Classify the entries of the agent's native MEMORY.md and import them
into the matching context files (decisions, learnings, conventions,
tasks).

| Argument  | Type    | Required | Description                            |
|-----------|---------|----------|----------------------------------------|
| `dry_run` | boolean | No       | Show what would happen without writing |

Runs `ctx memory import`.

### `ctx_connection_status`

Show the ctx Hub connection: the hub address, subscribed entry types,
and sync state.

**Arguments:** None. Runs `ctx connection status`. **Read-only.**

Calls to the hub are bounded at 30 seconds, here and in
`ctx_connection_publish` and `ctx_connection_sync`.

### `ctx_connection_publish`

Publish one entry (a decision, learning, convention, or task) to the
connected ctx Hub so other projects can receive it.

| Argument  | Type   | Required | Description                                         |
|-----------|--------|----------|-----------------------------------------------------|
| `content` | string | Yes      | The entry text to publish                           |
| `type`    | string | Yes      | Entry type: decision, learning, convention, or task |

Runs `ctx connection publish`.

Known issue: the hub rejects entries published this way (`entry ID
required`), as it does for `ctx connection publish` on the command line.
The tool will work once the command does.

### `ctx_connection_sync`

Pull the entries of the subscribed types from the connected ctx Hub into
.context/hub/.

**Arguments:** None. Runs `ctx connection sync`.

### `ctx_connection_subscribe`

Choose which entry types this project receives from the connected ctx
Hub.

| Argument | Type   | Required | Description                                                      |
|----------|--------|----------|------------------------------------------------------------------|
| `types`  | string | Yes      | Entry types to receive, comma-separated (e.g. decision,learning) |

Runs `ctx connection subscribe`.

### `ctx_journal_get`

Read one past session by slug or ID. Returns a bounded slice with a
footer naming the next slice; use turns to page and full for complete
message content.

| Argument    | Type    | Required | Description                                                  |
|-------------|---------|----------|--------------------------------------------------------------|
| `session`   | string  | Yes      | Session slug or ID, as listed by ctx_journal_source          |
| `full`      | boolean | No       | Return complete message content instead of the bounded view  |
| `max_chars` | integer | No       | Maximum characters to return (default 6000; 0 for unlimited) |
| `turns`     | string  | No       | 1-based inclusive turn range START:END, or a single turn     |

Runs `ctx journal source --show`. **Read-only.**

### `ctx_journal_search`

Find literal, case-insensitive text in one past session's messages and
tool outputs. Lists the matching turns, each with a turn window to pass
to ctx_journal_get.

| Argument  | Type   | Required | Description                                                                    |
|-----------|--------|----------|--------------------------------------------------------------------------------|
| `query`   | string | Yes      | Text to find in the session's messages and tool outputs (literal, not a regex) |
| `session` | string | Yes      | Session slug or ID, as listed by ctx_journal_source                            |

Runs `ctx journal source --show --grep`. **Read-only.**

### `ctx_journal_import`

Import AI session transcripts into .context/journal/ as Markdown. Give
either session, to import one, or all. all imports every new session in
the background and returns at once; with dry_run it prints the plan and
returns it.

| Argument     | Type    | Required | Description                                                                                                         |
|--------------|---------|----------|---------------------------------------------------------------------------------------------------------------------|
| `all`        | boolean | No       | Import every new session and complete any whose transcript has grown. Runs in the background unless dry_run is true |
| `dry_run`    | boolean | No       | Show what would happen without writing                                                                              |
| `regenerate` | boolean | No       | Re-import entries that already exist (enriched frontmatter is preserved)                                            |
| `session`    | string  | No       | Session slug or ID to import. Omit when all is true                                                                 |

Runs `ctx journal import`. **Destructive.**

Give either `session` or `all`. With `all` and without `dry_run`, the
import runs as a detached `ctx journal import --all --yes` process and
this call returns at once; `ctx_journal_source` shows the sessions as
they arrive. Every other form runs to completion before returning.
Marked destructive because `regenerate` rewrites entries that already
exist.

### `ctx_journal_lock`

Lock journal entries so a later import or regeneration does not
overwrite them.

| Argument  | Type    | Required | Description                                                                    |
|-----------|---------|----------|--------------------------------------------------------------------------------|
| `all`     | boolean | No       | Select every journal entry                                                     |
| `pattern` | string  | No       | Entry to select: a slug, a date, or a session ID prefix. Omit when all is true |

Runs `ctx journal lock`.

### `ctx_journal_unlock`

Unlock journal entries so import and regeneration may overwrite them
again.

| Argument  | Type    | Required | Description                                                                    |
|-----------|---------|----------|--------------------------------------------------------------------------------|
| `all`     | boolean | No       | Select every journal entry                                                     |
| `pattern` | string  | No       | Entry to select: a slug, a date, or a session ID prefix. Omit when all is true |

Runs `ctx journal unlock`.

### `ctx_trace`

Show the context behind git commits: the decisions, tasks, learnings,
and sessions linked to a commit, or to the last N commits.

| Argument | Type    | Required | Description                                    |
|----------|---------|----------|------------------------------------------------|
| `commit` | string  | No       | Commit to show (hash or ref). Omit to use last |
| `json`   | boolean | No       | Return machine-readable JSON instead of text   |
| `last`   | integer | No       | Show the context of the last N commits         |

Runs `ctx trace`. **Read-only.**

A commit that does not resolve is an error. A reference that starts with
a dash is refused: it is never passed to git.

### `ctx_trace_file`

Show the context trail of a file: the commits that touched it
(optionally a line range) and the context linked to each.

| Argument | Type    | Required | Description                                                                 |
|----------|---------|----------|-----------------------------------------------------------------------------|
| `path`   | string  | Yes      | File path inside the project, optionally with a line range (path:START-END) |
| `last`   | integer | No       | Maximum commits to show (default 20)                                        |

Runs `ctx trace file`. **Read-only.**

### `ctx_trace_tag`

Attach a context note to a commit, for a commit made without the trace
hook. Appends one entry under .context/trace/; git history is not
touched.

| Argument | Type   | Required | Description                            |
|----------|--------|----------|----------------------------------------|
| `commit` | string | Yes      | Commit to tag (hash or ref, e.g. HEAD) |
| `note`   | string | Yes      | The context note to attach             |

Runs `ctx trace tag`.

Appends one entry under `.context/trace/`. Git history is not changed.

### `ctx_change`

Show what changed since the last session: context files modified and
code committed since a time reference.

| Argument | Type   | Required | Description                                                                        |
|----------|--------|----------|------------------------------------------------------------------------------------|
| `since`  | string | No       | Time reference: a duration (24h) or a date (2026-03-01). Default: the last session |

Runs `ctx change`. **Read-only.**

### `ctx_usage`

Show per-turn token usage of recent sessions.

| Argument  | Type    | Required | Description                                                    |
|-----------|---------|----------|----------------------------------------------------------------|
| `json`    | boolean | No       | Return the raw entries as JSON Lines: one JSON object per line |
| `last`    | integer | No       | Show the last N entries (default 20)                           |
| `session` | string  | No       | Session ID prefix to filter by                                 |

Runs `ctx usage`. **Read-only.**

The CLI's `--follow` is not available: it streams until interrupted.
With `json` the result is JSON Lines, not one JSON document.

### `ctx_doctor`

Run the structural health check of the ctx setup: context files, hooks,
configuration, and integration wiring.

| Argument | Type    | Required | Description                                  |
|----------|---------|----------|----------------------------------------------|
| `json`   | boolean | No       | Return machine-readable JSON instead of text |

Runs `ctx doctor`. **Read-only.**

### `ctx_sysinfo`

Show system resource usage: memory, swap, disk, and load.

| Argument | Type    | Required | Description                                  |
|----------|---------|----------|----------------------------------------------|
| `json`   | boolean | No       | Return machine-readable JSON instead of text |

Runs `ctx sysinfo`. **Read-only.**

### `ctx_remind_add`

Add a session-scoped reminder, optionally hidden until a date.

| Argument | Type   | Required | Description                                              |
|----------|--------|----------|----------------------------------------------------------|
| `text`   | string | Yes      | The reminder text                                        |
| `after`  | string | No       | Do not surface the reminder until this date (YYYY-MM-DD) |

Runs `ctx remind add`.

### `ctx_remind_dismiss`

Dismiss one reminder by ID, or all reminders.

| Argument | Type    | Required | Description                                            |
|----------|---------|----------|--------------------------------------------------------|
| `all`    | boolean | No       | Dismiss every reminder                                 |
| `id`     | integer | No       | ID of the reminder to dismiss, as listed by ctx_remind |

Runs `ctx remind dismiss`. **Destructive.**

### `ctx_task_archive`

Move completed tasks from TASKS.md to .context/archive/, keeping their
phase headers.

| Argument  | Type    | Required | Description                            |
|-----------|---------|----------|----------------------------------------|
| `dry_run` | boolean | No       | Show what would happen without writing |

Runs `ctx task archive`.

### `ctx_task_snapshot`

Save a point-in-time copy of TASKS.md to .context/archive/.

| Argument | Type   | Required | Description                                          |
|----------|--------|----------|------------------------------------------------------|
| `name`   | string | No       | Optional snapshot name used in the archive file name |

Runs `ctx task snapshot`.

### `ctx_steering_list`

List the steering files with their inclusion mode and tool scope.

**Arguments:** None. Runs `ctx steering list`. **Read-only.**

### `ctx_steering_preview`

Show which steering files a prompt would include.

| Argument | Type   | Required | Description                                           |
|----------|--------|----------|-------------------------------------------------------|
| `prompt` | string | Yes      | Prompt text to match against steering inclusion rules |

Runs `ctx steering preview`. **Read-only.**

---

## Prompts

Prompts provide pre-built templates for common workflows. Clients
can list available prompts via `prompts/list` and retrieve a
specific prompt via `prompts/get`.

### `ctx-session-start`

Load full context at the beginning of a session. Returns all context
files assembled in priority read order with session orientation
instructions.

### `ctx-decision-add`

Format an architectural decision entry with all required fields.

| Argument       | Type   | Required | Description                    |
|----------------|--------|----------|--------------------------------|
| `content`      | string | Yes      | Decision title                 |
| `context`      | string | Yes      | Background context             |
| `rationale`    | string | Yes      | Why this decision was made     |
| `consequence`  | string | Yes      | Expected consequence           |

### `ctx-learning-add`

Format a learning entry with all required fields.

| Argument      | Type   | Required | Description                     |
|---------------|--------|----------|---------------------------------|
| `content`     | string | Yes      | Learning title                  |
| `context`     | string | Yes      | Background context              |
| `lesson`      | string | Yes      | The lesson learned              |
| `application` | string | Yes      | How to apply this lesson        |

### `ctx-reflect`

Guide end-of-session reflection. Returns a structured review prompt
covering progress assessment and context update recommendations.

### `ctx-checkpoint`

Report session statistics: tool calls made, entries added, and
pending updates queued during the current session.


