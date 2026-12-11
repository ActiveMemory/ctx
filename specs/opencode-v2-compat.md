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
plugin. The MCP entry, skills and `AGENTS.md` are the same for both
generations.

### 1. Choosing the generation

`internal/cli/setup/core/opencode/version.go`, in this order:

1. `CTX_OPENCODE_MAJOR` (1 or 2). Any other value is an error and
   nothing is deployed.
2. `opencode --version` on PATH. The probe is killed after 5 s and
   setup waits at most 5 s more for its output to close. Only a line
   that is a version counts (`1.18.18`, `opencode v2.4.3`), so a
   launcher banner carrying some other dotted number is not taken for
   it. Output is parsed even when the probe reports an error, since a
   launcher can print the version and still exit non-zero. A preview
   build's stamp (`0.0.0-<channel>-<build>`) names no major and reads
   as not detected: both generations publish previews under it. A
   future major gets the OpenCode 2 plugin.
3. The plugin an earlier setup run deployed in this project: if
   `.opencode/plugins/ctx.ts` imports `@opencode/plugin`, keep
   OpenCode 2. Without this, re-running setup from a shell where
   `opencode` is not on PATH would replace a working OpenCode 2
   plugin with one OpenCode 2 refuses to load. The plugin file is the
   evidence, not the MCP config: the config merge can fail
   independently (a JSONC file, a symlink) and is shared by both
   generations.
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
v1 plugin re-runs `ctx system bootstrap` (and, since
specs/eocc-short-context-regime.md, `ctx agent --budget 4000`) on
every compaction and pushes the output into the compaction prompt,
where it survives only if the summary keeps it. The v2 plugin writes the bootstrap output
once per session with `ctx.session.instructions.entry.put`, under
the key `ctx`. OpenCode 2 renders the entry as `<context key="ctx">`
in the session's instructions on every request, makes it part of the
baseline that survives compaction, copies it into forks, and skips a
repeat write of an unchanged value. The v2 plugin registers no
compaction hook and runs nothing when a session compacts.

Subagent sessions (those with a parent) are skipped by the prompt
and idle hooks. Preparing each would cost a bootstrap, an entry and
a warm-up per subagent, and their idle events would advance nudge
counters meant to count the user's turns. Edits and commits a
subagent makes still reach ctx through the tool hook. A forked
session has no parent and is prepared like any other. An automation
run that starts a subagent is created with a parent too, so the
prompt and idle hooks skip it as well.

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

Real session ids have two consequences on the Go side, both handled
here. `ctx hook pause` and `ctx hook resume`, run by hand from a
skill, get no envelope and used to file their marker under
"unknown", which the plugin's hooks (now on the real id) would never
find; interactive session-id resolution (`session.ResolveID`)
therefore falls back to `OPENCODE_SESSION_ID`, which OpenCode 2
exports to the shell commands it runs (`session.ReadID` stays
stdin-only for hook-envelope callers such as the unknown-subcommand
relay). And `ctx prune` recognized session-scoped state files by
UUID only; it now also recognizes OpenCode 2's `ses_` ids, so those
files are pruned alongside UUID-named ones instead of accumulating.

The plugin runs ctx with `windowsHide`, because OpenCode 2's
background service has no console and each call would otherwise open
a window on Windows. OpenCode must be started from the project root:
ctx resolves `.context/` from the launch directory and does not walk
up, the same limit the v1 plugin documents.

