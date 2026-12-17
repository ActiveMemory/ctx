---
name: ctx-pause
description: "Pause context hooks for this session. Use when context nudges aren't needed for the current task."
allowed-tools: Bash(ctx:*)
---

Pause all context nudge and reminder hooks for the current session.
Security hooks (dangerous command blocking) still fire.

## When to Use

- User says "pause ctx", "pause context", "quiet mode"
- User says "stop the nudges", "too many reminders"
- Quick investigation or one-off task that doesn't need ceremonies
- User explicitly asks to reduce context overhead

## When NOT to Use

- User wants to silence a specific hook (use `ctx hook message edit` to
  customize or silence individual hooks)
- User wants to permanently disable hooks (edit `.claude/settings.local.json`)
- Session involves real project work that benefits from persistence nudges

## Execution

Run the pause command:

```bash
ctx hook pause
```

ctx pauses the session named by the variable your tool sets in the
shell commands it runs: `OPENCODE_SESSION_ID` (OpenCode 2),
`ANTIGRAVITY_CONVERSATION_ID` (Antigravity),
`CLAUDE_CODE_SESSION_ID` (Claude Code), `CODEX_THREAD_ID` (Codex) or
`PI_SESSION_ID` (Pi); the first one set wins. The command prints the
session it paused.

**GitHub Copilot CLI sets no such variable**, so there ctx cannot tell
which session ran the command: a bare `ctx hook pause` pauses no
Copilot CLI session. Ask the user for the session ID (`/session`
shows it), then run `ctx hook pause --session-id <ID>`. If the user
does not give one, say that the pause could not be applied instead of
confirming it.

**OpenCode 1 sends ctx no session ID at all**: its hooks and this
command share the ID `unknown`, so the pause covers every OpenCode 1
session in the project.

**A tool started from another tool's shell** (Codex run from a Claude
Code command, Pi run from Codex, Antigravity run from OpenCode 2)
inherits that tool's variable, which can win and name the outer session.
If a variable of another tool is set in your shell, pass your own
session with `--session-id`: the value of `ANTIGRAVITY_CONVERSATION_ID`
in Antigravity, `CLAUDE_CODE_SESSION_ID` in Claude Code,
`CODEX_THREAD_ID` in Codex, `PI_SESSION_ID` in Pi, and in OpenCode 1
`ctx hook pause --session-id unknown`. OpenCode 2 needs no flag: its
variable comes first. Resume later with the same `--session-id`.
Never confirm a pause that names another session.

Then confirm to the user:

> Context hooks paused for this session. Nudges, reminders, and ceremony
> prompts are silenced. Security hooks still fire.
>
> Resume anytime with `/ctx-resume`.

## Important Notes

- **Session-scoped**: only affects the current session, not other
  terminals (OpenCode 1 excepted, see above)
- **Hooks still fire silently**: they check the pause flag and no-op
- **Graduated reminder**: a minimal `ctx:paused` indicator appears in hook
  output so the state is never invisible
- **Resume before wrap-up**: if the session evolves into real work, resume
  hooks before wrapping up to capture learnings and decisions
- **Initial context load is unaffected**: the ~8k token startup injection
  happens before any command runs: pause only affects subsequent hooks
