# Spec: journal state saves never share a temp file

`state.Save` (`internal/journal/state/state.go`) wrote every save of
`.context/journal/.state.json` through one fixed temp path,
`.state.json.tmp`, and renamed it into place. Two writers running at
once share that path, and one can publish the other's half-written
file. Found while reviewing #221.

## Problem

Every journal state writer goes through `Save`: `ctx journal import`,
`ctx journal site`, `ctx journal sync`, `ctx journal lock` and
`unlock`, and `ctx system mark-journal`. Hooks already run imports
that overlap: the Codex async `Stop` hook and the Claude Code and
Codex `SessionEnd` hooks all run `ctx journal import --all -y`.

With a shared temp path:

1. Both writers open `.state.json.tmp` with `O_TRUNC` and write into
   the same file.
2. When the shorter document is written over the start of the longer
   one, the file holds the short JSON followed by the tail of the
   long one. On Linux and macOS a rename can also publish the file
   while the other writer is still writing into it.
3. The next rename publishes that file as `.state.json`; the other
   writer's rename fails (`ENOENT` on Linux and macOS), or on Windows
   its open or rename of the busy temp file fails.

A malformed `.state.json` is fatal and never repaired: `Load` returns
the parse error, and import, site, sync, lock, unlock and
mark-journal fail with `load journal state: ...` until the file is
moved aside by hand.

Reproduction: `TestSave_ConcurrentWriters` (8 writers, 40 saves each,
one reader loading throughout) against the old `Save` saw a torn
document in 10 of 10 runs on Linux (`unexpected end of JSON input`,
`invalid character 'w' after top-level value`) and in 8 of 10 runs on
Windows. A two-writer loop on Linux left a corrupt final `.state.json`
in 202 of 20,000 rounds.

## Approach

`Save` marshals as before and writes through
`ctxIo.SafeWriteFileAtomic`, the helper journal entries, the site
normalizer, dream state and hub persistence already use: a unique
temp file from `os.CreateTemp` in the journal directory
(`..state.json.tmp.<random>`), write, fsync, close, chmod, rename over
`.state.json`, and removal of the temp file on any error.
`config/file.ExtTmp`, whose only user on main was the old `Save`, is
deleted. #205 used it as the Antigravity queue claim suffix and now
has a constant of its own (`config/agy.SuffixClaim`), so the two PRs
build in either order.

| Situation                                | Before                                   | After                                         |
|------------------------------------------|------------------------------------------|-----------------------------------------------|
| two saves overlap (Linux, macOS)         | torn `.state.json`, or a failed rename   | one complete document; both saves succeed, and the later one silently discards what the earlier one added |
| two saves overlap (Windows)              | torn `.state.json`, or a failed save     | one complete document; a save can still fail  |
| a reader loads during a save             | can read a half-written document         | reads the previous or the new document (on Windows the read can fail while the rename runs) |
| the rename fails                         | `.state.json.tmp` is left behind         | the temp file is removed; the old file stays  |
| `.state.json.tmp` exists (stale or busy) | overwritten and published                | untouched                                     |
| process killed mid-save                  | `.state.json.tmp`, reused by next save   | an orphan `..state.json.tmp.*` stays          |
| file mode on POSIX                       | `0644` masked by the umask               | `0644`, as journal entries already get        |

An orphaned temp file is harmless: every reader of the journal
directory takes only `*.md` files, and the next save uses a new name.
Journal entries written by `SafeWriteFileAtomic` already behave the
same way.

On Windows a rename onto a file that another process is renaming or
holding open for reading fails with an access error (Go opens files
without `FILE_SHARE_DELETE`). `Save` returns that error, the command
reports it as it reported a failed save before, and the previous
complete document stays in place. A `Load` that overlaps the rename
can fail the same way (a sharing violation), as it could before; it
never returns a partial document. The fix removes the torn document
on every OS; it does not make overlapping Windows saves succeed.

A failed save is not harmless when it follows an import that rewrote
grown entries: `ctx journal import` writes the entries first and only
warns when `Save` fails. The previous document then still holds the
old render hashes and source stats, so the next import reads those
entries as edited outside ctx and stops importing their growth. The
old rename had the same exposure; this change neither adds nor
removes it.

## Tests

`internal/journal/state/state_test.go`. Against the old `Save` the
first two fail on every run, and the third failed in 10 of 10 runs on
Linux and 8 of 10 on Windows:

- `TestSave_LeavesSharedTempPathAlone`: a file at `.state.json.tmp`
  stands for another writer's in-flight temp file. `Save` succeeds,
  leaves that file byte-identical, and the saved entry loads.
- `TestSave_FailureLeavesNoTempFile`: a non-empty directory at
  `.state.json` makes the rename fail on every OS. `Save` returns an
  error, the directory and its content are untouched, and the journal
  directory holds nothing else.
- `TestSave_ConcurrentWriters`: 8 writers with documents of
  different sizes save 40 times each while a reader loads. Every load
  parses, the final file is exactly one writer's document, and no
  temp file remains. Save errors fail the test except on Windows,
  where they are tolerated, as are read errors from the OS (not from
  the JSON decoder).

## Acceptance

- The three tests pass on Linux and Windows.
- `git grep -n ExtTmp -- '*.go'` finds nothing.
- `golangci-lint run` is clean on the changed packages, and there are
  no new test failures against a clean `upstream/main`.

## Non-Goals

- **Serializing writers.** `Load`, modify, `Save` from two processes
  is still last-writer-wins: a later save can drop the entries or
  render hashes an earlier one recorded. Before this change that
  overlap often failed with a rename error; now both saves succeed
  and the loss is silent. This holds for two overlapping imports
  too until the journal import lock proposed in #205 lands; that
  lock covers only `ctx journal import`. Serializing the
  other writers (`ctx system mark-journal`, `ctx journal lock` and
  `unlock`, `ctx journal sync`, `ctx journal site`) with that lock is
  an open task in `.context/TASKS.md` (Phase JI).
- A retry for Windows rename errors.
- Recovering from a `.state.json` that is already malformed.
