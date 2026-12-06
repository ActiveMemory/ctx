//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package parser

import (
	"encoding/json"
	"sync"
	"time"

	"github.com/ActiveMemory/ctx/internal/entity"
)

// ClaudeCode parses Claude Code JSONL session files.
//
// Claude Code stores sessions as JSONL files where each line is a
// self-contained JSON object representing a message. Messages are
// linked via parentUuid and grouped by sessionId.
type ClaudeCode struct{}

// Copilot parses VS Code Copilot Chat JSONL session files.
//
// Copilot Chat stores sessions as JSONL files in VS Code's workspaceStorage
// directory. Each file contains one session. The first line is a full session
// snapshot (kind=0), subsequent lines are incremental patches (kind=1, kind=2).
type Copilot struct{}

// CopilotCLI parses GitHub Copilot CLI session files.
//
// Copilot CLI stores sessions as JSONL files in ~/.copilot/sessions/
// (or $COPILOT_HOME/sessions/). Each file contains one session with
// JSONL-formatted messages similar to Claude Code's format.
type CopilotCLI struct{}

// MarkdownSession parses Markdown session files written by AI agents.
//
// This parser handles the tool-agnostic session format used by non-Claude
// tools (Copilot, Cursor, Aider, etc.) where the AI agent saves session
// summaries as structured Markdown in .context/sessions/.
//
// Expected format:
//
//	# Session: YYYY-MM-DD - Topic
//
//	## What Was Done
//	- ...
//
//	## Decisions
//	- ...
//
//	## Learnings
//	- ...
//
//	## Next Steps
//	- ...
type MarkdownSession struct{}

// Claude Code JSONL raw types.
//
// These types mirror the on-disk JSONL format produced by Claude Code.
// Each line in a Claude Code session file is a self-contained JSON object
// that deserializes into claudeRawMessage.

// claudeRawMessage represents a single JSONL line from a
// Claude Code session.
//
// Fields:
//
// Core:
//   - UUID: Unique message identifier
//   - ParentUUID: Parent message for threading
//   - SessionID: Groups messages into a single session
//   - RequestID: API request correlation identifier
//   - Timestamp: When the message was created
//   - Type: Message role ("user", "assistant", or system)
//   - UserType: Sub-type for user messages
//   - IsSidechain: True if on a sidechain branch
//   - CWD: Working directory at message time
//   - GitBranch: Active git branch at message time
//   - Version: Claude Code version
//   - Slug: URL-friendly session ID (deprecated)
//   - Message: Nested content payload
//
// Envelope (optional, added in newer CC versions):
//   - PlanContent: Full plan-mode document text
//   - IsApiErrorMessage: True for API error responses
//   - SourceToolAssistantUUID: Links tool result to caller
//   - ToolUseResult: CC-level tool error string
//   - Entrypoint: How CC was launched (cli, ide, sdk)
//   - Origin: Message injection source
//   - IsMeta: True for harness-injected user records (skill and
//     command bodies, local-command caveats)
//   - IsCompactSummary: True for compaction summary user records
//   - Error: Error object on failed API responses
//   - ApiError: API-level error object
type claudeRawMessage struct {
	UUID        string           `json:"uuid"`
	ParentUUID  *string          `json:"parentUuid"`
	SessionID   string           `json:"sessionId"`
	RequestID   string           `json:"requestId,omitempty"`
	Timestamp   time.Time        `json:"timestamp"`
	Type        string           `json:"type"`
	UserType    string           `json:"userType,omitempty"`
	IsSidechain bool             `json:"isSidechain,omitempty"`
	CWD         string           `json:"cwd"`
	GitBranch   string           `json:"gitBranch,omitempty"`
	Version     string           `json:"version"`
	Slug        string           `json:"slug"`
	Message     claudeRawContent `json:"message"`

	PlanContent       string `json:"planContent,omitempty"`
	IsApiErrorMessage bool   `json:"isApiErrorMessage,omitempty"`
	ToolUseResult     string `json:"toolUseResult,omitempty"`
	Entrypoint        string `json:"entrypoint,omitempty"`

	SourceToolAssistantUUID string `json:"sourceToolAssistantUUID,omitempty"`

	Origin           json.RawMessage `json:"origin,omitempty"`
	IsMeta           bool            `json:"isMeta,omitempty"`
	IsCompactSummary bool            `json:"isCompactSummary,omitempty"`
	Error            json.RawMessage `json:"error,omitempty"`
	ApiError         json.RawMessage `json:"apiError,omitempty"`
}

