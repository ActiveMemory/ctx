//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package parser

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	stdpath "path"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/ActiveMemory/ctx/internal/config/claude"
	cfgFreeHand "github.com/ActiveMemory/ctx/internal/config/freehand"
	"github.com/ActiveMemory/ctx/internal/config/sanitize"
	"github.com/ActiveMemory/ctx/internal/config/session"
	cfgTime "github.com/ActiveMemory/ctx/internal/config/time"
	"github.com/ActiveMemory/ctx/internal/config/token"
	cfgWarn "github.com/ActiveMemory/ctx/internal/config/warn"
	"github.com/ActiveMemory/ctx/internal/entity"
	ctxIo "github.com/ActiveMemory/ctx/internal/io"
	logWarn "github.com/ActiveMemory/ctx/internal/log/warn"
)

// skipDir reports whether a directory encountered during
// [ScanDirectoryWithErrors] belongs to FreeHand internal storage and
// should be skipped. Implements the optional dirSkipper hook.
//
// Skips `snapshots.git` and `images` only alongside a sibling
// `session.json`, and `outputs` only inside a `log/` directory
// alongside a sibling `journal.jsonl`.
//
// Parameters:
//   - path: full directory path visited by filepath.Walk
//   - info: directory os.FileInfo
//
// Returns:
//   - bool: true when filepath.SkipDir should be returned
func (p *FreeHand) skipDir(path string, info os.FileInfo) bool {
	parent := filepath.Dir(path)
	switch info.Name() {
	case cfgFreeHand.DirSnapshotsGit, cfgFreeHand.DirImages:
		sessFile := filepath.Join(parent, cfgFreeHand.FileSessionJSON)
		_, statErr := ctxIo.SafeStat(sessFile)
		return statErr == nil
	case cfgFreeHand.DirOutputs:
		if filepath.Base(parent) != cfgFreeHand.DirLog {
			return false
		}
		journalFile := filepath.Join(parent, cfgFreeHand.FileJournalJSONL)
		_, statErr := ctxIo.SafeStat(journalFile)
		return statErr == nil
	default:
		return false
	}
}

// shortID returns the suffix after the last dash of a FreeHand session
// ID (`YYYYMMDD-HHMMSS-<hex>`), so same-day sessions get distinct
// journal filenames. IDs without a non-empty suffix are returned
// unchanged. Implements the optional shortIDer hook.
//
// Parameters:
//   - id: FreeHand session ID
//
// Returns:
//   - string: untruncated short ID source
func (p *FreeHand) shortID(id string) string {
	if idx := strings.LastIndex(id, token.Dash); idx >= 0 &&
		idx+1 < len(id) {
		return id[idx+1:]
	}
	return id
}

// freehandSessionDir resolves the session root directory for a FreeHand
// `log/journal.jsonl` path. Returns empty string when the file does not
// sit inside a `log/` directory.
//
// Parameters:
//   - journalPath: path to the journal JSONL file
//
// Returns:
//   - string: parent session directory, or empty string
func freehandSessionDir(journalPath string) string {
	logDir := filepath.Dir(journalPath)
	if filepath.Base(logDir) != cfgFreeHand.DirLog {
		return ""
	}
	return filepath.Dir(logDir)
}

// freehandKnownKind reports whether kind is a FreeHand
// `journal.jsonl` event kind the parser handles: it renders the event
// or applies it in Pass 1.
//
// Parameters:
//   - kind: decoded event kind field
//
// Returns:
//   - bool: true if kind matches a handled FreeHand event
func freehandKnownKind(kind string) bool {
	switch kind {
	case cfgFreeHand.KindUser,
		cfgFreeHand.KindAssistant,
		cfgFreeHand.KindReasoning,
		cfgFreeHand.KindToolCall,
		cfgFreeHand.KindToolResult,
		cfgFreeHand.KindToolError,
		cfgFreeHand.KindRewind,
		cfgFreeHand.KindModelCall,
		cfgFreeHand.KindTranscriptEdit,
		cfgFreeHand.KindTranscriptRevert,
		cfgFreeHand.KindInterrupt,
		cfgFreeHand.KindRefusal,
		cfgFreeHand.KindTurnEnd:
		return true
	default:
		return false
	}
}

// freehandIgnoredKind reports whether kind is an event kind FreeHand
// [cfgFreeHand.TestedVersion] writes that the parser does not render.
//
// Parameters:
//   - kind: decoded event kind field
//
// Returns:
//   - bool: true if kind is a recognized, not rendered FreeHand event
func freehandIgnoredKind(kind string) bool {
	switch kind {
	case cfgFreeHand.KindChanges,
		cfgFreeHand.KindAPISwitch,
		cfgFreeHand.KindToolResultRepair,
		cfgFreeHand.KindFinish,
		cfgFreeHand.KindProgressReminder,
		cfgFreeHand.KindImageStrip,
		cfgFreeHand.KindReasoningStrip,
		cfgFreeHand.KindInputTransformations,
		cfgFreeHand.KindCompaction,
		cfgFreeHand.KindCompactionFailed:
		return true
	default:
		return false
	}
}

// freehandWarnedKinds holds the unknown event kinds already reported
// in this process, so a kind found in many sessions warns once.
var freehandWarnedKinds sync.Map

