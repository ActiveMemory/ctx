//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package parser

import (
	"bufio"
	"encoding/json"
	"path/filepath"
	"strings"

	cfgCopilot "github.com/ActiveMemory/ctx/internal/config/copilot"
	"github.com/ActiveMemory/ctx/internal/config/file"
	"github.com/ActiveMemory/ctx/internal/config/session"
	cfgWarn "github.com/ActiveMemory/ctx/internal/config/warn"
	"github.com/ActiveMemory/ctx/internal/entity"
	errParser "github.com/ActiveMemory/ctx/internal/err/parser"
	"github.com/ActiveMemory/ctx/internal/io"
	"github.com/ActiveMemory/ctx/internal/log/warn"
)

// NewCopilotCLI creates a new Copilot CLI session parser.
//
// Returns:
//   - *CopilotCLI: a new parser instance
func NewCopilotCLI() *CopilotCLI {
	return &CopilotCLI{}
}

// Tool returns the tool identifier for this parser.
//
// Returns:
//   - string: the Copilot CLI tool identifier
func (p *CopilotCLI) Tool() string {
	return session.ToolCopilotCLI
}

// Matches returns true if the file appears to be a Copilot CLI session file.
//
// Checks if the file has a .jsonl extension and lives in a directory
// [CopilotCLISessionDirs] lists (the ones the importer scans), and the
// first line contains a valid Copilot CLI message with a role or type
// field.
//
// Parameters:
//   - path: file path to check
//
// Returns:
//   - bool: true if the file is a Copilot CLI session
func (p *CopilotCLI) Matches(path string) bool {
	if !strings.HasSuffix(path, file.ExtJSONL) {
		return false
	}

	// Not under chatSessions, which is VS Code's (the Copilot parser's)
	dir := filepath.Dir(path)
	if strings.Contains(dir, cfgCopilot.DirChatSessions) {
		return false
	}

	// Must lie under a Copilot CLI session directory. The scan walks
	// symlink-resolved directories, so compare resolved roots too.
	sep := string(filepath.Separator)
	inSessionDir := false
	for _, root := range copilotCLIRoots() {
		if strings.HasPrefix(path, root+sep) ||
			strings.HasPrefix(path, resolvedCLIRoot(root)+sep) {
			inSessionDir = true
			break
		}
	}
	if !inSessionDir {
		return false
	}

	// Verify the first line looks like a Copilot CLI session
	f, openErr := io.SafeOpenUserFile(path)
	if openErr != nil {
		return false
	}
	defer func() {
		if cerr := f.Close(); cerr != nil {
			warn.Warn(cfgWarn.Close, path, cerr)
		}
	}()

	scanner := bufio.NewScanner(f)
	buf := make([]byte, 0, cfgCopilot.ScanBufInit)
	scanner.Buffer(buf, cfgCopilot.ScanBufMatchMax)

	if !scanner.Scan() {
		return false
	}

	var msg copilotCLIRawMessage
	if unmarshalErr := json.Unmarshal(
		scanner.Bytes(), &msg,
	); unmarshalErr != nil {
		return false
	}

	// A Copilot CLI session line must have a role and type
	return msg.Role != "" || msg.Type != ""
}

// ParseFile reads a Copilot CLI JSONL session file and returns sessions.
//
// Each file represents one session. Messages are parsed line by line from
// the JSONL file and assembled into a single Session entity.
//
// Parameters:
//   - path: path to the JSONL session file
//
// Returns:
//   - []*entity.Session: the parsed sessions (at most one for Copilot CLI)
//   - error: any error encountered during parsing
func (p *CopilotCLI) ParseFile(path string) ([]*entity.Session, error) {
	f, openErr := io.SafeOpenUserFile(path)
	if openErr != nil {
		return nil, errParser.OpenFile(openErr)
	}
	defer func() {
		if closeErr := f.Close(); closeErr != nil {
			warn.Warn(
				cfgWarn.CopilotClose,
				path, closeErr,
			)
		}
	}()

	scanner := bufio.NewScanner(f)
	buf := make([]byte, 0, cfgCopilot.ScanBufInit)
	scanner.Buffer(buf, cfgCopilot.ScanBufMax)

	var messages []copilotCLIRawMessage

	for scanner.Scan() {
		lineBytes := scanner.Bytes()
		if len(lineBytes) == 0 {
			continue
		}

		var msg copilotCLIRawMessage
		if unmarshalErr := json.Unmarshal(
			lineBytes, &msg,
		); unmarshalErr != nil {
			continue
		}
		messages = append(messages, msg)
	}

	if scanErr := scanner.Err(); scanErr != nil {
		return nil, errParser.ScanFile(scanErr)
	}

	if len(messages) == 0 {
		return nil, nil
	}

	result := p.buildSession(messages, path)
	if result == nil {
		return nil, nil
	}

	return []*entity.Session{result}, nil
}

// ParseLine is not meaningful for Copilot CLI sessions since each file
// represents a complete session. Returns nil for all lines.
//
// Parameters:
//   - line: the raw line bytes (unused)
//
// Returns:
//   - *entity.Message: always nil
//   - string: always empty
//   - error: always nil
func (p *CopilotCLI) ParseLine(_ []byte) (*entity.Message, string, error) {
	return nil, "", nil
}

// CopilotCLISessionDirs returns the directories where Copilot CLI sessions
// may be stored. Checks ~/.copilot/sessions and ~/.copilot/history, and
// on Windows also checks LOCALAPPDATA. Respects $COPILOT_HOME env var.
//
// It also clears the roots [CopilotCLI.Matches] has resolved, so the
// scan that lists these directories resolves them again.
//
// Returns:
//   - []string: paths to session directories found on the system
func CopilotCLISessionDirs() []string {
	resolvedCLIRoots.Clear()
	var dirs []string
	for _, dir := range copilotCLIRoots() {
		if info, statErr := io.SafeStat(dir); statErr == nil && info.IsDir() {
			dirs = append(dirs, dir)
		}
	}
	return dirs
}

// Ensure CopilotCLI implements Session.
var _ Session = (*CopilotCLI)(nil)