// claudeRawContent is the nested content envelope inside a claudeRawMessage.
//
// Fields:
//   - ID: Content block identifier
//   - Type: Content type discriminator
//   - Model: AI model used for this response
//   - Role: Message role ("user" or "assistant")
//   - Content: Raw JSON that may be a string or []claudeRawBlock
//   - StopReason: Why the model stopped generating
//   - StopSequence: Stop sequence that was hit, if any
//   - Usage: Token usage statistics for this message
type claudeRawContent struct {
	ID           string          `json:"id"`
	Type         string          `json:"type"`
	Model        string          `json:"model,omitempty"`
	Role         string          `json:"role"`
	Content      json.RawMessage `json:"content"`
	StopReason   *string         `json:"stop_reason,omitempty"`
	StopSequence *string         `json:"stop_sequence,omitempty"`
	Usage        *claudeRawUsage `json:"usage,omitempty"`
}

// claudeRawBlock represents a single content block in a Claude response.
//
// The Type field discriminates between text, thinking, tool_use, and
// tool_result blocks. Only fields relevant to the block type are populated.
//
// Fields:
//   - Type: Block type ("text", "thinking", "tool_use", "tool_result")
//   - Text: Text content (for text blocks)
//   - Thinking: Reasoning content (for thinking blocks)
//   - Signature: Cryptographic signature (for thinking blocks)
//   - ID: Block identifier (for tool_use blocks)
//   - Name: Tool name (for tool_use blocks)
//   - Input: Raw JSON tool parameters (for tool_use blocks)
//   - ToolUseID: References the tool_use block (for tool_result blocks)
//   - Content: Raw JSON tool output (for tool_result blocks)
//   - IsError: True if tool execution failed (for tool_result blocks)
type claudeRawBlock struct {
	Type      string          `json:"type"`
	Text      string          `json:"text,omitempty"`
	Thinking  string          `json:"thinking,omitempty"`
	Signature string          `json:"signature,omitempty"`
	ID        string          `json:"id,omitempty"`
	Name      string          `json:"name,omitempty"`
	Input     json.RawMessage `json:"input,omitempty"`
	ToolUseID string          `json:"tool_use_id,omitempty"`
	Content   json.RawMessage `json:"content,omitempty"`
	IsError   bool            `json:"is_error,omitempty"`
}

// claudeRawUsage contains token usage statistics from the Claude API.
//
// Fields:
//   - InputTokens: Number of input tokens consumed
//   - OutputTokens: Number of output tokens generated
//   - CacheCreationInputTokens: Tokens used to create prompt cache
//   - CacheReadInputTokens: Tokens read from prompt cache
type claudeRawUsage struct {
	InputTokens              int `json:"input_tokens"`
	OutputTokens             int `json:"output_tokens"`
	CacheCreationInputTokens int `json:"cache_creation_input_tokens,omitempty"`
	CacheReadInputTokens     int `json:"cache_read_input_tokens,omitempty"`
}

// section holds a heading and its body content in document order.
type section struct {
	heading string
	body    string
}

// Codex parses OpenAI Codex rollout transcripts.
//
// Codex stores one session per JSONL file under
// `$CODEX_HOME/sessions/YYYY/MM/DD/rollout-<ISO>-<uuid>.jsonl`.
// The first line is a `session_meta` envelope carrying the session
// identity, cwd, and git state; the remaining lines are
// `response_item` (messages, tool calls, tool outputs),
// `event_msg` (UI events, token counts), `turn_context`
// (per-turn model), and bookkeeping lines (`world_state`,
// `compacted`) that carry no conversation content. A forked or
// sub-agent rollout copies its parent's history after its own
// `session_meta`, the parent's `session_meta` included; only the
// first one identifies the file. A sub-agent rollout yields no
// session, like a Claude Code `subagents/` transcript.
type Codex struct{}

