# Journal Selective Reading

## Problem

In `arXiv:2611.05306` (*You don't need long context*, Section 3.1 and
Appendix E), the authors identify a fundamental tension in compacting
harnesses: compaction is lossy, and a long-horizon task may occasionally
need to inspect exact values or tool outputs from an earlier stretch (the
"coin-toss history" problem). However, loading the entire past conversation
into the active context recreates the long-context penalty. The paper
resolves this by treating past history and long documents as external
filesystem resources queried through **selective reading**: searching with
`grep` to find relevant line/turn numbers, then reading a bounded window
with a continuation pointer (`next: ...`).

Today, `ctx journal source` (`internal/cli/journal/cmd/source/cmd.go` and
`internal/cli/journal/core/source/show.go`) provides only two extremes when
inspecting a session:

1. **Preview mode (default):** Prints session metadata, tool usage counts,
   and only the first 5 user turns truncated to 100 characters.
2. **Full mode (`--full`):** Dumps every turn, message, and tool result of
   the entire session to stdout with no bound.

An agent cannot search inside a session transcript or read a specific slice
of turns (for example, turns 15 to 25) without dumping the entire session
into its context window.

## Approach

Extend `ctx journal source` show mode with three selective-reading flags
modeled directly on Appendix E.1 of `arXiv:2611.05306`:

1. **`--turns <start:end>`:** 1-based inclusive turn range over the
   session's messages (for example, `--turns 12:18` or `--turns 12:12`,
   matching the 1-based `### Turn N` indices rendered by `--full`). Renders
   full message bodies, tool invocations, and tool outputs only for turns
   within `[start, end]`.
2. **`--grep <text>`:** Case-insensitive literal text search
   across all turns in the target session (matching user text, assistant
   text, tool names/inputs, and tool output content). Emits a compact list
   of matching turn numbers, roles, timestamps, each match's `--turns`
   window, and a snippet of at most 200 characters starting just before
   the match, instructing the caller to inspect surrounding context with
   `--turns <start:end>`.
3. **`--max-chars <n>`:** Character budget cap for bounded output
   (defaults to `6000` when `--turns` or `--grep` is active; `0` =
   unlimited when bare `--full` is explicitly requested). When output is
   truncated by `--max-chars` or when `--turns` ends before the final turn
   of the session, `ctx journal source` prints an explicit header/footer
   containing the exact command to read the next contiguous window:

```text
[session 96765858-0f3a-4c1e-9b2d-5e6f7a8b9c0d turns 10:15 of 42 | 4120 chars] next: ctx journal source --show 96765858-0f3a-4c1e-9b2d-5e6f7a8b9c0d --turns 16:21
```

## Behavior

### Happy Path

1. The agent needs to recall an exact error message or command output from
   a prior session (`96765858-0f3a-4c1e-9b2d-5e6f7a8b9c0d`) that was compacted away.
2. The agent runs:
   ```bash
   ctx journal source --show 96765858-0f3a-4c1e-9b2d-5e6f7a8b9c0d --grep "cipher: message authentication"
   ```
3. `ctx journal source` prints session metadata and the matching turn hits:
   ```text
   Matches in session 96765858-0f3a-4c1e-9b2d-5e6f7a8b9c0d (2 of 42 turns):
   - Turn 18 (Tool Output, 14:22:10, --turns 17:20): ...FAIL internal/cli/pad: cipher: message authentication failed...
   - Turn 19 (Assistant, 14:22:18, --turns 18:21): ...The pad test overwrote ~/.ctx/.ctx.key...
   Hint: read surrounding turns with: ctx journal source --show 96765858-0f3a-4c1e-9b2d-5e6f7a8b9c0d --turns 17:20
   ```
4. The agent runs:
   ```bash
   ctx journal source --show 96765858-0f3a-4c1e-9b2d-5e6f7a8b9c0d --turns 17:20
   ```
5. `ctx journal source` renders turns 17 through 20 in full, capped at
   `6000` characters, and prints the `next:` continuation line for turns
   `21:24`.

### Edge Cases

