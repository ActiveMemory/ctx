# Spec: Copilot CLI session ID, session-aware /ctx-pause, required --section

Found while reviewing #178. Three gaps between what ctx documents and
what it does: Copilot CLI hooks lose their session ID, `/ctx-pause`
pauses a session no hook reads, and the add help calls `--section`
optional where the CLI requires it.

## Problem

### A. Copilot CLI hook input carries `sessionId`, ctx reads `session_id`

`entity.HookInput` (`internal/entity/hook.go`) declares only
`json:"session_id"`, and every hook decodes it through
`session.ReadInput` (`internal/cli/system/core/session`). The
`.github/hooks/ctx-hooks.json` that `ctx setup copilot-cli` writes
(`internal/assets/integrations/copilot-cli/ctx-hooks.json`) uses
camelCase events (`sessionStart`, `preToolUse`, `sessionEnd`). GitHub
documents their input as camelCase: `sessionId`, `timestamp`, `cwd`,
plus per-event fields such as `toolName`/`toolArgs`; only the
PascalCase, VS Code compatible events send `session_id`
(docs.github.com/en/copilot/reference/hooks-configuration). Go's JSON
decoder matches keys case-insensitively but not across the
underscore, so every Copilot CLI hook reads an empty ID, and every
Copilot CLI session in a project shares the `unknown` state: pause
marker, context checks, stats, heartbeat. `context-load-gate`
(`preToolUse`) shares nothing: it returns early on an empty ID, so it
never ran in Copilot CLI. With the ID it runs once per session:
consumes its `ctx-loaded-<id>` marker, runs the auto-prune, logs and
relays the "context loaded" event, and prints a `hookSpecificOutput`
`additionalContext` that Copilot CLI's `preToolUse` does not read (it
reads `permissionDecision`, `permissionDecisionReason` and
`modifiedArgs`; `additionalContext` is read for `sessionStart`,
`postToolUse`, `subagentStart` and `notification`). So the event log
records a load the agent never received; the open TASKS.md item in
Non-Goals covers the output shapes.

Reproduction (before):

    echo '{"sessionId":"cop-1111","timestamp":1,"cwd":".","reason":"complete"}' \
      | ctx system heartbeat
    ls .context/state     # heartbeat-unknown, heartbeat-mtime-unknown

### B. `/ctx-pause` pauses `unknown`

The five shipped `ctx-pause` skills (Claude Code, Codex, Copilot CLI,
OpenCode, Pi; one canonical text, synced) run a bare `ctx hook pause`.
Run from the agent's shell it gets no hook JSON, and
`session.ResolveID` falls back only to `OPENCODE_SESSION_ID`. So in
Claude Code, Codex and Pi, whose hooks carry the real session ID, the
skill writes `ctx-paused-unknown`, which no hook of theirs reads: the
pause silently does nothing. `/ctx-resume` has the same gap. After A,
Copilot CLI hooks also read the real ID, and the bare command stops
pausing them too. The skills `ctx setup copilot-cli` deployed are
not refreshed: `Deploy` returns as soon as
`.github/hooks/ctx-hooks.json` exists, and `deploySkills` skips every
existing `SKILL.md`, so a project set up before this change keeps the
bare `/ctx-pause`, and rerunning setup does not help. Codex, OpenCode
and Pi setup refresh stale skills.

What each tool gives the agent's shell:

| Tool          | Session ID in the shell                                   | Source |
|---------------|-----------------------------------------------------------|--------|
| Claude Code   | `CLAUDE_CODE_SESSION_ID`, equal to the hook `session_id`, updated on `/clear` | code.claude.com/docs/en/env-vars |
| Codex         | `CODEX_THREAD_ID`, the thread (session) ID                 | openai/codex#10096 |
| OpenCode 2    | `OPENCODE_SESSION_ID`                                      | `specs/opencode-v2-compat.md` |
| Antigravity   | `ANTIGRAVITY_CONVERSATION_ID`, the calling conversation ID | `internal/config/agy` |
| Pi            | `PI_SESSION_ID`, in `bash` and `powershell` tool commands  | docs.pi.dev/latest/environment-variables |
| Copilot CLI   | none documented; `/session` shows the ID to the user       | docs.github.com Copilot CLI command reference |
| OpenCode 1    | none; its plugin also gives the hooks no ID                | `internal/assets/integrations/opencode/plugin` |

### C. `--section` is called optional, but is required

