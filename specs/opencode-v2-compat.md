# Spec: OpenCode 2 Compatibility

Tracking issue: ActiveMemory/ctx#210.

## Problem

OpenCode 2 (published from `anomalyco/opencode` as v2.2.0 onward;
v2.4.3 at the time of writing) is not a release-notes bump: it
diverged from the 1.x line by roughly 7,000 commits and re-architects
the CLI around a background service that serves every project. GitHub
still marks 1.19.x "Latest" and npm's `opencode-ai@latest` is 1.x, so
users opt in, but the ctx integration has to work on both.

Probing a stock `ctx setup opencode --write` against a live v2.4.3
install showed:

| Piece | On OpenCode 2 |
|---|---|
| Plugin `.opencode/plugins/ctx.ts` | **Fails to load**: "Plugin must export a default definition with an id and an effect or setup function". No ctx lifecycle hook runs. |
| Skills `.opencode/skills/` | Load unchanged (all 50). |
| `AGENTS.md` | Read unchanged. |
| MCP server | Connects. OpenCode 2 starts MCP servers per project location with that location as cwd, so `.context/` resolves. |
| MCP config | Read via a legacy normalizer. OpenCode 2's native shape is `mcp.servers.<name>` with `disabled`; ctx writes `mcp.<name>` with `enabled`. When a legacy and a native entry share a name and differ, OpenCode 2 records a config conflict. |

OpenCode's own migration guide is explicit: "V1 plugin
implementations do not run in V2."

## Approach

Choose an OpenCode generation at setup time and deploy the matching
plugin and MCP shape. Skills and `AGENTS.md` are version-independent
and unchanged.

### 1. Choosing the generation

`internal/cli/setup/core/opencode/version.go`, in this order:

1. `CTX_OPENCODE_MAJOR` (1 or 2). Any other value is an error and
   nothing is deployed.
2. `opencode --version` on PATH. The probe is killed after 5 s and
   setup waits at most 5 s more for its output to close. Only a line
   that is a version counts (`1.18.18`, `opencode v2.4.3`), so a launcher
   banner carrying some other dotted number is not taken for it. A
   future major gets the OpenCode 2 plugin.
3. The generation an earlier setup run left behind: if the global
   config already holds `mcp.servers.ctx`, keep OpenCode 2. Without
   this, re-running setup from a shell where `opencode` is not on
   PATH would replace a working OpenCode 2 plugin with one OpenCode 2
   refuses to load.
4. OpenCode 1, the generation ctx shipped before detection existed.

Setup always prints which generation it chose and how (detected,
selected by the variable, kept, or assumed), and the detected line
names the installed major separately from the plugin generation, so
a fallback never reads as a detection.

### 2. Plugin

A second embedded source,
`internal/assets/integrations/opencode/plugin-v2/index.ts`, deployed
to the same `.opencode/plugins/ctx.ts` so re-running setup after
upgrading OpenCode replaces the 1.x plugin in place. It stays
dependency-free (type-only import of `@opencode/plugin`;
`Plugin.define` is an identity function).

| OpenCode 1 | OpenCode 2 |
|---|---|
| `event` → `session.created` | `ctx.session.hook("prompt")`, first prompt of each session |
| `event` → `session.idle` | `ctx.session.hook("experimental.idle")` |
| `tool.execute.after` | `ctx.tool.hook("execute.after")` |
| `experimental.session.compacting` | no hook: a session instruction entry |
| BunShell `ctx.$` | `node:child_process` `execFile`, cwd `ctx.location.directory` |

**Once-per-session work runs from the `prompt` hook, not from
`session.created`.** Two properties of OpenCode 2, both observed
live, rule the event out. Its event stream is server-wide: a plugin
instance for project A receives `session.created` for a session in
project B, so acting on it would write A's context into B's session.
And plugins load lazily, so the first session after a load is
created before any subscription exists and its event is never
delivered. The `prompt` hook is scoped to the plugin's location,
runs for every session including ones older than the plugin, and is
awaited before the model request.

