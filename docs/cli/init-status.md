---
#   /    ctx:                         https://ctx.ist
# ,'`./    do you remember?
# `.,'\
#   \    Copyright 2026-present Context contributors.
#                 SPDX-License-Identifier: Apache-2.0

title: Init and Status
icon: lucide/rocket
---

![ctx](../images/ctx-banner.png)

### `ctx init`

Initialize a new `.context/` directory with template files.

```bash
ctx init [flags]
```

!!! warning "Git Is Required"
    `ctx init` (and every non-administrative `ctx` subcommand)
    refuses to operate without a `.git/` working tree at the
    project root. `ctx` already needed git to work properly;
    that requirement is now enforced rather than assumed.

    Handovers and closeouts stamp the current commit into
    their frontmatter, and the editorial pipeline pins
    in-repo evidence to a short SHA (*none of which works
    without a repo*). 

    Run `git init` first if the project does
    not already have one. 

    There is no `--allow-no-git` escape hatch. 

**Flags**:

| Flag                 | Short | Description                                                                                                                                                  |
|----------------------|-------|--------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `--reset`            |       | Reset an existing context to fresh templates (interactive only; first backs up every context file and entry template it overwrites to `.context/.backup-init-<ISO>/`) |
| `--minimal`          | `-m`  | Only create essential files (`TASKS.md`, `DECISIONS.md`, `CONSTITUTION.md`)                                                                                  |
| `--merge`            |       | Merge `ctx` content into existing `AGENTS.md` and `CLAUDE.md` without prompting; on an initialized project, refresh their `ctx` blocks and keep every knowledge file |
| `--no-plugin-enable` |       | Skip auto-enabling the `ctx` plugin in global Claude Code settings                                                                                           |
| `--no-steering-init` |       | Skip scaffolding foundation steering files in `.context/steering/`                                                                                           |
| `--caller`           |       | Identify the calling tool (e.g. `vscode`) to tailor output; `ctx init` then never prompts (`--reset` is refused, and an `AGENTS.md` or `CLAUDE.md` without `ctx` content is skipped unless `--merge` is given) |

**Creates**:

- `.context/` directory with all template files
- `.context/kb/` (with `index.md` and `topics/`) and
  `.context/ingest/` (with `KB-RULES.md`, mode prompts,
  `OPERATOR.md`, `PROMPT.md`, `closeouts/`, `schemas/`) and
  `.context/handovers/`: the editorial-pipeline scaffolding
  ([Phase KB](../recipes/build-a-knowledge-base.md)). Embedded
  templates are copied; existing files are preserved.
- `.claude/settings.local.json` with pre-approved `ctx` permissions
- `AGENTS.md` with the agent bootstrap instructions (or merges them into an
  existing one): the open standard read by Claude Code, Codex, Copilot,
  Cursor and others
- `CLAUDE.md` as a bridge whose `ctx` block is an `@AGENTS.md` import, so
  Claude Code loads the same text (or merges the bridge into an existing
  one); the bridge is written only once `AGENTS.md` holds the current `ctx`
  block

