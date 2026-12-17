# Handover Execution Brief Schema

## Problem

`ctx handover write` (`internal/cli/handover/cmd/write/cmd.go`) currently
requires only `--summary` (framed as a past-tense session narrative) and
`--next` (the next session's first action), alongside optional
`--highlights` and `--open-questions`.

Empirical evaluation in `arXiv:2611.05306` (*You don't need long context*,
Appendix A and Appendix G.1) shows that treating session compaction as a
narrative summary of past history is suboptimal for software engineering
workflows. Narrative summaries give equal weight to early exploration and
repeated trace segments, causing the next agent instance to:

1. Repeat dead-end approaches that already failed in the previous stretch.
2. Confuse unverified hypotheses with established facts observed in files
   or command outputs.
3. Re-run expensive verification suites or assume unverified changes were
   already tested.
4. Lose the overarching completion criteria across multiple compactions.

To serve as an accuracy-preserving transition artifact of the
Short-Context Semantic State Regime across both session boundaries and
intra-task End-of-Conversation Compaction (EoCC) and Single-Action
Compaction (SAC) resets, the handover must carry a forward-looking
execution brief.

## Approach

Upgrade `ctx handover write` and `internal/write/handover` to carry the
five core execution-brief fields derived from Appendix A and Appendix G.1
of `arXiv:2611.05306`. `--summary` and `--next` are required; `--facts`,
`--verified` and `--dead-ends` are recommended:

1. **`--summary` (Required):** Objective and concise past-tense summary of
   what was accomplished in this stretch, retaining the verbatim or
   near-verbatim goal being solved.
2. **`--facts` (Recommended):** Established facts (exact file paths,
   relevant symbols, commands, observed values, and errors), explicitly
   separating verified observations from unverified assumptions.
3. **`--verified` (Recommended):** Applied changes (each created or
   modified file and what changed) together with exact verification checks
   run, their outcomes, obstacles, and workarounds.
4. **`--dead-ends` (Recommended):** Failed approaches and rejected paths
   that the next stretch must not repeat.
5. **`--next` (Required):** Remaining plan in execution order, the
   immediate next command or edit to execute first, and the concrete
   condition for completion (plus a narrow retrieval command if any needed
   output was truncated).

`--summary` and `--next` are validated at the CLI boundary with
`validate.RejectPlaceholder`, which rejects empty strings, whitespace-only
strings, and placeholder tokens (`TBD`, `n/a`, `none`, `pending`, `see chat`,
and `.ctxrc` `placeholders` extensions).

`--facts`, `--verified` and `--dead-ends` are written verbatim, so an
honest `none` passes; the section of a flag left empty is omitted from the
body. Every field is trimmed, and a code fence a field leaves open (a
pasted log never closed) gets a closing line after it, so it cannot run
into the next section heading. When any of the three is missing, the handover is still written and
the CLI prints one warning on stderr naming the missing flags:

```text
warning: handover written without --facts, --verified, --dead-ends; if a skill made this call it predates the execution brief: update the ctx plugin or rerun ctx setup <tool> --write
```

Callers written before the brief (older skills, loop prompts, scripts)
therefore keep working. The skills still ask for all five fields. When a
session legitimately has no failed approaches or no file edits (for
example, a read-only investigation), they supply a concrete descriptive
sentence (such as `"no failed approaches in this stretch"` or
`"read-only investigation; no files modified"`) rather than a bare
placeholder token.

Optional flags (`--highlights`, `--open-questions`, `--commit`, `--no-fold`)
remain unchanged for backward compatibility with existing editorial and KB
workflows.

## Behavior

### Happy Path

1. The agent (via `/ctx-handover`, `/ctx-wrap-up`, or an EoCC/SAC reset)
   gathers working-tree status, recent commits, test results, and session
   observations.
2. The agent drafts concrete values for `--summary`, `--facts`,
   `--verified`, `--dead-ends`, and `--next`, plus optional `--highlights`
   and `--open-questions`.
3. The CLI validates `--summary` and `--next` through
   `validate.RejectPlaceholder`.
4. `handover.Write` composes the YAML frontmatter (`sha`, `branch`,
   `generated-at`, `title`) and renders the Markdown sections in canonical
   order:
   - `## Summary`
   - `## Established facts` (when non-empty)
   - `## Applied changes and verification` (when non-empty)
   - `## Dead ends` (when non-empty)
   - `## Next session`
   - `## Highlights` (when non-empty)
   - `## Open questions` (when non-empty)
   - `## Folded closeouts` (when closeouts are folded)
5. The handover file is written to `.context/handovers/<TS>-<slug>.md`.
   `<TS>` is the UTC `generated-at` timestamp with millisecond precision
   (`20060102T150405.000Z`), so filename order is generation order. The
   file is created exclusively (`io.SafeWriteNewFile`, `O_EXCL`): a write
   never replaces an existing handover.
6. Unless `--no-fold` is set, every closeout still queued under
   `.context/ingest/closeouts/` is folded (one line per closeout under
   `## Folded closeouts`) and, after the handover is written, archived to
   `.context/archive/closeouts/`. The queue is the source of truth: the
   fold consumes the whole queue and does not compare timestamps.
7. When `--facts`, `--verified` or `--dead-ends` is missing, the CLI
   prints the warning above on stderr.

### Edge Cases

| Case | Expected behavior |
|------|-------------------|
| `--summary` or `--next` is omitted | Cobra rejects the invocation naming the missing required flag(s). Zero files written. |
| `--facts`, `--verified` or `--dead-ends` is omitted or whitespace-only (a caller written before the brief) | The handover is written without the missing sections, and one stderr warning names every missing flag. |
| Caller passes `"none"`, `"N/A"`, `"TBD"`, or whitespace to `--summary` or `--next` | `validate.RejectPlaceholder` rejects the flag with `errCli.FlagPlaceholder` or `errCli.FlagEmpty`. Zero residue on disk. |
| Caller passes `"none"` to `--dead-ends` or `--verified` | Written verbatim; the three recommended flags are not placeholder-checked. |
| A field leaves a code fence open (a pasted log never closed) | The writer appends the opener's backtick or tilde run after the field (indented to the list item's content column when the opener sits on a list marker), so the fence ends before the next section heading. Fences are read as CommonMark reads them (`parse.FenceAfter`), including 4-column tab-stop expansion on leading and list-marker indentation. |
| Read-only research session with no file edits or failed approaches | Caller passes concrete prose such as `--verified "read-only session; no code modified"` and `--dead-ends "no failed approaches encountered"`. |
| Existing handover files on disk written under the legacy 2-section schema | Readers (`/ctx-remember`, `ctx agent`, `handover.LatestFile`) parse legacy files without error; missing new sections are treated as absent rather than malformed. |
| `--no-fold` passed during mid-session EoCC compaction | Closeouts in `.context/ingest/closeouts/` are left untouched on disk while the execution-brief sections are written to the new handover file; the next handover without `--no-fold` folds and archives them; the fold consumes the whole queue and does not compare timestamps. |
| Queued closeout has malformed frontmatter | Skipped with a warning naming the file; it stays queued, and the first fold after it is fixed picks it up. |
| Two handovers written within the same second (loops, tests) | Millisecond names keep them distinct and in generation order. Two writes with the same title in the same millisecond collide on the name: the second fails with an error and the first is left untouched. |
| Newest handover cannot be read or parsed | `handover.LatestFile` returns an error naming the file and never falls back to an older handover. |
| Hand-dropped notes or directories in `.context/handovers/` | `handover.LatestFile` ignores every entry that is not a Markdown file whose name starts with a handover timestamp, and reads only the newest qualifying file. |
| Two handover writers fold at the same time | Both list the same queue. `closeout.Archive` skips a closeout the other writer already archived, and `closeout.List` skips one that vanished after the directory read. On Windows, Go opens files without delete sharing, so a read that races the other writer's rename can fail with a sharing violation: the reader reports the closeout as malformed (the other writer folds it), or the rename fails, the fold returns the error and the closeout stays queued for the next fold. |

