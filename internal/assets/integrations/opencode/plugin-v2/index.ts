// ctx OpenCode plugin (OpenCode 2) — thin shim to ctx system subcommands.
// All real logic lives in the ctx Go binary; this plugin just wires
// OpenCode 2 lifecycle hooks to ctx system calls. The OpenCode 1.x
// plugin lives in ../plugin/index.ts; `ctx setup opencode` detects
// the installed major version and deploys the matching file to the
// same path (.opencode/plugins/ctx.ts).
//
// API shape (@opencode/plugin 2.x, the V2 plugin API):
//   - The default export is a definition with an `id` and `setup(ctx)`.
//     V1 function exports fail to load in OpenCode 2 ("Plugin must
//     export a default definition with an id and an effect or setup
//     function"). Plugin.define is an identity function, so this file
//     exports the plain object and imports types only: no runtime
//     dependency, no `npm install` in the user's project.
//   - Hooks are registered per domain inside setup; each callback gets
//     one mutable event instead of V1's (input, output) pair:
//       V1 event: session.created    -> ctx.session.hook("prompt"),
//                                       first prompt of each session
//       V1 event: session.idle       -> ctx.session.hook("experimental.idle")
//       V1 tool.execute.after        -> ctx.tool.hook("execute.after")
//       V1 experimental.session.compacting
//                                    -> a session instruction entry
//   - V1's BunShell `$` helper is gone; ctx runs through
//     node:child_process instead.
//
// cwd: OpenCode 2 runs one background service for every project and
// loads a plugin instance per project location, so ctx subprocesses
// are anchored to ctx.location.directory and resolve
// $PWD/.context/ (specs/cwd-anchored-context.md). That directory is
// where OpenCode was started, and ctx does not walk up to find
// .context/, so OpenCode must be started from the project root: from
// a subdirectory the plugin loads but every ctx call fails and the
// integration does nothing. The OpenCode 1 plugin has the same limit.
//
// Session start: the once-per-session work hangs off the prompt
// hook, not the session.created event. OpenCode 2's event stream is
// server-wide (a plugin sees sessions created in other projects),
// and it loads plugins lazily, so the first session after a load is
// created before a subscription could exist. The prompt hook is
// scoped to this plugin's location, runs for every session
// including ones older than the plugin, and is awaited, so what it
// writes is in place before the first model request.
//
// Compaction: V1 re-ran `ctx system bootstrap` on every compaction
// and pushed its output into the compaction prompt, hoping the
// summary kept it. OpenCode 2 has a durable place for that text: a
// keyed session instruction entry. The plugin writes the bootstrap
// output once per session under the key "ctx"; OpenCode 2 renders
// it in the session's instructions, carries it across compaction and
// into forks itself, and ignores a repeat write of the same value.
// So this plugin registers no compaction hook and spends nothing
// when a session compacts.
//
// Subagents: a child session (one with a parent) is skipped by the
// prompt and idle hooks. Preparing each one would cost a bootstrap,
// an entry and a warm-up per subagent, and its idle events would
// advance nudge counters that are meant to count the user's turns.
// Edits and commits a subagent makes still reach ctx through
// execute.after.
//
// ctx requires a git worktree (specs/require-git.md): outside one,
// `ctx system bootstrap` exits 1 and no entry is written. A failed
// attempt is forgotten, so the next prompt retries (for example
// after `ctx init`).
//
// Hook envelope: the `ctx system` hook subcommands (post-commit,
// check-task-completion, check-persistence) read a hook-JSON
// envelope from stdin. Without one, post-commit has no command to
// match and does nothing, and the two checks file every session
// under one "unknown" id. So each of those calls is given
// `{"session_id", "tool_input": {"command"}}` (the shape
// specs/pi-cli-integration.md documents). stdin is always closed
// right after, so no ctx call waits on a host-held pipe.
//
// Failures are swallowed, so a ctx error never breaks the user's
// session, and output is discarded, so nothing leaks into the TUI.
// Only the bootstrap text reaches the agent, through the instruction
// entry.
//
// What the SDK pin does and does not catch: tools/typecheck/opencode-v2
// checks this file against pinned @opencode/plugin types, so a renamed
// hook, a changed event field or a changed instruction-entry call (an
// API upstream marks experimental) fails CI. Built-in tool ids and
// tool input and result shapes are plain strings and `unknown` in
// those types, so SHELL_TOOL, EDIT_TOOLS, extractCommand and
// shellExitCode are outside the gate: re-verify them against a live
// OpenCode when bumping the SDK (tools/typecheck/opencode-v2/README.md).