// Codex rollout JSONL raw types.
//
// These types mirror the on-disk rollout format produced by Codex
// CLI. Every line deserializes into codexRawLine; the payload shape
// depends on the line type.

// codexRawLine is the envelope shared by every rollout line.
//
// Fields:
//   - Timestamp: when the line was written (RFC 3339)
//   - Type: line discriminator (session_meta, response_item, ...)
//   - Payload: type-specific body, decoded lazily
type codexRawLine struct {
	Timestamp time.Time       `json:"timestamp"`
	Type      string          `json:"type"`
	Payload   json.RawMessage `json:"payload"`
}

// codexRawSessionMeta is the payload of a session_meta line.
//
// Fields:
//   - ID: session identifier (newer releases)
//   - SessionID: session identifier (older releases; fallback)
//   - Timestamp: session start time
//   - CWD: working directory the session was started in
//   - Originator: launching surface (codex_cli_rs, codex_exec, ...)
//   - CLIVersion: Codex CLI version that wrote the rollout
//   - Source: launching source; a string ("cli", "exec", ...) or
//     an object (see codexRawSource), so it is decoded lazily
//   - Git: repository state at session start, if any
type codexRawSessionMeta struct {
	ID         string          `json:"id"`
	SessionID  string          `json:"session_id"`
	Timestamp  time.Time       `json:"timestamp"`
	CWD        string          `json:"cwd"`
	Originator string          `json:"originator"`
	CLIVersion string          `json:"cli_version"`
	Source     json.RawMessage `json:"source"`
	Git        *codexRawGit    `json:"git,omitempty"`
}

// codexRawSource is the object form of session_meta.source. A
// sub-agent thread (a spawned or review thread, for example) carries
// a `subagent` key.
//
// Fields:
//   - Subagent: sub-agent kind; nil for any other source
type codexRawSource struct {
	Subagent json.RawMessage `json:"subagent"`
}

// codexRawGit is the git block inside session_meta.
//
// Fields:
//   - Branch: checked-out branch
//   - CommitHash: HEAD commit
//   - RepositoryURL: origin remote URL
type codexRawGit struct {
	Branch        string `json:"branch"`
	CommitHash    string `json:"commit_hash"`
	RepositoryURL string `json:"repository_url"`
}

// codexRawTurnContext is the payload of a turn_context line.
//
// Fields:
//   - Model: model slug used for the turn
//   - CWD: working directory for the turn
type codexRawTurnContext struct {
	Model string `json:"model"`
	CWD   string `json:"cwd"`
}

// codexRawItem is the payload of a response_item line.
//
// The Type field discriminates between message, function_call,
// function_call_output, custom_tool_call, custom_tool_call_output,
// local_shell_call, and reasoning items. Only the fields relevant
// to the item type are populated.
//
// Fields:
//   - Type: item discriminator
//   - ID: item identifier
//   - Role: message role (user, assistant, developer)
//   - Content: message content parts (for message items)
//   - Name: tool name (for function_call / custom_tool_call)
//   - Arguments: JSON-encoded arguments (for function_call)
//   - Input: free-form input (for custom_tool_call)
//   - Action: shell action object (for local_shell_call)
//   - CallID: correlates a call with its output
//   - Output: tool output; a string or an array of content parts
type codexRawItem struct {
	Type      string          `json:"type"`
	ID        string          `json:"id,omitempty"`
	Role      string          `json:"role,omitempty"`
	Content   []codexRawPart  `json:"content,omitempty"`
	Name      string          `json:"name,omitempty"`
	Arguments string          `json:"arguments,omitempty"`
	Input     string          `json:"input,omitempty"`
	Action    json.RawMessage `json:"action,omitempty"`
	CallID    string          `json:"call_id,omitempty"`
	Output    json.RawMessage `json:"output,omitempty"`
}

// codexRawPart is a single content part inside a message or a
// tool output.
//
// Fields:
//   - Type: part discriminator (input_text, output_text)
//   - Text: the part text
type codexRawPart struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// codexRawEvent is the payload of an event_msg line.
//
// Only token_count and item_completed events are consumed; Info and
// Item are nil for other event types.
//
// Fields:
//   - Type: event discriminator
//   - Info: token usage block (token_count only)
//   - Item: completed item summary (item_completed only)
type codexRawEvent struct {
	Type string             `json:"type"`
	Info *codexRawTokenInfo `json:"info,omitempty"`
	Item *codexRawEventItem `json:"item,omitempty"`
}