**Context across compaction is a session instruction entry.** The
v1 plugin re-runs `ctx system bootstrap` on every compaction and
pushes the output into the compaction prompt, where it survives only
if the summary keeps it. The v2 plugin writes the bootstrap output
once per session with `ctx.session.instructions.entry.put`, under
the key `ctx`. OpenCode 2 renders the entry as `<context key="ctx">`
in the session's instructions on every request, makes it part of the
baseline that survives compaction, copies it into forks, and skips a
repeat write of an unchanged value. The v2 plugin registers no
compaction hook and runs nothing when a session compacts.

On a session's first prompt the plugin runs `ctx system bootstrap`
(capped at 5 s, because the prompt waits on it), writes the entry,
then starts the `ctx agent` warm-up without waiting for it. A failed
attempt (no `.context/`, no git worktree, write refused) is forgotten
and retried on the next prompt. Concurrent prompts for one session
share one attempt.

**Hook calls carry the hook-JSON envelope.** `ctx system
post-commit`, `check-task-completion` and `check-persistence` read
`{"session_id", "tool_input": {"command"}}` from stdin. Without it,
`post-commit` has no command to match and does nothing, and the two
checks file every session under one "unknown" id. The v2 plugin
supplies the envelope, as the Pi extension does
(`specs/pi-cli-integration.md`, "Hook envelope requirement"). The v1
plugin closes stdin empty; that is a known open bug tracked in
`TASKS.md` and is left to its own change.

**`post-commit` is gated on the shell call's exit code.** OpenCode 2
reports a shell command that exits non-zero as a *completed* tool
call, with the exit code at `result.output.exitCode`. The plugin
runs `post-commit` only when the shell call containing `git commit`
exited 0, so a plain failed `git commit` no longer triggers it. The
code belongs to the whole call, which is a known limit for chained
commands: `git commit && git push` with a failing push is skipped
although a commit happened, and `git commit || true` with nothing
staged still triggers. The v1 API exposes no exit code at all. The
`patch` tool, new in OpenCode 2, counts as an edit.

### 3. MCP config

For OpenCode 2, write `mcp.servers.ctx` =
`{type: "local", command, disabled: false}` and remove ctx's own
legacy `mcp.ctx`, avoiding the normalizer conflict.

For OpenCode 1, write `mcp.ctx` as before and remove ctx's own
`mcp.servers.ctx` if an OpenCode 2 run left one, dropping the
`mcp.servers` container when that empties it: OpenCode 1 reads every
key under `mcp` as a server. With no OpenCode 2 entry present,
OpenCode 1 output is byte-for-byte what it was.

In both directions the user's other entries, legacy or native, are
untouched. When writing for OpenCode 1, a legacy server the user
happens to have named `servers` (it carries a `type`) is recognized
as a server, not as the container. OpenCode 2 itself reserves
`mcp.servers` for the container, so that name cannot hold a server
there.

### 4. Gates

`tools/typecheck/opencode-v2` typechecks the plugin against the
pinned `@opencode/plugin` in CI, alongside the existing OpenCode 1
gate. It catches a renamed hook, a changed event field, and a change
to the instruction-entry call. It cannot catch a renamed built-in
tool or a changed shell input or result shape, which the SDK types
as plain strings and `unknown`; the gate's README lists those as
manual checks for an SDK bump.

## Decisions

- **Version-detected deploy over one dual-export plugin.** OpenCode's
  guide allows one default export carrying both `setup()` (v2) and
  `server()` (v1), but 1.x only accepts that object entrypoint from
  1.18.29. Every 1.x user older than that would lose the
  integration. Detection keeps all 1.x users working.
- **Default to OpenCode 1 when nothing is detected and nothing is
  kept.** 1.x is still the promoted release; `CTX_OPENCODE_MAJOR=2`
  covers machines where the binary is not on PATH at setup time.