// freehandWarnUnknownKind reports an event kind FreeHand
// [cfgFreeHand.TestedVersion] does not write, once per process.
//
// Parameters:
//   - path: journal file holding the event
//   - kind: the unrecognized event kind
func freehandWarnUnknownKind(path, kind string) {
	if _, seen := freehandWarnedKinds.LoadOrStore(kind, true); seen {
		return
	}
	logWarn.Warn(
		cfgWarn.FreeHandUnknownKind, path, kind,
		cfgFreeHand.TestedVersion,
	)
}

// freehandParseTime parses a FreeHand timestamp string, trying the
// no-colon timezone offset format (`+0300`) first and falling back to
// RFC 3339.
//
// Parameters:
//   - raw: timestamp string from session.json
//
// Returns:
//   - time.Time: parsed timestamp, or zero time if empty or unparseable
func freehandParseTime(raw string) time.Time {
	if raw == "" {
		return time.Time{}
	}
	if parsed, parseErr := time.Parse(
		cfgTime.ISO8601NoColonTZ, raw,
	); parseErr == nil {
		return parsed
	}
	if parsed, parseErr := time.Parse(time.RFC3339, raw); parseErr == nil {
		return parsed
	}
	return time.Time{}
}

// freehandEventTime converts a fractional Unix epoch second timestamp
// from `journal.jsonl` into a UTC time.Time.
//
// Parameters:
//   - ts: Unix epoch seconds (fractional)
//
// Returns:
//   - time.Time: UTC timestamp, or zero time when ts <= 0
func freehandEventTime(ts float64) time.Time {
	if ts <= 0 {
		return time.Time{}
	}
	sec, frac := math.Modf(ts)
	nsec := int64(math.Round(frac * float64(time.Second)))
	return time.Unix(int64(sec), nsec).UTC()
}

// freehandLoadMetadata populates session metadata from sibling
// `session.json`, `config.json`, and `.state/meta.json` files under
// sessDir. Missing or malformed files are silently tolerated.
//
// The raw `session.json` title is stored in s.Slug for
// [FreeHand.ParseFile] to slugify. The `session.json` id is not read:
// the ID is the session directory name, as FreeHand itself reports it.
//
// Parameters:
//   - s: session entity to populate
//   - sessDir: session root directory (no-op when empty)
func freehandLoadMetadata(s *entity.Session, sessDir string) {
	if sessDir == "" {
		return
	}

	sessFile := filepath.Join(sessDir, cfgFreeHand.FileSessionJSON)
	if data, readErr := ctxIo.SafeReadUserFile(sessFile); readErr == nil {
		var meta freehandRawSession
		if unmarshalErr := json.Unmarshal(data, &meta); unmarshalErr == nil {
			s.Slug = meta.Title
			if meta.Project != "" {
				s.CWD = meta.Project
			} else if meta.CWD != "" {
				s.CWD = meta.CWD
			}
			if meta.Worktree != nil && meta.Worktree.Branch != "" {
				s.GitBranch = meta.Worktree.Branch
			}
			if created := freehandParseTime(meta.Created); !created.IsZero() {
				s.StartTime = created
			}
		}
	}

	cfgFile := filepath.Join(sessDir, cfgFreeHand.FileConfig)
	if data, readErr := ctxIo.SafeReadUserFile(cfgFile); readErr == nil {
		var cfg freehandRawConfig
		if unmarshalErr := json.Unmarshal(data, &cfg); unmarshalErr == nil {
			if cfg.Model != "" {
				s.Model = cfg.Model
			}
		}
	}

	metaFile := filepath.Join(
		sessDir, cfgFreeHand.DirState, cfgFreeHand.FileMetaJSON,
	)
	if data, readErr := ctxIo.SafeReadUserFile(metaFile); readErr == nil {
		var usage freehandRawMeta
		if unmarshalErr := json.Unmarshal(data, &usage); unmarshalErr == nil {
			if usage.InputTokens > 0 || usage.OutputTokens > 0 {
				s.TotalTokensIn = usage.InputTokens
				s.TotalTokensOut = usage.OutputTokens
			}
		}
	}
}

// freehandReadEvents runs Pass 1 over `journal.jsonl`, skipping empty
// and malformed lines and applying `rewind` cuts so only the surviving
// conversation branch reaches Pass 2.
//
// Parameters:
//   - scanner: line scanner over journal.jsonl
//
// Returns:
//   - []freehandRawEvent: chronological events after rewind resolution
func freehandReadEvents(scanner *bufio.Scanner) []freehandRawEvent {
	var events []freehandRawEvent
	var userStarts []int

	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}

		var raw freehandRawEvent
		if unmarshalErr := json.Unmarshal(line, &raw); unmarshalErr != nil {
			// Skip malformed lines, don't fail the entire file.
			continue
		}

		if raw.Kind == cfgFreeHand.KindRewind {
			n := raw.Users
			if n < 0 {
				n = 0
			}
			if n < len(userStarts) {
				events = events[:userStarts[n]]
				userStarts = userStarts[:n]
			}
			continue
		}

		if raw.Kind == cfgFreeHand.KindUser &&
			!raw.Queued &&
			!raw.ContextOnly &&
			raw.When != cfgFreeHand.WhenBetweenTurns {
			userStarts = append(userStarts, len(events))
		}

		events = append(events, raw)
	}

	return events
}

