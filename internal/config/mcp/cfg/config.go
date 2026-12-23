//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package cfg

import "time"

// MCP server configuration constants.
const (
	// ScanMaxSize is the maximum scanner buffer size for MCP messages (1 MB).
	ScanMaxSize = 1 << 20

	// DefaultSourceLimit is the max sessions returned by ctx_journal_source.
	DefaultSourceLimit = 5
	// MaxSourceLimit caps the source limit to prevent unbounded queries.
	MaxSourceLimit = 100
	// MinWordLen is the shortest word considered for overlap matching.
	MinWordLen = 4
	// MinWordOverlap is the minimum word matches to signal task completion.
	MinWordOverlap = 2

	// --- Input length limits (MCP-SAN.1) ---

	// MaxContentLen is the maximum byte length for entry content fields.
	MaxContentLen = 32_000
	// MaxNameLen is the maximum byte length for tool/prompt/resource names.
	MaxNameLen = 256
	// MaxQueryLen is the maximum byte length for search queries.
	MaxQueryLen = 1_000
	// MaxCallerLen is the maximum byte length for caller identifiers.
	MaxCallerLen = 128
	// MaxURILen is the maximum byte length for resource URIs.
	MaxURILen = 512
	// MaxOptsFieldLen is the maximum byte length for secondary entry
	// option fields (context, rationale, consequence, lesson,
	// application). Tighter than MaxContentLen because these are
	// qualifiers, not primary content.
	MaxOptsFieldLen = 4_000
	// MaxOptsLineLen is the maximum byte length for single-line entry
	// option fields (priority, section, branch, commit). Longer values
	// are truncated, not rejected.
	MaxOptsLineLen = 256
)

// Command bridge constants.
const (
	// ArgsEnd ends flag parsing: every argument after it is
	// positional, so a value that starts with a dash is never read
	// as a flag.
	ArgsEnd = "--"
	// CooldownOff is the agent cooldown passed by ctx_agent: a tool
	// call must always return the packet.
	CooldownOff = "0"
	// MaxInteger is the largest magnitude an integer argument may
	// have: 2^53, beyond which a JSON number no longer holds every
	// integer exactly.
	MaxInteger = 1 << 53
	// HubTimeout bounds a tool call that talks to a ctx Hub. The
	// server handles one request at a time, so a hub that accepts
	// the connection and then stalls must not hold it forever.
	HubTimeout = 30 * time.Second
	// DraftPrefix names the scratch file under .context/state/ that
	// holds an inline dream draft while its command runs:
	// "mcp-draft-<proposal id>.json".
	DraftPrefix = "mcp-draft-"
	// SpawnLogPrefix and SpawnLogExt name the file under
	// .context/state/ that receives the output of a command a tool
	// started in the background: "mcp-<command>.log".
	SpawnLogPrefix = "mcp-"
	// SpawnLogExt is the extension of a background command's log.
	SpawnLogExt = ".log"
	// MaxSpawnLogLen caps how much of a background command's log a
	// status tool shows; the tail is kept.
	MaxSpawnLogLen = 4_000
	// MaxListItems caps the entries a native listing tool returns.
	MaxListItems = 50
	// MaxSearchHits caps the lines a native search tool returns.
	MaxSearchHits = 100
)
