# EoCC Short-Context Regime and Handover Packet Injection

## Problem

`arXiv:2611.05306` (*You don't need long context*) demonstrates two
load-bearing facts about agentic software engineering workloads:

1. **Long contexts degrade decode efficiency without improving accuracy.**
   Serving frontier and open-weight coding models at 256K tokens costs
   3.6x to 7x more per generated token and doubles inter-token latency
   compared to 16K-48K contexts. With End-of-Conversation Compaction
   (EoCC) triggered at 18K-36K tokens (inside a 24K-48K total limit),
   Claude Opus 4.5 and GPT 5.6 Sol match or beat full-history accuracy on
   SWE-bench Verified (+4.8 and +4.4 percentage points) and Terminal-Bench
   (+5.6 percentage points).
2. **Fresh contexts require immediate semantic state injection.** In EoCC,
   when a conversation crosses the compaction threshold, the agent writes
   a structured execution brief and starts a fresh conversation seeded
   with the system prompt, task, and that brief.

In `ctx` today, three gaps prevent an end-to-end EoCC workflow:

1. `check-context-size` (`internal/cli/system/cmd/checkcontextsize/run.go`)
   only triggers percentage-based nudges at 60% and 90% of the model's
   context window (`EffectiveContextWindow`). On a 200K model, 60% is
   120K tokens; on a 1M model, 60% is 600K tokens. Both are far past the
   18K-36K EoCC sweet spot.
2. `ctx agent` (`internal/cli/agent/core/budget/assemble.go`) compiles
   `CONSTITUTION.md`, `TASKS.md`, `CONVENTIONS.md`, `DECISIONS.md`, and
   `LEARNINGS.md`, but never includes the latest handover from
   `.context/handovers/`. When a user starts a fresh session (or when a
   tool compacts context), the auto-injected `ctx agent` packet lacks the
   immediate execution state (`Summary`, `Established facts`,
   `Applied changes and verification`, `Dead ends`, `Next session`).
3. The OpenCode 1 plugin's `experimental.session.compacting` handler
   (`internal/assets/integrations/opencode/plugin/index.ts`) adds only
   the `ctx system bootstrap` output (context directory, file list,
   rules, next steps) to the compaction context, not the `ctx agent`
   packet.

## Approach

1. **Configurable EoCC Token Threshold in `.ctxrc`:**
   Add `eocc_threshold_tokens` (`int`, default `0` = disabled) to
   `rc.CtxRC`. When set (for example, `24000` or `36000`),
   `check-context-size` evaluates whether the current session token count
   has reached `rc.EoCCThresholdTokens()`.
2. **EoCC Compaction Nudge in `check-context-size`:**
   When `tokens >= eoccThreshold` (and the session is not in wrap-up
   suppression), `check-context-size` emits a high-priority EoCC
   compaction nudge (`hook.VariantEoCC`) that asks for a handoff, not a
   stop: before any other work the agent persists the forward-looking
   execution brief via `ctx handover write --no-fold` (with the pending
   request in `--next`), and the task continues in a fresh session
   (`/clear` or a new session) where `/ctx-remember` reads the brief and
   resumes the task. Nothing is dropped and the task is not reported as
   done, so the notice stays consistent with the CONSTITUTION's
   "No Excuse Generation" rule; `AGENT_PLAYBOOK.md` documents it next to
   the 60%/90% nudges. The nudge fires once per climb over the
   threshold: a nonzero reading back under it (for example after
   `/compact`, which keeps the session ID) re-arms it. The threshold has
   no floor; a session whose first request already reaches it is
   skipped and logged, since a reset cannot get below that. Token usage
   comes from the Claude Code session transcript, the same source as the
   60%/90% and `billing_token_warn` triggers.
3. **Opt-In Latest Handover in `ctx agent`:**
   `ctx agent --include-handover`, or `.ctxrc` `agent_include_handover:
   true` when the flag is not given, adds the newest handover from
   `.context/handovers/` to the packet right after the constitution.
   Without either, the packet carries no handover. `Load` in
   `internal/cli/agent/core/handover` reads only the newest
   timestamp-named file (by file name) and heads its body with a source
   line: the file, when it was generated, its branch and commit, and the
   current HEAD when HEAD has moved past that commit. It skips, with a
   stderr warning, a handover written on another branch (compared only
   when both branches are known and neither is detached) and a newest
   file that cannot be read; an older handover never takes its place.
   When HEAD cannot be resolved it warns and keeps the handover.
   `AssemblePacket` gives the handover up to 15% of the total token
   budget (clamped to the remaining budget) and fits it section by
   section, so `Dead ends` and `Next session` keep a share when the
   budget is tight. The Markdown packet renders it under a
   `## Latest Handover` section with its headings nested one level
   below; the JSON packet carries it in a `"handover"` field. The
   `ctx loop` script for the `eocc` and `sac` regimes passes
   `--include-handover`; other hooks and plugins honour the `.ctxrc`
   key.
4. **OpenCode 1 Compaction:**
   Update `internal/assets/integrations/opencode/plugin/index.ts` so
   `experimental.session.compacting` runs `ctx agent --budget 4000`
   after `ctx system bootstrap`, both through `callCtx`, and appends
   each successful, non-empty output to `output.context`. The packet
   carries the newest handover when `.ctxrc` sets
   `agent_include_handover: true`.

   OpenCode 2 is unchanged. `plugin-v2` registers no compaction hook
   ([2026-11-30-221058]): its `ctx` session instruction entry survives
   compaction, and its rules and next steps, like `AGENTS.md`, tell the
   agent to run `ctx agent`, which includes the newest handover when
   `.ctxrc` sets `agent_include_handover: true`; `/ctx-remember` reads
   it in full. A compaction hook could push the packet there, but only
   by reversing that decision; see Non-Goals.

## Behavior

### Happy Path

1. A project sets `eocc_threshold_tokens: 30000` in `.ctxrc`.
2. During an interactive or autonomous session, `check-context-size` runs
   on every prompt (`UserPromptSubmit`) and reads live token usage from
   the Claude Code session transcript (`coreSession.ReadTokenInfo`).
3. Once `tokens >= 30000`, `check-context-size` emits the EoCC compaction
   nudge box and logs an `eocc` event.
4. The agent writes the execution brief with
   `ctx handover write "<title>" --no-fold ...` (the pending request in
   `--next`); the task then continues in a fresh session (the user resets
   the session and runs `/ctx-remember`, or the loop starts its next
   iteration, whose packet carries the brief).
5. On the next session start, `/ctx-remember` runs
   `ctx agent --include-handover` and reads in full the handover file the
   packet's source line names, so it skips what the packet skips. The
   `ctx agent` packet carries the handover, headed by its source line,
   only with `--include-handover` (the eocc/sac loop and `/ctx-remember`
   pass it) or `.ctxrc agent_include_handover: true`.

### Edge Cases

| Case | Expected behavior |
|------|-------------------|
| `eocc_threshold_tokens` is unset, `0`, or negative in `.ctxrc` | EoCC threshold trigger is disabled; `check-context-size` uses only the existing 60%/90% window triggers and `billing_token_warn`. |
| `eocc_threshold_tokens` is at or below the session's starting size (e.g., `500`, or `18000` with a 20K first request) | No fixed floor: any positive value is used as given. The first request already carries the system prompt, tool schemas, `CLAUDE.md` and the first prompt, so a fresh session cannot start below it. `EmitEoCCWarning` reads that size with `session.StartTokens` (the first assistant usage in the session transcript) and, when it is at or above the threshold, logs `eocc-skipped` to `.context/logs/check-context-size.log` and sets the EoCC guard instead of asking for a reset that would repeat in every new session. An unknown start (no usage yet, or a read error) keeps the nudge. The start excludes what the first turn adds next (the context load gate and the bootstrap, playbook and `ctx agent` reads), so set the threshold well above it. |
| Usage drops back under the threshold after the nudge fired (for example after `/compact`, which keeps the session ID) | The first nonzero reading under the threshold removes the EoCC guard, so the nudge fires again on the next climb over it. |
| No token reading (no session transcript found, so `tokens` is `0`) | No nudge and no re-arm: the EoCC guard is left as it is. |
| A tool other than Claude Code | No EoCC nudge: token usage comes only from the Claude Code session transcript, a limitation the 60%/90% and `billing_token_warn` triggers share. OpenCode and Pi do not run `check-context-size`, Copilot CLI runs it only at session end, and Codex runs it on every prompt but finds no Claude Code transcript and reads `0`. |
| `ctx agent` runs without `--include-handover` and `agent_include_handover` is unset or `false` | No handover is read; the packet has no `## Latest Handover` section and no `"handover"` value. |
| `.context/handovers/` is absent or empty when `ctx agent --include-handover` runs | The handover is skipped cleanly with zero tokens consumed and no warning; the rest of the packet assembles as before. |
| The newest handover was written on another branch | Skipped with a stderr warning naming the file and both branches; no older handover is shown. A `detached` branch on either side, or an unknown branch, skips the comparison. `/ctx-remember` gets the handover from this packet, so it reads none either and names the warning in its readback; the eocc/sac loop's `--no-fold` checkpoints on one branch therefore never reach a session on another. |
| git HEAD cannot be resolved (no repository, git missing) | Warning on stderr; the handover is kept and its source line shows the branch and commit it was written on. |
| HEAD has moved past the handover's commit | Kept; the source line adds `; HEAD is now <sha>`. An abbreviated SHA on either side matches its full form. |
| Latest handover exceeds 15% of the `ctx agent` token budget | The handover is fitted section by section into `min(int(float64(budget)*0.15), remaining)`: the source line and the execution-brief sections share it (max-min fair share; each kept section gets its whole size or at least 32 tokens), dropping `Applied changes and verification`, then `Established facts`, then `Summary` when even that does not fit, so `Next session` and `Dead ends` go last. A cut section keeps its heading and ends with an ellipsis, then closes any code fence the cut leaves open; an ellipsis that follows a fence line goes on a line of its own, indented as the open fence is, so after the opener of a list item's fence it stays inside the item. Fences are read by CommonMark's rules (`parse.FenceAfter`: an opener indented at most three spaces, after an optional list item marker; a backtick opener's info string holds no backtick, so a line such as `` ```make test``` passed `` opens none; the closer uses the same character, is at least as long and has nothing after it but spaces or tabs; in a list item it is indented to the item's content column, and a less indented line ends the item and its fence). A `## ` line inside a code fence starts no section. `ctx handover write` closes a fence a field leaves open, so no fence in a handover it wrote crosses a section heading. In an older or hand-edited file, a fence that no later line closes ends before the first exact heading `ctx handover write` emits inside it, and one still open at the end of the body is closed there, before the body is measured, whether the handover fits whole or is cut. A later line that opens a fence with an info string, such as `` ```sh ``, pairs with the next closer, which then does not count as closing the earlier fence; a later block opened by a bare fence line does close it, and the sections in between stay inside it. A fence that is closed later, such as a quoted brief or pull request body, stays code, ctx's headings in it included. CRLF line endings are read as LF. Other sections get what is left. |
| Latest handover does not fit in the remaining token budget (after Tier 1 or when `FitHandover` returns empty) | The handover is left out and `OutputAgentMarkdown` / `OutputAgentJSON` emit a stderr warning (`cfgWarn.HandoverBudgetSqueezed`) naming the token budget. |
| User ran `/ctx-wrap-up` recently (`check.WrappedUpRecently()`) | EoCC nudge is suppressed alongside checkpoint and window nudges so wrap-up ceremony commands are not interrupted. A suppressed turn does not set the EoCC guard, so the nudge fires on the first prompt after the marker expires if usage is still over the threshold; a nonzero reading under the threshold during wrap-up still re-arms it. |
| Both `eocc_threshold_tokens` and the 60% checkpoint trigger are crossed on the same turn | The EoCC nudge replaces the 60% checkpoint nudge on that turn and consumes the checkpoint guard, so the two compaction boxes never stack. When the EoCC nudge fires on a turn where the checkpoint is not due (below 60%), the checkpoint guard is left alone and the checkpoint still fires once usage reaches 60%. |

### Validation Rules

- `.ctxrc` schema (`internal/assets/schema/ctxrc.schema.json`) and
  `internal/rc/validate.go` accept `eocc_threshold_tokens` as a
  non-negative integer.
- `rc.EoCCThresholdTokens()` returns `0` when unset or `<= 0`, and the
  configured value otherwise.

### Error Handling

| Error condition | User-facing message | Recovery |
|-----------------|---------------------|----------|
| Newest handover file, or `.context/handovers/` itself, unreadable during `ctx agent --include-handover` | `ctx: handover left out of the packet: ...` on stderr, naming the file from the project root (`latest handover .context/handovers/<file> is unreadable: ...`); the handover is left out (never replaced by an older one) and `ctx agent` still succeeds. | Fix or remove the named file in `.context/handovers/`. |
| Hook relay failure in `EmitEoCCWarning` | Honours log-first principle: returns error without printing the nudge box or touching the guard file, retrying on the next prompt. | Inspect `.context/logs/check-context-size.log`. |
| Session transcript unreadable when `EmitEoCCWarning` reads the starting size | Stderr warning `read session start tokens: ...`; the start is treated as unknown and the nudge fires as configured. | None needed; the threshold check itself is unaffected. |
| EoCC guard cannot be removed on re-arm (`RearmEoCC`) | Stderr warning `remove <path>: ...`; the nudge stays silent until the guard can be removed. | Remove the named file. |

## Interface

### CLI

```bash
ctx agent [--budget 8000] [--format md|json] [--include-handover]
```

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--include-handover` | `bool` | `.ctxrc` `agent_include_handover` (`false`) | Include the newest handover, headed by its source line, in the context packet. |

## Implementation

### Files to Create/Modify

| File | Change |
|------|--------|
| `internal/config/runtime/runtime.go` | Add `DefaultEoCCThresholdTokens = 0`. |
| `internal/rc/types.go` | Add `EoCCThresholdTokens int` (`yaml:"eocc_threshold_tokens"`) to `CtxRC`. |
| `internal/rc/default.go` | Alias `DefaultEoCCThresholdTokens` from `internal/config/runtime`. |
| `internal/rc/rc.go` | Add `EoCCThresholdTokens() int` accessor (no floor). |
| `internal/assets/schema/ctxrc.schema.json` | Add `eocc_threshold_tokens` property definition. |
| `internal/rc/schema_test.go` & `internal/rc/rc_test.go` | Add schema parity and default/override tests for `eocc_threshold_tokens`. |
| `internal/config/hook/variant.go` | Add `VariantEoCC = "eocc"`. |
| `internal/config/event/size.go` | Add `EoCC = "eocc"` event constant. |
| `internal/config/stats/context.go` | Add `ContextSizeEoCCNudgedPrefix` constant. |
| `internal/config/embed/text/check_context.go` | Add the `DescKeyCheckContextSize*EoCC*` constants, including the skipped-EoCC log key. |
| `internal/assets/commands/text/hooks.yaml` | Add EoCC fallback, log (fired, silenced, skipped), relay, and box title text entries. |
| `internal/assets/hooks/messages/check-context-size/eocc.txt` | Add embedded EoCC hook message template. |
| `internal/assets/hooks/messages/registry.yaml` | Register `eocc` template variant under `check-context-size`. |
| `internal/cli/system/core/session/session_token.go` & `usage.go` | Add `StartTokens(sessionID)`, the first assistant usage in the session transcript, sharing the usage-line parser with `ParseLastUsageAndModel`. |
| `internal/cli/system/core/nudge/context_size.go` | Add the `EmitEoCCWarning` builder and relay helper, skipped and logged when the session started at or above the threshold, and `RearmEoCC`, which removes the EoCC guard. |
| `internal/cli/system/cmd/checkcontextsize/run.go` | Evaluate `rc.EoCCThresholdTokens()` against `tokens`: re-arm the EoCC nudge on a nonzero reading under it (before wrap-up suppression), emit it when crossed, and consume the checkpoint guard only on a turn where the 60% checkpoint is due. |
| `internal/cli/system/cmd/checkcontextsize/run_test.go` & `testmain_test.go` | Drive the hook through `Run` against a session transcript (see Testing). |
| `internal/assets/context/AGENT_PLAYBOOK.md` & `.context/AGENT_PLAYBOOK.md` | Document the EoCC nudge next to the 60%/90% nudges as a handoff that the fresh session finishes. |
| `docs/recipes/customizing-hook-messages.md` | List the `eocc` message and its `{{.TokenCount}}` and `{{.Threshold}}` variables. |
| `internal/config/flag/flag.go` | Add `IncludeHandover = "include-handover"` flag constant. |
| `internal/config/embed/flag/agent.go` | Add `DescKeyAgentIncludeHandover = "agent.include-handover"`. |
| `internal/assets/commands/flags.yaml`, `commands.yaml` & `examples.yaml` | Add the `agent.include-handover` flag description, mention it in the `ctx agent` help and add `ctx agent --include-handover` to its examples. |
| `internal/rc/types.go`, `internal/rc/rc.go` & `internal/assets/schema/ctxrc.schema.json` | Add `agent_include_handover` (`bool`, default `false`) and its `AgentIncludeHandover()` accessor. |
| `internal/write/handover/latest.go` | Add `LatestFile(handoversDir string) (File, bool, error)` to return the parsed newest handover file and body. |
| `internal/cli/agent/core/handover/handover.go` | Add `Load` (newest file, branch check, warnings) and `Compose` (source line on top of the body). |
| `internal/config/warn/warn.go` | Add `ReadStartTokens`, `HandoverSkipped`, `HandoverHeadUnresolved`, `HandoverOtherBranch` and `HandoverBudgetSqueezed` warning formats. |
| `internal/config/embed/text/agent.go` & `internal/assets/commands/text/ui.yaml` | Add the `agent.handover-source` and `agent.handover-head-moved` source-line text. |
| `internal/cli/agent/cmd/root/cmd.go` | Bind `--include-handover` (default from `rc.AgentIncludeHandover()`) and call `Load` only when it is set. |
| `internal/cli/agent/cmd/root/run.go` | Pass the loaded handover into `OutputAgentMarkdown` / `OutputAgentJSON`. |
| `internal/cli/agent/core/budget/types.go` | Add `Handover string` (`json:"handover,omitempty"`) to `packet` and `AssembledPacket`. |
| `internal/cli/agent/core/budget/out.go` | Forward `handoverBody` to `AssemblePacket` and warn via `warnHandoverSqueezed` when a non-empty handover does not fit. |
| `internal/cli/agent/core/budget/assemble.go` & `budget.go` | Allocate the handover budget (`internal/config/agent` `HandoverBudgetPct`, 15%) after the constitution and fit it with `FitHandover`. |
| `internal/cli/agent/core/budget/handover.go` | Split the handover into sections and share the budget among them (`internal/config/handover` `BriefSections`, `internal/config/agent` `HandoverSectionMinTokens`). |
| `internal/cli/agent/core/budget/render.go` & `heading.go` | Render the `## Latest Handover` section in Markdown output when `pkt.Handover != ""`, with the handover's headings nested one level below it (`internal/config/regex` `NestableHeading`). |
| `internal/assets/tpl/templates/loop-script.sh.tmpl` | Run `ctx agent --budget 4000 --include-handover` for the `eocc` and `sac` regimes. |
| `internal/assets/integrations/opencode/plugin/index.ts` | Run `ctx agent --budget 4000` after `ctx system bootstrap` in `experimental.session.compacting` and push both outputs (OpenCode 1 only). |
| `internal/cli/setup/core/opencode/v2_test.go` | `TestEmbeddedPluginCompaction` requires both calls in the OpenCode 1 compaction hook. |
| `internal/assets/integrations/opencode/plugin-v2/index.ts`, `docs/home/opencode.md`, `docs/operations/integrations.md` & `specs/opencode-v2-compat.md` | Say that OpenCode 1 adds the packet at compaction and that OpenCode 2, which has no compaction hook, reaches the handover through `ctx agent` or `/ctx-remember`. |
| `docs/home/configuration.md`, `docs/cli/index.md` & `docs/cli/init-status.md` | Document `eocc_threshold_tokens`, `agent_include_handover` and `--include-handover`. |

### Key Functions

```go
// EoCCThresholdTokens returns the configured EoCC compaction token
// threshold, or 0 when disabled.
func EoCCThresholdTokens() int

// StartTokens returns the size of the session's first request: the
// total input token count of the first assistant message in its JSONL.
func StartTokens(sessionID string) (int, error)

// EmitEoCCWarning builds and relays the EoCC compaction nudge box.
func EmitEoCCWarning(
	logFile, sessionID string,
	count, tokens, threshold int,
) (string, error)

// RearmEoCC removes the EoCC guard so the nudge can fire again the
// next time usage climbs over the threshold.
func RearmEoCC(sessionID string)

// Load returns the newest handover under ctxDir, headed by its
// source line, or "" (with a warning when it was skipped).
func Load(ctxDir string) string

// Compose heads a handover body with its source line; false when
// the handover was written on another branch.
func Compose(
	f handover.File, head gitmeta.HeadRef, rel string,
) (string, bool)
```

### Helpers to Reuse

- `handover.LatestFile` (`internal/write/handover/latest.go`) to locate and
  parse the newest handover (by filename; only that file is read) in
  `.context/handovers/`.
- `gitmeta.ResolveHead` (`internal/gitmeta`) for the current branch and
  commit the handover is checked against.
- `ctxToken.EstimateString` (`internal/context/token`) for the handover's
  budget accounting.
- `message.Load` and `message.NudgeBox`
  (`internal/cli/system/core/message`) for the EoCC hook template.

## Configuration

```yaml
# .ctxrc
eocc_threshold_tokens: 30000
agent_include_handover: true   # every ctx agent packet carries the newest handover
```

## Testing

- **Unit (`internal/rc/rc_test.go`):** Verify `EoCCThresholdTokens()`
  returns `0` by default and for negatives, and the configured value
  otherwise (`1000`, `30000`).
- **Unit (`internal/cli/system/core/session/session_token_test.go`):**
  Verify the start reader returns the first request's size, skipping a
  non-assistant line that mentions the usage fields, and the tail reader
  the latest one.
- **Unit (`internal/cli/agent/core/budget`):** Verify `AssemblePacket`
  places the handover after the constitution and respects the 15% cap,
  `FitHandover` keeps a share of `Next session` and `Dead ends` (and the
  source line) when the budget is tight, that a section cut inside a
  code fence closes the fence and a `## ` line inside a fence starts no
  section, that fences follow CommonMark (an inline span such as
  `` ```make test``` passed `` opens none; a shorter or other-character
  closer closes none), that the headings `ctx handover write` emits start
  a section even after an unclosed fence and leave no fence open at any
  budget, whole body included, also when a later section holds a fenced
  block with an info string, that a fence in a list item (opener on the
  marker line, nested, or after a `10.` marker) is left as it is, and
  is closed when the cut falls right after its opener, that
  a closed fence quoting one of them
  stays code (the real `Next session` is kept), that CRLF bodies fit
  like LF ones, and the Markdown packet nests the handover's headings
  under `## Latest Handover`.
- **Unit (`internal/cli/agent/core/handover`):** Verify `Compose` (same
  branch and commit, HEAD moved, abbreviated SHAs, other branch skipped,
  detached or unknown HEAD kept) and `Load` (no handover is silent, an
  unreadable newest file warns, naming it from the project root, and is
  never replaced by an older one,
  another branch warns, an unresolved HEAD warns and keeps it).
- **Unit (`internal/cli/agent/agent_test.go`, `internal/rc/rc_test.go`):**
  Verify the packet carries the handover only with `--include-handover`
  or `agent_include_handover: true`, that the flag overrides the `.ctxrc`
  key, that the JSON packet's `handover` field starts with the source
  line, that a handover squeezed out by a tiny `--budget` logs a stderr
  warning in both Markdown and JSON formats, and that
  `AgentIncludeHandover()` defaults to `false`.
- **Unit (`internal/cli/system/core/nudge/trigger_test.go`):** Verify the
  EoCC box wording (`ctx handover write`, `/ctx-remember`), that the box
  fires once per climb and again after `RearmEoCC`, and that a threshold
  at or below the session's first request is skipped, logged and marked
  as nudged.
- **Unit (`internal/cli/system/cmd/checkcontextsize/run_test.go`):** Run
  the hook against a session transcript and verify: on a turn past both
  the EoCC threshold and 60%, only the EoCC box shows and the checkpoint
  guard is consumed; after an EoCC nudge below 60%, the checkpoint still
  fires at 60%; a nonzero reading under the threshold re-arms the nudge,
  also during wrap-up suppression; wrap-up suppression shows nothing and
  sets no guard; a zero reading leaves the guard.
- **Unit (`internal/cli/setup/core/opencode/v2_test.go`):** Verify the
  OpenCode 1 compaction hook runs both `ctx system bootstrap` and
  `ctx agent --budget 4000`, and the OpenCode 2 plugin registers no
  compaction hook.

## Non-Goals

- Automatically terminating or clearing an interactive host conversation
  from inside a hook subprocess (host CLIs such as Claude Code and Codex
  do not expose a hook return code that clears conversation history
  in-place).
- Removing the existing 60% checkpoint, 90% window warning, or
  `billing_token_warn` triggers.
- Putting the handover into every `ctx agent` packet by default: hooks
  and plugins assemble a packet at every session start (Claude Code on
  every tool call), the handover would take up to 15% of each budget,
  and the newest one is often from an earlier session or another
  branch. Callers opt in; interactive sessions resume with
  `/ctx-remember`.
- Pushing the context packet or the handover when an OpenCode 2 session
  compacts (a compaction hook or a second instruction entry): it would
  reverse [2026-11-30-221058] and spend a `ctx` call and prompt tokens on
  every compaction. See Approach 4.
