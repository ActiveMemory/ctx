# Spec: fix the empty Constitution tier of the `ctx agent` packet

## Problem

`extract.CheckboxItems` (`internal/cli/agent/core/extract/extract.go`)
ran `regex.Task` with `FindAllStringSubmatch` over the whole
CONSTITUTION.md. `regex.Task` is `^(\s*)-\s*\[([x ]?)]\s*(.+)$` without
`(?m)`, so `^` and `$` anchor only at the start and the end of the
file, and no rule of a real CONSTITUTION.md ever matched.

Tier 1 of the packet (Constitution) was therefore always empty: no
`## Constitution (NEVER VIOLATE)` section in the Markdown packet and
`"constitution": []` in the JSON packet, in every integration that
injects `ctx agent`. `docs/cli/init-status.md` promises the opposite:
"always included in full" and "All rules (*never truncated*)".

Switching to `regex.TaskMultiline` alone is not enough. It matches
only the first line of a rule, and 9 of the 22 rules in the default
template wrap onto continuation lines, so they would render cut
mid-sentence ("The human is the **final authoritative").

## Design

`CheckboxItems` applies `regex.Task` one line at a time, the way its
doc comment and every other caller use it, and folds continuation
lines into the open item:

- a line that matches `regex.Task` starts a new item (checked or
  unchecked, nested or not);
- a non-blank line that is not a checkbox item and is indented
  deeper than the open item's dash continues the open item; its
  trimmed text is appended after one space;
- a non-blank line indented no deeper than the dash continues the
  open item too, unless it opens a new block (`regex.BlockStart`): an
  ATX heading, a block quote, a bullet item (`-`, `*`, `+`), an
  ordered item numbered 1, a code fence, a thematic break, or a line
  that starts with `<`. CommonMark and GitHub render such a "lazy
  continuation line" as part of the same list item, so the author
  sees one complete rule. Cutting it can reverse the rule: of
  `- [ ] It is fine to force-push feature branches, but never` /
  `force-push main.` only the first line would remain. As in
  CommonMark, an ordered item interrupts a paragraph only when it is
  numbered 1, so a wrapped line that begins with `3. ` is kept;
- a blank line ends the open item, and so does a block start at or
  left of the dash (a sibling plain bullet of a nested rule is not
  glued to it);
- lines inside an HTML comment block (`<!-- ... -->`) are skipped,
  the way Claude Code strips block comments from CLAUDE.md, so a
  rule commented out does not reach the packet. A comment that
  opens at or left of the dash is a block start like the others
  and ends the open item: in CommonMark it is an HTML block that
  interrupts the list item, so the prose after it is a separate
  paragraph and must not be glued onto the rule. A comment indented
  deeper than the dash is skipped and the item goes on.

Lines are split on LF; a CRLF file gives the same items because each
part is trimmed. The result is non-nil (`[]` in JSON) when the file
has no checkbox item; `ConstitutionRules` still returns nil when
CONSTITUTION.md is absent.

The other `regex.Task` callers (drift fix, task complete and count,
watch apply, `entity.TaskBlock`, the MCP task handler, tidy, trace)
already match single lines and are unchanged. `UncheckedTasks` (tier
2) already uses `regex.TaskMultiline` and keeps the first line of
each task; the tasks tier is budget-capped and promises no full
bodies, so it is unchanged.

## Effect

- The 22 rules of the default template now render in tier 1, in
  full: about 2.4 KB, ~610 tokens by the packet's estimate, of the
  8000-token default budget.
- Tier 1 is uncapped, so the lower tiers (tasks, conventions,
  decisions, learnings, steering, skill, hub) share that much less
  budget.
- Prose outside checkbox items (for example "Never default to
  deferral." in the default template) is not part of tier 1.
  `docs/cli/init-status.md` now states the selection rule (every
  checkbox rule, wrapped lines included) instead of "All rules", and
  points to "Read These Files", which lists CONSTITUTION.md first.

## Tests

- `internal/cli/agent/core/extract/extract_test.go`:
  `TestCheckboxItems` runs a multi-line CONSTITUTION.md with checked,
  unchecked, wrapped, nested and non-rule lines (a sibling plain
  bullet of a nested rule, a rule commented out, a comment inside a
  rule), as LF and as CRLF,
  plus a file with no rules and an empty file; `TestConstitutionRules`
  covers the loaded-context path and the missing file (nil).
  `TestCheckboxItems_Continuation` pins where a wrapped rule ends:
  lazy continuation lines are kept (unindented, at a nested rule's
  dash column, left of it, starting with emphasis, a hashtag or
  `3. `), and each block start ends the rule (heading, block quote,
  `-`/`*`/`+` bullet, `1.`/`1)` item, backtick and tilde fence,
  thematic break, HTML). The lazy cases fail without the
  `regex.BlockStart` check. A comment line and a comment block at
  the dash column, and a comment at a nested rule's dash column,
  end the rule; a comment block indented deeper is skipped. The
  first three fail when the comment branch leaves the open item
  untouched.
- `internal/cli/agent/agent_test.go`: `TestAgentPacketConstitution`
  initializes a project, writes a CONSTITUTION.md with a wrapped rule,
  runs `ctx agent --format json` and asserts the packet's
  `constitution` holds every rule in full, and runs `ctx agent` in the
  default Markdown format with a fresh command instance to assert the
  `## Constitution (NEVER VIOLATE)` section lists every wrapped rule in
  full.

## Known limits

`CheckboxItems` is a line scanner, like the other readers of the
context files; it does not parse Markdown. `docs/cli/init-status.md`
states the first limit:

- Code fences are not tracked: a `- [ ]` line inside a fenced block
  is read as a rule (pinned by `TestCheckboxItems_Continuation`).
- An HTML comment counts only when a line starts with `<!--`. A
  comment opened in the middle of a rule line is not seen, and the
  rules after it are still extracted.
- Only `- [ ]`, `- []` and `- [x]` items are rules (`regex.Task`).
  `* [ ]`, `+ [ ]`, `1. [ ]` and `- [X]` render as task items on
  GitHub but are not extracted.
- A line that starts with `<` ends a rule even when it is an inline
  tag or an autolink, which CommonMark would read as a continuation.
  The rule then ends before that line, unless the line is indented
  deeper than the dash.
- The scan does not track which block the line before belongs to.
  After a comment, a fence or a heading indented deeper than the
  dash, an unindented line is still read as a lazy continuation of
  the rule; CommonMark ends the list item there (the comment case
  is pinned by `TestCheckboxItems_Continuation`).

## Non-Goals

- No change to `regex.Task`, `regex.TaskMultiline` or the tasks tier.
- No change to the tier order or the budget split.
