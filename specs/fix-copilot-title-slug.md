# Fix: Path-Safe Fallback Slugs and Side-Effect-Free `--dry-run` Renames

`ctx journal import` can put a free-form session title or session ID
verbatim into a journal filename, `--dry-run` renames existing journal
entries, and a renamed entry is overwritten by a fresh render. This
change replaces the path-unsafe characters of the fallback slug and the
short ID, runs the planned renames only when the import really runs,
and keeps a renamed entry's content.

## Problem

### A. The `s.Slug` fallback reaches the filename verbatim

`slug.ForTitle` (`internal/slug/slug.go`) picks the slug of a journal
filename: the enriched `title`, else the first prompt through
`FromTitle`, else `s.Slug` as is, else the short session ID.
`FromTitle` keeps only ASCII letters and digits, so `s.Slug` is used
whenever an entry has no enriched title and its first prompt is empty
or holds no ASCII letter or digit (CJK, Cyrillic, emoji).

`s.Slug` is not always a slug:

| Tool               | `Slug` source                                          |
|--------------------|--------------------------------------------------------|
| Claude Code        | the transcript's random kebab slug                     |
| Copilot            | `raw.CustomTitle`, the chat title (`copilot_build.go`) |
| Markdown           | the session file's base name (`parse.go`)              |
| Codex, Copilot CLI | not set                                                |

`plan.Import` joins the slug into
`filepath.Join(journalDir, "YYYY-MM-DD-<slug>-<short-id>.md")`, and
`execute.Import` writes that path with `io.SafeWriteFileAtomic`, which
creates no parent directory and does not check that the path stays in
the journal directory. For a Copilot chat titled
`Fix /api/v1: crash`:

- the planned path is `journal/2026-01-15-Fix /api/v1: crash-<id>.md`,
  a subdirectory that does not exist. The write fails on Linux, macOS,
  and Windows (which also rejects `:`), every sweep warns again, and
  the session is never imported.
- `..` resolves lexically. The title `a/../../../escape` plans
  `journal/../../escape-<id>.md`, two levels above `.context/journal/`
  (the project root), and the write there succeeds.

The short ID that ends every filename (`s.ID[:8]`, also the last
slug fallback) comes from the same tool data: a Markdown session's
file name, a Copilot `sessionId`. `JournalFilename` used it verbatim,
so a Markdown session `fix:auth.md` written on Linux produced
`...-fix:auth.md`, and a `sessionId` holding `/` could again place the
entry outside the journal directory.

### B. `--dry-run` renames entries

`importer.Run` (`internal/cli/journal/cmd/importer/run.go`) executed
`plan.RenameOps` (`index.RenameJournalFiles` plus `state.Rename`)
before the `--dry-run` return. A dry run renamed entries on disk but
never saved the state, so `.state.json` kept the old filenames and
their render hashes and marks. Declining the `--regenerate`
confirmation prompt did the same. The dry-run summary did not mention
renames.

### C. A renamed entry is overwritten

`plan.Import` decided each part's action from the file under the NEW
name. That file does not exist until `Run` renames the old one, so the
action was `ActionNew`, and `execute.Import` wrote a fresh render over
the renamed file: the `locked` flag, enriched frontmatter (topics,
summary) and hand edits to the body were lost, while the dry run
reported the session as `Would import 1 new.` The lock
checks and the body-edit guard looked at the new name too. On `main`
this hits every entry whose title changes the slug (for example after
enrichment adds a `title`); item A adds the entries listed under
"Renamed files on re-import" below. Claude Code's `SessionEnd` hook
runs `ctx journal import --all -y` silently, so the loss happens on the
first session end after the name changes. Only the first part's state
entry followed a rename (`state.Rename` on `<base>.md`), so the render
hashes and marks of parts 2 and up stayed under the old names.

Judging a renamed entry under its old name (item 4 below) adds one
more case. `index.RenameJournalFiles` rewrites every occurrence of the
old base name in every part of a multi-part entry (`UpdateNavLinks`:
the links between the parts). A part that is skipped keeps the render
hash of its body before that rewrite, so the next growth sweep reads
the part as edited outside ctx (`ActionForeignEdit`) and never imports
the growth. The common case is a Claude Code session of more than 200
messages that enrichment titles and the user resumes later.

## Approach

