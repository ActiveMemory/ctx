# Read Copilot CLI Tool Arguments in Tool Hooks

`ctx system block-non-path-ctx` never blocks anything in GitHub
Copilot CLI: it does not find the command in the payload Copilot CLI
sends, and Copilot CLI would not read its answer if it did.

## Problem

`ctx setup copilot-cli` writes `.github/hooks/ctx-hooks.json` with
camelCase events. Its `preToolUse` runs `ctx system
block-non-path-ctx` and `ctx system qa-reminder`, and its
`postToolUse` runs `ctx system post-commit`, each with the matcher
`bash`. Three things keep the block from working there.

**The command is not read.** Copilot CLI's camelCase tool events send
`toolName` and `toolArgs`, not `tool_input`. `entity.HookInput`
decodes only `tool_input.command`, so `ToolInput.Command` is empty and
all three hooks return before their first check. GitHub's hooks
reference types `toolArgs` as `unknown`. Its Copilot CLI hooks
tutorial calls it "a JSON string containing that tool's arguments"
and parses it before reading `command`; the local test payload of its
Copilot CLI hooks how-to sends an object (`"toolArgs":{"command":"ls"}`).

**The answer is not read.** `block-non-path-ctx` prints
`{"decision":"block","reason":"..."}`. Copilot CLI's `preToolUse`
reads `permissionDecision` (`allow`, `deny` or `ask`),
`permissionDecisionReason` and `modifiedArgs`. The hook prints none
of them.

**On Windows the hooks do not run.** The hooks reference names the
shell tool `bash` on Unix and `powershell` on Windows, and a matcher
is compiled as `^(?:PATTERN)$` against `toolName`. The matcher `bash`
skips all three hooks on Windows.

## Fix

- `entity.HookInput` gains `ToolArgs` (the raw `toolArgs` value), and
  `session.ReadInput` copies its `command` into `ToolInput.Command`
  when `tool_input` carries none. `toolArgs` is read as an object, or
  as a string that holds the JSON of one; any other value leaves the
  command empty. Every hook reads its input through `ReadInput`, so
  the three hooks see the command without a change of their own.
- `block-non-path-ctx` answers a payload that has `toolArgs` with
  `{"permissionDecision":"deny","permissionDecisionReason":"..."}`
  (`entity.PermissionResponse`), carrying the reason it gives today.
  Every other caller gets the same `{"decision":"block"}` as before.
- The three shell entries of `ctx-hooks.json` match
  `bash|powershell`.

The first two take effect with the binary. `ctx setup copilot-cli`
leaves an existing `ctx-hooks.json` alone, so a project that already
has one gets the new matcher by deleting that file and running setup
again.

## Non-Goals

- **The text the other tool hooks print.** `qa-reminder` and
  `post-commit` now see the command in Copilot CLI and print
  `hookSpecificOutput.additionalContext`, as `context-load-gate` and
  `check-task-completion` already do there. Copilot CLI does not read
  that key: `preToolUse` reads the three keys above, and `postToolUse`
  reads a top-level `additionalContext` and `modifiedResult`.
  Delivering those texts needs a decision on where a pre-tool
  reminder goes in a harness that has no pre-tool context channel.
  Tracked in TASKS.md (Phase CLI-FIX).
- **The `write` matcher** in `ctx-hooks.json`: Copilot CLI's file
  tools are `edit` and `create`. Same task.
- **PascalCase events** (`PreToolUse`): `ctx setup copilot-cli` does
  not write them. They send `tool_input` and are answered as before.
- **The `powershell` tool's argument keys** are not documented. The
  hooks read `command` and stay silent for a payload without one.
- **The session ID**: Copilot CLI sends `sessionId`, which
  `ReadInput` does not read on `main`; #228 covers it and changes the
  same two files.

## Verification

Tests, each seen failing before its fix:

- `TestReadInput_ToolCommand`: `tool_input`, `toolArgs` as a string
  and as an object, `tool_input` first, and `toolArgs` values that
  carry no command.
- `TestRun_CopilotCLIDeny`: the answer of `block-non-path-ctx` for
  each `toolArgs` form and each blocked command form.
- `TestCopilotCLIHooks_ShellMatcher`: the three shell entries match
  `bash` and `powershell`.

Tests that pin what must not change: `TestRun_ClaudeCodeBlock` (the
answer Claude Code reads) and `TestRun_CopilotCLIAllowsPathCtx` (no
answer for `ctx` from PATH or for a tool without a command).

Payloads piped into a build of `main` and a build of this change:

| Payload | `main` | This change |
|---------|--------|-------------|
| Claude Code `tool_input`, `./ctx status` | `decision: block` | `decision: block` |
| Copilot CLI `toolArgs` string, `./ctx status` | no output | `permissionDecision: deny` |
| Copilot CLI `toolArgs` object, `go run ./cmd/ctx status` | no output | `permissionDecision: deny` |
| Copilot CLI `powershell` tool, `go run ./cmd/ctx status` | no output | `permissionDecision: deny` |
| Copilot CLI `toolArgs` string, `ctx status` | no output | no output |
| Copilot CLI `edit` tool, no command | no output | no output |

The payload shapes come from GitHub's documentation. No live Copilot
CLI session was run.
