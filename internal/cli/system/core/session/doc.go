//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

// Package session provides the **shared session-state
// helpers** every `ctx system` hook calls when it needs to
// (a) read the JSON envelope Claude Code sent on stdin,
// (b) extract the session ID, or (c) write the session-stats
// counters that drive ceremony nudges.
//
// The package owns the per-session state files under
// `.context/state/session-<id>.json`, the lightweight
// counters that hooks like `checkceremony`,
// `checkpersistence`, and `checkcontextsize` evaluate
// each time they fire.
//
// # Public Surface
//
//   - **[ReadInput]**: decodes the JSON envelope Claude
//     Code writes to a hook's stdin. Returns a typed
//     [HookInput] regardless of which event fired. Takes
//     the camelCase sessionId of GitHub Copilot CLI when
//     session_id is absent. The hook's --caller value
//     selects the Antigravity mapping ([AgyCaller]); the
//     session ID of every host is sanitized for use in
//     state file names.
//   - **[ResolveID]**: resolves the session ID from the
//     stdin envelope, falling back to the sanitized
//     session-ID variables in [hook.SessionIDEnvVars] in
//     order (`OPENCODE_SESSION_ID`,
//     `ANTIGRAVITY_CONVERSATION_ID`,
//     `CLAUDE_CODE_SESSION_ID`, `CODEX_THREAD_ID`,
//     `PI_SESSION_ID`), and finally `unknown`.
//   - **[LatestPct](sessionID)**: returns the most
//     recent context-window-usage percentage that
//     check-context-size recorded, and whether it is
//     known. Used by check-persistence to decide
//     whether to nudge.
//   - **[WriteStats](sessionID, stats)**: atomically
//     updates the per-session stats file. Each `check_*`
//     hook owns a slice of the stats struct.
//
// # State File Lifecycle
//
// `session-<id>.json` is created lazily on first hook
// fire, updated in place by subsequent hooks, and pruned
// by `ctx prune` after the session has been idle for
// the configured threshold.
//
// # Concurrency
//
// Hooks within a session fire serially (Claude Code
// drives them one at a time per turn) so the in-process
// concurrency model is single-writer. The atomic
// rename pattern in [WriteStats] guards the rare case
// where a sibling process inspects the file mid-write.
package session