1. **Replace, don't re-slug.** In the `s.Slug` fallback, `ForTitle`
   replaces every character matched by the new
   `regex.FilenamePathUnsafe` with `-`: the path separators `/` and
   `\`, the Windows-reserved `:` `*` `?` `"` `<` `>` `|`, and ASCII
   control characters. Nothing else changes: spaces, case, dots, and
   non-ASCII letters stay, so an entry whose name was already safe
   (`My Chat`, `認証エラーを修正`, every Claude Code slug) keeps its
   filename and is not renamed. `ForTitle` is the one function every
   producer's slug passes through on its way to a filename, so no
   parser changes. Trailing dots and spaces are not trimmed: the slug
   sits in the middle of the filename (`-<short-id>.md` follows it),
   so Windows' rule against a trailing dot or space never applies, and
   trimming would rename entries whose names are valid everywhere.
   `JournalFilename` and the short-ID fallback of `ForTitle` apply the
   same replacement to `s.ID[:8]`. A sanitized `s.Slug` fallback longer
   than `rc.TitleSlugMaxLen()` runes is truncated to fit (preferring the
   last hyphen boundary and trimming trailing hyphens unless doing so
   would empty it), so over-long titles cannot produce invalid filenames.
2. **Renames after the last exit.** `Run` now returns from `--dry-run`
   and from a declined confirmation before any rename, and applies the
   renames right before `execute.Import` writes the entries.
3. **Report renames.** `write/journal.ImportSummary` takes the number
   of planned renames and prints it first (`Would rename 1 existing,
   skip 1 existing.`), in the dry-run summary and in the confirmation
   summary. The text key is `write.journal-import-part-rename`. The
   final summary (`write.journal-source-renamed`) reads `Renamed 1
   session(s) to their new filenames`, not `to title-based
   filenames`: a rename of a path-unsafe name does not come from a
   title.
4. **Judge the entry under its current name.** When `plan.Import`
   plans a rename, it evaluates each part against the file and the
   state entry under the old name (`io.SafeStat`, `state.Locked`,
   `lock.HasLocked`, the body-edit guard, adoption) and keeps the new
   name as the target. `Run` renames before `execute.Import`, so a
   regenerated part reads the existing frontmatter from the renamed
   file. A renamed entry is then skipped, completed, or left locked
   exactly as it would be under its old name, and the dry run counts
   it once, as a skip.
5. **Move every part's state, re-hash the owned parts.** `Run` calls
   the new `plan.Rename` for each planned rename. Before it renames
   the files, `Rename` records which parts are still ctx's last write
   under the old name (the body-edit guard, `bodyEdited`). It then
   calls `index.RenameJournalFiles`, which returns a per-part `[]bool`
   reporting whether each part succeeded moving (or was absent on disk)
   and rewrites navigation links only inside parts that actually moved.
   `Rename` renames the state entry and re-hashes owned bodies only for
   parts where `moved[p-1]` is true; a part whose file move fails keeps
   its state under the old name, and a hand-edited part keeps its old
   hash and stays protected. A later growth sweep completes the owned
   parts.
6. **Never take a name another entry holds.** Item 1 maps names that
   differ only in replaced characters to one filename: the Markdown
   sessions `fix:auth.md` and `fix-auth.md`, which main writes as
   `...-fix:auth-fix:auth.md` and `...-fix-auth-fix-auth.md`, both map
   to the second name. `index.RenameJournalFiles` renames with
   `os.Rename`, which replaces an existing target, and `state.Rename`
   replaces the target's state entry. A rename of the first entry onto
   the second would delete the second's body for good: its session
   stays recorded in `.state.json`, and the surviving file counts as
   its entry. `plan.Import` therefore plans a rename only when both
   hold:
   - No part's new name is held by another file (`heldByOtherFile`):
     the name exists and `os.SameFile` says it is not that part's old
     file. A plain existence check would block a rename that changes
     only letter case on a case-insensitive file system, where the new
     name resolves to the old file.
   - No session planned earlier in the same import takes the name. Its
     file may not exist yet.

   Otherwise the entry keeps its old name, and its parts are judged
   and written there. A session that has no entry yet is skipped
   (`ActionSkip`, reported as `exists`) when another session takes its
   name; its source is not recorded, so a later import plans it again.
   Another session takes the name in two ways:
   - A session planned earlier in the same import maps to it.
   - The entry under that name was written in an earlier import and
     names another session in its frontmatter (`heldByOtherSession`).
     Without this check the session took that entry for its own: the
     first import skipped it as existing and recorded its source, and
     once its transcript grew, the next import re-rendered the entry,
     leaving the other session's frontmatter over this session's body.
     A forced import (`--regenerate`, a single session by ID) replaced
     the body at once. The same holds on main for two sessions that
     share their first 8 ID characters; item 1 adds the sessions whose
     names differ only in replaced characters.

   The check reads the entry's own `session_id`, not the session
   index. The index keys an entry that has no `session_id` (a legacy
   export) by the last 8 characters of its file name, which is not the
   ID of a session whose ID is shorter than 8 characters or holds a
   replaced character, so a reverse lookup would take that session's
   own legacy entry for another session's and never adopt it. An entry
   without a `session_id` is adopted as before. The frontmatter reader
   (`index.ExtractFrontmatterField`) trims quote characters from the
   value, so the session's ID is compared without them: a session
   whose ID starts or ends with `"` or `'` still gets its own entry.

