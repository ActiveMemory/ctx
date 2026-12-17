//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package parser

import (
	"encoding/json"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	cfgCodex "github.com/ActiveMemory/ctx/internal/config/codex"
	"github.com/ActiveMemory/ctx/internal/config/regex"
	"github.com/ActiveMemory/ctx/internal/config/session"
	"github.com/ActiveMemory/ctx/internal/config/token"
	"github.com/ActiveMemory/ctx/internal/entity"
)

// applyLine folds one rollout line into the session under
// construction.
//
// Parameters:
//   - s: session being built
//   - state: per-file command correlation state
//   - raw: decoded line envelope
//
// Returns:
//   - bool: true if the line is the rollout's own session_meta and
//     names a sub-agent thread, so the rollout yields no session
func (p *Codex) applyLine(
	s *entity.Session, state *codexParseState, raw codexRawLine,
) bool {
	switch raw.Type {
	case cfgCodex.LineTypeSessionMeta:
		if p.applyMeta(s, raw.Payload) {
			return true
		}
	case cfgCodex.LineTypeTurnContext:
		*state = codexParseState{}
		var tc codexRawTurnContext
		if unmarshalErr := json.Unmarshal(
			raw.Payload, &tc,
		); unmarshalErr == nil && tc.Model != "" {
			s.Model = tc.Model
		}
	case cfgCodex.LineTypeEventMsg:
		p.applyEvent(s, state, raw.Payload)
	case cfgCodex.LineTypeResponseItem:
		p.applyResponseItem(s, state, raw)
	}

	if raw.Timestamp.IsZero() {
		return false
	}
	if s.StartTime.IsZero() {
		s.StartTime = raw.Timestamp
	}
	s.EndTime = raw.Timestamp
	return false
}

// applyMeta seeds session identity and context from a session_meta
// payload. Only the first meta that names a session applies: a
// forked or sub-agent rollout writes its own meta first, then copies
// the parent's history, the parent's meta included, so a later meta
// describes another session.
//
// Parameters:
//   - s: session being built
//   - payload: raw session_meta payload
//
// Returns:
//   - bool: true if this first meta names a sub-agent thread
func (p *Codex) applyMeta(s *entity.Session, payload json.RawMessage) bool {
	if s.ID != "" {
		return false
	}
	var meta codexRawSessionMeta
	if unmarshalErr := json.Unmarshal(payload, &meta); unmarshalErr != nil {
		return false
	}
	if isCodexSubagentSource(meta.Source) {
		return true
	}

	s.ID = codexSessionID(meta)
	s.CWD = meta.CWD
	if meta.CWD != "" {
		s.Project = filepath.Base(meta.CWD)
	}
	s.Entrypoint = meta.Originator
	if meta.Git != nil {
		s.GitBranch = meta.Git.Branch
	}
	if !meta.Timestamp.IsZero() {
		s.StartTime = meta.Timestamp
	}
	return false
}

// applyEvent folds an event_msg payload into the session. Cumulative
// token_count events overwrite usage totals, and item_completed
// CommandExecution events propagate exit-code error state to both the
// session and the matching ToolResult.
//
// Parameters:
//   - s: session being built
//   - state: per-file command correlation state
//   - payload: raw event_msg payload
func (p *Codex) applyEvent(
	s *entity.Session, state *codexParseState, payload json.RawMessage,
) {
	var ev codexRawEvent
	if unmarshalErr := json.Unmarshal(payload, &ev); unmarshalErr != nil {
		return
	}
	switch ev.Type {
	case cfgCodex.EventTokenCount:
		if ev.Info == nil {
			return
		}
		// input_tokens is cumulative AND includes cached prompt
		// tokens; subtract the cache so totals are comparable
		// with the Claude parser's TotalTokensIn.
		in := ev.Info.TotalTokenUsage.InputTokens -
			ev.Info.TotalTokenUsage.CachedInputTokens
		if in < 0 {
			in = 0
		}
		s.TotalTokensIn = in
		s.TotalTokensOut = ev.Info.TotalTokenUsage.OutputTokens
	case cfgCodex.EventItemCompleted:
		if ev.Item == nil ||
			ev.Item.Type != cfgCodex.ItemCommandExecution ||
			ev.Item.ExitCode == nil {
			return
		}
		failed := *ev.Item.ExitCode != 0
		if failed {
			s.HasErrors = true
		}
		codexRecordExit(s, state, ev.Item.CallID, failed)
	}
}