### Validation Rules

- Enforced in `internal/cli/handover/cmd/write/cmd.go` via
  `MarkFlagRequired` for `cFlag.Summary` and `cFlag.Next`.
- Enforced in `internal/cli/handover/cmd/write/run.go` via
  `validate.RejectPlaceholder` on `--summary` and `--next`. After the
  write, a loop over the three recommended `(flag, value)` pairs collects
  the empty ones for the stderr warning (`write.handover.brief-missing`).
- Enforced at the library boundary in `internal/write/handover/write.go` via
  non-empty checks returning `errHandover.ErrSummaryRequired` and
  `errHandover.ErrNextRequired`; `internal/write/handover/markdown.go`
  omits the section of an empty `Facts`, `Verified` or `DeadEnds` and
  closes a code fence a field leaves open.

### Error Handling

| Error condition | User-facing message | Recovery |
|-----------------|---------------------|----------|
| Missing required flag | `Error: required flag(s) "next", "summary" not set` | Supply concrete values for `--summary` and `--next`. |
| Placeholder value supplied | `Error: flag --next rejected placeholder value "TBD"; provide concrete content` | Replace the placeholder with a specific description. |
| Recommended flag missing (stderr warning; the handover is written) | `warning: handover written without --facts; if a skill made this call it predates the execution brief: update the ctx plugin or rerun ctx setup <tool> --write` | Update the ctx plugin or rerun `ctx setup <tool> --write` so the skills pass the full brief. |
| Newest handover unreadable | `latest handover <path> is unreadable: <cause>` | Fix or remove the named file. |
| `.context/handovers/` missing | Existing `errHandover` directory refusal message | Run `ctx init --upgrade` to scaffold `.context/handovers/`. |

