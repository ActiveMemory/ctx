# Loop Semantic State Regimes (EoCC and SAC)

## Problem

`ctx loop` (`internal/cli/loop/core/script/script.go`) generates a bash
script (`loop.sh`) that runs an AI CLI tool in a `while true` loop until a
completion signal (`SYSTEM_CONVERGED`, `DONE`, etc.) appears in the output.
Because each loop iteration invokes a fresh process (for example,
`claude --print "$(cat PROMPT.md)"`), `ctx loop` already resets the active
context window between iterations.

However, compared to the End-of-Conversation Compaction (EoCC) and
Single-Action Compaction (SAC) harnesses in `arXiv:2611.05306` (*You don't
need long context*, Sections 2.4.1, 3, and 5), `ctx loop` has three
structural gaps:

1. **No semantic state carry-over ($S_t \to S_{t+1}$):** Each iteration
   receives only the static `PROMPT.md` contents. It does not automatically
   inject the assembled `ctx agent` packet or the latest forward-looking
   handover written by the preceding iteration.
2. **No compaction contract at iteration end:** The loop prompt does not
   instruct the agent to write an updated execution brief
   (`ctx handover write --no-fold`) before exiting the iteration, forcing
   the next iteration to re-discover state from raw files and `git log`.
3. **No turn/action cap per iteration:** In `arXiv:2611.05306`, EoCC bounds
   each stretch by a context/turn limit, and SAC restricts each conversation
   to a single environment action followed by a semantic state update,
   reducing median peak context from ~30K tokens (200K max) to 7-9K tokens
   while maintaining SWE-bench and Terminal-Bench accuracy.

## Approach

Extend `ctx loop` with explicit execution regimes (`--regime` / `-r`) and
per-iteration turn bounds (`--max-turns`):

1. **`--regime <mode>` (`-r`):**
   - `standard` (default): Preserves current `ctx loop` output byte-for-byte
     for backward compatibility with existing golden tests and scripts.
   - `eocc`: Configures the loop for End-of-Conversation Compaction. Each
     iteration receives a composite prompt combining `PROMPT.md`,
     `ctx agent --budget 4000 --include-handover` (the packet with the
     newest handover, headed by its source line),
     and the EoCC handover requirement: before finishing the iteration (or
     when reaching the turn cap), the agent must persist its updated
     forward-looking execution brief via `ctx handover write --no-fold`.
   - `sac`: Configures the loop for Single-Action Compaction.
     Each iteration instructs the agent to: (1) read the injected semantic
     state, (2) execute at most one environment action (tool call / edit /
     test command), (3) observe the outcome, and (4) immediately persist
     the updated semantic state via `ctx handover write --no-fold` and exit
     the iteration (emitting the completion signal only when the task's
     completion criteria are fully verified).
2. **`--max-turns <n>`:**
   - Optional integer flag specifying the maximum turns per loop iteration.
   - Only `claude` has a CLI turn cap; a positive value with `aider` or
     `generic` is rejected rather than silently dropped.
   - When `--regime sac` is selected and `--max-turns` is omitted, defaults
     to `4` on `claude` (one read, one action, the state-update write, and
     the final text-only reply, which Claude Code counts as a turn:
     `claude --print --max-turns 4`), in addition to the prompt-level
     single-action rule. The command applies this default only when the
     flag is absent, so an explicit `--max-turns 0` means no cap in every
     regime: the script passes no `--max-turns` to `claude`.
   - An iteration that reaches the cap exits non-zero. In `eocc` and `sac`,
     the script prints a warning with the exit status whenever the AI tool
     exits non-zero (the iteration may not have saved its handover) and the
     loop continues.
