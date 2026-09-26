# Changelog

All notable changes to the **ctx: Persistent Context for AI** extension
will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/).

## [Unreleased]

- Marketplace publication

### Added

- **Skill-backed commands**: `/brainstorm`, `/spec`, `/implement`,
  `/next`, `/remember`, `/reflect`, `/wrap-up`, `/blog`, and
  `/consolidate` each run the canonical `ctx-<name>` skill through the
  chat model. The skill text is bundled from
  `internal/assets/claude/skills/` at build time; each request is
  grounded in `ctx agent` output, the read-only ctx output the skill
  relies on, earlier turns of the same skill conversation, and `#file`
  attachments (128 KiB in total per request, and no file is read past
  that; a file beyond it is cut, and the reply says so). The model
  proposes commands and edits; it never claims to have run them. A
  plain reply after a skill answer continues that skill.
- `/decision` and `/learning` list entries (`ctx index`).
- Reminder status bar: `$(bell) ctx` while `ctx remind list` has entries.
- Session start and end events (`ctx system session-event`) on
  activation, after `/init`, and on deactivation. The end event goes
  to each folder that got a start event, so in a multi-root window
  start and end stay paired when the active editor moves.
- **Command-parity guard.** `commandParity.test.ts` checks that
  `package.json` declares exactly the dispatched commands, drives every
  command branch through the chat handler, and records each `ctx` argv in
  `src/ctx-cli-surface.json`. The Go test
  `internal/bootstrap/vscode_surface_test.go` parses every recorded argv
  against the real command tree, runs the entry `add` invocations, and
  checks every bundled skill still ships, so a CLI rename fails CI.
- **Workspace Trust declared.** `package.json` sets
  `capabilities.untrustedWorkspaces` to `supported: false` with a reason:
  activation and the commands run `ctx` (or `git` for `/add`) in the
  workspace folder. VS Code already kept the undeclared extension
  disabled in Restricted Mode; now it also tells the user why.

### Fixed

- **Every command targets the current CLI.** All invocations passed the
  removed `--no-color` flag, so every command failed. Also reconciled:
  `recall list` → `journal source`; `add <type>` → `<type> add` with the
  required provenance (`--session-id`, `--branch`, `--commit`; git is run
  by absolute path, never by bare name); `notify` → `hook notify`;
  `system resources` → `sysinfo`; `system message` → `hook message`;
  `/why` with no argument no longer opens the CLI's interactive menu.
- **Failures are shown as failures.** A non-zero exit renders the CLI's
  message under "exited with code N" instead of as a normal result;
  cancellation, the 30s timeout, and spawn or buffer failures are
  errors, never partial output.
- **No shell on Windows.** Prompt text reached `cmd.exe` unquoted, so a
  multi-word argument split apart and `&` ran a second command. The CLI
  now runs without a shell, and multi-word values stay one argument
  (`/pad edit`, `/notify <message>`, quoted `/add` flag values).
- **ctx runs by absolute path.** On Windows a bare name is looked up in
  the workspace before PATH, so a repository's own `ctx.exe` could run at
  activation. A bare or relative `ctx.executablePath` is now ignored.
- **A repository can no longer choose the binary.** `ctx.executablePath`
  is machine-scoped: VS Code reads it from user settings (remote settings
  in a remote window) and ignores it in a workspace's
  `.vscode/settings.json` or `.code-workspace` file, which could make the
  extension run a program of the repository's choosing at activation.
  Move a workspace-level value to user settings. Like other machine-scoped
  settings, it is no longer synced by Settings Sync.
- **Free text goes after `--`**, so a note or message that starts with
  `-` (`/pad add - buy milk`) is no longer read as a flag. `/pad edit`
  keeps its text as typed, as `/pad add` does; from the first
  `ctx pad edit` flag on (`--append`, `--prepend`, `--tag`, `--file`,
  `--label`, `--help`), the words pass through as flags. The short
  forms `-t`, `-f` and `-h` start the flags only right after the entry
  number (`/pad edit 1 -t urgent`), so text such as `ls -t` or
  `tail -f app.log` stays text.
- **The auto-download checks the release checksum.** The binary is
  compared with the `.sha256` file published with it and installed only
  on a match; a missing or mismatched checksum stops the install, and
  the unverified file is never run. A dropped download, or one that
  stalls for 30 seconds, now fails instead of leaving `@ctx` at
  "Checking ctx installation..." until the window reloads. Two VS Code
  windows installing at once no longer spoil each other's download.
- **@ctx runs only a ctx that knows its commands.** An older CLI rejects
  commands and flags the extension sends (v0.8.0 rejects
  `init --caller`, `--session-id` on every `/add`, and
  `system session-event`). A configured, PATH, or cached `ctx` now runs
  only if `ctx --version` reports a dev build or at least the
  extension's own version; an older one is skipped with a warning that
  names both versions. The auto-download fetches the release tagged
  with the extension's version instead of the latest release, says so
  by name when that release is not published, and caches the binary
  under a name that carries the version, so an extension update never
  reuses an older download. When no ctx is usable and the install
  fails, the reply links that release and its
  `go install ...@v<version>` command instead of `@latest`, which can
  install an older CLI, and names the source builds that work while
  that release is not published (`make build`, or
  `go install ...@main`). The warning about an older ctx is shown once
  per binary and version, not in every window or on every request.
- stdin is closed, so no command waits on a prompt until the timeout.
- Natural-language routing only reaches read-only commands; a keyword
  match can no longer complete a task or add a reminder.
- In a multi-root window, commands run in the folder of the active
  editor.

### Removed

- `/prompt` and `/dep`: `ctx prompt` and `ctx dep` no longer exist.
- `/reindex`: `ctx reindex` no longer exists; indices are projected on
  demand (`/decision`, `/learning`).
- `/loop`: `ctx loop` writes a shell script that drives a terminal agent,
  not a chat workflow.
- `/site`: `ctx site` is a hidden maintainer command.
- `/pause` and `/resume`: a chat participant has no session ID to pass
  to `ctx hook pause`, so the pause was recorded for session `unknown`:
  hooks that send a session ID kept running, and every hook in the
  project that sends none was paused.

## [0.9.0] - 2026-03-19

### Added

- **@ctx chat participant** with 45 slash commands covering context
  lifecycle, task management, session recall, and discovery
- **Natural language routing**: type plain English after `@ctx` and
  the extension maps it to the correct handler
- **Auto-bootstrap**: downloads the ctx CLI binary if not found on PATH
- **Detection ring**: terminal command watcher and file edit watcher
  record governance violations for the MCP engine
- **Status bar reminders**: `$(bell) ctx` indicator for pending reminders
- **Automatic hooks**: file save, git commit, dependency change, and
  context file change handlers
- **Follow-up suggestions**: context-aware buttons after each command
- **`/diag` command**: diagnose extension issues with step-by-step timing

### Configuration

- `ctx.executablePath`: path to the ctx CLI binary (default: `ctx`)
