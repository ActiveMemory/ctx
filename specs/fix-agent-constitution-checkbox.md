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
- a blank line or a line indented no deeper than the dash ends the
  open item (a sibling plain bullet of a nested rule is not glued to
  it; an unindented lazy continuation line is not kept);
- lines inside an HTML comment block (`<!-- ... -->`) are skipped,
  the way Claude Code strips block comments from CLAUDE.md, so a
  rule commented out does not reach the packet.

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
- `internal/cli/agent/agent_test.go`: `TestAgentPacketConstitution`
  initializes a project, writes a CONSTITUTION.md with a wrapped rule,
  runs `ctx agent --format json` and asserts the packet's
  `constitution` holds every rule in full.

## Non-Goals

- No change to `regex.Task`, `regex.TaskMultiline` or the tasks tier.
- No change to the tier order or the budget split.