3. **Completion signal:** In `eocc` and `sac`, the contract asks the agent
   to end its response with the signal alone on its own line, and the
   script ends the loop only on such a line, matching the signal as
   literal text, so a sentence that mentions the signal does not stop the
   loop. The line may wrap the signal only in the Markdown markers `*`,
   `_` and `` ` `` right against it (`**SIGNAL**`, `` `SIGNAL` ``) and in
   whitespace around them; a list item (`- SIGNAL`, `* SIGNAL`), a
   checkbox (`- [ ] SIGNAL`) or an HTML comment (`<!-- SIGNAL -->`) does
   not end the loop. The check names these markers in a bracket list
   between `[[:space:]]*` runs instead of using `[:punct:]`, so it means
   the same under GNU grep, BSD grep and ugrep.
   `standard` keeps its substring match.
4. **Contract wording:** the contract names the headings the packet
   really has: its `## Latest Handover` section and that section's
   `### Next session` step (the handover's headings nest one level
   under the packet's section).

## Behavior

### Happy Path

1. The user runs:
   ```bash
   ctx loop --prompt PROMPT.md --tool claude --regime sac --max-iterations 25
   ```
2. `ctx loop` validates the regime and generates `loop.sh`.
3. On each iteration of `loop.sh`:
   - The script captures `STATE_PACKET=$(ctx agent --budget 4000 --include-handover || true)`.
   - The script constructs the iteration input from `PROMPT.md`,
     `$STATE_PACKET`, and the regime's state-update instructions.
   - The script invokes `claude --print --max-turns 4 "$ITER_PROMPT"`.
   - The agent performs one action, updates the handover via
     `ctx handover write --no-fold`, and exits.
   - If a line of the output holds `SYSTEM_CONVERGED` by itself
     (wrapped at most in the Markdown markers `*`, `_` and `` ` `` right
     against it and in whitespace around them), the loop
     notifies via `ctx hook notify --event loop` and exits 0; otherwise,
     the next iteration starts with a fresh context containing the newly
     written handover state.

### Edge Cases

| Case | Expected behavior |
|------|-------------------|
| `--regime` is omitted or set to `"standard"` | Generated script is byte-identical to existing `ctx loop` output (all existing golden tests pass unchanged). |
| Unknown `--regime` value (e.g., `--regime foo`) | Command fails with a validation error listing valid regimes (`standard`, `eocc`, `sac`). Zero files written. |
| `--tool aider` or `--tool generic` used with `--max-turns` > 0 (any regime) | `aider` and `generic` have no turn-cap CLI flag, so the command fails with a validation error instead of dropping the cap. Zero files written. Without `--max-turns`, `sac` enforces the single-action constraint through the injected regime instructions in the prompt envelope only. |
| The turn cap is reached before `ctx handover write` (`eocc` or `sac`) | `claude` exits non-zero; the script prints the warning with the exit status and continues, and the next packet still shows the previous handover. |
| The agent mentions the completion signal inside a sentence (`eocc` or `sac`) | The loop continues; only a line holding the signal by itself ends it. `standard` keeps its substring match. |
| The signal line carries other characters, such as `- [ ] SIGNAL`, `- SIGNAL`, `* SIGNAL` or `<!-- SIGNAL -->` (`eocc` or `sac`) | The loop continues: only the Markdown markers `*`, `_` and `` ` `` right against the signal and whitespace around them may wrap it (`**SIGNAL**`, `` `SIGNAL` `` and a CRLF line end still end it; a marker followed by a space, as in the list item `* SIGNAL`, does not). |
| `--max-turns 0` passed explicitly (any regime, any tool) | No cap: the script passes no `--max-turns` to `claude`, also under `sac`; `aider` and `generic` are accepted, as they have no cap anyway. |
| `ctx agent` returns non-zero inside the loop script (e.g., temporary lock) | The script's `|| true` fallback keeps the loop running with `PROMPT.md` and the regime instructions. |
| The newest handover is unreadable or was written on another branch | `ctx agent` leaves it out of the packet and its warning reaches the loop's stderr (the script does not discard it); no older handover is injected. |
| Negative `--max-turns` passed | Rejected at CLI validation with an error before generating the script. Zero files written. |

### Validation Rules

- `--regime` must be one of `cfgLoop.RegimeStandard` (`"standard"`),
  `cfgLoop.RegimeEoCC` (`"eocc"`), or `cfgLoop.RegimeSAC` (`"sac"`).
- `--max-turns` must be `>= 0`.
- `--max-turns` > 0 requires `--tool claude` (`cfgLoop.DefaultTool`).

### Error Handling

| Error condition | User-facing message | Recovery |
|-----------------|---------------------|----------|
| Invalid `--regime` value | `Error: invalid loop regime "foo": must be one of standard, eocc, sac` | Pass `--regime standard`, `--regime eocc`, or `--regime sac`. |
| Negative `--max-turns` | `Error: --max-turns must be non-negative` | Pass `0` (no cap) or a positive integer, or omit the flag. |
| `--max-turns` > 0 with `--tool aider` or `generic` | `Error: --max-turns can only be used with --tool claude (got "aider")` | Drop `--max-turns`, or use `--tool claude`. |

## Interface

### CLI

```bash
ctx loop [--prompt PROMPT.md] [--tool claude|aider|generic] \
  [--regime standard|eocc|sac] [--max-turns <n>] \
  [--max-iterations <n>] [--completion <signal>] [--output loop.sh]
```

| Flag | Short | Type | Default | Description |
|------|-------|------|---------|-------------|
| `--regime` | `-r` | `string` | `"standard"` | Context regime: `standard`, `eocc`, or `sac`. |
| `--max-turns` | | `int` | none (`4` for `sac` on `claude`) | Maximum agent turns per loop iteration, `claude` only (`0` for no cap). |

### Skill

```text
/ctx-loop
```

Update `internal/assets/claude/skills/ctx-loop/SKILL.md` (and synced tool
skill copies) to document `--regime eocc`, `--regime sac`, and
`--max-turns`, explaining when to choose `eocc` (multi-step stretches with
compaction between stretches) versus `sac` (strict single-action steps,
each starting from the packet and the newest handover).

## Implementation

### Files to Create/Modify

| File | Change |
|------|--------|
| `internal/config/loop/loop.go` | Add constants `RegimeStandard = "standard"`, `RegimeEoCC = "eocc"`, `RegimeSAC = "sac"`, and `DefaultSACMaxTurns = 4`. |
| `internal/config/flag/flag.go` | Add `Regime = "regime"`, `ShortRegime = "r"`, and `MaxTurns = "max-turns"`. |
| `internal/config/embed/flag/loop.go` | Add description keys `DescKeyLoopRegime` and `DescKeyLoopMaxTurns`. |
| `internal/assets/commands/flags.yaml` | Add flag descriptions for `loop.regime` and `loop.max-turns`. |
| `internal/config/embed/text/err_config.go` | Add `DescKeyErrConfigInvalidRegime`, `DescKeyErrConfigNegativeMaxTurns`, and `DescKeyErrConfigMaxTurnsUnsupported`. |
| `internal/assets/commands/text/errors.yaml` | Add error templates for invalid loop regime, negative `--max-turns`, and `--max-turns` with a tool other than `claude`. |
| `internal/err/config/config.go` | Add error constructors `InvalidRegime`, `NegativeMaxTurns`, and `MaxTurnsUnsupported`. |
| `internal/config/embed/text/label_loop.go` | Add `DescKeyLabelLoopBriefWarning`. |
| `internal/assets/commands/text/headings.yaml` | Add `label.loop-brief-warning`, the warning printed when the AI tool exits non-zero in an `eocc`/`sac` iteration. |
| `internal/assets/tpl/types.go` | Extend `tpl.LoopData` with `Regime`, `IsEoCC`, `IsSAC`, and `BriefWarning` (the turn cap is baked into `AICommand`). |
| `internal/assets/tpl/tpl_loop.go` | Add the `$ITER_PROMPT` command templates; aider's runs as one brace group that captures its stderr and exits with its status. |
| `internal/cli/loop/core/script/types.go` | Define `Opts` struct for loop script generation. |
| `internal/cli/loop/cmd/root/cmd.go` | Bind `--regime` (`-r`) and `--max-turns` flags, apply the `sac` default of 4 on `claude` when `--max-turns` is absent, and pass them to `Run`. |
| `internal/cli/loop/cmd/root/run.go` | Validate `regime` and `maxTurns` (non-negative; > 0 only with `claude`) and forward `script.Opts` to `script.Generate`. |
| `internal/cli/loop/core/script/script.go` | Update `Generate(opts Opts)` to populate `tpl.LoopData` with regime state-packet assembly and `--max-turns` CLI wiring (a positive `opts.MaxTurns` becomes `--max-turns`; 0 leaves it out). |
| `internal/assets/tpl/templates/loop-script.sh.tmpl` | Conditionally render the `ctx agent --budget 4000 --include-handover` state-packet injection and EoCC/SAC execution-brief instructions when `Regime` is `eocc` or `sac`, keeping `standard` output byte-identical; in `eocc`/`sac`, match the completion signal only as a line of its own, and warn with the exit status when the AI tool exits non-zero. |
| `internal/cli/loop/core/script/script_test.go` | Keep existing golden tests for `standard` and add unit tests for `eocc` and `sac` regimes. |
| `internal/assets/claude/skills/ctx-loop/SKILL.md` | Document `--regime` and `--max-turns` (and sync to `internal/assets/codex/skills/`, `internal/assets/integrations/copilot-cli/skills/`, `internal/assets/integrations/opencode/skills/`, and `internal/assets/integrations/pi/skills/`). |
| `docs/cli/loop.md` | Document EoCC and SAC loop modes with examples. |

### Key Functions

```go
// Opts holds the configuration for generating a Ralph loop script.
type Opts struct {
	PromptFile    string
	Tool          string
	Regime        string
	MaxTurns      int
	MaxIterations int
	CompletionMsg string
}

func Generate(opts Opts) (string, error)
```

### Helpers to Reuse

- `tpl.Render` (`internal/assets/tpl/render.go`)
- `desc.Text` (`internal/assets/read/desc`)

## Configuration

No new `.ctxrc` keys required; loop parameters are explicit CLI flags baked
into the generated `loop.sh` script.

## Testing

- **Script tests (`internal/cli/loop/core/script/script_test.go`):**
  - Existing `claude-max.golden`, `claude-nomax.golden`,
    `aider-nomax.golden`, and `generic-max.golden` remain unchanged under
    `--regime standard`.
  - `TestGenerate_EoCCAndSACRegimes` checks the `eocc` and `sac` scripts
    for `ctx agent` packet capture, `ctx handover write --no-fold`
    instructions, `--max-turns` emission (none for `MaxTurns` 0, the
    value for a positive one), the exit-status warning, and aider's brace
    group.
  - `TestGenerate_PromptNamesPacketHeadings` checks that the `eocc` and
    `sac` contracts name the packet's `## Latest Handover` heading and the
    nested `### Next session` heading, taken from the constants the packet
    renders.
  - `TestDefaultSACMaxTurnsFitsContract` keeps the `sac` default at 3 or
    more turns (the action, the handover write, and the final reply).
  - `TestGenerate_StatefulRegimesEndOnSignalLine` checks that `eocc` and
    `sac` match the completion signal only on a line of its own and that
    their contract asks for that line.
  - `TestGenerate_SignalLineMatchesLiterally` runs the generated check
    under bash for the signals `[DONE]` and `SYSTEM_CONVERGED`: the signal
    alone, wrapped in `**`, `__`, `*`, backticks or whitespace, with a CRLF
    line end, or on its own line among others ends the loop; `D`, a
    sentence, `- [ ] SIGNAL`, `- SIGNAL`, `* SIGNAL`, `_ SIGNAL`,
    `* **SIGNAL**`, `# SIGNAL`, `> SIGNAL`, `SIGNAL.`, `~~SIGNAL~~`,
    `(SIGNAL)` and `<!-- SIGNAL -->` do not. It runs under the `grep` on
    PATH and, when installed, under `ugrep -G`.
- **Validation tests:** Verify invalid `--regime`, negative
  `--max-turns`, and `--max-turns` > 0 with `aider` or `generic`
  return expected errors (and write no script), while `--max-turns 0`
  with those tools still succeeds. `TestLoopCommand` also checks that
  `sac` without `--max-turns` runs `claude --print --max-turns 4` and
  that an explicit `--max-turns 0` leaves the cap out under `sac` and
  `eocc`.

## Non-Goals

- Turning `ctx loop` into an in-process Go subprocess supervisor; `ctx loop`
  remains a transparent, inspectable shell script generator.
- Forcing SAC single-action resets during interactive human chat sessions.
