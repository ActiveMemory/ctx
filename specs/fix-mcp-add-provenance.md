# Spec: MCP entry tools accept provenance

Issue: ActiveMemory/ctx#190.

`ctx_add` and `ctx_watch_update` cannot add a task, decision, or
learning for any schema-driven MCP client in a project without a
relaxing `.ctxrc`: entry validation demands fields the tool schemas
never advertise.

## Problem

### A. Provenance is required but not advertised

`entry.Validate` (`internal/entry/validate.go:44-58`) requires
`session_id`, `branch`, and `commit` for tasks, decisions, and
learnings unless `.ctxrc` `provenance_required` relaxes them; the
`rc.Provenance*Required` accessors default to true. The MCP layer
reads the three values only from tool arguments (`extract.Opts`), but
`EntryAttrProps` (`internal/mcp/server/def/tool/prop.go`) never
declares them. MCP clients send only what a schema advertises, so
every such call fails:

    learning missing required fields: --session-id, --branch, --commit

`ctx_watch_update` shares `EntryAttrProps` and the same validation,
and fails identically.

### B. `ctx_watch_update` does not advertise `section` or `priority`

Validation also requires `section` for tasks (`validate.go:62-65`).
`ctx_add` advertises `section` and `priority`; the `ctx_watch_update`
schema (`internal/mcp/server/def/tool/tool.go`) declares neither,
although its handler reads both. `ctx_watch_update type=task` fails
the same way for schema-driven clients: same defect class as A.

### C. What an MCP client can supply is weak, absent, or unsafe

- `session_id`: only the client can know it. Claude Code's hook relay
  puts the real ID in the agent's context on every prompt
  (`Session: … | Branch: … @ …`); clients without a relay have none.
  The server has no session identity to fall back on: `MCPSession`
  holds governance counters only, and `ctx_sessionevent start` merely
  resets them (`handler.SessionEvent` in
  `internal/mcp/handler/tool.go`).
- `branch` / `commit`: the server can resolve them from git itself,
  and its values are better than relayed ones: read at write time (a
  relayed commit predates any commit the agent made since the prompt)
  and never retyped by a model.
- `SanitizedOpts` (`internal/mcp/server/extract/extract.go`) promises
  sanitization for every text field but leaves `priority`, `section`,
  `branch`, and `commit` raw. `format.Task` writes priority, branch,
  and commit into the task line, and `insert.TaskAfterSection` writes
  an unmatched section as a new `### ` heading, so a line break in any
  of them forges task lines or headings in `TASKS.md`. Advertising
  `branch` and `commit` makes schema-driven clients send them.

## Approach

MCP layer only, apart from two shared helpers: the git resolver
step 2 shares with the hook relay (`gitmeta.CurrentHead`), and the
`entry.NeedsGitProvenance` predicate beside `entry.Validate`. The
CLI, `entry.Validate`, `.ctxrc`, and the relay's output are unchanged.

1. **Advertise** `section`, `priority`, `session_id`, `branch`, and
   `commit` in `EntryAttrProps`, so both entry tools declare every
   field validation can require from one definition.
2. **Resolve the git half server-side.** `handler.Add` and
   `handler.WatchUpdate` (`internal/mcp/handler`) fill `Branch` and
   `Commit` from `gitmeta.CurrentHead()` before validation, through
   one unexported helper, and only for entries that use the pair
   (`entry.NeedsGitProvenance`, beside `entry.Validate` and
   `entry.Write`): tasks, which store it, and decisions and learnings
   while `.ctxrc` `provenance_required` requires a branch or commit,
   which they need only to pass validation. Conventions,
   `section: Themes` declarations, and `ctx_watch_update`
   `type=complete` never start git. Both values must be unset: empty,
   blank, or `unknown` in any letter case. The hook relay
   (`provenance.Emit`) reads its branch and commit from the same
   function, so MCP-written provenance matches the CLI-plus-relay path
   by construction, including `unknown` when git cannot answer.
   `CurrentHead` is the relay's former
   `git.CurrentBranch()`/`git.ShortHead()`/`provenance.DefaultVal`
   logic, moved into `gitmeta` beside `ResolveHead` and free of cobra;
   `DefaultVal` is deleted. `ResolveHead` is not reused: it honours the
   CI replay overrides (`CTX_TASK_COMMIT`, `GITHUB_SHA`) that handover
   and closeout provenance use (`specs/cwd-anchored-context.md`),
   closeout and handover rely on its hard error, and it names a
   detached HEAD `detached` where the relay says `unknown`. Explicit
   values win, for an agent working in another checkout than the
   server's cwd, and the pair is resolved as a whole: one checkout
   never supplies the branch and another the commit, so a caller that
   passes only one gets the validation error for the other. That holds
   even when a lone branch names the server's own branch: a name does
   not identify a checkout (another clone can be on `main` at another
   commit), and a caller in the server's checkout gets the same pair by
   omitting both. No cache: caching would freeze `commit` at first use,
   the staleness this step removes. No timeout, as for every git call
   ctx makes: both commands are local and read-only.
