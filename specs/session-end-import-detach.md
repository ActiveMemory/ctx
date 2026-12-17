# Spec: detach the SessionEnd journal import

## Problem

Claude Code gives all `SessionEnd` hooks a shared 1.5 s budget, and a
`timeout` set on a plugin-provided hook does not raise it. The plugin's
`SessionEnd` command ran `ctx journal import --all -y` in the
foreground. On any machine with more than roughly 150 MB of transcripts
under `~/.claude/projects` the import outlives the budget, Claude Code
cancels it, and since Claude Code 2.1.271 every exit prints:

```
SessionEnd hook [command -v ctx ... ctx journal import --all -y ...] failed: Hook cancelled
```

Because the import never finishes, `.context/journal/` never fills and
`check-journal` nags on every prompt. Codex has the same constraint
under its 3 s `SessionEnd` cap. Upstream: ActiveMemory/ctx#180.

## Fix

Delegate `SessionEnd` in both manifests to `ctx system session-event`:

- `internal/assets/claude/hooks/hooks.json` (`SessionEnd`):
  ```sh
  ... cd "$CLAUDE_PROJECT_DIR" && ctx system session-event --type end --caller claude
  ```
- `internal/assets/codex/hooks/hooks.json` and its mirror
  `internal/assets/claude/hooks/codex.json` (`SessionEnd`, keeping
  `"timeout": 3`):
  ```sh
  ... cd "$(git rev-parse --show-toplevel 2>/dev/null || pwd)" && ctx system session-event --type end --caller codex
  ```

`internal/cli/system/cmd/sessionevent/run.go` already handles
`--caller agy` on `--type end` by calling `coreJournal.StartImport()`
and returning with empty stdout and no event-log entry. Extending that
branch to `--caller claude` (`claude-code`) and `--caller codex`:

- Spawns `ctx journal import --all --yes` through
  `internal/exec/daemon.Start`, which detaches the child (`Setsid: true`
  on Unix; `CREATE_NEW_PROCESS_GROUP | HideWindow` on Windows) and sets
  `Stdin`/`Stdout`/`Stderr` to `nil` (OS null device), so the child
  never inherits the host's stdout/stderr pipes.
- Keeps `coreCheck.ReadInput(cmd, os.Stdin)` scoped to `--caller agy`
  so Claude Code and Codex hooks never block if the host leaves stdin
  open.
- Returns exit 0 in milliseconds, well inside Claude Code's 1.5 s
  budget and Codex's 3 s cap, while the detached import outlives the
  session.
- Preserves `ctx setup codex`'s existing `HookCommandPrefix`
  (`HookPrologue + "ctx "`) without adding a second shell prefix:
  re-running `ctx setup codex --write` replaces stale foreground
  `SessionEnd` entries in place.
- Leaves the Codex-only `Stop` hook untouched: it is declared `async`
  with a 120 s timeout and is not bound by the `SessionEnd` cap.

## Why Go detach instead of shell `nohup ... &`

In bash, `cd "$DIR" && nohup ctx ... </dev/null >/dev/null 2>&1 &`
parses the trailing `&` around the entire `&&` list, so bash runs the
`cd && nohup ...` compound command in a subshell that still holds the
parent's stdout/stderr pipe descriptors open until `nohup` closes them
or exits. Any host that waits for pipe EOF (not just exit of the outer
shell) can hang or hit the hook timeout. Detaching in Go via
`coreJournal.StartImport` / `execDaemon.Start` closes all three standard
descriptors uniformly across POSIX shells and Windows without relying on
`nohup` or shell-specific precedence rules, and shares one code path with
Antigravity's `Stop` hook.

## Why not raise the budget

Claude Code can raise the budget, but not for a plugin: it grows to the
highest `timeout` of a `SessionEnd` hook declared in a settings file
(capped at 60 s), or to `CLAUDE_CODE_SESSIONEND_HOOKS_TIMEOUT_MS` from
the user's environment, and timeouts on plugin-provided hooks are
ignored (Claude Code docs, environment variables). Either way the exit
would block for the whole import.

## Tests

- `internal/cli/system/cmd/sessionevent/run_test.go`:
  - `TestRun_AgyStopStartsJournalImport` covers `--caller claude` and
    `--caller codex` (`end` starts the import with empty stdout and no
    event-log entry; `start` is a no-op; uninitialized workspace is a
    no-op; `startImport` failure warns and still returns nil).
  - `TestRun_ImportCallersDoNotBlockOnOpenStdin` passes an open pipe as
    `os.Stdin` and asserts `Run` returns promptly for both `claude` and
    `codex`.
- `internal/assets/codex_test.go`:
  - `TestCodexHooksParityWithClaude` maps `SessionEnd`'s `--caller claude`
    tail to `--caller codex` in both directions.
  - `TestSessionEndHooksDetach` asserts the manifest shape and executes
    the exact Claude Code and Codex `SessionEnd` shell commands under
    every installed POSIX shell (`sh`, `bash`, `dash`, `zsh`) with stdin
    held open and a test-binary `ctx` stub that spawns a 1.5 s child via
    `execDaemon.Start`: verifies exit 0 and stdout/stderr pipe EOF in
    under 1.2 s while the detached child is still running, verifies args
    and cwd anchoring (project root, Codex git subdir, Codex non-repo,
    and `ctx` absent), and waits for the detached child to finish.
- `internal/assets/agy_test.go`:
  - `TestAgyHooksParityWithClaude` maps Claude's `SessionEnd`
    `session-event --type end --caller claude` to Antigravity's `Stop`
    `session-event --type end --caller agy`.

## Known ceiling

Two sessions ending close together can launch two imports. Concurrent
runs serialize on `.context/journal/.import.lock` (merged in
ActiveMemory/ctx#205): an import that finds the lock held skips cleanly
and the next sweep picks up any remaining entries.

## Follow-up (separate change, same issue)

Filter transcripts by `cwd` before full parsing and memoise `gitRemote`
so the import itself fits in seconds instead of tens of seconds
(tracked in `.context/TASKS.md` under Phase CLI-FIX).