## Interface

### CLI

```bash
ctx handover write <title> \
  --summary "<objective and completed work>" \
  [--facts "<verified observations vs assumptions>"] \
  [--verified "<applied file changes and verification outcomes>"] \
  [--dead-ends "<failed approaches not to repeat>"] \
  --next "<immediate next command/edit, remaining subgoals, completion condition>" \
  [--highlights "<notable artifacts>"] \
  [--open-questions "<undecided items>"] \
  [--no-fold] \
  [--commit <sha>]
```

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--summary` | `string` | (required) | Objective and concise past-tense summary of the stretch. |
| `--facts` | `string` | `""` (recommended) | Established facts (paths, symbols, observed values) separated from assumptions. Section omitted when empty; warned when omitted. |
| `--verified` | `string` | `""` (recommended) | Applied file changes and exact verification checks run with outcomes. Section omitted when empty; warned when omitted. |
| `--dead-ends` | `string` | `""` (recommended) | Failed approaches and obstacles that must not be repeated. Section omitted when empty; warned when omitted. |
| `--next` | `string` | (required) | Immediate next command or edit, ordered subgoals, and completion condition. |
| `--highlights` | `string` | `""` | Optional notable artifacts produced this session. |
| `--open-questions` | `string` | `""` | Optional unresolved questions. |
| `--no-fold` | `bool` | `false` | Skip closeout consumption (used for mid-session EoCC checkpoints); queued closeouts wait for the next handover written without it. |
| `--commit` | `string` | (resolved) | Override resolved git HEAD SHA. |

### Skill

```text
/ctx-handover
/ctx-wrap-up
```

Both skills and their mirror copies under `internal/assets/codex/`,
`internal/assets/integrations/copilot-cli/`,
`internal/assets/integrations/opencode/`, and
`internal/assets/integrations/pi/` must prompt the agent to draft and
confirm all five fields following the Appendix G.1 checklist. The
`/ctx-handover` skill tells the agent what to do when an older ctx binary
rejects `--facts` (`unknown flag`): rerun without the three recommended
flags and put their content into `--summary`.

## Implementation

### Files to Create/Modify

| File | Change |
|------|--------|
| `internal/config/flag/flag.go` | Add flag name constants `Facts = "facts"`, `Verified = "verified"`, and `DeadEnds = "dead-ends"`. |
| `internal/config/embed/flag/handover.go` | Add description keys `DescKeyHandoverFacts`, `DescKeyHandoverVerified`, and `DescKeyHandoverDeadEnds`. |
| `internal/assets/commands/flags.yaml` | Add user-facing descriptions for `handover.facts`, `handover.verified`, and `handover.dead-ends`, each ending "Recommended; warned when omitted." |
| `internal/assets/commands/commands.yaml` | Update `handover` and `handover.write` long help and examples: two required and three recommended flags, and the queue fold. |
| `internal/config/handover/handover.go` | Add section header constants `SectionFacts = "## Established facts"`, `SectionVerified = "## Applied changes and verification"`, and `SectionDeadEnds = "## Dead ends"`. |
| `internal/config/embed/text/err_handover.go` | Add `DescKeyErrHandoverParseLatest`; remove `DescKeyErrHandoverLatest`. |
| `internal/config/embed/text/write_handover.go` | Add `DescKeyWriteHandoverBriefMissing`. |
| `internal/assets/commands/text/errors.yaml` | Add `err.handover.parse-latest`; remove `err.handover.latest`. |
| `internal/assets/commands/text/write.yaml` | Add the `write.handover.brief-missing` warning. |
| `internal/err/handover/handover.go` | Add `ParseLatest`; remove `Latest`. |
| `internal/config/time/time.go` | Add the millisecond layout `RFC3339CompactMilli`. |
| `internal/io/security.go` | Add `SafeWriteNewFile` (exclusive create). |
| `internal/write/handover/types.go` | Add `Facts`, `Verified`, and `DeadEnds` string fields to `handover.Entry` (optional; written verbatim; section omitted when empty). |
| `internal/write/handover/write.go` | Keep the non-empty checks for `Summary` and `Next`; fold every queued closeout; stamp `generated-at` with millisecond precision and create the file with `io.SafeWriteNewFile`. |
| `internal/write/handover/markdown.go` | Render `SectionFacts`, `SectionVerified`, and `SectionDeadEnds` between `SectionSummary` and `SectionNext`, omitting the section of an empty field; `fieldText` closes a code fence a field leaves open. |
| `internal/parse/markdown.go`, `internal/parse/fence_internal.go` & `internal/config/parser/parser.go` | Add `FenceAfter`, the CommonMark fence reader (list items and 4-column tab stops included) the writer and `ctx agent`'s handover fitting share. |
| `internal/write/handover/filename.go` | Millisecond timestamp prefix and `hasTimestampPrefix`. |
| `internal/write/handover/latest.go` | `LatestFile` reads only the newest timestamp-named Markdown file and returns `errHandover.ParseLatest` when it cannot be read or parsed; remove the time cursor `Latest`. |
| `internal/write/handover/parse.go` | Remove `listHandovers`. |
| `internal/write/closeout/read.go` | `List` skips a file that vanished after the directory read; remove the time cursor filter. |
| `internal/write/closeout/archive.go` | `Archive` skips a closeout another writer already archived. |
| `internal/cli/handover/cmd/write/cmd.go` | Bind `--facts`, `--verified`, and `--dead-ends`; mark only `--summary` and `--next` required. |
| `internal/cli/handover/cmd/write/run.go` | Accept the three new parameters, validate `--summary` and `--next` with `validate.RejectPlaceholder`, and warn on stderr naming every missing recommended flag. |
| `internal/cli/handover/cmd/write/doc.go` | Document the two required and three recommended execution-brief flags. |
| `internal/cli/handover/cmd/write/cmd_test.go` | Required-flag, warning, and placeholder tests. |
| `internal/write/handover/handover_test.go` | Update existing tests and add section-ordering, empty-section, queue-fold, same-second, never-overwrite, and `LatestFile` tests. |
| `internal/write/closeout/closeout_test.go` | Concurrent-fold tests for `Archive` and `List`. |
| `internal/assets/claude/skills/ctx-handover/SKILL.md` | Update input contract, process steps, and examples to ask for `--facts`, `--verified`, and `--dead-ends` (recommended), describe the queue fold, and handle an older binary (and sync to `internal/assets/codex/skills/`, `internal/assets/integrations/copilot-cli/skills/`, `internal/assets/integrations/opencode/skills/`, and `internal/assets/integrations/pi/skills/`). |
| `internal/assets/claude/skills/ctx-wrap-up/SKILL.md` | Update Phase 5 handover delegation instructions to draft all five brief fields (and sync mirrored skill trees). |
| `internal/assets/claude/skills/ctx-remember/SKILL.md` | Step 1 runs `ctx agent --include-handover`; step 4 reads in full the handover file named by the packet's source line (all five brief sections; a section the writer left empty is absent), uses the real `## Next session` heading, and when the packet has no handover names the reason `ctx agent` gave (written on another branch, unreadable) instead of picking a file from `.context/handovers/`; a ctx binary older than `--include-handover` falls back to plain `ctx agent` and the newest handover whose `branch:` matches the current branch; step 5 reads every still-queued closeout (and sync mirrored skill trees). |
| `internal/assets/skills_test.go` | `TestRememberSkillGatesHandoverByBranch` requires the branch-gated `ctx agent --include-handover` path in `/ctx-remember` across all six embedded skill trees. |
| `docs/cli/handover.md` | Document the two required and three recommended flags, the warning, the queue fold, and the forward-looking execution brief structure. |

