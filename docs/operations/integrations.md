---
#   /    ctx:                         https://ctx.ist
# ,'`./    do you remember?
# `.,'\
#   \    Copyright 2026-present Context contributors.
#                 SPDX-License-Identifier: Apache-2.0

title: AI Tools
icon: lucide/plug
---

![ctx](../images/ctx-banner.png)

## AI Tools

Context works with any AI tool that can read files. This guide covers setup 
for popular AI coding assistants.

!!! tip "Run From the Project Root"
    `ctx` reads `$PWD/.context/`. Run the commands on this page from
    the project root (the directory that holds `.context/` and
    `.git/`).

## Claude Code (Full Integration)

Claude Code has the deepest integration via the **`ctx` plugin**.

### Setup

First, install `ctx` and initialize your project:

```bash
ctx init
```

Then, install the `ctx` plugin in Claude Code:

```bash
# From the ctx repository
claude /plugin install ./internal/assets/claude

# Or from the marketplace
claude /plugin marketplace add ActiveMemory/ctx
claude /plugin install ctx@activememory-ctx
```

!!! warning "Ensure the Plugin Is Enabled"
    Installing a plugin registers it, but local installs may not
    auto-enable it globally. Verify `~/.claude/settings.json` contains:

    ```json
    { "enabledPlugins": { "ctx@activememory-ctx": true } }
    ```

    Without this, the plugin's hooks and skills won't appear in other
    projects. Running `ctx init` in a new project, or
    `ctx init --merge` in one that already has `.context/`,
    auto-enables the plugin; use `--no-plugin-enable` to skip this
    step.

This gives you:

| Component                     | Purpose                |
|-------------------------------|------------------------|
| `.context/`                   | All context files      |
| `AGENTS.md`                   | Bootstrap instructions |
| `CLAUDE.md`                   | `@AGENTS.md` import    |
| Plugin hooks                  | Lifecycle automation   |
| Plugin skills                 | Agent Skills           |

### How It Works

```mermaid
graph TD
    A[Session Start] --> B[Claude reads CLAUDE.md, which imports AGENTS.md]
    B --> C[PreToolUse hook runs]
    C --> D[ctx agent loads context]
    D --> E[Work happens]
    E --> F[Session End]
```

1. **Session start**: Claude reads `CLAUDE.md`, which imports `AGENTS.md`; the
   instructions there tell it to check `.context/`
2. **First tool use**: `PreToolUse` hook runs `ctx agent` and emits the context
   packet (*subsequent invocations within the cooldown window are silent*)
3. **Next session**: Claude reads context files and continues with context

