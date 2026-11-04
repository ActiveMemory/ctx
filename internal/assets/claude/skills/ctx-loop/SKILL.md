---
name: ctx-loop
description: "Generate a shell script for running AI tools in autonomous iteration loops. Use when setting up unattended iteration, headless agent runs, or CI-driven AI workflows."
allowed-tools: Bash(ctx:*)
---

Generate a ready-to-use autonomous loop shell script.

## Before Generating

1. **Check for existing loop script**: look for `loop.sh` in the
   project root; confirm before overwriting
2. **Verify PROMPT.md exists**: the generated script defaults to
   reading `PROMPT.md`; if missing, ask the user what prompt file
   to use
3. **Verify the context directory exists**: the loop pattern depends
   on persistent context; run `ctx init` first if needed

## When to Use

- When setting up a project for autonomous iteration
- When the user wants to run unattended AI development
- When switching AI tools (e.g., Claude to Aider) and need a
  new loop script
- When customizing loop parameters (max iterations, completion
  signal, prompt file)

## When NOT to Use

- For interactive pair-programming sessions (just use the AI
  tool directly)
- When the user already has a working loop script and has not
  asked for changes
- When the project lacks a context directory and `PROMPT.md` (run
  `ctx init` first, then write the prompt file the loop reads)

## Usage Examples

```text
/ctx-loop
/ctx-loop --tool aider
/ctx-loop --regime eocc --max-iterations 10
/ctx-loop --regime sac --max-iterations 25
/ctx-loop --prompt TASKS.md --max-iterations 10
/ctx-loop --completion SYSTEM_BLOCKED --output my-loop.sh
```

## Flags

| Flag               | Short | Default              | Purpose                                             |
|--------------------|-------|----------------------|-----------------------------------------------------|
| `--prompt`         | `-p`  | `PROMPT.md`          | Prompt file the loop reads                          |
| `--tool`           | `-t`  | `claude`             | AI tool: claude, aider, generic                     |
| `--regime`         | `-r`  | `standard`           | Context regime: `standard`, `eocc`, or `sac`        |
| `--max-turns`      |       | none (`4` for `sac`) | Turn cap per iteration; `claude` only; `0` = no cap |
| `--max-iterations` | `-M`  | `0` (unlimited)      | Stop after N iterations                             |
| `--completion`     | `-c`  | `SYSTEM_CONVERGED`   | Signal that ends the loop                           |
| `--output`         | `-o`  | `loop.sh`            | Output script filename                              |

## Context Regimes

- **`standard`** (default): Runs the tool with `PROMPT.md` on each
  iteration without automatic state-packet injection.
- **`eocc`** (End-of-Conversation Compaction): On each iteration,
  captures `ctx agent --budget 4000 --include-handover` (the packet
  with the newest handover)
  and instructs the agent to persist an updated execution brief via
  `ctx handover write --no-fold` before exiting the iteration. Best
  for multi-step coding stretches that compact state between passes.
- **`sac`** (Single-Action Compaction): On each
  iteration, injects the `ctx agent --budget 4000 --include-handover`
  state packet (with the newest handover),
  restricts the agent to at most one environment action (and sets
  `--max-turns 4` on `claude` when `--max-turns` is omitted: one
  read, the action, the handover write, and the final reply;
  `--max-turns 0` turns the cap off), and requires an immediate
  `ctx handover write --no-fold` state update.

`aider` and `generic` have no turn-cap flag, so `ctx loop` rejects
`--max-turns` for them; under `sac` the prompt's single-action rule is
their only limit.

## Supported Tools

| Tool      | Command generated                    |
|-----------|--------------------------------------|
| `claude`  | `claude --print "$(cat <prompt>)"`   |
| `aider`   | `aider --message-file <prompt>`      |
| `generic` | Template stub for custom AI CLI      |

## Completion Signals

The loop watches AI output for these signals:

| Signal               | Meaning                              |
|----------------------|--------------------------------------|
| `SYSTEM_CONVERGED`   | All tasks complete; loop exits       |
| `SYSTEM_BLOCKED`     | Needs human input; loop exits        |
| `BOOTSTRAP_COMPLETE` | Initial scaffolding done; loop exits |

With `--regime eocc` or `--regime sac`, the signal must sit alone on
its own line, wrapped at most in the Markdown markers `*`, `_` and
`` ` `` right against it (as in `**SYSTEM_CONVERGED**`) and in
whitespace around them. A list item (`* SYSTEM_CONVERGED`), a
checkbox, an HTML comment or a mention inside a sentence does not end
the loop.

## Execution

```bash
ctx loop $ARGUMENTS
```

The command writes a shell script (default `loop.sh`) and makes
it executable. Report the generated path and how to run it:

```bash
chmod +x loop.sh   # already done by ctx loop
./loop.sh
```

## Safety Notes

- The generated script includes `set -e` and a 1-second sleep
  between iterations to prevent runaway loops
- `--max-iterations` is strongly recommended for first runs;
  suggest a reasonable default (e.g., 10) if the user omits it
- One failed iteration does not kill the loop. In `eocc` and
  `sac` the script records the AI tool's exit status and, when it
  is non-zero (for example, `claude` hit the turn cap), warns that
  the iteration may not have saved its handover
- Autonomous agents benefit from explicit reasoning prompts in
  PROMPT.md: adding "think step-by-step before each change"
  to the iteration prompt significantly improves accuracy and
  reduces cascading mistakes in unattended runs

## Quality Checklist

Before reporting success, verify:
- [ ] Generated script exists at the output path
- [ ] Script is executable
- [ ] Prompt file referenced in the script actually exists
- [ ] If `--max-iterations 0`, user is aware it runs until
      a completion signal (warn them)