// freehandPrependTask injects the opening user prompt from
// `<sessDir>/task.md` when a headless `freehand -p` session has no
// non-context user turn preceding the first model or tool activity.
//
// Parameters:
//   - sessDir: session root directory (no-op when empty)
//   - events: rewind-resolved events from Pass 1
//
// Returns:
//   - []freehandRawEvent: events, optionally prefixed with the task prompt
func freehandPrependTask(
	sessDir string, events []freehandRawEvent,
) []freehandRawEvent {
	if sessDir == "" || !freehandNeedsTaskPrompt(events) {
		return events
	}

	taskText, ok := freehandReadTask(sessDir)
	if !ok {
		return events
	}

	var earliestTS float64
	for _, ev := range events {
		if ev.TS > 0 && (earliestTS == 0 || ev.TS < earliestTS) {
			earliestTS = ev.TS
		}
	}

	synthetic := freehandRawEvent{
		Kind: cfgFreeHand.KindUser,
		Text: taskText,
		TS:   earliestTS,
	}
	return append([]freehandRawEvent{synthetic}, events...)
}

// freehandNeedsTaskPrompt reports whether resolved events lack a
// non-context user turn before the first assistant, reasoning,
// tool_call, or turn_end event (or contain no non-context user turns
// at all).
//
// Parameters:
//   - events: rewind-resolved events from Pass 1
//
// Returns:
//   - bool: true when task.md should be consulted for the opening prompt
func freehandNeedsTaskPrompt(events []freehandRawEvent) bool {
	for _, ev := range events {
		switch ev.Kind {
		case cfgFreeHand.KindUser:
			if !ev.ContextOnly &&
				strings.TrimSpace(freehandStripContext(ev.Text)) != "" {
				return false
			}
		case cfgFreeHand.KindAssistant,
			cfgFreeHand.KindReasoning,
			cfgFreeHand.KindToolCall,
			cfgFreeHand.KindTurnEnd:
			return true
		}
	}
	return true
}

// freehandReadTask safely reads `<sessDir>/task.md` when it exists as a
// regular file, caps the read at [cfgFreeHand.MaxOutputBytes], strips
// any leading `<context>...</context>` block, and trims whitespace.
//
// Parameters:
//   - sessDir: session root directory
//
// Returns:
//   - string: trimmed task prompt text
//   - bool: true when a non-empty task prompt was read
func freehandReadTask(sessDir string) (string, bool) {
	taskPath := filepath.Join(sessDir, cfgFreeHand.FileTaskMd)
	info, statErr := os.Lstat(taskPath)
	if statErr != nil || !info.Mode().IsRegular() {
		return "", false
	}

	f, openErr := ctxIo.SafeOpenUserFile(taskPath)
	if openErr != nil {
		return "", false
	}
	defer func() {
		if closeErr := f.Close(); closeErr != nil {
			logWarn.Warn(cfgWarn.Close, taskPath, closeErr)
		}
	}()

	data, readErr := io.ReadAll(
		io.LimitReader(f, cfgFreeHand.MaxOutputBytes),
	)
	if readErr != nil {
		return "", false
	}
	if len(data) == cfgFreeHand.MaxOutputBytes {
		data = freehandTrimPartialUTF8(data)
	}

	text := freehandStripContext(strings.TrimSpace(string(data)))
	text = strings.TrimSpace(text)
	if text == "" {
		return "", false
	}
	return text, true
}

// freehandBuildMessages runs Pass 2 over resolved events, populating
// messages, timing fallbacks, model fallback, token fallback, preview,
// and error flags on s.
//
// Parameters:
//   - s: session entity under construction
//   - sessDir: session root directory for safe log/outputs/ reads
//   - events: rewind-resolved events from Pass 1
func freehandBuildMessages(
	s *entity.Session, sessDir string, events []freehandRawEvent,
) {
	st := &freehandBuildState{
		sess:       s,
		sessionDir: sessDir,
	}

	for _, ev := range events {
		st.applyEvent(ev)
	}
	st.flushThinking()

	if s.StartTime.IsZero() && !st.firstTS.IsZero() {
		s.StartTime = st.firstTS
	}
	if !st.lastTS.IsZero() {
		s.EndTime = st.lastTS
	}
	if s.EndTime.IsZero() || s.EndTime.Before(s.StartTime) {
		s.EndTime = s.StartTime
	}
	if s.TotalTokensIn == 0 && s.TotalTokensOut == 0 {
		s.TotalTokensIn = st.fallbackIn
		s.TotalTokensOut = st.fallbackOut
	}
}