### Key Functions

```go
func Run(
	cobraCmd *cobra.Command,
	title, summary, facts, verified, deadEnds, next string,
	highlights, openQuestions, commit string,
	noFold bool,
) error
```

### Helpers to Reuse

- `validate.RejectPlaceholder` (`internal/validate/rejectplaceholder.go`)
- `flagbind.StringFlag` (`internal/flagbind`)
- `handover.Write` (`internal/write/handover/write.go`)

## Configuration

No new `.ctxrc` keys. Existing `.ctxrc` `placeholders:` extensions apply
to `--summary` and `--next` via `validate.RejectPlaceholder`.

## Testing

- **Unit (`internal/write/handover/handover_test.go`):** Verify
  `renderBody` emits `## Summary`, `## Established facts`,
  `## Applied changes and verification`, `## Dead ends`, and
  `## Next session` in exact order, followed by optional sections, and
  omits the section of an empty recommended field. Verify a code fence
  left open in `--verified` is closed before `## Dead ends` and a closed
  fence in a list item is left as it is. Verify a closeout
  queued before a `--no-fold` checkpoint is folded by the next folding
  handover; two handovers written within one second sort in generation
  order; a same-millisecond, same-title write fails instead of
  overwriting; and `LatestFile` picks the newest file by name, ignores
  non-handover entries, and reports a broken newest file instead of
  returning an older one.
