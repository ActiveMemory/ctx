# VS Code `@ctx` Participant: Skill-Backed, Verified Against the Real CLI

Issue: https://github.com/ActiveMemory/ctx/issues/127
Supersedes: https://github.com/ActiveMemory/ctx/pull/128 (closed for rework)

The `@ctx` chat participant on `main` exposes only CLI wrappers, none of
the skill/workflow layer (#127). PR #128 added the workflow commands
but was closed: a dozen of its commands dispatched to `ctx` subcommands
that do not exist, failures rendered as results, and nothing tested the
dispatched argv against the real binary. This spec lands the participant
on current `main`, with every command traceable to a real `ctx` command
or a shipped skill, and a test that fails when that stops being true.

## Problem

1. **`main`'s participant is dead on arrival.** Every invocation passes
   `--no-color`, a flag the CLI no longer has, so every command exits 1
   with a usage dump. Beyond that: `recall list`, `add <type>`,
   `notify ...`, `system resources|message`, `pause`, `resume`,
   `reindex`, `prompt`, `dep`, and `loop <tool>` no longer match the
   CLI.
2. **Failures read as results.** `runCtx` resolved on any output, so an
   error (or a timed-out partial run) rendered like success.
3. **Windows command injection.** `execFile(..., { shell: true })`
   joins arguments unquoted: a multi-word prompt splits into extra
   arguments and `&` in a prompt runs a second command.
4. **The workflow layer is missing** (#127), and #128's version of it
   re-implemented skills in TypeScript against file formats ctx no longer
   uses (`IMPLEMENTATION_PLAN.md`, `- ` bullets in DECISIONS.md), so
   those commands were dead too, just silently.
5. **Nothing guards the surface.** Unit tests mock `execFile`; any
   argv passes.

## Decisions

| Decision | Choice | Rationale |
|----------|--------|-----------|
| What "skill-backed" means | `/<name>` sends the canonical `ctx-<name>` SKILL.md, `ctx agent` output, skill-specific read-only ctx output, earlier turns of the same skill, and `#file` attachments to the chat model (`request.model`) | Delegates the workflow to the skill ctx ships instead of a TypeScript imitation that drifts from it. |
| Attachment size | `#file` attachments share one 128 KiB budget per request, in the order VS Code lists them; a file past it is cut, and both the prompt and the reply say so. Each attachment is sized first (`workspace.fs.stat`) and never read past the budget left: a `file:` URI is read only that far, and one of another scheme, which `workspace.fs` can only read whole, is left out when it is larger | About 32k tokens at ctx's 4 bytes per token, which leaves room for the skill, the 8k-token `ctx agent` packet, and history in a 64k-token model. Uncapped, one large file could exceed the model's `maxInputTokens` and fail the whole request; read whole and cut afterwards, a multi-GB attachment would still fill extension-host memory. |
| Skill source | Bundled at build time from `internal/assets/claude/skills/` (esbuild `--loader:.md=text`) | Pins skill text to the commit the VSIX is built from; a renamed skill breaks the build. No CLI command prints skill bodies, and none is added for this. |
| Which skills | brainstorm, spec, implement, next, remember, reflect, wrap-up, blog, consolidate | They work from the inputs the participant can supply. The model here cannot run commands or browse the repo, so architecture (the old `/map`), link-check, worktree, and blog-changelog stay with agent integrations. `/audit` and `/verify` have no shipped skill. |
| Command names | Skill name without `ctx-` (`/wrap-up`, not `/wrapup`); CLI nouns singular (`/task`, `/change`, `/permission`, `/decision`, `/learning`) | One obvious mapping each way; matches the command names already on `main`. |
| Model limits | The preamble forbids claiming to have run or changed anything; the model gives the exact `ctx`/`@ctx` command instead | Honest about the participant's reach. |
| Skill hand-offs | The preamble lists the `@ctx` slash commands, built from `CLI_COMMANDS` and `SKILLS`. A skill's `/ctx-<name>` becomes `@ctx /<name>` when that exists, else the command that does the step (`ctx handover write` with the same arguments for `/ctx-handover`, a `git commit` that follows the constitution's commit rules for `/ctx-commit`), else a note that the skill runs in an agent where ctx installs its skills | The skills are bundled verbatim (the parity test pins them byte for byte) and hand off to skills `@ctx` lacks. No `/handover` command: `ctx handover write` takes the arguments wrap-up composes, so the terminal command is a complete substitute, the same terminal hand-off as `/notify setup`. |
| History sent to the model | Only earlier skill exchanges | `/pad`, `/notify`, `/add` turns can hold secrets; CLI output never reaches the model. |
| Process execution | No shell; stdin closed; resolve with the exit code; reject on spawn/buffer failure, cancel, timeout | Fixes injection and splitting; a prompting command (`ctx why`, content-less `add`) fails fast; failures cannot pose as results. |
| Binary resolution | ctx is an absolute, machine-scoped `ctx.executablePath` (if unset or not absolute, the first ctx in PATH's absolute directories), else the downloaded copy; git is the first git in PATH's absolute directories, else provenance `unknown`; never a bare name | Windows searches the child's cwd (the workspace) first, and relative PATH entries resolve against it; VS Code drops machine-scoped values from workspace and folder settings (as for its own `git.path`); same lookup as Pi and OpenCode (`specs/opencode-v2-ctx-binary.md`). |
| CLI version | A `ctx` (configured, from PATH, or cached) runs only if `ctx --version` reports `dev` or a release no older than the extension's own version (`package.json`, compared number by number); an older one is skipped with a warning naming both versions, shown once per binary and version (recorded in the extension's global state, since every window probes again at startup and on each request while bootstrap fails). The download fetches release `v<extension version>` (`releases/download/v<version>/<binary>` and its `.sha256`), never `releases/latest`, and caches it as `ctx-<version>` (`ctx-<version>.exe` on Windows); a `.sha256` answered with 404 fails with an error naming the release, the file, and the platform. Once `ensureCtxAvailable` resolves a usable `ctx` (configured/PATH, cached, or freshly downloaded), `pruneStaleCachedBinaries` best-effort removes legacy `ctx`/`ctx.exe` and stale `ctx-<version>` regular files from global storage while keeping the active `ctx-<version>`, `resolvedCtxPath`, directories/symlinks (`lstatSync`), in-progress `*.download` files, and unrelated entries. When no ctx is usable and the install fails, the reply links that release and gives `go install github.com/ActiveMemory/ctx/cmd/ctx@v<version>`, never `@latest`, plus the source builds that work while that release is not published (`make build` in a ctx checkout, or `go install github.com/ActiveMemory/ctx/cmd/ctx@main`, a dev build) | `hack/release.sh` stamps VERSION into `package.json` and the CLI release alike, so the extension's version names the CLI it was built with. An older CLI rejects commands and flags the extension sends (v0.8.0 rejects `init --caller`, `--session-id` on every `/add`, `system session-event`); the latest release can be older than the extension; a fixed cache name kept an old download across extension updates. Every release publishes a `.sha256` per binary for all six platforms, so a 404 there means the release, or its binary for this platform, is not published. Builds without a release version (`go install`, `go build`) report `dev` and always run, so `@latest` (today v0.8.0, older than the extension) would install a CLI that passes the check and still rejects the commands. |
| Workspace Trust | `capabilities.untrustedWorkspaces`: `supported: false`, with a description | Activation runs `ctx` without user action, and the commands run `ctx` (or `git` for `/add`) in the workspace folder. `limited` would need a trust check before every `execFile` and a bootstrap deferred until trust is granted; `restrictedConfigurations` only applies under `limited`. |
| Download integrity | The auto-download fetches the `.sha256` file published with the release binary, downloads to a file of its own (`ctx-<version>.<uuid>.download`, `ctx-<version>.exe.<uuid>.download` on Windows), and moves it into global storage only when the SHA-256 matches; a missing or mismatched checksum fails bootstrap. When another window's copy is already in place and cannot be replaced, the download is deleted and that copy is used if it runs. A dropped download, or a connection idle for 30 seconds, fails and leaves no partial file; redirect and error responses are drained | The installed copy is run at once (`--version`) and by every later session, so only verified bytes may reach that path. Every window's extension host bootstraps against the same global storage, so a shared download file would let one window truncate or remove another's (a false checksum mismatch, or unverified bytes reaching the installed copy); Windows will not replace an executable that is running. A checksum from the same release catches corrupt or swapped files, not a compromised release. The handler awaits bootstrap before every command, so a download that never settles would hold `@ctx` at "Checking ctx installation...". The limit bounds idle time, not the download, so a slow link still completes; an undrained redirect would keep its request, and its idle timer, alive during the download. |
| Rendering | One `runAndRender`: non-zero exit shows "exited with code N" and the CLI output, plus an `/init` hint when `.context/` is missing, except when `/init` itself failed | Every handler routes through it, so none can render a failure as success. The hint after a failed `/init` would point back at the command that just failed. |
| Init gate | Removed | The CLI owns which commands need `.context/` (`AnnotationSkipInit`); a copy in the extension drifts (it blocked `/guide`, `/why`). |
| `/add` defaults | Provenance filled in (`vscode.env.sessionId`, git branch and commit); no `--section` default | The CLI requires provenance; it deliberately refuses a catch-all section (`internal/cli/add/core/build/section.go`). |
| `/notify setup` | Tells the user to run `ctx hook notify setup` in a terminal | The command prompts for a secret webhook URL; it must not go through chat. |
| `/pause`, `/resume` | Dropped | `ctx hook pause` keys the marker by the hook input's session ID. A participant gets none (`vscode.env.sessionId` identifies the editor), so the marker landed on `unknown`: calls carrying `session_id` (Claude Code, VS Code's Local harness) were not paused, and every call without one, including all Copilot hook calls (ctx does not read their camelCase `sessionId`), was paused project-wide. |
| Natural language | Routes only to read-only commands; CLI targets run without arguments | A keyword match must never complete a task or add a reminder. |
| Background hooks from #128 | Kept: session start/end (end goes to each folder that got a start), reminder bar (read-only `remind list`). Dropped: save watcher, commit popup, dependency popup, heartbeat file, violation recording | `system check-task-completion` reads hook JSON from stdin and exits silently without it, so the save watcher never did anything; the commit popup fired on every HEAD move (checkout, pull); the rest had no ctx consumer. Violation capture is out of scope (see #128 review). |
| Version | Not bumped by hand: `package.json` keeps `main`'s version, and the CHANGELOG entries go under its single `[Unreleased]` section | `hack/release.sh` sets the extension's version from VERSION at release time, the same version the CLI release carries, so a hand-picked number would not ship (review blocker 4 of #128 asked for a bump; the release flow does it). |

## Command Surface

CLI-backed (25): `/init`, `/status`, `/agent`, `/drift`, `/recall`,
`/setup`, `/add`, `/decision`, `/learning`, `/load`, `/compact`,
`/sync`, `/task`, `/remind`, `/pad`, `/notify`, `/system`, `/memory`,
`/journal`, `/doctor`, `/config`, `/why`, `/change`, `/guide`,
`/permission`. The argv each one runs is recorded in
`editors/vscode/src/ctx-cli-surface.json`.

Skill-backed (9): `/brainstorm`, `/spec`, `/implement`, `/next`,
`/remember`, `/reflect`, `/wrap-up`, `/blog`, `/consolidate`.

Removed from `main`'s surface: `/prompt`, `/dep`, `/reindex` (CLI
commands gone), `/loop` (writes a terminal-agent script), `/site`
(hidden maintainer command), `/pause` and `/resume` (no session ID to
pass; see Decisions).

