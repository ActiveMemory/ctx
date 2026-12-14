//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package session

import (
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/ActiveMemory/ctx/internal/agy"
	"github.com/ActiveMemory/ctx/internal/cli/system/core/counter"
	"github.com/ActiveMemory/ctx/internal/cli/system/core/state"
	cfgAgy "github.com/ActiveMemory/ctx/internal/config/agy"
	"github.com/ActiveMemory/ctx/internal/config/file"
	"github.com/ActiveMemory/ctx/internal/config/fs"
	"github.com/ActiveMemory/ctx/internal/config/hook"
	cfgSession "github.com/ActiveMemory/ctx/internal/config/session"
	"github.com/ActiveMemory/ctx/internal/config/token"
	"github.com/ActiveMemory/ctx/internal/config/warn"
	internalIo "github.com/ActiveMemory/ctx/internal/io"
	ctxLog "github.com/ActiveMemory/ctx/internal/log/warn"
)

var (
	// agyMu guards per-invocation Antigravity session state.
	agyMu sync.Mutex
	// agySessionID holds the Antigravity conversation or session ID.
	agySessionID string
	// agyTranscriptPath holds the path to the transcript JSONL.
	agyTranscriptPath string
	// agyModelName holds the active Antigravity model name.
	agyModelName string
)

// SetAgyMode updates the per-invocation Antigravity state. It also
// resets the hook response state in [agy.SetActive].
//
// Parameters:
//   - mode: true to enable Antigravity mode
//   - sessionID: session identifier
//   - transcriptPath: path to transcript JSONL
//   - modelName: active model name
func SetAgyMode(mode bool, sessionID, transcriptPath, modelName string) {
	agy.SetActive(mode)
	agyMu.Lock()
	defer agyMu.Unlock()
	agySessionID = sessionID
	agyTranscriptPath = transcriptPath
	agyModelName = modelName
}

// Agy returns true if the current session is in Antigravity mode.
// The flag lives in [agy.Active].
//
// Returns:
//   - bool: true if Antigravity mode is active
func Agy() bool {
	return agy.Active()
}

// AgyCaller reports whether a hook command's --caller value names
// Antigravity. The flag is the only agy-mode signal: the hook
// commands in the Antigravity manifest pass it.
//
// Parameters:
//   - caller: --caller value of the hook command
//
// Returns:
//   - bool: true for the Antigravity caller names
func AgyCaller(caller string) bool {
	return caller == hook.ToolAgy || caller == hook.ToolAntigravity
}

// AgyTranscriptPath returns the active Antigravity transcript path.
//
// Returns:
//   - string: transcript JSONL path
func AgyTranscriptPath() string {
	agyMu.Lock()
	defer agyMu.Unlock()
	return agyTranscriptPath
}

// AgyModelName returns the active Antigravity model name.
//
// Returns:
//   - string: model name
func AgyModelName() string {
	agyMu.Lock()
	defer agyMu.Unlock()
	return agyModelName
}

// AddAgyStep records a message step for the Antigravity injectSteps
// response (see [agy.AddStep]).
//
// Parameters:
//   - step: Formatted message string to add
func AddAgyStep(step string) {
	agy.AddStep(step)
}

// QueuePendingAgy appends a nudge to the session's pending queue file.
//
// Parameters:
//   - msg: Nudge text to queue
func QueuePendingAgy(msg string) {
	if msg == "" || !Agy() {
		return
	}
	agyMu.Lock()
	sessionID := agySessionID
	agyMu.Unlock()

	initialized, initErr := state.Initialized()
	if initErr != nil || !initialized {
		return
	}
	stateDir, dirErr := state.Dir()
	if dirErr != nil {
		return
	}
	if sessionID == "" {
		sessionID = cfgSession.IDUnknown
	}
	path := filepath.Join(
		stateDir,
		cfgAgy.PrefixPendingQueue+sessionID+file.ExtTxt,
	)
	payload := []byte(msg + cfgAgy.PendingDelimiter)
	if appendErr := internalIo.AppendBytes(
		path, payload, fs.PermSecret,
	); appendErr != nil {
		ctxLog.Warn(warn.Write, path, appendErr)
	}
}

// DrainPendingAgy reads and removes all pending nudges for the session.
//
// Returns:
//   - []string: List of queued nudge messages
func DrainPendingAgy() []string {
	if !Agy() {
		return nil
	}
	agyMu.Lock()
	sessionID := agySessionID
	agyMu.Unlock()

	initialized, initErr := state.Initialized()
	if initErr != nil || !initialized {
		return nil
	}
	stateDir, dirErr := state.Dir()
	if dirErr != nil {
		return nil
	}
	if sessionID == "" {
		sessionID = cfgSession.IDUnknown
	}
	path := filepath.Join(
		stateDir,
		cfgAgy.PrefixPendingQueue+sessionID+file.ExtTxt,
	)
	// Claim the queue by rename before reading: a failed remove can
	// then never deliver the same nudges twice, and a failed rename
	// leaves the queue for the next drain. Antigravity runs hooks
	// one at a time, so a single claim name is enough.
	claim := path + cfgAgy.SuffixClaim
	if renameErr := internalIo.SafeRename(path, claim); renameErr != nil {
		if !os.IsNotExist(renameErr) {
			ctxLog.Warn(warn.Rename, path, renameErr)
		}
		return nil
	}
	data, readErr := internalIo.SafeReadUserFile(claim)
	if removeErr := os.Remove(claim); removeErr != nil {
		ctxLog.Warn(warn.Remove, claim, removeErr)
	}
	if readErr != nil {
		ctxLog.Warn(warn.Read, claim, readErr)
		return nil
	}
	if len(data) == 0 {
		return nil
	}

	raw := string(data)
	parts := strings.Split(raw, cfgAgy.PendingDelimiter)
	var steps []string
	seen := make(map[string]struct{})
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed == "" {
			continue
		}
		if _, dup := seen[trimmed]; dup {
			continue
		}
		seen[trimmed] = struct{}{}
		steps = append(steps, trimmed)
	}
	return steps
}

// AgyTurnStart reports whether this PreInvocation or PostInvocation
// call is the first of an Antigravity turn for the given check. Both
// events fire once per model call and invocationNum restarts each
// turn, so a turn starts whenever invocationNum does not grow past the
// value this check saw last (0- and 1-based counters both work).
// That invocationNum restarts each turn comes from Antigravity's
// bundled hook reference and has not been observed live (see the
// spec's Verification section). Outside Antigravity mode, or without
// a state directory, it returns true so callers keep their per-call
// behavior. A workspace without .context/ has no state directory, so
// in Antigravity mode callers return before the gate there
// (state.Initialized) instead of acting on every call.
//
// Parameters:
//   - check: Hook name that keys the marker (e.g. hook.Heartbeat)
//   - sessionID: Session identifier
//   - invocationNum: invocationNum from the hook input
//
// Returns:
//   - bool: true when the caller should run its per-turn work
func AgyTurnStart(check, sessionID string, invocationNum int) bool {
	if !Agy() {
		return true
	}
	stateDir, dirErr := state.Dir()
	if dirErr != nil {
		return true
	}
	path := filepath.Join(
		stateDir, cfgAgy.PrefixTurnMarker+check+token.Dash+sessionID,
	)
	_, statErr := os.Stat(path)
	last := counter.Read(path)
	counter.Write(path, invocationNum)
	return statErr != nil || invocationNum <= last
}