3. **Flatten single-line fields.** A new `sanitize.Line(s, maxLen)`
   strips every control character, including the tab, CR, and LF that
   `StripControl` keeps for multi-line content, and caps the length on
   a rune boundary. `SanitizedOpts` applies it to `priority`,
   `section`, `branch`, and `commit`, capped by a new
   `cfg.MaxOptsLineLen` (256) in the MCP-SAN.1 limits block. No
   legitimate value contains a control character, so none changes.
   Over-long values are truncated, not rejected, as `sanitize.SessionID`
   does. `sanitize.Reflect` does not fit: it keeps line breaks. The
   cap is the one `specs/sanitize-hardening-followup.md` deferred for
   these fields ("tracked separately if needed"); advertising `branch`
   and `commit` makes it needed. A task line writes `priority`,
   `branch`, and `commit` as `#name:value` tags, and a tag ends at
   whitespace, so before `Line` runs, `SanitizedOpts` trims them and,
   for a task, rejects one that still contains whitespace, a tab or
   line break included, naming the field as it does for an over-long
   `context` or `lesson`. No git ref contains a space, and a short
   hash is hex; Unicode spaces such as NBSP, which git allows in a
   ref, read as a space and are rejected too. No other entry stores
   the three, a `section: Themes` declaration included, so the route
   passes the entry type and the check runs only for a task:
   whitespace in a field the entry ignores never fails the call
   (`ctx_watch_update` `type=complete` with `branch: "a b"` completes
   the task). `#` stays legal (`feat#12` is a valid branch name).
   `section` keeps its inner spaces (`Phase 1`) and is trimmed after
   `Line`, so a padded name (`"Misc "`) matches its existing heading
   instead of opening a second one, and a blank one counts as
   omitted: a task fails for the missing section, and a convention
   lands where an omitted section puts it, never under an empty
   heading.
4. **`session_id` stays caller-supplied and required.** Its schema
   description directs the agent to the relayed `Session:` value, or an
   explicit `"unknown"` when it has none: no silent default and no
   fabricated ID. This is not a relaxation: omitting the field still
   fails, and only `.ctxrc` relaxes the gate
   (`docs/recipes/knowledge-capture.md`). `"unknown"` is what the relay
   itself emits without a session ID (`provenance.ShortSessionID`), and
   the CLI already accepts it.
5. **Describe** `branch` and `commit` as optional over MCP: omit both
   to let the server resolve them from git, pass both from another
   checkout.
6. **Prompts.** The `ctx-decision-add` and `ctx-learning-add` footers
   say "call ctx_add with … all fields above", and `session_id` is not
   among those fields; the footers name it.
7. **Document** the missing argument rows for both tools in
   `docs/cli/mcp.md`, and note in `docs/home/configuration.md` that
   `provenance_required` governs the MCP entry tools too.

| Caller sends                          | Task line stores                                  |
|---------------------------------------|---------------------------------------------------|
| all three values                      | the values as sent, flattened and trimmed         |
| `session_id` only                     | that `session_id` plus the server's branch/commit |
| `branch: "unknown"`, no `commit`      | the server's branch and commit                    |
| `branch: " Unknown "`, blank `commit` | the server's branch and commit                    |
| `branch` without `commit`             | nothing: `missing required fields: --commit`      |
| `branch: "main\n"`, `commit`          | `#branch:main`, on one line                       |
| `branch: "main #priority:high"`       | nothing: `branch must not contain whitespace`     |
| no `session_id`                       | nothing: `missing required fields: --session-id`  |
| git absent, or no commits yet         | `unknown` for whichever git cannot resolve        |
| detached HEAD                         | `#branch:unknown`, as the relay emits             |