// applyResponseItem converts a response_item line, correlates tool
// calls and outputs with CommandExecution exit events, and appends
// any resulting message to the session.
//
// Parameters:
//   - s: session being built
//   - state: per-file command correlation state
//   - raw: decoded line envelope whose payload is a response item
func (p *Codex) applyResponseItem(
	s *entity.Session, state *codexParseState, raw codexRawLine,
) {
	var item codexRawItem
	if unmarshalErr := json.Unmarshal(
		raw.Payload, &item,
	); unmarshalErr != nil {
		return
	}

	msg := p.convertDecodedItem(raw.Timestamp, item)
	switch item.Type {
	case cfgCodex.ItemTypeMessage:
		if msg != nil {
			*state = codexParseState{}
			p.appendMessage(s, msg)
		}
	case cfgCodex.ItemTypeFunctionCall,
		cfgCodex.ItemTypeCustomToolCall,
		cfgCodex.ItemTypeLocalShellCall:
		codexTrackOpenCall(state, item)
		p.appendMessage(s, msg)
	case cfgCodex.ItemTypeFunctionCallOutput,
		cfgCodex.ItemTypeCustomToolCallOutput:
		exitFailed, bound, command := codexConsumeOpenCall(
			state, item.CallID,
		)
		if exitFailed && msg != nil && len(msg.ToolResults) > 0 {
			msg.ToolResults[0].IsError = true
		}
		p.appendMessage(s, msg)
		if command && !bound && msg != nil && len(msg.ToolResults) > 0 {
			state.unboundResults = append(
				state.unboundResults,
				codexResultRef{
					msgIdx:    len(s.Messages) - 1,
					resultIdx: 0,
					callID:    item.CallID,
				},
			)
		}
	default:
		p.appendMessage(s, msg)
	}
}

// codexCommandCall reports whether a tool-call response_item can
// correspond to an item_completed CommandExecution event.
//
// Parameters:
//   - item: decoded tool-call response_item
//
// Returns:
//   - bool: false for non-command tools (apply_patch, update_plan)
func codexCommandCall(item codexRawItem) bool {
	if item.Type == cfgCodex.ItemTypeLocalShellCall {
		return true
	}
	return item.Name != cfgCodex.ToolApplyPatch &&
		item.Name != cfgCodex.ToolUpdatePlan
}

// codexTrackOpenCall records an in-flight tool call in state and
// attaches any pre-arriving CommandExecution exit status.
//
// Parameters:
//   - state: per-file command correlation state
//   - item: decoded tool-call response_item
func codexTrackOpenCall(state *codexParseState, item codexRawItem) {
	if len(state.openCalls) == 0 {
		state.unboundResults = nil
	}
	oc := codexOpenCall{
		callID:  item.CallID,
		command: codexCommandCall(item),
	}
	if oc.command && state.pendingExitSeen {
		oc.exitSeen = true
		oc.exitFailed = state.pendingExitFailed
		state.pendingExitSeen = false
		state.pendingExitFailed = false
	}
	state.openCalls = append(state.openCalls, oc)
}

// codexConsumeOpenCall removes and returns the correlation state for
// a completed tool call output.
//
// Parameters:
//   - state: per-file command correlation state
//   - callID: CallID on the tool output item
//
// Returns:
//   - bool: true when a bound CommandExecution exited non-zero
//   - bool: true when a CommandExecution already bound before output
//   - bool: true when the tool output may bind a trailing event
func codexConsumeOpenCall(
	state *codexParseState, callID string,
) (bool, bool, bool) {
	idx := -1
	if callID != "" {
		for i, oc := range state.openCalls {
			if oc.callID == callID {
				idx = i
				break
			}
		}
	} else if len(state.openCalls) > 0 {
		idx = 0
	}

	if idx >= 0 {
		oc := state.openCalls[idx]
		state.openCalls = append(
			state.openCalls[:idx], state.openCalls[idx+1:]...,
		)
		return oc.exitFailed, oc.exitSeen, oc.command
	}

	if state.pendingExitSeen {
		failed := state.pendingExitFailed
		state.pendingExitSeen = false
		state.pendingExitFailed = false
		return failed, true, true
	}

	return false, false, true
}

