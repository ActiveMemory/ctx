---
#   /    ctx:                         https://ctx.ist
# ,'`./    do you remember?
# `.,'\
#   \    Copyright 2026-present Context contributors.
#                 SPDX-License-Identifier: Apache-2.0

title: "Pausing Context Hooks"
icon: lucide/pause
---

![ctx](../images/ctx-banner.png)

## The Problem

Not every session needs the full ceremony. Quick investigations, one-off
questions, small fixes unrelated to active project work: These tasks
don't benefit from persistence nudges, ceremony reminders, or knowledge
checks. Every hook still fires, consuming tokens and attention on work
that won't produce learnings or decisions worth capturing.

## TL;DR

| Command                       | What it does                             |
|-------------------------------|------------------------------------------|
| `ctx hook pause` or `/ctx-pause`   | Silence all nudge hooks for this session |
| `ctx hook resume` or `/ctx-resume` | Restore normal hook behavior             |

Pause is **session-scoped**: It only affects the current session.
Other sessions (same project, different terminal) are unaffected.

`ctx hook pause`, run from the agent's shell, takes the session ID
from the variable the tool sets there, the first one set of
`OPENCODE_SESSION_ID` (OpenCode 2), `ANTIGRAVITY_CONVERSATION_ID`
(Antigravity), `CLAUDE_CODE_SESSION_ID`, `CODEX_THREAD_ID` and
`PI_SESSION_ID` (sanitized for state filenames; falls back to
`unknown` when empty). GitHub Copilot CLI sets none:
pause and resume there with `--session-id <ID>` (`/session` shows the
ID), which `/ctx-pause` asks you for. OpenCode 1 sends ctx no session
ID at all, so its hooks read `unknown` and one pause covers every
OpenCode 1 session in the project.

A tool started from another tool's shell (Codex run from a Claude Code
command, Pi run from Codex, Antigravity run from OpenCode 2, OpenCode 1
run from any of them) inherits that tool's variable, and the bare
command can then pause the outer session. Both commands print the
session they acted on. In that case pass the inner session with
`--session-id`, to pause and to resume: the value of
`ANTIGRAVITY_CONVERSATION_ID`, `CLAUDE_CODE_SESSION_ID`,
`CODEX_THREAD_ID` or `PI_SESSION_ID`, and for OpenCode 1 `ctx hook pause --session-id
unknown` and `ctx hook resume --session-id unknown`. OpenCode 2's
variable comes first, so it needs no flag.

The `/ctx-pause` an older `ctx setup copilot-cli` deployed runs a bare
`ctx hook pause`, which pauses no Copilot CLI session: after upgrading
`ctx`, rerun `ctx setup copilot-cli --write` to refresh the skills
under `.github/skills/`.

## What Gets Paused

All nudge and reminder hooks go silent:

* Context size checkpoints
* Ceremony adoption nudges
* Persistence reminders
* Journal maintenance reminders
* Knowledge growth nudges
* Map staleness nudges
* Version update nudges
* Resource pressure warnings
* QA reminders
* Post-commit nudges
* Specs nudges
* Backup age warnings
* Context load gate
* Pending reminders relay

## What Still Fires

**Security hooks** always run, even when paused:

* `block-non-path-ctx`: prevents `./ctx` invocations
* `block-dangerous-commands`: blocks `sudo`, force push, etc.

## Workflow

```bash
# 1. Session starts: Context loads normally.

# 2. You realize this is a quick task
ctx hook pause

# 3. Work without interruption: hooks are silent

# 4. Session evolves into real work? Resume first
ctx hook resume

# 5. Now wrap up normally
# /ctx-wrap-up
```

## Graduated Reminder

Paused hooks aren't completely invisible. A minimal indicator appears so
you always know the state:

| Paused turns | What you see                                    |
|--------------|-------------------------------------------------|
| 1-5          | `ctx:paused`                                    |
| 6+           | `ctx:paused (N turns): resume with /ctx-resume` |

This prevents the "forgot I paused" problem during long sessions.

## Tips

- **Resume before wrapping up.** If your quick task turns into real work,
  resume hooks before running `/ctx-wrap-up`. The wrap-up ceremony needs
  active hooks to capture learnings properly.

- **Initial context load is unaffected.** The ~8k token startup injection
  (CLAUDE.md, playbook, constitution) happens before any command runs.
  Pause only affects hooks that fire *during* the session.

- **Use for quick investigations.** Debugging a stack trace? Checking a
  git log? Answering a colleague's question? Pause, do the work, close
  the session. No ceremony needed.

- **Don't use for real work.** If you're implementing features, fixing
  bugs, or making decisions: keep hooks active. The nudges exist to
  prevent context loss.

## See Also

*See also: [Session Ceremonies](session-ceremonies.md): the bookend
rituals that pause lets you skip when they aren't needed.*

*See also: [Customizing Hook Messages](customizing-hook-messages.md):
if you want to change what hooks say rather than silencing them entirely.*

*See also: [The Complete Session](session-lifecycle.md): the full
session workflow that pause shortcuts for quick tasks.*
