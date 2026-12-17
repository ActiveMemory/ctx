---
#   /    ctx:                         https://ctx.ist
# ,'`./    do you remember?
# `.,'\
#   \    Copyright 2026-present Context contributors.
#                 SPDX-License-Identifier: Apache-2.0

title: Setup
icon: lucide/toy-brick
---

![ctx](../images/ctx-banner.png)

## `ctx setup`

Generate AI tool integration configuration.

```bash
ctx setup <tool> [flags]
```

**Flags**:

| Flag       | Short | Description                                                                             |
|------------|-------|-----------------------------------------------------------------------------------------|
| `--write`  | `-w`  | Write the generated config to disk (e.g. `.github/copilot-instructions.md`)             |
| `--plugin` |       | `agy` only: install the `ctx` plugin embedded in the binary (previews unless `--write`) |

**Supported tools**:

| Tool          | Description                                                        |
|---------------|--------------------------------------------------------------------|
| `agents`      | Generic `AGENTS.md`, the file `ctx init` also writes (read natively by Codex, OpenCode, and others; Claude Code reads it when no `CLAUDE.md` exists, or through the `@AGENTS.md` line `ctx init` writes into `CLAUDE.md`) |
| `agy`         | Google Antigravity CLI (hooks, MCP, skills, `AGENTS.md`)           |
| `claude-code` | Redirects to plugin install instructions                           |
| `codex`       | OpenAI Codex CLI (hooks, MCP, skills, `AGENTS.md`)                 |
| `cursor`      | Cursor IDE                                                         |
| `freehand`    | Microsoft FreeHand (`post_turn` hook, skills, `AGENTS.md`)         |
| `kiro`        | Kiro IDE                                                           |
| `cline`       | Cline (VS Code extension)                                          |
| `aider`       | Aider CLI                                                          |
| `copilot`     | GitHub Copilot                                                     |
| `copilot-cli` | GitHub Copilot CLI (instructions, skills, agent, MCP)              |
| `opencode`    | OpenCode (terminal-first AI coding agent)                          |
| `pi`          | Pi coding-agent CLI (pi.dev)                                       |
| `windsurf`    | Windsurf IDE                                                       |

!!! note "Claude Code Uses the Plugin System"
    Claude Code integration is now provided via the `ctx` plugin.
    Running `ctx setup claude-code` prints plugin install instructions.

**`ctx setup agy`** without `--write` prints the integration overview
and what it detected (Antigravity binary on PATH, plugin installed, plugin
enabled). With `--write` it deploys the project-local integration:

| File | Behavior |
|------|----------|
| `.agents/hooks.json` | Create, or merge named group `"ctx"`, foreign hook groups preserved; each command behind a `PATH` guard, except on Windows |
| `~/.gemini/config/mcp_config.json` | Merge-safe `mcpServers.ctx` registration with the absolute `ctx` path; a stale `command` or `args` is refreshed, other keys and servers preserved; a new file is created `0600`, an existing one keeps its permissions |
| `AGENTS.md` | Marker-merged (same deployer as `ctx setup agents --write`) |
| `.agents/skills/ctx-*/SKILL.md` | Create, refresh when stale, skip with a warning when not `ctx`-managed |

`.agents/skills/` is shared with Codex: `ctx setup agy` and
`ctx setup codex` deploy the same skill files, so a project set up for
both keeps one copy of each skill. A target that is a symlink or not a
regular file is refused and left unchanged.

