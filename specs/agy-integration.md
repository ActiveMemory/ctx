# Antigravity (`agy`) Integration — First-Class Peer of Claude Code & Codex

**Branch**: `feat/agy-integration`

## Problem

`ctx` supports Claude Code and OpenAI Codex as full lifecycle peers (plugin + project-local setup + MCP + skills + hooks + journal import), as well as OpenCode, Pi, and GitHub Copilot CLI. Google Antigravity (`agy` CLI and Antigravity IDE/2.0) provides a complete native customization surface:

- **Native Plugins** (`plugin.json` at plugin root, `hooks.json`, `mcp_config.json`, `skills/ctx-*/SKILL.md`), meant to pass `agy plugin validate --strict` (see Verification) and installed globally into `~/.gemini/config/plugins/ctx/`: by `ctx setup agy --plugin --write`, which writes the plugin embedded in the `ctx` binary, or by `agy plugin install <dir>` from a checkout.
- **Lifecycle Hooks** (`SessionStart`, `PreInvocation`, `PreToolUse`, `PostToolUse`, `PostInvocation`, `Stop`) configured in `~/.gemini/config/hooks.json`, `<workspace>/.agents/hooks.json` (or `.agent/hooks.json`), or a plugin's root `hooks.json`.
- **MCP Servers** configured in `~/.gemini/config/mcp_config.json` (or a plugin's root `mcp_config.json`).
- **Agent Rules & Skills** loaded from `AGENTS.md` (or `rules/AGENTS.md` in a plugin) and `.agents/skills/<name>/SKILL.md` (or `skills/<name>/SKILL.md` in a plugin).
- **Session Transcripts** stored as JSONL in `~/.gemini/antigravity-cli/brain/<conversation-id>/.system_generated/logs/transcript.jsonl` with workspace mapping in `~/.gemini/antigravity-cli/history.jsonl`.

Today, `ctx` has no `agy` / `antigravity` integration: `ctx setup agy` is unknown, `ctx system` hooks only speak the Claude Code / Codex snake_case `stdin` and plain-text/hookSpecificOutput `stdout` protocol, and `ctx journal import` cannot parse Antigravity session transcripts.

---

## Scope

### Phase 1 — Native Plugin, Unified Go Hook Protocol, `ctx setup agy`, Skills & Guards

1. **Unified Antigravity Hook Protocol in `ctx system`**:
   - Antigravity hook commands pass `--caller agy`; agy mode is set only from that flag (never from environment, `.ctxrc`, or payload shape). `--caller` is a hidden persistent flag on `ctx system` and also accepts `antigravity`; `session-event` keeps its own `--caller`.
   - Normalize Antigravity `stdin` fields into `entity.HookInput`:
     - `conversationId` → `SessionID`. Like every host's session ID, it passes through `sanitize.SessionID`, because it names state files; UUIDs and OpenCode `ses_…` IDs pass unchanged. Pause markers use the same key: `ctx hook pause` / `ctx hook resume` take `--session-id`, else stdin JSON, else `OPENCODE_SESSION_ID`, else `ANTIGRAVITY_CONVERSATION_ID`, which Antigravity exports to the commands its agent runs, so a pause from the agent's shell (no envelope) is keyed on the same `conversationId` the hooks look up. `ctx system pause` / `ctx system resume` take `--session-id`, else stdin JSON. `nudge.PauseMarkerPath` sanitizes whichever ID wins.
     - `cwd` → `CWD`, `workspacePaths` → `WorkspacePaths`. Both are plain absolute filesystem paths, not `file://` URIs (on Windows a drive-letter path with backslashes). Antigravity runs hook commands in the directory containing `hooks.json`, so `check.ReadInput` anchors the hook once, **before** `state.Initialized()` / `rc.ContextDir()`: payload `cwd` first, then each `workspacePaths` entry (see "CWD Resolution Order" below). `session.ReadInput` only parses; it never changes the working directory.
     - `transcriptPath` → `TranscriptPath`
     - `modelName` → `ModelName`
     - `lastUserInput` → `Prompt`
     - `toolCall.name` / `toolCall.args` → `ToolName` / `ToolInput` (`CommandLine` → `Command`, `Path` → `FilePath`)
     - `error` → `ToolError` (non-empty when a tool call failed; suppresses `post-commit` and `check-task-completion`).
   - Answer each hook run in Antigravity mode with at most one JSON object on `stdout`, written when the `ctx system` command returns: hooks only record steps (`writeSetup.Nudge`, `writeSetup.NudgeBlock`, `writeSetup.Context`) or a deny (`writeSetup.Block`), and `writeSetup.AgyRespond` picks the response by the payload's `hookEventName`:
     - `SessionStart`, `PreInvocation`, `PostInvocation`: `{"injectSteps": [{"systemMessage": {"systemMessage": "<content>"}}]}` when steps were recorded, otherwise nothing.
     - `PreToolUse`: `{"decision": "deny", "reason": "<reason>"}` when blocking (`block-non-path-ctx`); otherwise nothing on `stdout`. Empty `stdout` is no opinion, so the user's approval policy decides. ctx never answers `allow` (the shipped Antigravity build treats it as auto-approve) or `auto_approve`, and never prints `{}` here: a result without `decision` falls back to the legacy `allowTool` field, which defaults to false, so `{}` is a deny.
     - `PostToolUse` and `Stop`: nothing on `stdout`.
     - A payload without `hookEventName`, and a failed run, write no `injectSteps`. A deny recorded before a failure is still written, so a blocked call never fails open.
     - **Pending Nudge Queue Bridge**: Because Antigravity `PreToolUse` and `PostToolUse` cannot carry `injectSteps` (`PreToolUse` answers with a decision, `PostToolUse` with `{}` or `overwriteResult`), any non-blocking context/nudge emitted during `PreToolUse` (`qa-reminder`, `specs-nudge`) or `PostToolUse` (`post-commit`, `check-task-completion`) in Antigravity mode, and every step of a run whose response cannot carry it (see above), is appended to `.context/state/agy-pending-<sessionID>.txt` when the run returns, while the run prints nothing (or its deny), and drained into `injectSteps` by `PostInvocation` (`heartbeat`) and `PreInvocation` (`check-context-size`). `conversationId` passes through `sanitize.SessionID` when the payload is read, so the queue file stays inside `.context/state/`. A drain renames the queue to a claim file before reading it, so a failed delete never delivers the same nudges twice. Both drains run on every model call, ahead of the per-turn gate (see "Event Cadence"), so a nudge queued by a tool hook reaches the model before its next call. `Stop` fires at the end of every turn and does not clear the queue: nudges left by an interrupted invocation go out at the next `PreInvocation`. A queue file or per-turn marker keyed on a UUID or `ses_` ID matches `regex.SessionFileID`, so the state auto-prune and `ctx prune` remove it once it is old; one keyed on any other ID shape is not age-pruned, like every per-session state file. A payload without `conversationId` uses the fixed `unknown` key, which, like `ctx-paused-unknown`, is never pruned: that bucket is one queue file, which every drain under `unknown` removes, and one marker per gated hook, so it does not grow.
     - **SessionStart Context Packet**: On `SessionStart` in Antigravity mode, `context-load-gate` prepends the assembled `ctx agent` packet to the gate directive so a single JSON stdout response delivers both the context packet and the read gate. The packet has the inputs of the Claude hook's `ctx agent --budget 8000`: the context files and the `inclusion: always` steering files, no hub entries, and the 8000-token default budget (`token_budget` sizes manual `ctx agent` runs, not this injection). Its tokens count toward the gate's footer, webhook and `injection_token_warn` total, and the oversize breakdown lists it as `ctx agent packet`. `context-load-gate` is also the first `PreInvocation` handler, so a conversation whose `SessionStart` did not load context (the event did not fire for it, the plugin was installed or the project initialized mid-conversation, or hooks were paused) loads it before its next model call: the gate creates its one-shot `ctx-loaded-<conversationId>` marker only when it delivers, and every later run prints nothing. The gate is never wired on `PreToolUse` or `PostToolUse`: they cannot inject steps, so a run there would spend the marker without delivering the packet.
     - **Plain-Text Suppression (`check-reminder` / `session-event`)**: In Antigravity mode (`coreSession.Agy()`, set when `--caller` is `agy`/`antigravity`), hook `stdout` stays empty or a single valid JSON object: `coreProv.Emit` in `check-reminder` records the provenance line as its own `injectSteps` entry once per turn, on the first `PreInvocation` of each turn, and only in an initialized project (see Event Cadence; due reminders follow as separate entries), and `session-event` returns before its plain-text `wSession.Event` line. `writeSetup.Context` takes the raw message: Claude Code and Codex get it wrapped in a JSON hook response, and Antigravity mode records it as a step, so the `post-commit` version-drift text needs no special case. The unknown-subcommand handler (hooks and binary from different releases) reads `stdin` before writing; in Antigravity mode it records its relay box like any nudge, and because the run fails, the box waits in the pending queue for the next `PreInvocation`/`PostInvocation` drain while `stdout` stays empty (the event may be `PreToolUse`).
2. **Embedded Native Antigravity Plugin (`internal/assets/agy/`)**:
   - `internal/assets/agy/plugin.json`: valid Antigravity plugin manifest (`name: "ctx"`, `displayName: "ctx"`, `version`, `description`, `logo: "assets/logo.svg"`, `author`, `homepage`, `repository`, `suggestedPrompts`).
   - `internal/assets/agy/hooks.json`: named hook group `"ctx"` wiring `SessionStart`, `PreInvocation`, `PreToolUse` (`run_command`, `enter_plan_mode`), `PostToolUse` (`run_command`, `edit_file|write_file`), `PostInvocation` (`ctx system heartbeat`), and `Stop` (`ctx system session-event --type end --caller agy`, which starts a detached `ctx journal import --all --yes`).
   - `internal/assets/agy/mcp_config.json`: `mcpServers.ctx` (`ctx mcp serve`).
   - No `rules/` directory: Antigravity applies plugin rules in every workspace while the plugin is enabled, so `ctx` instructions stay per project in `AGENTS.md`, deployed by `ctx setup agy --write` in both routes (a plugin needs only `plugin.json`).
   - `internal/assets/agy/assets/logo.svg`: minimal SVG icon (the manifest's `logo`), meant to keep `agy plugin validate --strict` free of warnings and notes (see Verification).
   - `internal/assets/agy/skills/ctx-*/SKILL.md` (+ `references/`): a byte copy of the Codex skill tree (`internal/assets/codex/skills/`) made by `hack/sync-agy-skills.sh`, because Codex and Antigravity share the project's `.agents/skills/`. `hack/sync-codex-skills.sh` builds that tree from `internal/assets/claude/skills/`: `allowed-tools:` stripped, Claude-only skills excluded, and a `SKILL.md` over 22,000 bytes split at the last `## ` heading outside a code fence that keeps it within that size, the rest moved to `references/extended.md` behind an `## Extended Reference` pointer, so every skill stays under Antigravity's 24,000-byte body limit. `TestAgySkills` checks the byte copy, the size cap and balanced code fences; `TestSyncedSkillParity` holds the agy tree to the canonical skills like the other mirrors (a split skill must rebuild the canonical body).
3. **Project-Local Setup (`ctx setup agy [--write]` / `ctx setup antigravity [--write]`)**:
   - Detection in `internal/agy/` (`Home`, `ConfigDir`, `Detect`, `Unwired`, `MergeHooks`, `EnsureMCPConfig`). `AGY_HOME` (default `~/.gemini`) and `AGY_CONFIG_DIR` (default `$AGY_HOME/config`) tell `ctx` where Antigravity keeps its files; Antigravity does not read them, so they do not move its data.
   - `ctx setup agy --plugin --write` installs the plugin embedded in the binary into `<ConfigDir>/plugins/ctx/` (`~/.gemini/config/plugins/ctx/` by default), the same files `agy plugin install` copies from a checkout, at the binary's version, with the ctx-absent guard added to `hooks.json` on every host but Windows (see "`ctx` Not on `PATH`"); without `--write` it prints the target and the file count. It refuses a plugin directory that is a symlink, a junction or a file, checks every target with `validate.ManagedTarget`, skips unchanged files, removes files under `skills/` that the binary no longer ships, and never touches `config.json`, so the user's enable/disable choice stays. When the plugin is not enabled it prints `agy plugin enable ctx`, and when `.agents/hooks.json` also has a `"ctx"` group it prints the double-hook warning. `--plugin` with any other tool is an error.
   - If the `ctx` Antigravity plugin is already installed and enabled in `~/.gemini/config/plugins/ctx/`, `ctx setup agy --write` short-circuits hooks/MCP/skills and deploys only `AGENTS.md` (warning if project-local `.agents/hooks.json` also has a `"ctx"` group). `ctx setup agy` reports the same double wiring, and at runtime `context-load-gate` warns once per session (`agy.BothRoutes`). A missing `config.json` leaves the plugin enabled; a `plugin.json` or `config.json` that cannot be read or parsed makes detection fail closed: `ctx` warns, naming the file, and deploys the project-local integration.
   - Otherwise, `ctx setup agy --write` deploys:
     - `.agents/hooks.json`: merge-safe update of the `"ctx"` named hook group, preserving any user-defined sibling hook groups. Every command is written behind the ctx-absent guard on every host but Windows (see "`ctx` Not on `PATH`").
     - `~/.gemini/config/mcp_config.json` (or `$AGY_CONFIG_DIR/mcp_config.json`): merge-safe registration of `mcpServers.ctx`, launched by absolute path (`exec.LookPath`, then `os.Executable`); a stale `command` or `args` is refreshed in place and the entry's other keys are kept. A new file is created `0600`; an existing file keeps its permissions, because it can hold tokens.
     - `AGENTS.md`: marker-managed `<!-- ctx:agents -->` block via `coreAgents.Deploy`.
     - `.agents/skills/ctx-*/SKILL.md` (+ `references/`): the embedded Codex skill tree, the same files `ctx setup codex --write` deploys there, so a project set up for both tools keeps one copy of each skill.
   - A `hooks.json` or `mcp_config.json` that holds a literal JSON `null` merges like an empty object. One that is not valid JSON, is not an object, or has an `mcpServers` that is not an object is left untouched: setup prints a warning naming the file and deploys the rest.
   - `ctx init` post-script hint when `agy` is on `PATH` and unwired.
   - `internal/steering/sync.go` registers `agy` and `antigravity` in `directConsumers` so `ctx steering sync` skips politely.
   - `internal/drift/check_ext.go` lists `agy` in `supportedTools`, so `tool: agy` in `.ctxrc` and `tools: [agy]` in steering files pass `ctx drift`; the `antigravity` alias stays flagged because steering's tool match is exact.
4. **Compliance Tests & Documentation**:
   - `internal/assets/agy_test.go`, `internal/assets/plugin_test.go`, `internal/assets/read/skill/{frontmatter_test,parity_test}.go`, `internal/compliance/hooks_wiring_test.go`, `internal/cli/setup/core/agy/{deploy_test,plugin_test}.go` (including setup agy and setup codex in one project).
   - `Makefile` targets: `sync-agy-skills` (runs `sync-codex-skills` first, then copies its tree), `check-agy-skills`, and `sync-version` updates `internal/assets/agy/plugin.json`.
   - `docs/cli/setup.md` and `docs/operations/integrations.md`.

### Phase 2 — Antigravity Session Transcript Parser (`ctx journal import`)

1. **Transcript Parser (`internal/journal/parser/agy.go`)**:
   - Implements `parser.Session` for Antigravity session logs at `~/.gemini/antigravity-cli/brain/<conversation-id>/.system_generated/logs/transcript.jsonl` (overridable via `$AGY_HOME`).
   - Parses JSONL steps (`step_index`, `source`, `type`, `status`, `created_at`, `content`, `thinking`, `tool_calls`):
     - `USER_INPUT` from source `USER_EXPLICIT` → user `entity.Message`; the `<USER_REQUEST>` body runs to its last closing tag. `USER_INPUT` steps from any other source (system notices, hook `userMessage` injections from `SYSTEM_SDK`) are skipped, whatever their content.
     - `PLANNER_RESPONSE` → assistant `entity.Message` (`Text` from `content`, `Thinking` from `thinking`, `ToolUses` from `tool_calls`)
     - Every other step type is skipped. Antigravity logs hook-injected `systemMessage` steps (the only kind ctx injects) as type `SYSTEM_MESSAGE` with source `SYSTEM_SDK`, so ctx's own injected context never becomes a user turn.
   - Resolves session `CWD` from `~/.gemini/antigravity-cli/history.jsonl`, the CLI's prompt history (one record per prompt typed in an interactive session). Keys: `conversationId` (the `brain/<conversation-id>` directory name; absent on some records), `workspace` (plain absolute path), `display`, `timestamp` (Unix ms), optional `type`. The last record for a conversation wins, and `Project` is the workspace's base name. The file has no title. Key names checked against an `agy` 1.5.25 install. The parser decodes the file once and reuses it while its size and modification time are unchanged.
   - Subagent conversations are skipped, as Claude Code's subagent transcripts are. Antigravity marks them only in the conversation that started them, as `brain/<parent-id>/.system_generated/subagents/<conversation-id>.json`, so `AgyTranscripts()` leaves out every conversation whose ID is the stem of such a file, at any depth: `ctx journal import` (with or without `--all-projects`), `ctx journal source`, MCP session recall and the `check-journal` count never see them. They have no `history.jsonl` record of their own.
   - The other conversations with no `history.jsonl` record (`agy --print`/ACP runs, older conversations no longer in the file) have no parent to take a workspace from, so they get an empty `CWD` and no `Project`. Project-scoped `ctx journal import` skips them; `--all-projects` imports them without a project.
   - A read that stops early (an I/O error, or a line longer than the scanner's 4 MiB limit) is logged to stderr with the file's path: in a transcript during detection, or in `history.jsonl`. A `history.jsonl` that exists but cannot be opened is logged once per file version; a missing one is not logged.
   - Accepts only the canonical `brain/<conversation-id>/.system_generated/logs/transcript.jsonl` and takes the session ID from its `<conversation-id>` directory. `transcript_full.jsonl`, the `logs/chunks/transcript/` and `logs/chunks/transcript_full/` copies, and any other `.jsonl` under `brain/` are skipped: they duplicate the canonical transcript, and their file names are not conversation IDs. Malformed/partial trailing JSONL lines are skipped (live-transcript tolerance).
2. **Discovery & Registration**:
   - Registers `NewAgy()` in `registeredParsers` (`internal/journal/parser/parser.go`). `findSessionsWithFilter` (`internal/journal/parser/query.go`) parses, with the Antigravity parser only, the canonical transcripts `AgyTranscripts()` lists: one `brain/<conversation-id>/.system_generated/logs/transcript.jsonl` per conversation directory under `AgySessionDirs()`, found with one read of `brain/`, and per conversation one read of its `.system_generated/subagents/` and one stat. Subagent conversations are left out (see above). The `brain/` tree is not walked, so no other parser sees its Markdown artifacts or transcript copies. A `brain/` that cannot be read, or a transcript that fails to parse, is logged to stderr with its path.
   - Fixture-backed unit tests in `internal/journal/parser/agy_test.go`.
   - `ctx system check-journal` adds the conversations whose canonical `transcript.jsonl` (from `AgyTranscripts()`) is newer than the newest journal entry to its unimported count (per conversation, one read of its `.system_generated/subagents/` and two stats; no recursive walk of `brain/`), and no longer stays silent when only the Antigravity brain directory exists.

### Non-Goals

- Modifying Antigravity's built-in skills (`~/.gemini/antigravity-cli/builtin/`).
- Bridging Antigravity's internal `.pbtxt` protobuf state files (titles and the complete conversation-to-workspace mapping live in Antigravity's SQLite state, `conversation_summaries.db`, which ctx does not read).
- An undo flag for `ctx setup agy`: three of the four project-route changes are shared (the global `mcp_config.json` entry across projects, and `AGENTS.md` and `.agents/skills/` with other tools' setups), so the docs list how to remove each one instead; the plugin route is removed with `agy plugin uninstall ctx`.

---

## Architecture & Hook Mapping

### Hook Lifecycle Mapping

Each command runs as `ctx system <command> --caller agy`.

| Antigravity Event | Matcher | `ctx` Command(s) | Stdin Used | Stdout Emitted (Agy Mode) |
|---|---|---|---|---|
| `SessionStart` | *(flat array)* | `ctx system context-load-gate --caller agy` | `conversationId`, `cwd`, `workspacePaths` | `{"injectSteps": [{"systemMessage": {"systemMessage": "<agent packet + gate>"}}]}` or nothing |
| `PreInvocation` | *(flat array)* | `context-load-gate` (retry; nothing once the marker exists), `check-context-size`, `check-ceremony`, `check-persistence`, `check-journal`, `check-reminder`, `check-version`, `check-resource`, `check-knowledge`, `check-map-staleness`, `check-memory-drift`, `check-freshness`, `check-skill-discovery` | `conversationId`, `cwd`, `workspacePaths`, `transcriptPath`, `modelName`, `lastUserInput`, `invocationNum` | `{"injectSteps": [...]}` (including any drained pending nudges) or nothing |
| `PreToolUse` | `run_command` | `block-non-path-ctx`, `qa-reminder` | `conversationId`, `cwd`, `workspacePaths`, `toolCall` | `{"decision": "deny", "reason": "..."}` when blocking, otherwise no output (queues nudge) |
| `PreToolUse` | `enter_plan_mode` | `specs-nudge` | `conversationId`, `cwd`, `workspacePaths`, `toolCall` | no output (queues nudge if triggered) |
| `PostToolUse` | `run_command` | `post-commit` | `conversationId`, `cwd`, `workspacePaths`, `toolCall`, `error` | nothing (queues commit audit/nudge if `error == ""` and command was `git commit`) |
| `PostToolUse` | `edit_file\|write_file` | `check-task-completion` | `conversationId`, `cwd`, `workspacePaths`, `toolCall`, `error` | nothing (queues task nudge if `error == ""` and threshold reached) |
| `PostInvocation` | *(flat array)* | `ctx system heartbeat --caller agy` | `conversationId`, `cwd`, `workspacePaths`, `transcriptPath`, `modelName`, `invocationNum` | `{"injectSteps": [...]}` (drains pending queue from `PreToolUse`/`PostToolUse`) or nothing |
| `Stop` | *(flat array)* | `ctx system session-event --type end --caller agy` | `conversationId`, `cwd`, `workspacePaths` | nothing (starts a detached `ctx journal import --all --yes`; logs no session event and sends no webhook) |

Every payload also carries the common fields `cwd`, `hookEventName` and `artifactDirectoryPath`; ctx reads `cwd` (the agent's working directory, not the hook process's) before `workspacePaths`.

**Parity with Claude Code**: `TestAgyHooksParityWithClaude` (`internal/assets/agy_test.go`) checks the manifest behind this table (`internal/assets/agy/hooks.json`) against the Claude Code manifest (`internal/assets/claude/hooks/hooks.json`) in both directions: a hook added to either manifest fails the test until it is mirrored, or until the test and this list record the difference. The intended differences are:

- The Claude `UserPromptSubmit` nudges run on `PreInvocation`, in the same order, and `heartbeat` runs on `PostInvocation`; Antigravity has no prompt-submit event.
- `context-load-gate` runs first on `SessionStart` and on `PreInvocation` instead of on `PreToolUse`, which cannot inject steps. The Claude `ctx agent` hook is folded into the gate's `SessionStart` response.
- Tool matchers map `Bash` → `run_command`, `Edit` → `edit_file`, `Write` → `write_file`, and `EnterPlanMode` → `enter_plan_mode`.
- The Claude `SessionEnd` journal import runs from `Stop`: Antigravity has no session-end event, so `session-event --type end` starts the import at the end of every turn. Imports from rapid turns can overlap, so `ctx journal import` holds `.context/journal/.import.lock` from loading the import state to saving it: an import that finds it held prints a note and exits without writing, and the next turn's import picks up what it skipped. A lock older than `journal.LockStaleAge` (10 minutes), left by a killed import, is taken over.

### Event Cadence

`SessionStart` fires once per conversation. `PreInvocation` fires before every model call and `PostInvocation` after each agent-loop iteration's tool calls finish, so a turn with N tool-calling iterations runs each of them N+1 times. Their `stdin` carries `invocationNum`, which restarts every turn (protojson omits it when it is 0). `Stop` fires when the execution loop ends, once per turn. Antigravity has no session-end event.

The hooks that count prompts or re-inject on every run do their work once per turn: `check-context-size`, `check-persistence`, `check-reminder`, `check-resource`, and `heartbeat` (which also appends an event and fires the webhook). `session.AgyTurnStart` keeps each hook's last-seen `invocationNum` in `.context/state/agy-turn-<hook>-<conversationId>` and lets a run through when the marker is missing or `invocationNum` did not grow past it, which works for 0- and 1-based counters. A payload without `invocationNum` reads as 0, so the hook runs on every call. A workspace without `.context/` has no state directory to hold the marker, so these hooks return before the gate there and print nothing; that includes `check-reminder`'s provenance line, which the Claude Code hook prints in every project. The pending-queue drains in `check-context-size` and `heartbeat` run before the gate, on every call. The other `PreInvocation` checks are throttled daily or once per session, and `context-load-gate` prints nothing once its marker exists. Outside Antigravity mode the gate always lets the run through.

### Hook Exit Status and Stdout Contract

Antigravity runs each hook command through the platform shell (`sh -c` on Linux and macOS, `cmd /c` on Windows) with a 30 s default timeout and a 1 MiB `stdout` cap:

- A non-zero exit, a timeout or an oversized `stdout` fails the hook: `stdout` is discarded, even when it is valid JSON, and the failure is logged with `stderr`.
- Exit 0 with empty or whitespace-only `stdout` is no result.
- Otherwise `stdout` must hold exactly one JSON object; plain text, trailing text or a second object fails the hook.
- A failed hook is logged and skipped, except on `PreToolUse`, where a failure can stop the tool call like a `deny`.

Antigravity's hooks reference documents no size limit on `injectSteps` or on a single step: the timeout and the `stdout` cap are the only bounds, and hooks run synchronously. A `systemMessage` step persists in the conversation trajectory across turns, so every injected byte is paid again on each later model call. That is why the SessionStart packet keeps the fixed 8000-token budget and counts toward `injection_token_warn` (see "SessionStart Context Packet").

ctx keeps hook `stdout` machine-readable and exits 0 in Antigravity mode:

- Hidden (hook) commands set `SilenceUsage`, so a `RunE` error never appends the usage text to `stdout`.
- Hooks write nothing while they run; `writeSetup.AgyRespond` writes the run's one response when the `ctx system` command returns, from a `RunE` wrapper (cobra skips `PostRun` after an error). A run that returns an error writes no `injectSteps`: its steps go to the pending queue, and a deny it recorded is still written. `main` prints the error on `stderr` and exits 0.
- Errors raised before a hook reads `stdin` (flag parsing, argument and required-flag checks) still exit 1, because Antigravity mode is not known yet. Flag-parse and argument errors also still print usage: cobra reports them before the pre-run step that sets `SilenceUsage`.

Every hook command passes `--caller agy`, so the hooks and the `ctx` binary must come from one release: after upgrading ctx, re-run `ctx setup agy --plugin --write` (plugin route; it writes the plugin embedded in the binary) or `ctx setup agy --write` (project-local hooks); a plugin installed with `agy plugin install` from a checkout must come from the same release. A ctx older than its hooks rejects the flag and exits 1: Antigravity discards `stdout`, a failed `PreToolUse` hook can stop the tool call, and `check-version` never runs to warn.

### `ctx` Not on `PATH`

The manifest in `internal/assets/agy/hooks.json` calls `ctx` bare. Where `ctx` is not on `PATH`, such a command exits 127 under `sh -c` and 1 under `cmd /c`: every hook fails, and a failed `PreToolUse` hook can stop the tool call. That reaches a collaborator who opens a project with a committed `.agents/hooks.json` and has no `ctx`, an Antigravity started without the shell's `PATH`, and a machine whose `ctx` was removed while the plugin stayed enabled.

`ctx setup agy --write` and `ctx setup agy --plugin --write` therefore write every hook command behind the guard the Claude Code and Codex manifests carry, `command -v ctx >/dev/null 2>&1 || exit 0; ` (`cfgCodex.HookGuard`). `agy.GuardHooks` inserts it after each `"command"` key (`regex.HookCommandKey`) and keeps the manifest's key order and layout, so a guarded file differs from the embedded one by the guard alone. `MergeHooks` compares the existing `"ctx"` group with the guarded one: a second run still skips, and a bare group from an earlier build is refreshed.

The guard is POSIX shell, so Windows gets none: under `cmd /c` a guarded command fails at the `>/dev/null` redirect, takes the `|| exit 0` branch and exits 0 without running `ctx`, installed or not. On Windows setup writes the manifest as embedded and prints a warning (`write.hook-agy-unguarded`). The two forms do not travel between systems: a `.agents/hooks.json` written on Linux or macOS runs no hook on Windows, and one written on Windows fails wherever `ctx` is missing. `docs/operations/integrations.md` says when to commit the file. A plugin installed with `agy plugin install` from a checkout carries the embedded, unguarded manifest. A guard that `cmd /c` can run is task AGY5 in `.context/TASKS.md`.

### CWD Resolution Order in `check.ReadInput` / `check.FullPreamble`

Antigravity spawns hook commands with `CWD` set to the directory containing `hooks.json` (`~/.gemini/config/plugins/ctx/` or `<workspace>/.agents/`). The command runs via `sh -c` (Unix) or `cmd /c` (Windows), plugin hooks get only `PLUGIN_ROOT` / `PLUGIN_DATA` in their environment, and the workspace arrives only on stdin, so the manifest cannot `cd` into the project the way the Claude and Codex manifests do. ctx anchors once instead, on the hook path:
1. Every hook reads `stdin` through `check.ReadInput(cmd, stdin)`: directly (`contextloadgate.Run`, `checkcontextsize.Run`, `blocknonpathctx.Run`, `sessionevent.Run`) or via `check.Preamble(cmd, stdin)` / `check.FullPreamble(cmd, stdin)`.
2. `check.ReadInput` passes the `--caller` value to `session.ReadInput(stdin, caller)`, which only parses. When `--caller` is `agy`/`antigravity`, it:
   - Copies `ConversationID` to `SessionID` (if `SessionID == ""`).
   - Registers Antigravity output mode (`agy.SetActive`) and the payload's `hookEventName` (`agy.SetEvent`), so the hook writers record steps or a deny and `writeSetup.AgyRespond` writes the run's one response at exit.
   - Maps `ToolCall.Name` → `ToolName` and `ToolCall.Args.CommandLine` → `ToolInput.Command`, `ToolCall.Args.Path` → `ToolInput.FilePath`.

   Any other caller clears agy mode. For every host, the session ID then passes through `sanitize.SessionID`; `agy-pending-<id>.txt`, `ctx-loaded-<id>`, the stats files and the pause marker all use that one key.
3. When `coreSession.Agy()` is true, `check.ReadInput` anchors the hook. A hook run from `<root>/.agents/` anchors to `<root>` only. It moves there when `<root>/.context/` exists; otherwise it stays put and no-ops. The payload is not consulted, so in a multi-root workspace each root's hooks act on that root alone. Other hooks, such as the plugin's, stay if the current directory has `.context/`. Otherwise they try the payload `cwd`, then each `workspacePaths` entry (`file://` converted, defensively), and the first holding `.context/` wins. A move runs `os.Chdir` + `rc.Reset()`. A payload path that does not exist and a failed `os.Chdir` are logged (`warn.AgyAnchor`); with no match the directory stays unchanged and the hook no-ops like any hook outside a ctx project.
4. `state.Initialized()` and `state.Paused()` then run against the workspace's `.context/` directory. If `FullPreamble` bails early in Antigravity mode (uninitialized or paused), the hook records nothing and prints nothing; Antigravity treats empty `stdout` as no result.

### Context Window and Token Count

`session.ParseLastUsageAndModel` reads the newest transcript step that carries token data. The prompt size is `input_tokens + cache_read_tokens`: Antigravity reports them as separate buckets, and its own usage totals add them. The model is the step's `model`, falling back to the hook's `modelName`, which can be a selection such as `auto`. `session.ModelContextWindow` maps Gemini models, by ID or display name, to 1,048,576 tokens (`agy.ContextWindowGemini`); Claude model IDs use the Claude table. In Antigravity mode `session.EffectiveContextWindow` skips the `~/.claude/settings.json` tier, which describes Claude Code sessions, so any other model falls back to the `.ctxrc` `context_window` override, then to 200k.

`session.UsagePct` turns the count into a percentage clamped at 100. The window warning at 90% or more still repeats on every turn, by design. A stats line without a token count (no step with token data in the transcript's last 32 KiB yet) is unknown: `session.LatestPct` reports it as such, and `check-persistence` falls back to its prompt-count schedule. A known usage below 60% holds the nudge back, including a known 0 (under 1% of a 1M window).

### Plugin Version Check

`check-version` compares the binary's major.minor with the `version` in `$PLUGIN_ROOT/plugin.json` (`agy.InstalledPluginVersion`). Antigravity sets `PLUGIN_ROOT` on hook commands that come from a plugin, from agy CLI 1.5.3 on; it points to the installed plugin copy that fired the hook. The variable is read rather than the CWD because `check.ReadInput` changes into the workspace first. When `PLUGIN_ROOT` is unset or relative, the hook came from `<workspace>/.agents/hooks.json` (which carries no version) or from an older agy release, and the comparison is skipped, as it is when the manifest cannot be read or has no string `version`. A mismatch emits the `check-version/agy-mismatch` message, which names the fix for either side: `ctx setup agy --plugin --write` when the plugin is older, `go install` when the binary is older. Outside Antigravity mode the hook still compares against the embedded manifest.

## Verification

Checked in December 2026 on Windows 11 against the `agy` CLI 1.5.25
(`agy --version`) and the Antigravity 2.38.0 desktop app (`version` in
the app's `package.json`; the `version` file next to the executable is
the Electron version):

- Hook events, `stdin` fields, response shapes and the hook working
  directory: the hooks reference and protobuf descriptor bundled with
  the app's language server, and the public hooks reference at
  https://antigravity.google/docs/hooks (the page carries no version).
- `history.jsonl`, `transcript.jsonl` and the
  `brain/<conversation-id>/` layout, including the
  `.system_generated/subagents/<conversation-id>.json` records (each
  stem names a conversation under `brain/`): key names and directory
  structure of a local `agy` install.
- Plugin commands and layout: `agy --help` and `agy plugin --help`
  (`validate [--strict] [--json]`, `install`), the folder of an
  installed plugin under `~/.gemini/config/plugins/`, and the CLI's
  embedded changelog, which adds `PLUGIN_ROOT` and `PLUGIN_DATA` to
  plugin hook commands in agy 1.5.3: the plugin version check needs
  agy 1.5.3 or later.
- The ctx-absent guard: the guarded and the bare command run by hand
  through `sh -c` (Git for Windows) and `cmd /c`, with and without
  `ctx` on `PATH`. Without `ctx`, `sh -c` exits 0 guarded and 127
  bare; `cmd /c` exits 1 bare, and exits 0 guarded without running
  `ctx` even when it is installed.

Not verified live at these versions: hook calls in a running session
(what each hook prints and how Antigravity applies it), including
that `invocationNum` restarts every turn (the per-turn gates rely on
it), that a `PreToolUse` hook printing nothing keeps the approval
prompt while `{}` blocks the call, which pipeline handles a failing
`PreToolUse` hook, and that `ANTIGRAVITY_CONVERSATION_ID` reaches
`run_command` children; `agy plugin validate internal/assets/agy
--strict` and the 24,000-byte skill body limit (the validate run
reported in PR #205 did not record its version); the Antigravity
IDE; macOS and Linux. Those rest on the references above, that
validate run and unit tests.
