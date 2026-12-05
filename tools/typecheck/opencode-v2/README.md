# `tools/typecheck/opencode-v2/`

Type-check gate for the embedded OpenCode 2 plugin.

## What This Is

OpenCode 2 cannot load OpenCode 1 plugins, so `ctx` embeds two plugin
sources and `ctx setup opencode` deploys the one matching the
installed OpenCode major version
(`internal/cli/setup/core/opencode/version.go`). This directory gates
the OpenCode 2 one, at
`internal/assets/integrations/opencode/plugin-v2/index.ts`; its
sibling `../opencode/` gates the OpenCode 1 plugin.

The plugin imports `@opencode/plugin` for types only, so a drift
from the SDK (a renamed hook, a changed event field, a changed
instruction-entry call) ships as bytes and fails only when OpenCode
loads the plugin on a user's machine. This gate catches it in CI
instead.

What it cannot catch: built-in tool ids (`shell`, `edit`, `write`,
`patch`) and the shell tool's input and result shapes are plain
strings and `unknown` in the SDK types, so a rename there typechecks
clean. Those are re-verified by hand when the SDK is bumped (below).

- `package.json`: `@opencode/plugin` (pinned to the OpenCode 2
  release the plugin targets), `@types/node` (the plugin runs `ctx`
  through `node:child_process`), and `typescript`.
- `tsconfig.json`: `noEmit: true`, strict; `paths` maps
  `@opencode/plugin` to this directory's `node_modules`, because the
  checked file lives outside it and module resolution would
  otherwise search upward from `internal/`.
- `package-lock.json`: committed; pinned for reproducibility.
- `shell_exit_code.test.mjs`: Node behavioral tests for `shellExitCode`
  across OpenCode 2.2.x (`output.exit`), 2.3.0+ (`output.exitCode`),
  `metadata.exit`, precedence, and fail-closed shapes.
- `ctx_binary.test.mjs`: Node behavioral tests for `entryBinary`
  (OpenCode 2) and `findOnPath` across the OpenCode 2 plugin, OpenCode
  1 plugin, and Pi extension (relative `PATH` skipping, directory and
  non-executable filtering, and Windows quoted `PATH` handling).

## Running It

```bash
cd tools/typecheck/opencode-v2
npm ci
npx tsc --noEmit
npm test
```

## Bumping the SDK

Bump `@opencode/plugin` to the OpenCode 2 release you are targeting,
run the gate, and re-verify the plugin against a live OpenCode 2
install:

1. `opencode plugin list` shows the plugin with ID `ctx` (an ID of
   `-` means it failed to load; the server log names the cause).
2. After one prompt,
   `opencode api GET /api/experimental/session/<id>/instructions/entries`
   lists the key `ctx`.
3. A file edit and a successful `git commit` each reach `ctx`. The
   plugin matches the tool ids `shell`, `edit`, `write` and `patch`,
   reads the command from the shell tool's `input.command`, and
   reads the exit code from the first number among
   `result.output.exitCode` (2.3.0 onward), `result.output.exit`
   (2.2.x) and `result.metadata.exit`; confirm those still hold.
4. With `ctx` removed from the service's `PATH`
   (`opencode service stop`, then start OpenCode from a shell
   without it), the hooks still reach `ctx`: the plugin reads the
   binary's absolute path from the `ctx` MCP entry through
   `ctx.mcp.transform`.
