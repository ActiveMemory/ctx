//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package session

import (
	"bufio"
	"bytes"
	"encoding/json"

	"github.com/ActiveMemory/ctx/internal/config/agy"
	"github.com/ActiveMemory/ctx/internal/config/claude"
	"github.com/ActiveMemory/ctx/internal/config/parser"
	"github.com/ActiveMemory/ctx/internal/config/warn"
	"github.com/ActiveMemory/ctx/internal/entity"
	internalIo "github.com/ActiveMemory/ctx/internal/io"
	ctxLog "github.com/ActiveMemory/ctx/internal/log/warn"
)

// assistantUsage extracts the total input token count and model ID
// from one JSONL line when it carries usage data: a Claude Code
// assistant message, or an Antigravity planner response.
//
// Parameters:
//   - line: One raw JSONL line
//
// Returns:
//   - entity.TokenInfo: Input plus cache tokens and model, or zero
//     value for any other line
func assistantUsage(line []byte) entity.TokenInfo {
	// Quick check: skip lines that can't contain usage data
	if !bytes.Contains(line, []byte(claude.FieldInputTokens)) {
		return entity.TokenInfo{}
	}

	var msg jsonlMessage
	if jsonErr := json.Unmarshal(line, &msg); jsonErr != nil {
		return entity.TokenInfo{}
	}

	if bytes.Contains(line, []byte(claude.FieldUsage)) &&
		msg.Message.Role == claude.RoleAssistant {
		u := msg.Message.Usage
		total := u.InputTokens + u.CacheCreationInputTokens +
			u.CacheReadInputTokens
		if total > 0 {
			return entity.TokenInfo{Tokens: total, Model: msg.Message.Model}
		}
	}

	// Antigravity reports input_tokens and cache_read_tokens as
	// separate buckets (its own usage totals add them), so the sum
	// is the prompt size. The step's model is the one that ran; the
	// hook's modelName can be a selection such as "auto".
	if msg.Type == agy.StepTypePlannerResponse || msg.InputTokens > 0 {
		total := msg.InputTokens + msg.CacheReadTokens
		if total > 0 {
			model := msg.Model
			if model == "" {
				model = AgyModelName()
			}
			return entity.TokenInfo{Tokens: total, Model: model}
		}
	}
	return entity.TokenInfo{}
}

// firstUsage reads a JSONL file from the top and returns the total
// input token count of the first assistant message with usage data,
// which is the size of the session's first request.
//
// Parameters:
//   - path: Absolute path to the JSONL file
//
// Returns:
//   - int: Total input tokens of the first request, or 0 if none
//   - error: Non-nil only on I/O errors
func firstUsage(path string) (int, error) {
	f, openErr := internalIo.SafeOpenUserFile(path)
	if openErr != nil {
		return 0, openErr
	}
	defer func() {
		if closeErr := f.Close(); closeErr != nil {
			ctxLog.Warn(warn.Close, path, closeErr)
		}
	}()

	// A line over parser.BufMaxSize before the first reply (a large
	// pasted image) stops the scan with an error: the start stays
	// unknown and the nudge fires as it would without the check.
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, parser.BufInitSize), parser.BufMaxSize)
	for scanner.Scan() {
		if usage := assistantUsage(scanner.Bytes()); usage.Tokens > 0 {
			return usage.Tokens, nil
		}
	}
	return 0, scanner.Err()
}
