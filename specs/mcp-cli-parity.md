# Spec: MCP reaches CLI parity through a command bridge

## Problem

The MCP server exposes 15 tools. They cover 11 of the 42 top-level
`ctx` commands, most of them partially, and the tool set has not grown
since MCP v0.2 (March 2026) apart from hardening and the provenance
fix (#199). Everything `ctx` gained since then is unreachable for an
agent that talks to `ctx` over MCP only: dream, handover, the knowledge
base, skills, the memory bridge, the hub connection, journal import and
selective reading, trace, change, usage, and doctor.

Three things keep the gap open:

1. **Every tool is hand-written three times** (definition, route,
   handler), and the handler re-renders output the CLI already renders
   in `internal/write/*`. The CLI's logic takes a `*cobra.Command` as
   its output sink, so a handler cannot call it without one.
2. **Nothing detects the gap.** A new CLI command ships without an MCP
   equivalent and no test notices. `TASKS.md` (Phase MCP-V3) already
   asks for a tool-coverage drift check.
3. **Some CLI paths are unsafe inside a long-lived server**:
   `ctx memory status` calls `os.Exit(2)` on drift, `ctx dream` runs an
   LLM executor for minutes, `ctx journal import --all` can outlive any
   client timeout, and the single-threaded server would block on each.

## Approach

### 1. Command bridge

A bridged tool runs the real cobra command in-process and returns what
it printed. `internal/mcp/bridge` holds the mechanism:

- `bridge.Tool` declares one tool: its name, description key, the
  constructor of the cobra command it runs (`func() *cobra.Command`),
  its parameters, fixed arguments, and MCP annotations.
- `bridge.Param` maps one MCP argument to either a positional argument
  or a flag (`string`, `number`, or `boolean`), with a length cap. A
  boolean is passed whenever the client sends it, `false` included, so
  an explicit `false` overrides a `.ctxrc` default.
- `bridge.Argv` validates the MCP arguments against the declaration
  and builds the argument vector. Flags are emitted as
  `--name=value`; positionals follow a `--` separator, so no value can
  be read as a flag by cobra.
- `bridge.Exec` attaches a fresh command to a synthetic root that
  carries the persistent `--tool` flag and the same pre-run gate as the
  real root, points stdout and stderr at a buffer, gives it an empty
  stdin, and executes. The tool result is the buffer; a returned error
  becomes an MCP tool error whose text is the buffer followed by the
  error. A panic in the command is recovered and returned as an error:
  one command must not end a long-lived server.

A declaration also carries what the command cannot enforce for an MCP
client:

- `InProject` on a path argument: the path must stay inside the
  project root. A `..` element is refused outright, and symbolic links
  are resolved (through the deepest existing ancestor for a path that
  does not exist yet) before the comparison.
- `Content` on free text that ends up in context files: Markdown
  structure is escaped with `sanitize.Content`, as `ctx_add` does.
- `Enum`: advertised in the schema and enforced before the command
  runs.
- `OneOf` / `Conflicts` on the tool: "give `session` or `all`", which
  a flat JSON Schema cannot say. Without it a bare call returned the
  command's help text as a success. A boolean sent as `false` is
  passed on but does not count as choosing that alternative.
- `Stage` on an argument: turns inline content into the file the
  command reads. `draft` on the dream tools is written to a scratch
  file under `.context/state/`, passed as `--json-file`, and removed
  once the command has run, so a client that cannot create files can
  complete a promote action and a preview leaves nothing behind.
  Staging runs only after every argument and rule has passed.
- `Timeout` on the tool: cancels the command's context. The hub
  commands call the hub under `cmd.Context()`
  (`internal/cli/connection/core/callctx`) instead of
  `context.Background()`, so a hub that accepts the connection and
  stalls costs 30 seconds, not the server.

A fresh command per call means no flag state survives between calls.
Parity holds by construction: flag defaults, argument validation,
`.ctxrc` handling, and rendering are the CLI's own.

The pre-run gate (context directory exists, is initialized, lives in a
git tree; commands annotated `AnnotationSkipInit` are exempt) moves
from the closure in `internal/bootstrap/cmd.go` to
`internal/cli/gate`, unchanged, so the real root and the bridge root
call one function.

`internal/mcp/bridge/catalog` lists the bridged tools, one file per
area. It is the only package that imports the CLI command packages.
`def/tool.Defs()` appends the catalog's generated definitions to the
hand-written ones (`Core`) and the native ones (`Native`), and
`route/tool.DispatchCall` falls through to the catalog, then to the
native tools, for names its switch does not know.

The catalog's tests check each declaration against its command: every
declared flag exists with a matching type, and the positionals satisfy
the command's argument validator. A CLI flag rename fails a test
instead of a tool call.

### 2. Native tools where the CLI has no command

Seven read-only operations have no CLI command to bridge. They are
implemented in `internal/mcp/handler`, like `ctx_search` and
`ctx_next`:

| Tool | Reads |
|------|-------|
| `ctx_dream_status` | lock, last run, pending-proposal count under `dreams/`, and the last background pass's log |
| `ctx_handover_latest` | newest file under `.context/handovers/` |
| `ctx_handover_list` | handover files, newest first |
| `ctx_kb_topics` | topic pages under `.context/kb/` |
| `ctx_kb_read` | one topic page |
| `ctx_kb_search` | case-folded literal search under `.context/kb/` |
| `ctx_skill_get` | one installed skill's `SKILL.md` |

Two tools start a detached `ctx` process through
`internal/exec/daemon` and return at once, because the work outlives a
tool call: `ctx_dream_run` (the pass runs an LLM executor) and
`ctx_journal_import` with `all` and without `dry_run` (the path
`SessionEnd` already uses). The server starts the process through `entity.MCPDeps.Spawn`, which
tests replace. The child's stdout and stderr go to
`.context/state/mcp-<command>.log` (`daemon.StartLogged`) and the
server waits for it in the background, so it leaves no zombie.

"Started" says nothing about the outcome: the pass may not be due, may
find nothing to do, or may fail its bounds check. `ctx_dream_status`
therefore shows the log of the last pass started over MCP, and reports
a running pass by probing the notebook lock, which the OS drops when a
pass dies, rather than by leftover staging files.
`ctx_journal_source` shows imported sessions as they arrive.

### 3. `ctx memory status` can report without exiting

`status.Run` calls `os.Exit(2)` on drift. The report moves to
`internal/cli/memory/core/status.Report`, which prints the same text
and returns the drift flag; `Run` calls it and keeps the exit, so the
CLI's output and exit code are unchanged. `ctx_memory_status` runs the
status command with its run step replaced by `Report`: drift is a line
in a successful result.

### 4. Coverage test

`internal/config/mcp/parity` is the ledger: `Covered` maps a CLI
command path to the MCP tools that expose it, `Excluded` maps a path
to one of six reasons, and `MCPOnly` lists the tools with no command.

`internal/compliance` walks the real command tree
(`bootstrap.Initialize(bootstrap.RootCmd())`) and requires that

- every visible, runnable command path is in exactly one of `Covered`
  and `Excluded`;
- no ledger entry names a command that does not exist;
- every MCP tool is in `Covered` or `MCPOnly`, and the ledger names no
  undefined tool.

A new CLI command fails the test until someone decides which it is.

## Tool surface

One tool per operation, named `ctx_<command>_<subcommand>`, following
the convention in `internal/config/mcp/tool`. Per-operation tools keep
`readOnlyHint` / `destructiveHint` accurate, which clients use for
auto-approval.

New tools (51). R = read-only, D = destructive.

| Area | Tools |
|------|-------|
| Agent packet and context files | `ctx_agent` R, `ctx_load` R, `ctx_index` R, `ctx_disclosure_inspect` R, `ctx_sync` R |
| Dream | `ctx_dream_run`, `ctx_dream_status` R, `ctx_dream_review` R, `ctx_dream_preview` R, `ctx_dream_accept`, `ctx_dream_reject`, `ctx_dream_amend` |
| Handover | `ctx_handover_write`, `ctx_handover_latest` R, `ctx_handover_list` R |
| Knowledge base | `ctx_kb_topics` R, `ctx_kb_read` R, `ctx_kb_search` R, `ctx_kb_note`, `ctx_kb_topic_new`, `ctx_kb_reindex` |
| Skills | `ctx_skill_list` R, `ctx_skill_get` R, `ctx_skill_install`, `ctx_skill_remove` D |
| Memory bridge | `ctx_memory_status` R, `ctx_memory_diff` R, `ctx_memory_sync`, `ctx_memory_import` |
| Hub connection | `ctx_connection_status` R, `ctx_connection_publish`, `ctx_connection_sync`, `ctx_connection_subscribe` |
| Journal | `ctx_journal_get` R, `ctx_journal_search` R, `ctx_journal_import` D, `ctx_journal_lock`, `ctx_journal_unlock` |
| Provenance | `ctx_trace` R, `ctx_trace_file` R, `ctx_trace_tag`, `ctx_change` R |
| Diagnostics | `ctx_usage` R, `ctx_doctor` R, `ctx_sysinfo` R |
| Existing areas | `ctx_remind_add`, `ctx_remind_dismiss` D, `ctx_task_archive`, `ctx_task_snapshot`, `ctx_steering_list` R, `ctx_steering_preview` R |

`ctx_dream_preview` is `ctx dream accept --dry-run` with the draft
given as `json_file` or `draft`: it prints the entry the draft would
add and changes no context file. `ctx_dream_amend` takes `dry_run` for
the same preview under a different action.

`ctx_sync` is read-only: the command reports what is out of step and
writes nothing, with or without `--dry-run`.

**Annotations.** MCP reads an omitted `destructiveHint` as true, so a
`bool` with `omitempty` cannot say "writes, but does not destroy".
`proto.ToolAnnotations.DestructiveHint` becomes a pointer, and every
bridged tool that is not read-only states the hint, true or false.
The 15 existing tools are unchanged.

`ctx_agent` always passes `--cooldown 0`: the cooldown suppresses
repeated hook output, and a tool call that returns nothing is a bug to
its caller.

### Deliberately not exposed

Listed in `parity.Excluded`, each with one of these reasons:

- **Configures or debugs this machine's integrations**
  (`ReasonSetup`): `init`, `setup`, `serve`, `loop`, `config *`,
  `hook *`, `permission *`, `trigger *`, `steering add|init|sync`,
  `mcp serve`.
- **Hub server administration** (`ReasonAdmin`): `hub *`,
  `connection register` (takes the admin token).
- **Encrypted scratchpad** (`ReasonScratchpad`): `pad *`. An MCP
  client must not get a decrypting read path.
- **Runs until interrupted** (`ReasonStream`): `watch`,
  `connection listen`. `usage --follow` is the same case; the flag is
  not declared on `ctx_usage`.
- **Human-facing help text** (`ReasonHelp`): `guide`, `why`.
- **Prints a skill invocation** (`ReasonSkill`): `kb ask`,
  `kb ground`, `kb ingest`, `kb site-review`. The pass itself is the
  skill.
- **Bulk rewrite or out-of-tree write a person reviews**
  (`ReasonRewrite`): `fmt`, `disclosure apply`,
  `journal site|obsidian`, `memory publish|unpublish` (writes the
  agent's own `MEMORY.md`), `trace hook` (git hooks).
- **Housekeeping run by a person, a hook, or CI**
  (`ReasonMaintenance`): `prune`, `journal sync`,
  `journal schema check|dump`, `remind normalize`.

## Behavior

### Edge cases

| Case | Expected behavior |
|------|-------------------|
| Unknown argument name | Ignored, like every existing tool |
| `false` for a boolean | Passed as `--flag=false`, overriding a `.ctxrc` default |
| Required argument missing or empty | Tool error naming the argument; command not run |
| Argument of the wrong JSON type | Tool error naming the argument and the expected type |
| String longer than its cap | Tool error (`InputTooLong`) |
| Value starting with `-` | Passed after `--` (positional) or as `--flag=value`; never parsed as a flag |
| Number that is not an integer, is negative, or is beyond 2^53 | Tool error; numeric arguments are declared `integer` and are all counts, budgets, or IDs |
| Command returns an error | `isError: true`; text is captured output, then the error |
| Command panics | Recovered; `isError: true` naming the command |
| Command writes through `cmd.ErrOrStderr()` | Captured with stdout, in order |
| Command warns through `log/warn` | Goes to the server's stderr, which MCP hosts show in their server log; not part of the result |
| Value outside an argument's enum | Tool error listing the allowed values; command not run |
| Path argument outside the project | Tool error; command not run |
| None, or more than one, of a tool's alternative arguments | Tool error naming them; command not run |
| Call asks for JSON through an argument the tool declares (`json`, or `format=json`) | Result is the command's JSON output alone: no governance lines appended. `ctx_usage` emits JSON Lines |
| Hub accepts the connection and stalls | The call fails after 30 seconds |
| Command reads stdin | Reads EOF; bridged commands that prompt get their `--yes` flag as a fixed argument |
| `.context/` missing, uninitialized, or no `.git` | The gate's CLI error, as a tool error |
| `ctx_dream_run` while a pass holds the lock | The detached process prints "locked" and exits; `ctx_dream_status` shows the lock and that output, added below the running pass's own |
| A background command started while an earlier run of it is still going | Both append to the one log; neither cuts the other's output. The log is emptied by the next start that finds no run of that command this server started still going. It is emptied through its own descriptor, before the appending one is opened: a file opened for appending cannot be truncated on Windows |
| `ctx_kb_read` with a grouped topic (`group/topic`) | The page, as for a top-level topic; `ctx_kb_topics` lists it under that path, using the CLI's own enumeration (`reindex.ListTopics`) |
| `ctx_kb_read` with a path that is not in plain form (`..`, absolute, `a//b`, trailing slash, `.`) | Tool error "invalid topic name"; no file read |
| Inline dream draft with an `id` that cannot name a file (`../x`, `/`, `.`) | Tool error "invalid id"; nothing staged |
| `ctx_skill_install` of a name that is already installed | The new copy replaces the skill once it is complete; a failed copy leaves the skill as it was |
| `ctx_memory_status` with drift | Normal result containing the drift line; not an error |
| Control characters in output | Returned as the CLI printed them; the write packages already sanitize untrusted content |

### Validation

All validation of MCP arguments happens in `bridge.Argv` before any
command is built. Strings are capped at `cfg.MaxOptsFieldLen` unless
the parameter declares `cfg.MaxContentLen` (free text such as handover
sections), `cfg.MaxNameLen` (identifiers), or `cfg.MaxQueryLen`
(search text). Domain validation stays in the command.

Two validations the commands lacked are fixed at the source, because
the CLI had the same holes:

- **Skill names.** `skill.Load`, `skill.Remove`, and `skill.Install`
  joined the name into a path unchecked: `ctx skill remove ..` deleted
  `.context/`, and a manifest named `../../x` installed outside the
  skills directory. A name must now be a single folder name, a skill
  directory that is a symbolic link is refused, links inside an
  install source are skipped, and a source that contains the skills
  directory (which copied the destination into itself) is refused.
  The first form of these checks was incomplete (PR #250 review):
  - The name check rooted the name and compared its last element,
    which `/` passes; joined to the skills directory, `/` is the
    skills directory, so `ctx skill remove /` deleted every skill. The
    check is now `filepath.IsLocal`, a single element, and not `.`.
    A name ending in a dot or a space is refused as well: Windows
    drops both, so `...` could open the skills directory.
    The inline dream draft's `id` used the same pattern and is checked
    the same way.
  - The "source contains the skills directory" test compared the
    source as given with an absolute skills directory, so a relative
    source (`.`), the usual input, was never refused: the copy ran
    into itself until the path was too long, and the cleanup then
    deleted the skill that was already installed. Both paths are now
    made absolute and link-free, and each directory from one upwards
    is compared with the other as a file (`os.SameFile`), so a
    spelling in another case on a case-insensitive filesystem is the
    same directory. `filepath.Rel` is not used: between absolute
    paths it fails only across Windows volumes, where neither path
    can contain the other and the install should go ahead.
  - A source that is the installed skill, or lies inside it, is
    refused: each file was truncated before it was read.
  - An install copies into a staging directory beside the skill
    (`.install-<random>`) and renames it into place, moving an
    existing skill aside first and deleting it only afterwards. A
    failed install therefore cannot damage an installed skill. The
    consequence is that a reinstall replaces the skill instead of
    writing over it: files the new source lacks are gone.
    A staged copy without a `SKILL.md` (the source's manifest was a
    symbolic link, which is read but never copied) is not moved into
    place. `LoadAll` skips `.install-*` folders, so what a killed
    install leaves behind does not break `ctx skill list`. Two
    installs of one name at the same time are not coordinated.
- **Commit references.** `ctx trace <commit>` passed the reference to
  `git rev-parse` and `git log` as a bare argument, so
  `--output=FILE` rewrote FILE. The trace package now refuses a
  reference that starts with a dash before git runs. The check is in
  Go rather than git's `--end-of-options`, which the oldest supported
  git (2.18) does not have. `ctx trace` also reports a reference that
  does not resolve as an error instead of printing an empty record.

### Governance

A bridged tool that writes context (`Writes: true`) calls
`Session.RecordContextWrite` when the call succeeded and was not a dry
run, so the "N tool calls since last write" advisory is not reset by a
write that did not happen. `ctx_agent` and `ctx_load` record
`RecordContextLoaded`.

## Alternatives considered

- **Hand-written handler per tool** (the existing shape). Rejected:
  about 18k lines of CLI logic take a `*cobra.Command`; re-rendering
  51 operations duplicates `internal/write/*` and drifts on the next
  CLI change. The seven native tools above keep this shape because
  they have nothing to bridge.
- **Spawn the `ctx` binary per call.** Rejected for the default path:
  full isolation, but tests would need a built binary and every call
  pays process start. Kept for the two operations that must outlive
  the call.
- **One tool per area with an `action` argument** (about 15 tools
  instead of 51). Rejected: a mixed tool cannot be `readOnlyHint`, so a client
  must approve `ctx_dream` to read status; per-action required
  arguments cannot be expressed in the schema; it breaks the
  `ctx_<subcommand>` convention. Cost accepted: a longer tool list.

## Non-goals

- New CLI commands. Operations without one are MCP-native and
  read-only.
- Giving an MCP-only client a way to write project artifacts. A
  promote, promote-skill, or merge proposal is completed by a file
  that already exists in the project (`file`); only the JSON draft has
  an inline form.
- New MCP prompts or resources.
- `.ctxrc` knobs for MCP defaults (tracked separately in Phase MCP-V3).
- Changing the output of the 15 existing tools.

## Testing

- `internal/mcp/bridge`: `Argv` table tests (types, required, caps,
  enum, flag injection, positional order, fixed args, one-of and
  conflict rules, project confinement including symlinks, content
  escaping, staging) and `Exec` tests (stdout and stderr capture,
  error text, empty stdin, the gate, panic recovery, timeout).
- `internal/mcp/bridge/catalog`: every tool has a description, a
  unique name, a command constructor that builds, flags that exist on
  that command with a matching type, and positionals that satisfy the
  command's argument validator.
- `internal/mcp/server`: end-to-end `tools/call` against a temporary
  project for every area, the seven native tools included, plus one
  test per security property: git option injection through
  `ctx_trace`, skill-name traversal, file-argument confinement,
  JSON output without governance text, drift on `ctx_memory_status`
  without a process exit. A test checks that `docs/cli/mcp.md` has a
  section for every listed tool that names every argument.
- `internal/skill`, `internal/trace`, `internal/exec/daemon`,
  `internal/cli/gate`: the source-level fixes and helpers.
  For skills: separator-only names, the project root as source in
  every spelling (`.`, `./`, absolute, through a link), the installed
  copy as source, and a failed reinstall leaving the skill intact.
- `internal/mcp/server` (`spawn_test.go`): two overlapping runs of one
  command share a log without loss or NUL bytes, and the log starts
  afresh once neither is running.
- `internal/compliance`: the coverage tests.
- `make lint` and `make test` green.

## Docs

`docs/cli/mcp.md` (tool reference; a server test fails when a listed
tool or one of its arguments is missing from it),
`internal/mcp/README.md` and `internal/mcp/doc.go` (catalog and "how
to add a tool"), the `doc.go` of every touched package, a decision
record for the bridge, and Phase MCP-P in `TASKS.md`.

No skill changes: the bundled skills drive the CLI, and this change
adds no CLI surface.