// applyEvent folds a single resolved FreeHand event into st.
//
// Parameters:
//   - ev: decoded journal event
func (st *freehandBuildState) applyEvent(ev freehandRawEvent) {
	ts := freehandEventTime(ev.TS)
	if !ts.IsZero() {
		if st.firstTS.IsZero() || ts.Before(st.firstTS) {
			st.firstTS = ts
		}
		if st.lastTS.IsZero() || ts.After(st.lastTS) {
			st.lastTS = ts
		}
	}

	switch ev.Kind {
	case cfgFreeHand.KindUser:
		st.applyUser(ev, ts)
	case cfgFreeHand.KindReasoning:
		if ev.Text == "" {
			return
		}
		if st.pendingThinking != "" {
			st.pendingThinking += token.NewlineLF
		} else {
			st.pendingThinkingTS = ts
		}
		st.pendingThinking += ev.Text
	case cfgFreeHand.KindAssistant:
		st.pending = nil
		thinking := st.takeThinking()
		if ev.Text == "" && thinking == "" {
			return
		}
		st.sess.Messages = append(st.sess.Messages, entity.Message{
			Timestamp: ts,
			Role:      claude.RoleAssistant,
			Text:      ev.Text,
			Thinking:  thinking,
		})
	case cfgFreeHand.KindToolCall:
		st.applyToolCall(ev, ts)
	case cfgFreeHand.KindToolResult, cfgFreeHand.KindToolError:
		st.applyToolOutcome(ev, ts)
	case cfgFreeHand.KindInterrupt:
		st.applyInterrupt(ts)
	case cfgFreeHand.KindTranscriptEdit:
		st.sess.Messages = append(st.sess.Messages, entity.Message{
			Timestamp: ts,
			Role:      claude.RoleAssistant,
			Thinking:  st.takeThinking(),
			Text:      freehandFormatTranscriptEdit(ev),
		})
	case cfgFreeHand.KindTranscriptRevert:
		st.applyTranscriptRevert(ev, ts)
	case cfgFreeHand.KindRefusal:
		st.pending = nil
		st.sess.HasErrors = true
		st.sess.Messages = append(st.sess.Messages, entity.Message{
			Timestamp:  ts,
			Role:       claude.RoleAssistant,
			Thinking:   st.takeThinking(),
			Text:       cfgFreeHand.RefusalMarker,
			IsApiError: true,
		})
	case cfgFreeHand.KindTurnEnd:
		st.applyTurnEnd(ev, ts)
	case cfgFreeHand.KindModelCall:
		if st.sess.Model == "" && ev.Model != "" {
			st.sess.Model = ev.Model
		}
		st.fallbackIn += ev.InputTokens
		st.fallbackOut += ev.OutputTokens
	default:
		if !freehandIgnoredKind(ev.Kind) {
			freehandWarnUnknownKind(st.sess.SourceFile, ev.Kind)
		}
	}
}

// applyTurnEnd handles a `turn_end` event. Non-error endings are
// bookkeeping only; error endings emit an API-error assistant message
// and flag the session as having errors.
//
// Parameters:
//   - ev: decoded turn_end event
//   - ts: normalized event timestamp
func (st *freehandBuildState) applyTurnEnd(
	ev freehandRawEvent, ts time.Time,
) {
	st.pending = nil
	if ev.Status != cfgFreeHand.StatusError {
		return
	}
	st.sess.HasErrors = true
	st.sess.Messages = append(st.sess.Messages, entity.Message{
		Timestamp:  ts,
		Role:       claude.RoleAssistant,
		Thinking:   st.takeThinking(),
		Text:       ev.Summary,
		IsApiError: true,
	})
}

// applyUser handles a `user` event, stripping any leading
// `<context>...</context>` block on non-context-only user messages and
// capturing the session preview.
//
// Parameters:
//   - ev: decoded user event
//   - ts: normalized event timestamp
func (st *freehandBuildState) applyUser(
	ev freehandRawEvent, ts time.Time,
) {
	if ev.ContextOnly {
		return
	}

	st.flushThinking()
	st.pending = nil

	text := freehandStripContext(ev.Text)
	if text == "" {
		return
	}

	st.sess.Messages = append(st.sess.Messages, entity.Message{
		Timestamp: ts,
		Role:      claude.RoleUser,
		Text:      text,
	})

	if st.sess.FirstUserMsg == "" {
		st.sess.FirstUserMsg = freehandPreview(text)
	}
}

// applyToolCall handles a `tool_call` event. `finish` emits assistant
// prose from its `summary` argument; other tools assign a call ID,
// replace the pending call slot, and emit an assistant ToolUse message.
//
// Parameters:
//   - ev: decoded tool_call event
//   - ts: normalized event timestamp
func (st *freehandBuildState) applyToolCall(
	ev freehandRawEvent, ts time.Time,
) {
	st.pending = nil
	if ev.Tool == cfgFreeHand.ToolFinish {
		summary := freehandArgString(ev.Args, cfgFreeHand.KeyFinishSummary)
		thinking := st.takeThinking()
		if summary == "" && thinking == "" {
			return
		}
		st.sess.Messages = append(st.sess.Messages, entity.Message{
			Timestamp: ts,
			Role:      claude.RoleAssistant,
			Text:      summary,
			Thinking:  thinking,
		})
		return
	}

	callID := st.nextCallID()
	bashCmd := ""
	if ev.Tool == cfgFreeHand.ToolBash {
		bashCmd = freehandArgString(ev.Args, cfgFreeHand.KeyBashCommand)
	}
	st.pending = &freehandPendingCall{
		id:      callID,
		tool:    ev.Tool,
		bashCmd: bashCmd,
	}

	st.sess.Messages = append(st.sess.Messages, entity.Message{
		ID:        callID,
		Timestamp: ts,
		Role:      claude.RoleAssistant,
		Thinking:  st.takeThinking(),
		ToolUses: []entity.ToolUse{{
			ID:    callID,
			Name:  ev.Tool,
			Input: freehandRawArgsString(ev.Args),
		}},
	})
}