Claude Code hooks and skills are provided by the **`ctx` plugin**
(see [Integrations](../operations/integrations.md#claude-code-full-integration)).

**Example**:

```bash
# Standard init
ctx init

# Minimal setup (just core files)
ctx init --minimal

# Reset a populated context (interactive; backs up first)
ctx init --reset

# Merge into existing files, or upgrade an initialized project
ctx init --merge
```

After `ctx init` succeeds, `.context/` and the canonical files
are created in `$PWD`. Run subsequent `ctx` commands from the
same directory (the project root); `ctx` always reads
`$PWD/.context/`.

On a project whose `.context/` is already populated, plain `ctx init`
refuses and writes nothing. Run `ctx init --merge` to upgrade it in place
(see [Upgrade](../operations/upgrading.md)).

---

### `ctx status`

Show the current context summary.

```bash
ctx status [flags]
```

**Flags**:

| Flag        | Short | Description                   |
|-------------|-------|-------------------------------|
| `--json`    |       | Output as JSON                |
| `--verbose` | `-v`  | Include file contents summary |

**Output**:

- Context directory path
- Total files and token estimate
- Status of each file (*loaded, empty, missing*)
- Recent activity (*modification times*)
- Drift warnings if any

**Example**:

```bash
ctx status
ctx status --json
ctx status --verbose
```

---

### `ctx agent`

Print an AI-ready context packet optimized for LLM consumption.

```bash
ctx agent [flags]
```

**Flags**:

| Flag         | Default | Description                                                          |
|--------------|---------|----------------------------------------------------------------------|
| `--budget`   | 8000    | Token budget: controls content selection and prioritization          |
| `--format`   | md      | Output format: `md` or `json`                                        |
| `--cooldown` | 10m     | Suppress repeated output within this duration (requires `--session`) |
| `--session`  | (none)  | Session ID for cooldown isolation (e.g., `$PPID`)                    |
| `--include-hub` | false | Include hub entries from `.context/hub/`             |
| `--include-handover` | false | Include the newest handover (default from `.ctxrc` `agent_include_handover`) |

**How budget works**:

The budget controls how much context is included. Entries are selected
in priority tiers:

1. **Constitution**: every checkbox rule, in full (*inviolable rules*; no budget cap)

    With `--include-handover` or `agent_include_handover: true`, the
    packet also carries the newest handover from `.context/handovers/`
    (newest by file name), up to 15% of the budget, headed by its
    source line: the file, when it was generated, and on which branch
    and commit. It is fitted section by section: Next session and Dead
    ends are kept first, and a long section is cut instead of pushing
    out the sections after it. It is skipped with a warning when it
    was written on another branch, cannot be read, or does not fit in
    the remaining token budget; an older handover never takes its
    place.

2. **Tasks**: all active tasks, up to 40% of budget
3. **Conventions**: all conventions, up to 20% of budget
4. **Decisions**: scored by recency and relevance to active tasks
5. **Learnings**: scored by recency and relevance to active tasks
6. **[Steering](steering.md)**: applicable steering file bodies,
   scored by their `inclusion` mode and description match
   against the active prompt
7. **Skill**: named skill content (from `--skill`)
8. **Hub**: entries from `.context/hub/` (with `--include-hub`,
   see [`ctx connection`](connection.md))

Decisions and learnings are ranked by a combined score (how recent + how
relevant to your current tasks). High-scoring entries are included with
their full body. Entries that don't fit get title-only summaries in an
"Also Noted" section. Superseded entries are excluded.

**Output Sections**:

| Section          | Source            | Selection                                                       |
|------------------|-------------------|-----------------------------------------------------------------|
| Read These Files | all `.context/`   | Non-empty files in priority order                               |
| Constitution     | `CONSTITUTION.md` | Every checkbox rule, wrapped lines included (*uncapped, never truncated*) |
| Current Tasks    | `TASKS.md`        | All unchecked tasks (*budget-capped*)                           |
| Key Conventions  | `CONVENTIONS.md`  | All items (*budget-capped*)                                     |
| Recent Decisions | `DECISIONS.md`    | Full body, scored by relevance                                  |
| Key Learnings    | `LEARNINGS.md`    | Full body, scored by relevance                                  |
| Also Noted       | overflow          | Title-only summaries                                            |

The Constitution section copies only checkbox items (`- [ ]` and
`- [x]`). It has no budget cap and is always included in full, so a
large `CONSTITUTION.md` can exceed a tight `--budget` and leave no room
for lower tiers. Prose in `CONSTITUTION.md` outside them is not copied into
the packet; agents reach it through "Read These Files", which lists
`CONSTITUTION.md` first. A wrapped rule keeps its continuation
lines, indented or not. A blank line ends the rule, and so does a
line that is not indented deeper than the rule's dash and starts a
new block: a heading, a block quote, a list item (`-`, `*`, `+` or
`1.`), a code fence, a thematic break, an HTML tag or an HTML
comment. Rules inside an HTML comment (`<!-- ... -->`) are skipped.
The scan works line by line and does not track code fences: a
checkbox line inside a fenced block is read as a rule.

**Example**:

```bash
# Default (8000 tokens, markdown)
ctx agent

# Smaller packet for tight context windows
ctx agent --budget 4000

# JSON format for programmatic use
ctx agent --format json

# Pipe to file
ctx agent --budget 4000 > context.md

# With cooldown (hooks/automation: requires --session)
ctx agent --session $PPID

# With the newest handover (the eocc and sac loops run this)
ctx agent --budget 4000 --include-handover
```

**Use case**: Copy-paste into AI chat, pipe to system prompt, or use in hooks.

---

### `ctx load`

Load and display assembled context as AI would see it.

```bash
ctx load [flags]
```

**Flags**:

| Flag                | Description                               |
|---------------------|-------------------------------------------|
| `--budget <tokens>` | Token budget for assembly (default: 8000) |
| `--raw`             | Output raw file contents without assembly |

**Example**:

```bash
ctx load
ctx load --budget 16000
ctx load --raw
```

## Over MCP

An MCP client reaches these commands through the [MCP server](mcp.md):
[`ctx_status`](mcp.md#ctx_status), [`ctx_agent`](mcp.md#ctx_agent),
[`ctx_load`](mcp.md#ctx_load).

`ctx_agent` always returns the packet: the hook cooldown does not apply
to a tool call.
