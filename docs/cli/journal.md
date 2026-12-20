---
#   /    ctx:                         https://ctx.ist
# ,'`./    do you remember?
# `.,'\
#   \    Copyright 2026-present Context contributors.
#                 SPDX-License-Identifier: Apache-2.0

title: Journal
icon: lucide/history
---

![ctx](../images/ctx-banner.png)

### `ctx journal`

Browse and search AI session history from Claude Code, Codex, Antigravity,
FreeHand, and other tools.

```bash
ctx journal <subcommand>
```

#### `ctx journal source`

List all parsed sessions.

```bash
ctx journal source [flags]
```

**Flags**:

| Flag             | Short | Description                                       |
|------------------|-------|---------------------------------------------------|
| `--limit`        | `-M`  | Maximum sessions to display (default: 20)         |
| `--project`      | `-p`  | Filter by project name                            |
| `--tool`         | `-t`  | Filter by tool (e.g., `claude-code`, `codex`, `freehand`) |
| `--since`        |       | Show sessions on or after this date (YYYY-MM-DD)  |
| `--until`        |       | Show sessions on or before this date (YYYY-MM-DD) |
| `--all-projects` |       | Include sessions from all projects                |

Sessions are sorted by date (newest first) and display slug, project,
start time, duration, turn count, and token usage.

**Example**:

```bash
ctx journal source
ctx journal source --limit 5
ctx journal source --project ctx
ctx journal source --tool claude-code
ctx journal source --tool codex
ctx journal source --tool agy
ctx journal source --tool freehand
```

#### `ctx journal source --show`

Show details of a specific session.

```bash
ctx journal source --show [session-id] [flags]
```

**Flags**:

| Flag             | Description                                                 |
|------------------|-------------------------------------------------------------|
| `--latest`       | Show the most recent session                                |
| `--turns`        | Read a specific 1-based inclusive turn slice (`start:end`)  |
| `--grep`         | Search session turns for case-insensitive literal text      |
| `--max-chars`    | Maximum output characters for selective reading (default 6000; 0 = unlimited) |
| `--full`         | Show full message content                                   |
| `--all-projects` | Search across all projects                                  |

The session ID can be a full UUID, partial match, or session slug name.
An exact session ID always wins over prefix and slug matches.

When `--turns` is passed, output begins and ends with a continuation header:

```text
[session abc12345-6789-4def-8abc-0123456789ab turns 1:8 of 42 | 5873 chars] next: ctx journal source --show abc12345-6789-4def-8abc-0123456789ab --turns 9:23
```

If `--max-chars` (default `6000` in `--turns` mode, counted in characters) is
reached before `<end>`, rendering stops on a turn boundary and the `next:`
pointer starts at the first unrendered turn. A single turn longer than the
budget is shown as its beginning and end, with a marker in place of the middle
that gives the command for the whole turn (`--turns N --max-chars 0`). The
`next:` command and the `--grep` hint repeat `--all-projects` and a
non-default `--max-chars`. When `--grep` and `--turns` are combined, only
turns within the slice are searched.

With `--grep`, each match is one line: turn, role, time, the `--turns` window
around it, and a snippet of at most 200 characters that starts just before the
match. `--max-chars` (default `6000`) caps this list too. At least one match is
always shown, and a cut list ends with the number of matches left out and a
`next:` command that lists the rest: it names the session by its full ID (so a
newer session cannot take over an implicit `--latest`), repeats the query in
single quotes for a POSIX shell, and repeats `--all-projects` and a non-default
`--max-chars`.

An invalid `--turns` or a negative `--max-chars` is rejected before the session
is looked up, so no session metadata is printed.

**Example**:

```bash
ctx journal source --show abc123
ctx journal source --show gleaming-wobbling-sutherland
ctx journal source --latest
ctx journal source --show abc123 --grep handover
ctx journal source --show abc123 --turns 1:15
ctx journal source --show abc123 --turns 16:30 --max-chars 8000
ctx journal source --latest --full
```

#### `ctx journal import`

Import sessions to editable journal files in `.context/journal/`.

