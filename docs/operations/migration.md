---
#   /    ctx:                         https://ctx.ist
# ,'`./    do you remember?
# `.,'\
#   \    Copyright 2026-present Context contributors.
#                 SPDX-License-Identifier: Apache-2.0

title: Integration
icon: lucide/package-plus
---

![ctx](../images/ctx-banner.png)

## Adopting `ctx` in Existing Projects

!!! tip "Claude Code User?"
    You probably want the plugin instead of this page.

    Install `ctx` from the marketplace:<br />
    (*`/plugin` → search "`ctx`" → Install*)<br />
    and you're done: hooks, skills, and updates are handled for you.

    See [Getting Started](../home/getting-started.md) for the full walkthrough.

This guide covers adopting `ctx` in existing projects regardless of
which tools your team uses.

## Quick Paths

| You have...                          | Command                                           | What happens                                         |
|--------------------------------------|---------------------------------------------------|------------------------------------------------------|
| Nothing (*greenfield*)               | `ctx init`                                        | Creates `.context/`, `AGENTS.md`, `CLAUDE.md`, permissions |
| Existing `AGENTS.md` or `CLAUDE.md`  | `ctx init --merge`                                | Backs up the file, inserts the `ctx` block after its H1 |
| Existing file + `ctx` markers        | `ctx init --merge`                                | Refreshes an outdated `ctx` block after a backup; keeps `.context/` and your content |
| `.cursorrules` / `.aider.conf.yml`   | `ctx init`                                        | `ctx` ignores those files: they coexist cleanly      |
| Team repo, first adopter             | `ctx init --merge && git add .context/ AGENTS.md CLAUDE.md` | Initialize and commit for the team         |

---

## Existing `AGENTS.md` or `CLAUDE.md`

This is the most common scenario:

You have an `AGENTS.md` or `CLAUDE.md` with project-specific instructions and
don't want to lose them.

`ctx` writes its instructions to `AGENTS.md`, the file Claude Code, Codex,
Copilot, Cursor and other agents read, between `<!-- ctx:agents -->` and
`<!-- ctx:agents:end -->`. `CLAUDE.md` gets a much smaller block between
`<!-- ctx:context -->` and `<!-- ctx:end -->`: an `@AGENTS.md` import that
makes Claude Code load the same text (by default, a `CLAUDE.md` without it
makes Claude Code skip `AGENTS.md`). Both files are handled the same way
below.

!!! tip "You Own Both Files"
    **After initialization, `AGENTS.md` and `CLAUDE.md` are yours: edit them
    freely**.

    Add project instructions, remove sections you don't need, reorganize as 
    you see fit.

    The only parts `ctx` manages are the blocks between the markers
    (`<!-- ctx:agents -->` ... `<!-- ctx:agents:end -->` in `AGENTS.md`,
    `<!-- ctx:context -->` ... `<!-- ctx:end -->` in `CLAUDE.md`); everything
    outside those markers is yours to change at any time.

    If you remove the markers, nothing breaks: `ctx` simply treats the file
    as having no `ctx` content, and the next `ctx init --merge` inserts the
    block again (a `CLAUDE.md` that still imports `AGENTS.md` is left
    alone).


### What `ctx init` Does

When `ctx init` detects an existing `AGENTS.md` or `CLAUDE.md`, it checks the
file for its `ctx` markers:

| State                      | Default behavior                 | With `--merge`                                 | With `--reset`                                 |
|----------------------------|----------------------------------|------------------------------------------------|------------------------------------------------|
| No file                    | Creates from template            | Creates from template                          | Creates from template                          |
| Exists, no `ctx` markers   | **Prompts** to merge             | Auto-merges (*no prompt*)                      | **Prompts** to merge                           |
| Exists, has `ctx` markers  | Skips (*notice if outdated*)     | Refreshes an outdated block (*after a backup*) | Refreshes an outdated block (*after a backup*) |

Only `--merge` merges without asking. With `--caller` (an editor that
cannot answer a prompt) `ctx init` asks nothing: it leaves such a file
alone and names `ctx init --merge`. `CLAUDE.md` gets the `@AGENTS.md`
import only once `AGENTS.md` holds the current `ctx` block. A `CLAUDE.md`
that already imports `AGENTS.md` is left alone, unless it also holds an old
`ctx` block: `--merge` then turns that block into the bridge, and you can
delete your own `@AGENTS.md` line outside the markers. An `@AGENTS.md`
inside a code block, a code span or an HTML comment is not an import
(Claude Code strips block-level HTML comments), so such a file gets the
bridge. Older releases inserted the whole template, its
`# Project Context` title included, so a file with its own H1 could end
up with a second one right above the block; refreshing the block drops
that title. Once `.context/` is
populated, plain `ctx init` refuses, `ctx init --merge` upgrades in place,
and `--reset` also rewrites every `.context/` file after backing it up; see
[Upgrading](upgrading.md).

### The `--merge` Flag

`--merge` auto-merges without prompting. The merge process:

1. **Backs up** the existing file to
   `.context/.backup-init-<UTC-ISO>/<file>.bak` (gitignored by `ctx init`);
2. **Finds the H1 heading** (e.g., `# My Project`) in your file;
3. **Inserts** the `ctx` block immediately after it;
4. **Preserves** everything else untouched.

Your content before and after the `ctx` block remains exactly as it was.

### Before / After Example

**Before**: your existing `AGENTS.md`:

```markdown
# My Project

## Build Commands

-`npm run build`: production build
- `npm test`: run tests

## Code Style

- Use TypeScript strict mode
- Prefer named exports
```

**After** `ctx init --merge`:

```markdown
# My Project

<!-- ctx:agents -->
<!-- DO NOT REMOVE: This marker indicates ctx-managed content -->

## IMPORTANT: You Have Persistent Memory

This project uses Context (`ctx`) for context persistence across sessions.
...

<!-- ctx:agents:end -->

## Build Commands

- `npm run build`: production build
- `npm test`: run tests

## Code Style

- Use TypeScript strict mode
- Prefer named exports
```

Your build commands and code style sections are untouched. The `ctx` block sits
between markers and can be updated independently.

Your `CLAUDE.md`, if you have one, receives only the bridge:

```markdown
# My Project

<!-- ctx:context -->
<!-- DO NOT REMOVE: This marker indicates ctx-managed content -->
<!-- ctx keeps the agent instructions in AGENTS.md, the open standard
     read by Claude Code, Codex, Copilot, Cursor and others; the line
     below imports them into Claude Code. -->
@AGENTS.md
<!-- ctx:end -->

## Build Commands
...
```

### Refreshing the `ctx` Block After an Upgrade

If your `AGENTS.md` or `CLAUDE.md` already has `ctx` markers (from a previous
`ctx init`), the default behavior is to leave the block alone. After
**upgrading** `ctx`, replace it with the latest template:

```bash
ctx init --merge
```

This replaces only the content between the markers, and only when it differs
from the latest template. Your own content outside them is preserved
(except a second `# Project Context` title an older release left right
above the block, as described above), a timestamped backup is created
before any change, and your `.context/` files are kept as they are.

Upgrading from a `ctx` release that wrote the full instructions into
`CLAUDE.md`? The same command moves them: `AGENTS.md` is created with the
instructions, and the old `CLAUDE.md` block becomes the `@AGENTS.md` import.

If `.github/copilot-instructions.md` has a `ctx:copilot` block from an
earlier `ctx`, remove the block and rerun `ctx setup copilot --write`.

### Undoing a Merge

Every merge creates a backup, in one directory per `ctx init` run:

```bash
$ ls .context/.backup-init-*/
AGENTS.md.bak  CLAUDE.md.bak
```

The `.bak` suffix keeps Claude Code from loading an old copy as the
instructions of that directory. To restore:

```bash
cp .context/.backup-init-2026-01-27T17-46-40Z/AGENTS.md.bak AGENTS.md
cp .context/.backup-init-2026-01-27T17-46-40Z/CLAUDE.md.bak CLAUDE.md
```

`ctx setup agents --write` (and the `codex`, `copilot`, `opencode` and
`pi` setups) backs up a hand-written `AGENTS.md` the same way when
`.context/` exists. That backup is gitignored once `ctx init` has
added `.context/.backup-init-*` to `.gitignore`; in a project an older
`ctx` set up, run `ctx init --merge` first. Setup can also run before
`ctx init`; then the backup is `AGENTS.md.<unix>.bak` next to the file.

Or if you are using `git`, simply:

```bash
git checkout AGENTS.md CLAUDE.md
```

---

## Existing `.cursorrules` / Aider / Copilot

`ctx` doesn't touch tool-specific config files. It creates its own files
(`.context/`, `AGENTS.md`, `CLAUDE.md`) and coexists with whatever you already
have.

### What Does `ctx` Create?

| `ctx` creates                                                                               | `ctx` does NOT touch              |
|---------------------------------------------------------------------------------------------|-----------------------------------|
| `.context/` directory                                                                       | `.cursorrules`                    |
| `CLAUDE.md` (*or merges into*)                                                              | `.aider.conf.yml`                 |
| `.claude/settings.local.json` (*seeded by `ctx init`; the plugin manages hooks and skills*) | `.github/copilot-instructions.md` |
| `AGENTS.md` (*or merges into*)                                                              | `.windsurfrules`                  |
|                                                                                             | Any other tool-specific config    |

Claude Code hooks and skills are provided by the **`ctx` plugin**,
installed from the Claude Code marketplace (`/plugin` → search "`ctx`" → Install).

### Running `ctx` Alongside Other Tools

The `.context/` directory is the source of truth. Tool-specific configs point
to it:

- **Cursor**: Reference `.context/` files in your system prompt
  (*see [Cursor setup](integrations.md#cursor-ide)*)
- **Aider**: Add `.context/` files to the `read:` list in `.aider.conf.yml`
  (*see [Aider setup](integrations.md#aider)*)
- **Copilot**: Keep `.context/` files open or reference them in comments
  (*see [Copilot setup](integrations.md#github-copilot)*)

You can generate a tool-specific configuration with:

```bash
ctx setup cursor    # Generate Cursor config snippet
ctx setup aider     # Generate .aider.conf.yml
ctx setup copilot   # Generate Copilot tips
ctx setup windsurf  # Generate Windsurf config
```

### Migrating Content into `.context/`

If you have project knowledge scattered across `.cursorrules` or custom
prompt files, consider migrating it:

1. **Rules / invariants** → `.context/CONSTITUTION.md`
2. **Code patterns** → `.context/CONVENTIONS.md`
3. **Architecture notes** → `.context/ARCHITECTURE.md`
4. **Known issues / tips** → `.context/LEARNINGS.md`

You don't need to delete the originals: `ctx` and tool-specific files
can coexist. But centralizing in `.context/` means every tool gets the
same context.

---

## Team Adoption

### `.context/` Is Designed to Be Committed

The context files (tasks, decisions, learnings, conventions, architecture)
are meant to live in version control. However, some subdirectories are
personal or sensitive and should **not** be committed.

`ctx init` automatically adds these `.gitignore` entries:

```gitignore
# Journals contain full session transcripts: personal, potentially large
.context/journal/
.context/journal-site/
.context/journal-obsidian/

# Legacy encryption key path (copy to ~/.ctx/.ctx.key if needed)
.context/.ctx.key

# Runtime state and logs (ephemeral, machine-specific):
.context/state/
.context/logs/

# Backups ctx init made before rewriting files
.context/.backup-init-*

# Claude Code local settings (machine-specific)
.claude/settings.local.json
```

With those in place, committing is straightforward:

```bash
# One person initializes
ctx init --merge

# Commit context files (journals and keys are already gitignored)
git add .context/ AGENTS.md CLAUDE.md
git commit -m "Add ctx context management"
git push
```

Teammates pull and immediately have context. No per-developer setup needed.

### What about `.claude/`?

The `.claude/` directory contains permissions that `ctx init` seeds.
Hooks and skills are provided by the `ctx` plugin (*not per-project files*).

| File                           | Commit? | Why                                                          |
|--------------------------------|---------|--------------------------------------------------------------|
| `.claude/settings.local.json`  | No      | Machine-specific, accumulates session permissions            |
| `.claude/settings.golden.json` | Yes     | Curated permission snapshot (via `ctx permission snapshot`) |

### Merge Conflicts in Context Files

Context files are plain Markdown. Resolve conflicts the same way you would
for any other documentation file:

```bash
# After a conflicting pull
git diff .context/TASKS.md    # See both sides
# Edit to keep both sets of tasks, then:
git add .context/TASKS.md
git commit
```

Common conflict scenarios:

- **TASKS.md**: Two people added tasks: Keep both.
- **DECISIONS.md**: Same decision recorded differently: Unify the entry.
- **LEARNINGS.md**: Parallel discoveries: Keep both, remove duplicates.

### Gradual Adoption

You don't need the whole team to switch at once:

1. One person runs `ctx init --merge` and commits;
2. `AGENTS.md` works immediately for every agent that reads it (Codex,
   Cursor, Copilot in VS Code and the Copilot CLI, and others; `CLAUDE.md`
   imports it for Claude Code); Copilot Chat on github.com and in other IDEs
   needs `ctx setup copilot --write`;
3. Other tool users can adopt at their own pace using `ctx setup <tool>`;
4. Context files benefit everyone who reads them, even without tool integration.

---

## Verifying It Worked

### Check Status

Run subsequent commands from the project root (the directory that
holds `.context/` and `.git/`); `ctx` reads `$PWD/.context/`.

```bash
ctx status
```

You should see your context files listed with token counts and no warnings.

### Test Memory

Start a new AI session and ask: **"Do you remember?"**

The AI should cite specific context:

* Current tasks from `.context/TASKS.md`;
* Recent decisions or learnings;
* Session history (*if you've had prior sessions*);

If it responds with generic "*I don't have memory*", check that `ctx` is in
your PATH (`which ctx`) and that hooks are configured
(see [Troubleshooting](integrations.md#troubleshooting)).

### Verify the Merge

If you used `--merge`, check that your original content is intact:

```bash
# Your original content should still be there
cat AGENTS.md

# The ctx block should be between markers, and CLAUDE.md should import it
grep -c "<!-- ctx:agents -->" AGENTS.md  # Should print 1
grep -c "ctx:agents:end" AGENTS.md       # Should print 1
grep -c "@AGENTS.md" CLAUDE.md            # Should print 1
```

---

## Further Reading

* [Getting Started](../home/getting-started.md): Full setup walkthrough
* [Context Files](../home/context-files.md): What each `.context/` file does
* [Integrations](integrations.md): Per-tool setup (*Claude Code, Cursor, Aider, Copilot*)
* [CLI Reference](../cli/index.md): All `ctx` commands and flags
