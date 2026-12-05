//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package entity

import (
	"strings"
	"time"

	"github.com/ActiveMemory/ctx/internal/config/claude"
	"github.com/ActiveMemory/ctx/internal/config/token"
)

// Message represents a single message in a session.
//
// This is tool-agnostic - all parsers normalize to this format.
//
// Fields:
//
// Identity:
//   - ID: Unique message identifier
//   - Timestamp: When the message was created
//   - Role: Message role ("user" or "assistant")
//
// Content:
//   - Text: Main text content
//   - Thinking: Reasoning content (if available)
//   - ToolUses: Tool invocations in this message
//   - ToolResults: Results from tool invocations
//
// Envelope (Claude Code specific):
//   - PlanContent: Full plan-mode document text
//   - IsApiError: True for API error responses
//   - SourceToolAssistantUUID: Links tool result to caller
//   - ToolUseResult: CC-level tool error string
//   - Origin: Message injection source (e.g. task-notification)
//   - Injected: True for user-role records the harness wrote rather
//     than the person typed (skill or command bodies, compaction
//     summaries, task notifications)
//
// Token Usage:
//   - TokensIn: Input tokens for this message (if available)
//   - TokensOut: Output tokens for this message (if available)
type Message struct {
	ID        string    `json:"id"`
	Timestamp time.Time `json:"timestamp"`
	Role      string    `json:"role"`

	Text        string       `json:"text,omitempty"`
	Thinking    string       `json:"thinking,omitempty"`
	ToolUses    []ToolUse    `json:"tool_uses,omitempty"`
	ToolResults []ToolResult `json:"tool_results,omitempty"`

	PlanContent             string `json:"plan_content,omitempty"`
	IsApiError              bool   `json:"is_api_error,omitempty"`
	SourceToolAssistantUUID string `json:"source_tool_assistant_uuid,omitempty"`
	ToolUseResult           string `json:"tool_use_result,omitempty"`
	Origin                  string `json:"origin,omitempty"`
	Injected                bool   `json:"injected,omitempty"`

	TokensIn  int `json:"tokens_in,omitempty"`
	TokensOut int `json:"tokens_out,omitempty"`
}

// ToolUse represents a tool invocation by the assistant.
//
// Fields:
//   - ID: Unique identifier for this tool use
//   - Name: Tool name (e.g., "Bash", "Read", "Write", "Grep")
//   - Input: JSON string of input parameters passed to the tool
type ToolUse struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Input string `json:"input"`
}

// ToolResult represents the result of a tool invocation.
//
// Fields:
//   - ToolUseID: ID of the ToolUse this result corresponds to
//   - Content: The tool's output content
//   - IsError: True if the tool execution failed
type ToolResult struct {
	ToolUseID string `json:"tool_use_id"`
	Content   string `json:"content"`
	IsError   bool   `json:"is_error,omitempty"`
}

// BelongsToUser returns true if this is a user message.
//
// Returns:
//   - bool: True if Role is "user"
func (m *Message) BelongsToUser() bool {
	return m.Role == claude.RoleUser
}

// BelongsToAssistant returns true if this is an assistant message.
//
// Returns:
//   - bool: True if Role is "assistant"
func (m *Message) BelongsToAssistant() bool {
	return m.Role == claude.RoleAssistant
}

// UsesTools returns true if this message contains tool invocations.
//
// Returns:
//   - bool: True if ToolUses slice is non-empty
func (m *Message) UsesTools() bool {
	return len(m.ToolUses) > 0
}

// Preview returns a truncated preview of the message text.
//
// The cut is made at maxLen bytes; a rune split by the cut is
// dropped, so the preview stays valid UTF-8.
//
// Parameters:
//   - maxLen: Maximum length in bytes before truncation (adds "..."
//     if exceeded)
//
// Returns:
//   - string: The text, truncated with "..." suffix if longer than maxLen
func (m *Message) Preview(maxLen int) string {
	if len(m.Text) <= maxLen {
		return m.Text
	}
	return strings.ToValidUTF8(m.Text[:maxLen], "") + token.Ellipsis
}