```bash
ctx journal import [session-id] [flags]
```

**Flags**:

| Flag                 | Description                                                             |
|----------------------|-------------------------------------------------------------------------|
| `--all`              | Import new sessions and complete any whose transcript has grown         |
| `--all-projects`     | Import from all projects                                                |
| `--regenerate`       | Edge case: force a full re-render of existing entries                   |
| `--keep-frontmatter` | Preserve enriched YAML frontmatter during regeneration (default: true)  |
| `--yes`, `-y`        | Skip confirmation prompt                                                |
| `--dry-run`          | Show what would be imported or renamed, without changing files          |

**Self-healing, no flags required.** Import's unit of memory is the *source
transcript*, not the output file. A sweep (`--all`) automatically:

- **imports new sessions** it has never seen;
- **completes grown sessions** — any whose transcript gained messages since the
  last import (for example, a session imported while it was still running) is
  re-rendered up to its current end. Claude Code transcripts are append-only,
  so "it grew" is detected from the file's size and mtime alone; a partial
  import is just an intermediate state the next sweep finishes;
- **drops part files an entry no longer needs**: when a session's transcript
  is replaced by a shorter one (for example, after an upgrade, a Codex entry
  once rendered from a sub-agent rollout), the re-render removes the `-pN.md`
  parts past the new part count, unless a part is locked or edited by hand;
  each removal prints `removed orphan: <file>`, and `--dry-run` counts them;
- **skips unchanged sessions**, byte-for-byte, writing nothing.

So you never have to remember to re-import or time it: importing a live session
mid-flight is safe and the next sweep heals it. That "no new flags" is the
feature — it is why import is wired into `/ctx-wrap-up` and a `SessionEnd` hook,
where it runs on the way out of every session (idempotent; one `stat` per
session when there is nothing to do).

**Your edits are never clobbered.** Journal entries are meant to be edited (add
notes, clean up the transcript). Before re-rendering a grown entry, import
checks whether the file's body is still exactly what ctx last wrote; if you
edited it, ctx leaves the file untouched and warns, pointing you at
`ctx journal lock` (permanent protection) or an explicit `--regenerate`
(deliberate discard). Locked entries are never rewritten under any flag.

**`--regenerate` is an edge-case tool**, not the routine path. Reach for it to
(a) mass-re-render after a change to the render format, or (b) one-time heal a
*pre-self-heal* entry that an old mid-session import truncated — its source will
never grow again, so the automatic path cannot heal it, and `--regenerate`
re-renders it from the full transcript. `--keep-frontmatter=false` additionally
discards enriched frontmatter during that re-render.

Single-session import (`ctx journal import <id>`) always re-renders the targeted
session without prompting, since you are explicitly targeting it.

**Session sources.** Import discovers transcripts from every registered
parser:

| Tool id       | Source                                                                    |
|---------------|---------------------------------------------------------------------------|
| `claude-code` | `~/.claude/projects/<project>/*.jsonl`                                    |
| `codex`       | `$CODEX_HOME/sessions/YYYY/MM/DD/rollout-*.jsonl` (default `~/.codex/sessions`) |
| `copilot`     | VS Code Copilot Chat `workspaceStorage/<hash>/chatSessions/*.jsonl` (Code and Code Insiders) |
| `copilot-cli` | `$COPILOT_HOME/{sessions,history}/*.jsonl` (default `~/.copilot`), plus `%LOCALAPPDATA%\GitHub Copilot CLI\{sessions,history}\` on Windows |
| `agy`         | `~/.gemini/antigravity-cli/brain/<id>/.system_generated/logs/transcript.jsonl` (or `$AGY_HOME/antigravity-cli/brain/`) |
| `freehand`    | `$FREEHAND_HOME/sessions/<id>/log/journal.jsonl` (default `~/.freehand/sessions/`) |
| `markdown`    | `.context/sessions/*.md` (hand-written or tool-exported Markdown)         |

Codex rollouts are matched to the current project by the session's
working directory. Codex-injected user items (`<environment_context>`,
`<user_instructions>`, skill and permission preambles) are dropped, and
a rollout with no real user message is skipped. A sub-agent rollout
(a spawned or review thread, for example) is skipped too, as Claude
Code's `subagents/` transcripts are; a forked rollout is imported
under its own session ID, even though it starts with a copy of the
parent's history. An entry is named `<date>-<slug>-<ID[:8]>.md`;
Codex IDs are time-ordered, so parallel runs with the same first
prompt (`codex exec` jobs started together, for example) share that
name; one of them keeps it, and each of the others is named with its
full session ID instead, and keeps that name even after the short one
is free again. The Codex `SessionEnd`
hook calls `ctx system session-event --type end --caller codex`, which
starts a detached `ctx journal import --all --yes` and exits immediately
so the import never hits Codex's 3-second cap.

Only the canonical `transcript.jsonl` of each conversation is read;
`transcript_full.jsonl` and the `logs/chunks/` copies duplicate it, and
the rest of the `brain/` tree (plans and other Markdown artifacts) is
never imported.
Antigravity transcripts are matched to the project working directory via
`~/.gemini/antigravity-cli/history.jsonl` (its `conversationId` and
`workspace` keys). Only conversations started from a typed prompt have a
record there. Subagent conversations (those another conversation lists
in its `.system_generated/subagents/`) are never imported, as with
Claude Code subagents. `agy --print`/ACP runs and older conversations no
longer in the file are imported only with `--all-projects`, without a
project. User prose is read only from `USER_EXPLICIT` steps,
with the `<USER_REQUEST>` block extracted; system notifications and
hook-injected steps are dropped, and `PLANNER_RESPONSE` text, reasoning,
and tool calls are parsed. Antigravity has no session-end hook: its
`Stop` hook, which runs at the end of every turn, starts a detached
`ctx journal import --all --yes` in the workspace, so the turn does not
wait for it; because the sweep is incremental, each run only picks up
new or grown transcripts.

One import runs at a time: an import holds `.context/journal/.import.lock`
from loading the import state to saving it. An import that finds the
lock held prints a note and exits without writing; the next import picks
up what it skipped. A lock older than 10 minutes, left behind by a
killed import, is taken over.

**Entry filenames.** Each entry is named `YYYY-MM-DD-<slug>-<short-id>.md`.
The slug comes from the enriched `title`, else from the first prompt (both in
kebab-case), else from the tool's own session name (a Claude Code slug, a
Copilot chat's custom title, a Markdown session's file name), else from the
short session ID. The tool's session name and the short ID are kept as is,
except that `/`, `\`, `:`, `*`, `?`, `"`, `<`, `>`, `|`, and control
characters become `-`, and a fallback session name longer than
`title_slug_max_len` (default 50) runes is truncated (preferring a hyphen
boundary): a filename holds no path separator, no character Windows
rejects, and cannot grow unbounded. When an existing entry's name
changes, import renames the file and keeps its content: the renamed
entry is skipped, completed, or left alone as locked, exactly as under
its old name (if renaming a part fails, that part keeps its state under
the old filename and its navigation links are not rewritten). The one
change is in an entry split into parts: every occurrence of the old file
name in each moved part (the links between the parts) becomes the new
name, in locked entries too.
`--dry-run` counts the planned renames in its summary and renames nothing.

A session whose filename another session holds is named with its full
session ID instead. Two sessions can still map to the same filename, because
names that differ only in replaced characters give the same file, with the
short ID or the full one. An entry is not renamed onto a filename that
another entry holds: it keeps its old name. A session with no entry yet is
skipped as `exists` when another session holds its filename: the entry there
names another `session_id`, or a session planned earlier in the same import
takes the name.

FreeHand sessions are matched to the current repository using `project` in
`session.json` (falling back to `cwd`, so worktree sessions stay linked
after cleanup). Short IDs for FreeHand journal filenames use the unique
hex suffix after the last `-` (preventing same-day collisions across
timestamp-prefixed session IDs); `ctx journal source --show` and
`ctx journal import` list ambiguous matches by full session ID and accept
the short ID as a query. The parser applies `rewind` rollbacks,
strips the leading `<context>...</context>` prefix on every user message
(matching FreeHand's export timeline after rewinds and resumes), reads
headless `freehand -p` task prompts from `<session>/task.md` when
`journal.jsonl` carries no opening `user` event, attaches command output
from `log/outputs/tNNN_cK.txt` (resolving symlinked or moved
`$FREEHAND_HOME` output paths safely by basename inside
`<session>/log/outputs/`, and degrading cleanly if manual `freehand gc`
pruned outputs from sessions idle for 30+ days), preserves
`transcript_edit` notes, flags non-zero or timed-out `bash` calls,
`transcript_revert` failures, and `turn_end` error events (recorded as API
errors), and skips `$FREEHAND_HOME/trash/`. With
`ctx setup freehand --write`, the global `post_turn` hook invokes
`ctx system freehand-post-turn`, which resolves worktree sessions to the main
repository via `session.json` and imports only that session in the
background after every completed interactive turn. Headless `freehand -p`
runs and interrupted or failed last turns fire no hook; they are captured
by the session's next completed turn or the next `ctx journal import`.

The `journal/` directory should be gitignored (like `sessions/`) since it
contains raw conversation data.

**Example**:

```bash
ctx journal import abc123                 # Import (or re-render) one session
ctx journal import --all                  # Import new + complete grown sessions
ctx journal import --all --dry-run        # Preview what would be imported
ctx journal import --all --regenerate     # Edge case: force full re-render (prompts)
ctx journal import --all --regenerate -y  # Force full re-render without prompting
ctx journal import --all --regenerate --keep-frontmatter=false -y  # Discard frontmatter
```

#### `ctx journal lock`

Protect journal entries from being overwritten by `import --regenerate` or
modified by enrichment skills (`/ctx-journal-enrich`, `/ctx-journal-enrich-all`).

```bash
ctx journal lock <pattern> [flags]
```

**Flags**:

| Flag    | Description              |
|---------|--------------------------|
| `--all` | Lock all journal entries |

The pattern matches filenames by slug, date, or short ID. Locking a
multi-part entry locks all parts. The lock is recorded in
`.context/journal/.state.json` and a `locked: true` line is added to the
file's YAML frontmatter for visibility.

**Example**:

```bash
ctx journal lock abc12345
ctx journal lock 2026-01-21-session-abc12345.md
ctx journal lock --all
```

#### `ctx journal unlock`

Remove lock protection from journal entries.

```bash
ctx journal unlock <pattern> [flags]
```

**Flags**:

| Flag    | Description                |
|---------|----------------------------|
| `--all` | Unlock all journal entries |

**Example**:

```bash
ctx journal unlock abc12345
ctx journal unlock --all
```

#### `ctx journal sync`

Sync lock state from journal frontmatter to `.state.json`.

```bash
ctx journal sync
```

Scans all journal markdowns and updates `.state.json` to match each file's
frontmatter. Files with `locked: true` in frontmatter are marked locked in
state; files without a `locked:` line have their lock cleared.

This is the inverse of `ctx journal lock`: instead of state driving
frontmatter, frontmatter drives state. Useful after batch enrichment where
you add `locked: true` to frontmatter manually.

**Example**:

```bash
# After enriching entries and adding locked: true to frontmatter
ctx journal sync
```

---

### `ctx journal`

Analyze and synthesize imported session files.

```bash
ctx journal <subcommand>
```

#### `ctx journal site`

Generate a static site from journal entries in `.context/journal/`.

```bash
ctx journal site [flags]
```

**Flags**:

| Flag       | Short | Description                                       |
|------------|-------|---------------------------------------------------|
| `--output` | `-o`  | Output directory (default: .context/journal-site) |
| `--build`  |       | Run zensical build after generating               |
| `--serve`  |       | Run zensical serve after generating               |

Creates a `zensical`-compatible site structure with an index page listing
all sessions by date, and individual pages for each journal entry.

Requires `zensical` to be installed for `--build` or `--serve`:

```bash
pipx install zensical
```

**Example**:

```bash
ctx journal site                    # Generate in .context/journal-site/
ctx journal site --output ~/public  # Custom output directory
ctx journal site --build            # Generate and build HTML
ctx journal site --serve            # Generate and serve locally
```

#### `ctx journal obsidian`

Generate an Obsidian vault from journal entries in `.context/journal/`.

```bash
ctx journal obsidian [flags]
```

**Flags**:

| Flag       | Short | Description                                             |
|------------|-------|---------------------------------------------------------|
| `--output` | `-o`  | Output directory (default: .context/journal-obsidian)   |

Creates an Obsidian-compatible vault with:

- **Wikilinks** (`[[target|display]]`) for all internal navigation
- **MOC pages** (Map of Content) for topics, key files, and session types
- **Related sessions footer** linking entries that share topics
- **Transformed frontmatter** (`topics` → `tags` for Obsidian integration)
- **Minimal `.obsidian/`** config enforcing wikilink mode

No external dependencies are required:
Open the output directory as an Obsidian  vault directly.

**Example**:

```bash
ctx journal obsidian                        # Generate in .context/journal-obsidian/
ctx journal obsidian --output ~/vaults/ctx  # Custom output directory
```

#### `ctx journal schema check`

Validate JSONL session files against the embedded schema and report drift.

```bash
ctx journal schema check [flags]
```

**Flags**:

| Flag              | Short | Description                                  |
|-------------------|-------|----------------------------------------------|
| `--dir`           |       | Directory to scan for JSONL files             |
| `--all-projects`  |       | Scan all Claude Code project directories      |
| `--quiet`         | `-q`  | Exit code only (0 = clean, 1 = drift)         |

Scans JSONL files for unknown fields, missing required fields, unknown record
types, and unknown content block types. When drift is found, writes a Markdown
report to `.context/reports/schema-drift.md`. When drift resolves, the report
is automatically deleted.

Designed for interactive use, CI pipelines, and nightly cron jobs.

**Example**:

```bash
ctx journal schema check                    # Current project
ctx journal schema check --all-projects     # All projects
ctx journal schema check --quiet            # Exit code only
ctx journal schema check --dir /path/to     # Custom directory
```

#### `ctx journal schema dump`

Print the embedded JSONL schema definition.

```bash
ctx journal schema dump
```

Shows all known record types with their required and optional fields, and all
recognized content block types with their parse status. Useful for inspecting
what the schema validator expects.

**Example**:

```bash
ctx journal schema dump
```

---

### `ctx serve`

Serve any zensical directory locally. This is a **serve-only** command: It
does not generate or regenerate site content.

```bash
ctx serve [directory]
```

If no directory is specified, defaults to the journal site (`.context/journal-site`).

Requires `zensical` to be installed:

```bash
pipx install zensical
```

!!! tip "`ctx serve` vs. `ctx journal site --serve`"
    `ctx journal site --serve` **generates** the journal site *then* serves
    it: an all-in-one command. `ctx serve` only **serves** an existing
    directory, and works with any zensical site (journal, docs, etc.).

**Example**:

```bash
ctx serve                        # Serve journal site (no regeneration)
ctx serve .context/journal-site  # Same, explicit path
ctx serve ./site                 # Serve the docs site
```

## Over MCP

An MCP client reaches these commands through the [MCP server](mcp.md):
[`ctx_journal_source`](mcp.md#ctx_journal_source),
[`ctx_journal_get`](mcp.md#ctx_journal_get),
[`ctx_journal_search`](mcp.md#ctx_journal_search),
[`ctx_journal_import`](mcp.md#ctx_journal_import),
[`ctx_journal_lock`](mcp.md#ctx_journal_lock),
[`ctx_journal_unlock`](mcp.md#ctx_journal_unlock).

`ctx_journal_get` and `ctx_journal_search` are `ctx journal source
--show`, with `--turns` and `--grep`. `ctx_journal_import` with `all`
runs in the background and returns at once.