## Tests

Each test below fails before its fix, except the explicit-values and
lone-branch cases, which guard the "explicit value wins" and pair
rules, and the end-to-end cases that accept whitespace in a field the
entry does not store, which guard the task-only scope of the
whitespace check:

- `internal/mcp/server/def/tool`: both entry tools advertise
  `section`, `priority`, `session_id`, `branch`, `commit`, `context`,
  `rationale`, `consequence`, `lesson`, and `application`.
- `internal/sanitize`: `Line` drops line breaks, tabs, and U+2028,
  keeps spaces and ref characters (`feat/x.y_z-1`), and caps length.
- `internal/mcp/server/extract`: `SanitizedOpts` flattens, trims, and
  caps `priority`, `section`, `branch`, and `commit`; for a task it
  rejects whitespace inside the three tag fields, a tab or line break
  included, naming the field, and for a decision, learning,
  convention, `complete`, or `section: Themes` declaration it accepts
  it.
- `internal/gitmeta`: `CurrentHead` reads the branch and short HEAD
  of the working directory, returns `unknown` for both outside a
  repository and for the branch of a detached HEAD, and ignores
  `CTX_TASK_COMMIT`.
- `internal/mcp/server`, end to end through `tools/call`:
  - in a temporary git repository, for both tools,
    `session_id: "unknown"` with `branch: "unknown"` and no `commit`
    stores the repository's branch and short HEAD, read from git
    rather than assumed (the default branch name varies);
  - `branch: " Unknown "` with a blank `commit` resolves the same
    way: `unknown` matches in any letter case, and a blank value
    counts as omitted;
  - git runs (traced through `GIT_TRACE`) for a task and for a
    learning under the default `.ctxrc`, and never for a learning
    under a `.ctxrc` that relaxes `branch` and `commit`, a convention
    through either tool, a `section: Themes` declaration, or
    `ctx_watch_update` `type=complete`;
  - explicit values are stored verbatim, even in a repository whose
    real branch differs;
  - a `branch` without a `commit` fails, naming only `--commit`, even
    when it names the branch the repository is on;
  - the issue's probe (`type=learning`, no `branch`/`commit`) with
    `session_id: "unknown"` succeeds;
  - without `session_id` the call still fails, naming only
    `--session-id`;
  - a task with `branch: "main #priority:high"` or `"a b"` fails
    through either tool, naming `branch`, and writes nothing;
  - `ctx_watch_update` `type=complete` with `branch: "a b"` completes
    the task, and a convention with `"a b"` in `priority`, `branch`,
    and `commit` is written;
  - tasks under `section` `"Misc"`, `"Misc "`, and `" Misc\t"` share
    one `### Misc` heading;
  - through either tool, a task with `section: "   "` fails with the
    omitted-section error and writes nothing, and a convention with
    that section lands in the section an omitted one picks.

## Acceptance

- The issue's JSON-RPC probe with `"session_id": "unknown"` added
  returns `Added learning to LEARNINGS.md` on a fresh `ctx init`.
- `tools/list` shows `section`, `priority`, `session_id`, `branch`,
  and `commit` on both entry tools.
- `golangci-lint run` is clean, and there are no new test failures
  against a clean `upstream/main`.

## Non-Goals

- **Persisting provenance for decisions and learnings.** `entry.Write`
  passes session/branch/commit only to `format.Task`
  (`internal/entry/write.go:93-97`); `format.Decision` and
  `format.Learning` take none, so `DECISIONS.md` and `LEARNINGS.md`
  carry no provenance on any path. Persisting it, or narrowing the
  gate to tasks, is a maintainer decision raised on #190.
- A server-minted session ID, or a server-side `unknown` default for
  `session_id`. The latter is offered on #190 as a one-line
  alternative.
- MCP-shaped field names in validation errors (`--session-id`): the
  validator is shared with the CLI.
- Changing CLI provenance behavior or flag sanitization, `.ctxrc`
  `provenance_required`, or the `ctx mcp serve` exemption from the
  git gate.
