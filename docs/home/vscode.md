---
#   /    ctx:                         https://ctx.ist
# ,'`./    do you remember?
# `.,'\
#   \    Copyright 2026-present Context contributors.
#                 SPDX-License-Identifier: Apache-2.0

title: "ctx for VS Code"
icon: lucide/code-2
---

![ctx](../images/ctx-banner.png)

## The Problem

Every Copilot Chat session in VS Code starts from zero. You re-explain
what you were doing, the AI repeats yesterday's mistakes, and decisions
you spent an hour reasoning through last week get rediscovered instead
of remembered.

**Without `ctx`:**

```
@workspace add the validation middleware we discussed

I don't have context about previous discussions. Could you describe
what validation middleware you're referring to?
```

**With `ctx`:**

```
@ctx Do you remember?

Last session (2026-05-09): you decided on Zod schemas at the route level
(DECISIONS.md #12). Pattern lives in CONVENTIONS.md. Open task: wire
the auth middleware into the new /admin routes (TASKS.md, in-progress).
The reference implementation is src/middleware/auth.ts.
```

That's the whole pitch: **your AI remembers**, right inside the IDE you
already work in.

## Setup

Install the extension and the `ctx` binary, then `ctx init` your project:

1. **Install the extension** from the
   [VS Code Marketplace](https://marketplace.visualstudio.com/items?itemName=activememory.ctx-context)
   (publisher: `activememory`, display name: *`ctx`: Persistent Context
   for AI*). Or build from source (see
   [editors/vscode/README.md](https://github.com/ActiveMemory/ctx/blob/main/editors/vscode/README.md#development)).
2. **Install the `ctx` CLI** if you haven't already
   ([installation docs](getting-started.md#installation)). If you skip
   this step, the extension will auto-download the right binary for
   your platform on first use (see [Auto-Bootstrap](#auto-bootstrap)
   below).
3. **From your project root**, run:

   ```bash
   ctx init
   ```

4. **Open Copilot Chat** in VS Code and type `@ctx /init` to verify
   the extension can reach the CLI.

### What Gets Created

| File | Purpose |
|------|---------|
| `.context/` | Project-local context directory (created by `ctx init`) |
| `.github/copilot-instructions.md` | Repository instructions Copilot reads natively; written by `@ctx /init` (`ctx setup copilot --write`) |

The extension itself lives in VS Code's extension storage. No project
files are added beyond `.context/` and the Copilot instructions.

## How You Use It

Type `@ctx` in the Copilot Chat view to invoke the chat participant.
Then either:

- **Use a slash command:** `@ctx /status`, `@ctx /wrap-up`, etc. There
  are 34 commands; the most common ones live in the [Slash Commands](#slash-commands)
  table below.
- **Use natural language:** `@ctx what should I work on?` routes to
  `/next`; `@ctx time to wrap up` routes to `/wrap-up`. See
  [Natural Language](#natural-language).

The extension shows context-aware follow-up suggestions after each
command. For example, after `/init` you'll see "Show context status"
or "What should I work on next?"

## What Happens Automatically

The extension does a few things in the background; no user action
needed.

| Trigger | What fires |
|---------|------------|
| **Extension activate** | `ctx system session-event --type start` |
| **`/init` succeeds** | The same session start (activation found no `.context/` yet) |
| **`.context/` file change, and every 5 minutes** | Refreshes the reminder status bar from `ctx remind list` (read-only) |
| **Extension deactivate** | `ctx system session-event --type end` in each folder that got a session start |

### Status Bar

A `$(bell) ctx` indicator appears in the status bar while `ctx remind
list` has pending reminders, and hides itself when the list is empty.

## Slash Commands

The extension surfaces 34 commands. 25 run the `ctx` CLI and render its
output; a command that exits non-zero is shown as a failure with the
CLI's own message. 9 run a canonical `ctx` skill through the chat model.
The most commonly used:

### Core Context

| Command | When to use |
|---------|-------------|
| `/init` | Initialize a `.context/` directory and the Copilot instructions |
| `/status` | Token estimate, file count, what's recent |
| `/agent` | Print AI-ready context packet |
| `/drift` | Detect stale paths, missing files, dead references |
| `/recall` | Browse prior AI session history (`ctx journal source`) |
| `/add` | Add a task, decision, learning, or convention (provenance is filled in) |
| `/decision`, `/learning` | List recorded decisions or learnings |

### Skill-Backed Workflows

Each runs the `ctx-<name>` skill, grounded in `ctx agent` output and any
file you attach with `#file` (128 KiB in total per request; past that a
file is cut, and the reply says so). The model proposes commands and
edits and gives you the exact `@ctx` or `ctx` command to run; it never
claims to have run anything.

| Command | When to use |
|---------|-------------|
| `/remember` | Structured readback (trigger: "Do you remember?") |
| `/next` | Pick what to work on next |
| `/brainstorm` | Turn a vague idea into a validated design (multi-turn) |
| `/spec` | Draft a feature spec |
| `/implement` | Work through a plan step by step (attach it with `#file`) |
| `/reflect` | Surface what is worth persisting |
| `/wrap-up` | End-of-session review; proposes entries to persist |
| `/blog`, `/consolidate` | Draft a post; propose merges of overlapping entries |

Full list is in
[editors/vscode/README.md](https://github.com/ActiveMemory/ctx/blob/main/editors/vscode/README.md#slash-commands).

## Natural Language

Plain English after `@ctx` is routed to a read-only command:

- "Do you remember?" → `/remember`
- "What should I work on next?" → `/next`
- "Time to wrap up" → `/wrap-up`
- "Show me the status" → `/status`
- "Check for drift" → `/drift`

A keyword match never changes your context. If the phrase doesn't match,
the extension lists its commands.

## Auto-Bootstrap

The extension runs an absolute `ctx.executablePath` if one is set,
otherwise the first `ctx` in PATH's absolute directories. It runs a `ctx`
only if `ctx --version` reports a dev build or a release no older than
the extension itself: each release ships the CLI and the extension with
one version number, and an older CLI rejects commands and flags the
extension sends. An older `ctx` is skipped with a warning that names
both versions, shown once per binary and version. If that `ctx` does not
run or is too old, the extension uses its cached copy or auto-downloads
the right binary:

1. Detects OS and architecture (darwin / linux / windows, amd64 / arm64).
2. Downloads the binary of the release tagged with the extension's
   version (`v<version>`) from
   [GitHub Releases](https://github.com/ActiveMemory/ctx/releases), never
   the latest release, and checks it against the `.sha256` file published
   with it; a missing or mismatched checksum stops the install, and a
   release that is not published yet is named in the error.
3. Caches it in VS Code's global storage directory, under a name that
   carries the version.

Later sessions reuse the cached binary; an extension update downloads
its own release and never runs an older copy. To use another `ctx`, set
`ctx.executablePath` to the binary's absolute path in your VS Code user
settings (remote settings in a remote window); a workspace's
`.vscode/settings.json` cannot set it. That `ctx`, too, must be a dev
build or at least the extension's version.

## Prerequisites

- **VS Code 1.93+**
- **[GitHub Copilot Chat](https://marketplace.visualstudio.com/items?itemName=GitHub.copilot-chat)** extension
- **`ctx` CLI** of the extension's version or later (or a dev build) in
  an absolute PATH directory, or let the extension auto-download it
- **A trusted workspace**: `@ctx` runs `ctx` (and `git` for `/add`) in
  the workspace folder, so VS Code keeps the extension disabled in
  Restricted Mode

## Configuration

| Setting | Default | Description |
|---------|---------|-------------|
| `ctx.executablePath` | `""` (empty) | Absolute path to the `ctx` executable. When empty (or not absolute), the extension uses the first `ctx` (`ctx.exe` on Windows) in the absolute PATH directories, then its own downloaded copy, skipping a ctx older than the extension (a dev build always runs). The workspace folder is never searched. Read from user or remote settings only: workspace settings cannot choose the binary. |

## Refreshing the Integration

The extension updates through the VS Code Marketplace like any other
extension; install new versions via the Extensions view. The extension
needs a **`ctx` CLI** of its own version or later (or a dev build): when
the extension updates, update a `ctx` on your PATH via your package
manager, or let the auto-bootstrap download the release that matches
the extension.

Unlike the OpenCode integration, there is **no `ctx setup` step** for
VS Code. The extension carries its own runtime; `ctx`'s role is only to
provide the CLI it shells out to.

## Troubleshooting

| Symptom | Cause | Fix |
|---------|-------|-----|
| `@ctx` participant doesn't appear in Copilot Chat | Copilot Chat not installed or not signed in | Install [GitHub Copilot Chat](https://marketplace.visualstudio.com/items?itemName=GitHub.copilot-chat) and ensure you're signed in to a Copilot-eligible account |
| `@ctx` participant is missing in one folder only | The folder is open in Restricted Mode (not trusted) | Trust the folder from the Restricted Mode banner, or run **Workspaces: Manage Workspace Trust** |
| A warning says `@ctx` is not using a `ctx` and names its version | That `ctx` is older than the extension, so it would reject commands and flags `@ctx` sends; the extension uses its own download of the matching release instead | Update `ctx` to the extension's version or later, or clear `ctx.executablePath` in your user settings to rely on the download |
| `@ctx` replies "No usable ctx CLI, and auto-install failed" | No `ctx` runs: `ctx.executablePath` is an absolute path that does not run or is older than the extension (PATH is then not searched), or, without one, PATH's absolute directories have no `ctx` or the first one does not run or is older than the extension; and the download failed (offline, proxy, the release of the extension's version not published yet, a missing or mismatched `.sha256` checksum, or a stalled or dropped download) | If `ctx.executablePath` is set, correct or clear it in your user settings. Otherwise install `ctx` of the extension's version or later into a directory on PATH: the release tagged `v<extension version>` on [Releases](https://github.com/ActiveMemory/ctx/releases) (the reply links it and gives its `go install ...@v<version>` command), or a build from source: `make build` in a ctx checkout, which stamps VERSION, or `go install github.com/ActiveMemory/ctx/cmd/ctx@main`, a dev build (the reply names both; until that release is published, only these work). An older release is skipped again, so do not install the latest release when it is older than the extension. Or set `ctx.executablePath` to its absolute path in your user settings. Then ask `@ctx` again; restart VS Code after a PATH change |
| Status-bar reminder never appears | `.context/` doesn't exist, or no reminders are pending | Run `ctx init` from your project root, then add one with `@ctx /remind <text>` |
| Commands run but nothing is captured to `.context/` | Workspace folder missing or `.context/` outside the open folder | Make sure your project root (the one with `.context/`) is the workspace root, not a subdirectory of it |

## Verify It Works

Open Copilot Chat and ask:

```
@ctx Do you remember?
```

You should see a structured readback citing specific tasks, decisions,
and recent session topics. If you instead see "I don't have memory" or
"Let me check," something went wrong: confirm the CLI is reachable
(`@ctx /doctor`) and `.context/` has files in it.

## What's Next

- [Your First Session](first-session.md): step-by-step walkthrough from
  `ctx init` to verified recall.
- [Common Workflows](common-workflows.md): day-to-day commands for
  tracking context, checking health, and browsing history.
- [Context Files](context-files.md): what lives in `.context/` and how
  each file is used.
- [Setup across AI Tools](../recipes/multi-tool-setup.md): wiring `ctx`
  for Claude Code, OpenCode, Cursor, Aider, Copilot, or Windsurf
  alongside VS Code.