- **A session instruction entry instead of a compaction hook.**
  Re-injecting on every compaction costs a subprocess and a prompt
  addition each time, and the text still depends on the summarizer
  keeping it. The entry is written once and OpenCode 2 preserves it
  by construction. The cost moves: the bootstrap output (about 750
  bytes, roughly 200 tokens) sits in the session's instructions for
  every request. That part of the prompt is stable, so providers
  with prompt caching bill it at the cached rate. The entry API is
  marked experimental upstream; the pinned typecheck gate fails if
  its shape changes. If a write ever fails at runtime the session
  simply has no entry, and `AGENTS.md`, which OpenCode 2 also keeps
  in the instructions, still tells the agent how to find
  `.context/`.
- **The entry value is the unmodified `ctx system bootstrap`
  output.** The plugin stays a shim with no formatting logic of its
  own, and OpenCode 1 and 2 give the agent the same text.
- **No refresh while a plugin instance lives.** The entry is
  rewritten only when a plugin instance first sees the session, so
  an inventory change mid-session reaches the agent after OpenCode
  restarts. OpenCode 2 then records it as one "context changed"
  notice instead of rewriting the cached instructions.
- **One trigger for session start.** Subscribing to `session.created`
  as well would start the warm-up slightly earlier in interactive
  use, at the price of a location filter, a second code path and a
  shared in-flight state between them. The first prompt is early
  enough, and `ctx system bootstrap` takes tens of milliseconds.
- **Hook output stays discarded.** With the envelope, `post-commit`
  now emits its nudge, but the plugin does not surface hook stdout
  to the agent, matching the v1 plugin and the Pi extension.
  Surfacing it is a separate feature.

## Verification

Against live installs on the same machine, with a logging `ctx` shim
on the OpenCode 2 service's PATH that records each call's cwd,
arguments and stdin, and a free model that needs no credentials:

- **Setup, OpenCode 2.4.3**: reported "OpenCode 2.x detected",
  deployed the v2 plugin, and migrated a pre-existing legacy
  `mcp.ctx` into `mcp.servers.ctx`. OpenCode 2 listed the plugin
  under ID `ctx`, connected the MCP server, loaded all 50 skills, and
  logged no warnings or errors. Re-running setup with `opencode`
  removed from PATH reported "keeping the existing OpenCode 2 setup"
  and left the v2 plugin in place.
- **Session start**: the first session after a service restart (the
  plugin not yet loaded) ran `system bootstrap` once, then
  `agent --budget 4000`.
  `GET /api/experimental/session/<id>/instructions/entries` listed
  key `ctx` with the bootstrap output.
- **Tool hooks**, one session driven to run a failing `git commit`,
  write a file, then `git add` and `git commit`: no call for the
  failed commit; `system check-task-completion` after the write;
  `system post-commit` after the successful commit, with the commit
  command in the envelope; `system check-persistence` and
  `system check-task-completion` on idle. Every hook call carried the
  session id.
- **Compaction**, triggered through the API: no ctx call. Afterwards
  the entry was still listed and the model quoted the entry's
  `context_dir` line without using a tool.
- **Repeat write**: after a service restart the next prompt in the
  same session ran `system bootstrap` once and wrote the same value;
  the session gained no "instructions updated" notice.
- **Other projects**: a session created in a second project while
  the first project's plugin was loaded caused no ctx call from the
  first project and had no instruction entries. A throwaway probe
  plugin confirmed the first project's instance does receive that
  session's `session.created` event, which is why the plugin does
  not subscribe to it.
- **OpenCode 1.18.18**: setup reported "OpenCode 1.x detected",
  wrote the legacy MCP shape, removed a seeded `mcp.servers.ctx`
  along with its emptied container, and deployed the v1 plugin;
  OpenCode 1 listed the MCP server.

Notes for re-verification: `opencode run --archived` creates the
session without emitting `session.created`. The compaction endpoint
needs a JSON body: `POST /api/session/<id>/compact` with `{}`.
Requests to the service select a project with the
`x-opencode-directory` header.

## Non-Goals

- OpenCode 2's desktop/GUI plugins and TUI plugins.
- Promoting OpenCode 2 to the default before upstream does.
- JSONC tolerance in `opencode.json` (tracked separately).
- Fixing the OpenCode 1 plugin's missing hook envelope (tracked
  separately in `TASKS.md`).
- Surfacing hook nudges to the agent in OpenCode.