`entry.Validate` refuses a task without `--section` (commit 5e8e33c0,
"Now --section is mandatory for tasks"), and `requireSection`
(`internal/cli/add/core/build/section.go`) refuses a convention
without one (DECISIONS.md, 2026-07-25, "ctx convention add requires
--section; no default"). The help still says otherwise: the flag reads
"Target section within file"; `ctx task add --help` and
`ctx convention add --help` show examples without `--section`, which
fail; `convention add` says conventions are appended "at the end of
the file". The `ctx-task-add` and `ctx-convention-add` skills, the
`ctx-reflect` and `ctx-wrap-up` command tables, the Copilot CLI
`ctx-add-task` skill and the docs say the same: "Without `--section`,
the task is inserted before the first unchecked task", "If no
`--section` is provided, the convention is appended".

## Approach

1. **A**: `HookInput` gains `SessionIDCamel` (`json:"sessionId"`).
   `ReadInput` copies it into `SessionID` when `session_id` is empty.
   Every hook decodes its input there (directly, through `ReadID`, or
   through the check preambles), so all of them get the Copilot CLI
   ID. `session_id` wins when both are present.
2. **B**: `ResolveID` reads `hook.SessionIDEnvVars` in order,
   `OPENCODE_SESSION_ID`, `ANTIGRAVITY_CONVERSATION_ID`,
   `CLAUDE_CODE_SESSION_ID`, `CODEX_THREAD_ID`, `PI_SESSION_ID`, after
   the stdin JSON; each value passes through `sanitize.SessionID`, and
   the first non-empty sanitized ID wins (falling back to `unknown`
   otherwise). Keeping `OPENCODE_SESSION_ID` first and
   `ANTIGRAVITY_CONVERSATION_ID` second preserves `main`'s precedence so
   every session ID that resolved before, other than `unknown`, still
   does (OpenCode 2 started from a Claude Code shell inherits
   `CLAUDE_CODE_SESSION_ID`, and Antigravity started from a Claude Code
   shell keeps pausing its own conversation); the new variables only add
   fallbacks. Explicit `--session-id` flags in `pause`, `resume`, and
   `PausePreamble` also pass through `sanitize.SessionID` (falling back
   to `unknown` when empty) so printed IDs match the pause marker
   filename (`ctx-paused-<id>`). `ReadID` stays stdin-only, as
   the unknown-subcommand relay requires. The skills (synced across all
   six skill trees: Claude, Codex, Antigravity, Copilot CLI, OpenCode,
   and Pi) keep the bare command, which now pauses the calling session
   in Claude Code, Antigravity, Codex, OpenCode 2 and Pi. They say
   plainly where it cannot:
   Copilot CLI sets no variable, so the skill asks the user for the
   ID (`/session`) and runs `ctx hook pause --session-id <ID>`, and
   does not claim a pause it could not apply; OpenCode 1 gives ctx no
   ID anywhere, so one pause covers all its sessions in the project.
   `/ctx-resume` gives the same `--session-id` route. A tool started
   from another tool's shell inherits that tool's variable, which can
   win (Codex run from a Claude Code command resolves
   `CLAUDE_CODE_SESSION_ID`, Antigravity run from OpenCode 2 resolves
   `OPENCODE_SESSION_ID`); the skills say to pass the tool's own
   session with `--session-id` there, to pause and to resume (the
   value of `ANTIGRAVITY_CONVERSATION_ID`, `CLAUDE_CODE_SESSION_ID`,
   `CODEX_THREAD_ID` or `PI_SESSION_ID`, and `unknown` for OpenCode 1),
   and never to confirm a pause or resume that names another session. The `ctx hook
   pause`/`resume` help lists the variables; the `ctx system
   pause`/`resume` help, which named `OPENCODE_SESSION_ID` but reads
   only the flag and stdin, now says so.
   `ctx setup copilot-cli --write` no longer stops at an existing
   `ctx-hooks.json` (each file is skipped on its own, through
   `deployGithubAsset`), and `deploySkills` refreshes a `SKILL.md`
   that differs from the shipped copy, as the Codex, OpenCode and Pi
   deployers do, and with their checks. `validate.ManagedTarget` runs
   first, so a `SKILL.md` that is a symlink or another non-regular
   file is an error: setup neither writes through the link nor
   replaces it. A file that exists and cannot be read is an error too
   (`errFs.FileRead`), not a stale skill to write over. A refresh
   replaces local edits as well, so it prints `✓ <file> (refreshed)`
   where a new file prints `✓ <file>`, and the `setup.md` table says
   that edits are replaced. Skills are deployed in sorted name order and
   deployment stops at the first error, leaving remaining skills
   untouched until fixed and rerun (so a failed run leaves the same
   files each time). The
   write is atomic (temp file and rename). Rerunning setup after the
   upgrade replaces the old skills.
3. **C**: the behavior is the contract, from a maintainer commit and a
   recorded decision, so the text changes: the flag description says
   "required for tasks and conventions", the help examples pass
   `--section`, and the skills and docs above say it is required and
   that a missing section is created. MCP `ctx_add` already says
   "required for tasks"; conventions over MCP do take a default
   section (`insert.Convention`), so its text stays. Examples that
   pass `--section` also pass the provenance flags required by
   default, so they run as shown: the README quick start, and the
   Copilot CLI `ctx-add-task`, `ctx-add-decision` and
   `ctx-add-learning` skills, which say where each value comes from
   (no Copilot CLI hook relays a provenance line; the session ID comes
   from the user, as for `/ctx-pause`). TASKS.md format samples in the
   docs use `###` phase headings, as the template does, so
   `--section "Phase 1"` finds them.
   The doc comments of `insert.Task`, `insert.AppendEntry`,
   `insert.TaskAfterSection` and `normalize.TargetSection`, which
   described an empty-section default, a `## ` prefix and no section
   creation, now match the code (comments only).

## Tests

Each fails before its fix:

- `internal/cli/system/core/session`:
  `TestReadID_CopilotCLIPayloads` feeds the documented camelCase
  `sessionStart`, `preToolUse` and `sessionEnd` payloads and a
  PascalCase `preToolUse`; each yields the ID; `session_id` wins over
  `sessionId`. `TestResolveID_Order` covers the camelCase envelope and
  each tool variable, with every variable cleared first so the agent
  running the tests cannot leak its own. `TestResolveID_OpenCodeFirst`,
  `TestResolveID_OpenCodeBeforeAntigravity`, and
  `TestResolveID_AntigravityBeforeClaude` pin `main`'s precedence
  (`OPENCODE_SESSION_ID` > `ANTIGRAVITY_CONVERSATION_ID` >
  `CLAUDE_CODE_SESSION_ID`), and `TestResolveID_SanitizesEnvVars`
  verifies `sanitize.SessionID` runs on env vars (falling back to
  `unknown` when empty). `internal/cli/pause` and `internal/cli/resume`
  each add `TestCmd_SanitizesSessionIDFlag`.
- `internal/assets`: `TestPauseSkillsNameSessionSources`, the pause
  skill names every variable in `hook.SessionIDEnvVars`, and both
  skills give the `--session-id <ID>` route (Copilot CLI) and the
  `--session-id unknown` route (OpenCode 1 started from another
  tool's shell).
- `internal/cli/setup/core/copilotcli`:
  `TestDeploySkills_RefreshesStaleSkill` (the stale skill is reported
  as refreshed, a new one as created),
  `TestDeploy_ExistingHooksStillDeploysSkills` (the hooks file stays
  as it was), `TestDeploySkills_RejectsSymlink` (an error; the link
  and the file it points at stay as they were) and
  `TestDeploySkills_UnreadableSkillKept` (an error; the file stays as
  it was).
- `internal/cli/add/core/build`: `TestSectionRequiredInHelp`, every
  full `ctx task add` / `ctx convention add` example in the long help
  and examples passes `--section`, and the flag says it is required.
- `TestSyncedSkillParity` and `TestPiSkillsMirrorOpenCode` keep the
  generated skill copies byte-identical to the canonical ones.

## Acceptance

- The reproduction in A writes `heartbeat-cop-1111`; after
  `ctx hook pause --session-id cop-1111`, a camelCase `preToolUse`
  payload for `cop-1111` counts a paused turn.
- With `CLAUDE_CODE_SESSION_ID`, `CODEX_THREAD_ID`,
  `OPENCODE_SESSION_ID` or `PI_SESSION_ID` set, a bare
  `ctx hook pause` reports that session; with
  `CLAUDE_CODE_SESSION_ID` and `OPENCODE_SESSION_ID` both set, it
  reports the OpenCode one.
- In a project whose `.github/hooks/ctx-hooks.json` and
  `.github/skills/ctx-pause/SKILL.md` came from an older ctx,
  `ctx setup copilot-cli --write` replaces the skill with the shipped
  one and leaves the hooks file as it was.
- Every example in `ctx task add --help` and
  `ctx convention add --help` runs, and so do the README quick-start
  `task`, `decision` and `learning` lines after `ctx init`.

## Non-Goals

- The tool fields and the output shapes of camelCase payloads. This
  change covers the session ID. #232
  (`specs/fix-copilot-cli-hook-tool-args.md`) reads the command out
  of `toolArgs` and gives `block-non-path-ctx` the
  `permissionDecision` output that Copilot CLI's `preToolUse` reads.
  What `context-load-gate` prints still does not reach the agent
  (Problem A): the open TASKS.md item "Copilot CLI
  `context-load-gate` records a context load the agent never
  receives" (Phase CLI-FIX) tracks it.
- Telling a customized `ctx-*` skill from a stale one. A check of the
  frontmatter `name:`, as the Codex deployer's `codex.SkillManaged`,
  would not: an edited skill keeps its name. The refresh replaces
  both and says so.
- Detecting nested tools: a variable inherited from an outer tool
  (an agent started from another agent's shell) can shadow the inner
  one, and no order fixes both directions (Codex inside Claude Code
  and Claude Code inside Codex). The order above keeps every session
  ID that resolved before unchanged; the bare command prints the
  session it acted on, and the skills and
  `docs/recipes/session-pause.md` give the `--session-id` route for
  nested tools (`unknown` for OpenCode 1, whose bare command used to
  resolve `unknown` and now resolves the outer ID). A Codex
  subagent's shell carries its own thread ID, while Codex hooks of
  subagents use the parent's.
- Making `--section` optional again, or a default section.
