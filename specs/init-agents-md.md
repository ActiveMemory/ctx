# `ctx init` writes AGENTS.md; CLAUDE.md imports it

## Problem

`ctx init` writes the agent bootstrap instructions (run
`ctx system bootstrap`, read `AGENT_PLAYBOOK.md`, the "do you
remember?" readback, hook authority, handovers, the KB workflow) only
into `CLAUDE.md`. `AGENTS.md` is the vendor-neutral instruction file:
stewarded by the Agentic AI Foundation under the Linux Foundation
since 2025-12-09 and read natively by Codex, Cursor, Jules, OpenCode,
Pi, Zed and others, and by GitHub Copilot in VS Code, the Copilot
CLI, the cloud agent and code review (Copilot Chat on github.com and
in Visual Studio, JetBrains, Eclipse and Xcode reads only
`.github/copilot-instructions.md`). Gemini CLI and Aider read it only
when configured to: Gemini CLI loads `GEMINI.md` unless
`context.fileName` in `.gemini/settings.json` lists `AGENTS.md`, and
Aider needs `read: AGENTS.md` in `.aider.conf.yml`.

Claude Code 2.1.277 (2026-09-18) reads `AGENTS.md` too, but by
default only when no `CLAUDE.md` (or `.claude/CLAUDE.md`,
`CLAUDE.local.md`) exists in the working directory or above it; when
one exists, Claude reads `CLAUDE.md` only, unless that file imports
`AGENTS.md` with an `@AGENTS.md` line. The "Project instructions"
setting (`/config`) changes that default: `claude-md` never reads
`AGENTS.md` directly, and `claude-md-and-agents-md` reads both files
and skips an `AGENTS.md` that a `CLAUDE.md` already imports. Sources:
the Claude Code memory docs
(<https://code.claude.com/docs/en/memory#agents-md>) and the 2.1.277
release notes
(<https://github.com/anthropics/claude-code/releases/tag/v2.1.277>).

Two consequences today:

- A Codex, Cursor or Copilot user who runs `ctx init` gets no file
  their agent reads.
- `ctx setup agents|codex|opencode|pi` deploy `AGENTS.md` from a
  second, older template (`internal/assets/integrations/agents.md`):
  no bootstrap step, no handovers, no KB workflow, and it still points
  at `.context/sessions/`. A team that mixes tools gets two diverging
  instruction texts.

The 2026-01-25 decision "Removed AGENTS.md from project root" rested
on "no tool auto-loads AGENTS.md"; that premise no longer holds.
Upstream issue: ActiveMemory/ctx#197.

`specs/future-complete/agents-md.md` (2026-03-01) proposed the same
layout: `ctx init` writes `AGENTS.md` between `ctx:agents` markers,
`CLAUDE.md` shrinks to a thin wrapper, and re-running `ctx init` on an
initialized project adds `AGENTS.md`. Only its `ctx setup agents`
deployer shipped. Its wrapper kept Claude-only sections and pointed at
`AGENTS.md` in prose, relying on Claude Code to load `AGENTS.md` by
itself; this spec moves every instruction into `AGENTS.md` and has
`CLAUDE.md` import it with `@AGENTS.md`. Its re-run step is
`ctx init --merge` here, because plain `ctx init` refuses a populated
`.context/` (`specs/future-complete/ctx-init-overwrite-safety.md`).

## Approach

One template, loaded once by every agent that loads `AGENTS.md`:

- `AGENTS.md` carries the ctx block between `<!-- ctx:agents -->` and
  `<!-- ctx:agents:end -->`. `ctx init` creates or merges it through
  `merge.OrCreate`, the writer `CLAUDE.md` already used: it creates a
  missing file; it asks (with `--merge`, it does not ask; under
  `--caller` without `--merge`, it skips the file and names
  `ctx init --merge`) before it backs up a hand-written file and
  inserts the block below its H1; it
  leaves a block that matches the template alone; and it reports a
  block that differs from the template (one written by an earlier
  ctx), replacing it after a backup only under `--merge` or
  `--reset`. The embedded template is
  `internal/assets/integrations/agents.md`, rewritten as the
  tool-neutral version of the former `CLAUDE.md` content.
- `ctx setup agents|codex|copilot|opencode|pi --write` write
  `AGENTS.md` through the same function (`initialize/core/agents.HandleMd`, with
  refresh off and auto-merge on), so both commands produce the same
  file. Setup never prompts: it creates a missing file, backs up a
  hand-written one and inserts the block below its H1, and never
  rewrites an existing block (an outdated one gets the notice). Run
  after `ctx init`, `ctx setup codex --write` reports "ctx content
  exists" for `AGENTS.md`. The former setup writer, which appended
  the whole template (a second `# Project Context` H1) without a
  backup, is gone; refreshing a block it wrote drops that title (see
  the Edge Cases).
- `CLAUDE.md` is still created or merged, but its ctx block
  (`<!-- ctx:context -->` ... `<!-- ctx:end -->`) shrinks to a bridge:
  an explanatory comment and the line `@AGENTS.md`. Claude Code
  expands the import at launch, relative to the importing file. The
  bridge is written only when `AGENTS.md` holds the current ctx block
  (`ctx init` runs the `AGENTS.md` step first); otherwise, also when
  the block there is outdated, `CLAUDE.md` is left alone with a
  notice, so it never imports a file without the current
  instructions. ctx writes the bridge instead of relying
  on Claude Code's native fallback because the fallback needs Claude
  Code 2.1.277 or newer, is unavailable in some sessions (the Claude
  Code docs recommend the import there), never runs under the
  `claude-md` setting, and by default is switched off by any
  hand-written `CLAUDE.md` in the working directory or above it,
  which is exactly the `--merge` case. Where the fallback does run,
  the import costs nothing: Claude Code never loads an imported
  `AGENTS.md` twice, whatever the setting.
- Existing projects upgrade with `ctx init --merge`. Plain `ctx init`
  refuses a populated `.context/`
  (`specs/future-complete/ctx-init-overwrite-safety.md`); `--merge`
  keeps every context file, creates the missing ones, and refreshes
  the blocks in `AGENTS.md` and `CLAUDE.md`, which turns an old full
  `CLAUDE.md` block into the bridge. `--reset` stays the interactive
  clean slate that rewrites `.context/` after a full backup; no
  upgrade needs it.
- `ctx setup copilot --write` keeps writing
  `.github/copilot-instructions.md`, the only file some Copilot
  surfaces read, but its `ctx:copilot` block now points to `AGENTS.md`
  and carries only Copilot-specific guidance (session summaries, the
  MCP tools), so a Copilot surface that reads both files gets one set
  of instructions. It writes `AGENTS.md` first through the same
  shared writer, so the file the pointer names exists.
- `ctx init` and `ctx setup` check `AGENTS.md` and `CLAUDE.md`, and
  `ctx init` also `GETTING_STARTED.md`, with
  `validate.ManagedTarget` (`internal/validate`): a symlink, a
  directory or another non-regular file is refused before it is read,
  so nothing is written through a link. An existing file that cannot
  be read is reported and left unchanged; only a missing file is
  created.
- Every file `ctx init` rewrites is backed up first, into one
  directory per run, `.context/.backup-init-<UTC-ISO>/`: `AGENTS.md`,
  `CLAUDE.md` and `GETTING_STARTED.md` as `<file>.bak`, and under
  `--reset` the context files and entry templates it overwrites under
  their own names. The `.bak` suffix matters: Claude Code loads a
  subdirectory's `CLAUDE.md` (or its `AGENTS.md`) as instructions once
  it opens a file there, so a copy under the original name would bring
  the old instructions back into a session. The directory is created
  only when something is backed up, the `(backup)` line names each
  copy, and `ctx init` adds `.context/.backup-init-*` to `.gitignore`,
  so a `git add -A` after an upgrade commits no backup. `ctx setup`
  puts the backup of a hand-written `AGENTS.md` in the same kind of
  directory when `.context/` exists; before `ctx init` has created it,
  the backup is `AGENTS.md.<unix>.bak` next to the file.
- Lines ctx writes into an existing file (the block, the blank lines
  around it, a refreshed block, a rewritten `GETTING_STARTED.md`) use
  the line ending most of the file's lines use, so a CRLF file stays
  CRLF whatever line endings the embedded template has. A refresh
  counts only the lines outside the old block and the blank lines
  around it, without a stray template title it drops: an earlier ctx
  wrote those in LF into CRLF files. The line above a dropped title
  counts with its own line ending. A file with no other line uses
  the whole file's count.
- `ctx drift`, and `ctx doctor` through its drift line, warn when
  `CLAUDE.md` imports an `AGENTS.md` that is missing or has no ctx
  block.

Alternatives considered:

- `AGENTS.md` only, no `CLAUDE.md`: silently loses the instructions on
  older Claude Code and the moment the user adds their own
  `CLAUDE.md`. Rejected.
- Full content in both files: two copies to keep in sync, loaded
  twice. Rejected.
- Keep the full `CLAUDE.md` and symlink `AGENTS.md` to it (the
  agents.md migration tip): symlinks do not survive Windows checkouts
  and ctx refuses to write through them (`validate.ManagedTarget`).
  Rejected.

## Behavior

### Happy Path

1. `ctx init` in a project with neither file writes `AGENTS.md`
   (title, ctx block) and `CLAUDE.md` (title, bridge block). Both are
   reported as created.
2. Claude Code loads `CLAUDE.md` and expands `@AGENTS.md`; Codex,
   Cursor, OpenCode, Pi, and Copilot in VS Code and the Copilot CLI
   load `AGENTS.md` directly. Each sees the shared instructions once;
   Copilot surfaces that also read `.github/copilot-instructions.md`
   add that file's ctx block (see Edge Cases).
3. `ctx setup codex --write` run after `ctx init` finds the current
   `ctx:agents` block in `AGENTS.md` and reports "ctx content exists".
4. `ctx init --merge` in a project initialized by an earlier ctx keeps
   every `.context/` file, creates the missing ones, creates or merges
   `AGENTS.md`, replaces the old full `CLAUDE.md` block with the bridge
   after a backup, and exits 0.

### Edge Cases

| Case | Expected behavior |
|------|-------------------|
| `.context/` is already populated, no `--merge` or `--reset` | Refused before anything is written: init lists the populated files, names `ctx init --merge` (upgrade, keeps them) and `ctx init --reset` (discard after a backup), and exits 1 (`specs/future-complete/ctx-init-overwrite-safety.md`). |
| `AGENTS.md` exists without ctx markers (hand-written) | Default: prompt "Would you like to insert the ctx agent instructions below its opening H1 title (or at the top if it has none)?"; `--merge`: no prompt; `--caller` without `--merge`: skipped, no prompt (see the `--caller` row). On yes: backup, block inserted after the H1 (at the top when there is no H1), rest untouched. On no: skipped. |
| `AGENTS.md` exists with a ctx block (earlier `ctx init`, or `ctx setup codex` with the old template) | A block that matches the template, line endings aside, is left alone: "ctx content exists". An older block is left alone by plain `ctx init` and by `ctx setup`, which print "ctx content is out of date, skipped; run ctx init --merge to refresh it"; `ctx init --merge` and `ctx init --reset` replace it with the current block after a backup to `.context/.backup-init-<UTC-ISO>/AGENTS.md.bak` ("updated ctx section"). Text outside the markers is untouched, except a stray template title (next row). While the block is outdated, `CLAUDE.md` gets no bridge to it (next rows). |
| A file an earlier ctx wrote its whole template into, title included: an `AGENTS.md` the former `ctx setup agents\|codex --write` appended it to, or a `CLAUDE.md` the former `ctx init` merged it into below the H1 | The file has its own H1 above the title, also below a comment or a badge line, and a second one, the template's `# Project Context`, right above the ctx block. The refresh under `--merge` or `--reset` drops that title with the blank lines below it, leaving one blank line between the text above and the block, so the file keeps one H1. A template title that is the file's only H1 (a file ctx created, or one with no H1 above the title outside fenced code) stays. |
| `CLAUDE.md` exists with the old full ctx block (project initialized by an earlier ctx) | `ctx init --merge`, the documented upgrade step, replaces the block with the bridge after a backup to `.context/.backup-init-<UTC-ISO>/CLAUDE.md.bak`, once `AGENTS.md` holds the current ctx block; text outside the markers is untouched, except a stray template title (row above). When the `AGENTS.md` block could not be refreshed (a read-only file), `CLAUDE.md` keeps its old block. Before the upgrade, under the default Claude Code setting, Claude reads only the old block, and both copies load only under `claude-md-and-agents-md`; agents that read only `AGENTS.md` see the new block. |
| `AGENTS.md` ends its step without the current ctx block, without `--merge` (merge declined or skipped under `--caller`, a write or refresh that failed under plain `ctx init` or `--reset`, or an outdated block left by plain `ctx init` or `ctx setup`) | No bridge: `CLAUDE.md` is left alone with "skipped: AGENTS.md has no current ctx block; run ctx init --merge to write it". |
| `AGENTS.md` is refused or cannot be read, or `ctx init --merge` could not write it (a create, merge or refresh that failed) | No bridge: `CLAUDE.md` is left alone with "skipped: AGENTS.md was not updated", after the warning the `AGENTS.md` step printed. `--merge` always writes the current block, so naming it again would loop. |
| `CLAUDE.md` exists, hand-written, no markers | Default: prompt "Would you like to insert an @AGENTS.md import below its opening H1 title (or at the top if it has none), so Claude Code loads AGENTS.md?"; `--merge`: no prompt; `--caller` without `--merge`: skipped, no prompt (see the `--caller` row). On yes the bridge block is inserted after the H1 (at the top when there is no H1), after a backup; the user's text is untouched. Without the bridge Claude Code would by default skip `AGENTS.md` because a `CLAUDE.md` is present. |
| `CLAUDE.md` already imports `AGENTS.md` and has no ctx markers | An import is read the way Claude Code reads one: an `@AGENTS.md` or `@./AGENTS.md` word anywhere in the text, on a line of its own or inside a sentence, outside fenced code blocks, code spans and HTML comments. Left byte-identical: "already imports AGENTS.md, skipped"; no bridge block is added. An `@AGENTS.md` inside a fenced block, a code span or an HTML comment (inline or across lines) imports nothing, so the file gets the bridge like a hand-written one: Claude Code strips block-level HTML comments before the content reaches the model and documents no import inside a comment (https://code.claude.com/docs/en/memory). |
| `CLAUDE.md` holds the old full ctx block and also its own `@AGENTS.md` line outside the markers | `ctx init --merge` replaces the block with the bridge, so the file holds two `@AGENTS.md` lines; delete the one outside the markers. `docs/operations/migration.md` says the same. |
| `CLAUDE.md` holds the `ctx:agents` block (a hard link to or a copy of `AGENTS.md`) | No bridge, which would import the file itself: "ctx content exists". |
| `AGENTS.md`, `CLAUDE.md` or `GETTING_STARTED.md` is a symlink (including `CLAUDE.md -> AGENTS.md`), a directory or another non-regular file | Refused before it is read: "<file> is a symlink or not a regular file; left unchanged" as a non-fatal warning; nothing is written or backed up through the link, also for a dangling one. A refused `AGENTS.md` also skips the bridge ("skipped: AGENTS.md was not updated"). `ctx setup agents --write` fails with the same error; `ctx setup codex\|copilot\|opencode\|pi --write` print it as a warning and write their other files. |
| An existing `AGENTS.md` or `CLAUDE.md` cannot be read | "failed to read <file>: ..." as a non-fatal warning; nothing is written (no create, merge or backup). Only a missing file is created. An unreadable `AGENTS.md` also skips the bridge ("skipped: AGENTS.md was not updated"). |
| `AGENTS.md` or `CLAUDE.md` holds only its H1 (with or without a trailing newline), or uses CRLF line endings | The block still goes after the H1, with one blank line between the H1, the block and any following text, and the file ends with one line ending. The block, a refreshed block and the blank lines around them use the line ending most of the file's lines use (LF for a file without a line break), whatever the embedded template uses, so a CRLF file stays CRLF; for a refresh that count leaves out the old block, the blank lines around it and a dropped template title (the line above that title counts with its own line ending), so a CRLF file an earlier ctx wrote its LF template into stays CRLF, its H1 included, also when the H1 is its only line. The rest of the file keeps its line endings, and no stray CR is left at a seam. |
| Both files hand-written, answers piped or redirected into `ctx init` | Every prompt reads one line from one input buffer shared by the run: the first answer goes to `AGENTS.md`, the second to `CLAUDE.md`; with `--reset` the first answer confirms the reset. |
| A hand-written `AGENTS.md` or `CLAUDE.md` (no ctx markers) under `--caller`, without `--merge` | No prompt: a caller such as an editor extension has no terminal to answer on, so a prompt would read EOF or wait on an open pipe. The file is left byte-identical with "○ <file> (no ctx content, skipped; run ctx init --merge to add it)", and the rest of init runs. A skipped `AGENTS.md` also skips the bridge with the notice that names `ctx init --merge`. A caller that wants the blocks merged passes `--merge`. |
| `ctx init --reset` | Interactive only: refused when `--caller` is set. Lists every context file and entry template it overwrites, asks y/N, backs them up to `.context/.backup-init-<UTC-ISO>/` (keeping `templates/`), then rewrites them from the templates. Outdated blocks in `AGENTS.md` and `CLAUDE.md` are replaced after a backup to the same directory; a hand-written file still gets its prompt unless `--merge` is also given. No upgrade needs it. |
| `GETTING_STARTED.md` exists | Same text as the primer, line endings aside: "(exists, skipped)", no backup. Different text (an edit, or the primer of an earlier release): backed up to `.context/.backup-init-<UTC-ISO>/GETTING_STARTED.md.bak`, then rewritten with the line ending most of its lines used; a failed rewrite is a non-fatal warning ("failed to write GETTING_STARTED.md: ...") and the file keeps its text. The same in every mode. |
| Root-file backups and `git add -A` | The backups of `AGENTS.md`, `CLAUDE.md` and `GETTING_STARTED.md`, named `<file>.bak` so no agent loads a copy as the instructions of that directory, share the run's `.context/.backup-init-<UTC-ISO>/` with a `--reset` snapshot, and `ctx init` adds `.context/.backup-init-*` to `.gitignore` (the "ctx managed entries" block), so no backup is committed by accident. Nothing is written to the project root. `ctx setup --write` backs a hand-written `AGENTS.md` up the same way when `.context/` exists; it is gitignored once `ctx init` has added `.context/.backup-init-*` to `.gitignore`; in a project an older ctx set up, run `ctx init --merge` first. Before `ctx init` has created `.context/`, the backup is `AGENTS.md.<unix>.bak` next to the file. |
| `.github/copilot-instructions.md` carries a `ctx:copilot` block | `ctx init` leaves it alone. Copilot surfaces that read both files (VS Code Chat, the Copilot CLI, the cloud agent, code review) combine them without precedence; the block points to `AGENTS.md` and adds only Copilot-specific guidance, so the two agree. Copilot Chat on github.com and in Visual Studio, JetBrains, Eclipse and Xcode reads only this file and follows the pointer; `ctx setup copilot --write` writes `AGENTS.md` through the shared writer first, so the file the pointer names exists, also in a project an earlier ctx set up. A block written by an earlier ctx is not refreshed (`ctx setup copilot --write` skips a file with the marker): remove the block and rerun the command. |
| `--minimal` | Unchanged: both root files are infrastructure, not knowledge files, and are still written. |
| Re-running `ctx init --merge` | Idempotent: existing context files are skipped, both files report "ctx content exists", `GETTING_STARTED.md` reports "(exists, skipped)", no backup is written, and init exits 0. |
| Claude Code started in a subdirectory of the project | Unsupported layout: `ctx` reads `$PWD/.context/` (`specs/cwd-anchored-context.md`), so bootstrap fails with "no .context/" and the plugin hooks bail silently. Claude Code still loads the root `CLAUDE.md`, but `@AGENTS.md` resolves outside the working directory, so Claude Code asks once per launch directory to allow external imports; a decline leaves only the bridge. From the project root the import is internal and loads without a prompt. `docs/operations/integrations.md` says to start Claude Code from the project root. |

### Validation Rules

- A template must contain both markers, or `merge.OrCreate` and
  `merge.UpdateMarkedSection` return `TemplateMissingMarkers`; the
  asset tests guard the markers and the bootstrap line in both
  templates.
- `AGENTS.md`, `CLAUDE.md` and `GETTING_STARTED.md` must be absent or
  regular files (`validate.ManagedTarget`).
- An existing block is current when it equals the template's block
  once CRLF line endings are read as LF (`merge.SectionCurrent`).
- The bridge needs an `AGENTS.md` whose `ctx:agents` block is current
  (`merge.SectionCurrent`), so `CLAUDE.md` never imports an outdated
  block in place of its own. `ctx drift` checks only for both markers
  (`claude.AgentsMarked`): this repository's own `AGENTS.md` keeps
  its contributor wording inside them.
- `CLAUDE.md` imports `AGENTS.md` when an `@AGENTS.md` or
  `@./AGENTS.md` word appears outside fenced code blocks, code spans
  and HTML comments, the way Claude Code reads imports
  (`claude.Imports`);
  `ctx init` and `ctx drift` share that rule.

### Error Handling

| Error condition | User-facing message | Recovery |
|-----------------|---------------------|----------|
| `.context/` populated, no `--merge` or `--reset` | `errInit.Populated`: lists the files and names `ctx init --merge` and `ctx init --reset`; exit 1 | run `ctx init --merge` |
| `--reset` with `--caller` set | `errInit.ResetRequiresInteractive`; exit 1 | run `ctx init --reset` from a terminal |
| Embedded template unreadable | existing `ReadTemplate` error as a non-fatal warning labelled `AGENTS.md` | rebuild the binary |
| `AGENTS.md`, `CLAUDE.md` or `GETTING_STARTED.md` is a symlink or not a regular file | `NotRegularFile` ("<file> is a symlink or not a regular file; left unchanged") as a non-fatal warning | replace it with a regular file, re-run `ctx init --merge` |
| Existing `AGENTS.md` or `CLAUDE.md` cannot be read | existing `FileRead` error ("failed to read <file>: ...") as a non-fatal warning; the file is left unchanged | fix permissions, re-run `ctx init --merge` |
| `AGENTS.md` write fails | existing `FileWrite` (create) or `FileUpdate` (refresh) error as a non-fatal warning, then the bridge-skipped notice ("AGENTS.md was not updated" under `--merge`); `CLAUDE.md` is left unchanged | fix permissions, re-run `ctx init --merge` |
| `GETTING_STARTED.md` write fails | `FileWrite` ("failed to write GETTING_STARTED.md: ...") as a non-fatal warning; the backup of an edited file stays | fix permissions, re-run `ctx init --merge` |
| Merge declined at the prompt | "○ AGENTS.md (skipped)", then the bridge-skipped notice for `CLAUDE.md` | re-run with `--merge` |
| Hand-written file under `--caller`, without `--merge` | "○ <file> (no ctx content, skipped; run ctx init --merge to add it)"; for `AGENTS.md`, then the bridge-skipped notice for `CLAUDE.md` | re-run with `--merge` |

## Interface

### CLI

```
ctx init [--merge] [--reset]
```

No new flags:

- Plain `ctx init` sets up a new project and refuses a populated
  `.context/`. It asks before merging into a hand-written
  `AGENTS.md` or `CLAUDE.md`; with `--caller` it asks nothing and
  skips such a file with a notice that names `ctx init --merge`.
- `--merge` is the upgrade. It never prompts, keeps every context
  file, creates the missing ones, merges the ctx blocks into
  hand-written `AGENTS.md` and `CLAUDE.md`, and replaces an outdated
  block after a backup to `.context/.backup-init-<UTC-ISO>/<file>.bak`. It
  works with `--caller`.
- `--reset` is the clean slate. It is interactive only (refused with
  `--caller`) and backs up every context file and entry template it
  overwrites to `.context/.backup-init-<UTC-ISO>/` first. It replaces
  outdated blocks like `--merge`, but still prompts before merging
  into a hand-written file unless `--merge` is also given. No upgrade
  needs it.

The `--merge`, `--reset` and `--caller` help texts, the init long
description and the populated-context error say the same.

### Drift

`ctx drift` gains the check `agents_bridge` ("No broken AGENTS.md
bridge in CLAUDE.md", issue type `bridge_target`): it warns when
`CLAUDE.md` imports an `AGENTS.md` that is missing or has no ctx
block, and names `ctx init --merge`. `ctx doctor` shows it through
its drift line; `ctx drift --fix` leaves it alone.

## Implementation

### Files to Create/Modify

| File | Change |
|------|--------|
| `internal/config/marker/marker.go` | add `AgentsEnd = "<!-- ctx:agents:end -->"` |
| `internal/cli/initialize/core/agents/{agents.go,doc.go}` | new: `HandleMd(cmd, backupDir, force, autoMerge, noPrompt)` for `AGENTS.md`; mirrors `core/claude.HandleMd` with `agent.AgentsMd()`, `cfgHook.FileAgentsMd`, `marker.AgentsStart`/`AgentsEnd`; `ctx setup` calls it too |
| `internal/cli/initialize/cmd/root/run.go` | call `coreAgents.HandleMd` before `coreClaude.HandleMd`, both refreshing under `--merge` or `--reset` and never prompting under `--caller` (`noPrompt`); `--merge` upgrades a populated `.context/` instead of refusing; `--reset` lists and backs up every context file and entry template it overwrites; the `--reset` confirmation reads its answer with `confirm.Yes`; one backup directory per run (`backup.Dir`) receives the `--reset` snapshot and is passed to the `AGENTS.md`, `CLAUDE.md` and `GETTING_STARTED.md` steps |
| `internal/cli/initialize/core/claude/{claude.go,doc.go}` | bridge only to an `AGENTS.md` that holds the current ctx block (`merge.SectionCurrent`; `BridgeSkipped` otherwise, `BridgeSkippedUnmanaged` when `AGENTS.md` was refused or unreadable, or `--merge` could not write it); leave a `CLAUDE.md` that holds the `ctx:agents` block or already imports `AGENTS.md` alone; takes the same `backupDir` and `noPrompt` as the `AGENTS.md` step |
| `internal/cli/initialize/core/merge/create.go`, `section.go`, `newline.go` | `OrCreate` inserts only the marker-bounded block into an existing file (the template's own `# Project Context` title used to come along as a second H1); the block extraction moves to a `markedSection` helper in its own file, shared with `UpdateMarkedSection`; `OrCreate` refuses a target `validate.ManagedTarget` rejects, returns `FileRead` for an existing file it cannot read instead of treating it as absent, leaves a current block alone (`SectionCurrent`, which the `CLAUDE.md` step also uses) and reports an outdated one unless `Force` is set; the seams trim CR as well as LF, and a file with nothing after the block ends with one line ending; the inserted or refreshed block and the seams take the line ending most of the file's lines use (`LineEnding`, `ToLineEnding` in `newline.go`), for a refresh counted over the lines outside the old block, its seams and a dropped title, the line above that title with its own line ending (the whole file when no other line is left); a refresh drops the template's title from right above the block when the text above it has the file's own H1 outside fenced code (`dropStrayTitle`, `hasH1` in `section.go`); before either write, the file is backed up through `backup.File` into `BackupDir`; the merge prompt reads its answer with `confirm.Yes` from the command's input instead of `os.Stdin`; with `NoPrompt` and no `AutoMerge` a file without markers is skipped with `CtxContentMissing` instead of the prompt |
| `internal/entity/merge.go` | `Force` documented as the refresh of an outdated block; new `NoPrompt` (skip a file without markers instead of asking) and `BackupDir` (where the backup goes; empty for a `.bak` next to the file) |
| `internal/cli/initialize/core/confirm/{confirm.go,doc.go}` | new: `Yes(cmd)` reads one y/N answer through a `bufio.Reader` it installs on the command with `SetIn`, so the `--reset` confirmation and both merge prompts share one buffer (a reader per prompt read ahead and dropped the piped answers of the prompts after it) |
| `internal/cli/initialize/core/entry/find.go` | `FindInsertionPoint` sums `strings.SplitAfter` line lengths, so the offset is exact and never past the end of an H1-only file |
| `internal/config/token/whitespace.go` | the `TrimCR` comment names the merge-seam use |
| `internal/cli/initialize/core/entry/tpl.go`, `core/validate/populated.go`, `core/backup/backup.go` | `TemplatePaths` and `ExistingFiles` list what `--reset` overwrites; the snapshot keeps nested paths (`templates/`); `backup.Dir` names the run's backup directory, relative to the project root, and `WriteSnapshot` copies into it |
| `internal/cli/initialize/core/backup/{file.go,doc.go}` | `File(cmd, backupDir, filename, content)` copies a root file into the run's backup directory as `<file>.bak` (`file.ExtBak`; creating the directory) and reports that path; with no directory (`ctx setup` before `ctx init` has created `.context/`) it keeps the `<file>.<unix>.bak` next to the file |
| `internal/config/file/{ignore.go,ext.go,doc.go}`, `internal/config/initialize/{initialize.go,doc.go}` | `ctx init` adds `.context/.backup-init-*` to `.gitignore`; `ExtBak` is the `.bak` suffix of a root-file backup; the `BackupDirPrefix` comment names every file the directory receives |
| `internal/cli/initialize/core/project/getting_started.go` | refuse a symlinked or non-regular `GETTING_STARTED.md` with `validate.ManagedTarget`, like `AGENTS.md` and `CLAUDE.md`; back up one that differs from the primer to the run's backup directory before rewriting it, in the line ending most of its lines use; leave an identical one alone; report a failed rewrite as a non-fatal `FileWrite` warning |
| `internal/validate/{target.go,doc.go}` | new `ManagedTarget(path)`: absent, a regular file, or refused (symlink, directory, other non-regular file) |
| `internal/cli/setup/core/{agents,codex,opencode,pi}/validate.go` | deleted: their callers use `validate.ManagedTarget` |
| `internal/err/fs/fs.go`, `internal/config/embed/text/err_fs.go`, `internal/assets/commands/text/errors.yaml` | new `NotRegularFile` error |
| `internal/err/initialize/initialize.go`, `internal/config/initialize/initialize.go`, `errors.yaml` | `Populated` names `ctx init --merge` (`MergeFlag`) next to `--reset` |
| `internal/claude/bridge.go`, `comment.go`, `internal/config/claude/integ.go`, `internal/config/regex/markdown.go` | new `AgentsMarked` and `Imports` (`ImportPrefix`, `regex.CodeSpan`, the existing `regex.CodeFenceLine`, `marker.CommentOpen` and `marker.CommentClose`; HTML comments skipped by `uncommented` in `comment.go`) |
| `internal/write/initialize/{init.go,info.go}`, `internal/config/embed/text/initialize.go`, `internal/assets/commands/text/write.yaml` | new `BridgeSkipped`, `BridgeSkippedUnmanaged`, `AlreadyImports`, `CtxContentOutdated` and `CtxContentMissing` messages |
| `internal/drift/{check.go,check_ext.go,detector.go,doc.go}`, `internal/config/drift/types.go`, `internal/config/embed/text/drift.go`, `internal/cli/drift/core/sanitize/sanitize.go`, `internal/assets/commands/text/ui.yaml` | the `agents_bridge` check and the `bridge_target` issue type |
| `internal/cli/setup/core/agents/{agents.go,doc.go}`, `internal/write/setup/{hook.go,doc.go}`, `internal/config/embed/text/hook.go`, `write.yaml` | `Deploy` checks the target, then calls `initialize/core/agents.HandleMd(cmd, backupDir, false, true, true)`, with `backupDir` = `backup.Dir()` when `.context/` is a directory and empty (a `.bak` next to the file) before `ctx init` has created it; the setup-only created, merged and skipped messages are gone |
| `internal/assets/integrations/agents.md` | tool-neutral version of the CLAUDE.md content between `ctx:agents` markers |
| `internal/assets/claude/CLAUDE.md` | bridge: comment plus `@AGENTS.md` inside the `ctx:context` markers |
| `internal/assets/integrations/copilot/copilot-instructions.md`, `write.yaml` | the `ctx:copilot` block points to `AGENTS.md` and keeps only the Copilot session and MCP guidance; the `ctx setup copilot --write` summary says so |
| `internal/cli/setup/core/copilot/{copilot.go,doc.go}` | `DeployInstructions` writes `AGENTS.md` through `setup/core/agents.Deploy` before the `ctx:copilot` block that points to it |
| `internal/cli/initialize/doc.go`, `core/doc.go`, `core/claude/doc.go`, `cmd/root/doc.go`, `cmd/root/cmd.go`, `core/claudecheck/hint.go` | doc comments |
| `internal/assets/commands/text/ui.yaml`, `internal/config/embed/text/initialize.go` | new `init.confirm-agents` prompt for `AGENTS.md`; `init.confirm-claude` reworded for the bridge; both say where the block goes instead of "append" |
| `internal/assets/commands/commands.yaml`, `flags.yaml`, `examples.yaml`, `internal/assets/commands/text/hooks.yaml` | init long help, the `--merge`, `--reset` and `--caller` texts, the init examples (without the retired `--ralph` flag), and the agents setup text |
| `internal/assets/claude/skills/ctx-loop/SKILL.md`, its copies under `internal/assets/codex/skills/` and `internal/assets/integrations/{copilot-cli,opencode,pi}/skills/` | name `ctx init` instead of the retired `--ralph` flag |
| `internal/assets/README.md` | directory map rows |
| `docs/cli/init-status.md`, `docs/cli/setup.md`, `docs/cli/context.md`, `docs/cli/doctor.md`, `docs/operations/migration.md`, `docs/operations/integrations.md`, `docs/operations/upgrading.md`, `docs/operations/runbooks/breaking-migration.md`, `docs/home/common-workflows.md`, `docs/home/configuration.md`, `docs/home/getting-started.md`, `docs/recipes/steering.md` | describe `AGENTS.md`, the bridge, `ctx init --merge` as the upgrade and the drift check; `migration.md` and `upgrading.md` name the gitignored `.context/.backup-init-<UTC-ISO>/` backups and the kept line endings |
| `docs/security/agent-security.md`, `docs/security/design.md`, `docs/recipes/autonomous-loops.md`, `internal/assets/claude/skills/ctx-permission-sanitize/SKILL.md` | hardening advice names `AGENTS.md` next to `CLAUDE.md`: the instructions now live in `AGENTS.md`, and `CLAUDE.md` still controls the import |
| `specs/future-complete/agents-md.md` | status banner: superseded by this spec for the `ctx init` and `CLAUDE.md` parts |
| `specs/codex-integration.md`, `specs/opencode-integration.md` | name `validate.ManagedTarget` as the target check |
| `.context/DECISIONS.md`, `.context/decisions/skills-and-agent-architecture.md`, `.context/learnings/skills-agents-and-tasks.md` | decision superseding the 2026-01-25 entry; the consolidated entries name `AGENTS.md` |
| `AGENTS.md`, `CLAUDE.md` (repository root) | the ctx repository uses the layout `ctx init` now writes: the root `CLAUDE.md` ctx block, wording unchanged, and the project sections after it move into `AGENTS.md` between `ctx:agents` markers, replacing its "Read and follow CLAUDE.md" redirect (an empty duplicate heading in the block is dropped); `CLAUDE.md` keeps its title and takes the template's bridge block. The block keeps this repository's contributor wording, so it is not the template's: `ctx init --merge` run here refreshes it to the template wording after a backup, and a `ctx setup` that writes `AGENTS.md` prints the outdated notice instead |
| `hack/strip-gitnexus.sh` | header comment describes the new root layout |

### Helpers to Reuse

`merge.OrCreate` and `merge.UpdateMarkedSection` (create, prompt,
backup, H1 insertion, block refresh), `agent.AgentsMd()` (template
reader), `validate.ManagedTarget`, `confirm.Yes`,
`claude.AgentsMarked` and `claude.Imports`, `backup.Dir`,
`backup.File` and `backup.WriteSnapshot`, `merge.LineEnding` and
`merge.ToLineEnding`, `write/initialize.Created`.

## Testing

- `internal/cli/initialize/init_test.go`:
  - a fresh init creates `AGENTS.md` with both markers and the
    bootstrap line, and `CLAUDE.md` with the ctx markers, an
    `@AGENTS.md` line and no bootstrap text
    (`TestInitCreatesAgentsMdAndClaudeBridge`);
  - `--merge` into a hand-written `AGENTS.md` or `CLAUDE.md` inserts
    after the H1, or at the top without one, and keeps the content;
    the template heading does not leak into the merged file
    (`TestInitMergeAgentsMdInsertsAfterH1`,
    `TestInitMergeInsertsAfterH1`, `TestInitMergeInsertsAtTopWhenNoH1`);
  - an `AGENTS.md` with a current ctx block is left alone, and an
    outdated one is replaced under `--merge` only, after a backup to
    the run's `.context/.backup-init-*/AGENTS.md.bak` that the output
    names, with no `*.bak` in the project root and no backup under an
    instruction file's own name; while it is outdated,
    `CLAUDE.md` gets no bridge
    (`TestInitExistingAgentsMdWithMarkersUntouched`,
    `TestInitMergeRefreshesOutdatedAgentsBlock`);
  - `--merge` leaves one H1 in an `AGENTS.md` the former setup
    writer appended its template to (`testdata/setup-agents-md.md`,
    byte for byte what it wrote) and in a `CLAUDE.md` the former init
    merged its template into below the H1, and a second run changes
    neither, also for an `AGENTS.md` that held only its H1; with CRLF
    user lines and the LF template the former ctx wrote, every line of
    both results, the H1 included, ends in CRLF
    (`TestInitMergeDropsStrayTitle`);
  - `ctx init --merge` upgrades a populated context: every knowledge
    file and entry template stays byte-identical, `AGENTS.md` is
    created, the old full `CLAUDE.md` block becomes the bridge after
    a backup, the run's backup directory holds that `CLAUDE.md` copy
    and nothing else, `.gitignore` lists `.context/.backup-init-*`,
    and a second run changes nothing and backs nothing up
    (`TestRunInit_MergeUpgradesPopulatedContext`); an edited
    `GETTING_STARTED.md` is backed up to the run's directory before
    it is restored, a current one is left alone whatever its line
    endings, an edited CRLF one is restored with CRLF, and a
    read-only one gets the write warning
    (`TestRunInit_MergeBacksUpEditedGettingStarted`);
  - CRLF root files stay CRLF under `--merge`: the block inserted
    into a hand-written `AGENTS.md`, the bridge that replaces an old
    `CLAUDE.md` block and the primer that replaces an edited
    `GETTING_STARTED.md` end every line in CRLF, each original is
    backed up byte for byte, and a second run reports all three
    current and backs nothing up (`TestInitMergeKeepsCRLF`);
  - plain init refuses a populated context and names `--merge`;
    `--reset` refuses under `--caller`, backs up every file it
    overwrites on yes, into one directory that also receives the
    backup of the `AGENTS.md` block it refreshes, and changes nothing
    on no
    (`TestRunInit_RefuseWhenPopulated`,
    `TestRunInit_ResetRequiresInteractive`,
    `TestRunInit_ResetWithConfirmationBacksUp`,
    `TestRunInit_ResetDeclinedNoChanges`,
    `TestRunInit_ResetWithoutEssentialFilesBacksUp`,
    `TestRunInit_ResetEntryTemplateListError`);
  - a symlinked, hard-linked, directory or self-importing root file
    (`AGENTS.md`, `CLAUDE.md`, or a `GETTING_STARTED.md` symlinked
    outside the project or dangling) is refused or left alone as the
    Edge Cases say, with nothing written or backed up through a link,
    and a refused `AGENTS.md` skips the bridge with "AGENTS.md was
    not updated" (`TestInitRefusesLinkedOrIrregularRootFiles`);
  - answers set with `SetIn` reach each prompt in turn: two `y` lines
    merge both hand-written files, and three with `--reset` confirm
    the reset and merge both (`TestInitPromptsShareInput`); without
    `--merge` the `AGENTS.md` prompt comes first and differs from the
    `CLAUDE.md` prompt (`TestInitMergePromptsDifferPerFile`);
  - under `--caller` without `--merge`, a hand-written `AGENTS.md`
    or `CLAUDE.md` is left byte-identical with no prompt, even
    with answers on the input, and the notice names
    `ctx init --merge` (`TestInitCallerNeverPrompts`);
  - no bridge without the current `AGENTS.md` block (a declined
    merge or one skipped under `--caller`, named
    `ctx init --merge`, or a read-only `AGENTS.md` whose
    outdated block `--merge` cannot refresh, which leaves the old
    `CLAUDE.md` block in place with "AGENTS.md was not updated"); no
    second import in a `CLAUDE.md` that already has one, on its own
    line or inside a sentence; and the bridge for a `CLAUDE.md` whose
    only `@AGENTS.md` sits in a fenced code block or an HTML comment,
    on one line or across several
    (`TestInitSkipsBridgeWithoutAgentsBlock`, which also checks that
    a skipped bridge backs up no `CLAUDE.md`,
    `TestInitClaudeMdAlreadyImportsAgents`,
    `TestInitClaudeMdInertImportGetsBridge`).
- `internal/cli/initialize/core/merge/create_test.go`: an existing
  file that cannot be read is reported and left untouched (Unix,
  non-root; `TestOrCreateUnreadableFileKept`); exact merged bytes for
  an H1-only file, CRLF files, mostly-CRLF and mostly-LF files and an
  empty file, each with an LF and a CRLF template
  (`TestOrCreateMergeSeams`); a refreshed block and its seams in an
  LF, a CRLF and a mostly-CRLF file, a CRLF file holding only the
  title and the block, and a CRLF file an earlier ctx wrote a long LF
  block and title into (merged below the H1, appended, appended to
  the H1 alone) take the line ending of the lines that stay, the
  H1's included; the template's title is dropped from right above
  the block of a file with its own H1 above it (appended, appended
  without a final newline, merged below the H1, CRLF, the H1 below a
  comment or a badge line) and kept where it opens the file, is its
  only H1 (also next to an H1 inside a fenced block) or a `##`
  heading sits above the block, and the original is backed up
  to `BackupDir` as `<name>.bak` with no `.bak` next to it
  (`TestOrCreateRefresh`).
- `internal/cli/initialize/core/merge/section_test.go`: a block is
  current whatever line endings either side uses, and stale or
  half-marked blocks are not (`TestSectionCurrent`).
- `internal/cli/initialize/core/entry/find_test.go`: exact insertion
  offsets, including an H1-only file with and without a trailing
  newline and a CRLF file (`TestFindInsertionPoint`).
- `internal/validate/target_test.go`, `target_unix_test.go`: a
  missing path, a regular file and a hard link are accepted; a
  directory, a symlink (dangling or not) and a FIFO are refused
  (`TestManagedTarget`, `TestManagedTargetFIFO`).
- `internal/claude/bridge_test.go`: an import on its own line or
  inside a sentence counts; one in a fenced block (backticks or
  tildes, closed or not), a code span or an HTML comment (inline,
  multi-line, CRLF, unclosed) does not, while one after a closed
  comment, or after a comment opener inside a code span or a fenced
  block, does (`TestImports`); the shipped `CLAUDE.md` bridge, whose
  import follows a multi-line comment, counts
  (`TestImportsShippedBridge`); `TestAgentsMarked`.
- `internal/drift/check_ext_test.go`: `TestCheckAgentsBridge`, with
  an inline import, a fenced mention and a commented-out import (in
  the file and in the bridge block).
- `internal/cli/setup/core/agents/agents_test.go`: setup creates a
  missing file, inserts the block after the H1 of a hand-written or
  title-only file after a backup (in `.context/.backup-init-*/` as
  `AGENTS.md.bak` when `.context/` exists, with nothing next to the
  file: `TestDeploy_InitializedProjectBacksUpUnderContext`), leaves a
  current block alone and an
  outdated one with the notice, changes nothing on a second run,
  keeps an unreadable file, and refuses a symlink or non-regular
  target.
- `internal/cli/setup/core/copilot/copilot_test.go`:
  `ctx setup copilot --write` writes `AGENTS.md` with the ctx block,
  whatever `.github/copilot-instructions.md` held before
  (`TestDeployInstructions_DeploysAgentsMd`).
- `internal/assets/project_test.go`: both templates carry their
  markers; the CLAUDE.md template has the import and not the
  instructions; the Copilot template points to `AGENTS.md` instead
  of repeating the session-start instructions
  (`TestCopilotInstructions`).
- Repository root (manual): the root `CLAUDE.md` block matches the
  template's bridge block byte for byte; `AGENTS.md` holds the ctx
  block and no link back to `CLAUDE.md`; `make strip-gitnexus` after
  a `gitnexus analyze` leaves both files as committed.

## Non-Goals

- Nested or per-directory `AGENTS.md` files.
- The other per-tool files `ctx setup` writes.
- Gemini CLI's `GEMINI.md` and `.gemini/settings.json`: Gemini CLI
  reads `AGENTS.md` only once the user lists it in `context.fileName`;
  ctx writes neither file.