// codexRawEventItem is the completed item inside an item_completed
// event; only the error-signal and correlation fields are decoded.
//
// Fields:
//   - Type: item discriminator (e.g. CommandExecution)
//   - CallID: optional tool call correlation identifier
//   - ExitCode: command exit status, when the item is a command
type codexRawEventItem struct {
	Type     string `json:"type"`
	CallID   string `json:"call_id,omitempty"`
	ExitCode *int   `json:"exit_code,omitempty"`
}

// codexRawTokenInfo is the info block of a token_count event.
//
// Fields:
//   - TotalTokenUsage: cumulative usage for the whole session
type codexRawTokenInfo struct {
	TotalTokenUsage codexRawTokenUsage `json:"total_token_usage"`
}

// codexRawTokenUsage is a token usage record.
//
// Fields:
//   - InputTokens: prompt tokens (includes cached)
//   - CachedInputTokens: prompt tokens served from cache
//   - OutputTokens: completion tokens (includes reasoning)
type codexRawTokenUsage struct {
	InputTokens       int `json:"input_tokens"`
	CachedInputTokens int `json:"cached_input_tokens"`
	OutputTokens      int `json:"output_tokens"`
}

// Agy parses Antigravity session transcript JSONL files.
//
// Antigravity stores sessions as JSONL files in
// ~/.gemini/antigravity-cli/brain/<conversation-id>/
// .system_generated/logs/transcript.jsonl
// with workspace mapping in history.jsonl.
//
// Fields:
//   - mu: guards history
//   - history: decoded history.jsonl, reused across transcripts
type Agy struct {
	mu      sync.Mutex
	history agyHistoryIndex
}

// agyHistoryIndex is one decoded history.jsonl. The path, size and
// modification time identify the file version it was built from.
//
// Fields:
//   - path: history.jsonl the index was built from
//   - size: file size when decoded
//   - modTime: file modification time when decoded
//   - workspaces: conversation ID to its last recorded workspace
type agyHistoryIndex struct {
	path       string
	size       int64
	modTime    time.Time
	workspaces map[string]string
}

// agyRawStep represents a single step in an Antigravity transcript JSONL.
//
// Fields:
//   - StepIndex: ordinal step index in the session
//   - Source: step origin (USER_EXPLICIT, MODEL, SYSTEM, or SYSTEM_SDK
//     for hook-injected steps); only USER_EXPLICIT is user prose
//   - Type: step discriminator (USER_INPUT, PLANNER_RESPONSE, GENERIC,
//     SYSTEM_MESSAGE)
//   - Status: step execution status
//   - CreatedAt: when the step occurred
//   - Content: step prose or textual content
//   - Thinking: model chain-of-thought reasoning text
//   - ToolCalls: tool invocations executed in this step
//   - InputTokens: prompt tokens for this step
//   - CacheReadTokens: cached prompt tokens read
//   - OutputTokens: generated tokens for this step
type agyRawStep struct {
	StepIndex       int              `json:"step_index"`
	Source          string           `json:"source"`
	Type            string           `json:"type"`
	Status          string           `json:"status"`
	CreatedAt       time.Time        `json:"created_at"`
	Content         string           `json:"content"`
	Thinking        string           `json:"thinking"`
	ToolCalls       []agyRawToolCall `json:"tool_calls"`
	InputTokens     int              `json:"input_tokens"`
	CacheReadTokens int              `json:"cache_read_tokens"`
	OutputTokens    int              `json:"output_tokens"`
}

// agyRawToolCall represents a tool invocation inside an Antigravity step.
//
// Fields:
//   - Name: tool name (e.g. "run_command", "edit_file", "read_file")
//   - Args: raw JSON parameters passed to the tool
type agyRawToolCall struct {
	Name string          `json:"name"`
	Args json.RawMessage `json:"args"`
}

