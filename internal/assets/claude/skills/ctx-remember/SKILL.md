---
name: ctx-remember
description: "Recall project context and present structured readback. Use when the user asks 'do you remember?', at session start, or when context seems lost."
allowed-tools: Bash(ctx:*), Bash(git branch --show-current), Read
---

Recall project context and present a structured readback as if
remembering, not searching.

## Before Recalling

Check that the context directory exists. If it does not, tell the
user: "No context directory found. Run `ctx init` to set up context
tracking, then there will be something to remember."

## When to Use

- The user asks "do you remember?", "what were we working on?",
  or any memory-related question
- At the start of a session when context is not yet loaded
- When context seems lost or stale mid-session
- When the user asks about previous work, decisions, or learnings

## When NOT to Use

- Context was already loaded this session via `/ctx-agent`: don't
  re-fetch what you already have
- Mid-session when you are actively working on a task and context
  is fresh: don't interrupt flow
- When the user is asking about a *specific* past session by name
  or ID: use `/ctx-history` instead, which has list/show/export
  subcommands

## Process

Do all of this **silently**: narrating the steps makes the readback
feel like a file search rather than genuine recall:

1. **Load context packet** with the newest handover:
   ```bash
   ctx agent --include-handover
   ```
   If ctx rejects the flag with
   `unknown flag: --include-handover` (a ctx binary older
   than the flag), run `ctx agent` instead; step 4 says
   how to read the handover then.
2. **Read the files** listed in the packet's "Read These Files"
   section (TASKS.md, DECISIONS.md, LEARNINGS.md, etc.)
3. **List recent sessions**:
   ```bash
   ctx journal source --limit 3
   ```
   When deeper inspection of a recent session is needed,
   use selective reading (`ctx journal source --show <id>
   --grep "<text>"` or `--turns 1:15`) instead of
   `--full`.
4. **Read the handover the packet names, in full.** The
   packet's `## Latest Handover` section opens with
   `Source: <file> (generated …, branch …, commit …)`.
   Read that whole file, not the packet's copy (it is
   size-capped and may be cut short), as the authoritative
   recall surface: `## Summary`, `## Established facts`,
   `## Applied changes and verification`, `## Dead ends`,
   `## Next session`, and any optional sections. Sections
   the writer left empty are omitted, and older handovers
   lack the middle three; a missing section is not an
   error. Never retry an approach listed under
   `## Dead ends` without new evidence. The handover is the
   previous session's note to this one. When the packet has
   no `## Latest Handover` section, do not pick a file from
   `.context/handovers/` yourself: `ctx agent` leaves the
   newest handover out when another branch wrote it or it
   cannot be read, and says so on stderr. Put that reason
   in one line under **Last session** and go on. Without
   such a warning there is no handover; skip the step.
   Only when step 1 fell back to plain `ctx agent`, read
   the newest `<TS>-<slug>.md` under `.context/handovers/`
   (the lexicographically last name) yourself, and only
   when its `branch:` frontmatter matches
   `git branch --show-current`; say under **Last session**
   that this ctx predates the branch gate.
5. **Read unfolded closeouts, if any.** When
   `.context/ingest/closeouts/` exists, read the
   `## What Changed` section of every `*-closeout.md` in
   it. Every closeout still there is unfolded; the fold
   archives what it consumes, including closeouts written
   before a `--no-fold` checkpoint. This step is read-only:
   `/ctx-remember` does not run any editorial pass. If the
   directory does not exist or holds no closeouts, skip the
   step.
6. **Check knowledge health (read-only).** Run:

   ```bash
   ctx system check-knowledge --report
   ```

   It prints nothing when every canonical root is within limits.
   When it prints findings, surface them in the readback's
   **Knowledge health** line: a *foldable* root suggests
   `/ctx-digest` (fold the staging zone into themes); a *heavy*
   page suggests splitting the theme or extracting it to tooling.
   Suggest only — never run `/ctx-digest` or edit a file here.
   If it prints nothing, omit the line.

7. **Present the structured readback** (see format below)

## Readback Format

Present your findings as a structured readback with these sections:

**Last session**: Topic, date, and what was accomplished. Cite the
most recent session from the session list.