import type { Plugin } from "@opencode/plugin"
import { execFile } from "node:child_process"

// Built-in tool ids, as OpenCode 2.4.3's ctx.tool.list() reports them.
const SHELL_TOOL = "shell"
const EDIT_TOOLS = new Set(["edit", "write", "patch"])
// Match `git commit` but not `git commit-tree` / `git commit-graph`.
// The negative lookahead rejects `-` immediately after the boundary.
const GIT_COMMIT_RE = /\bgit\s+commit\b(?!-)/
const CTX_TIMEOUT_MS = 30_000
// `ctx system bootstrap` sits on the prompt path the first time a
// session is seen, so it gets a tighter bound than the other calls.
const CTX_BOOTSTRAP_TIMEOUT_MS = 5_000
const CTX_MAX_BUFFER = 4 * 1024 * 1024
// Key of the session instruction entry that carries the bootstrap
// output. OpenCode 2 shows it to the agent as <context key="ctx">.
const CTX_ENTRY_KEY = "ctx"

// extractCommand pulls the shell command string out of an
// execute.after event's input. OpenCode 2's shell tool sends
// { command: string }. Anything else returns "" and the post-commit
// branch does not fire.
function extractCommand(input: unknown): string {
  if (input && typeof input === "object") {
    const cmd = (input as { command?: unknown }).command
    if (typeof cmd === "string") return cmd
  }
  return ""
}

// shellExitCode reads the exit code out of a completed shell tool
// result. OpenCode 2 reports a shell command that exits non-zero as a
// completed tool call, so the event's status alone does not say
// whether `git commit` committed. The code lives in one of three
// places, checked in this order:
//   - result.output.exitCode: OpenCode 2.3.0 onward (number or null)
//   - result.output.exit: OpenCode 2.2.x
//   - result.metadata.exit: OpenCode 2.2.x and 2.3.0 onward
// The first number found wins. Returns undefined when none of them
// holds a number, so the post-commit branch does not fire.
function shellExitCode(result: unknown): number | undefined {
  if (!result || typeof result !== "object") return undefined
  const output = (result as { output?: unknown }).output
  if (output && typeof output === "object") {
    const exitCode = (output as { exitCode?: unknown }).exitCode
    if (typeof exitCode === "number") return exitCode
    const exit = (output as { exit?: unknown }).exit
    if (typeof exit === "number") return exit
  }
  const metadata = (result as { metadata?: unknown }).metadata
  if (metadata && typeof metadata === "object") {
    const exit = (metadata as { exit?: unknown }).exit
    if (typeof exit === "number") return exit
  }
  return undefined
}

interface CtxResult {
  ok: boolean
  stdout: string
}

interface CtxOptions {
  timeout?: number
  stdin?: string
}

// runCtx runs one ctx subcommand in dir. It never rejects: a missing
// binary, a non-zero exit and a timeout all resolve with ok=false.
// options.stdin is written before stdin is closed.
function runCtx(
  dir: string,
  args: string[],
  options: CtxOptions = {},
): Promise<CtxResult> {
  return new Promise((resolve) => {
    try {
      const child = execFile(
        "ctx",
        args,
        {
          cwd: dir,
          timeout: options.timeout ?? CTX_TIMEOUT_MS,
          maxBuffer: CTX_MAX_BUFFER,
          // OpenCode 2's background service has no console, so on
          // Windows each ctx call would otherwise open a window.
          windowsHide: true,
        },
        (err, stdout) =>
          resolve({ ok: err === null, stdout: String(stdout ?? "") }),
      )
      const input = child.stdin
      if (input) {
        // A child that exits before the write flushes raises EPIPE on
        // the stream. The execFile callback already reports the
        // failure, so the stream error must not escape as uncaught.
        input.on("error", () => {})
        if (options.stdin !== undefined) input.write(options.stdin)
        input.end()
      }
    } catch {
      resolve({ ok: false, stdout: "" })
    }
  })
}

