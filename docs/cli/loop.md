---
#   /    ctx:                         https://ctx.ist
# ,'`./    do you remember?
# `.,'\
#   \    Copyright 2026-present Context contributors.
#                 SPDX-License-Identifier: Apache-2.0

title: Loop
icon: lucide/refresh-cw
---

![ctx](../images/ctx-banner.png)

## `ctx loop`

Generate a shell script for running an autonomous loop.

An autonomous loop continuously runs an AI assistant with the
same prompt until a completion signal is detected, enabling
iterative development where the AI builds on its previous work.

```bash
ctx loop [flags]
```

**Flags**:

| Flag                    | Short | Description                                              | Default            |
|-------------------------|-------|----------------------------------------------------------|--------------------|
| `--tool <tool>`         | `-t`  | AI tool: `claude`, `aider`, or `generic`                 | `claude`           |
| `--prompt <file>`       | `-p`  | Prompt file to use                                       | `.context/loop.md` |
| `--regime <mode>`       | `-r`  | Context regime: `standard`, `eocc`, or `sac`             | `standard`         |
| `--max-turns <n>`       |       | Maximum turns per iteration, `claude` only (`0` = no cap) | none (`4` for `sac`) |
| `--max-iterations <n>`  | `-M`  | Maximum iterations (0 = unlimited)                       | `0`                |
| `--completion <signal>` | `-c`  | Completion signal to detect                              | `SYSTEM_CONVERGED` |
| `--output <file>`       | `-o`  | Output script filename                                   | `loop.sh`          |

### Semantic State Regimes (`--regime`)

- **`standard`** (default): Invokes the AI tool with the static prompt file on
  each iteration.
- **`eocc`** (End-of-Conversation Compaction): Before each iteration, the loop
  captures `ctx agent --budget 4000 --include-handover` (the packet with the
  newest handover) and appends the EoCC contract requiring the agent to persist
  an updated execution brief (`ctx handover write --no-fold`) before exiting the
  iteration.
- **`sac`** (Single-Action Compaction): Injects the
  `ctx agent --budget 4000 --include-handover` state packet (with the newest
  handover) and enforces a single-action cycle
  (execute one action, observe its outcome, persist the updated semantic state
  via `ctx handover write --no-fold`, and exit). When `--tool claude` is used
  and `--max-turns` is not explicitly set, `--max-turns` defaults to `4`:
  one read, the single action, the handover write, and the final text-only
  reply, which Claude Code counts as a turn. `--max-turns 0` turns the cap
  off: the script then passes no `--max-turns` to `claude`.

`aider` and `generic` have no turn-cap flag, so `ctx loop` rejects
`--max-turns` for them; under `sac` the prompt's single-action rule is
their only limit.

An iteration that hits the turn cap exits non-zero. In `eocc` and `sac`,
whenever the AI tool exits non-zero, the script prints a warning with the
exit status (the iteration may not have saved its handover) and the loop
continues.

In `eocc` and `sac`, the loop ends only when a line of the agent's output
holds the completion signal by itself. The line may wrap it only in the
Markdown markers `*`, `_` and `` ` `` right against it, as in
`**SYSTEM_CONVERGED**` or `` `SYSTEM_CONVERGED` ``, and in whitespace
around them. Any other character on the line, such as a list marker
(`* SYSTEM_CONVERGED`), a checkbox (`- [ ] SYSTEM_CONVERGED`) or
an HTML comment, means it is not the signal line, and a mention inside a
sentence does not end the loop either. `standard` still matches the signal
anywhere in the output.

**Examples**:

```bash
# Generate loop.sh for Claude Code
ctx loop

# Generate an EoCC loop with semantic state carry-over
ctx loop --regime eocc --max-iterations 10

# Generate a Single-Action Compaction (SAC) loop
ctx loop --regime sac --max-iterations 25

# Generate for Aider with custom prompt
ctx loop --tool aider --prompt TASKS.md

# Limit to 10 iterations
ctx loop --max-iterations 10

# Output to custom file
ctx loop -o my-loop.sh
```

**Running the generated loop**:

```bash
ctx loop
chmod +x loop.sh
./loop.sh
```

**See also**: [Autonomous Loops](../operations/autonomous-loop.md)
for the full workflow.