**Active work**: Pending and in-progress tasks from TASKS.md. Use
a brief list: one line per task with its status.

**Recent context**: 1-2 recent decisions or learnings that are
relevant. Pick the most recent or most impactful.

**Next step**: Suggest what to work on next based on the active
tasks, or ask the user for direction if priorities are unclear.

**Knowledge health** (only when `ctx system check-knowledge
--report` printed findings): name the foldable roots and/or heavy
pages it reported and the suggested remedy (`/ctx-digest`, or
split/extract). Suggestion only; omit the line entirely when the
report was empty.

## Readback Rules

- Open directly with the readback: instead of "I don't have memory",
  present what you found
- Skip preamble like "Let me check": go straight to the structured
  readback
- Present findings as recall, not discovery: you are *remembering*,
  not *searching*
- Be honest about the mechanism only if the user explicitly asks
  *how* you remember (e.g., "It's stored in context files managed
  by ctx")

## Examples

### Good Readback

> **Last session** (2026-02-07): We implemented the cooldown
> mechanism for `ctx agent` to prevent redundant context loads.
>
> **Active work**:
> - [ ] Add `--format json` flag to `ctx status` (pending)
> - [x] Implement session cooldown (done)
> - [ ] Write integration tests for journal import (in progress)
>
> **Recent context**:
> - Decided to use file-based cooldown tokens instead of
>   environment variables (simpler, works across shells)
> - Learned that Claude Code hooks run in a subprocess, so env
>   vars set in hooks don't persist to the main session
>
> **Next step**: The integration tests for journal import are
> partially done. Want to continue those, or shift to the JSON
> status flag?

### Bad Readback (Anti-patterns)

> "I don't have persistent memory, but let me check if there
> are any context files..."

> "Let me look at the context files to see what's there.
> I found TASKS.md, let me read it..."

> "I found some session files. Here's what they contain..."

## Companion Tool Check

After presenting the readback, check companion tool availability.
Skip this section entirely if `companion_check: false` is set in
`.ctxrc`: check by running `ctx config status` and looking for
the field value.

**Companion tools** enhance ctx skills with web search and code
intelligence. They are optional but recommended. ctx names canonical
implementations below; if your MCP toolchain provides equivalent
capabilities through different servers (e.g. Firecrawl / Exa /
Tavily for web search; sourcegraph-cody for code graph), use
whatever you have connected.

| Capability                | Canonical example | Smoke test for the canonical example                                 |
|---------------------------|-------------------|----------------------------------------------------------------------|
| Web search with citations | Gemini Search     | Call `mcp__gemini-search__search_with_grounding` with a simple query |
| Code knowledge graph      | GitNexus          | Call `mcp__gitnexus__list_repos`                                     |

**Check procedure:**

1. Attempt each smoke test silently
2. For tools that respond: note as available (no output needed)
3. For tools that fail or are not connected: silently fall back
   to built-in capabilities. Emit no output. ctx does not vouch
   for companion-tool install paths (see DECISIONS.md,
   2026-05-23 "MCP gateway not worth the coupling cost").
4. For GitNexus specifically: if it responds but the current repo
   is not indexed or the index is stale, suggest:
   > "GitNexus index is stale: reindex with the repo's own entry
   > point — a `make gitnexus-index` target, an indexing script, or
   > the steps in its `GITNEXUS.md` — if it has one; otherwise run
   > `gitnexus analyze`. (On hosts where the npm binary can't build,
   > the repo-local Docker path is the reliable runner.)"

Present companion status as a one-line note after the readback
only when there's something actionable (stale index). Absent
tools produce no output; the agent uses its built-in capabilities
transparently.

## Quality Checklist

Before presenting the readback, verify:
- [ ] Context packet was loaded (not skipped)
- [ ] Files from the read order were actually read
- [ ] The handover the packet named was read in full, or the
      reason `ctx agent` left it out was noted
- [ ] Structured readback has all four sections
- [ ] No narration of the discovery process leaked into output
- [ ] Readback feels like recall, not a file system tour
- [ ] Companion tool check ran (unless suppressed via .ctxrc)