// runCtxHook runs a `ctx system` hook subcommand with the hook-JSON
// envelope it reads from stdin.
function runCtxHook(
  dir: string,
  args: string[],
  sessionID: string,
  command: string = "",
): Promise<CtxResult> {
  const stdin = JSON.stringify({
    session_id: sessionID,
    tool_input: { command },
  })
  return runCtx(dir, args, { stdin })
}

export default {
  id: "ctx",
  setup(ctx) {
    const dir = ctx.location.directory
    // Sessions whose instruction entry is written or being written.
    const prepared = new Map<string, Promise<boolean>>()

    // writeEntry stores the bootstrap output as the session's "ctx"
    // instruction entry. It resolves false, never rejects, when ctx
    // has nothing to say or OpenCode refuses the write.
    const writeEntry = async (sessionID: string): Promise<boolean> => {
      const result = await runCtx(dir, ["system", "bootstrap"], {
        timeout: CTX_BOOTSTRAP_TIMEOUT_MS,
      })
      const text = result.stdout.trim()
      if (!result.ok || text.length === 0) return false
      try {
        await ctx.session.instructions.entry.put({
          sessionID,
          key: CTX_ENTRY_KEY,
          value: text,
        })
        return true
      } catch {
        return false
      }
    }

    // prepareSession runs the once-per-session work: write the
    // instruction entry, then warm ctx state off the prompt path so
    // the first MCP query is fast. Callers await only the entry.
    // Concurrent prompts for one session share one attempt.
    const prepareSession = (sessionID: string): Promise<boolean> => {
      const pending = prepared.get(sessionID)
      if (pending) return pending
      const attempt = writeEntry(sessionID)
        .catch(() => false)
        .then((written) => {
          if (written) {
            void runCtx(dir, ["agent", "--budget", "4000"])
          } else {
            prepared.delete(sessionID)
          }
          return written
        })
      prepared.set(sessionID, attempt)
      return attempt
    }

    // Sessions already looked up, by whether they have a parent.
    const children = new Map<string, Promise<boolean>>()

    // isChild reports whether a session is a subagent's. A failed
    // lookup is forgotten so a transient service error does not stick
    // for the rest of the session, and reads as "not a child" so the
    // session is still served.
    const isChild = (sessionID: string): Promise<boolean> => {
      const known = children.get(sessionID)
      if (known) return known
      const lookup = ctx.session
        .get({ sessionID })
        .then((session) => Boolean(session.parentID))
        .catch(() => {
          children.delete(sessionID)
          return false
        })
      children.set(sessionID, lookup)
      return lookup
    }

    const registrations = [
      ctx.session.hook("prompt", async (event) => {
        if (await isChild(event.sessionID)) return
        await prepareSession(event.sessionID)
      }),

      ctx.session.hook("experimental.idle", async (event) => {
        const id = event.sessionID
        if (await isChild(id)) return
        await runCtxHook(dir, ["system", "check-persistence"], id)
        await runCtxHook(dir, ["system", "check-task-completion"], id)
      }),

      ctx.tool.hook("execute.after", async (event) => {
        if (event.status !== "completed") return
        const id = event.sessionID
        if (event.tool === SHELL_TOOL) {
          // A shell call that exited non-zero is taken to have made
          // no commit. Two known limits: the code is the whole
          // call's, so a chained `git commit && git push` whose push
          // fails is skipped too; and a call OpenCode moves to the
          // background (over its two-minute foreground limit, or run
          // with `background: true`) completes here with a null exit
          // code and reports its real result later as a message, not
          // as a second execute.after, so a commit it makes is
          // missed. (V1 had no exit code and ran post-commit
          // regardless.)
          const command = extractCommand(event.input)
          if (
            GIT_COMMIT_RE.test(command) &&
            shellExitCode(event.result) === 0
          ) {
            await runCtxHook(dir, ["system", "post-commit"], id, command)
          }
        }
        if (EDIT_TOOLS.has(event.tool)) {
          await runCtxHook(dir, ["system", "check-task-completion"], id)
        }
      }),
    ]

    // Wait for the registrations so a rejected one fails setup, where
    // OpenCode logs it, instead of becoming an unhandled rejection.
    return Promise.all(registrations).then(() => undefined)
  },
} satisfies Plugin.Plugin
