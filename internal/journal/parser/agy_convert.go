//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package parser

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/ActiveMemory/ctx/internal/agy"
	cfgAgy "github.com/ActiveMemory/ctx/internal/config/agy"
	cfgParser "github.com/ActiveMemory/ctx/internal/config/parser"
	cfgSession "github.com/ActiveMemory/ctx/internal/config/session"
	cfgWarn "github.com/ActiveMemory/ctx/internal/config/warn"
	"github.com/ActiveMemory/ctx/internal/entity"
	"github.com/ActiveMemory/ctx/internal/io"
	logWarn "github.com/ActiveMemory/ctx/internal/log/warn"
)

// applyStep applies a parsed step to the session accumulating data.
//
// Parameters:
//   - s: target session
//   - raw: raw transcript step
func (p *Agy) applyStep(s *entity.Session, raw agyRawStep) {
	switch raw.Type {
	case cfgAgy.StepTypeUserInput:
		text, ok := cleanUserContent(raw)
		if !ok {
			return
		}
		msg := entity.Message{
			ID:        strconv.Itoa(raw.StepIndex),
			Timestamp: raw.CreatedAt,
			Role:      cfgSession.RoleUser,
			Text:      text,
		}
		s.Messages = append(s.Messages, msg)
		if s.FirstUserMsg == "" && text != "" {
			s.FirstUserMsg = msg.Preview(cfgSession.PreviewMaxLen)
		}
		updateSessionTimes(s, raw.CreatedAt)

	case cfgAgy.StepTypePlannerResponse:
		toolUses := convertToolCalls(raw.ToolCalls)
		text := strings.TrimSpace(raw.Content)
		thinking := strings.TrimSpace(raw.Thinking)
		if text == "" && thinking == "" && len(toolUses) == 0 {
			return
		}
		inTokens := raw.InputTokens + raw.CacheReadTokens
		outTokens := raw.OutputTokens
		s.TotalTokensIn += inTokens
		s.TotalTokensOut += outTokens
		msg := entity.Message{
			ID:        strconv.Itoa(raw.StepIndex),
			Timestamp: raw.CreatedAt,
			Role:      cfgSession.RoleAssistant,
			Text:      text,
			Thinking:  thinking,
			ToolUses:  toolUses,
			TokensIn:  inTokens,
			TokensOut: outTokens,
		}
		s.Messages = append(s.Messages, msg)
		updateSessionTimes(s, raw.CreatedAt)
	}
}

// updateSessionTimes tracks earliest and latest timestamps on a session.
//
// Parameters:
//   - s: target session
//   - ts: timestamp from the step
func updateSessionTimes(s *entity.Session, ts time.Time) {
	if ts.IsZero() {
		return
	}
	if s.StartTime.IsZero() || ts.Before(s.StartTime) {
		s.StartTime = ts
	}
	if ts.After(s.EndTime) {
		s.EndTime = ts
	}
}

// convertToolCalls transforms Antigravity raw tool calls to entity.ToolUse.
//
// Parameters:
//   - calls: raw tool calls slice
//
// Returns:
//   - []entity.ToolUse: normalized tool use slice
func convertToolCalls(calls []agyRawToolCall) []entity.ToolUse {
	var toolUses []entity.ToolUse
	for _, tc := range calls {
		toolUses = append(toolUses, entity.ToolUse{
			Name:  tc.Name,
			Input: string(tc.Args),
		})
	}
	return toolUses
}

// cleanUserContent extracts user text from a USER_INPUT step.
//
// Only steps from source USER_EXPLICIT carry user prose. Steps from
// any other source, such as messages injected by hooks (SYSTEM_SDK),
// are skipped however their content is wrapped. A <USER_REQUEST>
// body runs to the last closing tag, so a literal closing tag typed
// inside the request is kept.
//
// Parameters:
//   - raw: transcript step
//
// Returns:
//   - string: cleaned user prose
//   - bool: true if the step represents user content, false to skip
func cleanUserContent(raw agyRawStep) (string, bool) {
	if raw.Source != cfgAgy.SourceUserExplicit {
		return "", false
	}

	content := raw.Content
	start := strings.Index(content, cfgAgy.TagUserRequestOpen)
	end := strings.LastIndex(content, cfgAgy.TagUserRequestClose)
	if start >= 0 && end >= start+len(cfgAgy.TagUserRequestOpen) {
		content = content[start+len(cfgAgy.TagUserRequestOpen) : end]
	}

	return stripAdditionalMetadata(content), true
}

// stripAdditionalMetadata strips <ADDITIONAL_METADATA> tags and content.
//
// Parameters:
//   - content: content string potentially containing metadata tags
//
// Returns:
//   - string: content with metadata tags removed
func stripAdditionalMetadata(content string) string {
	for strings.Contains(content, cfgAgy.TagAdditionalMetadataOpen) &&
		strings.Contains(content, cfgAgy.TagAdditionalMetadataClose) {
		start := strings.Index(content, cfgAgy.TagAdditionalMetadataOpen)
		end := strings.Index(content, cfgAgy.TagAdditionalMetadataClose) +
			len(cfgAgy.TagAdditionalMetadataClose)
		if end > start {
			content = content[:start] + content[end:]
		} else {
			break
		}
	}
	return strings.TrimSpace(content)
}

// validSource reports whether source is a known Antigravity step source.
//
// Parameters:
//   - source: step source string
//
// Returns:
//   - bool: true if recognized
func validSource(source string) bool {
	return source == cfgAgy.SourceUserExplicit ||
		source == cfgAgy.SourceModel ||
		source == cfgAgy.SourceSystem
}