**`post-commit` is gated on the shell call's exit code.** OpenCode 2
reports a shell command that exits non-zero as a *completed* tool
call. Where the exit code sits depends on the version: OpenCode
2.3.0 onward puts it at `result.output.exitCode`, OpenCode 2.2.x at
`result.output.exit`, and both keep a copy at `result.metadata.exit`.
The plugin takes the first number it finds, in that order (issue
#216). The 2.2.x shape was read from OpenCode's source and observed
by a user on 2.2.5; live verification here was on 2.4.3 only. The plugin
runs `post-commit` only when the shell call containing `git commit`
exited 0, so a plain failed `git commit` no longer triggers it. The
code belongs to the whole call, which is a known limit for chained
commands: `git commit && git push` with a failing push is skipped
although a commit happened, and `git commit || true` with nothing
staged still triggers. A shell call OpenCode moves to the background
(over its two-minute foreground limit, or run with
`background: true`) completes with a null exit code and reports its
result later as a message, so a commit it makes is missed. The v1 API exposes no exit code at all. The
`patch` tool, new in OpenCode 2, counts as an edit.

### 3. MCP config

One shape for both generations: `mcp.ctx` =
`{type: "local", command, enabled: true}`, the entry ctx has always
written. OpenCode 2 reads it through its legacy normalizer, and
OpenCode 1 output is byte-for-byte what it was.

Setup never creates OpenCode 2's native `mcp.servers` container.
Both generations read the same global file, and OpenCode 1 before
1.18.24 rejects the whole config ("Configuration is invalid") when
the container is present, so writing it for OpenCode 2 would break
those releases on any machine that has both, or that rolls back.
(1.18.24 added a compatibility layer that lowers the container into
the OpenCode 1 shape; the legacy entry is still the only shape every
1.x reads.)

If the user's config already has the container with a `ctx` entry in
it, setup removes that entry and says so: `mcp.ctx` already serves
both generations, and a second `ctx` entry beside it only causes
trouble. OpenCode 2 flags a legacy and a native entry that share a
name and differ, and lets the native one win, so a stale native
entry would pin an old binary path. OpenCode 1.18.24 and later
compare the raw objects and log a conflict on every config load even
when the two agree (`enabled: true` against `disabled: false`). A
container the removal leaves empty is removed as well, so it cannot
trip an older OpenCode 1. A legacy server the user happens
to have named `servers` (it carries a `type`) is recognized as a
server, not as the container, and nothing is written into it. The
user's other entries, in either shape, are untouched.

Rewriting an existing config keeps its permissions. The file can
hold tokens, and a user who made it `0600` must find it `0600`
afterwards.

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
- **One MCP shape, the legacy one, for both generations.** An
  earlier draft wrote OpenCode 2's native `mcp.servers.ctx` and
  removed the legacy entry. Review showed, and a live OpenCode
  1.18.18 confirmed, that OpenCode 1 before 1.18.24 rejects any
  config containing `mcp.servers`, and the two generations share one
  global file. The legacy shape is the only one every release of
  both reads. If upstream ever drops the
  legacy normalizer, moving to the native shape becomes its own
  change, made when OpenCode 1 support is dropped.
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
  deployed the v2 plugin, and wrote `mcp.ctx` with no `mcp.servers`.
  OpenCode 2 listed the plugin under ID `ctx`, connected the MCP
  server and loaded all 50 skills. OpenCode 1.18.18, pointed at the
  same config file, also connected the MCP server. Re-running setup
  with `opencode` removed from PATH reported that it kept the
  OpenCode 2 plugin already deployed.
- **OpenCode 1 and the native container**: a config holding only
  `mcp.servers.ctx` made OpenCode 1.18.18 fail with "Configuration
  is invalid ... mcp.servers", which is why setup never creates it.
  OpenCode 1.18.33 (`opencode debug config`) accepts that config
  through the compatibility layer 1.18.24 added, and resolves it to
  `mcp.ctx`.
- **Duplicate `ctx` entry**: with `mcp.ctx` and `mcp.servers.ctx`
  both present and naming the same command, OpenCode 1.18.33 logged
  "configuration compatibility diagnostic" for
  `mcp.servers.ctx` on load. After setup ran on such a config
  (it printed the removal line and left only `mcp.ctx`), 1.18.33
  loaded it with no diagnostic and 1.18.18 listed the server.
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
- **Pause and subagents**, one session: the shell printed a
  non-empty `OPENCODE_SESSION_ID`; `ctx hook pause` run from the
  shell created `ctx-paused-<that id>`; a subagent launched in the
  same turn caused no bootstrap, no warm-up and no idle check of its
  own, while the parent's idle checks ran.
- **OpenCode 1.18.18**: setup reported "OpenCode 1.x detected",
  wrote the same `mcp.ctx` entry, and deployed the v1 plugin;
  OpenCode 1 connected the MCP server.

- **Windows 11, OpenCode 2.4.3** (reviewer's run on PR #211, with a
  logging `ctx.exe` on the service's PATH): detection through
  `opencode.exe` and through the npm `opencode.cmd` shim; the MCP
  entry written and connected with no diagnostic; bootstrap and
  warm-up once per session; both idle checks with the envelope;
  `ctx hook pause` under the real session id; `post-commit` only
  after a commit that exited 0; a subagent session left unprepared;
  the subdirectory launch failing as documented. Console windows:
  without `windowsHide` each plugin call opened a visible terminal
  window for about a second; with it, none in any call.

Not verified live: preview-build version stamps, a shell call that
OpenCode moves to the background, and `pwsh` 7 as the agent's shell
on Windows. Those rest on the upstream source and on unit tests.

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
- Resolving the global config directory the way OpenCode 2 does
  (`OPENCODE_CONFIG_DIR`, then `$XDG_CONFIG_HOME/opencode`); ctx
  uses `$OPENCODE_HOME` or `~/.config/opencode`, as before.
- Running ctx from the plugin by absolute path instead of by name
  (done since, for both OpenCode plugins and the Pi extension:
  `specs/opencode-v2-ctx-binary.md`).
- Keeping the Claude Code plugin warning that `ctx system bootstrap`
  can print out of the OpenCode instruction entry.