// agyRawHistory represents a record in Antigravity's history.jsonl, the
// CLI's prompt history: one record per prompt typed in an interactive
// session. Records also carry display, timestamp and an optional type,
// which the parser ignores. There is no title.
//
// Fields:
//   - ConversationID: conversation identifier (the brain/<id> directory
//     name); absent on some records
//   - Workspace: workspace root as a plain absolute path
type agyRawHistory struct {
	ConversationID string `json:"conversationId"`
	Workspace      string `json:"workspace"`
}

// codexOutputEnvelope decodes exit-status fields from a JSON-encoded
// Codex tool output string.
//
// Fields:
//   - Output: inner plain-text output payload, when present
//   - ExitCode: top-level command exit status, when present
//   - Metadata: nested execution metadata carrying exit_code
type codexOutputEnvelope struct {
	Output   string               `json:"output,omitempty"`
	ExitCode *int                 `json:"exit_code,omitempty"`
	Metadata *codexOutputMetadata `json:"metadata,omitempty"`
}

// codexOutputMetadata is the metadata block inside a JSON-encoded
// Codex shell tool output.
//
// Fields:
//   - ExitCode: command exit status
type codexOutputMetadata struct {
	ExitCode *int `json:"exit_code,omitempty"`
}

// codexParseState holds per-file correlation state while folding a
// Codex rollout into a Session, keeping Codex itself stateless.
//
// Fields:
//   - openCalls: tool calls awaiting their output item
//   - unboundResults: recent tool results awaiting a trailing event
//   - pendingExitSeen: true when an exit event arrived before its call
//   - pendingExitFailed: whether the pre-call exit event was non-zero
type codexParseState struct {
	openCalls         []codexOpenCall
	unboundResults    []codexResultRef
	pendingExitSeen   bool
	pendingExitFailed bool
}

// codexOpenCall tracks an in-flight tool invocation that has not yet
// produced its output item.
//
// Fields:
//   - callID: CallID from the tool-call response_item
//   - command: true when the tool can emit a CommandExecution event
//   - exitSeen: true once a CommandExecution event bound to this call
//   - exitFailed: true when the bound exit code was non-zero
type codexOpenCall struct {
	callID     string
	command    bool
	exitSeen   bool
	exitFailed bool
}

// codexResultRef locates a ToolResult already appended to Session
// messages so a trailing item_completed event can update IsError.
//
// Fields:
//   - msgIdx: index into Session.Messages
//   - resultIdx: index into Message.ToolResults
//   - callID: CallID of the tool result
type codexResultRef struct {
	msgIdx    int
	resultIdx int
	callID    string
}

// FreeHand parses Microsoft FreeHand session transcripts.
//
// FreeHand stores one session per directory under
// `$FREEHAND_HOME/sessions/<id>/` (default `~/.freehand/sessions/`):
// `log/journal.jsonl` carries append-only session events paired with
// `session.json`, `config.json`, `.state/meta.json`, and external
// command outputs under `log/outputs/`.
type FreeHand struct{}