// applyToolOutcome handles `tool_result` and `tool_error` events,
// pairing them with an open pending call, safely reading external
// `log/outputs/` files, and setting error indicators.
//
// Parameters:
//   - ev: decoded tool_result or tool_error event
//   - ts: normalized event timestamp
func (st *freehandBuildState) applyToolOutcome(
	ev freehandRawEvent, ts time.Time,
) {
	st.flushThinking()

	matched, ok := st.takePending(ev.Tool)
	if !ok &&
		ev.Kind == cfgFreeHand.KindToolResult &&
		ev.Tool == cfgFreeHand.ToolFinish {
		return
	}

	callID := matched.id
	toolName := matched.tool
	if toolName == "" {
		toolName = ev.Tool
	}

	isErr := ev.Kind == cfgFreeHand.KindToolError ||
		ev.Killed ||
		(ev.ExitCode != nil && *ev.ExitCode != 0)

	var content string
	if ev.Kind == cfgFreeHand.KindToolError {
		content = ev.Error
	} else {
		content = freehandToolResultContent(
			st.sessionDir, toolName, matched.bashCmd, ev,
		)
	}

	if isErr {
		st.sess.HasErrors = true
	}

	st.sess.Messages = append(st.sess.Messages, entity.Message{
		Timestamp: ts,
		Role:      claude.RoleUser,
		ToolResults: []entity.ToolResult{{
			ToolUseID: callID,
			Content:   content,
			IsError:   isErr,
		}},
	})
}

// applyInterrupt closes any open pending tool call with an error
// `[interrupted]` tool result and marks the session as having errors.
// When no tool call is open, emits an assistant `[interrupted]` note.
//
// Parameters:
//   - ts: normalized event timestamp
func (st *freehandBuildState) applyInterrupt(ts time.Time) {
	if st.pending != nil {
		st.flushThinking()
		call := st.pending
		st.pending = nil
		st.sess.HasErrors = true
		st.sess.Messages = append(st.sess.Messages, entity.Message{
			Timestamp: ts,
			Role:      claude.RoleUser,
			ToolResults: []entity.ToolResult{{
				ToolUseID: call.id,
				Content:   cfgFreeHand.InterruptedMarker,
				IsError:   true,
			}},
		})
		return
	}

	st.sess.Messages = append(st.sess.Messages, entity.Message{
		Timestamp: ts,
		Role:      claude.RoleAssistant,
		Thinking:  st.takeThinking(),
		Text:      cfgFreeHand.InterruptedMarker,
	})
}

// applyTranscriptRevert records a failed `transcript.json` self-edit as
// an API-error assistant ToolUse paired with a failing user ToolResult
// so downstream analysis surfaces broken self-pruning loops.
//
// Parameters:
//   - ev: decoded transcript_revert event
//   - ts: normalized event timestamp
func (st *freehandBuildState) applyTranscriptRevert(
	ev freehandRawEvent, ts time.Time,
) {
	callID := st.nextCallID()
	st.sess.HasErrors = true

	st.sess.Messages = append(st.sess.Messages,
		entity.Message{
			ID:         callID,
			Timestamp:  ts,
			Role:       claude.RoleAssistant,
			Thinking:   st.takeThinking(),
			IsApiError: true,
			ToolUses: []entity.ToolUse{{
				ID:   callID,
				Name: cfgFreeHand.ToolTranscriptEdit,
			}},
		},
		entity.Message{
			Timestamp: ts,
			Role:      claude.RoleUser,
			ToolResults: []entity.ToolResult{{
				ToolUseID: callID,
				Content:   ev.Error,
				IsError:   true,
			}},
		},
	)
}

// flushThinking emits buffered reasoning as a standalone assistant
// message when no assistant reply followed it.
func (st *freehandBuildState) flushThinking() {
	if st.pendingThinking == "" {
		return
	}
	st.sess.Messages = append(st.sess.Messages, entity.Message{
		Timestamp: st.pendingThinkingTS,
		Role:      claude.RoleAssistant,
		Thinking:  st.pendingThinking,
	})
	st.pendingThinking = ""
	st.pendingThinkingTS = time.Time{}
}

// takeThinking returns buffered reasoning and clears the buffer.
//
// Returns:
//   - string: buffered reasoning text, or empty string
func (st *freehandBuildState) takeThinking() string {
	thinking := st.pendingThinking
	st.pendingThinking = ""
	st.pendingThinkingTS = time.Time{}
	return thinking
}

// nextCallID generates the next sequential synthetic call ID
// (`fh-call-1`, `fh-call-2`, ...); journal records carry no call ID.
//
// Returns:
//   - string: correlation ID for the tool call
func (st *freehandBuildState) nextCallID() string {
	st.seq++
	return cfgFreeHand.CallIDPrefix + strconv.Itoa(st.seq)
}

// takePending consumes and returns the open pending tool call when it
// matches tool (if non-empty). Mismatched results are left unpaired so
// a rejected call cannot shift subsequent outputs onto the wrong
// command.
//
// Parameters:
//   - tool: tool name from the result event, if any
//
// Returns:
//   - freehandPendingCall: the matched call
//   - bool: true if the pending call was matched and cleared
func (st *freehandBuildState) takePending(
	tool string,
) (freehandPendingCall, bool) {
	if st.pending == nil {
		return freehandPendingCall{}, false
	}
	if tool != "" && st.pending.tool != tool {
		return freehandPendingCall{}, false
	}

	matched := *st.pending
	st.pending = nil
	return matched, true
}

// freehandStripContext removes a leading `<context>...</context>` block
// by splitting on the first closing tag, preserving any literal
// `</context>` occurring later inside user prose.
//
// Parameters:
//   - text: raw user message text
//
// Returns:
//   - string: user message with leading context block stripped
func freehandStripContext(text string) string {
	if !strings.HasPrefix(text, cfgFreeHand.TagContextOpen) {
		return text
	}
	closeIdx := strings.Index(text, cfgFreeHand.TagContextClose)
	if closeIdx < 0 {
		return text
	}
	rest := text[closeIdx+len(cfgFreeHand.TagContextClose):]
	return strings.TrimSpace(rest)
}

