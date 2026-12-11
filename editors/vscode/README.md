```text
#   /    ctx:                         https://ctx.ist
# ,'`./    do you remember?
# `.,'\
#   \    Copyright 2026-present Context contributors.
#                 SPDX-License-Identifier: Apache-2.0
```

## `ctx`: VS Code Chat Extension

A VS Code Chat Participant that brings [ctx](https://ctx.ist) (persistent
project context for AI coding sessions) directly into GitHub Copilot Chat.

Type `@ctx` in the Chat view for 34 slash commands: 25 run the ctx CLI,
and 9 run a canonical ctx skill (brainstorm, spec, next, wrap-up, ...)
through the chat model, grounded in live ctx output.

## Quick Start

1. Install the extension (or build from source; see [Development](#development))
2. Open a project in VS Code
3. Open Copilot Chat and type `@ctx /init`

The extension auto-downloads the ctx CLI binary if the first ctx on your
PATH is missing or older than the extension (a dev build always runs).

## Slash Commands

### CLI-Backed

Each runs the `ctx` command shown and renders its output. A command that
exits non-zero is shown as a failure with the CLI's own message, never
as a normal result.

| Command | Runs |
|---------|------|
| `/init` | `ctx init --caller vscode`, then `ctx setup copilot --write` |
| `/status` | `ctx status` |
| `/agent [--budget N]` | `ctx agent` |
| `/drift` | `ctx drift` |
| `/recall [--limit N]`, `/recall show <id>` | `ctx journal source` |
| `/setup [tool] [preview]` | `ctx setup <tool> --write` (default tool: `copilot`) |
| `/add <type> <text> [flags]` | `ctx task\|decision\|learning\|convention add` |
| `/decision` | `ctx index .context/DECISIONS.md` |
| `/learning` | `ctx index .context/LEARNINGS.md` |
| `/load` | `ctx load` |
| `/compact` | `ctx compact` |
| `/sync` | `ctx sync` |
| `/task complete <ref>\|archive\|snapshot [name]` | `ctx task ...` |
| `/remind [add\|list\|dismiss]` | `ctx remind ...` |
| `/pad [add\|show\|rm\|edit\|mv\|resolve\|import\|export\|merge]` | `ctx pad ...` |
| `/notify test`, `/notify <message> --event <name>` | `ctx hook notify ...` |
| `/system resources\|stats\|bootstrap\|message` | `ctx sysinfo`, `ctx usage`, `ctx system bootstrap`, `ctx hook message ...` |
| `/memory sync\|status\|diff\|import\|publish\|unpublish` | `ctx memory ...` |
| `/journal site\|obsidian` | `ctx journal ...` |
| `/doctor` | `ctx doctor` |
| `/config switch <profile>\|status\|schema` | `ctx config ...` |
| `/why [document]` | `ctx why <document>` (default: `manifesto`) |
| `/change [--since D]` | `ctx change` |
| `/guide [--skills\|--commands]` | `ctx guide` |
| `/permission snapshot\|restore` | `ctx permission ...` |

`/add` fills in the provenance the CLI requires for tasks, decisions,
and learnings (`--session-id` from the VS Code session, `--branch` and
`--commit` from git). Everything else is passed through, so the
CLI's own rules apply: tasks and conventions need `--section`, decisions
need `--context`, `--rationale`, `--consequence`, and learnings need
`--context`, `--lesson`, `--application`. Quote multi-word values:

```text
@ctx /add decision Use PostgreSQL --context "Need a reliable DB" --rationale "ACID and JSON" --consequence "Ops training"
```

`/notify setup` points you at `ctx hook notify setup` in a terminal: the
webhook URL is a secret and does not belong in the chat history.

### Skill-Backed

`/<name>` runs the canonical `ctx-<name>` skill. The skill text is bundled
from `internal/assets/claude/skills/` at build time, and each request
hands the chat model the skill, the output of `ctx agent` (plus any
read-only ctx output the skill relies on), earlier turns of the same
skill conversation, and files you attach with `#file` (128 KiB in total
per request; past that a file is cut, and the reply says so).

| Command | Skill | Also reads |
|---------|-------|------------|
| `/brainstorm` | `ctx-brainstorm` | |
| `/spec` | `ctx-spec` | |
| `/implement` | `ctx-implement` | attach the plan with `#file` |
| `/next` | `ctx-next` | `ctx journal source --limit 3` |
| `/remember` | `ctx-remember` | `ctx journal source --limit 3` |
| `/reflect` | `ctx-reflect` | |
| `/wrap-up` | `ctx-wrap-up` | |
| `/blog` | `ctx-blog` | `ctx journal source --limit 10` |
| `/consolidate` | `ctx-consolidate` | `ctx drift --json` |