// freehandRawEvent represents a single JSONL line from FreeHand's
// `log/journal.jsonl`.
//
// Fields:
//   - Kind: event discriminator (user, assistant, tool_call, ...)
//   - TS: Unix epoch timestamp in seconds (fractional)
//   - Text: prose or reasoning text
//   - Queued: true for queued user messages injected mid-turn
//   - ContextOnly: true for injected context-only user turns
//   - Tool: tool name (bash, apply_patch, finish, ...)
//   - Args: tool arguments as a JSON-encoded object string
//   - Output: path to tool output file under log/outputs/
//   - ExitCode: command exit code (nil when absent)
//   - DurationS: command execution duration in seconds
//   - Killed: true when command timed out and was killed
//   - Error: error description (tool_error or transcript_revert)
//   - Status: terminal turn status (e.g. "error" on turn_end)
//   - Summary: terminal turn summary or error text on turn_end
//   - Users: count of user turns kept by a rewind event
//   - Model: model slug reported by model_call
//   - InputTokens: prompt tokens reported by model_call
//   - OutputTokens: completion tokens reported by model_call
//   - When: timing label (e.g. "between turns" for user edits)
//   - ItemsBefore: transcript item count before an edit
//   - ItemsAfter: transcript item count after an edit
//   - TokensBefore: transcript token count before an edit
//   - TokensAfterEst: estimated transcript token count after an edit
//     (nil when the writer had no estimate)
type freehandRawEvent struct {
	Kind           string          `json:"kind"`
	TS             float64         `json:"ts"`
	Text           string          `json:"text,omitempty"`
	Queued         bool            `json:"queued,omitempty"`
	ContextOnly    bool            `json:"context_only,omitempty"`
	Tool           string          `json:"tool,omitempty"`
	Args           json.RawMessage `json:"args,omitempty"`
	Output         string          `json:"output,omitempty"`
	ExitCode       *int            `json:"exit_code,omitempty"`
	DurationS      float64         `json:"duration_s,omitempty"`
	Killed         bool            `json:"killed,omitempty"`
	Error          string          `json:"error,omitempty"`
	Status         string          `json:"status,omitempty"`
	Summary        string          `json:"summary,omitempty"`
	Users          int             `json:"users,omitempty"`
	Model          string          `json:"model,omitempty"`
	InputTokens    int             `json:"input_tokens,omitempty"`
	OutputTokens   int             `json:"output_tokens,omitempty"`
	When           string          `json:"when,omitempty"`
	ItemsBefore    int             `json:"items_before,omitempty"`
	ItemsAfter     int             `json:"items_after,omitempty"`
	TokensBefore   int             `json:"tokens_before,omitempty"`
	TokensAfterEst *int            `json:"tokens_after_est,omitempty"`
}

// freehandRawSession represents FreeHand's per-session `session.json`.
//
// Fields:
//   - Title: human-readable session title (including "(branch)" forks)
//   - Project: canonical repository root (preferred over CWD)
//   - CWD: working directory (may be a temporary worktree path)
//   - Created: creation timestamp (+0300 or RFC 3339)
//   - Worktree: optional git worktree metadata
type freehandRawSession struct {
	Title    string               `json:"title,omitempty"`
	Project  string               `json:"project,omitempty"`
	CWD      string               `json:"cwd,omitempty"`
	Created  string               `json:"created,omitempty"`
	Worktree *freehandRawWorktree `json:"worktree,omitempty"`
}

// freehandRawWorktree holds git worktree details from `session.json`.
//
// Fields:
//   - Branch: active git branch name in the worktree
type freehandRawWorktree struct {
	Branch string `json:"branch,omitempty"`
}

// freehandRawConfig represents FreeHand's per-session `config.json`.
//
// Fields:
//   - Model: configured model identifier
type freehandRawConfig struct {
	Model string `json:"model,omitempty"`
}

// freehandRawMeta represents FreeHand's `.state/meta.json` usage file.
//
// Fields:
//   - InputTokens: cumulative prompt tokens for the session
//   - OutputTokens: cumulative completion tokens for the session
type freehandRawMeta struct {
	InputTokens  int `json:"input_tokens,omitempty"`
	OutputTokens int `json:"output_tokens,omitempty"`
}

// freehandPendingCall tracks an open tool_call awaiting its matching
// tool_result, tool_error, or interrupt event.
//
// Fields:
//   - id: synthetic call correlation ID
//   - tool: tool name invoked
//   - bashCmd: extracted shell command for bash header stripping
type freehandPendingCall struct {
	id      string
	tool    string
	bashCmd string
}

// freehandBuildState holds mutable replay state during Pass 2 of
// FreeHand session reconstruction.
//
// Fields:
//   - sess: session entity under construction
//   - sessionDir: root session directory for safe log/outputs/ reads
//   - seq: monotonic counter for synthetic tool call IDs
//   - pending: open tool call awaiting its result
//   - pendingThinking: accumulated reasoning text for the next reply
//   - pendingThinkingTS: timestamp of the first pending reasoning line
//   - firstTS: earliest event timestamp observed
//   - lastTS: latest event timestamp observed
//   - fallbackIn: summed model_call input tokens
//   - fallbackOut: summed model_call output tokens
type freehandBuildState struct {
	sess              *entity.Session
	sessionDir        string
	seq               int
	pending           *freehandPendingCall
	pendingThinking   string
	pendingThinkingTS time.Time
	firstTS           time.Time
	lastTS            time.Time
	fallbackIn        int
	fallbackOut       int
}