// freehandPreview truncates user prose to [session.PreviewMaxLen] on a
// UTF-8 rune boundary and appends an ellipsis when truncated.
//
// Parameters:
//   - text: user message text
//
// Returns:
//   - string: bounded preview string
func freehandPreview(text string) string {
	if len(text) <= session.PreviewMaxLen {
		return text
	}
	return truncateRunes(text, session.PreviewMaxLen) + token.Ellipsis
}

// freehandArgString extracts a string field from tool arguments, which
// FreeHand writes as a JSON-encoded object string.
//
// Parameters:
//   - args: raw JSON tool arguments
//   - key: object key to read
//
// Returns:
//   - string: string value, or empty if absent, non-string, or not
//     the writer's encoded-string shape
func freehandArgString(args json.RawMessage, key string) string {
	if len(args) == 0 {
		return ""
	}
	var encoded string
	if strErr := json.Unmarshal(args, &encoded); strErr != nil {
		return ""
	}
	var obj map[string]any
	if objErr := json.Unmarshal([]byte(encoded), &obj); objErr != nil {
		return ""
	}
	str, _ := obj[key].(string)
	return str
}

// freehandRawArgsString normalizes raw JSON tool arguments into a
// displayable input string.
//
// Parameters:
//   - args: raw JSON tool arguments
//
// Returns:
//   - string: JSON object string or decoded string argument
func freehandRawArgsString(args json.RawMessage) string {
	if len(args) == 0 {
		return ""
	}
	var plain string
	if unmarshalErr := json.Unmarshal(args, &plain); unmarshalErr == nil {
		return plain
	}
	return strings.TrimSpace(string(args))
}

// freehandFormatTranscriptEdit renders a concise note for a
// `transcript_edit` event including item/token delta and actor.
//
// Parameters:
//   - ev: decoded transcript_edit event
//
// Returns:
//   - string: formatted note text
func freehandFormatTranscriptEdit(ev freehandRawEvent) string {
	actor := cfgFreeHand.ActorModel
	if ev.When == cfgFreeHand.WhenBetweenTurns {
		actor = cfgFreeHand.ActorUser
	}

	var note string
	if ev.TokensBefore > 0 && ev.TokensAfterEst != nil {
		note = fmt.Sprintf(
			cfgFreeHand.FmtContextEditTokens,
			ev.ItemsBefore, ev.ItemsAfter,
			ev.TokensBefore, *ev.TokensAfterEst,
		)
	} else {
		note = fmt.Sprintf(
			cfgFreeHand.FmtContextEditItems,
			ev.ItemsBefore, ev.ItemsAfter,
		)
	}

	return note + token.MetaSeparator + actor
}

// freehandToolResultContent builds the normalized output text for a
// `tool_result` event, reading external `log/outputs/` files safely and
// falling back cleanly when files are missing, GC'd, or rejected.
//
// Parameters:
//   - sessDir: session root directory
//   - tool: tool name (e.g. bash, apply_patch)
//   - bashCmd: command string from the paired bash tool_call
//   - ev: decoded tool_result event
//
// Returns:
//   - string: formatted tool result body and status footer
func freehandToolResultContent(
	sessDir, tool, bashCmd string, ev freehandRawEvent,
) string {
	if ev.Output != "" {
		body, ok := freehandReadOutput(sessDir, ev.Output)
		if !ok {
			if ev.Killed {
				return fmt.Sprintf(
					cfgFreeHand.FmtOutputUnavailableKilled, ev.DurationS,
				)
			}
			code := 0
			if ev.ExitCode != nil {
				code = *ev.ExitCode
			}
			return fmt.Sprintf(
				cfgFreeHand.FmtOutputUnavailable, code, ev.DurationS,
			)
		}

		switch tool {
		case cfgFreeHand.ToolBash:
			body = freehandStripCmdHeader(body, bashCmd)
		case cfgFreeHand.ToolApplyPatch:
			// Patch outputs carry no leading "$ <cmd>" shell header.
		default:
			if ev.ExitCode != nil || ev.Killed {
				body = freehandStripCmdHeader(body, bashCmd)
			}
		}

		return freehandAppendStatus(body, freehandFormatStatus(ev))
	}

	return freehandAppendStatus(ev.Text, freehandFormatStatus(ev))
}

// freehandFormatStatus formats the exit/timeout footer for a
// `tool_result` event when timeout or exit code metadata is present.
//
// Parameters:
//   - ev: decoded tool_result event
//
// Returns:
//   - string: status marker, or empty string when neither field is set
func freehandFormatStatus(ev freehandRawEvent) string {
	if ev.Killed {
		return fmt.Sprintf(cfgFreeHand.FmtKilledTimeout, ev.DurationS)
	}
	if ev.ExitCode != nil {
		return fmt.Sprintf(
			cfgFreeHand.FmtExitStatus, *ev.ExitCode, ev.DurationS,
		)
	}
	return ""
}

