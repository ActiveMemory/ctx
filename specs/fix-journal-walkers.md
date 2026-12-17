# Spec: journal walkers use WalkDir and skip subagents/

The daily `check-journal` hook and `ctx journal schema check` walk
`~/.claude/projects` with `filepath.Walk`, and the hook also counts
sidechain transcripts that journal import never produces.

## Problem

### A. The unimported-session count includes `subagents/`

`CountNewerFiles` (`internal/cli/system/core/journal/journal_check.go`)
counts every `.jsonl` file newer than the newest journal entry. Claude
Code stores sidechain transcripts under `<session>/subagents/`; they
share the parent's session ID, and the journal parser skips the
directory (`parser.DirSubagents`,
`internal/journal/parser/parser.go`). The hook therefore over-reports:
every sidechain file newer than the newest journal entry adds one to
"N new session(s) not yet imported", a session `ctx journal import`
never produces.

Reproduction: a tree with `s1.jsonl`, `nested/s2.jsonl`,
`s1/subagents/agent-a.jsonl` and `s1/subagents/deep/agent-b.jsonl`,
all newer than the reference time: `CountNewerFiles` returns 4;
import produces 2.

The `ctx-journal-enrich-all` skill computes the same count in shell
(`find ~/.claude/projects -name "*.jsonl" -newermt ...`) to decide
whether to import first, and counts `subagents/` the same way.

### B. Both walkers lstat every entry

`filepath.Walk` calls `os.Lstat` for every visited entry, although
neither callback needs more than the name and the directory bit for
anything but the `.jsonl` files. Claude Code keeps tool-result files
beside the transcripts (tens of thousands on a long-lived history,
against a few dozen transcripts). On Windows each lstat opens the
file: on a history of about 50K entries a walk alone took 31-37 s
with `Walk` and under 1 s with `filepath.WalkDir` (measured while
reviewing #219). A per-entry lstat error (a file removed between the
directory listing and the lstat) also aborts the whole schema-check
walk, since that callback returns the error.

## Approach

1. `CountNewerFiles` resolves a symlinked root with
   `filepath.EvalSymlinks(dir)` (returning 0 on error), walks with
   `filepath.WalkDir`, returns
   `cfgParser.DirSubagents` (`subagents/`) via `filepath.SkipDir`, and
   reads the mtime with `os.Lstat` only for entries with the
   requested extension. An `Lstat` error skips that file, as
   per-file errors are skipped today. It does not use `d.Info()`:
   on Windows that comes from the directory listing, and NTFS does
   not update the directory entry while a writer still holds the
   file open, so a transcript appended to through an open handle
   would keep the mtime of its last close and be missed.
2. `schema.Check` (`internal/cli/journal/core/schema/check.go`)
   walks with `filepath.WalkDir`; its rules are unchanged (it
   already skips `subagents/` and never needs file info). A file
   removed during the walk is no longer lstat'ed by the walker; its
   open in `ValidateFile` fails, is logged as a warning, and the
   walk continues instead of aborting.
3. The `ctx-journal-enrich-all` skill (all six copies under
   `internal/assets`: `claude`, `codex`, `agy`, `integrations/copilot-cli`,
   `integrations/opencode`, and `integrations/pi`) runs
   `ctx journal import --all --yes` unconditionally in Step 0 instead of
   the GNU-only `stat -c %Y` / `find ~/.claude/projects` snippet, so it
   covers every provider, skips `subagents/` and unchanged sessions via
   `.state.json`, and works on macOS and Windows too.
4. `docs/recipes/hook-sequence-diagrams.md` (check-journal) and the
   package docs of `internal/cli/system/core/journal` and
   `internal/cli/system/cmd/checkjournal` say the count skips
   `subagents/`. Both package docs also describe the unenriched
   count as it is (they described frontmatter fields it never reads;
   it uses the journal state file), and the function list of the
   first gets the current signatures.

Only the files that pass the extension check are lstat'ed: a few
hundred transcripts, not the tens of thousands of tool-result files
beside them, so the walk keeps the `WalkDir` saving on Windows and
does no more syscalls than `Walk` on Unix. The entries visited,
their order, `SkipDir` and the root's error handling are the same
under `WalkDir`.

## Tests

- `internal/cli/system/core/journal`:
  `TestCountNewerFiles_SkipsSubagents` (fails before the fix with
  4, want 2): newer top-level and nested `.jsonl` files count;
  files under `subagents/` (direct and nested), older `.jsonl`
  files and other extensions do not.
  `TestCountNewerFiles_OpenWriter` (fails on Windows with
  `d.Info()`: 0, want 1): a file whose mtime was set before the
  reference time and that is appended to after it through a handle
  still open counts.
  `TestCountNewerFiles_MissingDir`: a missing root counts 0.
  `TestCountNewerFiles_SymlinkedRoot`: a symlinked root directory is
  resolved before walking so newer files under it count (skipped when
  the environment cannot create symlinks).
- `internal/cli/journal/core/schema`:
  `TestCheck_ScansSessionFilesOnly` pins the files the check
  validates (top-level and nested `.jsonl`; not `subagents/`, not
  `.txt`), so the switch leaves its results unchanged.

## Acceptance

- The tests above pass; `golangci-lint run` is clean on the changed
  packages, and there are no new test failures against a clean
  `upstream/main`.

## Non-Goals

- The journal parser's own walk (`ScanDirectoryWithErrors`): #219
  moves it to `filepath.WalkDir` with the same change.
- The parser's defensive `/subagents/` path check, which the schema
  check keeps: under `WalkDir` with `SkipDir` it only matters when the
  scan root itself lies under a `subagents` directory, and changing
  what either command reads there is out of scope.
- A shared helper for the `subagents/` skip: the three-line rule is
  repeated in the two walkers rather than extracted, because #219
  and #221 both rewrite the parser's copy. Whichever of this change
  and #219 merges second extracts it for all three walkers.