The model cannot run commands or edit files from here. Where a skill
says to persist something, it gives you the exact `ctx` or `@ctx`
command to run instead, and it never claims to have done it. Where a
skill hands off to another ctx skill (`/ctx-<name>`), it names the
matching `@ctx` command, or, when this extension has none, the command
that does the step: `/wrap-up` ends with a `ctx handover write` command
for your terminal instead of `/ctx-handover`, and offers a `git commit`
that follows your constitution's commit rules instead of `/ctx-commit`.
A plain reply right after a skill answer continues that skill, so
multi-turn workflows like `/brainstorm` keep their thread. Only skill
exchanges are sent back to the model: output of CLI commands such as
`/pad` never is.

Skills that must explore the repository or run commands on their own
(`ctx-architecture`, `ctx-link-check`, `ctx-worktree`,
`ctx-blog-changelog`) are left to agent integrations where ctx deploys
its skills (Claude Code, `ctx setup copilot-cli`).

## Background Behavior

| Trigger | What Happens |
|---------|--------------|
| **Extension activate** | Fires `ctx system session-event --type start` |
| **`/init` succeeds** | Fires the same session start (activation had no `.context/` yet) |
| **`.context/` file change, and every 5 minutes** | Refreshes the reminder status bar from `ctx remind list` (read-only) |
| **Extension deactivate** | Fires `ctx system session-event --type end` in each folder that got a session start |

## Status Bar

A `$(bell) ctx` indicator appears in the status bar while `ctx remind
list` has pending reminders, and hides when the list is empty.

## Natural Language

Plain English after `@ctx` routes to a read-only command:

- "Do you remember?" → `/remember`
- "What should I work on next?" → `/next`
- "Time to wrap up" → `/wrap-up`
- "Show me the status" → `/status`
- "Check for drift" → `/drift`

A keyword match never changes context: it cannot add, complete, or
dismiss anything. Unmatched text shows the command list.

## Auto-Bootstrap