// freehandAppendStatus trims trailing line endings from body and
// appends status on a new line when both are non-empty.
//
// Parameters:
//   - body: command output text
//   - status: formatted exit/timeout marker
//
// Returns:
//   - string: combined output text
func freehandAppendStatus(body, status string) string {
	trimmed := strings.TrimRight(body, token.TrimCR)
	if status == "" {
		return trimmed
	}
	if trimmed == "" {
		return status
	}
	return trimmed + token.NewlineLF + status
}

// freehandOutputPath resolves rawOutput within `<sessDir>/log/outputs/`
// by validating only its final three path segments (`log/outputs/<base>`),
// constructing the candidate strictly under sessDir, and verifying
// symlink-free directory ancestry and regular-file mode.
//
// Parameters:
//   - sessDir: session root directory
//   - rawOutput: output path recorded in journal.jsonl
//
// Returns:
//   - string: validated absolute path to the regular output file
//   - bool: true if the path is safe to open
func freehandOutputPath(sessDir, rawOutput string) (string, bool) {
	if sessDir == "" || rawOutput == "" {
		return "", false
	}

	slashed := strings.ReplaceAll(rawOutput, sanitize.Backslash, token.Slash)
	for _, seg := range strings.Split(slashed, token.Slash) {
		if seg == token.ParentDir {
			return "", false
		}
	}

	cleaned := stdpath.Clean(slashed)
	base := stdpath.Base(cleaned)
	if base == "" || base == token.Dot || base == token.ParentDir ||
		base == token.Slash {
		return "", false
	}

	parentDir := stdpath.Dir(cleaned)
	if stdpath.Base(parentDir) != cfgFreeHand.DirOutputs {
		return "", false
	}
	if stdpath.Base(stdpath.Dir(parentDir)) != cfgFreeHand.DirLog {
		return "", false
	}

	logDir := filepath.Join(sessDir, cfgFreeHand.DirLog)
	logInfo, logErr := os.Lstat(logDir)
	if logErr != nil || !logInfo.Mode().IsDir() {
		return "", false
	}

	outputsDir := filepath.Join(logDir, cfgFreeHand.DirOutputs)
	outInfo, outErr := os.Lstat(outputsDir)
	if outErr != nil || !outInfo.Mode().IsDir() {
		return "", false
	}

	candidate := filepath.Join(outputsDir, base)
	info, lstatErr := os.Lstat(candidate)
	if lstatErr != nil || !info.Mode().IsRegular() {
		return "", false
	}

	realSess, sessErr := filepath.EvalSymlinks(sessDir)
	if sessErr != nil {
		return "", false
	}
	realBase, baseErr := filepath.EvalSymlinks(outputsDir)
	if baseErr != nil || !freehandRelInside(realSess, realBase) {
		return "", false
	}
	realTarget, targetErr := filepath.EvalSymlinks(candidate)
	if targetErr != nil || !freehandRelInside(realBase, realTarget) {
		return "", false
	}

	return realTarget, true
}

// freehandRelInside reports whether target is strictly inside base
// (not equal to base, not escaping via `..`, and not cross-volume).
//
// Parameters:
//   - base: canonical base directory
//   - target: canonical candidate path
//
// Returns:
//   - bool: true when target lies strictly under base
func freehandRelInside(base, target string) bool {
	rel, relErr := filepath.Rel(base, target)
	if relErr != nil {
		return false
	}
	if rel == token.Dot || rel == token.ParentDir {
		return false
	}
	parentPrefix := token.ParentDir + string(filepath.Separator)
	return !strings.HasPrefix(rel, parentPrefix) && !filepath.IsAbs(rel)
}

// freehandReadOutput validates and reads up to [cfgFreeHand.MaxOutputBytes]
// from an external FreeHand `log/outputs/tNNN_cK.txt` file, trimming any
// partial trailing UTF-8 sequence and appending
// [cfgFreeHand.OutputTruncatedMarker] when the file exceeds the limit.
//
// Parameters:
//   - sessDir: session root directory
//   - rawOutput: output path from the tool_result event
//
// Returns:
//   - string: file contents (UTF-8-safely bounded at MaxOutputBytes)
//   - bool: true on successful validated read
func freehandReadOutput(sessDir, rawOutput string) (string, bool) {
	safeTarget, ok := freehandOutputPath(sessDir, rawOutput)
	if !ok {
		return "", false
	}

	f, openErr := ctxIo.SafeOpenUserFile(safeTarget)
	if openErr != nil {
		return "", false
	}
	defer func() {
		if closeErr := f.Close(); closeErr != nil {
			logWarn.Warn(cfgWarn.Close, safeTarget, closeErr)
		}
	}()

	data, readErr := io.ReadAll(
		io.LimitReader(f, cfgFreeHand.MaxOutputBytes+1),
	)
	if readErr != nil {
		return "", false
	}

	truncated := len(data) > cfgFreeHand.MaxOutputBytes
	if truncated {
		data = freehandTrimPartialUTF8(data[:cfgFreeHand.MaxOutputBytes])
	}
	out := string(data)
	if truncated {
		out += cfgFreeHand.OutputTruncatedMarker
	}
	return out, true
}

// freehandTrimPartialUTF8 strips up to `utf8.UTFMax - 1` trailing bytes
// when a byte-length slice splits a multi-byte UTF-8 rune at the end of b.
//
// Parameters:
//   - b: byte slice cut at a fixed byte limit
//
// Returns:
//   - []byte: slice with any split trailing UTF-8 sequence removed
func freehandTrimPartialUTF8(b []byte) []byte {
	for i := 0; i < utf8.UTFMax-1 && len(b) > 0; i++ {
		r, size := utf8.DecodeLastRune(b)
		if r != utf8.RuneError || size != 1 {
			break
		}
		start := utf8.RuneStart(b[len(b)-1])
		b = b[:len(b)-1]
		if start {
			break
		}
	}
	return b
}

