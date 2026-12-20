---
title: ctx handover
icon: lucide/scroll-text
---

![ctx](../images/ctx-banner.png)

## `ctx handover`

Writes the per-session handover under
`.context/handovers/<TS>-<slug>.md`: a former-agent-to-next-agent
note created at session end by `/ctx-wrap-up` and read at
session start by `/ctx-remember` (through
`ctx agent --include-handover`, which leaves out a handover
written on another branch). When `.context/kb/` exists,
the writer additionally folds every closeout still queued under
`.context/ingest/closeouts/` into the handover's
`## Folded closeouts` section and archives them.

### `ctx handover write <title>`

```bash
ctx handover write "Cursor Hooks deep dive" \
  --summary "Drafted topic-page; minted EV-018..EV-024; cold-reader passed." \
  --facts "Hook events fire synchronously; verified in v1.0 schema." \
  --verified "Updated topics/cursor-hooks/index.md; site-review clean." \
  --dead-ends "No failed approaches in this stretch." \
  --next "Re-ingest the v1.1 release notes URL once you have it."
```

**Required flags**:

| Flag        | Description                                                                                                                        |
|-------------|------------------------------------------------------------------------------------------------------------------------------------|
| `--summary` | What happened this session (past tense, retaining core goal). Placeholder values (`TBD`, `see chat`, `n/a`, `none`) are rejected. |
| `--next`    | What the next agent should do FIRST (future tense, specific, with completion criteria). Same placeholder rejection.               |

**Recommended flags** (written verbatim, except that a code fence
a field leaves open is closed at its end; the section of a flag
left empty is omitted):

| Flag          | Description                                                                                      |
|---------------|--------------------------------------------------------------------------------------------------|
| `--facts`     | Established facts (exact paths, symbols, observed values) separated from unverified assumptions. |
| `--verified`  | Applied file changes and exact verification checks run with outcomes.                            |
| `--dead-ends` | Failed approaches and obstacles that must not be repeated.                                       |

When any of the three is missing, the handover is still
written and one warning on stderr names the missing flags:

```text
warning: handover written without --facts, --verified, --dead-ends; if a skill made this call it predates the execution brief: update the ctx plugin or rerun ctx setup <tool> --write
```

**Optional flags**:

| Flag               | Description                                                                                       |
|--------------------|---------------------------------------------------------------------------------------------------|
| `--highlights`     | Notable artifacts produced this session.                                                          |
| `--open-questions` | Things that remain undecided.                                                                     |
| `--commit`         | Override resolved git HEAD for the Provenance line (CI replay; honors `CTX_TASK_COMMIT`).         |
| `--no-fold`        | Skip closeout consumption (mid-session checkpoint).                                               |

**Writes**: `.context/handovers/<TS>-<slug>.md` with frontmatter
(`sha`, `branch`, `generated-at`, `title`) and body sections
(`## Summary`; `## Established facts`,
`## Applied changes and verification` and `## Dead ends` when
given; `## Next session`; optionally `## Highlights`,
`## Open questions`, `## Folded closeouts`). The
`<TS>-<slug>.md` filename is timestamped so multiple concurrent
agent runs never overwrite one another's handover.

**Side effect** (when `--no-fold` is absent and `.context/kb/`
exists): closeouts still queued under
`.context/ingest/closeouts/` (including closeouts written before
an earlier `--no-fold` checkpoint) are folded into the new
handover and **physically archived** under
`.context/archive/closeouts/`.

### How to Trigger

In ordinary sessions you do not invoke `ctx handover write`
directly. The user-facing trigger is `/ctx-wrap-up`:

```text
/ctx-wrap-up "session title"
```

`/ctx-wrap-up` owns session-end and always delegates to
`/ctx-handover` as its final step. Direct invocation of
`/ctx-handover` is reserved for two cases:

- `--no-fold` mid-session checkpoint.
- Recovery, when a prior session aborted before wrap-up.

See [`/ctx-wrap-up`](../reference/skills.md#ctx-wrap-up) and
[`/ctx-handover`](../reference/skills.md#ctx-handover).

## Reference

- Recipe: [Session Lifecycle](../recipes/session-lifecycle.md)
- Recipe: [Recover an Aborted Session](../recipes/recover-aborted-session.md)
- Skill: [`/ctx-wrap-up`](../reference/skills.md#ctx-wrap-up)
- Skill: [`/ctx-handover`](../reference/skills.md#ctx-handover)
- Skill: [`/ctx-remember`](../reference/skills.md#ctx-remember)

## Over MCP

An MCP client reaches these commands through the [MCP server](mcp.md):
[`ctx_handover_write`](mcp.md#ctx_handover_write),
[`ctx_handover_latest`](mcp.md#ctx_handover_latest),
[`ctx_handover_list`](mcp.md#ctx_handover_list).

`ctx_handover_latest` and `ctx_handover_list` read the handovers; they
have no command-line equivalent.