- **CLI validation (`internal/cli/handover/cmd/write`):** Verify omitting
  `--summary` or `--next` errors; omitting any of `--facts`, `--verified`
  or `--dead-ends` writes the handover and warns naming exactly the
  missing flags; passing `"TBD"` to `--summary` errors with the flag name;
  and `"TBD"` to `--facts` is written verbatim.
- **Unit (`internal/write/closeout/closeout_test.go`):** Verify `Archive`
  skips a closeout already in the archive and `List` skips a file that
  vanished after the directory read.
- **Skill content (`internal/assets/skills_test.go`):** Verify
  `/ctx-remember` loads the handover with `ctx agent --include-handover`,
  does not pick the newest file from a listing of `.context/handovers/`,
  and falls back to plain `ctx agent` plus a `branch:` check against
  `git branch --show-current` when the binary rejects the flag.
- **Skill sync compliance:** Verify `make check-codex-skills`,
  `make check-copilot-skills`, `make check-opencode-skills`, and
  `make check-pi-skills` pass after updating skill files.

## Non-Goals

- Rejecting or migrating historical handover files in `.context/handovers/`
  that were written with only `## Summary` and `## Next session`.
- Replacing `.context/TASKS.md` or `.context/DECISIONS.md` with handover
  files; canonical files remain the long-term project memory while
  handovers carry the immediate execution state between stretches.
- Pruning `.context/handovers/`: `LatestFile` reads one file however many
  handovers accumulate.