// freehandStripCmdHeader removes FreeHand's leading `$ <cmd>\n` header
// from a bash output file. Matches the exact bash command first (for
// multiline commands), falling back to stripping the first line when it
// begins with `$ `.
//
// Parameters:
//   - body: raw file contents from log/outputs/
//   - bashCmd: command string from the paired bash tool_call
//
// Returns:
//   - string: output body without the leading command header
func freehandStripCmdHeader(body, bashCmd string) string {
	if bashCmd != "" {
		exactLF := cfgFreeHand.OutputCmdPrefix + bashCmd + token.NewlineLF
		if strings.HasPrefix(body, exactLF) {
			return body[len(exactLF):]
		}
		exactCRLF := cfgFreeHand.OutputCmdPrefix + bashCmd + token.NewlineCRLF
		if strings.HasPrefix(body, exactCRLF) {
			return body[len(exactCRLF):]
		}
		if body == cfgFreeHand.OutputCmdPrefix+bashCmd {
			return ""
		}
	}

	if strings.HasPrefix(body, cfgFreeHand.OutputCmdPrefix) {
		if nl := strings.Index(body, token.NewlineLF); nl >= 0 {
			return body[nl+1:]
		}
		return ""
	}

	return body
}

// freehandConvertLine converts a single decoded FreeHand journal event
// into a Message without reading disk or tracking cross-line state.
//
// Parameters:
//   - raw: decoded JSONL event
//
// Returns:
//   - *entity.Message: normalized message, or nil for non-message lines
func freehandConvertLine(raw freehandRawEvent) *entity.Message {
	ts := freehandEventTime(raw.TS)

	switch raw.Kind {
	case cfgFreeHand.KindUser:
		if raw.ContextOnly {
			return nil
		}
		text := freehandStripContext(raw.Text)
		if text == "" {
			return nil
		}
		return &entity.Message{
			Timestamp: ts,
			Role:      claude.RoleUser,
			Text:      text,
		}
	case cfgFreeHand.KindAssistant:
		if raw.Text == "" {
			return nil
		}
		return &entity.Message{
			Timestamp: ts,
			Role:      claude.RoleAssistant,
			Text:      raw.Text,
		}
	case cfgFreeHand.KindReasoning:
		if raw.Text == "" {
			return nil
		}
		return &entity.Message{
			Timestamp: ts,
			Role:      claude.RoleAssistant,
			Thinking:  raw.Text,
		}
	case cfgFreeHand.KindToolCall:
		if raw.Tool == cfgFreeHand.ToolFinish {
			summary := freehandArgString(
				raw.Args, cfgFreeHand.KeyFinishSummary,
			)
			if summary == "" {
				return nil
			}
			return &entity.Message{
				Timestamp: ts,
				Role:      claude.RoleAssistant,
				Text:      summary,
			}
		}
		return &entity.Message{
			Timestamp: ts,
			Role:      claude.RoleAssistant,
			ToolUses: []entity.ToolUse{{
				Name:  raw.Tool,
				Input: freehandRawArgsString(raw.Args),
			}},
		}
	case cfgFreeHand.KindToolResult:
		if raw.Tool == cfgFreeHand.ToolFinish {
			return nil
		}
		isErr := raw.Killed || (raw.ExitCode != nil && *raw.ExitCode != 0)
		return &entity.Message{
			Timestamp: ts,
			Role:      claude.RoleUser,
			ToolResults: []entity.ToolResult{{
				Content: freehandAppendStatus(
					raw.Text, freehandFormatStatus(raw),
				),
				IsError: isErr,
			}},
		}
	case cfgFreeHand.KindToolError:
		return &entity.Message{
			Timestamp: ts,
			Role:      claude.RoleUser,
			ToolResults: []entity.ToolResult{{
				Content: raw.Error,
				IsError: true,
			}},
		}
	case cfgFreeHand.KindTranscriptEdit:
		return &entity.Message{
			Timestamp: ts,
			Role:      claude.RoleAssistant,
			Text:      freehandFormatTranscriptEdit(raw),
		}
	case cfgFreeHand.KindTranscriptRevert:
		return &entity.Message{
			Timestamp:  ts,
			Role:       claude.RoleAssistant,
			Text:       raw.Error,
			IsApiError: true,
			ToolUses: []entity.ToolUse{{
				Name: cfgFreeHand.ToolTranscriptEdit,
			}},
		}
	case cfgFreeHand.KindInterrupt:
		return &entity.Message{
			Timestamp: ts,
			Role:      claude.RoleAssistant,
			Text:      cfgFreeHand.InterruptedMarker,
		}
	case cfgFreeHand.KindRefusal:
		return &entity.Message{
			Timestamp:  ts,
			Role:       claude.RoleAssistant,
			Text:       cfgFreeHand.RefusalMarker,
			IsApiError: true,
		}
	case cfgFreeHand.KindTurnEnd:
		if raw.Status != cfgFreeHand.StatusError {
			return nil
		}
		return &entity.Message{
			Timestamp:  ts,
			Role:       claude.RoleAssistant,
			Text:       raw.Summary,
			IsApiError: true,
		}
	default:
		return nil
	}
}
