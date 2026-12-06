//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

// Package parser auto-detects and parses AI-coding-assistant session
// transcripts from multiple tool formats into a single normalized
// [github.com/ActiveMemory/ctx/internal/entity.Session] type the rest
// of the journal pipeline can consume uniformly.
//
// # Why a Parser Layer
//
// Every AI tool ctx integrates with stores its session history in a
// different on-disk format:
//
//   - **Claude Code** writes one JSONL file per project under
//     `~/.claude/projects/<slug>/*.jsonl`, with multiple sessions
//     interleaved by `sessionId` field.
//   - **Copilot** (VS Code) keeps a binary-ish chunked store in
//     the workspace state directory.
//   - **Copilot CLI** writes a different, JSON-with-metadata layout
//     under its own home tree.
//   - **Codex** writes one rollout per session under
//     `$CODEX_HOME/sessions/YYYY/MM/DD/rollout-<ISO>-<uuid>.jsonl`
//     (default `~/.codex/sessions`): a `session_meta` envelope
//     followed by `response_item` lines (messages, tool calls, tool
//     outputs), `event_msg` lines (token counts, UI mirrors), and
//     `turn_context` lines (model). Codex-injected developer and
//     `<environment_context>`-style user items are filtered out.
//     A forked or sub-agent rollout copies its parent's history,
//     the parent's `session_meta` included, after its own; the
//     first `session_meta` names the session. Sub-agent rollouts
//     are skipped, as are Claude Code `subagents/` transcripts.
//   - **Antigravity** writes session transcripts under
//     `~/.gemini/antigravity-cli/brain/<id>/`
//     `.system_generated/logs/transcript.jsonl`
//     (overridable via `$AGY_HOME`) with workspace mapping resolved
//     from `history.jsonl`. `<USER_REQUEST>` blocks are extracted and
//     system notification messages are skipped.
//   - **FreeHand** writes one directory per session under
//     `$FREEHAND_HOME/sessions/<id>/` (default `~/.freehand/sessions`):
//     `log/journal.jsonl` carries append-only events (including
//     `rewind` rollbacks, `transcript_edit` notes, and
//     `transcript_revert` errors) paired with `session.json`,
//     `config.json`, `.state/meta.json`, and external command outputs
//     under `log/outputs/`.
//   - **MarkdownSession** is the round-trip format ctx itself
//     produces when an enriched journal entry is *re-imported*; it
//     parses the YAML frontmatter + body that
//     `ctx journal import` produced earlier.
//
// Downstream consumers (`ctx journal source`, `ctx journal import`,
// the journal site builder, the obsidian exporter) should never
// have to know which tool wrote a file. They get back
// `[]*entity.Session` and work with that.
//
// # Public Surface
//
// Two entry points cover the common use cases:
//
//   - [ParseFile](path):                parse one file; returns all
//     sessions it contains (a JSONL file may interleave many).
//   - [ScanDirectoryWithErrors](dir, keep): recursively walk a tree,
//     parse every parseable file, return sessions sorted
//     newest-first, plus one error per file that failed to parse
//     (each names its file), so one bad file does not abort the
//     scan and callers can surface it to the user; an optional keep
//     hook sees each file's path and info first and can skip it
//     before it is opened.
//   - [IsSubagentTranscript](path):     peek at a JSONL file to
//     report whether it is a Codex sub-agent rollout (matching
//     [Codex.ParseFile]'s skip rule) without parsing the body.
//
// Tool-specific constructors ([NewClaudeCode], [NewCopilot],
// [NewCopilotCLI], [NewCodex], [NewAgy], [NewFreeHand],
// [NewMarkdownSession]) are exported for callers that need to operate
// on a known format directly (tests, format converters, the schema
// validator).
//
// # Dispatch Mechanism
//
// All tool implementations satisfy the unexported `Session`
// interface (Tool, Matches, ParseFile, ParseLine). The package-level
// `registeredParsers` slice holds one instance of each. Dispatch is
// first-match-wins: [ParseFile] iterates the slice and asks each
// parser whether it `Matches(path)`. Implementations may check
// extension, directory shape, or peek at the first line; order in
// the slice matters when a file could plausibly match more than one
// (in practice, the formats are disjoint: Codex rollouts are
// claimed by the `rollout-` basename prefix or a leading
// `session_meta` line, Antigravity transcripts are claimed by
// their canonical brain/<id>/.system_generated/logs/transcript.jsonl
// path and their step types/sources, and FreeHand claims only
// `<session>/log/journal.jsonl`, confirmed by the session's
// `session.json` or a first line with a known event `kind` and a
// positive `ts`).
//
// **Adding a new tool**: implement the four interface methods on a
// new type, then append a constructor call to `registeredParsers`
// in `parser.go`. If the tool keeps sessions in its own home tree,
// also add a `<Tool>SessionDirs()` helper and scan it in
// `findSessionsWithFilter` (query.go), as [CodexSessionDirs],
// [FreeHandSessionDirs], and [CopilotCLISessionDirs] do. A home tree
// that holds other files lists its transcripts instead, as
// [AgyTranscripts] does for Antigravity's brain/ tree, so no other
// parser sees them. A parser may also implement the optional
// `dirSkipper` hook (tool-internal directories
// [ScanDirectoryWithErrors] skips) and the `shortIDer` hook (the
// short ID that [ShortID] returns for journal filenames,
// ambiguous-match lines and session lookups), so shared code needs no
// per-tool branch for them.
//
// # Output Shape
//
// Every parser yields `*entity.Session` values populated with:
//
//   - identity: ID, Slug, Tool, SourceFile
//   - context: CWD, Project (basename of CWD), GitBranch
//   - timing: StartTime, EndTime, Duration
//   - content: a flat []Message in chronological order
//   - rollups: TurnCount, FirstUserMsg (preview, truncated at
//     [config/session.PreviewMaxLen])
//
// [ScanDirectoryWithErrors] sorts the aggregated slice by `StartTime`
// descending so the most recent session lands at index 0, the
// invariant the journal CLI and site generator both rely on.
//
// # Error Handling
//
// Errors fall into three buckets:
//
//   - **No matching parser**: [ParseFile] returns
//     [internal/err/parser.NoMatch] when no registered parser claims
//     the file. Callers should treat this as "skip", not "fail";
//     the directory may legitimately contain unrelated files.
//   - **Per-file parse errors**: malformed JSON, truncated stream,
//     unexpected schema, a line past the scanner limit.
//     [ScanDirectoryWithErrors] returns these, each naming its
//     file, and `findSessionsWithFilter` logs each to stderr. A
//     failed `Matches` peek is not an error: every file is probed
//     by every parser.
//   - **Filesystem errors**: walk-time IO errors (permission,
//     device) are returned directly from [ScanDirectoryWithErrors]
//     and terminate the walk.
//
// # Concurrency
//
// Parsers are stateless; the `registeredParsers` slice is read-only
// after package init. A single parser instance is reused across all
// calls. Concurrent [ParseFile] / [ScanDirectoryWithErrors] calls are
// safe; the only shared state, the set of unknown FreeHand event
// kinds already warned about, is a [sync.Map].
package parser
