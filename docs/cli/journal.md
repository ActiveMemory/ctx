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

Browse and search AI session history from Claude Code, Codex, and other
tools.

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
| `--tool`         | `-t`  | Filter by tool (e.g., `claude-code`, `codex`)     |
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
| `--dry-run`          | Show what would be imported without writing files                       |

**Self-healing, no flags required.** Import's unit of memory is the *source
transcript*, not the output file. A sweep (`--all`) automatically:

- **imports new sessions** it has never seen;
- **completes grown sessions** — any whose transcript gained messages since the
  last import (for example, a session imported while it was still running) is
  re-rendered up to its current end. Claude Code transcripts are append-only,
  so "it grew" is detected from the file's size and mtime alone; a partial
  import is just an intermediate state the next sweep finishes;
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
| `copilot-cli` | `~/.copilot/sessions/*.jsonl` (or `$COPILOT_HOME/sessions/`)              |
| `markdown`    | `.context/sessions/*.md` (hand-written or tool-exported Markdown)         |

Codex rollouts are matched to the current project by the session's
working directory. Codex-injected user items (`<environment_context>`,
`<user_instructions>`, skill and permission preambles) are dropped, and
a rollout with no real user message is skipped. The Codex `SessionEnd`
hook runs `ctx journal import --all -y` with a 3-second cap (Codex's
limit); because the sweep is incremental, a timeout only defers the
import to the next sweep.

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
