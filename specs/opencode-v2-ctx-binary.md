# OpenCode 2 Plugin: Run ctx by Absolute Path

Follow-up to `specs/opencode-v2-compat.md`, which listed this as a
non-goal. Raised in review of PR #211.

## Problem

The OpenCode 2 plugin ran ctx by bare name
(`execFile("ctx", ...)`), while `ctx setup opencode` writes the ctx
MCP entry with an absolute path. So the hooks and the MCP server
could run different binaries, or the hooks could find none:

1. **Stale service PATH.** OpenCode 2 runs one long-lived background
   service, and a plugin's subprocesses inherit the PATH that
   service was started with. If ctx is installed afterwards into a
   directory that was not on PATH yet, every plugin call fails with
   ENOENT. The plugin swallows failures by design, so the
   integration silently does nothing until
   `opencode service restart`, while the MCP server (absolute path)
   keeps working.
2. **Windows working-directory lookup.** On Windows a bare name is
   looked up in the working directory before PATH. The plugin runs
   ctx with the project root as its working directory, so a
   `ctx.exe` in the project root would run in place of the
   installed one, and its stdout would become the session's
   instruction entry.

The first case is specific to OpenCode 2: OpenCode 1 and Pi are
started from the user's shell and have its current PATH.

## Approach

The plugin runs ctx through an absolute path it looks up before
each call, from two sources in order:

1. **The ctx MCP entry.** Setup already resolves ctx to an absolute
   path and writes it as the first element of the entry's command.
   The plugin registers an MCP transform (`ctx.mcp.transform`) whose
   callback only reads the `ctx` server's config and edits nothing.
   (`ctx.mcp.list()` returns names and statuses, not commands, so
   the transform is the only way to read it.) OpenCode 2 hands the transform the merged server list
   whatever shape the config file used (`mcp.ctx` or
   `mcp.servers.ctx`) and wherever the config lives, so the plugin
   needs no config parsing of its own.
2. **The absolute directories of PATH.** Used when the entry gives
   no usable binary. Relative PATH entries, and so the working
   directory, are skipped.

Rejected alternatives:

- **Bake the path into the deployed plugin file.** The file lives
  in the project (`.opencode/plugins/ctx.ts`) and may be committed,
  so it would carry one machine's path to every clone, and the
  deployed file would no longer be byte-identical to the embedded
  one.
- **Read `opencode.json` from the plugin.** Duplicates OpenCode's
  config resolution (config directory, JSONC, both MCP shapes).
- **Ask a login shell for the path.** Slow, and shell-specific.

## Behavior

### Happy Path

1. The service loads the plugin. `setup` registers the MCP
   transform with the hooks.
2. OpenCode 2 calls the transform with the MCP servers. The plugin
   keeps `command[0]` of the local, enabled server named `ctx` when
   the command is exactly what setup writes: an absolute path
   followed by `mcp serve`.
3. Before each ctx call the plugin checks that the kept path is an
   executable regular file and runs it.

### Edge Cases

