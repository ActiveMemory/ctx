// ctx OpenCode plugin — thin shim to ctx system subcommands.
// All real logic lives in the ctx Go binary; this plugin just
// wires OpenCode lifecycle hooks to ctx system calls.
//
// Hook signatures match @opencode-ai/plugin v1.4.x:
//   - tool.execute.after and experimental.session.compacting
//     take (input, output) and mutate output rather than
//     returning a value.
//   - event is a single dispatcher keyed on input.event.type;
//     it is NOT an object of named per-event handlers.
// ctx subprocess calls from inside the plugin go through a
// cwd-anchored BunShell built from ctx.directory (ctx.$.cwd(...)),
// so the Go binary resolves $PWD/.context/ correctly without any
// env-var injection (per specs/cwd-anchored-context.md).
// The agent's own shell tool is NOT anchored by the plugin — the
// OpenCode SDK's shell.env hook only exposes `env`, not `cwd`,
// so it cannot force the agent's shell into the project root.
// Users must launch OpenCode from the project root for the
// agent-side ctx commands to resolve.
// ctx also requires the project to be a git worktree
// (specs/require-git.md): in a non-git directory `ctx system
// bootstrap` and `ctx agent` exit 1, so the compaction-preservation
// branch and the session.created calls deliberately no-op there.
// Stdin-reading ctx hooks are invoked with `< /dev/null` so a
// host-held pipe can never cost the 2s stdin-read timeout per call.
// All ctx.$ invocations use .nothrow().quiet(): nothrow swallows
// non-zero exits, quiet keeps stdout/stderr in BunShell's buffer
// instead of echoing to OpenCode's process stdout (which would
// surface as visible noise in the TUI or agent context).
// ctx binary: every ctx call runs an absolute path, never the bare
// name. BunShell resolves a bare name through PATH, relative entries
// included, and these calls run in the project root, so with `.` or
// another relative entry on PATH a ctx in the project would run in
// place of the installed one. The path is the first ctx in the
// absolute directories of PATH, looked up before each call; relative
// PATH entries are skipped.
// When ctx is not found the call is skipped, like any other failure.
// (The OpenCode 2 plugin also reads the path from the ctx MCP entry,
// because its background service can hold a stale PATH; OpenCode 1
// is started from the user's shell and has the current one.
// specs/opencode-v2-ctx-binary.md)
// experimental.session.compacting pushes the bootstrap output and
// the agent packet to output.context (does NOT set output.prompt)
// so it composes additively with other compaction-aware plugins
// like oh-my-openagent.
// If the upstream renames a hook or changes a signature, the
// corresponding branch silently no-ops; verify against the
// OpenCode plugin SDK type definitions when bumping.
import type { Plugin } from "@opencode-ai/plugin"
import { constants } from "node:fs"
import { access, stat } from "node:fs/promises"
import { delimiter, isAbsolute, join } from "node:path"

const SHELL_TOOLS = new Set(["shell", "bash"])
const EDIT_TOOLS = new Set(["edit", "write", "file_edit"])
// Match `git commit` but not `git commit-tree` / `git commit-graph`.
// The negative lookahead rejects `-` immediately after the boundary.
const GIT_COMMIT_RE = /\bgit\s+commit\b(?!-)/
// File name of the ctx binary, for the PATH search.
const CTX_BINARY = process.platform === "win32" ? "ctx.exe" : "ctx"

// isExecutableFile reports whether file exists, is a regular file and
// passes the execute-permission check (which on Windows only confirms
// that it exists). It never rejects.
async function isExecutableFile(file: string): Promise<boolean> {
  try {
    if (!(await stat(file)).isFile()) return false
    await access(file, constants.X_OK)
    return true
  } catch {
    return false
  }
}

// findOnPath returns the first ctx binary in the absolute directories
// of PATH, or undefined. Relative entries (and so the working
// directory) are skipped. On Windows an entry may be wrapped in double
// quotes (`"C:\Program Files\ctx"`); one surrounding pair is stripped
// before the entry is checked and searched.
async function findOnPath(): Promise<string | undefined> {
  for (let entry of (process.env.PATH ?? "").split(delimiter)) {
    if (
      process.platform === "win32" &&
      entry.length >= 2 &&
      entry.startsWith('"') &&
      entry.endsWith('"')
    ) {
      entry = entry.slice(1, -1)
    }
    if (!isAbsolute(entry)) continue
    const candidate = join(entry, CTX_BINARY)
    if (await isExecutableFile(candidate)) return candidate
  }
  return undefined
}

// extractCommand pulls the shell command string out of a tool.execute.after
// input. Today the OpenCode SDK's bash tool sends args as either a raw
// string or { command: string }. If a future SDK bump sends command as
// an array (e.g. ["git", "commit"]), this returns "" and the post-commit
// regex will silently miss — verify against the SDK type definitions
// when bumping @opencode-ai/plugin.
function extractCommand(input: unknown): string {
  if (typeof input === "string") return input
  if (input && typeof input === "object") {
    const cmd = (input as { command?: unknown }).command
    if (typeof cmd === "string") return cmd
  }
  return ""
}

export default (async (ctx) => {
  const $ = ctx.$.cwd(ctx.directory)

  // callCtx runs one ctx subcommand through the ctx binary found on
  // PATH and resolves with its output, or undefined when ctx is not
  // found. It never rejects.
  const callCtx = async (args: string[]) => {
    const bin = await findOnPath()
    if (bin === undefined) return undefined
    return $`${bin} ${args}`.nothrow().quiet()
  }

  // callCtxHook is callCtx for the stdin-reading `ctx system` hook
  // subcommands: stdin comes from /dev/null.
  const callCtxHook = async (args: string[]) => {
    const bin = await findOnPath()
    if (bin === undefined) return undefined
    return $`${bin} ${args} < /dev/null`.nothrow().quiet()
  }

  return {
    event: async ({ event }) => {
      if (event.type === "session.created") {
        await callCtx(["system", "bootstrap"])
        await callCtx(["agent", "--budget", "4000"])
      } else if (event.type === "session.idle") {
        await callCtxHook(["system", "check-persistence"])
        await callCtxHook(["system", "check-task-completion"])
      }
    },
    "tool.execute.after": async (input, _output) => {
      if (SHELL_TOOLS.has(input.tool)) {
        const cmd = extractCommand(input.args)
        if (GIT_COMMIT_RE.test(cmd)) {
          await callCtxHook(["system", "post-commit"])
        }
      }
      if (EDIT_TOOLS.has(input.tool)) {
        await callCtxHook(["system", "check-task-completion"])
      }
    },
    // Compaction keeps the bootstrap output (context_dir and the rules)
    // and adds the agent packet. The packet carries the newest handover
    // only when .ctxrc sets agent_include_handover: true.
    "experimental.session.compacting": async (_input, output) => {
      const results = [
        await callCtx(["system", "bootstrap"]),
        await callCtx(["agent", "--budget", "4000"]),
      ]
      for (const result of results) {
        if (result === undefined || result.exitCode !== 0) continue
        const text = result.stdout.toString().trim()
        if (text.length > 0) {
          output.context.push(`ctx context state (preserved across compaction):\n${text}`)
        }
      }
    },
  }
}) satisfies Plugin