On Linux and macOS every hook command starts with
`command -v ctx >/dev/null 2>&1 || exit 0;`, so the hooks do nothing
where `ctx` is not on `PATH`. On Windows the commands are written
without that guard and the command prints a warning: see
[Hooks Without `ctx` on `PATH`](../operations/integrations.md#hooks-without-ctx-on-path)
before you commit `.agents/hooks.json`.

When the `ctx` Antigravity plugin is installed and enabled in
`~/.gemini/config/plugins/ctx/`, the deployer skips hooks, MCP, and
skills and deploys `AGENTS.md` only. If the plugin's `plugin.json` or
`~/.gemini/config/config.json` cannot be read or parsed, `ctx` prints
a warning and treats the plugin as not enabled. If the plugin and a
project-local `.agents/hooks.json` `"ctx"` group are both active, every
hook runs twice: `ctx setup agy` reports it, and the session-start hook
warns once per session.

**`ctx setup agy --plugin --write`** installs that plugin: it writes the
plugin embedded in the `ctx` binary to `~/.gemini/config/plugins/ctx/`,
the same files `agy plugin install` copies from a ctx checkout, with the
`PATH` guard added to the hooks on Linux and macOS. Without
`--write` it prints the target and the file count. Unchanged files are
skipped, and files under `skills/` that the binary no longer ships are
removed. It never touches `config.json`, so a disabled plugin stays
disabled and the command prints `agy plugin enable ctx`. It refuses a
plugin directory that is a symlink, a junction, or a file. Re-run it
after upgrading `ctx`. The plugin carries no agent instructions, so run
`ctx setup agy --write` in each project to add `AGENTS.md`.

To undo either route, see [Uninstall](../operations/integrations.md#uninstall).

`ctx` looks for Antigravity's files under `~/.gemini`
(`%USERPROFILE%\.gemini` on Windows). Two environment variables point
it elsewhere:

| Variable | Default | Used for |
|----------|---------|----------|
| `AGY_HOME` | `~/.gemini` | `ctx journal` transcripts (`antigravity-cli/brain/`) and workspace map (`antigravity-cli/history.jsonl`); parent of the config directory when `AGY_CONFIG_DIR` is unset |
| `AGY_CONFIG_DIR` | `$AGY_HOME/config` | `mcp_config.json`, the plugin check (`plugins/ctx/plugin.json`, `config.json`), and the `--plugin` target (`plugins/ctx/`) |

Only `ctx` reads them: they do not move Antigravity's own files, so set
them to where Antigravity already keeps its data.

**`ctx setup codex`** without `--write` prints the integration overview
and what it detected (Codex binary on PATH, plugin installed, plugin
enabled). With `--write` it deploys the project-local integration:

| File | Behavior |
|------|----------|
| `.codex/hooks.json` | Create, or merge: foreign hook groups preserved, `ctx`-managed groups replaced; an unparseable file is left untouched with a warning |
| `.codex/config.toml` | Append a `[mcp_servers.ctx]` table when the header is absent; skip when present |
| `AGENTS.md` | Same writer as `ctx init`: create, or back up and insert the `ctx:agents` block after the H1. An existing block is kept, and an outdated one gets a notice to run `ctx init --merge` |
| `.agents/skills/ctx-*/SKILL.md` | Create, refresh when stale, skip with a warning when not `ctx`-managed |

When the `ctx` plugin is enabled in `~/.codex/config.toml`, the
deployer skips hooks, MCP, and skills (Codex would run them twice) and
deploys `AGENTS.md` only. Either way, the hooks do not run until you
trust them: start `codex`, run `/hooks`, and trust the `ctx` entries.
See [`ctx` for Codex](../home/codex.md).

**`ctx setup freehand`** without `--write` prints the integration overview
and what it detected (`freehand` binary on `PATH`, `post_turn` hook in
`$FREEHAND_HOME/config.json` or why `--write` would refuse that file, and
folder trust for this repository) without modifying disk. With `--write` it deploys the FreeHand integration:

| File | Behavior |
|------|----------|
| `$FREEHAND_HOME/config.json` | Create (`0600`, in a `$FREEHAND_HOME` created `0700` when missing) or atomically merge `hooks.post_turn` invoking `'/abs/path/to/ctx' system freehand-post-turn` (the path is double-quoted on Windows; `timeout_s: 5`); only `hooks.post_turn` is rewritten, so foreign hooks and user settings keep their order; `ctx` must be on `PATH`. Without `ctx` on `PATH`, or with malformed JSON, a non-object root, an unmergeable `hooks` value, or a `config.json` that is a symlink or not a regular file, the file is left untouched, and the command exits non-zero without the summary after deploying the other files |
| `AGENTS.md` | Marker-merged (`<!-- ctx:agents -->`, same deployer as `ctx setup agents --write`) so FreeHand's first-match `AGENTS.md` / `CLAUDE.md` check loads `ctx` instructions |
| `.freehand/skills/ctx-*/SKILL.md` | Create (with `references/`), refresh when stale, skip with a notice when not `ctx`-managed; exposed as `/ctx-*` slash commands in trusted repositories |

`ctx` never edits FreeHand's `projects` trust entries; confirm folder trust
inside FreeHand on first launch so `AGENTS.md` and `.freehand/skills/` load.
See [FreeHand](../home/freehand.md).

`ctx setup opencode` deploys the plugin for the OpenCode generation
it finds, because OpenCode 2 cannot load OpenCode 1 plugins. It
picks, in order: the `CTX_OPENCODE_MAJOR` environment variable (`1`
or `2`); the version `opencode --version` reports; an OpenCode 2
plugin an earlier run deployed in this project; and last OpenCode 1.
The first output line says which and how:

```text
  OpenCode 2.x detected: deploying the OpenCode 2 plugin
  OpenCode 2.x selected by CTX_OPENCODE_MAJOR
  OpenCode version not detected: keeping the OpenCode 2 plugin already deployed (set CTX_OPENCODE_MAJOR to choose)
  OpenCode version not detected: assuming 1.x (set CTX_OPENCODE_MAJOR=2 to target OpenCode 2)
```

When `opencode --version` could not be run or failed, a line with the
error comes first:

```text
  opencode --version gave no version: exec: "opencode": executable file not found in $PATH
```

See [`ctx` for OpenCode](../home/opencode.md#opencode-1-and-opencode-2).

**`ctx setup copilot-cli --write`** deploys:

| File | Behavior |
|------|----------|
| `.github/hooks/ctx-hooks.json` | Create; skip when present |
| `.github/agents/ctx.md`, `.github/instructions/context.instructions.md` | Create; skip when present |
| `~/.copilot/mcp-config.json` (`$COPILOT_HOME/mcp-config.json` when set) | Add the `ctx` server; skip when registered |
| `.github/skills/ctx-*/SKILL.md` | Create; refresh when it differs from the shipped copy, local edits included; deployed in sorted name order, stopping with an error on a symlink or an unreadable file (leaving remaining skills untouched until fixed and rerun) |

Rerun it after upgrading `ctx` to refresh the skills: the `/ctx-pause`
an older `ctx` deployed runs a bare `ctx hook pause`, which pauses no
Copilot CLI session. A refreshed skill is listed as `(refreshed)`. The
refresh replaces any edit made to a `ctx-*` skill, so keep a customized
skill under a name of its own.

**Examples**:

```bash
# Print hook instructions to stdout
ctx setup cursor
ctx setup aider

# Print the .github/copilot-instructions.md block; it points to
# AGENTS.md, so create that with ctx setup agents --write
ctx setup copilot

# Write AGENTS.md (the same file ctx init writes) and
# .github/copilot-instructions.md, whose ctx block points to it
ctx setup copilot --write

# Generate MCP config and sync steering files
ctx setup kiro --write
ctx setup cursor --write
ctx setup cline --write

# Generate OpenCode plugin, skills, AGENTS.md, and global MCP config
ctx setup opencode --write

# Show Codex integration state; then deploy .codex/hooks.json,
# .codex/config.toml, AGENTS.md, and .agents/skills/
ctx setup codex
ctx setup codex --write

# Show Antigravity integration state; then deploy .agents/hooks.json,
# mcp_config.json, AGENTS.md, and .agents/skills/
ctx setup agy
ctx setup agy --write

# Install the ctx plugin embedded in the binary (every project)
ctx setup agy --plugin --write

# Show FreeHand integration state; then configure ~/.freehand/config.json
# post_turn hook, AGENTS.md, and .freehand/skills/
ctx setup freehand
ctx setup freehand --write

# Generate Pi extension, skills, and AGENTS.md
ctx setup pi --write
```
