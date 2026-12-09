//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package entity

import "encoding/json"

// HookInput represents the JSON payload that hook runners (Claude Code,
// Codex, and Antigravity) send to hook commands via stdin.
//
// Fields:
//   - SessionID: Session identifier (normalized across tools)
//   - SessionIDCamel: Session identifier under the camelCase key that
//     GitHub Copilot CLI's camelCase hook events send; session.ReadInput
//     copies it into SessionID when session_id is absent
//   - ToolInput: Tool-specific fields from the invocation
//   - Prompt: Raw prompt text (normalized across tools)
//   - ToolName: Tool name from the invocation (e.g. "Bash", "run_command")
//   - CWD: Working directory from the hook payload; for Antigravity,
//     the agent's working directory as a plain absolute path
//   - ConversationID: Antigravity conversation identifier
//   - WorkspacePaths: Antigravity workspace roots as plain absolute
//     paths, not file:// URIs
//   - TranscriptPath: Antigravity transcript JSONL path
//   - ModelName: Antigravity model name
//   - LastUserInput: Antigravity user input text
//   - ToolCall: Antigravity tool call payload
//   - ToolError: Antigravity error string from failed tool execution
//   - InvocationNum: Antigravity model-call index within the turn
//     (PreInvocation/PostInvocation; omitted when zero)
//   - HookEventName: Antigravity event that fired the hook; it selects
//     the shape of the hook response
//   - ToolArgs: Raw tool arguments of a GitHub Copilot CLI camelCase
//     tool event (preToolUse, postToolUse), which sends toolArgs where
//     Claude Code sends tool_input; session.ReadInput reads the command
//     out of it when tool_input has none
type HookInput struct {
	SessionID      string          `json:"session_id"`
	SessionIDCamel string          `json:"sessionId"`
	ToolInput      ToolInput       `json:"tool_input"`
	Prompt         string          `json:"prompt"`
	ToolName       string          `json:"tool_name,omitempty"`
	CWD            string          `json:"cwd,omitempty"`
	ConversationID string          `json:"conversationId,omitempty"`
	WorkspacePaths []string        `json:"workspacePaths,omitempty"`
	TranscriptPath string          `json:"transcriptPath,omitempty"`
	ModelName      string          `json:"modelName,omitempty"`
	LastUserInput  string          `json:"lastUserInput,omitempty"`
	ToolCall       AgyToolCall     `json:"toolCall,omitempty"`
	ToolError      string          `json:"error,omitempty"`
	InvocationNum  int             `json:"invocationNum,omitempty"`
	HookEventName  string          `json:"hookEventName,omitempty"`
	ToolArgs       json.RawMessage `json:"toolArgs"`
}

// ToolInput contains the tool-specific fields from a hook invocation.
// For shell hooks, Command holds the shell command. For file hooks,
// FilePath holds the target path.
type ToolInput struct {
	Command  string `json:"command"`
	FilePath string `json:"file_path,omitempty"`
}

// AgyToolCall represents an Antigravity tool invocation envelope.
//
// Fields:
//   - Name: Tool name (e.g. "run_command", "edit_file", "write_file")
//   - Args: Arguments passed to the tool
type AgyToolCall struct {
	Name string      `json:"name"`
	Args AgyToolArgs `json:"args"`
}

// AgyToolArgs represents arguments passed to Antigravity tools.
//
// Fields:
//   - CommandLine: Shell command for run_command
//   - Path: File path for file tools
//   - FilePath: Alternative file path argument
//   - Command: Alternative command argument
type AgyToolArgs struct {
	CommandLine string `json:"CommandLine,omitempty"`
	Path        string `json:"Path,omitempty"`
	FilePath    string `json:"file_path,omitempty"`
	Command     string `json:"command,omitempty"`
}

// BlockResponse is the JSON output for blocked commands.
//
// Fields:
//   - Decision: "block" or "allow"
//   - Reason: Human-readable explanation
type BlockResponse struct {
	Decision string `json:"decision"`
	Reason   string `json:"reason"`
}

// PermissionResponse is the JSON output that denies a tool call in
// GitHub Copilot CLI, whose preToolUse reads these keys and not the
// ones of [BlockResponse].
//
// Fields:
//   - Decision: "deny"
//   - Reason: Human-readable explanation, shown to the agent
type PermissionResponse struct {
	Decision string `json:"permissionDecision"`
	Reason   string `json:"permissionDecisionReason"`
}

// Stats holds the fields written to the per-session stats JSONL file.
//
// Fields:
//   - Timestamp: ISO 8601 timestamp
//   - Prompt: Prompt counter within the session
//   - Tokens: Total token count at this point
//   - Pct: Percentage of context window used
//   - WindowSize: Context window size in tokens
//   - Model: Model ID (omitted if unknown)
//   - Event: Event type that triggered this entry
type Stats struct {
	Timestamp  string `json:"ts"`
	Prompt     int    `json:"prompt"`
	Tokens     int    `json:"tokens"`
	Pct        int    `json:"pct"`
	WindowSize int    `json:"window"`
	Model      string `json:"model,omitempty"`
	Event      string `json:"event"`
}

// TokenInfo holds token usage and model information extracted from a
// session's JSONL file.
//
// Fields:
//   - Tokens: Total input tokens (input + cache_creation + cache_read)
//   - Model: Model ID from the last assistant message, or ""
type TokenInfo struct {
	Tokens int    // Total input tokens (input + cache_creation + cache_read)
	Model  string // Model ID from the last assistant message, or ""
}