| Case | Expected behavior |
|------|-------------------|
| `--turns` has invalid syntax (e.g., `abc`, `10:5`, `0:5`, `-1:3`) | Reject with a typed validation error explaining the `START:END` 1-based inclusive format (`1 <= START <= END`). |
| `--turns 50:60` when the session has only 42 turns | Clamp `END` to `42`; if `START > 42`, print an informative empty-range notice (`session has 42 turns; requested start 50 is past the end`) and exit 0. |
| `--grep` text contains regex syntax (e.g., `(`, `[ERROR]` or `error.*`) | Match it as literal text; nothing is compiled, so there is no pattern error. |
| `--grep` finds zero matches in the session | Print `No turns matched "<text>" in session <id> (<N> turns searched).` and exit 0. |
| A later turn in the window does not fit the remaining `--max-chars` budget | Stop before that turn (never print part of it); the `next:` command starts at that turn. |
| Single turn's rendered content exceeds `--max-chars 6000` on its own | Keep its first and last characters within the budget (counted in runes), replace the middle with `... [middle of a N-char turn omitted; whole turn: ctx journal source --show <id> --turns <n> --max-chars 0] ...`, and emit the `next:` command pointing at the next turn. |
| `--all-projects` or a non-default `--max-chars` is set | The `next:` command and the `--grep` hint repeat those flags so they resolve the same session with the same budget; the whole-turn command repeats `--all-projects`. |
| `--grep` match lines exceed `--max-chars` | List whole match lines until the budget is spent (always at least one), then print `... [<K> more matching turns, truncated at <N> chars] next: ctx journal source --show <id> --grep '<text>' --turns <S>:<E>`, where `<id>` is the full session ID (so a rerun cannot move to a newer session under an implicit `--latest`), `<text>` is the query single-quoted for a POSIX shell (`'` written as `'\''`), `S` is the first unlisted match and `E` the end of the searched range; the command repeats `--all-projects` and a non-default `--max-chars`. |
| A `--grep` match is longer than 200 characters (e.g., a long pasted query) | Clip the snippet to 200 characters starting 100 characters before the match start; mark clipped ends with `...`. |
| The text around a `--grep` match has CRLF or lone CR line breaks (e.g., PowerShell output) | Replace each line break with a space, so every match stays on one line. |
| Both `--grep` and `--turns` are supplied | Filter to the turn range `[start, end]` first, then apply `--grep` within that slice; the header's `of <N> turns` counts the turns searched. |
| `--show <id>` where `<id>` is also a prefix of another session's ID (e.g., `2026-01-15-fix-api` and `2026-01-15-fix-api-v2`) | An exact (case-folded) ID match wins. The `next:` and grep hint commands always print the full session ID, so they resolve verbatim. |

### Validation Rules

- `--turns` format is `<start>:<end>` or `<turn>` (shorthand for
  `<turn>:<turn>`), where `start` and `end` are positive integers with
  `1 <= start <= end`.
- `--max-chars` must be `>= 0` (`0` disables character truncation).
- Both are checked before the session lookup, so an invalid value
  prints no metadata block.
- `--grep` is matched as case-insensitive literal text (Unicode simple
  case folding); regex syntax such as `a|b` is not interpreted and nothing
  is compiled at run time.

### Error Handling

| Error condition | User-facing message | Recovery |
|-----------------|---------------------|----------|
| Malformed `--turns` range | `Error: invalid --turns range "10:5": expected START:END with 1 <= START <= END` | Pass a valid 1-based range such as `--turns 5:10`. |
| Negative `--max-chars` | `Error: --max-chars must be non-negative` | Pass a positive integer (e.g., `6000`) or `0` for unlimited. |

## Interface

### CLI