## Parity Guard

Two halves, one artifact:

1. **vitest** (`editors/vscode/src/commandParity.test.ts`):
   - `package.json` commands == `CLI_COMMANDS` ∪ `SKILLS`;
   - each skill command bundles the skill it names (`ctx-<command>`,
     text byte-equal to the SKILL.md);
   - every follow-up and natural-language route targets a real command;
   - every command has a scenario; each scenario runs through the real
     chat handler with `execFile` mocked, and every `ctx` argv produced
     (plus background invocations) is written to
     `src/ctx-cli-surface.json` via `toMatchFileSnapshot`. An unreviewed
     change to what the extension runs fails the test.
2. **Go** (`internal/bootstrap/vscode_surface_test.go`, in the main
   `go test ./...` job), for every argv in that file:
   - `Find` in a fresh `Initialize(RootCmd())` tree: unknown command,
     deprecated command, or group-only command fails;
   - `ParseFlags`, `ValidateArgs`, `ValidateRequiredFlags`,
     `ValidateFlagGroups`; a group or no-argument command with leftover
     positionals fails (cobra accepts those silently, which is how
     `ctx system stats` "worked");
   - `task|decision|learning|convention add` invocations run in a
     scratch project, because their required fields are checked in
     `RunE`;
   - every listed skill must exist in `internal/assets/claude/skills`.