// codexRecordExit binds a CommandExecution exit status to a matching
// in-flight tool call, a just-emitted ToolResult, or pending state.
//
// Parameters:
//   - s: session being built
//   - state: per-file command correlation state
//   - callID: optional CallID on the event item
//   - failed: true when exit_code is non-zero
func codexRecordExit(
	s *entity.Session,
	state *codexParseState,
	callID string,
	failed bool,
) {
	if callID != "" {
		for i := range state.openCalls {
			if state.openCalls[i].callID == callID {
				state.openCalls[i].exitSeen = true
				state.openCalls[i].exitFailed =
					state.openCalls[i].exitFailed || failed
				return
			}
		}
		for i, ref := range state.unboundResults {
			if ref.callID == callID {
				if failed {
					s.Messages[ref.msgIdx].
						ToolResults[ref.resultIdx].IsError = true
				}
				state.unboundResults = append(
					state.unboundResults[:i],
					state.unboundResults[i+1:]...,
				)
				return
			}
		}
	}

	lastCmd := -1
	for i := range state.openCalls {
		if !state.openCalls[i].command {
			continue
		}
		lastCmd = i
		if !state.openCalls[i].exitSeen {
			state.openCalls[i].exitSeen = true
			state.openCalls[i].exitFailed = failed
			return
		}
	}
	if lastCmd >= 0 {
		state.openCalls[lastCmd].exitFailed =
			state.openCalls[lastCmd].exitFailed || failed
		return
	}

	if len(state.unboundResults) > 0 {
		ref := state.unboundResults[0]
		state.unboundResults = state.unboundResults[1:]
		if failed {
			s.Messages[ref.msgIdx].
				ToolResults[ref.resultIdx].IsError = true
		}
		return
	}

	state.pendingExitSeen = true
	state.pendingExitFailed = failed
}

// appendMessage adds a converted message to the session, propagates
// any ToolResult errors to Session.HasErrors, and sets FirstUserMsg
// for the first text-bearing user message. TurnCount and the prose
// gate are computed after the scan (see ParseFile) so TurnCount
// matches the Claude parser's semantics.
//
// Parameters:
//   - s: session being built
//   - msg: converted message, or nil to skip
func (p *Codex) appendMessage(s *entity.Session, msg *entity.Message) {
	if msg == nil {
		return
	}
	for _, tr := range msg.ToolResults {
		if tr.IsError {
			s.HasErrors = true
		}
	}
	s.Messages = append(s.Messages, *msg)

	if !msg.BelongsToUser() || msg.Text == "" {
		return
	}
	if s.FirstUserMsg == "" {
		preview := msg.Text
		if len(preview) > session.PreviewMaxLen {
			preview = truncateRunes(
				preview, session.PreviewMaxLen,
			) + token.Ellipsis
		}
		s.FirstUserMsg = preview
	}
}

// truncateRunes cuts a string at the last rune boundary at or
// before max bytes, so previews never end in a split rune.
//
// Parameters:
//   - s: string to truncate
//   - max: maximum byte length
//
// Returns:
//   - string: prefix ending on a rune boundary
func truncateRunes(s string, max int) string {
	if len(s) <= max {
		return s
	}
	cut := 0
	for i := range s {
		if i > max {
			break
		}
		cut = i
	}
	return s[:cut]
}

// convertItem converts a response_item line to a Message.
//
// Parameters:
//   - raw: decoded line envelope whose payload is a response item
//
// Returns:
//   - *entity.Message: the message, or nil if the item carries none
func (p *Codex) convertItem(raw codexRawLine) *entity.Message {
	var item codexRawItem
	if unmarshalErr := json.Unmarshal(
		raw.Payload, &item,
	); unmarshalErr != nil {
		return nil
	}
	return p.convertDecodedItem(raw.Timestamp, item)
}