**Start Claude Code from the project root.** The plugin hooks run `ctx`
in the directory the session started in, and `ctx` does not search
parent directories. Started from a subdirectory, Claude Code still
loads the root `CLAUDE.md`, but its `@AGENTS.md` import points outside
the working directory, so Claude Code treats it as an
[external import](https://code.claude.com/docs/en/memory#import-additional-files)
and asks once whether to allow it. If you decline, Claude gets only the
bridge and no `ctx` instructions. From the project root the import is
inside the working directory and loads without a prompt.

### Plugin Hooks

<!-- drift-check: cat internal/assets/claude/hooks/hooks.json | grep -c '"command"' -->
<!-- drift-check: diff <(grep -oP '"`ctx` system \K[^"]+' internal/assets/claude/hooks/hooks.json | sort) <(sed -n '/Plugin Hooks/,/Hook Configuration/p' docs/operations/integrations.md | grep -oP '`ctx` system \K[a-z-]+' | sort) -->
The `ctx` plugin provides lifecycle hooks implemented as Go subcommands
(`ctx system *`):

| Hook                             | Event                        | Purpose                                          |
|----------------------------------|------------------------------|--------------------------------------------------|
| `ctx system context-load-gate`   | PreToolUse (`.*`)            | Auto-inject context on first tool use            |
| `ctx system block-non-path-ctx`  | PreToolUse (`Bash`)          | Block `./ctx` or `go run`: force `$PATH` install |
| `ctx system qa-reminder`         | PreToolUse (`Bash`)          | Remind agent to lint/test before committing      |
| `ctx system specs-nudge`         | PreToolUse (`EnterPlanMode`) | Nudge agent to use project specs when planning   |
| `ctx system check-context-size`  | UserPromptSubmit             | Nudge context assessment as sessions grow        |
| `ctx system check-ceremonies`    | UserPromptSubmit             | Nudge /ctx-remember and /ctx-wrap-up adoption    |
| `ctx system check-persistence`   | UserPromptSubmit             | Remind to persist learnings/decisions            |
| `ctx system check-journal`       | UserPromptSubmit             | Remind to export/enrich journal entries          |
| `ctx system check-reminders`     | UserPromptSubmit             | Relay pending reminders at session start         |
| `ctx system check-version`       | UserPromptSubmit             | Warn on version drift and an old encryption key  |
| `ctx system check-resources`     | UserPromptSubmit             | Warn when memory/swap/disk/load hit DANGER level |
| `ctx system check-knowledge`     | UserPromptSubmit             | Nudge when knowledge files grow large            |
| `ctx system check-map-staleness` | UserPromptSubmit             | Nudge when ARCHITECTURE.md is stale              |
| `ctx system heartbeat`           | UserPromptSubmit             | Session-alive signal with prompt count metadata  |
| `ctx system post-commit`         | PostToolUse (`Bash`)         | Nudge context capture and QA after git commits   |

A catch-all `PreToolUse` hook also runs `ctx agent` on every tool use
(with cooldown) to autoload context.

### Hook Configuration

The plugin's `hooks.json` wires everything automatically: no manual
configuration in `settings.local.json` needed:

```json
{
  "hooks": {
    "PreToolUse": [
      {
        "matcher": ".*",
        "hooks": [
          { "type": "command", "command": "ctx system context-load-gate" }
        ]
      },
      {
        "matcher": "Bash",
        "hooks": [
          { "type": "command", "command": "ctx system block-non-path-ctx" }
        ]
      },
      {
        "matcher": "Bash",
        "hooks": [
          { "type": "command", "command": "ctx system qa-reminder" }
        ]
      },
      {
        "matcher": "EnterPlanMode",
        "hooks": [
          { "type": "command", "command": "ctx system specs-nudge" }
        ]
      },
      {
        "matcher": ".*",
        "hooks": [
          { "type": "command", "command": "ctx agent --budget 4000 2>/dev/null || true" }
        ]
      }
    ],
    "PostToolUse": [
      {
        "matcher": "Bash",
        "hooks": [
          { "type": "command", "command": "ctx system post-commit" }
        ]
      }
    ],
    "UserPromptSubmit": [
      {
        "hooks": [
          { "type": "command", "command": "ctx system check-context-size" },
          { "type": "command", "command": "ctx system check-ceremonies" },
          { "type": "command", "command": "ctx system check-persistence" },
          { "type": "command", "command": "ctx system check-journal" },
          { "type": "command", "command": "ctx system check-reminders" },
          { "type": "command", "command": "ctx system check-version" },
          { "type": "command", "command": "ctx system check-resources" },
          { "type": "command", "command": "ctx system check-knowledge" },
          { "type": "command", "command": "ctx system check-map-staleness" },
          { "type": "command", "command": "ctx system heartbeat" }
        ]
      }
    ]
  }
}
```

### Customizing Token Budget and Cooldown

Edit the `PreToolUse` command to change the token budget or cooldown:

```text
"command": "ctx agent --budget 8000 --session $PPID >/dev/null || true"
"command": "ctx agent --budget 4000 --cooldown 5m --session $PPID >/dev/null || true"
```

The `--session $PPID` flag isolates the cooldown per session: `$PPID` resolves
to the Claude Code process PID, so concurrent sessions don't interfere.
The default cooldown is 10 minutes; use `--cooldown 0` to disable it.

### Verifying Setup

1. Start a new Claude Code session;
2. Ask: **"Do you remember?"**
3. Claude should cite specific context:
     * Current tasks from `.context/TASKS.md`;
     * Recent **decisions** or **learnings**;
     * Recent **session history** from `ctx journal`.

### Local Plugin Development

When developing `ctx` locally (*adding skills, hooks, or changing plugin
behavior*), Claude Code caches the plugin by version. You must bump
the version in **both** files and update the marketplace for changes
to take effect:

1. **Bump version** in both:
   * `internal/assets/claude/.claude-plugin/plugin.json` (*plugin manifest*),
   *`.claude-plugin/marketplace.json` (*marketplace listing*);

2. **Update the marketplace** in Claude Code:
   * Open the Plugins UI (*`/plugins` or Esc menu*),
   * Go to **Marketplaces** tab,
   * Select the `activememory-ctx` Marketplace,
   * Choose **Update marketplace**;

3. **Start a new Claude Code session**: skill changes aren't
   reflected in existing sessions.

!!! warning "Both Version Files Must Match"
    If you only bump `plugin.json` but not `marketplace.json` (or
    vice versa), Claude Code may not detect the update. Always bump
    both together.

### Troubleshooting

| Issue                 | Solution                                                     |
|-----------------------|--------------------------------------------------------------|
| Context not loading   | Check `ctx` is in PATH: `which ctx`                          |
| Hook errors           | Verify plugin is installed: `claude /plugin list`            |
| New skill not visible | Bump version in both `plugin.json` files, update marketplace |

### Manual Context Load

If hooks aren't working, manually load context:

```bash
# Get context packet
ctx agent --budget 4000

# Or paste into conversation
cat .context/TASKS.md
```

<!-- drift-check: ls internal/assets/claude/skills/ | wc -l -->
<!-- drift-check: diff <(ls internal/assets/claude/skills/ | sort) <(sed -n '/Agent Skills/,/Usage Examples/p' docs/operations/integrations.md | grep -oP '/\Kctx-[a-z-]+' | sort -u) -->
### Agent Skills

The `ctx` plugin ships Agent Skills following the
[agentskills.io specification](https://agentskills.io).

These are invoked in Claude Code with `/skill-name`.

#### Session Lifecycle Skills

| Skill                  | Description                                          |
|------------------------|------------------------------------------------------|
| `/ctx-remember`        | Recall project context at session start (ceremony)   |
| `/ctx-wrap-up`         | End-of-session context persistence (ceremony)        |
| `/ctx-status`          | Show context summary (tasks, decisions, learnings)   |
| `/ctx-agent`           | Get AI-optimized context packet                      |
| `/ctx-next`            | Suggest 1-3 concrete next actions from context       |
| `/ctx-commit`          | Commit with integrated context capture               |
| `/ctx-reflect`         | Review session and suggest what to persist           |
| `/ctx-remind`          | Manage session-scoped reminders                      |
| `/ctx-pause`           | Pause context hooks for this session                 |
| `/ctx-resume`          | Resume context hooks after a pause                   |

#### Context Persistence Skills

| Skill                 | Description                                        |
|-----------------------|----------------------------------------------------|
| `/ctx-task-add`       | Add a task to TASKS.md                             |
| `/ctx-learning-add`   | Add a learning to LEARNINGS.md                     |
| `/ctx-decision-add`   | Add a decision with context/rationale/consequence  |
| `/ctx-convention-add` | Add a coding convention to CONVENTIONS.md          |
| `/ctx-archive`        | Archive completed tasks                            |

#### Scratchpad Skills

| Skill                 | Description                                        |
|-----------------------|----------------------------------------------------|
| `/ctx-pad`            | Manage encrypted scratchpad entries                |

#### Session History Skills

| Skill                     | Description                                  |
|---------------------------|----------------------------------------------|
| `/ctx-history`             | Browse AI session history                    |
| `/ctx-journal-enrich`     | Enrich a journal entry with frontmatter/tags |
| `/ctx-journal-enrich-all` | Full journal pipeline: export if needed, then batch-enrich |

#### Blogging Skills

!!! tip "Blogging Is a Better Way of Creating Release Notes"
    The blogging workflow can also double as generating release notes:

    AI reads your git commit history and creates a "*narrative*",
    which is essentially what a *release note* is for.

| Skill                 | Description                                     |
|-----------------------|-------------------------------------------------|
| `/ctx-blog`           | Generate blog post from recent activity         |
| `/ctx-blog-changelog` | Generate blog post from commit range with theme |

#### Auditing & Health Skills

| Skill                  | Description                                                |
|------------------------|------------------------------------------------------------|
| `/ctx-doctor`          | Troubleshoot `ctx` behavior with structural health checks    |
| `/ctx-drift`           | Detect and fix context drift (structural + semantic)       |
| `/ctx-consolidate`     | Merge redundant learnings or decisions into denser entries |
| `/ctx-alignment-audit` | Audit doc claims against playbook instructions             |
| `/ctx-prompt-audit`    | Analyze session logs for vague prompts                     |
| `/check-links`         | Audit docs for dead internal and external links            |

#### Planning & Execution Skills

| Skill               | Description                                      |
|---------------------|--------------------------------------------------|
| `/ctx-loop`         | Generate a Ralph Loop iteration script           |
| `/ctx-task-out`     | Decompose a committed spec into a milestone plan |
| `/ctx-implement`    | Execute a plan step-by-step with checks          |
| `/ctx-plan-import` | Import Claude Code plan files into project specs |
| `/ctx-worktree`     | Manage git worktrees for parallel agents         |
| `/ctx-architecture`          | Build and maintain architecture maps             |

#### Usage Examples

```text
/ctx-status
/ctx-learning-add "Token refresh requires explicit cache invalidation"
/ctx-journal-enrich twinkly-stirring-kettle
```

Skills support partial matching where applicable (e.g., session slugs).

---

## Google Antigravity (`agy`)

Google Antigravity (`agy` CLI and Antigravity IDE/2.0) provides a native
customization surface with plugins, lifecycle hooks, MCP servers, skills, and
session transcripts.

### Setup

Install the native plugin once (available to every project); re-run the
command after upgrading `ctx` to refresh it:

```bash
ctx setup agy --plugin --write
```

This writes the plugin embedded in the `ctx` binary to
`~/.gemini/config/plugins/ctx/` and prints `agy plugin enable ctx` when the
plugin is not enabled. From a local clone of the ctx repository,
`agy plugin install ./internal/assets/agy` installs the same files, with
no [`PATH` guard](#hooks-without-ctx-on-path) on the hooks.

The plugin brings hooks, MCP, and skills to every project, but no agent
instructions. Add them to each `ctx` project:

```bash
ctx setup agy --write
ctx init
```

With the plugin enabled, `ctx setup agy --write` deploys `AGENTS.md` only
and skips hooks, MCP, and skills, so no hook runs twice. If both routes are
active anyway (for example, a committed `.agents/hooks.json` plus the
plugin), `ctx setup agy` reports it and the session-start hook warns once
per session: remove the `"ctx"` group from `.agents/hooks.json`, or disable
the plugin.

Or skip the plugin: without it, the same two commands deploy the
project-local integration. This creates:

| File | Purpose |
|------|---------|
| `.agents/hooks.json` | Lifecycle hooks (named group `"ctx"`) |
| `~/.gemini/config/mcp_config.json` | Registers `mcpServers.ctx` (`ctx mcp serve`, by absolute path) |
| `AGENTS.md` | Universal agent instructions (marker-merged) |
| `.agents/skills/ctx-*/SKILL.md` | `ctx` skills and references |

`.agents/skills/` is shared with Codex: `ctx setup agy` and
`ctx setup codex` deploy the same skill files, so a project set up for
both keeps one copy of each skill.

The project-local MCP entry names `ctx` by absolute path, because
Antigravity started from a desktop launcher may not see your shell's
`PATH`. If you move `ctx`, re-run `ctx setup agy --write` to refresh the
entry. The plugin's MCP entry, like every hook, runs `ctx` from `PATH`.

### Hooks Without `ctx` on `PATH`

On Linux and macOS, `ctx setup agy` writes every hook command behind a
guard, `command -v ctx >/dev/null 2>&1 || exit 0;`, on both routes. Where
`ctx` is not on `PATH` (a collaborator who opens the project without it,
an Antigravity started from a desktop launcher, a removed binary), the
hooks then exit quietly and Antigravity carries on without them.

On Windows, Antigravity runs hook commands through `cmd /c`, which cannot
run that guard. There `ctx setup agy` writes the commands without it and
prints a warning: without `ctx` on `PATH` every hook fails, and a failed
hook before a tool call can block that call.

The two forms do not travel between systems. Under `cmd /c` a guarded
command exits 0 without running `ctx`, so a `.agents/hooks.json` written
on Linux or macOS runs no hook on Windows until `ctx setup agy --write`
rewrites it there, and a file written on Windows fails on any system that
has no `ctx`. Commit `.agents/hooks.json` only when everyone who opens the
project uses the kind of system it was written on; otherwise keep it out
of version control and run `ctx setup agy --write` on each machine.

### Hook Output and Upgrades

Every hook runs as `ctx system <hook> --caller agy`. Antigravity reads hook
output strictly: a hook exits 0 and prints nothing or exactly one JSON object,
and a non-zero exit discards its output. Before a tool call, ctx prints a deny
when it blocks a command and nothing otherwise, so your approval settings still
decide; it never auto-approves a tool call. Nudges raised before or after a
tool call are queued and delivered by the next `PreInvocation` or
`PostInvocation` hook. Antigravity runs those two before and after every
model call, so one turn can run them several times; the checks that count
prompts or repeat reminders, and the heartbeat, act once per turn. At the
end of each turn, the `Stop` hook starts a detached
`ctx journal import --all --yes`, so Antigravity sessions reach
`.context/journal/` without a manual import. When a hook hits an error, ctx
writes it to stderr, which Antigravity logs, and still exits 0.

Keep the hooks and the `ctx` binary on the same release: after upgrading ctx,
re-run `ctx setup agy --plugin --write` (plugin route) or
`ctx setup agy --write` (project-local hooks). A plugin installed with
`agy plugin install` from a checkout must come from the same release. A `ctx`
older than its hooks rejects `--caller` and exits 1: Antigravity discards the
output, a failed hook before a tool call can block that call, and
`check-version` never runs to warn you. Otherwise, once a day,
`check-version` compares the binary with the `plugin.json` of the installed
plugin copy that runs the hooks and, when their major.minor versions
differ, tells you which side to update. Project-local hooks carry no
version and skip the comparison.

### Uninstall

Plugin route: `agy plugin uninstall ctx` removes the plugin, and
`agy plugin disable ctx` turns it off and keeps it installed.

Project-local route: `ctx setup agy` has no undo flag. Remove what
`--write` added:

| File | Remove |
|------|--------|
| `.agents/hooks.json` | The `"ctx"` group; delete the file when no other group is left |
| `~/.gemini/config/mcp_config.json` | `mcpServers.ctx`, once no other project uses the project-local route: the file is global |
| `.agents/skills/ctx-*/` | The `ctx` skills, unless another tool in the project uses them: `ctx setup codex --write` deploys the same files |

On either route, `ctx setup agy --write` also merges a block into
`AGENTS.md`, from `<!-- ctx:agents -->` to `<!-- ctx:agents:end -->`.
Delete it only when no other tool in the project uses it:
`ctx setup agents`, `codex`, `opencode`, and `pi` deploy the same block.

Remove these before you remove the `ctx` binary: the hooks and the
MCP entry run it.

---

## OpenAI Codex

Codex CLI ships lifecycle hooks and plugins whose contract is a near
clone of Claude Code's (same event names, same stdin JSON, same
`decision: block` output). `ctx` reuses the same `ctx system` hook
runtime and delivers it to Codex through a plugin, project-local
files, and a rollout-transcript parser.

!!! tip "Full guide: [`ctx` for Codex](../home/codex.md)"
    The home-page guide covers both install routes step by step, the
    trust step, skills, MCP tools, journal import, known limitations,
    and troubleshooting. This section is the reference for the hook
    manifest and the drift checks that keep it honest.

### Setup

Install the plugin once (every project gets hooks, skills, and the
MCP server):

```bash
codex plugin marketplace add ActiveMemory/ctx
codex plugin add ctx@activememory-ctx

# Or, from a local checkout of the ctx repository
make codex-plugin-install
```

Or deploy project-local files instead (teams, CI, `codex exec`):

```bash
ctx setup codex --write
ctx init
```

Then start `codex`, run `/hooks`, and trust the `ctx` entries. Codex
does not run untrusted hooks.

!!! warning "One Route per Project"
    Codex loads every matching hook from every source, so an enabled
    plugin plus a project-local `.codex/hooks.json` runs each hook twice.
    `ctx setup codex --write` skips hooks, MCP, and skills when it finds
    the plugin enabled in `~/.codex/config.toml` and deploys `AGENTS.md`
    only.

### What Gets Created

| Route | File | Purpose |
|-------|------|---------|
| Plugin | `$CODEX_HOME/plugins/cache/activememory-ctx/ctx/<version>/` | Installed copy of `internal/assets/codex/` (`.codex-plugin/plugin.json`, `hooks/hooks.json`, `.mcp.json`, `skills/`) |
| Plugin | `~/.codex/config.toml` | `[plugins."ctx@activememory-ctx"] enabled = true`, written by Codex |
| Project | `.codex/hooks.json` | Lifecycle hooks (same manifest the plugin ships) |
| Project | `.codex/config.toml` | `[mcp_servers.ctx]` registering `ctx mcp serve` |
| Project | `AGENTS.md` | Agent instructions, read natively by Codex; marker-merged |
| Project | `.agents/skills/ctx-*/SKILL.md` | `ctx` skills, invoked as `$ctx-<name>` |

Project-local files load only for **trusted** projects
(`[projects."<abs path>"] trust_level = "trusted"` in
`~/.codex/config.toml`). `CODEX_HOME` relocates `~/.codex` for both
plugin detection and session discovery.

### How It Works

```mermaid
graph TD
    A[Session Start] --> B[SessionStart hook runs ctx agent]
    B --> C[Codex reads AGENTS.md]
    C --> D[Work happens: PreToolUse / PostToolUse / UserPromptSubmit nudges]
    D --> E[Session End]
    E --> F[SessionEnd hook detaches ctx journal import]
```

1. **Session start**: the `SessionStart` hook prints `ctx agent --budget 8000`;
   Codex injects plain stdout as developer context. It re-fires after
   `compact`, so the packet survives compaction.
2. **During the session**: the same gates and nudges as Claude Code, on
   Codex's tool names (`update_plan` for planning, `apply_patch` for edits).
3. **Session end**: `ctx system session-event --type end --caller codex`
   starts a detached `ctx journal import --all --yes` to capture the
   rollout transcript into `.context/journal/` without blocking against
   Codex's 3-second cap.

<!-- drift-check: grep -c '"type": "command"' internal/assets/codex/hooks/hooks.json -->
<!-- drift-check: diff <(grep -oP 'ctx system \K[a-z-]+' internal/assets/codex/hooks/hooks.json | sort -u) <(sed -n '/### Codex Hooks/,/### Codex Skills/p' docs/operations/integrations.md | grep -oP '`ctx system \K[a-z-]+' | sort -u) -->
### Codex Hooks

Every command in `internal/assets/codex/hooks/hooks.json` is prefixed
with `cd "$(git rev-parse --show-toplevel)" &&`: Codex runs hooks with
the session cwd, and `ctx` reads `$PWD/.context/`, so the anchor keeps a
subdirectory cwd from pointing `ctx` at the wrong project. A compliance
test checks the anchor, the event names, and that each command resolves
to a registered subcommand.

| Hook                              | Event                                   | Purpose                                                    |
|-----------------------------------|-----------------------------------------|------------------------------------------------------------|
| `ctx agent --budget 8000`         | SessionStart (all sources)              | Inject the context packet as developer context             |
| `ctx system context-load-gate`    | PreToolUse (`.*`)                       | Auto-inject context on first tool use                      |
| `ctx system block-non-path-ctx`   | PreToolUse (`Bash`)                     | Block `./ctx` or `go run`: force `$PATH` install           |
| `ctx system qa-reminder`          | PreToolUse (`Bash`)                     | Remind agent to lint/test before committing                |
| `ctx system specs-nudge`          | PreToolUse (`update_plan`)              | Nudge agent to use project specs when planning             |
| `ctx system post-commit`          | PostToolUse (`Bash`)                    | Nudge context capture and QA after git commits             |
| `ctx system check-task-completion`| PostToolUse (`apply_patch\|Edit\|Write`) | Detect silently completed tasks after a file edit          |
| `ctx system check-context-size`   | UserPromptSubmit                        | Nudge context assessment as sessions grow                  |
| `ctx system check-ceremony`       | UserPromptSubmit                        | Nudge `$ctx-remember` and `$ctx-wrap-up` adoption          |
| `ctx system check-persistence`    | UserPromptSubmit                        | Remind to persist learnings/decisions                      |
| `ctx system check-journal`        | UserPromptSubmit                        | Remind to import/enrich journal entries                    |
| `ctx system check-reminder`       | UserPromptSubmit                        | Relay pending reminders                                    |
| `ctx system check-version`        | UserPromptSubmit                        | Warn on version drift and an old encryption key            |
| `ctx system check-resource`       | UserPromptSubmit                        | Warn when memory/swap/disk/load hit DANGER level           |
| `ctx system check-knowledge`      | UserPromptSubmit                        | Nudge when knowledge files grow large                      |
| `ctx system check-map-staleness`  | UserPromptSubmit                        | Nudge when ARCHITECTURE.md is stale                        |
| `ctx system check-memory-drift`   | UserPromptSubmit                        | Nudge when auto-memory drifts from `.context/`             |
| `ctx system check-freshness`      | UserPromptSubmit                        | Warn when technology-dependent constants go unreviewed     |
| `ctx system check-skill-discovery`| UserPromptSubmit                        | One-shot mid-session tip surfacing easy-to-forget skills   |
| `ctx system heartbeat`            | UserPromptSubmit                        | Session-alive signal with prompt count metadata            |
| `ctx system session-event --type end --caller codex` | SessionEnd (`timeout: 3`) | Detach `ctx journal import --all --yes` into `.context/journal/` |

Differences from the Claude Code manifest, and why:

| Claude Code                          | Codex                               | Reason                                                        |
|--------------------------------------|-------------------------------------|---------------------------------------------------------------|
| `PreToolUse` `.*` runs `ctx agent`   | `SessionStart` runs `ctx agent`     | Codex ignores plain text on `PreToolUse`; `SessionStart` stdout becomes developer context and re-fires on `compact` |
| `EnterPlanMode` matcher              | `update_plan` matcher               | Codex's planning tool is `update_plan`                        |
| `Edit` / `Write` matchers            | `apply_patch\|Edit\|Write`          | Codex file edits are `apply_patch`; the aliases keep parity   |
| `${CLAUDE_PROJECT_DIR}` anchor       | `$(git rev-parse --show-toplevel)`  | Codex exposes no project-dir variable to hooks                |
| `SessionEnd` has no timeout          | `timeout: 3`                        | Codex caps `SessionEnd` hooks at 3 seconds                    |

Not wired: `PermissionRequest`, `PreCompact`, `PostCompact`,
`SubagentStart`, `SubagentStop`, `Stop`. None carries a `ctx` behavior
today (`PreCompact`/`PostCompact` cannot return additional context;
`Stop` requires JSON-only output).

<!-- drift-check: ls internal/assets/codex/skills/ | wc -l -->
<!-- drift-check: diff <(comm -13 <(ls internal/assets/codex/skills/ | sort) <(ls internal/assets/claude/skills/ | sort)) <(sed -n '/### Codex Skills/,/### Codex Journal Import/p' docs/operations/integrations.md | grep -oP '`\Kctx-[a-z-]+(?=`)' | sort -u) -->
### Codex Skills

`internal/assets/codex/skills/` is generated from the Claude Code skills
by `hack/sync-codex-skills.sh`, which strips the Claude-only
`allowed-tools:` frontmatter key and omits the skills whose body only
makes sense inside Claude Code:

| Excluded skill            | Why                                    |
|---------------------------|----------------------------------------|
| `ctx-permission-sanitize` | Audits `.claude/settings.local.json`   |
| `ctx-plan-import`         | Imports `~/.claude/plans/`             |
| `ctx-dream`               | Headless `claude -p` cron + guard script |
| `ctx-skill-create`        | Authors Claude Code skills and plugins |

Everything else in the [Agent Skills](#agent-skills) list above is
available in Codex under the same name with a `$` prefix. `make
check-codex-skills` fails when the generated tree is stale; `make
sync-codex-skills` regenerates it (`make build` runs the sync).

The generator also cuts a `SKILL.md` over 22,000 bytes at the last
`## ` heading outside a code fence that keeps it within that size: the
rest moves to `references/extended.md`, and `SKILL.md` ends with an
`## Extended Reference` pointer to it. Antigravity reads the same
`.agents/skills/` and caps a skill body at 24,000 bytes.

### Codex Journal Import

`ctx journal import` scans `$CODEX_HOME/sessions/YYYY/MM/DD/rollout-*.jsonl`
(default `~/.codex/sessions`), matches rollouts to the current project by
the session's working directory, and imports them with the tool id
`codex`. Codex-injected user items (`<environment_context>`,
`<user_instructions>`, skill and permission preambles) are filtered out;
a rollout with no real user message is skipped. A sub-agent rollout (a
spawned or review thread, for example) is skipped too, as Claude Code's
`subagents/` transcripts are; a forked rollout is imported under its own
session ID. Filter with `ctx journal source --tool codex`.

### Local Plugin Development

Codex caches plugins by version, like Claude Code. Bump `VERSION` and run
`make sync-version`: it updates
`internal/assets/codex/.codex-plugin/plugin.json` and
`.agents/plugins/marketplace.json` together with the Claude manifests
(`make check-version-sync` fails if any of them disagree). Then re-run
`codex plugin add ctx@activememory-ctx` and start a new session.

### Troubleshooting

| Issue                              | Solution                                                                                                  |
|------------------------------------|-----------------------------------------------------------------------------------------------------------|
| Nothing fires                      | Run `/hooks` in `codex` and trust the `ctx` entries                                                        |
| Project-local hooks ignored        | Trust the project: `[projects."<abs path>"] trust_level = "trusted"` in `~/.codex/config.toml`            |
| Every nudge appears twice          | Plugin and `.codex/hooks.json` both active; remove one (`codex plugin remove ctx@activememory-ctx`)       |
| `SessionEnd` timeout               | Stale hook manifest still runs the foreground import; refresh with `ctx setup codex --write` or reinstall the plugin |
| No Codex sessions in the journal   | Check `$CODEX_HOME`; rollouts match by working directory                                                  |

---

## Cursor IDE

Cursor can use context files through its system prompt or by reading 
files directly.

### Setup

```bash
# Generate Cursor configuration
ctx setup cursor

# Initialize context
ctx init --minimal
```

### Configuration

Add to Cursor settings (`.cursor/settings.json`):

```text
// split to multiple lines for readability
{
  "ai.systemPrompt": "Read .context/TASKS.md and 
  .context/CONVENTIONS.md before responding. 
  Follow rules in .context/CONSTITUTION.md.",
}
```

### Usage

1. Open your project in Cursor
2. Context files are available in the file tree
3. Reference them in prompts: 
   "Check .context/DECISIONS.md for our approach to..."

### Manual Context Injection

For more control, paste context directly:

```bash
# Get AI-ready packet
ctx agent --budget 4000 | pbcopy  # macOS
ctx agent --budget 4000 | xclip  # Linux
```

Paste into Cursor's chat.

---

## Aider

Aider works well with context files through its `--read` flag.

### Setup

```bash
# Generate Aider configuration
ctx setup aider

# Initialize context
ctx init
```

### Configuration

Create `.aider.conf.yml`:

```yaml
read:
  - .context/CONSTITUTION.md
  - .context/TASKS.md
  - .context/CONVENTIONS.md
  - .context/DECISIONS.md
```

### Usage

```bash
# Start Aider (reads context files automatically)
aider

# Or specify files explicitly
aider --read .context/TASKS.md --read .context/CONVENTIONS.md
```

### With Watch Mode

Run `ctx watch` alongside Aider to capture context updates:

```bash
# Terminal 1: Run Aider
aider 2>&1 | tee /tmp/aider.log

# Terminal 2: Watch for context updates
ctx watch --log /tmp/aider.log
```

---

## GitHub Copilot

GitHub Copilot integrates with `ctx` at three levels: an automated
instructions file, a VS Code Chat extension, and manual patterns.

### Setup

```bash
# Initialize context
ctx init

# Generate .github/copilot-instructions.md
ctx setup copilot --write
```

The `--write` flag writes a `ctx` block into
`.github/copilot-instructions.md`, the repository instructions file
Copilot reads. The block points Copilot to `AGENTS.md`, where the `ctx`
instructions live, and adds only Copilot-specific guidance: session
summaries and the `ctx` MCP tools. Copilot Chat on github.com and in
Visual Studio, JetBrains IDEs, Eclipse and Xcode reads only this file,
so the pointer is how it finds the `ctx` instructions. The command
writes `AGENTS.md` first, the same way `ctx setup agents --write` does,
so the file the pointer names exists even in a project an earlier `ctx`
set up; an outdated block there is left alone with a notice that names
`ctx init --merge`.

When the file is new, the command also creates `.context/sessions/`
and `.vscode/mcp.json`. An existing file without the block gets it
appended, and a file that already has it is left alone.

### VS Code Chat Extension (`@ctx`)

The **`ctx` VS Code extension** adds a `@ctx` chat participant to
GitHub Copilot Chat: 25 commands that run the `ctx` CLI, 9 that run a
canonical `ctx` skill through the chat model (brainstorm, spec, next,
wrap-up, ...), and a reminder status-bar indicator.

!!! tip "Full guide: [`ctx` for VS Code](../home/vscode.md)"
    The home-page guide covers daily workflows, the full command list,
    natural-language routing, auto-bootstrap of the `ctx` CLI, troubleshooting,
    and "Verify It Works." This subsection is the install-and-pointers
    overview; the dedicated page is the authoritative reference.

#### Installation

The extension ships to the [VS Code Marketplace](https://marketplace.visualstudio.com/items?itemName=activememory.ctx-context)
under publisher `activememory` (display name: *`ctx`: Persistent Context
for AI*). Install via the Extensions view or `code --install-extension`.

To build from source instead (requires Node.js 20+):

```bash
cd editors/vscode
npm ci
npm run build
npx @vscode/vsce package
code --install-extension ctx-context-<version>.vsix
```

Reload VS Code. Type `@ctx` in Copilot Chat to verify.

#### What Gets Created

| File | Purpose |
|------|---------|
| `.context/` | Project-local context directory (created by `ctx init`, not by the extension) |
| `.github/copilot-instructions.md` | Repository instructions Copilot reads natively; written by `@ctx /init` (`ctx setup copilot --write`) |

The extension itself lives in VS Code's extension storage; no project
files beyond `.context/` and the Copilot instructions are added.

#### How It Works

- **CLI-backed commands** run the `ctx` CLI (no shell) and render its output; a non-zero exit is shown as a failure with the CLI's message.
- **Skill-backed commands** hand the chat model the canonical `ctx-<name>` skill (bundled from `internal/assets/claude/skills/`), `ctx agent` output, and any `#file` attachments. The model proposes commands and edits; it cannot run them.
- **Session events:** activation and deactivation fire `ctx system session-event`.
- **Status-bar reminder:** a `$(bell) ctx` indicator shows while `ctx remind list` has entries, refreshed on `.context/` changes and every 5 minutes.
- **Natural language:** plain English after `@ctx` is routed to a read-only command.
- **Auto-bootstrap:** the extension runs an absolute `ctx.executablePath` if one is set, otherwise the first `ctx` in PATH's absolute directories, as long as it reports a dev build or at least the extension's version (an older one is skipped with a warning); otherwise it uses its cached copy or downloads the correct platform binary of the release tagged with the extension's version (never the latest release) from GitHub Releases, checks it against the `.sha256` file published with it, and caches it under a name that carries the version.

#### Configuration

| Setting              | Default      | Description                                                      |
|----------------------|--------------|------------------------------------------------------------------|
| `ctx.executablePath` | `""` (empty) | Absolute path to the `ctx` executable. When empty (or not absolute), the extension uses the first `ctx` (`ctx.exe` on Windows) in the absolute PATH directories, then its own downloaded copy, skipping a ctx older than the extension (a dev build always runs). The workspace folder is never searched. Read from user or remote settings only: workspace settings cannot choose the binary. |

### Session Persistence

`ctx init` creates a `.context/sessions/` directory for storing
session data from non-Claude tools. The Markdown session parser scans
this directory during `ctx journal`, enabling session history for
Copilot and other tools.

### Manual Patterns

These patterns work without the extension, using Copilot's built-in
file awareness:

**Pattern 1: Keep context files open**

Open `.context/CONVENTIONS.md` in a split pane. Copilot will reference it.

**Pattern 2: Reference in comments**

```typescript
// See .context/CONVENTIONS.md for naming patterns
// Following decision in .context/DECISIONS.md: Use PostgreSQL

function getUserById(id: string) {
  // Copilot now has context
}
```

**Pattern 3: Paste context into Copilot Chat**

```bash
ctx agent --budget 2000
```

Paste output into Copilot Chat for context-aware responses.

---

## OpenCode

OpenCode is a terminal-first AI coding agent. `ctx` integrates via
a thin lifecycle plugin, MCP server, and `AGENTS.md` instructions.

### Setup

```bash
# Generate OpenCode plugin, global MCP config, skills, and AGENTS.md
ctx setup opencode --write

# Initialize context
ctx init
```

### What Gets Created

| File | Purpose |
|------|---------|
| `.opencode/plugins/ctx.ts` | Lifecycle plugin (hooks to `ctx system`) |
| `~/.config/opencode/opencode.json` | Global MCP server registration (or `$OPENCODE_HOME/opencode.json`) |
| `AGENTS.md` | Agent instructions (read natively) |
| `.opencode/skills/ctx-*/SKILL.md` | `ctx` skills |

### How It Works

The plugin wires OpenCode lifecycle events to `ctx system`:

- **Session start**: warms `ctx` state (bootstrap + agent packet) so MCP queries are fast on first use. OpenCode 1 does this in the background when the session is created. OpenCode 2 does it on the session's first prompt: it runs `ctx system bootstrap` before the first model request, stores the output as a session instruction entry, then warms the agent packet in the background.
- **After a shell `git commit`**: runs `ctx system post-commit`.
- **After an edit/write/patch**: runs `ctx system check-task-completion`.
- **Session idle**: runs persistence and task-completion checks (silent: output is discarded, not surfaced to the TUI).
- **Compaction**: the agent keeps breadcrumbs back to `.context/`. OpenCode 1 adds `ctx system bootstrap` output and the `ctx agent --budget 4000` packet to each compaction context. OpenCode 2 needs no compaction hook: the instruction entry stored on the first prompt survives compaction and tells the agent to run `ctx agent`. The packet carries the newest handover only when `.ctxrc` sets `agent_include_handover: true`; `/ctx-remember` reads it in full.

OpenCode 2 cannot load OpenCode 1 plugins, so setup detects the
installed major version with `opencode --version` and deploys the
matching plugin. The MCP entry is the same for both. Set
`CTX_OPENCODE_MAJOR=1` or `2` to override detection. See
[`ctx` for OpenCode](../home/opencode.md#opencode-1-and-opencode-2).

The plugin is a single file with no runtime dependencies; no `bun install`
needed. OpenCode loads it automatically on launch.

### Context Updates

```bash
# Get AI-optimized context packet
ctx agent

# Check context health
ctx status
```

---

## Pi

Pi (earendil-works/pi, pi.dev) is a self-extensible coding-agent CLI.
By design it has no built-in MCP, so `ctx` integrates via a thin
TypeScript extension, Agent-Skills-standard skills, and `AGENTS.md`
instructions. All logic stays in the `ctx` binary via `ctx system`
subcommands.

### Setup

```bash
# Generate Pi extension, skills, and AGENTS.md
ctx setup pi --write

# Initialize context
ctx init
```

### What Gets Created

| File | Purpose |
|------|---------|
| `.pi/extensions/ctx.ts` | Lifecycle extension (hooks to `ctx system`) |
| `AGENTS.md` | Agent instructions (read natively) |
| `.pi/skills/ctx-*/SKILL.md` | `ctx` skills (invoke as `/skill:ctx-*`) |

Project-local `.pi/` files load only after the project is trusted;
the first `pi` launch in a new project prompts for trust.

### How It Works

The extension wires Pi lifecycle events to `ctx system`:

- **`session_start`**: warms the ctx agent packet off the prompt path.
- **`before_agent_start`**: injects the packet as a persistent message
  when no ctx message exists in the live context (summary + kept tail
  + post-compaction entries): fresh sessions inject on the first turn,
  and a packet folded into the compaction summary is re-injected as a
  breadcrumb into `.context/`.
- **`tool_result` (bash, on `git commit`, not `isError`)**: runs
  `ctx system post-commit`.
- **`tool_result` (edit/write, not `isError`)**: runs
  `ctx system check-task-completion`.
- **`agent_settled`**: runs `ctx system check-persistence`.

The extension is a single file with no runtime dependencies; no
`npm install` needed. Pi loads it automatically on launch.

---

## Microsoft FreeHand

Microsoft FreeHand ([`microsoft/FreeHand`](https://github.com/microsoft/FreeHand),
spelled "Freehand" upstream, PyPI `freehand-ai`; tested with 0.1.3) is a
minimal-prompt, `bash`-centric agent harness spanning Terminal TUI,
`freehand web`, FreeHand Desktop, and headless (`-p`) modes. Because
FreeHand forbids repository-defined hooks and MCP servers for security and
already runs CLI tools directly in `bash`, `ctx` integrates via
`AGENTS.md`, `.freehand/skills/` slash commands, a single user-global
`post_turn` hook in `$FREEHAND_HOME/config.json`, and a native session
parser.

!!! tip "Full Guide: [FreeHand](../home/freehand.md)"
    The home-page guide covers read-only status detection, folder trust,
    deliberate omissions (no MCP entry or `pre_bash` blocking hooks),
    journal import fidelity, and troubleshooting.

### Setup

```bash
# Inspect FreeHand state (binary on PATH, post_turn hook, folder trust)
ctx setup freehand

# Configure ~/.freehand/config.json post_turn hook, skills, and AGENTS.md
ctx setup freehand --write

# Initialize context
ctx init
```

### What Gets Created

| File | Purpose |
|------|---------|
| `$FREEHAND_HOME/config.json` | User-global `hooks.post_turn` entry (default `~/.freehand/config.json`) invoking `'/abs/path/to/ctx' system freehand-post-turn` (the path is double-quoted on Windows; `timeout_s: 5`) |
| `AGENTS.md` | Agent instructions (`<!-- ctx:agents -->`), loaded into `<project_instructions>` in trusted repositories (avoids FreeHand's first-match `AGENTS.md` vs `CLAUDE.md` skip) |
| `.freehand/skills/ctx-*/SKILL.md` | FreeHand project skills tree (with `references/`), exposed as `/ctx-*` slash commands in trusted repositories |

FreeHand loads `AGENTS.md` and discovers `.freehand/skills/` only after you
approve folder trust for the repository (`projects.<path> = "trusted"` in
`$FREEHAND_HOME/config.json`). `ctx` inspects trust status without editing
it.

### How It Works

- **Surfaces**: works across Terminal TUI, `freehand web`, FreeHand Desktop
  (setup records the absolute path of the `ctx` on your `PATH`, which
  works even under macOS GUI minimal `PATH`), and headless
  (`freehand -p`) runs.
- **Instructions and skills**: in trusted repositories, FreeHand loads
  `AGENTS.md` into `<project_instructions>` on session start and exposes
  `.freehand/skills/ctx-*/SKILL.md` as `/ctx-*` slash commands (folder trust
  gates both). `ctx` deploys from the same embedded Agent Skills mirror as
  Codex (omitting the four Claude Code-only skills) and skips foreign
  user-authored skills without overwriting them.
- **Global `post_turn` hook**: after every completed interactive turn,
  FreeHand pipes hook JSON to `ctx system freehand-post-turn`. The handler resolves
  worktree sessions via `$FREEHAND_HOME/sessions/<id>/session.json`
  `project` so journals import into the main repository (not the
  temporary worktree), walks upward for `<repoRoot>/.context/`, exits `0`
  immediately without spawning a child process in non-`ctx` repositories
  or when the session has no `log/journal.jsonl`, and otherwise spawns a
  detached background `ctx system freehand-post-turn --session-id <id>` worker
  anchored to `<repoRoot>`. The worker imports only that session,
  incrementally (locked and hand-edited entries are left as they are),
  and reads no other session or tool. This archives command outputs
  (`log/outputs/tNNN_cK.txt`) in `.context/journal/` ahead of any later
  manual `freehand gc` run (which prunes outputs of sessions idle for 30+
  days by default via `--days 30`).
- **Intentional omissions**: no `mcp_servers.ctx` entry (direct `ctx` CLI
  calls in `bash` are faster than `freehand mcp call` subprocesses) and no
  `pre_bash` blocking hooks or runtime nudge injection (FreeHand discards
  observational hook stdout/stderr by design).

### FreeHand Journal Import

`ctx journal import` scans
`$FREEHAND_HOME/sessions/<id>/log/journal.jsonl` (default
`~/.freehand/sessions/`, excluding `trash/`), resolves worktree `project`
paths from `session.json`, uses the unique hex suffix after the last `-`
as the journal filename short ID (preventing same-day collisions), reads
headless `freehand -p` task prompts from `<session>/task.md` when
`journal.jsonl` carries no opening `user` event, applies `rewind`
rollbacks, strips the leading `<context>...</context>` prefix on every
user message, attaches bounded `log/outputs/tNNN_cK.txt` output (resolving
symlinked or moved `$FREEHAND_HOME` output paths safely by basename inside
`<session>/log/outputs/` and falling back cleanly if manual `freehand gc`
reclaimed the file), preserves `transcript_edit` notes, and flags `bash`
errors, `transcript_revert` failures, and `turn_end` API errors. Headless
`freehand -p` runs and interrupted or failed last turns do not fire
`post_turn`; they are captured by the session's next completed turn, a
manual `ctx journal import --all` or `ctx journal import <session-id>`, or
a Claude Code or Codex session-end import in the same repository. Filter
with `ctx journal source --tool freehand`.

---

## Windsurf IDE

Windsurf supports custom instructions and file-based context.

### Setup

```bash
# Generate Windsurf configuration
ctx setup windsurf

# Initialize context
ctx init
```

### Configuration

Add to Windsurf settings:

```text
// Split to multiple lines for readability
{
  "ai.customInstructions": "Always read .context/CONSTITUTION.md first. 
  Check .context/TASKS.md for current work. 
  Follow patterns in .context/CONVENTIONS.md."
}
```

### Usage

Context files appear in the file tree. Reference them when chatting:

* "What's in our task list?" → AI reads `.context/TASKS.md`
* "What convention do we use for naming?" → AI reads `.context/CONVENTIONS.md`

---

## Generic Integration

For any AI tool that can read files, use these patterns:

### Manual Context Loading

```bash
# Get full context
ctx load

# Get AI-optimized packet
ctx agent --budget 8000

# Get specific file
cat .context/TASKS.md
```

### Gemini CLI

Gemini CLI loads `GEMINI.md` and reads `AGENTS.md` only when
`context.fileName` lists it. To give it the instructions `ctx init`
writes, add this to the project's `.gemini/settings.json` (`ctx` writes
neither file):

```json
{ "context": { "fileName": ["AGENTS.md", "GEMINI.md"] } }
```

### System Prompt Template

```
You are working on a project with persistent context in .context/

Before responding:
1. Read .context/CONSTITUTION.md - NEVER violate these rules
2. Check .context/TASKS.md for current work
3. Follow .context/CONVENTIONS.md patterns
4. Reference .context/DECISIONS.md for architectural choices

When you learn something new, note it for .context/LEARNINGS.md
When you make a decision, document it for .context/DECISIONS.md
```

### Automated Updates

If your AI tool outputs to a log, use `ctx watch`:

```bash
# Watch log file for context-update commands
your-ai-tool 2>&1 | tee /tmp/ai.log &
ctx watch --log /tmp/ai.log
```

The AI can emit updates like:

```xml
<context-update type="complete">implement caching</context-update>
<context-update type="learning"
  context="Implementing caching layer"
  lesson="Important thing learned today"
  application="Apply this insight going forward"
>Caching Insight</context-update>
```

---

## Context Update Commands

The `ctx watch` command parses update commands from AI output. Use this format:

```text
<context-update type="TYPE" [attributes]>Content</context-update>
```

### Supported Types

| Type         | Target File    | Required Attributes                           |
|--------------|----------------|-----------------------------------------------|
| `task`       | TASKS.md       | None                                          |
| `decision`   | DECISIONS.md   | `context`, `rationale`, `consequence`         |
| `learning`   | LEARNINGS.md   | `context`, `lesson`, `application`            |
| `convention` | CONVENTIONS.md | None                                          |
| `complete`   | TASKS.md       | None                                          |

### Simple Format (Tasks, Conventions, Complete)

```xml
<context-update type="task">Implement rate limiting</context-update>
<context-update type="convention">Use kebab-case for files</context-update>
<context-update type="complete">rate limiting</context-update>
```

### Structured Format (*Learnings, Decisions*)

Learnings and decisions support structured attributes for better documentation:

**Learning with full structure**:

```xml
<context-update type="learning"
  context="Debugging Claude Code hooks"
  lesson="Hooks receive JSON via stdin, not environment variables"
  application="Parse JSON stdin with the host language (Go, Python, etc.): no jq needed"
>Hook Input Format</context-update>
```

**Decision with full structure**:

```xml
<context-update type="decision"
  context="Need a caching layer for API responses"
  rationale="Redis is fast, well-supported, and team has experience"
  consequence="Must provision Redis infrastructure; team training on Redis patterns"
>Use Redis for caching</context-update>
```

Learnings require: `context`, `lesson`, `application` attributes.
Decisions require: `context`, `rationale`, `consequence` attributes.
Updates missing required attributes are rejected with an error.

## Further Reading

* [Skills That Fight the Platform](../blog/2026-02-04-skills-that-fight-the-platform.md): 
  Common pitfalls in skill design that work against the host tool
* [The Anatomy of a Skill That Works](../blog/2026-02-07-the-anatomy-of-a-skill-that-works.md):
  What makes a skill reliable: the E/A/R framework and quality gates
