---
#   /    ctx:                         https://ctx.ist
# ,'`./    do you remember?
# `.,'\
#   \    Copyright 2026-present Context contributors.
#                 SPDX-License-Identifier: Apache-2.0

title: Pause
icon: lucide/pause
---

![ctx](../images/ctx-banner.png)

## `ctx hook pause`

Pause all context nudge and reminder hooks for the current
session. Security hooks (dangerous command blocking) and
housekeeping hooks still fire.

```bash
ctx hook pause [flags]
```

**Flags**:

| Flag           | Description                         |
|----------------|-------------------------------------|
| `--session-id` | Session ID (overrides stdin)        |

**Which session**: `--session-id`, else the hook JSON on stdin, else
the session-ID variable the agent's tool sets in the shell commands
it runs, the first one set of `OPENCODE_SESSION_ID` (OpenCode 2),
`ANTIGRAVITY_CONVERSATION_ID` (Antigravity),
`CLAUDE_CODE_SESSION_ID` (Claude Code), `CODEX_THREAD_ID` (Codex) and
`PI_SESSION_ID` (Pi). Values are sanitized for state filenames (falling
back to `unknown` when empty). That is how `/ctx-pause` pauses the session
that runs it. GitHub Copilot CLI sets no such variable, so pass its
session ID (`/session` shows it) with `--session-id`; without one ctx
files the pause under `unknown` (or under the outer session whose
variable it inherited), which no Copilot CLI hook reads.

**Nested tools**: a tool started from another tool's shell inherits
that tool's variable, which can win and name the outer session (Codex
run from a Claude Code command resolves `CLAUDE_CODE_SESSION_ID`).
The command prints the session it paused; there pass the inner
session with `--session-id`, and `--session-id unknown` for
OpenCode 1, whose hooks read `unknown`.

**Example**:

```bash
# Pause hooks for a quick investigation
ctx hook pause

# Resume when ready
ctx hook resume
```

**See also**:

- [`ctx hook resume`](resume.md): the matching resume command
- [Pausing Context Hooks recipe](../recipes/session-pause.md)
