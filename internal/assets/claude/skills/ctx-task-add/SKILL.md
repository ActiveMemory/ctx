---
name: ctx-task-add
description: "Add a task. Use when follow-up work is identified or when breaking down complex work into subtasks."
allowed-tools: Bash(ctx:*)
---

Add a task to TASKS.md.

## Before Recording

Three questions: if any answer is "no", don't record:

1. **"Is this actionable?"** → If it's a vague wish, clarify first
2. **"Would someone else know what to do?"** → If not, add more detail
3. **"Is this tracked elsewhere?"** → If yes, don't duplicate

Tasks should describe **what to do and why**, not just a topic.

## When to Use

- When follow-up work is identified during a session
- When breaking down a complex task into subtasks
- When the user mentions something that should be tracked

## When NOT to Use

- Vague ideas without clear scope (discuss first, then add)
- Work already completed (mark existing tasks done instead)
- One-line fixes you can do right now (just do it)

## Gathering Information

If the user provides only a topic, ask:

1. "What specifically needs to happen?" → Scope the work
2. "Why does this matter?" → Capture motivation
3. "Is this high, medium, or low priority?" → Set priority

## Execution

```bash
ctx task add "Task description" \
  --session-id SESSION --branch BRANCH --commit HASH \
  --section "Phase N" [--priority high|medium|low]
```

Provenance flags (`--session-id`, `--branch`, `--commit`) are **required**.
Get these values from the hook-relayed provenance line in your context
(e.g., `Session: abc12345 | Branch: main @ 68fbc00a`).

**Prefer this skill over raw `ctx task add`**: the conversational
approach lets you automatically pick up session ID, branch, and commit
from the provenance line already in your context window.

**Placement**: `--section` is **required**: ctx refuses a task without
one. Name the TASKS.md phase the task belongs to (e.g.,
`--section "Maintenance"`); check the existing phase headings first,
because a section that does not exist yet is created.

**Example: specific and actionable:**
```bash
ctx task add "Add --cooldown flag to ctx agent to suppress repeated output within a time window. Use tombstone file per session for isolation." \
  --session-id abc12345 --branch main --commit 68fbc00a \
  --section "Phase 2" --priority medium
```

**Example: with context for why:**
```bash
ctx task add "Investigate ctx init overwriting user-generated content in context files. Commit a9df9dd wiped 18 decisions from DECISIONS.md. Need guard to prevent reinit from destroying user data." \
  --session-id abc12345 --branch main --commit 68fbc00a \
  --section "Maintenance" --priority high
```

**Example: scoped subtask:**
```bash
ctx task add "Add topic-based navigation to blog when post count reaches 15+" \
  --session-id abc12345 --branch main --commit 68fbc00a \
  --section "Phase 3" --priority low
```

**JSON payload (when content would trip a `permissions.deny` rule):** pass
`--json-file <path>` instead of the positional content + flags. The
`title` (plus an optional `body`, space-joined) becomes the task text;
`priority`, `section`, and a `provenance` envelope map to the flags:

```bash
ctx task add --json-file /tmp/task.json   # {"title","body","priority","section","provenance"}
```

**Bad examples (too shallow):**
```bash
ctx task add "Fix bug"              # What bug? Where?
ctx task add "Improve performance"  # Of what? How?
ctx task add "Authentication"       # That's a topic, not a task
# Also bad: missing --section, --session-id, --branch, --commit
```

## Authority boundary (vs other skills)

This skill records actionable follow-up work. It does not
unilaterally promote material from adjacent skills:

- **Do not promote a casual "we should..." into a task.** If the
  user hasn't agreed it's worth tracking, ask before recording.
  Speculative TODOs clutter the file and degrade everyone's trust
  in it.
- **Do not duplicate.** If the user describes work already covered
  by an open task (even loosely), reference the existing task
  instead of adding a near-duplicate. Drift accumulates fast here.
- **Do not silently promote a decision or learning into a task.**
  "We should write this up" is a different ask from "track this
  work item"; route to the correct skill.

Light compression for clarity is allowed; new facts are not.

## Quality Checklist

Before recording, verify:
- [ ] Task starts with a verb (Add, Fix, Implement, Investigate, Update)
- [ ] Someone unfamiliar with the session could act on it
- [ ] Not a duplicate of an existing task in TASKS.md (check first)
- [ ] Priority set if the user indicated urgency

Confirm the task was added.