### Renamed files on re-import

This change makes the next import rename an existing entry in two
cases, both only for entries written on Linux or macOS (Windows could
not write them). A name with `/` was written only where its `..`
segments resolved it: `x/../y` became `y-<short-id>.md` inside the
journal and is renamed on the next import, and a name that resolved
outside the journal is not found there, so the import writes a new
entry and leaves the stray file in place:

- its slug came from the `s.Slug` fallback (no enriched title, a first
  prompt without ASCII letters or digits) and the session name holds
  one of `\ : * ? " < > |` or a control character;
- its short ID (the first 8 characters of the session ID) holds one of
  those characters, for example a Markdown session file named
  `fix:auth.md`.

The rename keeps the entry's content (item 4): frontmatter, body, and
lock stay as they were, except that in a multi-part entry every
occurrence of the old file name (the links between the parts) becomes
the new name, in locked entries too. `--dry-run` shows the count
first.

## Tests

Each fails before its fix, except `TestRun_ImportAppliesRenames`,
which guards that a real import still renames, and
`TestImport_CaseOnlyRename`, which guards that the collision check of
item 6 lets a case-only rename through:

- `internal/slug`: `TestForTitle_FallbackSlugIsPathSafe`. In the
  fallback, `/`, `\`, `:`, `*`, `?`, `"`, `<`, `>`, `|`, and control
  characters become `-`; `My Chat`, `認証エラーを修正`, and `Fix bug.`
  come back unchanged. `TestForTitle_LongFallbackSlugCapped`: fallback
  slugs longer than `rc.TitleSlugMaxLen()` runes are truncated on a
  hyphen or rune boundary with valid UTF-8 and no empty result.
  `TestForTitle_ShortIDFallbackIsPathSafe`: the
  session ID `fix:auth/x-uuid` gives the slug `fix-auth`.
- `internal/cli/journal/core/source/format`:
  `TestFormatJournalFilename_ShortIDIsPathSafe`. The IDs `fix:auth`
  and `a/../../x-uuid` give `...-fix-auth.md` and `...-a-..-..-.md`.
- `internal/cli/journal/core/plan`: `TestImport_FallbackSlugFilename`.
  A Copilot-shaped session whose entry exists under the name earlier
  releases wrote (`My Chat`, `認証エラーを修正`) plans no rename and
  keeps that filename; `Fix /api/v1: crash` and `a/../../../escape`
  plan a path directly inside the journal directory.
  `TestImport_RenamedGrownEntry`: a grown session whose entry exists
  under an older name, with its render hash recorded under that name,
  plans `ActionRegenerate` (counted as grown) for the new name instead
  of `ActionNew`.
- `internal/cli/journal/cmd/importer`, end to end through the cobra
  command over a Markdown session whose entry exists under another
  name:
  - `TestRun_DryRunReportsRenamesWithoutApplyingThem`: `--all
    --dry-run` leaves the journal directory as it was and reports
    `rename 1 existing`.
  - `TestRun_DeclinedPromptLeavesRenamesUnapplied`: answering `n` to
    the `--regenerate` prompt leaves the entry under its old name; the
    prompt summary reports the rename.
  - `TestRun_ImportAppliesRenames`: `--all --yes` still renames the
    entry and reports it.
  - `TestRun_RenameKeepsEntryContent`: an old entry with `topics`, a
    hand-edited body, and (in one case) `locked: true`; the dry run
    reports `rename 1 existing` and `skip 1 locked` or `skip 1
    existing`, no new import, and `--all --yes` leaves the renamed
    file byte for byte equal to the old one.
- `TestRun_RenameMovesPartState` (same package, a two-part Claude Code
  transcript): after an enriched title renames the unchanged entry,
  `.state.json` holds no render hash under the old part 2 name, and
  the hash under each new part name is the hash of that file's body
  after the nav-link rewrite. The transcript then grows to 205
  messages, and the next import completes part 2 (it holds
  `message 204`) instead of skipping it as edited outside ctx.
