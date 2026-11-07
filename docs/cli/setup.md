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

| Flag      | Short | Description                                                                 |
|-----------|-------|-----------------------------------------------------------------------------|
| `--write` | `-w`  | Write the generated config to disk (e.g. `.github/copilot-instructions.md`) |

**Supported tools**:

| Tool          | Description                                                        |
|---------------|--------------------------------------------------------------------|
| `agents`      | Generic `AGENTS.md`, the file `ctx init` also writes (read natively by Codex, OpenCode, and others; Claude Code reads it when no `CLAUDE.md` exists, or through the `@AGENTS.md` line `ctx init` writes into `CLAUDE.md`) |
| `agy`         | Google Antigravity CLI (hooks, MCP, skills, `AGENTS.md`)           |
| `claude-code` | Redirects to plugin install instructions                           |
| `codex`       | OpenAI Codex CLI (hooks, MCP, skills, `AGENTS.md`)                 |
| `cursor`      | Cursor IDE                                                         |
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
| `.agents/hooks.json` | Create, or merge named group `"ctx"`, foreign hook groups preserved |
| `~/.gemini/config/mcp_config.json` | Merge-safe `mcpServers.ctx` registration |
| `AGENTS.md` | Marker-merged (same deployer as `ctx setup agents --write`) |
| `.agents/skills/ctx-*/SKILL.md` | Create, refresh when stale, skip with a warning when not `ctx`-managed |

When the `ctx` Antigravity plugin is installed and enabled in
`~/.gemini/config/plugins/ctx/`, the deployer skips hooks, MCP, and
skills and deploys `AGENTS.md` only.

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

# Generate Pi extension, skills, and AGENTS.md
ctx setup pi --write
```
