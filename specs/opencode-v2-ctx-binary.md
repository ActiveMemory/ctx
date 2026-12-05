# Tool Plugins: Run ctx by Absolute Path

Covers the OpenCode 2 plugin, the OpenCode 1 plugin and the Pi
extension. (The file name predates the wider scope.)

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
2. **A ctx in the project root.** A bare name can resolve to a
   file in the working directory, which is the project root, so a
   `ctx` there would run in place of the installed one (under
   OpenCode 2 its stdout would become the session's instruction
   entry). How that happens depends on what starts the process:
   - The OpenCode 2 plugin and the Pi extension run ctx through
     `execFile` from `node:child_process`, which on Windows spawns
     through libuv. libuv looks a bare name up in the working
     directory before PATH, so a `ctx.exe` in the project root wins.
   - The OpenCode 1 plugin runs ctx through Bun's shell, which
     resolves a bare name through PATH, relative entries included.
     A `.` or other relative PATH entry makes a `ctx` in the project
     root run. The Windows working-directory lookup is not claimed
     for it.

The first case is specific to OpenCode 2: OpenCode 1 and Pi are
started from the user's shell and have its current PATH. The second
applies to all three, which all ran ctx by bare name with the
project root as the working directory, by the route that matches
each one. The Windows lookup was confirmed live under OpenCode 2 on
Windows (review of PR #213): with ctx on PATH and a decoy `ctx.exe`
in the project root, the previous plugin ran the decoy for all four
calls. The relative-PATH route was confirmed live under OpenCode 1
on macOS with `.` first on PATH (see Testing).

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

**OpenCode 1 plugin and Pi extension.** Both use the PATH search
alone (source 2). They have no stale-PATH problem to solve, and
neither host offers a typed, read-only view of the ctx MCP entry.
The OpenCode 1 plugin keeps running ctx through its BunShell, with
the looked-up path and the arguments interpolated as separate
words; the Pi extension keeps `execFile`.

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
| MCP entry starts ctx through another program that changes the command's shape (`/usr/bin/env ctx mcp serve`, `sh -c ...`) | Entry ignored; PATH is searched |
| MCP entry's first element is itself a wrapper script at an absolute path, followed by `mcp serve` | Used: it has the shape setup writes, so the plugin cannot tell it from ctx, and it receives the hook arguments |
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
| PATH entry wrapped in double quotes on Windows (`"C:\Program Files\ctx"`) | The quotes are stripped and the directory is searched |
| Only a `ctx.cmd` or `ctx.bat` shim on Windows | Not found: only `ctx.exe` is searched (the documented install is `ctx.exe`) |
| OpenCode 1 plugin or Pi extension, ctx not on PATH | The call is skipped; there is no entry to fall back on |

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
| `internal/assets/integrations/opencode/plugin/index.ts` | PATH search; BunShell calls take the looked-up path |
| `internal/assets/integrations/pi/extension/ctx.ts` | PATH search; `execFile` takes the looked-up path |
| `internal/cli/setup/core/opencode/v2_test.go` | Pins for both OpenCode plugins |
| `internal/cli/setup/core/pi/deploy_test.go` | Pin for the Pi extension |
| `docs/home/pi.md` | How the extension finds ctx |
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

- Unit (Go): the embedded OpenCode 2 plugin registers
  `ctx.mcp.transform(`, passes `execFile` the looked-up path, and
  contains no `execFile("ctx"`; the OpenCode 1 plugin contains no
  BunShell command that starts with the bare name; the Pi extension
  passes `execFile` the looked-up path. This pins the source text, not the lookup's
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
- Live, Windows 11, OpenCode 2.4.3 (reviewer's run on PR #213,
  logging `ctx.exe` copies as the entry's binary, on the service's
  PATH and as a decoy in the project root): the previous plugin ran
  the decoy for all four calls; this plugin ran the entry's binary;
  with no entry it ran the PATH copy (variable spelled `Path`); with
  neither it ran nothing and the decoy never ran. `access(X_OK)`
  passes for an `.exe` under Bun.
- Live, OpenCode 1.18.18 and 1.18.33 on macOS, with `.` first on
  PATH and a decoy `ctx` in the project root (the POSIX stand-in for
  the Windows lookup): the previous OpenCode 1 plugin ran the decoy
  for every call; this one ran the real binary for bootstrap,
  warm-up, `check-task-completion` after a write, `post-commit`
  after a commit and the idle check, each exiting 0 with stdin from
  `/dev/null`. (`opencode run` exits as the session goes idle and
  can cut the idle hook short, with either plugin.)
- Pi extension, through a Node harness that loads the extension and
  fires its handlers (Pi itself was not installed): same decoy
  setup; the previous extension ran the decoy for all four calls,
  this one the real binary; with ctx nowhere on PATH it ran nothing.
- Not verified live: the OpenCode 1 plugin and the Pi extension on
  Windows; the Pi extension inside Pi; a plugin instance loading
  for a second project in an already running service (whether
  registering the transform then restarts MCP servers); and the
  quoted-PATH handling, which was not run on Windows.

## Non-Goals

- The agent's own shell. It runs with the environment of the
  client that sent the prompt, not the service's, so `ctx` typed by
  the agent (for example by the `/ctx-pause` skill) still needs ctx
  on the user's PATH, as with any other agent.
- Changing what setup writes. The MCP entry is unchanged.
- Resolving OpenCode's global config directory in setup (tracked
  separately). The plugin side no longer depends on it, because
  OpenCode 2 hands the transform the servers it actually loaded.
- A new trust boundary. A project-level `opencode.json` that
  defines an enabled MCP server named `ctx` already has that
  command run by OpenCode as the MCP server; the plugin runs the
  same binary, and ignores the entry when it is disabled.
- A TypeScript unit-test harness for the plugin.