| Case | Expected behavior |
|------|-------------------|
| ctx not on the service's PATH, MCP entry present | Calls run through the entry's binary |
| MCP entry starts ctx through a wrapper (`/usr/bin/env ctx mcp serve`, a shell, a script) | Entry ignored (the wrapper is never run with ctx's arguments); PATH is searched |
| MCP entry removed, or remote | PATH is searched |
| MCP entry disabled | Entry ignored (OpenCode does not start it, so the plugin does not run its binary either); PATH is searched |
| Entry's binary is not named `ctx` (setup run from a downloaded `ctx-0.8.1-linux-amd64` that is not on PATH writes that path) | Used: the command shape is checked, not the file name |
| The transform registration throws or is refused (an OpenCode 2 without this API) | Caught; PATH is searched and every hook still registers |
| The config is rewritten while the service runs (`ctx setup opencode --write` after moving ctx) | OpenCode 2 calls the transform again; the next ctx call uses the new path, no restart needed |
| Entry's binary no longer exists (ctx moved or uninstalled) | PATH is searched |
| Transform has not run yet when the first call is made | PATH is searched for that call |
| Neither source finds ctx | The call resolves as failed and is skipped, like any other ctx failure; the next call looks again |
| ctx installed after the service started | Found on the next call if the entry names it or it is on the service's PATH; otherwise after `ctx setup opencode --write` writes the entry |
| Windows path that is rooted but has no drive (`\tools\ctx.exe`) | Counts as absolute and resolves against the service's current drive |
| PATH unset or empty | Nothing is searched |
| `ctx.exe` in the project root on Windows | Not run: only absolute paths are executed |
| Relative PATH entry (`.`, `bin`) | Skipped |

### Validation Rules

The entry's `command[0]` is used only when the entry is local and
not disabled, the path is absolute, and the rest of the command is
exactly `mcp serve`. Every path is checked to be an executable
regular file immediately before use (on Windows the permission part
of that check only confirms the file exists).

### Error Handling

No user-facing messages: the plugin never writes to the TUI. A
lookup that finds nothing is a failed ctx call (`ok: false`).

## Interface

None. No CLI surface, config key or environment variable changes.

## Implementation

### Files to Create/Modify

| File | Change |
|------|--------|
| `internal/assets/integrations/opencode/plugin-v2/index.ts` | Absolute-path lookup; MCP transform; `runCtx` takes the binary path |
| `internal/cli/setup/core/opencode/v2_test.go` | Pin: transform registered, no bare-name `execFile` |
| `docs/home/opencode.md` | How the plugin finds ctx; troubleshooting row |
| `tools/typecheck/opencode-v2/README.md` | SDK bump checklist item |
| `specs/opencode-v2-compat.md` | Non-goal now points here |

### Key Functions

```ts
function entryBinary(command: readonly string[]): string | undefined
async function isExecutableFile(file: string): Promise<boolean>
async function findOnPath(): Promise<string | undefined>
function runCtx(bin: string, dir: string, args: string[], options?: CtxOptions): Promise<CtxResult>
```

### Helpers to Reuse

`launchCommand` in `internal/cli/setup/core/opencode/mcp.go`
already writes the absolute path; setup is unchanged.

## Configuration

None.

## Testing

- Unit (Go): the embedded plugin registers `ctx.mcp.transform(`,
  passes `execFile` the looked-up path, and contains no
  `execFile("ctx"`. This pins the source text, not the lookup's
  behavior; there is no TypeScript test runner in the repo, so the
  behavior rests on the live checks below.
- Type gate: `tools/typecheck/opencode-v2` checks the transform
  callback and the server config fields against the pinned SDK.
- Live, OpenCode 2.4.3, with a logging ctx shim and the service
  restarted for each case:
  - service PATH without ctx, entry absolute: all four calls
    (bootstrap, agent, check-persistence, check-task-completion) ran
    through the entry's binary. Control: the previous plugin under
    the same conditions made no ctx call.
  - entry `/usr/bin/env ctx mcp serve`, ctx on PATH: calls ran
    through the PATH binary.
  - same entry, ctx not on PATH: no ctx call; the session answered
    normally.
  - entry pointing at a missing file, ctx on PATH: calls ran through
    the PATH binary.
  - entry disabled, ctx not on PATH: no ctx call.
  - entry binary named `ctx-0.8.1-darwin-arm64`, ctx not on PATH:
    calls ran through it.
  - MCP server starts: one per service start with the previous
    plugin and one with this one, so registering the transform
    costs no extra MCP restart.
  - config rewritten to a different binary while the service ran:
    the next session's calls ran through the new binary without a
    restart.
- Not verified live: Windows (no machine available). The
  working-directory case rests on the plugin never passing a bare
  name to `execFile`.

## Non-Goals

- The OpenCode 1 plugin and the Pi extension. Both are started from
  the user's shell, so the stale-PATH case does not apply; the
  Windows working-directory case does and stays tracked in
  `TASKS.md`.
- Changing what setup writes. The MCP entry is unchanged.
- Resolving OpenCode's global config directory in setup (tracked
  separately). The plugin side no longer depends on it, because
  OpenCode 2 hands the transform the servers it actually loaded.
- A new trust boundary. A project-level `opencode.json` that
  defines an enabled MCP server named `ctx` already has that
  command run by OpenCode as the MCP server; the plugin runs the
  same binary, and ignores the entry when it is disabled.
- A TypeScript unit-test harness for the plugin.