- `TestRun_RenameKeepsMultiPartContent` (same package): a locked,
  hand-edited two-part entry is renamed; each part equals its old
  content with the old base name replaced by the new one.
- `internal/cli/journal/core/plan` `TestRename_RehashesOwnedParts`: a
  two-part entry whose part 1 is ctx's last write and whose part 2
  was edited by hand; after `Rename`, part 1's hash matches its
  rewritten body and part 2 keeps its old hash.
  `TestRename_FailedFileMoveKeepsOldState`: when part 2's rename fails
  (blocked by a non-empty directory), part 1 updates normally while part
  2 keeps its state and lock mark under the old filename.
- `internal/cli/journal/core/index`:
  `TestRenameJournalFiles_PartialFailureAndClamp` and
  `TestUpdateMovedNavLinks_SkipsUnmovedTarget` pin `numParts` clamping,
  per-part `moved` reporting, and leaving unmoved/foreign targets
  untouched during navigation-link updates.
- `internal/cli/journal/core/plan`, the name collisions of item 6:
  - `TestHeldByOtherFile`: a different file under the new name of
    part 1 or part 2 blocks the rename, also when the old part 2 does
    not exist; free names and a file past the part count do not.
  - `TestHeldByOtherFile_SameFile`: the entry's own file under the new
    name (a name in another letter case, a hard link) does not block
    it.
  - `TestImport_RenameOntoAnotherEntry`: the new name is another
    entry's file; no rename is planned, and the action targets the
    old name.
  - `TestImport_CaseOnlyRename`: the old name is the new name in upper
    case; the rename is planned.
  - `TestImport_SameNameInOneBatch`: two sessions with one filename,
    one of them with an entry under an older name. Planned after the
    session without an entry, the rename is dropped; planned before
    it, the rename stays, and the other session is skipped without a
    recorded source.
  - `TestHeldByOtherSession`: only an entry whose frontmatter names
    another session ID is held; a missing file, an entry without
    frontmatter or without a `session_id`, the session's own ID, and
    its own ID in quote characters are not.
  - `TestImport_NameHeldByEarlierImport`: a session without an entry
    whose name holds an entry with another `session_id`. Planned
    alone (in a sweep or by ID), before or after that entry's session,
    it is skipped and its source is not stashed. All but the last fail
    without `heldByOtherSession`; by ID the plan was
    `ActionRegenerate` on the other session's entry.
  - `TestImport_AdoptV1Session` (unchanged) guards that an entry
    without a `session_id` is still adopted.
- `TestRun_RenameKeepsAnotherEntry` (`internal/cli/journal/cmd/importer`):
  the name an entry would be renamed to holds another session's
  entry; after `--all --dry-run` and after `--all --yes` both files
  have their content, and neither summary reports a rename.
- `TestRun_NameHeldByEarlierImport` (same package): two Claude Code
  transcripts that share their short ID and first prompt. The first is
  imported and its transcript removed; the second then arrives and
  grows. After each import the first entry is byte for byte what the
  first import wrote, and `.state.json` holds no source for the
  second session. Without the check the second session is recorded
  after its first import, and after the growth the entry holds its
  body under the first session's frontmatter.

## Acceptance

- `ctx journal import --all --dry-run` changes no file in
  `.context/journal/` and counts planned renames in its summary.
- A Copilot chat titled `Fix /api/v1: crash` with a CJK first prompt
  is imported as `YYYY-MM-DD-Fix -api-v1- crash-<id>.md` on every OS.
- A renamed entry keeps its frontmatter, body, and lock; in a
  multi-part entry only the links between the parts change.
- A renamed multi-part entry that ctx still owns is completed when its
  session grows.
- No import renames an entry onto a file that is not the entry's own,
  two sessions imported together never write the same filename, and a
  session never takes or rewrites an entry that names another session.
- `golangci-lint run` is clean, and there are no new test failures
  against a clean `upstream/main`.

## Non-Goals

- Changing how the enriched title or the first prompt become a slug.
- Sanitizing `s.Slug` in the parsers. `ForTitle` covers every
  producer at once.
- Distinct filenames for sessions that map to one name. Here the later
  one keeps its old name or is skipped, in every import while the
  other entry holds the name; #230 names such sessions by their full
  ID. An entry without a `session_id` under a session's name is still
  adopted as that session's entry, as on main.
