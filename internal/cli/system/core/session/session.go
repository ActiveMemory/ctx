//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package session

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/ActiveMemory/ctx/internal/agy"
	"github.com/ActiveMemory/ctx/internal/cli/system/core/state"
	cfgAgy "github.com/ActiveMemory/ctx/internal/config/agy"
	"github.com/ActiveMemory/ctx/internal/config/file"
	"github.com/ActiveMemory/ctx/internal/config/fs"
	"github.com/ActiveMemory/ctx/internal/config/hook"
	cfgSession "github.com/ActiveMemory/ctx/internal/config/session"
	cfgStats "github.com/ActiveMemory/ctx/internal/config/stats"
	"github.com/ActiveMemory/ctx/internal/config/token"
	"github.com/ActiveMemory/ctx/internal/entity"
	internalIo "github.com/ActiveMemory/ctx/internal/io"
	"github.com/ActiveMemory/ctx/internal/parse"
	"github.com/ActiveMemory/ctx/internal/sanitize"
)

// ReadInput reads and parses the JSON hook input from r.
// Returns a zero-value HookInput on any error (graceful degradation).
// A camelCase sessionId (GitHub Copilot CLI) fills SessionID when
// session_id is absent.
//
// Guards against blocking forever on stdin:
//   - Terminal (character device): returns immediately
//   - Pipe/file with no EOF within 2s: times out and returns zero value
//
// Both cases are harmless - hooks degrade gracefully with zero input.
//
// An Antigravity caller (see [AgyCaller]) maps the Antigravity fields
// onto the common ones, sets agy mode and records the payload's
// hookEventName (see [agy.SetEvent]); any other caller clears both.
// A GitHub Copilot CLI tool event carries the shell command in
// toolArgs; it is copied into ToolInput.Command when tool_input has
// none.
// The session ID of every host then passes through
// [sanitize.SessionID], because it becomes part of state file names.
// ReadInput only parses: it never changes the working directory.
//
// Parameters:
//   - r: Reader to read hook input from
//   - caller: --caller value of the hook command ("" for none)
//
// Returns:
//   - entity.HookInput: Parsed input or zero value
func ReadInput(r io.Reader, caller string) entity.HookInput {
	if f, ok := r.(*os.File); ok {
		fi, readErr := f.Stat()
		if readErr == nil && fi.Mode()&os.ModeCharDevice != 0 {
			return entity.HookInput{}
		}
	}

	type readResult struct {
		data []byte
		err  error
	}
	ch := make(chan readResult, 1)
	go func() {
		data, readErr := io.ReadAll(r)
		ch <- readResult{data, readErr}
	}()

	var input entity.HookInput
	select {
	case res := <-ch:
		if res.err == nil {
			// Acceptable discard: best-effort parse of hook stdin. On
			// malformed or absent input the zero-value input is the
			// intended graceful fallback (the caller tolerates it).
			_ = json.Unmarshal(res.data, &input)
		}
	case <-time.After(hook.StdinReadTimeout * time.Second):
	}

	agyHook := AgyCaller(caller)
	if agyHook {
		if input.SessionID == "" && input.ConversationID != "" {
			input.SessionID = input.ConversationID
		}
		if input.Prompt == "" && input.LastUserInput != "" {
			input.Prompt = input.LastUserInput
		}
		if input.ToolName == "" && input.ToolCall.Name != "" {
			input.ToolName = input.ToolCall.Name
		}
		if input.ToolInput.Command == "" &&
			input.ToolCall.Args.CommandLine != "" {
			input.ToolInput.Command = input.ToolCall.Args.CommandLine
		}
		if input.ToolInput.Command == "" &&
			input.ToolCall.Args.Command != "" {
			input.ToolInput.Command = input.ToolCall.Args.Command
		}
		if input.ToolInput.FilePath == "" &&
			input.ToolCall.Args.Path != "" {
			input.ToolInput.FilePath = input.ToolCall.Args.Path
		}
		if input.ToolInput.FilePath == "" &&
			input.ToolCall.Args.FilePath != "" {
			input.ToolInput.FilePath = input.ToolCall.Args.FilePath
		}
	}
	if input.ToolInput.Command == "" {
		input.ToolInput.Command = toolArgsCommand(input.ToolArgs)
	}
	if input.SessionID == "" {
		input.SessionID = input.SessionIDCamel
	}
	// The ID becomes a state file name: strip path syntax.
	input.SessionID = sanitize.SessionID(input.SessionID)
	if agyHook {
		SetAgyMode(
			true, input.SessionID,
			input.TranscriptPath, input.ModelName,
		)
		agy.SetEvent(input.HookEventName)
	} else {
		SetAgyMode(false, "", "", "")
	}
	return input
}

