//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package parser

import (
	"bufio"
	"bytes"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	cfgAgy "github.com/ActiveMemory/ctx/internal/config/agy"
	cfgCodex "github.com/ActiveMemory/ctx/internal/config/codex"
	cfgCtx "github.com/ActiveMemory/ctx/internal/config/ctx"
	"github.com/ActiveMemory/ctx/internal/config/env"
	cfgHook "github.com/ActiveMemory/ctx/internal/config/hook"
	cfgHttp "github.com/ActiveMemory/ctx/internal/config/http"
	cfgParser "github.com/ActiveMemory/ctx/internal/config/parser"
	"github.com/ActiveMemory/ctx/internal/config/session"
	"github.com/ActiveMemory/ctx/internal/entity"
	logWarn "github.com/ActiveMemory/ctx/internal/log/warn"
)

func TestAgy_Tool(t *testing.T) {
	p := NewAgy()
	if got := p.Tool(); got != session.ToolAgy {
		t.Errorf("Tool() = %q, want %q", got, session.ToolAgy)
	}
}

func TestAgy_Matches(t *testing.T) {
	p := NewAgy()
	tempDir := t.TempDir()

	// 1. Valid canonical brain/<id>/.system_generated/logs/transcript.jsonl
	logsDir := filepath.Join(
		tempDir, cfgAgy.DirBrain, "conv-1",
		cfgAgy.DirSystemGenerated, cfgAgy.DirLogs,
	)
	if err := os.MkdirAll(logsDir, 0o750); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	validPath := filepath.Join(logsDir, cfgAgy.FileTranscriptJSONL)
	userStep := `{"step_index":0,"source":"USER_EXPLICIT","type":"USER_INPUT",` +
		`"status":"DONE","created_at":"2026-11-06T23:30:04Z",` +
		`"content":"hello"}` + "\n"
	if err := os.WriteFile(validPath, []byte(userStep), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if !p.Matches(validPath) {
		t.Errorf("Matches(%q) = false, want true", validPath)
	}

	// 2. Reject transcript_full.jsonl even with valid content
	fullPath := filepath.Join(logsDir, cfgAgy.FileTranscriptFullJSONL)
	if err := os.WriteFile(fullPath, []byte(userStep), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if p.Matches(fullPath) {
		t.Errorf("Matches(%q) = true, want false (full transcript rejected)", fullPath)
	}

	// 2b. Reject chunk copies, stray brain files, and transcript.jsonl
	// outside the brain layout, even with valid step content.
	for _, dup := range []string{
		filepath.Join(logsDir, "chunks", "transcript", "00000000.jsonl"),
		filepath.Join(logsDir, "chunks", "transcript_full", "00000000.jsonl"),
		filepath.Join(tempDir, cfgAgy.DirBrain, "conv-1", "scratch", "x.jsonl"),
		filepath.Join(tempDir, cfgAgy.FileTranscriptJSONL),
	} {
		if err := os.MkdirAll(filepath.Dir(dup), 0o750); err != nil {
			t.Fatalf("MkdirAll: %v", err)
		}
		if err := os.WriteFile(dup, []byte(userStep), 0o600); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
		if p.Matches(dup) {
			t.Errorf("Matches(%q) = true, want false (not canonical)", dup)
		}
		if got, err := p.ParseFile(dup); err != nil || len(got) != 0 {
			t.Errorf("ParseFile(%q) = %d sessions, %v; want none", dup, len(got), err)
		}
	}

	// 3. Reject non-.jsonl extension
	txtPath := filepath.Join(tempDir, "transcript.txt")
	if err := os.WriteFile(txtPath, []byte(userStep), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if p.Matches(txtPath) {
		t.Errorf("Matches(%q) = true, want false for non-jsonl", txtPath)
	}

	// 4. Reject Claude Code JSONL file
	claudePath := filepath.Join(tempDir, "claude.jsonl")
	claudeLine := `{"parentUuid":"1","sessionId":"s1","type":"user",` +
		`"message":{"role":"user","content":"hi"}}` + "\n"
	if err := os.WriteFile(claudePath, []byte(claudeLine), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if p.Matches(claudePath) {
		t.Errorf("Matches(%q) = true, want false for Claude file", claudePath)
	}

	// 5. Reject Codex rollout JSONL file
	codexPath := filepath.Join(tempDir, "rollout-test.jsonl")
	codexLine := `{"timestamp":"2026-08-23T19:02:47Z","type":"session_meta",` +
		`"payload":{"id":"cx-1","cwd":"/dir"}}` + "\n"
	if err := os.WriteFile(codexPath, []byte(codexLine), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if p.Matches(codexPath) {
		t.Errorf("Matches(%q) = true, want false for Codex file", codexPath)
	}

	// 6. Reject non-existent and empty files
	if p.Matches(filepath.Join(tempDir, "nonexistent.jsonl")) {
		t.Error("Matches(nonexistent) = true, want false")
	}
	emptyPath := filepath.Join(tempDir, "empty.jsonl")
	if err := os.WriteFile(emptyPath, []byte(""), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if p.Matches(emptyPath) {
		t.Error("Matches(empty) = true, want false")
	}
}

func TestAgy_ParseFile(t *testing.T) {
	p := NewAgy()
	tempDir := t.TempDir()

	// Build directory tree:
	// <tempDir>/antigravity-cli/history.jsonl
	// <tempDir>/antigravity-cli/brain/<id>/.system_generated/logs/transcript.jsonl
	convID := "2526ca85-83ee-4a91-b4ea-6be6c421d65b"
	agyCliDir := filepath.Join(tempDir, "antigravity-cli")
	logsDir := filepath.Join(
		agyCliDir, "brain", convID, ".system_generated", "logs",
	)
	if err := os.MkdirAll(logsDir, 0o750); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}

	wsDir := filepath.Join(tempDir, "my-workspace")
	if err := os.MkdirAll(wsDir, 0o750); err != nil {
		t.Fatalf("MkdirAll(wsDir): %v", err)
	}

	// Write history.jsonl
	histPath := filepath.Join(agyCliDir, cfgAgy.FileHistoryJSONL)
	histContent := `{"conversationId":"other-id","workspace":"/other"}` + "\n" +
		`{"conversationId":"` + convID + `","workspace":"` +
		strings.ReplaceAll(wsDir, "\\", "\\\\") + `"}` + "\n"
	if err := os.WriteFile(histPath, []byte(histContent), 0o600); err != nil {
		t.Fatalf("WriteFile(history): %v", err)
	}

	// Write transcript.jsonl with:
	// - USER_INPUT with <USER_REQUEST> and <ADDITIONAL_METADATA>
	// - System-sourced USER_INPUT notification (should be skipped)
	// - PLANNER_RESPONSE with content, thinking, tool_calls, tokens
	// - Partial trailing line (tolerated)
	transcriptPath := filepath.Join(logsDir, cfgAgy.FileTranscriptJSONL)
	lines := []string{
		`{"step_index":0,"source":"USER_EXPLICIT","type":"USER_INPUT",` +
			`"status":"DONE","created_at":"2026-11-06T23:30:00Z",` +
			`"content":"<USER_REQUEST>\nFix the broken parser\n</USER_REQUEST>\n` +
			`<ADDITIONAL_METADATA>\nLocal time: 2026-11-06T23:30:00Z\n</ADDITIONAL_METADATA>"}`,
		`{"step_index":1,"source":"SYSTEM","type":"USER_INPUT",` +
			`"status":"DONE","created_at":"2026-11-06T23:30:02Z",` +
			`"content":"The following is a <SYSTEM_MESSAGE> notification\n` +
			`<SYSTEM_MESSAGE>internal</SYSTEM_MESSAGE>"}`,
		`{"step_index":2,"source":"MODEL","type":"PLANNER_RESPONSE",` +
			`"status":"DONE","created_at":"2026-11-06T23:31:00Z",` +
			`"input_tokens":500,"cache_read_tokens":100,"output_tokens":80,` +
			`"content":"I fixed the parser.","thinking":"Reviewing code...",` +
			`"tool_calls":[{"name":"edit_file","args":{"Path":"parser.go"}}]}`,
		`{"step_index":3,"source":"USER_EXPLICIT","type":"USER_IN`, // Partial trailing line
	}
	content := strings.Join(lines, "\n")
	if err := os.WriteFile(transcriptPath, []byte(content), 0o600); err != nil {
		t.Fatalf("WriteFile(transcript): %v", err)
	}

	sessions, err := p.ParseFile(transcriptPath)
	if err != nil {
		t.Fatalf("ParseFile(%q): %v", transcriptPath, err)
	}
	if len(sessions) != 1 {
		t.Fatalf("len(sessions) = %d, want 1", len(sessions))
	}

	s := sessions[0]
	if s.ID != convID {
		t.Errorf("ID = %q, want %q", s.ID, convID)
	}
	if s.CWD != filepath.Clean(wsDir) {
		t.Errorf("CWD = %q, want %q", s.CWD, filepath.Clean(wsDir))
	}
	if s.Tool != session.ToolAgy {
		t.Errorf("Tool = %q, want %q", s.Tool, session.ToolAgy)
	}
	if s.TurnCount != 1 {
		t.Errorf("TurnCount = %d, want 1 (system msg was skipped)", s.TurnCount)
	}
	if s.FirstUserMsg != "Fix the broken parser" {
		t.Errorf("FirstUserMsg = %q, want %q", s.FirstUserMsg, "Fix the broken parser")
	}
	if s.TotalTokensIn != 600 {
		t.Errorf("TotalTokensIn = %d, want 600 (500+100)", s.TotalTokensIn)
	}
	if s.TotalTokensOut != 80 {
		t.Errorf("TotalTokensOut = %d, want 80", s.TotalTokensOut)
	}
	if s.TotalTokens != 680 {
		t.Errorf("TotalTokens = %d, want 680", s.TotalTokens)
	}

	wantStart, _ := time.Parse(time.RFC3339, "2026-11-06T23:30:00Z")
	wantEnd, _ := time.Parse(time.RFC3339, "2026-11-06T23:31:00Z")
	if !s.StartTime.Equal(wantStart) {
		t.Errorf("StartTime = %v, want %v", s.StartTime, wantStart)
	}
	if !s.EndTime.Equal(wantEnd) {
		t.Errorf("EndTime = %v, want %v", s.EndTime, wantEnd)
	}
	if s.Duration != time.Minute {
		t.Errorf("Duration = %v, want 1m", s.Duration)
	}

	if len(s.Messages) != 2 {
		t.Fatalf("len(Messages) = %d, want 2", len(s.Messages))
	}

	// Verify User Message
	uMsg := s.Messages[0]
	if uMsg.ID != "0" {
		t.Errorf("user msg ID = %q, want 0", uMsg.ID)
	}
	if uMsg.Role != session.RoleUser {
		t.Errorf("user msg Role = %q, want user", uMsg.Role)
	}
	if uMsg.Text != "Fix the broken parser" {
		t.Errorf("user msg Text = %q, want 'Fix the broken parser'", uMsg.Text)
	}

	// Verify Assistant Message
	aMsg := s.Messages[1]
	if aMsg.ID != "2" {
		t.Errorf("assistant msg ID = %q, want 2", aMsg.ID)
	}
	if aMsg.Role != session.RoleAssistant {
		t.Errorf("assistant msg Role = %q, want assistant", aMsg.Role)
	}
	if aMsg.Text != "I fixed the parser." {
		t.Errorf("assistant msg Text = %q", aMsg.Text)
	}
	if aMsg.Thinking != "Reviewing code..." {
		t.Errorf("assistant msg Thinking = %q", aMsg.Thinking)
	}
	if aMsg.TokensIn != 600 {
		t.Errorf("assistant msg TokensIn = %d, want 600", aMsg.TokensIn)
	}
	if aMsg.TokensOut != 80 {
		t.Errorf("assistant msg TokensOut = %d, want 80", aMsg.TokensOut)
	}
	if len(aMsg.ToolUses) != 1 {
		t.Fatalf("len(ToolUses) = %d, want 1", len(aMsg.ToolUses))
	}
	if aMsg.ToolUses[0].Name != "edit_file" {
		t.Errorf("ToolUse Name = %q, want edit_file", aMsg.ToolUses[0].Name)
	}
}

func TestAgy_ParseFile_ZeroProse(t *testing.T) {
	p := NewAgy()
	logsDir := filepath.Join(
		t.TempDir(), cfgAgy.DirBrain, "conv-1",
		cfgAgy.DirSystemGenerated, cfgAgy.DirLogs,
	)
	if err := os.MkdirAll(logsDir, 0o750); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	transcriptPath := filepath.Join(logsDir, cfgAgy.FileTranscriptJSONL)

	// Transcript containing only a system message (no user prose)
	content := `{"step_index":0,"source":"SYSTEM","type":"USER_INPUT",` +
		`"status":"DONE","created_at":"2026-11-06T23:30:00Z",` +
		`"content":"<SYSTEM_MESSAGE>notification only</SYSTEM_MESSAGE>"}` + "\n"
	if err := os.WriteFile(transcriptPath, []byte(content), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	sessions, err := p.ParseFile(transcriptPath)
	if err != nil {
		t.Fatalf("ParseFile: %v", err)
	}
	if sessions != nil {
		t.Errorf("ParseFile with zero prose = %v, want nil", sessions)
	}
}

func TestAgy_ParseFile_URIWorkspace(t *testing.T) {
	p := NewAgy()
	tempDir := t.TempDir()

	convID := "test-uri-conv"
	brainDir := filepath.Join(
		tempDir, "antigravity-cli", "brain", convID, ".system_generated", "logs",
	)
	if err := os.MkdirAll(brainDir, 0o750); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}

	// The space and the literal %41 must both survive: url.Parse
	// decodes %20 and %25 once; a second decode turns %41 into A.
	workspace := filepath.Join(tempDir, "my project 100%41")
	uri := (&url.URL{
		Scheme: cfgHttp.SchemeFile,
		Path:   "/" + strings.TrimPrefix(filepath.ToSlash(workspace), "/"),
	}).String()

	histPath := filepath.Join(tempDir, "antigravity-cli", cfgAgy.FileHistoryJSONL)
	histContent := `{"conversationId":"` + convID +
		`","workspace":"` + uri + `"}` + "\n"
	if err := os.WriteFile(histPath, []byte(histContent), 0o600); err != nil {
		t.Fatalf("WriteFile(history): %v", err)
	}

	transcriptPath := filepath.Join(brainDir, cfgAgy.FileTranscriptJSONL)
	content := `{"step_index":0,"source":"USER_EXPLICIT","type":"USER_INPUT",` +
		`"status":"DONE","created_at":"2026-11-06T23:30:00Z","content":"hello"}` + "\n" +
		`{"step_index":1,"source":"MODEL","type":"PLANNER_RESPONSE",` +
		`"status":"DONE","created_at":"2026-11-06T23:30:01Z","content":"world"}` + "\n"
	if err := os.WriteFile(transcriptPath, []byte(content), 0o600); err != nil {
		t.Fatalf("WriteFile(transcript): %v", err)
	}

	sessions, err := p.ParseFile(transcriptPath)
	if err != nil {
		t.Fatalf("ParseFile: %v", err)
	}
	if len(sessions) != 1 {
		t.Fatalf("len(sessions) = %d, want 1", len(sessions))
	}

	if sessions[0].CWD != workspace {
		t.Errorf("CWD = %q, want %q (from %s)",
			sessions[0].CWD, workspace, uri)
	}
}

func TestAgy_ParseLine(t *testing.T) {
	p := NewAgy()

	// 1. Empty line
	msg, id, err := p.ParseLine(nil)
	if err != nil || msg != nil || id != "" {
		t.Errorf("ParseLine(nil) = (%v, %q, %v), want (nil, '', nil)", msg, id, err)
	}

	// 2. USER_INPUT line
	userLine := []byte(`{"step_index":5,"source":"USER_EXPLICIT","type":"USER_INPUT",` +
		`"status":"DONE","created_at":"2026-11-06T23:30:00Z",` +
		`"content":"<USER_REQUEST>run tests</USER_REQUEST>"}`)
	msg, id, err = p.ParseLine(userLine)
	if err != nil {
		t.Fatalf("ParseLine(user): %v", err)
	}
	if msg == nil || msg.Text != "run tests" || msg.Role != session.RoleUser || id != "" {
		t.Errorf("ParseLine(user) = %+v, id=%q", msg, id)
	}

	// 3. PLANNER_RESPONSE line
	plannerLine := []byte(`{"step_index":6,"source":"MODEL","type":"PLANNER_RESPONSE",` +
		`"status":"DONE","created_at":"2026-11-06T23:31:00Z",` +
		`"input_tokens":100,"output_tokens":50,"content":"done","thinking":"thought",` +
		`"tool_calls":[{"name":"run_command","args":{"CommandLine":"go test"}}]}`)
	msg, _, err = p.ParseLine(plannerLine)
	if err != nil {
		t.Fatalf("ParseLine(planner): %v", err)
	}
	if msg == nil || msg.Text != "done" || msg.Role != session.RoleAssistant {
		t.Errorf("ParseLine(planner) = %+v", msg)
	}
	if msg.TokensIn != 100 || msg.TokensOut != 50 || len(msg.ToolUses) != 1 {
		t.Errorf("ParseLine(planner) tokens/tools unexpected: %+v", msg)
	}

	// 4. GENERIC line
	genericLine := []byte(`{"step_index":7,"source":"MODEL","type":"GENERIC",` +
		`"status":"DONE","created_at":"2026-11-06T23:32:00Z","content":"artifact"}`)
	msg, _, err = p.ParseLine(genericLine)
	if err != nil || msg != nil {
		t.Errorf("ParseLine(generic) = (%v, %v), want (nil, nil)", msg, err)
	}
}

func TestAgy_ScanDirectoryWithErrors_And_FindSessionsForCWD(t *testing.T) {
	tempDir := t.TempDir()
	convID := "agy-scan-test-conv"

	wsDir := filepath.Join(tempDir, "workspace-target")
	if err := os.MkdirAll(wsDir, 0o750); err != nil {
		t.Fatalf("MkdirAll(wsDir): %v", err)
	}

	agyHome := filepath.Join(tempDir, "gemini-home")
	logsDir := filepath.Join(
		agyHome, cfgAgy.DirAntigravityCLI, cfgAgy.DirBrain,
		convID, cfgAgy.DirSystemGenerated, cfgAgy.DirLogs,
	)
	if err := os.MkdirAll(logsDir, 0o750); err != nil {
		t.Fatalf("MkdirAll(logsDir): %v", err)
	}

	histPath := filepath.Join(
		agyHome, cfgAgy.DirAntigravityCLI, cfgAgy.FileHistoryJSONL,
	)
	histLine := `{"conversationId":"` + convID + `","workspace":"` +
		strings.ReplaceAll(wsDir, "\\", "\\\\") + `"}` + "\n"
	if err := os.WriteFile(histPath, []byte(histLine), 0o600); err != nil {
		t.Fatalf("WriteFile(history): %v", err)
	}

	transcriptPath := filepath.Join(logsDir, cfgAgy.FileTranscriptJSONL)
	transcriptContent := `{"step_index":0,"source":"USER_EXPLICIT","type":"USER_INPUT",` +
		`"status":"DONE","created_at":"2026-11-06T12:00:00Z","content":"Do the work"}` + "\n" +
		`{"step_index":1,"source":"MODEL","type":"PLANNER_RESPONSE",` +
		`"status":"DONE","created_at":"2026-11-06T12:01:00Z","input_tokens":40,` +
		`"output_tokens":20,"content":"Work complete"}` + "\n"
	if err := os.WriteFile(transcriptPath, []byte(transcriptContent), 0o600); err != nil {
		t.Fatalf("WriteFile(transcript): %v", err)
	}

	// Copies Antigravity keeps beside the canonical transcript must not
	// become sessions of their own (numeric chunk stems, no workspace).
	for _, dup := range []string{
		filepath.Join(logsDir, cfgAgy.FileTranscriptFullJSONL),
		filepath.Join(logsDir, "chunks", "transcript", "00000000.jsonl"),
		filepath.Join(logsDir, "chunks", "transcript_full", "00000000.jsonl"),
	} {
		if err := os.MkdirAll(filepath.Dir(dup), 0o750); err != nil {
			t.Fatalf("MkdirAll: %v", err)
		}
		if err := os.WriteFile(dup, []byte(transcriptContent), 0o600); err != nil {
			t.Fatalf("WriteFile(%s): %v", dup, err)
		}
	}

	// 1. ScanDirectoryWithErrors
	brainDir := filepath.Join(agyHome, cfgAgy.DirAntigravityCLI, cfgAgy.DirBrain)
	sessions, _, err := ScanDirectoryWithErrors(brainDir, nil)
	if err != nil {
		t.Fatalf("ScanDirectoryWithErrors(%q): %v", brainDir, err)
	}
	if len(sessions) != 1 {
		t.Fatalf("len(sessions) = %d, want 1", len(sessions))
	}
	if sessions[0].ID != convID {
		t.Errorf("session.ID = %q, want %q", sessions[0].ID, convID)
	}
	if sessions[0].CWD != filepath.Clean(wsDir) {
		t.Errorf("session.CWD = %q, want %q", sessions[0].CWD, filepath.Clean(wsDir))
	}

	// 2. FindSessionsForCWD via AGY_HOME
	t.Setenv("USERPROFILE", tempDir)
	t.Setenv("HOME", tempDir)
	t.Setenv("APPDATA", tempDir)
	t.Setenv(cfgAgy.EnvHome, agyHome)

	cwdSessions, cwdErr := FindSessionsForCWD(filepath.Clean(wsDir))
	if cwdErr != nil {
		t.Fatalf("FindSessionsForCWD: %v", cwdErr)
	}
	if len(cwdSessions) != 1 {
		t.Fatalf("len(cwdSessions) = %d, want 1", len(cwdSessions))
	}
	if cwdSessions[0].ID != convID {
		t.Errorf("cwdSessions[0].ID = %q, want %q", cwdSessions[0].ID, convID)
	}
}

func TestAgySessionDirs(t *testing.T) {
	tempDir := t.TempDir()

	// Case 1: uninitialized/missing brain dir
	t.Setenv(cfgAgy.EnvHome, tempDir)
	if got := AgySessionDirs(); got != nil {
		t.Errorf("AgySessionDirs() = %v, want nil when dir missing", got)
	}

	// Case 2: existing brain dir
	brainDir := filepath.Join(tempDir, cfgAgy.DirAntigravityCLI, cfgAgy.DirBrain)
	if err := os.MkdirAll(brainDir, 0o750); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}

	got := AgySessionDirs()
	if len(got) != 1 || got[0] != brainDir {
		t.Errorf("AgySessionDirs() = %v, want [%s]", got, brainDir)
	}
}

// TestAgyTranscripts checks that only each conversation's canonical
// transcript is listed: nothing without brain/, and no entry for a
// conversation without a transcript, a directory in its place, or a
// loose file.
func TestAgyTranscripts(t *testing.T) {
	agyHome := t.TempDir()
	t.Setenv(cfgAgy.EnvHome, agyHome)
	if got := AgyTranscripts(); got != nil {
		t.Errorf("AgyTranscripts() = %v, want nil without brain/", got)
	}

	cliDir := filepath.Join(agyHome, cfgAgy.DirAntigravityCLI)
	want := writeAgyTranscript(t, cliDir, "conv-a", agyHelloSteps)
	brain := filepath.Join(cliDir, cfgAgy.DirBrain)
	// A conversation with no transcript yet, a transcript path that is
	// a directory, and a loose file hold no transcript.
	for _, dir := range []string{
		filepath.Join(brain, "conv-new"),
		filepath.Join(brain, "conv-dir", cfgAgy.DirSystemGenerated,
			cfgAgy.DirLogs, cfgAgy.FileTranscriptJSONL),
	} {
		if err := os.MkdirAll(dir, 0o750); err != nil {
			t.Fatalf("MkdirAll: %v", err)
		}
	}
	stray := filepath.Join(brain, "stray.txt")
	if err := os.WriteFile(stray, []byte("x"), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	got := AgyTranscripts()
	if len(got) != 1 || got[0] != want {
		t.Errorf("AgyTranscripts() = %v, want [%s]", got, want)
	}
}

// TestAgyTranscripts_UnreadableBrain checks that a brain/ that cannot
// be read lists nothing and is logged with its path.
func TestAgyTranscripts_UnreadableBrain(t *testing.T) {
	if runtime.GOOS == env.OSWindows {
		t.Skip("permission semantics differ on windows")
	}
	if os.Geteuid() == 0 {
		t.Skip("root bypasses permission checks")
	}
	agyHome := t.TempDir()
	t.Setenv(cfgAgy.EnvHome, agyHome)
	cliDir := filepath.Join(agyHome, cfgAgy.DirAntigravityCLI)
	writeAgyTranscript(t, cliDir, "conv-a", agyHelloSteps)
	brain := filepath.Join(cliDir, cfgAgy.DirBrain)
	if err := os.Chmod(brain, 0); err != nil {
		t.Fatalf("Chmod: %v", err)
	}
	t.Cleanup(func() {
		_ = os.Chmod(brain, 0o700) //nolint:gosec // dir needs rwx for cleanup
	})

	var buf bytes.Buffer
	defer logWarn.SetSink(&buf)()
	if got := AgyTranscripts(); got != nil {
		t.Errorf("AgyTranscripts() = %v, want nil", got)
	}
	if !strings.Contains(buf.String(), brain) {
		t.Errorf("warning %q does not name %s", buf.String(), brain)
	}
}

// agyFindEnv points every session source FindSessions reads at
// directories under a fresh temp root, which also becomes the working
// directory. It returns the antigravity-cli directory under AGY_HOME.
func agyFindEnv(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	home := filepath.Join(root, "home")
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("APPDATA", filepath.Join(root, "appdata"))
	t.Setenv("LOCALAPPDATA", filepath.Join(root, "localappdata"))
	t.Setenv(cfgCodex.EnvHome, filepath.Join(root, "codex"))
	t.Setenv(cfgHook.EnvCopilotHome, filepath.Join(root, "copilot"))
	agyHome := filepath.Join(root, "agy")
	t.Setenv(cfgAgy.EnvHome, agyHome)
	t.Chdir(root)
	return filepath.Join(agyHome, cfgAgy.DirAntigravityCLI)
}

// TestFindSessions_AgyBrainArtifacts checks that only canonical
// transcripts under brain/ become sessions: a Markdown artifact whose
// H1 passes the session-header check yields no session.
func TestFindSessions_AgyBrainArtifacts(t *testing.T) {
	cliDir := agyFindEnv(t)
	convs := []string{
		"aaaaaaaa-0000-4000-8000-000000000001",
		"bbbbbbbb-0000-4000-8000-000000000002",
	}
	for _, conv := range convs {
		writeAgyTranscript(t, cliDir, conv, agyHelloSteps)
		notes := filepath.Join(cliDir, cfgAgy.DirBrain, conv, "notes.md")
		content := "# Step-by-step plan\n\n## Steps\n\nDo it.\n"
		if err := os.WriteFile(notes, []byte(content), 0o600); err != nil {
			t.Fatalf("WriteFile(%s): %v", notes, err)
		}
		if !NewMarkdownSession().Matches(notes) {
			t.Fatalf("the Markdown parser does not claim %s", notes)
		}
	}

	sessions, err := FindSessions()
	if err != nil {
		t.Fatalf("FindSessions: %v", err)
	}
	got := make(map[string]string, len(sessions))
	for _, s := range sessions {
		got[s.ID] = s.Tool
	}
	if len(sessions) != len(convs) {
		t.Fatalf("FindSessions() ID->tool = %v, want one agy session "+
			"per conversation", got)
	}
	for _, conv := range convs {
		if got[conv] != session.ToolAgy {
			t.Errorf("conversation %s: tool %q, want %q",
				conv, got[conv], session.ToolAgy)
		}
	}
}

// TestFindSessions_AgyTranscripts checks that each canonical transcript
// is parsed and stamped with the stat taken before the read, and that a
// transcript that fails to parse is logged with its path and skipped.
func TestFindSessions_AgyTranscripts(t *testing.T) {
	cliDir := agyFindEnv(t)
	good := writeAgyTranscript(t, cliDir, "conv-ok", agyHelloSteps)
	bad := writeAgyTranscript(t, cliDir, "conv-long",
		agyHelloSteps+overlongLine())

	var buf bytes.Buffer
	defer logWarn.SetSink(&buf)()

	sessions, err := FindSessions()
	if err != nil {
		t.Fatalf("FindSessions: %v", err)
	}
	if len(sessions) != 1 || sessions[0].ID != "conv-ok" {
		t.Fatalf("FindSessions() = %d sessions, want only conv-ok",
			len(sessions))
	}
	st := sessions[0].SourceStat
	if st == nil || st.SourceFile != good ||
		st.Size != int64(len(agyHelloSteps)) {
		t.Errorf("SourceStat = %+v, want size %d of %s",
			st, len(agyHelloSteps), good)
	}
	if got := buf.String(); !strings.Contains(got, bad) ||
		!strings.Contains(got, bufio.ErrTooLong.Error()) {
		t.Errorf("warning = %q, want %s and %q", got, bad, bufio.ErrTooLong)
	}
}

// agyHelloSteps is a two-step transcript: one typed prompt and one
// reply.
const agyHelloSteps = `{"step_index":0,"source":"USER_EXPLICIT",` +
	`"type":"USER_INPUT","status":"DONE",` +
	`"created_at":"2026-11-06T23:30:00Z","content":"hello"}` + "\n" +
	`{"step_index":1,"source":"MODEL","type":"PLANNER_RESPONSE",` +
	`"status":"DONE","created_at":"2026-11-06T23:30:01Z",` +
	`"content":"world"}` + "\n"

// writeAgyTranscript writes content as the canonical transcript of
// conversation id under cliDir (an antigravity-cli directory) and
// returns its path.
func writeAgyTranscript(t *testing.T, cliDir, id, content string) string {
	t.Helper()
	logsDir := filepath.Join(cliDir, cfgAgy.DirBrain, id,
		cfgAgy.DirSystemGenerated, cfgAgy.DirLogs)
	if err := os.MkdirAll(logsDir, 0o750); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	path := filepath.Join(logsDir, cfgAgy.FileTranscriptJSONL)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("WriteFile(transcript): %v", err)
	}
	return path
}

// parseOneAgy parses path with p and returns its single session.
func parseOneAgy(t *testing.T, p *Agy, path string) *entity.Session {
	t.Helper()
	sessions, err := p.ParseFile(path)
	if err != nil {
		t.Fatalf("ParseFile(%s): %v", path, err)
	}
	if len(sessions) != 1 {
		t.Fatalf("ParseFile(%s): %d sessions, want 1", path, len(sessions))
	}
	return sessions[0]
}

// TestAgy_ParseFile_HistoryFixture resolves CWD and Project from a
// history.jsonl with the keys agy 1.5.25 writes: records without a
// conversationId, several records for one conversation, and Windows
// and POSIX workspace paths.
func TestAgy_ParseFile_HistoryFixture(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv(cfgAgy.EnvHome, tmp)
	cliDir := filepath.Join(tmp, cfgAgy.DirAntigravityCLI)
	if err := os.MkdirAll(cliDir, 0o750); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	fixture, readErr := os.ReadFile(
		filepath.Join("testdata", "agy", cfgAgy.FileHistoryJSONL),
	)
	if readErr != nil {
		t.Fatalf("ReadFile(fixture): %v", readErr)
	}
	histPath := filepath.Join(cliDir, cfgAgy.FileHistoryJSONL)
	if err := os.WriteFile(histPath, fixture, 0o600); err != nil {
		t.Fatalf("WriteFile(history): %v", err)
	}

	p := NewAgy()
	tests := []struct{ name, id, want string }{
		{"last record wins", "22222222-2222-4222-8222-222222222222",
			filepath.Clean(`C:\work\demo`)},
		{"single record", "11111111-1111-4111-8111-111111111111",
			filepath.Clean(`C:\work\other`)},
		{"POSIX workspace", "33333333-3333-4333-8333-333333333333",
			filepath.Clean("/work/posix-demo")},
		{"no record", "44444444-4444-4444-8444-444444444444", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := parseOneAgy(t, p,
				writeAgyTranscript(t, cliDir, tt.id, agyHelloSteps))
			if s.ID != tt.id {
				t.Errorf("ID = %q, want %q", s.ID, tt.id)
			}
			if s.CWD != tt.want {
				t.Errorf("CWD = %q, want %q", s.CWD, tt.want)
			}
			wantProject := ""
			if tt.want != "" {
				wantProject = filepath.Base(tt.want)
			}
			if s.Project != wantProject {
				t.Errorf("Project = %q, want %q", s.Project, wantProject)
			}
		})
	}
}

// TestAgy_ParseFile_ReusesHistory checks that one parser decodes
// history.jsonl once and reuses it while the file's size and
// modification time are unchanged, then decodes it again when the
// file changes.
func TestAgy_ParseFile_ReusesHistory(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv(cfgAgy.EnvHome, tmp)
	cliDir := filepath.Join(tmp, cfgAgy.DirAntigravityCLI)
	convA := writeAgyTranscript(t, cliDir, "conv-a", agyHelloSteps)
	convB := writeAgyTranscript(t, cliDir, "conv-b", agyHelloSteps)
	histPath := filepath.Join(cliDir, cfgAgy.FileHistoryJSONL)
	entry := func(id, ws string) string {
		return `{"conversationId":"` + id + `","workspace":"` + ws + `"}` +
			"\n"
	}
	write := func(content string) {
		t.Helper()
		if err := os.WriteFile(histPath, []byte(content), 0o600); err != nil {
			t.Fatalf("WriteFile(history): %v", err)
		}
	}
	p := NewAgy()
	check := func(path, want string) {
		t.Helper()
		want = filepath.Clean(want)
		if got := parseOneAgy(t, p, path).CWD; got != want {
			t.Errorf("CWD(%s) = %q, want %q", path, got, want)
		}
	}

	write(entry("conv-a", "/ws/one") + entry("conv-a", "/ws/two"))
	check(convA, "/ws/two")

	// Same size and mtime: the decoded history is reused, not re-read.
	info, statErr := os.Stat(histPath)
	if statErr != nil {
		t.Fatalf("Stat(history): %v", statErr)
	}
	write(entry("conv-a", "/ws/aaa") + entry("conv-a", "/ws/bbb"))
	mtime := info.ModTime()
	if err := os.Chtimes(histPath, mtime, mtime); err != nil {
		t.Fatalf("Chtimes(history): %v", err)
	}
	check(convA, "/ws/two")

	// An appended record changes the size: the history is decoded again.
	write(entry("conv-a", "/ws/aaa") + entry("conv-a", "/ws/bbb") +
		entry("conv-b", "/ws/three"))
	check(convA, "/ws/bbb")
	check(convB, "/ws/three")
}

// overlongLine returns a JSONL line longer than the parser's scanner
// limit.
func overlongLine() string {
	return `{"display":"` +
		strings.Repeat("x", cfgParser.BufMaxSizeSchema) + `"}` + "\n"
}

// TestAgy_Matches_ScanError checks that a transcript the scanner
// cannot read is not claimed and that the read error is logged.
func TestAgy_Matches_ScanError(t *testing.T) {
	path := writeAgyTranscript(t,
		filepath.Join(t.TempDir(), cfgAgy.DirAntigravityCLI),
		"conv-long", overlongLine())

	var buf bytes.Buffer
	defer logWarn.SetSink(&buf)()

	if NewAgy().Matches(path) {
		t.Error("Matches() = true for an unreadable transcript, want false")
	}
	if got := buf.String(); !strings.Contains(got, path) ||
		!strings.Contains(got, bufio.ErrTooLong.Error()) {
		t.Errorf("warning = %q, want %s and %q", got, path, bufio.ErrTooLong)
	}
}

// TestAgy_ParseFile_HistoryScanError checks that a history.jsonl read
// error is logged and that the records read before it still count.
func TestAgy_ParseFile_HistoryScanError(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv(cfgAgy.EnvHome, tmp)
	cliDir := filepath.Join(tmp, cfgAgy.DirAntigravityCLI)
	path := writeAgyTranscript(t, cliDir, "conv-hist", agyHelloSteps)
	histPath := filepath.Join(cliDir, cfgAgy.FileHistoryJSONL)
	hist := `{"conversationId":"conv-hist","workspace":"/ws/hist"}` +
		"\n" + overlongLine()
	if err := os.WriteFile(histPath, []byte(hist), 0o600); err != nil {
		t.Fatalf("WriteFile(history): %v", err)
	}

	var buf bytes.Buffer
	defer logWarn.SetSink(&buf)()

	s := parseOneAgy(t, NewAgy(), path)
	if want := filepath.Clean("/ws/hist"); s.CWD != want {
		t.Errorf("CWD = %q, want %q", s.CWD, want)
	}
	if got := buf.String(); !strings.Contains(got, histPath) ||
		!strings.Contains(got, bufio.ErrTooLong.Error()) {
		t.Errorf("warning = %q, want %s and %q",
			got, histPath, bufio.ErrTooLong)
	}
}

// TestAgy_ParseFile_HistoryUnreadable checks that a history.jsonl that
// exists but cannot be read is logged instead of ignored, once per
// file version rather than once per transcript, and that the session
// is still imported without a workspace.
func TestAgy_ParseFile_HistoryUnreadable(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv(cfgAgy.EnvHome, tmp)
	cliDir := filepath.Join(tmp, cfgAgy.DirAntigravityCLI)
	convA := writeAgyTranscript(t, cliDir, "conv-a", agyHelloSteps)
	convB := writeAgyTranscript(t, cliDir, "conv-b", agyHelloSteps)
	// A directory named history.jsonl cannot be read as a file on any OS.
	histPath := filepath.Join(cliDir, cfgAgy.FileHistoryJSONL)
	if err := os.Mkdir(histPath, 0o750); err != nil {
		t.Fatalf("Mkdir(history): %v", err)
	}

	var buf bytes.Buffer
	defer logWarn.SetSink(&buf)()

	p := NewAgy()
	for _, path := range []string{convA, convB} {
		if s := parseOneAgy(t, p, path); s.CWD != "" {
			t.Errorf("CWD(%s) = %q, want empty", path, s.CWD)
		}
	}
	got := buf.String()
	if !strings.Contains(got, histPath) ||
		strings.Count(got, cfgCtx.StderrPrefix) != 1 {
		t.Errorf("warnings = %q, want one naming %s", got, histPath)
	}
}

// TestAgy_ParseFile_SystemSourcedSteps checks that USER_INPUT steps
// from a non-user source are not imported as user prose, whatever
// their content looks like.
func TestAgy_ParseFile_SystemSourcedSteps(t *testing.T) {
	content := `{"step_index":0,"source":"SYSTEM","type":"USER_INPUT",` +
		`"status":"DONE","created_at":"2026-11-06T23:30:00Z",` +
		`"content":"injected context packet"}` + "\n" +
		`{"step_index":1,"source":"SYSTEM_SDK","type":"USER_INPUT",` +
		`"status":"DONE","created_at":"2026-11-06T23:30:01Z",` +
		`"content":"injected nudge"}` + "\n" +
		`{"step_index":2,"source":"USER_EXPLICIT","type":"USER_INPUT",` +
		`"status":"DONE","created_at":"2026-11-06T23:30:02Z",` +
		`"content":"<USER_REQUEST>Fix the parser</USER_REQUEST>"}` + "\n"
	path := writeAgyTranscript(t,
		filepath.Join(t.TempDir(), cfgAgy.DirAntigravityCLI),
		"conv-system", content)

	s := parseOneAgy(t, NewAgy(), path)
	if s.FirstUserMsg != "Fix the parser" {
		t.Errorf("FirstUserMsg = %q, want %q", s.FirstUserMsg, "Fix the parser")
	}
	if s.TurnCount != 1 || len(s.Messages) != 1 {
		t.Errorf("TurnCount = %d, messages = %d, want 1 and 1",
			s.TurnCount, len(s.Messages))
	}
}

// TestAgy_ParseFile_SystemOnlyUntagged checks that a transcript whose
// only USER_INPUT step comes from the system yields no session.
func TestAgy_ParseFile_SystemOnlyUntagged(t *testing.T) {
	content := `{"step_index":0,"source":"SYSTEM","type":"USER_INPUT",` +
		`"status":"DONE","created_at":"2026-11-06T23:30:00Z",` +
		`"content":"injected context packet"}` + "\n"
	path := writeAgyTranscript(t,
		filepath.Join(t.TempDir(), cfgAgy.DirAntigravityCLI),
		"conv-system-only", content)

	sessions, err := NewAgy().ParseFile(path)
	if err != nil {
		t.Fatalf("ParseFile: %v", err)
	}
	if sessions != nil {
		t.Errorf("ParseFile with only system steps = %v, want nil", sessions)
	}
}

// TestAgy_ParseFile_HookSystemMessage pins the shapes Antigravity logs
// for hook injections: a systemMessage (the only kind ctx injects) is
// type SYSTEM_MESSAGE from source SYSTEM_SDK, and a userMessage is
// type USER_INPUT from source SYSTEM_SDK. Neither has a tag, and
// neither may become a user turn.
func TestAgy_ParseFile_HookSystemMessage(t *testing.T) {
	p := NewAgy()
	cliDir := filepath.Join(t.TempDir(), cfgAgy.DirAntigravityCLI)

	hookStep := `{"step_index":0,"source":"SYSTEM_SDK",` +
		`"type":"SYSTEM_MESSAGE","status":"DONE",` +
		`"created_at":"2026-11-06T23:29:59Z",` +
		`"content":"The following system message was injected by a ` +
		`SessionStart hook:\nctx context packet"}` + "\n"
	hookUserStep := `{"step_index":1,"source":"SYSTEM_SDK",` +
		`"type":"USER_INPUT","status":"DONE",` +
		`"created_at":"2026-11-06T23:29:59Z",` +
		`"content":"hook user message"}` + "\n"
	userStep := `{"step_index":2,"source":"USER_EXPLICIT",` +
		`"type":"USER_INPUT","status":"DONE",` +
		`"created_at":"2026-11-06T23:30:00Z",` +
		`"content":"<USER_REQUEST>\nFix the parser\n</USER_REQUEST>"}` + "\n"

	mixedPath := writeAgyTranscript(t, cliDir, "conv-mixed",
		hookStep+hookUserStep+userStep)
	hookOnlyPath := writeAgyTranscript(t, cliDir, "conv-hook-only",
		hookStep+hookUserStep)

	if !p.Matches(mixedPath) {
		t.Errorf("Matches(%q) = false, want true", mixedPath)
	}
	s := parseOneAgy(t, p, mixedPath)
	if s.TurnCount != 1 || len(s.Messages) != 1 {
		t.Errorf("TurnCount = %d, len(Messages) = %d, want 1 and 1",
			s.TurnCount, len(s.Messages))
	}
	if s.FirstUserMsg != "Fix the parser" {
		t.Errorf("FirstUserMsg = %q, want %q", s.FirstUserMsg, "Fix the parser")
	}

	// A transcript holding only injected steps has no user prose.
	sessions, err := p.ParseFile(hookOnlyPath)
	if err != nil || sessions != nil {
		t.Errorf("ParseFile(hook only) = (%v, %v), want (nil, nil)",
			sessions, err)
	}

	for _, line := range []string{hookStep, hookUserStep} {
		msg, _, lineErr := p.ParseLine([]byte(line))
		if lineErr != nil || msg != nil {
			t.Errorf("ParseLine(%s) = (%v, %v), want (nil, nil)",
				line, msg, lineErr)
		}
	}
}

// TestAgy_CleanUserContent checks that user text is classified by the
// step's source, not by tags in its content, and that a request runs
// to its last closing tag.
func TestAgy_CleanUserContent(t *testing.T) {
	tests := []struct {
		name     string
		source   string
		content  string
		wantText string
		wantOK   bool
	}{
		{
			"request containing a literal close tag",
			cfgAgy.SourceUserExplicit,
			"<USER_REQUEST>why stop at </USER_REQUEST> here?</USER_REQUEST>\n" +
				"<ADDITIONAL_METADATA>cursor</ADDITIONAL_METADATA>",
			"why stop at </USER_REQUEST> here?",
			true,
		},
		{
			"unwrapped prose mentioning the system tag",
			cfgAgy.SourceUserExplicit,
			"what does <SYSTEM_MESSAGE> mean?",
			"what does <SYSTEM_MESSAGE> mean?",
			true,
		},
		{
			"empty request",
			cfgAgy.SourceUserExplicit,
			"<USER_REQUEST></USER_REQUEST>",
			"",
			true,
		},
		{
			"system step wrapped as a request",
			cfgAgy.SourceSystem,
			"<USER_REQUEST>injected</USER_REQUEST>",
			"",
			false,
		},
		{"hook user message", "SYSTEM_SDK", "injected", "", false},
		{"implicit user step", "USER_IMPLICIT", "hello", "", false},
		{"model step", cfgAgy.SourceModel, "text", "", false},
		{"missing source", "", "text", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			text, ok := cleanUserContent(agyRawStep{
				Source: tt.source, Content: tt.content,
			})
			if text != tt.wantText || ok != tt.wantOK {
				t.Errorf("cleanUserContent = (%q, %v), want (%q, %v)",
					text, ok, tt.wantText, tt.wantOK)
			}
		})
	}
}