The extension runs an absolute `ctx.executablePath` if one is set,
otherwise the first ctx in PATH's absolute directories. It runs a ctx only
if `ctx --version` reports a dev build or a release no older than the
extension itself: each release ships the CLI and the extension with one
version number, and an older CLI rejects commands and flags the extension
sends. An older ctx is skipped with a warning that names both versions,
shown once per binary and version. If that ctx does not run or is too old,
the extension uses its cached copy or automatically downloads the correct
platform binary from
[GitHub Releases](https://github.com/ActiveMemory/ctx/releases):

1. Detects OS and architecture (darwin/linux/windows, amd64/arm64)
2. Downloads the binary of the release tagged with the extension's
   version (`v<version>`), never the latest release, and checks it against
   the `.sha256` file published with it; a missing or mismatched checksum
   stops the install, and a release that is not published yet is named in
   the error
3. Caches it in VS Code's global storage directory, under a name that
   carries the version

Later sessions reuse the cached binary; an extension update downloads
its own release and never runs an older copy. To use another ctx, set
`ctx.executablePath` to the binary's absolute path in your VS Code user
settings (remote settings in a remote window); a workspace's
`.vscode/settings.json` cannot set it. That ctx, too, must be a dev build
or at least the extension's version.

## Follow-Up Suggestions

After a command, Copilot Chat offers context-aware follow-ups. For
example:

- After `/init` → "Show context status" or "What should I work on next?"
- After `/drift` → "Sync context with codebase" or "Run health check"
- After `/brainstorm` → "Turn this into a spec"
- After `/reflect` → "Wrap up the session"

## Prerequisites

- VS Code 1.93+
- [GitHub Copilot Chat](https://marketplace.visualstudio.com/items?itemName=GitHub.copilot-chat) extension
- [ctx](https://ctx.ist) CLI of the extension's version or later (or a
  dev build) in an absolute PATH directory, or let the extension
  auto-download it
- A trusted workspace: `@ctx` runs `ctx` (and `git` for `/add`) in the
  workspace folder, so VS Code keeps the extension disabled in Restricted
  Mode

## Configuration

| Setting | Default | Description |
|---------|---------|-------------|
| `ctx.executablePath` | `""` (empty) | Absolute path to the ctx executable. When empty (or not absolute), the extension uses the first ctx (`ctx.exe` on Windows) in the absolute PATH directories, then its own downloaded copy, skipping a ctx older than the extension (a dev build always runs). The workspace folder is never searched. Read from user or remote settings only: workspace settings cannot choose the binary. |

## Development

```bash
cd editors/vscode
npm install
npm run watch   # Watch mode
npm run build   # Production build
npm test        # vitest
npm run lint    # eslint
```

### Architecture

The extension is a single-file implementation (`src/extension.ts`) that:

- Registers a `ChatParticipant` with `@ctx` as the handle
- Dispatches slash commands through two tables: `CLI_COMMANDS` (handlers
  that build a `ctx` argv) and `SKILLS` (command → canonical skill)
- Runs the ctx CLI via `execFile` **without a shell**, so prompt text
  reaches the binary as literal arguments, with stdin closed so no
  command can wait on a prompt
- Runs ctx and git by absolute path from PATH's absolute directories
  (or the configured or downloaded ctx), never by bare name, because
  Windows looks a bare name up in the workspace folder first
- Bundles the skill files with esbuild's text loader
  (`--loader:.md=text`); `vitest.config.mts` mirrors the loader

### Testing

- `src/extension.test.ts`: handler behavior, and the session events
  `activate` and `deactivate` send in a multi-root window, against a
  mocked `execFile` and a VS Code API mock (`src/vscodeMock.ts`);
  `#file` attachments are temp files, read no further than the budget.
- `src/commandParity.test.ts`: `package.json` commands == dispatched
  commands; each skill-backed command bundles the skill it names; every
  follow-up and natural-language route targets a real command. It then
  drives a scenario per command branch through the chat handler and
  records every `ctx` argv in `src/ctx-cli-surface.json` (a file
  snapshot).
- `src/bootstrap.test.ts`: `ensureCtxAvailable` and `bootstrap` with
  `execFile` and `https.get` mocked: the minimum ctx version (dev builds,
  older and unparsable versions, a too-old ctx on PATH, one warning per
  binary and version), the copy in global storage and copies cached for
  another version, the download of the extension's own release and its
  `.sha256` check, an unpublished release, error responses, dropped and
  stalled downloads, two windows downloading at once, the reply to a
  failed bootstrap (its own release or a source build, never `@latest`),
  and the retry after a failed bootstrap.
- `internal/bootstrap/vscode_surface_test.go` (Go, runs with `go test
  ./...`): parses every argv in that snapshot against the real cobra
  command tree, runs the `add` invocations in a scratch project, and
  checks every listed skill ships. A CLI rename that strands a chat
  command fails there.

After changing what a command runs, refresh the snapshot and review the
diff:

```bash
npx vitest run -u
git diff src/ctx-cli-surface.json
```

## Release

This extension is **published separately from the ctx Go binary**.
It does *not* ride along with `release.yml`. The release pipeline
is intentionally manual: a maintainer runs `vsce publish` from a
clean checkout against the `activememory` publisher account.

CI guardrails that protect this manual publish (`vscode-extension`
job in `.github/workflows/ci.yml`) run on every PR and push to
`main`:

- `npm ci`: clean dependency install from the committed lockfile.
- `npm run build`: esbuild bundles `src/extension.ts` (and the skill
  files it imports) to `dist/extension.js`.
- `npx tsc --noEmit -p tsconfig.ci.json`: type-checks the source and
  the tests.
- `npm run lint`: eslint.
- `npm test`: vitest, including the command-parity snapshot.
- `npx vsce package --no-dependencies`: packaging dry-run.

The Go `test` job runs `vscode_surface_test.go` against the same
snapshot.

Release checklist for a maintainer:

1. Bump `version` in `editors/vscode/package.json`.
2. Update `editors/vscode/CHANGELOG.md`.
3. Push to a branch, open PR. The `vscode-extension` CI job must
   pass on the PR head.
4. After merge, from a clean checkout of `main`:
   ```bash
   cd editors/vscode
   npm ci
   npm run build
   npx vsce package
   npx vsce publish      # requires VS Code Marketplace token
   ```
5. Tag the release commit and push the tag (the ctx-binary release
   workflow keys on `v*` tags; the extension's tag does not need
   to match, but keeping them in lockstep simplifies support).

## License

Apache-2.0