// convertDecodedItem converts an already-unmarshaled response_item
// payload into a normalized Message.
//
// Parameters:
//   - ts: line timestamp
//   - item: decoded response_item payload
//
// Returns:
//   - *entity.Message: the message, or nil if the item carries none
func (p *Codex) convertDecodedItem(
	ts time.Time, item codexRawItem,
) *entity.Message {
	switch item.Type {
	case cfgCodex.ItemTypeMessage:
		return p.convertMessage(ts, item)
	case cfgCodex.ItemTypeFunctionCall:
		return codexToolUse(ts, item, item.Name, item.Arguments)
	case cfgCodex.ItemTypeCustomToolCall:
		return codexToolUse(ts, item, item.Name, item.Input)
	case cfgCodex.ItemTypeLocalShellCall:
		return codexToolUse(ts, item, item.Type, string(item.Action))
	case cfgCodex.ItemTypeFunctionCallOutput,
		cfgCodex.ItemTypeCustomToolCallOutput:
		content := codexOutputText(item.Output)
		return &entity.Message{
			ID:        item.ID,
			Timestamp: ts,
			Role:      cfgCodex.RoleUser,
			ToolResults: []entity.ToolResult{{
				ToolUseID: item.CallID,
				Content:   content,
				IsError:   codexFailedOutput(content),
			}},
		}
	default:
		return nil
	}
}

// convertMessage converts a message item to a user or assistant
// Message. Developer messages and user items made only of
// Codex-injected parts yield nil.
//
// Parameters:
//   - ts: line timestamp
//   - item: decoded message item
//
// Returns:
//   - *entity.Message: the message, or nil if nothing remains
func (p *Codex) convertMessage(
	ts time.Time, item codexRawItem,
) *entity.Message {
	var text string
	switch item.Role {
	case cfgCodex.RoleUser:
		text = codexJoinParts(item.Content, cfgCodex.ContentInputText, true)
	case cfgCodex.RoleAssistant:
		text = codexJoinParts(
			item.Content, cfgCodex.ContentOutputText, false,
		)
	default:
		return nil
	}
	if text == "" {
		return nil
	}
	return &entity.Message{
		ID:        item.ID,
		Timestamp: ts,
		Role:      item.Role,
		Text:      text,
	}
}

// codexToolUse builds the assistant message that represents a tool
// invocation, mirroring how Claude Code tool_use blocks are shaped.
//
// Parameters:
//   - ts: line timestamp
//   - item: decoded call item (for ID and call_id)
//   - name: tool name
//   - input: tool input as written in the rollout
//
// Returns:
//   - *entity.Message: assistant message with a single ToolUse
func codexToolUse(
	ts time.Time, item codexRawItem, name, input string,
) *entity.Message {
	return &entity.Message{
		ID:        item.ID,
		Timestamp: ts,
		Role:      cfgCodex.RoleAssistant,
		ToolUses: []entity.ToolUse{{
			ID:    item.CallID,
			Name:  name,
			Input: input,
		}},
	}
}

// codexJoinParts concatenates the text of content parts of the
// given type. When dropInjected is set, parts that open with one of
// the Codex-injected tags are omitted.
//
// Parameters:
//   - parts: content parts of a message
//   - partType: content type to keep (input_text or output_text)
//   - dropInjected: filter Codex-injected parts
//
// Returns:
//   - string: the joined text, empty if no part survives
func codexJoinParts(
	parts []codexRawPart, partType string, dropInjected bool,
) string {
	var kept []string
	for _, part := range parts {
		if part.Type != partType {
			continue
		}
		if dropInjected && codexInjected(part.Text) {
			continue
		}
		kept = append(kept, part.Text)
	}
	return strings.Join(kept, token.NewlineLF)
}

// codexInjected reports whether a user content part is one Codex
// injects itself (environment, instructions, permissions).
//
// Parameters:
//   - text: the part text
//
// Returns:
//   - bool: true if the trimmed text opens with an injected tag
func codexInjected(text string) bool {
	trimmed := strings.TrimSpace(text)
	for _, prefix := range cfgCodex.InjectedUserPrefixes {
		if strings.HasPrefix(trimmed, prefix) {
			return true
		}
	}
	return false
}