// validStepType reports whether stepType is a known Antigravity step type.
//
// Parameters:
//   - stepType: step type string
//
// Returns:
//   - bool: true if recognized
func validStepType(stepType string) bool {
	return stepType == cfgAgy.StepTypeUserInput ||
		stepType == cfgAgy.StepTypePlannerResponse ||
		stepType == cfgAgy.StepTypeGeneric
}

// resolveSessionID returns the conversation ID of a canonical transcript
// path, brain/<id>/.system_generated/logs/transcript.jsonl.
//
// Any other path yields "": transcript_full.jsonl and the
// logs/chunks/ copies duplicate the canonical transcript, and their
// numeric file stems are not conversation IDs.
//
// Parameters:
//   - path: transcript file path
//
// Returns:
//   - string: conversation ID, or empty when path is not canonical
func resolveSessionID(path string) string {
	logsDir := filepath.Dir(path)
	sysGenDir := filepath.Dir(logsDir)
	idDir := filepath.Dir(sysGenDir)
	if filepath.Base(path) != cfgAgy.FileTranscriptJSONL ||
		filepath.Base(logsDir) != cfgAgy.DirLogs ||
		filepath.Base(sysGenDir) != cfgAgy.DirSystemGenerated ||
		filepath.Base(filepath.Dir(idDir)) != cfgAgy.DirBrain {
		return ""
	}
	return filepath.Base(idDir)
}

// agySubagents returns the IDs of the subagent conversations started
// by the conversations in brain: the file stems under each
// <id>/.system_generated/subagents/. Antigravity marks a subagent
// conversation nowhere else. A conversation without that directory,
// or whose directory cannot be read, records none.
//
// Parameters:
//   - brain: the brain directory
//   - entries: its directory entries
//
// Returns:
//   - map[string]bool: subagent conversation IDs; never nil
func agySubagents(brain string, entries []os.DirEntry) map[string]bool {
	ids := make(map[string]bool)
	for _, entry := range entries {
		records, _ := os.ReadDir(filepath.Join(
			brain, entry.Name(), cfgAgy.DirSystemGenerated,
			cfgAgy.DirSubagents,
		))
		for _, record := range records {
			name := record.Name()
			ids[strings.TrimSuffix(name, filepath.Ext(name))] = true
		}
	}
	return ids
}

// findHistoryFile locates the history.jsonl that maps a transcript's
// conversation to its workspace: the one in the antigravity-cli
// directory that holds the transcript's brain/, else the one under the
// Antigravity home.
//
// Parameters:
//   - sessionPath: path to the canonical transcript file
//
// Returns:
//   - string: path to history.jsonl, or empty if none exists
//   - os.FileInfo: its stat result, or nil if none exists
func findHistoryFile(sessionPath string) (string, os.FileInfo) {
	// brain/<id>/.system_generated/logs/transcript.jsonl: five levels
	// up is the antigravity-cli directory.
	cliDir := filepath.Dir(filepath.Dir(filepath.Dir(filepath.Dir(
		filepath.Dir(sessionPath),
	))))
	candidates := []string{filepath.Join(cliDir, cfgAgy.FileHistoryJSONL)}
	if home := agy.Home(); home != "" {
		candidates = append(candidates, filepath.Join(
			home, cfgAgy.DirAntigravityCLI, cfgAgy.FileHistoryJSONL,
		))
	}

	for _, candidate := range candidates {
		if info, statErr := io.SafeStat(candidate); statErr == nil {
			return candidate, info
		}
	}

	return "", nil
}

// resolveWorkspace returns the workspace history.jsonl records for
// sessionID.
//
// The decoded history is kept on the parser and reused while the
// file's path, size and modification time are unchanged, so a scan
// reads history.jsonl once instead of once per transcript.
//
// Parameters:
//   - sessionPath: path to the transcript file
//   - sessionID: session identifier to match
//
// Returns:
//   - string: resolved workspace directory or empty
func (p *Agy) resolveWorkspace(sessionPath, sessionID string) string {
	histPath, info := findHistoryFile(sessionPath)
	if histPath == "" {
		return ""
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	h := &p.history
	if h.workspaces == nil || h.path != histPath ||
		h.size != info.Size() || !h.modTime.Equal(info.ModTime()) {
		*h = agyHistoryIndex{
			path:       histPath,
			size:       info.Size(),
			modTime:    info.ModTime(),
			workspaces: readHistory(histPath),
		}
	}

	return h.workspaces[sessionID]
}

// readHistory maps each conversation ID in history.jsonl to the last
// workspace recorded for it.
//
// A read error is logged and the records read before it still count.
// A file that cannot be opened is logged and yields an empty map, so
// the error is reported once per file version, not once per transcript.
//
// Parameters:
//   - histPath: path to history.jsonl
//
// Returns:
//   - map[string]string: conversation ID to workspace; never nil
func readHistory(histPath string) map[string]string {
	workspaces := make(map[string]string)
	f, scanner, openErr := openScanner(histPath, cfgParser.BufMaxSizeSchema)
	if openErr != nil {
		logWarn.Warn(cfgWarn.JournalScanFile, histPath, openErr)
		return workspaces
	}
	defer func() {
		if closeErr := f.Close(); closeErr != nil {
			logWarn.Warn(cfgWarn.Close, histPath, closeErr)
		}
	}()

	for scanner.Scan() {
		var entry agyRawHistory
		line := bytes.TrimSpace(scanner.Bytes())
		if json.Unmarshal(line, &entry) != nil ||
			entry.ConversationID == "" || entry.Workspace == "" {
			continue
		}
		workspaces[entry.ConversationID] = WorkspacePath(entry.Workspace)
	}
	if scanErr := scanner.Err(); scanErr != nil {
		logWarn.Warn(cfgWarn.JournalScanFile, histPath, scanErr)
	}

	return workspaces
}
