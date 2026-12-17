//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package freehandpostturn

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	cfgFreeHand "github.com/ActiveMemory/ctx/internal/config/freehand"
	cfgGit "github.com/ActiveMemory/ctx/internal/config/git"
	cfgSanitize "github.com/ActiveMemory/ctx/internal/config/sanitize"
	"github.com/ActiveMemory/ctx/internal/config/token"
	"github.com/ActiveMemory/ctx/internal/freehand"
	ctxIo "github.com/ActiveMemory/ctx/internal/io"
	logWarn "github.com/ActiveMemory/ctx/internal/log/warn"
)

// readPayload reads and decodes a FreeHand post_turn JSON payload from
// stdin within bounded size and time limits. Returns a zero-value
// [Payload] on unreadable input, timeout, or malformed JSON.
//
// Parameters:
//   - stdin: input stream to read from
//
// Returns:
//   - Payload: decoded payload or zero value
func readPayload(stdin io.Reader) Payload {
	if !stdinReadable(stdin) {
		return Payload{}
	}

	ch := make(chan []byte, 1)
	go func() {
		raw, readErr := io.ReadAll(
			io.LimitReader(stdin, cfgFreeHand.MaxStdinBytes),
		)
		if readErr != nil {
			ch <- nil
			return
		}
		ch <- raw
	}()

	timer := time.NewTimer(
		time.Duration(cfgFreeHand.StdinReadTimeoutSec) * time.Second,
	)
	defer timer.Stop()

	select {
	case raw := <-ch:
		if len(raw) == 0 {
			return Payload{}
		}
		var p Payload
		if unmarshalErr := json.Unmarshal(raw, &p); unmarshalErr != nil {
			return Payload{}
		}
		return p
	case <-timer.C:
		return Payload{}
	}
}

// stdinReadable reports whether stdin is safe to read without blocking
// indefinitely on an interactive terminal.
//
// Parameters:
//   - stdin: candidate input reader
//
// Returns:
//   - bool: true when stdin is non-nil and not a character device
func stdinReadable(stdin io.Reader) bool {
	if stdin == nil {
		return false
	}
	if f, ok := stdin.(*os.File); ok {
		if f == nil {
			return false
		}
		fi, statErr := f.Stat()
		if statErr == nil && fi.Mode()&os.ModeCharDevice != 0 {
			return false
		}
	}
	return true
}

// dirExists reports whether path exists on disk and is a directory.
//
// Parameters:
//   - path: filesystem path to probe
//
// Returns:
//   - bool: true when path exists and is a directory
func dirExists(path string) bool {
	info, statErr := os.Stat(path)
	return statErr == nil && info.IsDir()
}

// gitBoundary reports whether cur contains a .git directory or
// worktree pointer file.
//
// Parameters:
//   - cur: directory to inspect
//
// Returns:
//   - bool: true when a .git entry exists directly inside cur
func gitBoundary(cur string) bool {
	_, statErr := os.Stat(filepath.Join(cur, cfgGit.DotDir))
	return statErr == nil
}

// sessionDir returns `$FREEHAND_HOME/sessions/<sessionID>`, the
// directory of one FreeHand session. The ID must be a single path
// element: empty IDs, `.`, `..` and IDs holding `/`, `\` or a NUL byte
// are rejected on every operating system, so a hook payload or a
// worker flag can never point ctx outside FreeHand's sessions
// directory.
//
// Parameters:
//   - sessionID: FreeHand session identifier
//
// Returns:
//   - string: the session directory, or "" when the ID is unsafe or
//     FreeHand's home cannot be resolved
func sessionDir(sessionID string) string {
	if sessionID == "" ||
		sessionID == token.Dot ||
		sessionID == token.ParentDir ||
		strings.ContainsAny(
			sessionID,
			cfgSanitize.ForwardSlash+
				cfgSanitize.Backslash+
				cfgSanitize.NullByte,
		) ||
		filepath.Base(sessionID) != sessionID {
		return ""
	}

	home, homeErr := freehand.Home()
	if homeErr != nil {
		return ""
	}
	return filepath.Join(home, cfgFreeHand.DirSessions, sessionID)
}

// resolveSessionProject looks up the repository path recorded under
// `"project"` in the session's `session.json`. FreeHand sets `cwd` to
// a worktree directory for worktree sessions, whereas `session.json`
// preserves the real repository root.
//
// Parameters:
//   - sessDir: FreeHand session directory from [sessionDir]
//
// Returns:
//   - string: trimmed project path from session.json, or "" when the
//     metadata is missing or unreadable
func resolveSessionProject(sessDir string) string {
	raw, readErr := ctxIo.SafeReadUserFile(
		filepath.Join(sessDir, cfgFreeHand.FileSessionJSON),
	)
	if readErr != nil {
		return ""
	}

	var meta sessionMeta
	if unmarshalErr := json.Unmarshal(raw, &meta); unmarshalErr != nil {
		return ""
	}
	return strings.TrimSpace(meta.Project)
}

// warnErr logs a failure of the hook or its worker as a warning
// prefixed with the command name; neither ever fails FreeHand's turn.
//
// Parameters:
//   - err: the failure to log
func warnErr(err error) {
	logWarn.Warn(
		token.FormatString,
		cfgFreeHand.CmdFreeHandPostTurn+token.ColonSpace+err.Error(),
	)
}
