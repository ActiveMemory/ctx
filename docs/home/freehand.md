---
#   /    ctx:                         https://ctx.ist
# ,'`./    do you remember?
# `.,'\
#   \    Copyright 2026-present Context contributors.
#                 SPDX-License-Identifier: Apache-2.0

title: FreeHand
icon: lucide/terminal
---

![ctx](../images/ctx-banner.png)

## The Problem

Every FreeHand session starts from zero. You re-explain your architecture,
the agent repeats mistakes it made yesterday, and decisions get
rediscovered instead of remembered.

**Without `ctx`:**

```text
> "Add the validation middleware we discussed"

I don't have context about previous discussions. Could you describe
what validation middleware you're referring to?
```

**With `ctx`:**

```text
> "Add the validation middleware we discussed"

Yes. From the Jan 15 session. You decided on Zod schemas at the
route level (DECISIONS.md #12), and the pattern is in
CONVENTIONS.md. I'll follow the existing middleware in
src/middleware/auth.ts as a reference.
```

That's the whole pitch: **your AI remembers**.

## Setup

Install the `ctx` binary first ([installation docs](getting-started.md#installation))
and [FreeHand](https://github.com/microsoft/FreeHand) (spelled "Freehand"
upstream; `pip install freehand-ai` or the FreeHand Desktop app). `ctx` is
tested with FreeHand 0.1.3 (Preview), which runs on macOS and Linux. `ctx`
must be on your `PATH`: the `post_turn` hook records its absolute path.

To inspect what `ctx` detects without changing any files, run from your
project root:

```bash
ctx setup freehand
```

Read-only mode prints the FreeHand integration overview and three detected
signals:

- Whether `freehand` is found on your `PATH`.
- Whether `$FREEHAND_HOME/config.json` (default `~/.freehand/config.json`)
  already contains the `ctx` `post_turn` hook. If `--write` would refuse the
  file, the status reads `blocked:` followed by the reason.
- Whether the current repository root is marked `"trusted"` under `projects`
  in `config.json`.

To deploy the integration and initialize context in one command, run from
your project root:

```bash
ctx setup freehand --write && ctx init
```

This does two things:

1. **`ctx setup freehand --write`**: marker-merges `AGENTS.md`, deploys the
   `ctx` skills into `.freehand/skills/`, and atomically merges the global
   `post_turn` hook into `$FREEHAND_HOME/config.json`.
2. **`ctx init`**: creates the `.context/` directory with template files.

### What Gets Created

| File | Purpose |
|------|---------|
| `AGENTS.md` | Agent instructions (`<!-- ctx:agents -->`), loaded by FreeHand into `<project_instructions>` in trusted repositories |
| `.freehand/skills/ctx-*/SKILL.md` | FreeHand project skills tree (plus each skill's `references/`), exposed as `/ctx-*` slash commands in trusted repositories |
| `$FREEHAND_HOME/config.json` | User-global FreeHand config (default `~/.freehand/config.json`) with the `hooks.post_turn` entry |

**Why `AGENTS.md` matters in FreeHand.** In trusted repositories, FreeHand
checks `("AGENTS.md", "CLAUDE.md")` per directory and loads **only the
first file that exists** into `<project_instructions>` in the opening
message. If a repository has a short `AGENTS.md` redirect stub (`Read and
follow CLAUDE.md.`) while full `ctx` instructions live in `CLAUDE.md`,
FreeHand skips `CLAUDE.md`. Marker-merging `<!-- ctx:agents -->` directly
into `AGENTS.md` guarantees FreeHand always receives the full `ctx`
instructions while preserving any existing content in the file.

**Safe, idempotent `config.json` merge.** `ctx setup freehand --write`
resolves the absolute path of the `ctx` binary on your `PATH` and
atomically merges a single `hooks.post_turn` entry into
`$FREEHAND_HOME/config.json`. `ctx` rewrites only the `hooks.post_turn`
value: all other settings (`connections`, `projects`, `compaction`, and
foreign hooks) keep their order and values, and the file is saved in the
layout FreeHand itself writes (one-space indent). Existing file permissions
are preserved; a missing `config.json` is created `0600`, and a missing
`$FREEHAND_HOME` is created owner-only (`0700`) because FreeHand keeps
credentials and session transcripts there (an existing directory keeps its
permissions). If `hooks.post_turn` is configured as a bare command string
or a single object, `ctx` normalizes it to a JSON array with your existing
entry first. If `ctx` is not on your `PATH` (the error ends in
`ctx not found in PATH`), or `config.json` contains malformed JSON, a
non-object root, or a `hooks` value `ctx` cannot merge into, `ctx` neither
creates nor changes `config.json` (FreeHand refuses to start on invalid
JSON), still deploys `AGENTS.md` and `.freehand/skills/`, then exits with
an error naming the file instead of printing the setup summary, so a
chained `&& ctx init` does not run.

**Protected `.freehand/skills/` deployment.** Skills are deployed from the
same embedded Agent Skills mirror that Codex uses. Re-running `--write`
skips identical files, refreshes stale `ctx`-managed skills in place, and
leaves any user-authored `SKILL.md` untouched with a notice.

### Folder Trust

!!! note "Approve Folder Trust in FreeHand"
    FreeHand loads `AGENTS.md` and discovers `.freehand/skills/` only in
    **trusted** repositories (`projects.<path> = "trusted"` in
    `$FREEHAND_HOME/config.json`). Launch `freehand` in your repository and
    confirm the folder trust prompt so `<project_instructions>` and `/ctx-*`
    slash commands activate.

`ctx` inspects trust status during `ctx setup freehand` to surface a
reminder when trust is unset or untrusted, and never edits `projects` trust
entries on your behalf.

## How the Integration Works

FreeHand is built around a minimal 7-line system prompt, a single `bash`
tool, and model-managed context (`transcript.json`), and forbids
repository-defined hooks and MCP servers for security. `ctx` works with that
architecture instead of fighting it.

### Global `post_turn` Hook

`ctx setup freehand --write` registers one observational hook in
`$FREEHAND_HOME/config.json` (shown here as written on macOS and Linux):

```json
{
 "hooks": {
  "post_turn": [
   {
    "command": "'/abs/path/to/ctx' system freehand-post-turn",
    "timeout_s": 5
   }
  ]
 }
}
```

FreeHand runs hook commands through the system shell, so `ctx` quotes the
absolute binary path for that shell: single quotes on macOS and Linux
(`$`, backticks, and backslashes in the path stay literal) and double
quotes on Windows (`"C:\path\to\ctx.exe" system freehand-post-turn`). Recording
the quoted absolute binary path ensures the hook works across Terminal
TUI, `freehand web`, FreeHand Desktop (where `Freehand.app` on macOS
starts with a minimal GUI `PATH`), and paths containing spaces (such as
Windows installations).

At the end of every completed interactive turn:

1. FreeHand pipes hook JSON (`{"event": "post_turn", "session": "...", "cwd": "..."}`)
   to `ctx system freehand-post-turn` on stdin.
2. `ctx system freehand-post-turn` exits `0` at once, without spawning anything,
   when the session has no `$FREEHAND_HOME/sessions/<id>/log/journal.jsonl`.
   Otherwise it prefers the `project` path in
   `$FREEHAND_HOME/sessions/<id>/session.json` over `cwd` for worktree
   sessions so journals import into the main repository rather than a
   temporary worktree. It then walks upward to locate `<repoRoot>/.context/`.
3. In non-`ctx` repositories (no `.context/`), it exits `0` immediately
   without spawning a child process.
4. In `ctx` repositories, it spawns a detached background
   `ctx system freehand-post-turn --session-id <id>` worker anchored to `<repoRoot>`
   with closed stdio handles, and exits `0` immediately so FreeHand never
   waits.
5. The worker imports only that session's `log/journal.jsonl` into
   `.context/journal/`, incrementally, as `ctx journal import --all` does:
   a grown session is re-rendered, and locked or hand-edited entries are
   left as they are. It reads no other session and no other tool's
   transcripts. Command outputs (`log/outputs/tNNN_cK.txt`) are archived
   right away, keeping them preserved even if you later run `freehand gc`
   manually (which prunes outputs from sessions idle for 30+ days by
   default via `--days 30`).

### What Is Intentionally Omitted

- **No `mcp_servers.ctx` entry.** FreeHand invokes MCP servers as
  `freehand mcp call` subprocesses inside `bash` (tools-only, without MCP
  resources or prompts). Because FreeHand already runs shell commands
  directly, calling `ctx` through `bash` is faster and leaner than wrapping
  it in MCP.
- **No `pre_bash` blocking hooks or runtime nudge injection.** FreeHand
  discards `stdout` and `stderr` from all observational hooks
  (`on_session_start`, `post_bash`, `post_turn`) by design and favors
  unconstrained model autonomy. Omitting `pre_bash` matches FreeHand's
  Bitter Lesson model and avoids injecting gates into non-`ctx` repositories.
- **No automatic trust edits.** Folder trust stays strictly an explicit
  approval inside FreeHand.

## Slash Commands

Once your repository is trusted, FreeHand discovers
`.freehand/skills/ctx-*/SKILL.md` (alongside each skill's `references/` files)
and exposes every skill as a `/ctx-*` slash command across Terminal TUI,
`freehand web`, FreeHand Desktop, and headless (`freehand -p`) modes.

FreeHand shares the embedded Agent Skills mirror with Codex. Four Claude
Code-only skills are omitted: `ctx-permission-sanitize` (audits
`.claude/settings.local.json`), `ctx-plan-import` (reads
`~/.claude/plans/`), `ctx-dream` (headless `claude -p` cron), and
`ctx-skill-create` (authors Claude Code skills).

The commands you will reach for most:

| Command | When to Use |
|---------|-------------|
| `/ctx-remember` | "Do you remember?"; reads tasks, decisions, learnings, and recent journal entries for a structured readback |
| `/ctx-status` | Context summary at a glance: file count, token estimate, and recent activity |
| `/ctx-wrap-up` | End-of-session ceremony capturing learnings, decisions, conventions, and tasks into `.context/` |
| `/ctx-agent` | Load the full token-budgeted context packet on demand |
| `/ctx-commit` | Commit code with integrated context capture |
| `/ctx-next` | Suggest 1-3 concrete next actions from `.context/TASKS.md` |

Planning skills (`/ctx-brainstorm`, `/ctx-plan`, `/ctx-spec`,
`/ctx-task-out`, `/ctx-implement`) and the knowledge-base editorial pipeline
(`/ctx-kb-ingest`, `/ctx-kb-ask`, `/ctx-kb-note`, `/ctx-kb-ground`,
`/ctx-kb-site-review`) ship in the same tree.

## Sessions and Journal

FreeHand writes append-only session logs under
`$FREEHAND_HOME/sessions/<id>/log/journal.jsonl` (default
`~/.freehand/sessions/`; `ctx` uses `$FREEHAND_HOME` exactly as set, as
FreeHand does), paired with `session.json`, `config.json`,
`.state/meta.json`, `<session>/task.md` (for headless `-p` runs), and
external command output files under `log/outputs/tNNN_cK.txt` (for example,
`log/outputs/t001_c1.txt`). Both `ctx journal import` and
`ctx journal source` read these sessions natively with the tool ID
`freehand`:

```bash
ctx journal import --all             # FreeHand sessions land alongside Claude Code and Codex
ctx journal source --tool freehand   # List only FreeHand sessions
```

How the FreeHand parser handles FreeHand-specific transcript features:

- **`rewind` fidelity.** When you rewind a conversation
  (`{"kind": "rewind", "users": N}`), all entries from the `N`-th user
  message onward are truncated before rendering, matching FreeHand's own
  timeline export.
- **Clean context preamble stripping.** The leading
  `<context>...</context>` prefix is stripped on every user message
  (matching FreeHand's `export.py` timeline after rewinds and resumes);
  literal `</context>` text pasted inside a prompt is preserved verbatim.
- **External `log/outputs/` capture.** Tool results read
  `log/outputs/tNNN_cK.txt` safely inside `<session>/log/outputs/`
  (resolving symlinked or moved `$FREEHAND_HOME` output paths safely by
  basename inside `<session>/log/outputs/`, stripping the leading
  `$ <cmd>` header, rejecting symlinks or path escapes on the target file,
  and capping output size). If manual `freehand gc` (`--days 30` default)
  already pruned an output file before import, the entry degrades
  gracefully to `[output unavailable; exit <code>, <dur>s]`.
- **`transcript_edit`, `transcript_revert`, and `turn_end` fidelity.**
  Self-pruning `transcript_edit` events are preserved as concise notes;
  non-zero or timed-out `bash` calls, `transcript_revert` failures, and
  `turn_end` error events (recorded as API errors) are flagged as errors.
- **Collision-free short IDs.** FreeHand session IDs carry a timestamp
  prefix followed by a unique hex suffix (`YYYYMMDD-HHMMSS-<hex>`).
  Journal filenames use the hex suffix after the last `-` as the short ID,
  preventing same-day collisions. `ctx journal source --show` and
  `ctx journal import` print full session IDs when a query matches several
  sessions, and accept the short ID as the query, so the suffix of a journal
  filename selects its session.
- **Worktrees, forks, snapshots, and trash.** Worktree sessions resolve via
  `project` in `session.json` (falling back to `cwd`) during both
  `post_turn` import and journal parsing so they stay linked to the main
  repository after a temporary worktree is removed. Forked sessions keep
  their own ID and title. Per-session `snapshots.git` directories (found in
  older or forked sessions; current FreeHand uses shared
  `$FREEHAND_HOME/snapshots/`), `$FREEHAND_HOME/trash/`, and zero-prose
  sessions are skipped.
- **Titles.** FreeHand's free-form session titles are slugged:
  `Refactor auth middleware` becomes `refactor-auth-middleware`.
  `ctx journal source` lists that slug, and
  `ctx journal source --show <query>` and `ctx journal import <query>`
  match part of it, a prefix of the session ID, or the short ID. A title
  with no ASCII letters or digits falls back to the session ID. An
  entry's heading comes from its first prompt; when that has no ASCII
  letters or digits either, the heading is the slug.
- **Incremental background import.** Because the `post_turn` hook imports
  the session in the background after every completed interactive turn,
  command outputs are archived in `.context/journal/` even if you later run
  manual `freehand gc` to prune sessions idle for 30+ days.

!!! note "Headless Runs and Interrupted Turns"
    FreeHand fires `post_turn` only after a completed interactive turn. A
    turn that is interrupted or ends in an error, and headless
    `freehand -p` runs, fire no hook, but FreeHand still writes the
    session under `$FREEHAND_HOME/sessions/<id>/`. When a headless
    `journal.jsonl` carries no opening `user` event, the parser reads the
    task prompt from `<session>/task.md`. These sessions reach the journal
    with the session's next completed turn, a manual
    `ctx journal import --all` or `ctx journal import <session-id>`, or a
    Claude Code or Codex session-end import in the same repository.

### Supported FreeHand Version

`ctx` is tested with FreeHand 0.1.3 (PyPI `freehand-ai` 0.1.3); check yours
with `freehand --version`. FreeHand is pre-1.0, so a release can add new
record kinds to its session log. `ctx` skips a kind it does not know,
imports the rest of the session, and prints one warning per kind per run:

```text
ctx: freehand: <session>/log/journal.jsonl: skipped unknown journal event kind "<kind>" (ctx is tested with FreeHand 0.1.3)
```

The automatic import after each turn runs in the background and cannot show
warnings; `ctx journal source` and `ctx journal import` show them.
`ctx journal schema check` covers Claude Code transcripts only.

## Steering Files

FreeHand is not a steering sync target, and steering delivery is
**best-effort**. `ctx` has no hook or MCP channel that injects steering
into FreeHand (see
[What Is Intentionally Omitted](#what-is-intentionally-omitted)), so
steering reaches the model only when the agent runs `ctx agent`, as the
`ctx` section of `AGENTS.md` asks. That packet includes your
`inclusion: always` steering files; `auto` and `manual` files are not
delivered. With `tool: freehand` in `.ctxrc` (or `--tool freehand`),
`ctx steering sync` prints a best-effort informational line and exits `0`
without writing files. See
[`ctx steering sync`](../cli/steering.md#ctx-steering-sync).

## Refreshing the Integration

Re-run `ctx setup freehand --write` after updating `ctx` or moving the `ctx`
binary:

```bash
ctx setup freehand --write
```

Stale `ctx`-managed skills are refreshed in place, user-authored skills are
skipped, and the `ctx`-owned `hooks.post_turn` command path is updated in
place without creating duplicate entries. When everything is already up to
date, `config.json` is left untouched.

## Removing the Integration

`ctx` has no command that undoes `ctx setup freehand --write`; you remove it
by hand. Start with the global hook: it lives outside your repository and
runs after every interactive FreeHand turn in every repository.

1. Open `$FREEHAND_HOME/config.json` (default `~/.freehand/config.json`).
2. Under `hooks.post_turn`, delete the entry whose `command` is the quoted
   path to your `ctx` binary followed by `system freehand-post-turn`. Keep your other
   hooks and settings, and keep the file valid JSON (watch for a trailing
   comma after the last remaining entry): FreeHand refuses to start with an
   invalid `config.json`.
3. Run `ctx setup freehand` and check that the `post_turn:` line reads
   `not configured`. A `blocked:` line instead names what is wrong with the
   file, such as invalid JSON.

The rest lives in your repository, where `git status` and `git log` show it:
the `ctx` section of `AGENTS.md` (from the `# Project Context` heading
through `<!-- ctx:agents:end -->`, or the whole file if `ctx` created it) and
the `.freehand/skills/ctx-*/` directories. Other `ctx setup` targets, such as
Codex, OpenCode, and Pi, write the same `AGENTS.md` section, so keep anything
another tool in this repository still uses.

If you uninstall `ctx` and leave the hook in place, FreeHand keeps trying to
run the missing binary after every turn. It ignores failing `post_turn`
hooks, so turns still work, but the entry stays until you delete it.

## Troubleshooting

| Symptom | Cause | Fix |
|---------|-------|-----|
| `ctx setup freehand --write` fails with `failed to update .../config.json: ctx not found in PATH`, or the status shows `post_turn: blocked: ... ctx not found in PATH` | `ctx` is not on your `PATH`, for example because you ran a downloaded binary as `./ctx`. The hook records the absolute path of the `ctx` on your `PATH`, so without one `ctx` writes no hook rather than record the binary you happened to run | Install `ctx` into a directory on your `PATH` (or add its directory to `PATH`) and re-run `ctx setup freehand --write` |
| `ctx setup freehand --write` fails with `failed to update .../config.json`, or the status shows `post_turn: blocked:` | `$FREEHAND_HOME/config.json` has invalid JSON syntax, a non-object root, or a `hooks` value `ctx` cannot merge into | Fix `$FREEHAND_HOME/config.json` (required for FreeHand to start) and re-run `ctx setup freehand --write` (and `ctx init` if you chained it) |
| `ctx setup freehand --write` says `.../config.json is a symlink` (or `is not a regular file`), or the status shows `post_turn: blocked: ... is a symlink` | `$FREEHAND_HOME/config.json` is a symlink, for example one created by a dotfile manager such as GNU Stow, or a directory. `ctx` only updates a regular `config.json`, and FreeHand itself replaces a symlinked one with a regular file whenever it saves a setting, such as folder trust | Replace the link with a regular copy of the file (or move the directory away) and re-run `ctx setup freehand --write`. If your dotfiles track `config.json`, copy the updated file back into them |
| `/ctx-*` slash commands missing or `AGENTS.md` not loaded | Repository folder is not yet trusted in FreeHand | Launch `freehand` in the repository and confirm the folder trust prompt (`projects.<path> = "trusted"`) |
| Journal auto-import stopped after moving or reinstalling `ctx` | `hooks.post_turn` still points at the old absolute `ctx` binary path | Re-run `ctx setup freehand --write` to update the hook entry in place |
| A skill under `.freehand/skills/` was skipped with a notice | The existing `SKILL.md` is user-authored (not `ctx`-managed) | Keep your custom skill as-is, or rename/remove it if you want the `ctx`-managed version |
| Headless `freehand -p` run or an interrupted last turn not yet in `.context/journal/` | FreeHand runs `post_turn` hooks only after completed interactive turns | Run `ctx journal import --all` manually, or continue the session: its next completed turn imports it |
| Sessions missing from `ctx journal source --tool freehand` | `FREEHAND_HOME` points elsewhere, session was moved to `trash/`, or session had no user prose | Check `$FREEHAND_HOME` (default `~/.freehand`) and confirm the session exists under `sessions/` |
| `ctx` warns `skipped unknown journal event kind` | Your FreeHand is newer than the version `ctx` was tested with (0.1.3) and writes a record kind `ctx` does not know | Update `ctx`. If the warning remains, report the kind and your `freehand --version`. The rest of the session still imports |
| Older journal entry shows `[output unavailable; exit ...]` | Manual `freehand gc` (`--days 30` default) pruned `log/outputs/tNNN_cK.txt` before the session was imported | Keep `hooks.post_turn` configured via `ctx setup freehand --write` so future turns archive output immediately |
| A journal entry stopped updating, and `ctx journal import --all` reports it as edited outside ctx | Two imports overlapped (for example two sessions in this repository finished a turn at the same moment), and the later one saved older journal state | If you did not edit the entry yourself, run `ctx journal import <session-id>` to re-render it |
| `ctx journal import`, `site`, `sync`, `lock` or `unlock` fails with `load journal state: ...`, and new FreeHand turns stop reaching the journal | Two imports saved `.context/journal/.state.json` at the same moment through the shared `.state.json.tmp` and left it unreadable | Move `.context/journal/.state.json` aside (keep the copy: it holds the enrichment and normalization dates), then run `ctx journal import --all`; existing entries are adopted, not rewritten |

## Verify It Works

Start a new FreeHand session from your project root, approve folder trust if
prompted, and ask:

```text
Do you remember?
```

Or run `/ctx-remember` or `/ctx-status`. The agent should cite specific
context: current tasks, recent decisions, or previous session topics. If it
says "I don't have memory" or `/ctx-remember` is not recognized, run
`ctx setup freehand` to confirm the folder is trusted, `AGENTS.md` carries
the `<!-- ctx:agents -->` section, and `.context/` is initialized.

## What's Next

- [Your First Session](first-session.md): step-by-step walkthrough from
  `ctx init` to verified recall.
- [Common Workflows](common-workflows.md): day-to-day commands for
  tracking context, checking health, and browsing history.
- [Context Files](context-files.md): what lives in `.context/` and how
  each file is used.
- [AI Tools](../operations/integrations.md#microsoft-freehand): integration
  reference covering FreeHand surfaces, `post_turn` hook wiring, and journal
  import.