// codexOutputText decodes a tool output, which Codex writes either
// as a plain string or as an array of content parts.
//
// Parameters:
//   - output: raw output JSON
//
// Returns:
//   - string: the output text (raw bytes when neither shape decodes)
func codexOutputText(output json.RawMessage) string {
	if len(output) == 0 {
		return ""
	}

	var plain string
	if strErr := json.Unmarshal(output, &plain); strErr == nil {
		return plain
	}

	var parts []codexRawPart
	if partsErr := json.Unmarshal(output, &parts); partsErr == nil {
		var joined strings.Builder
		for _, part := range parts {
			joined.WriteString(part.Text)
		}
		return joined.String()
	}

	return string(output)
}

// isCodexSubagentSource reports whether a session_meta source field is
// an object carrying a subagent key (a spawned or review thread).
//
// Parameters:
//   - raw: raw JSON bytes of session_meta.source
//
// Returns:
//   - bool: true if the source marks a Codex sub-agent thread
func isCodexSubagentSource(raw json.RawMessage) bool {
	var src codexRawSource
	return json.Unmarshal(raw, &src) == nil && src.Subagent != nil
}

// codexFailedOutput reports whether decoded tool output carries a
// non-zero command exit code, either in a JSON metadata envelope or
// in a Codex CLI plain-text status header.
//
// Parameters:
//   - text: decoded tool output text
//
// Returns:
//   - bool: true when an explicit non-zero exit code is present
func codexFailedOutput(text string) bool {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return false
	}

	if strings.HasPrefix(trimmed, cfgCodex.JSONObjectPrefix) {
		var env codexOutputEnvelope
		if jsonErr := json.Unmarshal(
			[]byte(trimmed), &env,
		); jsonErr == nil {
			if env.Metadata != nil && env.Metadata.ExitCode != nil {
				return *env.Metadata.ExitCode != 0
			}
			if env.ExitCode != nil {
				return *env.ExitCode != 0
			}
			if env.Output == "" {
				return false
			}
			text = env.Output
		}
	}

	header := codexHeaderSection(text)
	match := regex.CodexExitCode.FindStringSubmatch(header)
	if len(match) < 2 {
		return false
	}
	code, convErr := strconv.Atoi(match[1])
	if convErr != nil {
		return false
	}
	return code != 0
}

// codexHeaderSection returns the metadata preamble preceding the raw
// "Output:" body in a plain-text Codex CLI tool output, or at most
// the first cfgCodex.ExitHeaderMaxLines lines when no "Output:"
// boundary is present.
//
// Parameters:
//   - text: plain-text tool output
//
// Returns:
//   - string: preamble lines safe to scan for exit-code headers
func codexHeaderSection(text string) string {
	lfSep := token.NewlineLF +
		cfgCodex.OutputHeaderLabel +
		token.NewlineLF
	if idx := strings.Index(text, lfSep); idx >= 0 {
		return text[:idx]
	}
	crlfSep := token.NewlineCRLF +
		cfgCodex.OutputHeaderLabel +
		token.NewlineCRLF
	if idx := strings.Index(text, crlfSep); idx >= 0 {
		return text[:idx]
	}
	if strings.HasPrefix(
		text, cfgCodex.OutputHeaderLabel+token.NewlineLF,
	) || strings.HasPrefix(
		text, cfgCodex.OutputHeaderLabel+token.NewlineCRLF,
	) {
		return ""
	}
	return firstLines(text, cfgCodex.ExitHeaderMaxLines)
}

// firstLines returns at most the first limit newline-delimited lines of
// text.
//
// Parameters:
//   - text: input string
//   - limit: maximum number of leading lines to retain
//
// Returns:
//   - string: prefix containing at most limit lines
func firstLines(text string, limit int) string {
	if limit <= 0 {
		return ""
	}
	pos := 0
	for lines := 0; lines < limit; lines++ {
		idx := strings.Index(text[pos:], token.NewlineLF)
		if idx < 0 {
			return text
		}
		pos += idx + len(token.NewlineLF)
	}
	return text[:pos]
}

// codexSessionID picks the session identifier from a session_meta
// payload, preferring the newer `id` field over `session_id`.
//
// Parameters:
//   - meta: decoded session_meta payload
//
// Returns:
//   - string: the session ID, empty if neither field is set
func codexSessionID(meta codexRawSessionMeta) string {
	if meta.ID != "" {
		return meta.ID
	}
	return meta.SessionID
}