```bash
ctx journal source [--show <id> | --latest] [--turns <start:end>] [--grep <text>] [--max-chars <n>] [--full]
```

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--turns` | `string` | `""` | 1-based inclusive turn range `START:END` (or single `TURN`) to display. |
| `--grep` | `string` | `""` | Case-insensitive literal text to find in session messages and tool outputs. |
| `--max-chars` | `int` | `6000` (bounded) / `0` (`--full`) | Maximum characters to emit in bounded show mode (`0` for unlimited). |

### Skill

Update `/ctx-history` and `/ctx-remember` skill instructions to prefer
`ctx journal source --show <id> --grep "<text>"` and
`ctx journal source --show <id> --turns <start:end>` over `--full` so
agents never dump an entire raw session transcript into a short context.

## Implementation

### Files to Create/Modify

| File | Change |
|------|--------|
| `internal/config/flag/flag.go` | Add flag constants `Turns = "turns"`, `Grep = "grep"`, and `MaxChars = "max-chars"`. |
| `internal/config/embed/flag/journal.go` | Add description keys `DescKeyJournalSourceTurns`, `DescKeyJournalSourceGrep`, and `DescKeyJournalSourceMaxChars`. |
| `internal/assets/commands/flags.yaml` | Add flag descriptions for `journal.source.turns`, `journal.source.grep`, and `journal.source.max-chars`. |
| `internal/config/journal/len.go` | Add `DefaultSelectiveMaxChars = 6000` and `GrepSnippetMaxChars = 200`; remove `SessionIDHintLen` (hints print the full session ID). |
| `internal/config/embed/text/err_session.go` & `journal_source.go` | Add `DescKeyErrSession*` and `DescKeyJournalSource*` text keys for selective reading errors and output lines. |
| `internal/assets/commands/text/errors.yaml` & `write.yaml` | Add error templates for `--turns` and `--max-chars`, and output format strings for `--turns`, `--grep`, and `--max-chars`. |
| `internal/err/session/session.go` | Add error constructors `InvalidTurnRange` and `NegativeMaxChars`. |
| `internal/write/journal/source.go` | Add output helpers for selective turn range banners, the past-end notice, and the grep match header, hint and empty notice. |
| `internal/cli/journal/core/source/types.go` | Add `Turns string`, `Grep string`, and `MaxChars int` to `source.Opts`, plus `TurnMatch` struct. |
| `internal/cli/journal/cmd/source/cmd.go` | Bind `--turns`, `--grep`, and `--max-chars` flags and forward to `Run`. |
| `internal/cli/journal/cmd/source/run.go` | Trigger `RunShow` when `--turns` or `--grep` is non-empty (defaulting to `--latest` if neither `--show` nor positional ID is given). |
| `internal/cli/journal/core/source/selective.go` | Export `ParseTurnRange` and `MatchTurns` (keeping pure exported functions in `selective.go` and unexported rendering helpers in `selective_render.go`). |
| `internal/cli/journal/core/source/show.go` | Dispatch to selective reading when `opts.Turns != ""` or `opts.Grep != ""`; resolve `--show` with `matchSessions`. |
| `internal/cli/journal/core/source/format/format.go` | List ambiguous `--show` matches with their full session IDs. |
| `internal/cli/journal/core/source/match.go` | Add `matchSessions` (an exact session ID wins over a prefix match) and `indexFold` (case-insensitive literal search). |
| `internal/cli/journal/core/source/slice_test.go` | Unit tests for `ParseTurnRange`, literal text matching, character truncation, and `next:` continuation command generation. |
| `internal/assets/claude/skills/ctx-history/SKILL.md` & `ctx-remember/SKILL.md` | Document selective reading with `--grep` and `--turns` (and sync mirrored skill trees). |
| `docs/cli/journal.md` | Document `--turns`, `--grep`, and `--max-chars` with selective-reading examples. |

### Key Functions

```go
// ParseTurnRange parses a "START:END" or "N" turn selector into 1-based
// inclusive bounds clamped against totalTurns.
func ParseTurnRange(spec string, totalTurns int) (start, end int, err error)

// MatchTurns filters session messages within [start, end] for turns
// that contain query as case-insensitive literal text.
func MatchTurns(
	msgs []entity.Message, start, end int, query string,
) []TurnMatch
```

### Helpers to Reuse

- `parse.StripLineNumbers` (`internal/parse`) when rendering or grepping
  tool result bodies.
- `writeRecall.ConversationTurn` and `writeRecall.CodeBlock`
  (`internal/write/journal`) for turn rendering.

## Configuration

No new `.ctxrc` keys required. `DefaultSelectiveMaxChars` (`6000`) matches
the 6,000-character window validated in `arXiv:2611.05306` Appendix E.1.

## Testing

- **Unit (`internal/cli/journal/core/source/slice_test.go`):**
  - `ParseTurnRange`: valid ranges (`"1:5"`, `"7"`, `"10:100"` clamped to
    total), invalid syntax (`"0:5"`, `"5:2"`, `"foo"`).
  - `MatchTurns`: matches user text, assistant text, tool input arguments,
    and tool result stdout/stderr; matches regex metacharacters as literal
    text and folds case across Unicode; returns empty slice on non-match;
    flattens CRLF and lone CR line breaks so a snippet is one line.
  - Bounded rendering: stops on a turn boundary, keeps the head and tail of
    a single turn larger than `--max-chars` (counted in runes), and emits
    accurate `next:` continuation commands; a cut `--grep` listing names
    the session and single-quotes the query in its `next:` command.
- **Unit (`internal/cli/journal/core/source/show_test.go`):** `RunShow`
  rejects an invalid `--turns` or a negative `--max-chars` with empty
  output while a matching session exists.

## Non-Goals

- Full-text indexing or external vector/SQLite search over `.context/journal/`
  (case-insensitive literal scanning over a single session's parsed
  messages is sub-millisecond and dependency-free).
- Replacing `grep` or file reading tools for normal source code files in the
  repository.
- MCP exposure: `ctx_journal_source` stays a list-only MCP tool (`limit`,
  `since`); turn ranges, grep and character budgets are CLI-only.