// ResolveID resolves the session ID for interactive or skill-driven
// commands (`ctx hook pause`, `ctx hook resume`). It checks stdin
// JSON first, falls back to the session ID the calling tool sets in
// its shell commands (hook.SessionIDEnvVars, first non-empty), then
// to the conversation ID Antigravity exports in the shell, and
// last returns cfgSession.IDUnknown.
//
// Parameters:
//   - stdin: File to read input from
//
// Returns:
//   - string: Session ID or cfgSession.IDUnknown
func ResolveID(stdin *os.File) string {
	input := ReadInput(stdin, "")
	if input.SessionID != "" {
		return input.SessionID
	}
	for _, name := range hook.SessionIDEnvVars {
		if id := os.Getenv(name); id != "" {
			return id
		}
	}
	if id := os.Getenv(cfgAgy.EnvConversationID); id != "" {
		return id
	}
	return cfgSession.IDUnknown
}

// LatestPct returns the most recent context window usage percentage
// from the session stats JSONL, and whether that usage is known. A
// stats line without a token count (the transcript had none yet) is
// unknown; a known 0 is under 1% of the window.
// This allows other hooks (e.g., check-persistence) to gate their nudges
// based on actual context window usage without re-reading the JSONL.
//
// Parameters:
//   - sessionID: Session identifier
//
// Returns:
//   - int: Latest context window usage percentage (0-100)
//   - bool: false when there are no stats or the latest line has no
//     token count
func LatestPct(sessionID string) (int, bool) {
	stateDir, dirErr := state.Dir()
	if dirErr != nil {
		return 0, false
	}
	path := filepath.Join(
		stateDir,
		cfgStats.FilePrefix+sessionID+file.ExtJSONL,
	)
	data, readErr := internalIo.SafeReadUserFile(path)
	if readErr != nil {
		return 0, false
	}

	// Scan from the end for the last non-empty line.
	lines := parse.ByteLines(data)
	for i := len(lines) - 1; i >= 0; i-- {
		line := lines[i]
		if len(line) == 0 {
			continue
		}
		var s entity.Stats
		if jsonErr := json.Unmarshal(line, &s); jsonErr != nil {
			continue
		}
		return s.Pct, s.Tokens > 0
	}
	return 0, false
}

// WriteStats appends a JSONL line to .context/state/stats-{sessionID}.jsonl.
// The file is designed for `tail -f` monitoring of token usage across prompts.
// Errors are propagated; see Returns for the rationale.
//
// Parameters:
//   - sessionID: Session identifier
//   - stats: Stats entry to write
//
// Returns:
//   - error: non-nil when marshaling or the append fails. Stats are
//     an audit trail of per-session token usage; surfacing a write
//     failure lets callers honour the log-first principle (do not
//     claim success for a session action whose stats entry never
//     landed).
func WriteStats(sessionID string, stats entity.Stats) error {
	stateDir, dirErr := state.Dir()
	if dirErr != nil {
		return dirErr
	}
	path := filepath.Join(
		stateDir,
		cfgStats.FilePrefix+sessionID+file.ExtJSONL,
	)
	data, marshalErr := json.Marshal(stats)
	if marshalErr != nil {
		return marshalErr
	}
	data = append(data, token.NewlineLF[0])

	return internalIo.AppendBytes(path, data, fs.PermSecret)
}

// ImportCaller reports whether caller is an AI CLI whose SessionEnd hook
// detaches the journal import through `ctx system session-event`
// (Claude Code or Codex) instead of recording an editor session event.
//
// Parameters:
//   - caller: --caller value of the hook command
//
// Returns:
//   - bool: true when --type end should launch the detached import
func ImportCaller(caller string) bool {
	return caller == hook.ToolClaude ||
		caller == hook.ToolClaudeCode ||
		caller == hook.ToolCodex
}