A CLI rename therefore fails the Go job; an extension change that
alters an argv fails vitest until the snapshot is refreshed and the Go
job re-validates it.

**Refreshing the snapshot**: from `editors/vscode`, run
`npx vitest run -u`, review `git diff src/ctx-cli-surface.json`, then
`go test ./internal/bootstrap -run TestVSCode`.

## Review Points from #128

| Point | Resolution |
|-------|------------|
| B1: commands call non-existent subcommands | Reconciled against the current tree; guarded by the Go test. |
| B2: `runCtx` renders failures as success | Exit code surfaced; `runAndRender` shows failures; cancel/timeout/spawn reject. |
| B3: no test for the new surface | `commandParity.test.ts` + snapshot + Go test; handler tests cover every branch. |
| B4: no version bump | The release flow bumps it: `hack/release.sh` stamps VERSION into `package.json`; the changes are under the CHANGELOG's `[Unreleased]`. |
| Reminder bell permanent | Reads `ctx remind list`; bar refresh waits for bootstrap (it used to run before it and never updated at activation). |
| `/pause` `/resume` repurposed | Dropped: no session ID to pass (see Decisions). |
| Pre-init gate blocks `/guide`, `/why` | Gate removed; the CLI decides. |
| Unreachable palette registrations | None registered. |
| `/verify`, `/wrapup` oversell | `/verify` dropped (no shipped skill, `/doctor` + `/drift` cover it); `/wrap-up` runs the real skill and says it writes nothing. |
| Unkillable git handlers | Git runs only for provenance, by absolute path from PATH, with timeout and cancellation. |
| `saveWatcher` cross-root misfire | Watcher removed (it never produced a nudge). |
| Guardrails (terminal capture, violations.json) | Not included; separate proposal if at all. |
| Windows `shell: true` injection | Fixed: no shell. |
| Multi-root `folder[0]` | Active editor's folder, else the first. Session end goes to each folder that got a session start (at activation or after `/init`), not to the active editor's folder at deactivation. |

## Verification

- `editors/vscode`: `npm ci`, `npm run build`,
  `npx tsc --noEmit -p tsconfig.ci.json`, `npm run lint`, `npm test`,
  `npx vsce package --no-dependencies` (8 files; dev configs such as
  `eslint.config.js` and `tsconfig.ci.json` stay out of the `.vsix`).
- `go test ./internal/bootstrap -run TestVSCode`; full `go test ./...`
  shows no new failures; `golangci-lint run` clean.
- The recorded argv were also executed against a freshly built `ctx` in
  a scratch project, and the bundled `dist/extension.js` was driven end
  to end against it with a stub `vscode` module.

## Out of Scope

- Letting the model call tools (`vscode.lm.invokeTool`) so skills can
  explore the workspace; that would bring the excluded skills in.
- A Command Palette surface.
- Terminal-command and sensitive-file capture (#128 guardrails).
