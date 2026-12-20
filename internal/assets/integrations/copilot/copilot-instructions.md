# Project Context

<!-- ctx:copilot -->
<!-- DO NOT REMOVE: This marker indicates ctx-managed content -->

## Agent Instructions

The ctx instructions for this project live in `AGENTS.md` at the
repository root, between the `ctx:agents` markers. Copilot in VS Code,
the Copilot CLI and the cloud agent load that file automatically; if it
is not already in your context, read it before starting any work and
follow it. The sections below add only what is specific to Copilot.

## Session Persistence

In addition to the handover described in `AGENTS.md`, save a session
summary to `.context/sessions/` after completing meaningful work.

### Session File Format

Create a file named `YYYY-MM-DD-topic.md`:

```markdown
# Session: YYYY-MM-DD - Brief Topic Description

## What Was Done
- Describe completed work items

## Decisions
- Key decisions made and their rationale

## Learnings
- Gotchas, tips, or insights discovered

## Next Steps
- Follow-up work or remaining items
```

### When to Save

- After completing a task or feature
- After making architectural decisions
- After a debugging session
- Before ending the session
- At natural breakpoints in long sessions

## MCP Tools (Preferred)

When an MCP server named `ctx` is available, **always prefer MCP tools
over terminal commands** for context operations. MCP tools provide
validation, session tracking, and boundary checks automatically.

| MCP Tool                    | Purpose                              |
|-----------------------------|--------------------------------------|
| `ctx_status`                | Context summary and health check     |
| `ctx_add`                   | Add task, decision, learning, or convention |
| `ctx_complete`              | Mark a task as done                  |
| `ctx_drift`                 | Check for stale or drifted context   |
| `ctx_journal_source`        | Query session history                |
| `ctx_next`                  | Get the next task to work on         |
| `ctx_compact`               | Archive completed tasks              |
| `ctx_watch_update`          | Write entry and queue for review     |
| `ctx_checktaskcompletion` | Match recent work to open tasks      |
| `ctx_sessionevent`         | Signal session start or end          |
| `ctx_remind`                | List pending reminders               |
| `ctx_search`                | Search across context files          |
| `ctx_agent`                 | Token-budgeted context packet        |
| `ctx_handover_write`        | Write the session handover           |
| `ctx_handover_latest`       | Read the newest handover             |
| `ctx_journal_get`           | Read one past session, in slices     |
| `ctx_journal_search`        | Find text in one past session        |
| `ctx_kb_search`             | Search the knowledge base            |
| `ctx_dream_review`          | List dream proposals awaiting review |
| `ctx_memory_status`         | Memory bridge status and drift       |
| `ctx_trace`                 | Context behind a commit              |
| `ctx_change`                | What changed since the last session  |
| `ctx_doctor`                | Structural health check              |

Most `ctx` commands have a tool named after them: `ctx dream review` is
`ctx_dream_review`, `ctx memory sync` is `ctx_memory_sync`. The tool
list the server advertises is the full set.

**Rule**: Do NOT run `ctx` in the terminal when the equivalent MCP tool
exists. MCP tools enforce boundary validation and track session state.
Terminal fallback is only for commands without an MCP equivalent (e.g.,
`ctx setup`, `ctx system bootstrap`).

## Governance: When to Call Tools

The MCP server tracks session state and appends warnings to tool
responses when governance actions are overdue. Follow this protocol:

### Session Lifecycle

1. **BEFORE any work**: call `ctx_sessionevent(type="start")`, then
   `ctx_status()` to load context.
2. **Before ending**: call `ctx_sessionevent(type="end")` to flush
   pending state.

### During Work

- **After making a decision or discovering a gotcha**: call `ctx_add()`
  to persist it immediately, not at session end.
- **After completing a task**: call `ctx_complete()` or
  `ctx_checktaskcompletion()`.
- **Every 10-15 tool calls or 15 minutes**: call `ctx_drift()` to
  check for stale context.
- **Before git commit**: call `ctx_status()` to verify context health.

### Responding to Warnings

When a tool response contains a `⚠` warning, act on it in your next
action. Do not ignore governance warnings; they indicate context
hygiene actions that are overdue.

When a tool response contains a `🚨 CRITICAL` warning, **stop current
work immediately** and address the violation. These indicate dangerous
commands, sensitive file access, or policy violations detected by the
VS Code extension. Review the action, revert if unintended, and explain
what happened before continuing.

### Detection Ring

The VS Code extension monitors terminal commands and file access in
real time. The following actions are flagged as violations:

- **Dangerous commands**: `sudo`, `rm -rf /`, `git push`, `git reset
  --hard`, `curl`, `wget`, `chmod 777`
- **hack/ scripts**: Direct execution of `hack/*.sh`; use `make`
  targets instead
- **Sensitive files**: Editing `.env`, `.pem`, `.key`, or files
  matching `credentials` or `secret`

Violations are recorded and surfaced as CRITICAL warnings in your next
MCP tool response. The user also sees a VS Code notification.

<!-- ctx:copilot:end -->
