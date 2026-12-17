# Spec: Codex rollouts keep the ID of their first session_meta

Found while reviewing #219.

The Codex parser takes a rollout's session ID, cwd, git branch,
originator, and start time from the last `session_meta` line in the
file. A sub-agent rollout holds more than one, and the last one
belongs to its parent, so the rollout is listed and imported under
its parent's identity.

## Problem

`Codex.applyMeta` (`internal/journal/parser/codex_convert.go`)
overwrites `ID`, `CWD`, `Project`, `Entrypoint`, `GitBranch`, and
`StartTime` on every `session_meta` line. `ParseFile` applies lines in
file order, so the last meta wins.

A rollout with several `session_meta` lines is common. In a survey of
283 local rollouts, 145 had more than one, and in all 145:

- the meta IDs differ;
- the first meta's ID is the one in the rollout's file name (true for
  all 283 files), and that meta carries `forked_from_id` and
  `parent_thread_id`, which point at a later meta in the same file;
- every later meta comes before the first `response_item`;
- the first meta's `source` is a sub-agent's,
  `{"subagent":{"thread_spawn":{...}}}`: every multi-meta rollout in
  the survey is a thread spawned by a Codex agent, none is a fork
  made by the user;
- the first and the second meta have the same `cwd`.

So Codex writes the sub-agent's own meta first, then copies the
parent's history, the parent's `session_meta` included (and, for a
sub-agent of a sub-agent, the grandparent's). The last meta describes
an ancestor.

Effects of taking the last one:

- The sub-agent is listed and imported under the parent's session ID.
  The journal keeps one transcript per ID (the one with the most
  messages, `internal/journal/parser/query.go`), so either the
  sub-agent or the parent's own rollout disappears from
  `ctx journal source` and `ctx journal import`, and the parent's
  entry may be rendered from a sub-agent's transcript.
- Start time is the parent's creation time, which inflates the
  duration by the parent's age.
- cwd, project, git branch, and originator are the parent's. In the
  survey they were always the same as the sub-agent's, so this shows
  only when the two differ.

Reproduction: `CODEX_HOME/sessions` holding a parent rollout (one
turn) and two sub-agent rollouts spawned from it (each: its own meta,
then the parent's meta and first turn, then one turn of its own);
then `ctx journal source --tool codex --all-projects` in an
initialized project (Date column omitted):

```
Found 1 sessions

  Slug  Project  Duration  Turns    Usage
        probe         <1m      2
```

One session under the parent's ID, carrying a sub-agent's transcript
(2 turns); the parent's own rollout (1 turn) and the other sub-agent
are gone. A fork-shaped rollout whose own meta names another project
and a start four hours after its parent's shows the other effects:

```
Found 1 sessions

  Slug  Project  Duration  Turns    Usage
        parent         4h      2
```

Sub-agent rollouts with a single `session_meta` exist too (25 in the
survey: 18 spawned threads, 7 review threads). Their only meta is
their own, so they are already listed and imported as sessions of
their own.

### Sessions with the same date, slug, and ID prefix share one entry

Keeping only the first meta gives each multi-meta sub-agent its own
ID, but importing every sub-agent as an entry of its own loses
entries. A journal filename is `<date>-<slug>-<ID[:8]>.md`
(`JournalFilename`, `internal/cli/journal/core/source/format`). The
slug comes from the first user message, which a spawned sub-agent
copies from its parent, and Codex IDs are time-ordered UUIDv7, so
`ID[:8]` is the same for rollouts created within about a minute of
each other. `plan.Import` plans every session whose file is missing
as new and never checks whether another session in the same batch
maps to the same file: the import writes them all to one file,
reports each as imported, and records every source in `.state.json`,
so the overwritten transcripts are never written again. Over the same
local store (parsed, one transcript per ID, planned), importing
sub-agents under their own IDs gave 46 colliding filenames shared by
113 sessions, 67 entries lost.

The loss is not limited to sub-agents, and it is already on main:
sessions that are not sub-agents collide the same way. Two `codex
exec` runs with the same first prompt, started within the same
minute, map to one filename (in the surveyed store, 4 root sessions
started within 28 s shared one, 3 entries lost), and so does a fork
made within that window. Rule 4 below gives every session an entry of
its own; rule 2 keeps sub-agents out of the journal for their own
reasons.

## Approach

1. `applyMeta` returns at once when the session already has an ID, so
   the first `session_meta` that names a session sets every meta
   field. All the fields it sets had the same defect, since they all
   describe the session the meta belongs to: `ID`, `CWD` and
   `Project`, `Entrypoint`, `GitBranch`, and `StartTime` (and with it
   `Duration`).
2. A rollout whose first `session_meta` has an object `source` with a
   `subagent` key (a spawned or review thread, for example) yields no
   session, the way the Claude Code parser skips transcripts under
   `subagents/` (`ScanDirectoryWithErrors`,
   `internal/journal/parser/parser.go`): a sub-agent works for its
   parent's session, and a multi-meta sub-agent's entry would open
   with a copy of the parent's history. This
   covers single-meta sub-agent rollouts too, which main imports
   today. `parser.IsSubagentTranscript` (`internal/journal/parser/subagent.go`)
   shares the `isCodexSubagentSource` predicate so
   `CountNewerFiles` (`internal/cli/system/core/journal/journal_check.go`)
   also skips Codex sub-agent rollouts (peeking only at files newer than
   `refTime`, at most one non-empty line for non-`rollout-` files and up
   to `cfgParser.LinesToPeek` lines for `rollout-*.jsonl`).
3. `plan.Import` cleans up after a switch of source transcript. Before
   this change the transcript behind an ID could only grow (the
   richest copy wins); a parent entry rendered from a sub-agent's
   transcript now switches to the parent's own, which can need fewer
   parts. When the source file changed and the entry's first part is
   re-rendered, the parts past the new part count that ctx still owns
   (not locked, body unedited) are planned as `ActionRemove`;
   `execute.Import` deletes them, drops their journal state, and
   prints `removed orphan: <file>`. A failed delete keeps the
   session's source stat unadvanced, so the next sweep retries.
   `staleParts` finds the parts by listing the `<base>-pN.md` files in
   the journal directory, not by counting up from the new part count
   until a file is missing: a removal that deleted part 2 and failed
   on part 3 leaves a gap, and the retry has to find part 3 behind it.
   If the re-render of the session's part 1 fails, its parts are not
   deleted (part 1 still links to them); the next sweep plans both
   again. The plan counts the removals (`RemoveCount`), so `--dry-run`
   and the confirmation prompt report them (`remove N stale part(s)`).
4. `plan.Import` keeps track of the entry names taken, by an indexed
   entry (the session index maps each session ID to its entry) or by
   a session planned earlier in the same batch. A session whose
   `<date>-<slug>-<ID[:8]>.md` is taken by another session is named
   `<date>-<slug>-<full ID>.md` (`JournalFilenameWithID`). The index
   keeps the choice stable: on later sweeps each session finds its own
   entry under the name it got, whatever the order of the batch. The
   choice is also sticky: a session whose entry already has its
   full-ID name keeps it when the short name is free again, because
   its holder was renamed (enrichment gave it a title) or deleted.
   Moving back would rename an entry for no gain, and on main a
   renamed entry is re-rendered as new, which drops its lock, its
   frontmatter and its hand edits. When the session's own slug
   changes, its name is chosen afresh: the short name with the new
   slug, or the full-ID name if another session holds that one.

Unchanged:

- `Model` comes from `turn_context`, and the last one still wins.
- Token totals come from the last cumulative `token_count` event.
- A rollout that is not a sub-agent's but still copies another
  session's history after its own meta (a fork, `forked_from_id`)
  keeps it in its transcript, as for a Claude Code `--fork-session`
  transcript, and is imported under its own ID. None of the surveyed
  rollouts is such a fork; rule 1 covers it whenever one appears.
- `ParseLine` is line-local: it still reports the ID of whichever
  meta line it is given. It has no production caller.

After the fix the first reproduction lists the parent's own rollout
and no sub-agent, and the second lists the fork and the parent under
their own IDs, projects, and start times (Date column omitted):

```
Found 1 sessions

  Slug  Project  Duration  Turns    Usage
        probe         <1m      1
```

```
Found 2 sessions

  Slug  Project  Duration  Turns    Usage
        probe         <1m      2
        parent        <1m      1
```

Upgrade effect: a journal entry that was rendered from a sub-agent's
transcript under its parent's ID now resolves to the parent's own
rollout. Import treats the different source file as growth and
re-renders the entry (a hand-edited or locked entry is left as it
is, and so are its parts); parts past the new part count are removed
as above. As on every growth re-render, the entry's YAML frontmatter
is kept, so its `model` and `tokens_in`/`tokens_out` still show the
sub-agent's values; editing those lines, or deleting the entry and
running `ctx journal import <parent-id>`, refreshes them. Entries
already imported for single-meta sub-agent rollouts stay as they are:
import never deletes the entry of a session it no longer lists. A
session whose entry another session's import overwrote gets an entry
again, under its full-ID name, on the next sweep that still finds its
rollout.

## Tests

- `internal/journal/parser`: `TestCodexParser_ParseFile_Forked`
  parses a forked rollout fixture that is not a sub-agent (own meta,
  then the parent's meta, a copied turn, and a new turn; parent and
  fork differ in every meta field). It asserts the fork's own ID, cwd
  and project, git branch, originator, start time, and duration; the
  model from the last `turn_context`; and that the copied turn stays
  in the transcript. Before the fix it fails on every meta field.
- `internal/journal/parser`: `TestCodexParser_ParseFile_Subagent`
  parses a spawned sub-agent rollout in the observed shape
  (`source.subagent.thread_spawn`, `parent_thread_id`,
  `agent_nickname`, the parent's meta and a copied turn after its
  own) and a single-meta review sub-agent (`{"subagent":"review"}`);
  both yield no session.
- `internal/journal/parser`: `TestIsSubagentTranscript` covers spawned
  and review fixtures, renamed line-1 detection, leading malformed lines
  in `rollout-*.jsonl`, non-`rollout-` files stopping after line 1,
  normal/forked rollouts, Claude transcripts, and missing/non-JSONL
  paths. `internal/cli/system/core/journal`:
  `TestCountNewerFiles_SkipsCodexSubagents` verifies newer Codex
  sub-agent rollouts are excluded from the unimported-session count.
- `internal/cli/journal/core/execute`:
  `TestImportCycle_CodexSubagentsSkipped` scans a store holding a
  parent and two sub-agents with the same date, first prompt, and ID
  prefix, then plans and executes the import: the journal gets one
  entry, and `.state.json` records only the parent. Before the skip it
  records three sessions for one file.
- `internal/cli/journal/core/execute`:
  `TestImportCycle_SourceSwitchRemovesStaleParts` imports a five-part
  entry, edits part 3 by hand, locks part 4 in the journal state,
  adds `locked: true` frontmatter to part 5, switches the source to a
  one-part transcript, and imports again: the plan removes only part
  2 (`RemoveCount` 1), part 2 is deleted and forgotten by the journal
  state, parts 3 to 5 are kept, and the entry is re-rendered.
- `internal/cli/journal/core/execute`:
  `TestImportCycle_SourceSwitchKeepsPartsWhenEntryWriteFails`: when
  the re-render of part 1 fails, the stale parts stay and the source
  stat does not advance.
- `internal/cli/journal/core/execute`:
  `TestImportCycle_FailedRemoveIsRetried`: a stale part that cannot
  be deleted keeps the source stat unadvanced, and the next plan
  removes it again. In the three-part case part 2 is deleted and part
  3 is not; the next plan still removes part 3.
- `internal/cli/journal/core/plan`:
  `TestImport_SameNameSessionsGetDistinctEntries`: two sessions with
  the same date, first prompt, and `ID[:8]` get two names, the second
  with its full ID; a later sweep keeps both names whatever the batch
  order; a session whose short name an entry of another session holds
  gets its full-ID name; once the holder of the short name is renamed,
  the other session keeps its full-ID name, and no rename is planned.
- `internal/write/journal`: `TestImportSummary_StaleParts`: the
  dry-run summary reports the stale parts.
- `internal/cli/journal/core/plan`:
  `TestImport_SwitchKeepsStalePartsOfEditedEntry`: after a switch,
  an entry whose first part was edited by hand plans no removal.

## Non-Goals

- Dropping the copied history from a fork's transcript, or counting
  it once across sessions: that is a consumer's concern (Phase A of
  `ctx dream`, #219), not the parser's.
- Recording `forked_from_id` or `parent_thread_id` on the session.
