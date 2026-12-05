//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package parser

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	cfgCodex "github.com/ActiveMemory/ctx/internal/config/codex"
	"github.com/ActiveMemory/ctx/internal/config/session"
	"github.com/ActiveMemory/ctx/internal/entity"
	ctxIo "github.com/ActiveMemory/ctx/internal/io"
)

const (
	// codexFixtureProbe is the sanitized real rollout captured from
	// codex 0.148.0 (`codex exec`, one tool call, one reply).
	codexFixtureProbe = "rollout-2026-08-23T12-02-47-" +
		"01a03001-0374-7603-8c61-787b22366b4f.jsonl"
	// codexFixtureInjectedOnly carries developer and Codex-injected
	// user items but no user prose.
	codexFixtureInjectedOnly = "rollout-2026-08-23T13-00-00-" +
		"11111111-0000-4000-8000-000000000001.jsonl"
	// codexFixtureMalformed mixes function_call / local_shell_call
	// items, a compacted line, and two malformed lines.
	codexFixtureMalformed = "rollout-2026-08-23T14-00-00-" +
		"22222222-0000-4000-8000-000000000002.jsonl"
	// codexFixtureForked is a forked rollout that is not a sub-agent
	// (string source, forked_from_id): its own session_meta, then the
	// parent's session_meta and history copied after it, then the
	// fork's own turn.
	codexFixtureForked = "rollout-2026-08-23T15-00-00-" +
		"33333333-0000-4000-8000-000000000003.jsonl"
	// codexFixtureSubagent is a spawned sub-agent rollout in the
	// observed shape (source.subagent.thread_spawn, parent_thread_id):
	// its own meta, then the parent's meta and a copied turn, then its
	// own turn.
	codexFixtureSubagent = "rollout-2026-08-23T23-00-00-" +
		"55555555-0000-4000-8000-000000000005.jsonl"
	// codexFixtureReview is a single-meta review sub-agent rollout
	// (source {"subagent":"review"}).
	codexFixtureReview = "rollout-2026-08-23T23-30-00-" +
		"66666666-0000-4000-8000-000000000006.jsonl"

	// claudeFixtureValid is the Claude Code transcript used by the
	// schema validator tests; a negative case for Codex matching.
	claudeFixtureValid = "valid.jsonl"
)

// codexFixture returns the path of a Codex fixture under
// testdata/codex.
func codexFixture(name string) string {
	return filepath.Join("testdata", "codex", name)
}

// claudeFixture returns the path of a Claude Code fixture from the
// sibling schema package's testdata.
func claudeFixture(name string) string {
	return filepath.Join("..", "schema", "testdata", name)
}

// copyCodexFixture copies a Codex fixture to dst so tests can exercise
// matching and scanning under a different name or directory.
func copyCodexFixture(t *testing.T, name, dst string) {
	t.Helper()
	data, readErr := ctxIo.SafeReadUserFile(codexFixture(name))
	if readErr != nil {
		t.Fatal(readErr)
	}
	if writeErr := ctxIo.SafeWriteFile(dst, data, 0600); writeErr != nil {
		t.Fatal(writeErr)
	}
}

// parseCodexFixture parses a fixture and fails the test unless exactly
// one session comes back.
func parseCodexFixture(t *testing.T, name string) *entity.Session {
	t.Helper()
	sessions, parseErr := NewCodex().ParseFile(codexFixture(name))
	if parseErr != nil {
		t.Fatalf("ParseFile(%s): %v", name, parseErr)
	}
	if len(sessions) != 1 {
		t.Fatalf("expected 1 session from %s, got %d", name, len(sessions))
	}
	return sessions[0]
}

// textMessages returns the messages of the given role that carry
// prose (tool-use and tool-result messages carry none).
func textMessages(s *entity.Session, role string) []entity.Message {
	var out []entity.Message
	for _, m := range s.Messages {
		if m.Role == role && m.Text != "" {
			out = append(out, m)
		}
	}
	return out
}

func TestCodexParser_Matches(t *testing.T) {
	p := NewCodex()

	if !p.Matches(codexFixture(codexFixtureProbe)) {
		t.Error("should match a rollout-*.jsonl fixture")
	}

	// The same content under a non-rollout name is matched by sniffing
	// the leading session_meta line.
	dir := t.TempDir()
	renamed := filepath.Join(dir, "session.jsonl")
	copyCodexFixture(t, codexFixtureProbe, renamed)
	if !p.Matches(renamed) {
		t.Error("should match a renamed rollout via session_meta sniffing")
	}

	// Negative: Claude Code transcript.
	if p.Matches(claudeFixture(claudeFixtureValid)) {
		t.Error("should not match a Claude Code transcript")
	}
	if !NewClaudeCode().Matches(claudeFixture(claudeFixtureValid)) {
		t.Fatal("sanity: Claude parser should match its own fixture")
	}

	// Negative: Markdown file.
	mdFile := filepath.Join(dir, "session.md")
	if writeErr := os.WriteFile(
		mdFile, []byte("# Session: 2026-08-23 - Topic"), 0600,
	); writeErr != nil {
		t.Fatal(writeErr)
	}
	if p.Matches(mdFile) {
		t.Error("should not match a Markdown file")
	}

	// Negative: JSONL that is neither a rollout nor session_meta-led.
	other := filepath.Join(dir, "other.jsonl")
	if writeErr := os.WriteFile(
		other, []byte(`{"foo":"bar"}`), 0600,
	); writeErr != nil {
		t.Fatal(writeErr)
	}
	if p.Matches(other) {
		t.Error("should not match arbitrary JSONL")
	}
}

func TestCodexParser_ParseFile_Probe(t *testing.T) {
	s := parseCodexFixture(t, codexFixtureProbe)

	if s.Tool != session.ToolCodex {
		t.Errorf("Tool = %q, want %q", s.Tool, session.ToolCodex)
	}
	if s.ID != "01a03001-0374-7603-8c61-787b22366b4f" {
		t.Errorf("ID = %q", s.ID)
	}
	if s.CWD != "/home/user/projects/probe" {
		t.Errorf("CWD = %q", s.CWD)
	}
	if s.Project != "probe" {
		t.Errorf("Project = %q", s.Project)
	}
	if s.GitBranch != "main" {
		t.Errorf("GitBranch = %q", s.GitBranch)
	}
	if s.Model != "gpt-5.6-sol" {
		t.Errorf("Model = %q", s.Model)
	}
	if s.Entrypoint != "codex_exec" {
		t.Errorf("Entrypoint = %q", s.Entrypoint)
	}
	if s.SourceFile != codexFixture(codexFixtureProbe) {
		t.Errorf("SourceFile = %q", s.SourceFile)
	}

	wantStart := time.Date(2026, 8, 23, 19, 2, 47, 954_000_000, time.UTC)
	if !s.StartTime.Equal(wantStart) {
		t.Errorf("StartTime = %v, want %v", s.StartTime, wantStart)
	}
	wantEnd := time.Date(2026, 8, 23, 19, 2, 55, 692_000_000, time.UTC)
	if !s.EndTime.Equal(wantEnd) {
		t.Errorf("EndTime = %v, want %v", s.EndTime, wantEnd)
	}
	if s.Duration != wantEnd.Sub(wantStart) {
		t.Errorf("Duration = %v", s.Duration)
	}

	// Exactly one user prose message: the injected
	// <recommended_plugins>/<environment_context> item is dropped.
	wantPrompt := "Read README.md and reply with exactly the single word OK"
	users := textMessages(s, cfgCodex.RoleUser)
	if len(users) != 1 {
		t.Fatalf("expected 1 user message, got %d", len(users))
	}
	if users[0].Text != wantPrompt {
		t.Errorf("user text = %q", users[0].Text)
	}
	// 1 prose turn + 1 tool-result user message (Claude parity).
	if s.TurnCount != 2 {
		t.Errorf("TurnCount = %d, want 2", s.TurnCount)
	}
	if s.FirstUserMsg != wantPrompt {
		t.Errorf("FirstUserMsg = %q", s.FirstUserMsg)
	}

	// Exactly one assistant prose message.
	assistants := textMessages(s, cfgCodex.RoleAssistant)
	if len(assistants) != 1 {
		t.Fatalf("expected 1 assistant message, got %d", len(assistants))
	}
	if assistants[0].Text != "OK" {
		t.Errorf("assistant text = %q", assistants[0].Text)
	}

	// Tool use (custom_tool_call "exec") and its result.
	tools := s.AllToolUses()
	if len(tools) != 1 {
		t.Fatalf("expected 1 tool use, got %d", len(tools))
	}
	if tools[0].Name != "exec" {
		t.Errorf("tool name = %q, want exec", tools[0].Name)
	}
	if tools[0].ID != "call_MM3BLBRuv3UU8upNk9DNU7oA" {
		t.Errorf("tool call id = %q", tools[0].ID)
	}
	var results []entity.ToolResult
	for _, m := range s.Messages {
		results = append(results, m.ToolResults...)
	}
	if len(results) != 1 {
		t.Fatalf("expected 1 tool result, got %d", len(results))
	}
	if results[0].ToolUseID != tools[0].ID {
		t.Errorf("tool result id = %q, want %q", results[0].ToolUseID, tools[0].ID)
	}
	if results[0].Content != "Script completed\nWall time 1.0 seconds\nOutput:\nprobe\n" {
		t.Errorf("tool result content = %q", results[0].Content)
	}
	if results[0].IsError {
		t.Error("probe tool result IsError should be false for exit_code 0")
	}

	// Message order: user, tool-use, tool-result, assistant (developer,
	// injected, reasoning, and event lines contribute nothing).
	if len(s.Messages) != 4 {
		t.Fatalf("expected 4 messages, got %d", len(s.Messages))
	}
	if !s.Messages[0].BelongsToUser() || !s.Messages[1].UsesTools() ||
		len(s.Messages[2].ToolResults) != 1 ||
		!s.Messages[3].BelongsToAssistant() {
		t.Errorf("unexpected message order: %+v", s.Messages)
	}

	// Tokens come from the LAST cumulative token_count event.
	if s.TotalTokensIn != 32328-26112 {
		t.Errorf("TotalTokensIn = %d, want cache-adjusted 6216",
			s.TotalTokensIn)
	}
	if s.TotalTokensOut != 116 {
		t.Errorf("TotalTokensOut = %d, want 116", s.TotalTokensOut)
	}
	if s.TotalTokens != 6216+116 {
		t.Errorf("TotalTokens = %d", s.TotalTokens)
	}
	if s.HasErrors {
		t.Error("HasErrors should be false")
	}
}

func TestCodexParser_ParseFile_InjectedOnly(t *testing.T) {
	sessions, parseErr := NewCodex().ParseFile(
		codexFixture(codexFixtureInjectedOnly),
	)
	if parseErr != nil {
		t.Fatalf("ParseFile: %v", parseErr)
	}
	if sessions != nil {
		t.Errorf("expected nil session for injected-only rollout, got %+v", sessions)
	}
}

func TestCodexParser_ParseFile_Malformed(t *testing.T) {
	s := parseCodexFixture(t, codexFixtureMalformed)

	// session_id fallback when payload.id is absent.
	if s.ID != "22222222-0000-4000-8000-000000000002" {
		t.Errorf("ID = %q", s.ID)
	}
	if s.GitBranch != "feat/codex" {
		t.Errorf("GitBranch = %q", s.GitBranch)
	}
	if s.Model != "gpt-5.5" {
		t.Errorf("Model = %q", s.Model)
	}

	// The injected part is dropped, the prose part survives.
	users := textMessages(s, cfgCodex.RoleUser)
	if len(users) != 1 || users[0].Text != "List the files in this directory" {
		t.Fatalf("user messages = %+v", users)
	}

	// function_call and local_shell_call both become tool uses.
	tools := s.AllToolUses()
	if len(tools) != 2 {
		t.Fatalf("expected 2 tool uses, got %d", len(tools))
	}
	if tools[0].Name != "shell" || tools[0].ID != "call_fc_1" {
		t.Errorf("function_call tool = %+v", tools[0])
	}
	if tools[0].Input != `{"command":["ls","-la"],"workdir":"/home/user/projects/probe"}` {
		t.Errorf("function_call input = %q", tools[0].Input)
	}
	if tools[1].Name != cfgCodex.ItemTypeLocalShellCall || tools[1].ID != "call_ls_1" {
		t.Errorf("local_shell_call tool = %+v", tools[1])
	}
	if tools[1].Input != `{"type":"exec","command":["git","status","--short"],"timeout_ms":10000}` {
		t.Errorf("local_shell_call input = %q", tools[1].Input)
	}

	// String-shaped function_call_output.
	var results []entity.ToolResult
	for _, m := range s.Messages {
		results = append(results, m.ToolResults...)
	}
	if len(results) != 2 {
		t.Fatalf("expected 2 tool results, got %d", len(results))
	}
	if results[0].ToolUseID != "call_fc_1" ||
		results[0].Content != "total 0\ndrwxr-xr-x  2 user user  64 Aug 23 21:00 .\n" {
		t.Errorf("function_call_output = %+v", results[0])
	}
	if results[1].ToolUseID != "call_ls_1" {
		t.Errorf("second tool result = %+v", results[1])
	}
	if results[0].IsError || results[1].IsError {
		t.Errorf("expected IsError=false on both results, got %+v", results)
	}
	if s.HasErrors {
		t.Error("HasErrors should be false when exit_code is 0")
	}

	assistants := textMessages(s, cfgCodex.RoleAssistant)
	if len(assistants) != 1 || assistants[0].Text != "The directory is empty." {
		t.Fatalf("assistant messages = %+v", assistants)
	}

	// user, tool-use, tool-result, tool-use, tool-result, assistant;
	// the two malformed lines, compacted, and reasoning are skipped.
	if len(s.Messages) != 6 {
		t.Errorf("expected 6 messages, got %d", len(s.Messages))
	}
	// 1 prose turn + 2 tool-result user messages (Claude parity).
	if s.TurnCount != 3 {
		t.Errorf("TurnCount = %d, want 3", s.TurnCount)
	}
	if s.TotalTokensIn != 800 || s.TotalTokensOut != 20 {
		t.Errorf("tokens = %d/%d, want cache-adjusted 800/20",
			s.TotalTokensIn, s.TotalTokensOut)
	}

	wantEnd := time.Date(2026, 8, 23, 21, 0, 10, 500_000_000, time.UTC)
	if !s.EndTime.Equal(wantEnd) {
		t.Errorf("EndTime = %v, want %v", s.EndTime, wantEnd)
	}
}

func TestCodexParser_ParseFile_Forked(t *testing.T) {
	s := parseCodexFixture(t, codexFixtureForked)

	// Identity and context come from the first session_meta, the
	// one the rollout was created with, not the parent's copy.
	if s.ID != "33333333-0000-4000-8000-000000000003" {
		t.Errorf("ID = %q, want the fork's own ID", s.ID)
	}
	if s.CWD != "/home/user/projects/probe" || s.Project != "probe" {
		t.Errorf("CWD/Project = %q/%q", s.CWD, s.Project)
	}
	if s.GitBranch != "feat/fork" {
		t.Errorf("GitBranch = %q", s.GitBranch)
	}
	if s.Entrypoint != "codex_cli_rs" {
		t.Errorf("Entrypoint = %q", s.Entrypoint)
	}
	wantStart := time.Date(2026, 8, 23, 22, 0, 0, 0, time.UTC)
	if !s.StartTime.Equal(wantStart) {
		t.Errorf("StartTime = %v, want %v", s.StartTime, wantStart)
	}
	wantEnd := time.Date(2026, 8, 23, 22, 0, 9, 0, time.UTC)
	if !s.EndTime.Equal(wantEnd) || s.Duration != wantEnd.Sub(wantStart) {
		t.Errorf("EndTime/Duration = %v/%v", s.EndTime, s.Duration)
	}

	// The model still follows the latest turn_context.
	if s.Model != "gpt-5.6-sol" {
		t.Errorf("Model = %q", s.Model)
	}

	// The copied history stays part of the fork's transcript.
	if len(s.Messages) != 4 {
		t.Fatalf("expected 4 messages, got %d", len(s.Messages))
	}
	if s.FirstUserMsg != "Summarize the README" {
		t.Errorf("FirstUserMsg = %q", s.FirstUserMsg)
	}
}

func TestCodexParser_ParseFile_Subagent(t *testing.T) {
	// A sub-agent rollout yields no session, like a Claude Code
	// subagents/ transcript, whether or not it copies the parent's
	// history.
	for _, name := range []string{codexFixtureSubagent, codexFixtureReview} {
		sessions, parseErr := NewCodex().ParseFile(codexFixture(name))
		if parseErr != nil {
			t.Fatalf("ParseFile(%s): %v", name, parseErr)
		}
		if sessions != nil {
			t.Errorf("%s: expected no session, got %+v", name, sessions)
		}
	}
}

func TestCodexParser_ParseLine(t *testing.T) {
	p := NewCodex()

	tests := []struct {
		name     string
		line     string
		wantMsg  bool
		wantSess string
		wantErr  bool
		wantRole string
		wantText string
	}{
		{
			name: "empty line",
			line: "",
		},
		{
			name:    "invalid JSON",
			line:    "not json at all",
			wantErr: true,
		},
		{
			name:     "session_meta reports the session ID",
			line:     `{"timestamp":"2026-08-23T19:02:48.054Z","type":"session_meta","payload":{"id":"sess-1","cwd":"/tmp/x"}}`,
			wantSess: "sess-1",
		},
		{
			name:     "session_meta falls back to session_id",
			line:     `{"timestamp":"2026-08-23T19:02:48.054Z","type":"session_meta","payload":{"session_id":"sess-2","cwd":"/tmp/x"}}`,
			wantSess: "sess-2",
		},
		{
			name: "event_msg is skipped",
			line: `{"timestamp":"2026-08-23T19:02:48.054Z","type":"event_msg","payload":{"type":"task_started"}}`,
		},
		{
			name: "developer message is skipped",
			line: `{"timestamp":"2026-08-23T19:02:50.014Z","type":"response_item","payload":{"type":"message","id":"m1","role":"developer","content":[{"type":"input_text","text":"preamble"}]}}`,
		},
		{
			name: "injected user item is skipped",
			line: `{"timestamp":"2026-08-23T19:02:50.014Z","type":"response_item","payload":{"type":"message","id":"m2","role":"user","content":[{"type":"input_text","text":"  <environment_context>\nx\n</environment_context>"}]}}`,
		},
		{
			name:     "user message",
			line:     `{"timestamp":"2026-08-23T19:02:50.030Z","type":"response_item","payload":{"type":"message","id":"m3","role":"user","content":[{"type":"input_text","text":"hello"},{"type":"input_text","text":"world"}]}}`,
			wantMsg:  true,
			wantRole: cfgCodex.RoleUser,
			wantText: "hello\nworld",
		},
		{
			name:     "assistant message",
			line:     `{"timestamp":"2026-08-23T19:02:55.268Z","type":"response_item","payload":{"type":"message","id":"m4","role":"assistant","content":[{"type":"output_text","text":"OK"}]}}`,
			wantMsg:  true,
			wantRole: cfgCodex.RoleAssistant,
			wantText: "OK",
		},
		{
			name:     "function_call becomes a tool use",
			line:     `{"timestamp":"2026-08-23T19:02:53.343Z","type":"response_item","payload":{"type":"function_call","id":"fc","call_id":"c1","name":"shell","arguments":"{}"}}`,
			wantMsg:  true,
			wantRole: cfgCodex.RoleAssistant,
		},
		{
			name:     "function_call_output becomes a tool result",
			line:     `{"timestamp":"2026-08-23T19:02:54.338Z","type":"response_item","payload":{"type":"function_call_output","id":"fco","call_id":"c1","output":"done"}}`,
			wantMsg:  true,
			wantRole: cfgCodex.RoleUser,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg, sessID, parseErr := p.ParseLine([]byte(tt.line))
			if (parseErr != nil) != tt.wantErr {
				t.Fatalf("ParseLine() error = %v, wantErr %v", parseErr, tt.wantErr)
			}
			if sessID != tt.wantSess {
				t.Errorf("sessionID = %q, want %q", sessID, tt.wantSess)
			}
			if !tt.wantMsg {
				if msg != nil {
					t.Errorf("ParseLine() returned %+v, want nil", msg)
				}
				return
			}
			if msg == nil {
				t.Fatal("ParseLine() returned nil message, want non-nil")
				return
			}
			if msg.Role != tt.wantRole {
				t.Errorf("msg.Role = %q, want %q", msg.Role, tt.wantRole)
			}
			if msg.Text != tt.wantText {
				t.Errorf("msg.Text = %q, want %q", msg.Text, tt.wantText)
			}
		})
	}
}

func TestCodexSessionDirs(t *testing.T) {
	// Absent: CODEX_HOME points at a directory with no sessions/.
	empty := t.TempDir()
	t.Setenv(cfgCodex.EnvHome, empty)
	if got := CodexSessionDirs(); got != nil {
		t.Errorf("expected nil for missing sessions dir, got %v", got)
	}

	// Present: CODEX_HOME/sessions exists.
	home := t.TempDir()
	sessions := filepath.Join(home, cfgCodex.DirSessions)
	if mkErr := os.MkdirAll(sessions, 0750); mkErr != nil {
		t.Fatal(mkErr)
	}
	t.Setenv(cfgCodex.EnvHome, home)
	got := CodexSessionDirs()
	if len(got) != 1 || got[0] != sessions {
		t.Errorf("CodexSessionDirs() = %v, want [%s]", got, sessions)
	}

	// A file at the sessions path is not a directory.
	fileHome := t.TempDir()
	if writeErr := os.WriteFile(
		filepath.Join(fileHome, cfgCodex.DirSessions), []byte("x"), 0600,
	); writeErr != nil {
		t.Fatal(writeErr)
	}
	t.Setenv(cfgCodex.EnvHome, fileHome)
	if got := CodexSessionDirs(); got != nil {
		t.Errorf("expected nil when sessions is a file, got %v", got)
	}
}

func TestCodexParser_RegistryDispatch(t *testing.T) {
	sessions, parseErr := ParseFile(codexFixture(codexFixtureProbe))
	if parseErr != nil {
		t.Fatalf("ParseFile (auto-detect): %v", parseErr)
	}
	if len(sessions) != 1 {
		t.Fatalf("expected 1 session, got %d", len(sessions))
	}
	if sessions[0].Tool != session.ToolCodex {
		t.Errorf("Tool = %q, want %q", sessions[0].Tool, session.ToolCodex)
	}

	if find(session.ToolCodex) == nil {
		t.Error("expected Codex parser in registry")
	}

	// The Claude fixture still dispatches to the Claude parser.
	claudeSessions, claudeErr := ParseFile(claudeFixture(claudeFixtureValid))
	if claudeErr != nil {
		t.Fatalf("ParseFile (Claude): %v", claudeErr)
	}
	if len(claudeSessions) == 0 || claudeSessions[0].Tool != session.ToolClaudeCode {
		t.Errorf("Claude fixture dispatched to %+v", claudeSessions)
	}
}

func TestCodexParser_ScanNestedSessionsDir(t *testing.T) {
	// Rollouts nest as sessions/YYYY/MM/DD; ScanDirectoryWithErrors must find
	// them through CodexSessionDirs' single root.
	home := t.TempDir()
	day := filepath.Join(home, cfgCodex.DirSessions, "2026", "08", "23")
	if mkErr := os.MkdirAll(day, 0750); mkErr != nil {
		t.Fatal(mkErr)
	}
	copyCodexFixture(t, codexFixtureProbe, filepath.Join(day, codexFixtureProbe))
	t.Setenv(cfgCodex.EnvHome, home)

	dirs := CodexSessionDirs()
	if len(dirs) != 1 {
		t.Fatalf("CodexSessionDirs() = %v", dirs)
	}
	sessions, _, scanErr := ScanDirectoryWithErrors(dirs[0], nil)
	if scanErr != nil {
		t.Fatalf("ScanDirectoryWithErrors: %v", scanErr)
	}
	if len(sessions) != 1 || sessions[0].Tool != session.ToolCodex {
		t.Errorf("ScanDirectoryWithErrors found %+v", sessions)
	}
}

func TestIsSubagentTranscript(t *testing.T) {
	dir := t.TempDir()

	// Renamed sub-agent rollout is detected via its first non-empty line.
	renamedSub := filepath.Join(dir, "custom.jsonl")
	copyCodexFixture(t, codexFixtureSubagent, renamedSub)

	// Non-rollout file whose sub-agent session_meta is past line 1 stops at 1.
	lateNonRollout := filepath.Join(dir, "other.jsonl")
	if err := os.WriteFile(lateNonRollout, []byte(
		"{\"type\":\"user\"}\n"+
			"{\"type\":\"session_meta\",\"payload\":{\"id\":\"x\","+
			"\"source\":{\"subagent\":\"review\"}}}\n",
	), 0o600); err != nil {
		t.Fatal(err)
	}

	// Rollout file with a leading malformed line still finds session_meta.
	lateRollout := filepath.Join(dir, cfgCodex.RolloutPrefix+"late.jsonl")
	if err := os.WriteFile(lateRollout, []byte(
		"not-json\n"+
			"{\"type\":\"session_meta\",\"payload\":{\"id\":\"x\","+
			"\"source\":{\"subagent\":\"review\"}}}\n",
	), 0o600); err != nil {
		t.Fatal(err)
	}

	// Forked rollout with a normal first session_meta followed by a sub-agent
	// session_meta returns false (only the first session_meta owns the file).
	normalFirst := filepath.Join(dir, cfgCodex.RolloutPrefix+"norm.jsonl")
	if err := os.WriteFile(normalFirst, []byte(
		"{\"type\":\"session_meta\",\"payload\":{\"id\":\"parent\","+
			"\"source\":\"cli\"}}\n"+
			"{\"type\":\"session_meta\",\"payload\":{\"id\":\"child\","+
			"\"source\":{\"subagent\":\"review\"}}}\n",
	), 0o600); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name string
		path string
		want bool
	}{
		{"spawned subagent fixture", codexFixture(codexFixtureSubagent), true},
		{"review subagent fixture", codexFixture(codexFixtureReview), true},
		{"renamed subagent on line 1", renamedSub, true},
		{"rollout with leading bad line", lateRollout, true},
		{"probe root rollout", codexFixture(codexFixtureProbe), false},
		{"forked non-subagent rollout", codexFixture(codexFixtureForked), false},
		{"normal first meta before subagent meta", normalFirst, false},
		{"claude transcript", claudeFixture(claudeFixtureValid), false},
		{"non-rollout subagent past line 1", lateNonRollout, false},
		{"missing file", filepath.Join(dir, "absent.jsonl"), false},
		{"non-jsonl file", filepath.Join(dir, "note.md"), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsSubagentTranscript(tt.path); got != tt.want {
				t.Errorf("IsSubagentTranscript(%s) = %v, want %v",
					tt.path, got, tt.want)
			}
		})
	}
}

// writeRolloutLines writes a synthetic Codex rollout JSONL file in a
// temp directory and parses it, asserting exactly one session.
func writeAndParseRollout(
	t *testing.T, p *Codex, lines []string,
) *entity.Session {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "rollout-2026-12-05T10-00-00-test.jsonl")
	data := []byte(strings.Join(lines, "\n") + "\n")
	if writeErr := ctxIo.SafeWriteFile(path, data, 0600); writeErr != nil {
		t.Fatal(writeErr)
	}
	sessions, parseErr := p.ParseFile(path)
	if parseErr != nil {
		t.Fatalf("ParseFile: %v", parseErr)
	}
	if len(sessions) != 1 {
		t.Fatalf("expected 1 session, got %d", len(sessions))
	}
	return sessions[0]
}

// allToolResults collects every ToolResult across a session's messages
// in chronological order.
func allToolResults(s *entity.Session) []entity.ToolResult {
	var out []entity.ToolResult
	for _, m := range s.Messages {
		out = append(out, m.ToolResults...)
	}
	return out
}

func TestCodexParser_ToolResultIsError_ItemCompleted(t *testing.T) {
	t.Run("between call and output: non-zero then zero exit_code", func(t *testing.T) {
		s := writeAndParseRollout(t, NewCodex(), []string{
			`{"timestamp":"2026-12-05T10:00:00Z","type":"session_meta","payload":{"id":"sess-shape-a1","cwd":"/tmp/proj"}}`,
			`{"timestamp":"2026-12-05T10:00:01Z","type":"response_item","payload":{"type":"message","id":"m1","role":"user","content":[{"type":"input_text","text":"Run the tests"}]}}`,
			`{"timestamp":"2026-12-05T10:00:02Z","type":"response_item","payload":{"type":"custom_tool_call","id":"ctc1","call_id":"call_fail","name":"exec","input":"go test ./..."}}`,
			`{"timestamp":"2026-12-05T10:00:03Z","type":"event_msg","payload":{"type":"item_completed","item":{"type":"CommandExecution","id":"exec-1","exit_code":1}}}`,
			`{"timestamp":"2026-12-05T10:00:04Z","type":"response_item","payload":{"type":"custom_tool_call_output","id":"ctco1","call_id":"call_fail","output":[{"type":"input_text","text":"Script completed\nWall time 0.5 seconds\nOutput:\nFAIL\n"}]}}`,
			`{"timestamp":"2026-12-05T10:00:05Z","type":"response_item","payload":{"type":"custom_tool_call","id":"ctc2","call_id":"call_ok","name":"exec","input":"go test -short ./..."}}`,
			`{"timestamp":"2026-12-05T10:00:06Z","type":"event_msg","payload":{"type":"item_completed","item":{"type":"CommandExecution","id":"exec-2","exit_code":0}}}`,
			`{"timestamp":"2026-12-05T10:00:07Z","type":"response_item","payload":{"type":"custom_tool_call_output","id":"ctco2","call_id":"call_ok","output":[{"type":"input_text","text":"Script completed\nWall time 0.2 seconds\nOutput:\nPASS\n"}]}}`,
		})

		if !s.HasErrors {
			t.Error("expected Session.HasErrors = true")
		}
		results := allToolResults(s)
		if len(results) != 2 {
			t.Fatalf("expected 2 tool results, got %d", len(results))
		}
		if results[0].ToolUseID != "call_fail" || !results[0].IsError {
			t.Errorf("results[0] = %+v, want call_fail with IsError=true", results[0])
		}
		if results[1].ToolUseID != "call_ok" || results[1].IsError {
			t.Errorf("results[1] = %+v, want call_ok with IsError=false", results[1])
		}
	})

	t.Run("after tool result: non-zero and zero exit_code", func(t *testing.T) {
		s := writeAndParseRollout(t, NewCodex(), []string{
			`{"timestamp":"2026-12-05T10:01:00Z","type":"session_meta","payload":{"id":"sess-shape-a2","cwd":"/tmp/proj"}}`,
			`{"timestamp":"2026-12-05T10:01:01Z","type":"response_item","payload":{"type":"message","id":"m1","role":"user","content":[{"type":"input_text","text":"Check status"}]}}`,
			`{"timestamp":"2026-12-05T10:01:02Z","type":"response_item","payload":{"type":"custom_tool_call","id":"ctc1","call_id":"call_after_fail","name":"exec","input":"false"}}`,
			`{"timestamp":"2026-12-05T10:01:03Z","type":"response_item","payload":{"type":"custom_tool_call_output","id":"ctco1","call_id":"call_after_fail","output":"Script completed\nOutput:\nboom\n"}}`,
			`{"timestamp":"2026-12-05T10:01:04Z","type":"event_msg","payload":{"type":"item_completed","item":{"type":"CommandExecution","id":"exec-after-1","exit_code":2}}}`,
			`{"timestamp":"2026-12-05T10:01:05Z","type":"response_item","payload":{"type":"custom_tool_call","id":"ctc2","call_id":"call_after_ok","name":"exec","input":"true"}}`,
			`{"timestamp":"2026-12-05T10:01:06Z","type":"response_item","payload":{"type":"custom_tool_call_output","id":"ctco2","call_id":"call_after_ok","output":"Script completed\nOutput:\nok\n"}}`,
			`{"timestamp":"2026-12-05T10:01:07Z","type":"event_msg","payload":{"type":"item_completed","item":{"type":"CommandExecution","id":"exec-after-2","exit_code":0}}}`,
		})

		if !s.HasErrors {
			t.Error("expected Session.HasErrors = true")
		}
		results := allToolResults(s)
		if len(results) != 2 {
			t.Fatalf("expected 2 tool results, got %d", len(results))
		}
		if results[0].ToolUseID != "call_after_fail" || !results[0].IsError {
			t.Errorf("results[0] = %+v, want IsError=true", results[0])
		}
		if results[1].ToolUseID != "call_after_ok" || results[1].IsError {
			t.Errorf("results[1] = %+v, want IsError=false", results[1])
		}
	})

	t.Run("parallel apply_patch and exec binds exit_code to exec only", func(t *testing.T) {
		s := writeAndParseRollout(t, NewCodex(), []string{
			`{"timestamp":"2026-12-05T10:02:00Z","type":"session_meta","payload":{"id":"sess-parallel","cwd":"/tmp/proj"}}`,
			`{"timestamp":"2026-12-05T10:02:01Z","type":"response_item","payload":{"type":"message","id":"m1","role":"user","content":[{"type":"input_text","text":"Patch and test"}]}}`,
			`{"timestamp":"2026-12-05T10:02:02Z","type":"response_item","payload":{"type":"custom_tool_call","id":"ctc1","call_id":"call_patch","name":"apply_patch","input":"*** Begin Patch"}}`,
			`{"timestamp":"2026-12-05T10:02:03Z","type":"response_item","payload":{"type":"custom_tool_call","id":"ctc2","call_id":"call_exec","name":"exec","input":"go test"}}`,
			`{"timestamp":"2026-12-05T10:02:04Z","type":"event_msg","payload":{"type":"item_completed","item":{"type":"CommandExecution","id":"exec-par","exit_code":1}}}`,
			`{"timestamp":"2026-12-05T10:02:05Z","type":"response_item","payload":{"type":"custom_tool_call_output","id":"ctco1","call_id":"call_patch","output":"Success. Updated files."}}`,
			`{"timestamp":"2026-12-05T10:02:06Z","type":"response_item","payload":{"type":"custom_tool_call_output","id":"ctco2","call_id":"call_exec","output":"FAIL"}}`,
		})

		results := allToolResults(s)
		if len(results) != 2 {
			t.Fatalf("expected 2 tool results, got %d", len(results))
		}
		if results[0].ToolUseID != "call_patch" || results[0].IsError {
			t.Errorf("apply_patch result = %+v, want IsError=false", results[0])
		}
		if results[1].ToolUseID != "call_exec" || !results[1].IsError {
			t.Errorf("exec result = %+v, want IsError=true", results[1])
		}
	})
}

func TestCodexParser_ToolResultIsError_InlineOutput(t *testing.T) {
	t.Run("JSON metadata exit_code non-zero sets IsError and HasErrors", func(t *testing.T) {
		s := writeAndParseRollout(t, NewCodex(), []string{
			`{"timestamp":"2026-12-05T11:00:00Z","type":"session_meta","payload":{"id":"sess-shape-b1","cwd":"/tmp/proj"}}`,
			`{"timestamp":"2026-12-05T11:00:01Z","type":"response_item","payload":{"type":"message","id":"m1","role":"user","content":[{"type":"input_text","text":"Build project"}]}}`,
			`{"timestamp":"2026-12-05T11:00:02Z","type":"response_item","payload":{"type":"local_shell_call","id":"lsc1","call_id":"call_ls_fail","action":{"type":"exec","command":["go","build"]}}}`,
			`{"timestamp":"2026-12-05T11:00:03Z","type":"response_item","payload":{"type":"function_call_output","id":"fco1","call_id":"call_ls_fail","output":"{\"output\":\"undefined: foo\",\"metadata\":{\"exit_code\":2,\"duration_seconds\":0.1}}"}}`,
			`{"timestamp":"2026-12-05T11:00:04Z","type":"response_item","payload":{"type":"local_shell_call","id":"lsc2","call_id":"call_ls_ok","action":{"type":"exec","command":["go","build"]}}}`,
			`{"timestamp":"2026-12-05T11:00:05Z","type":"response_item","payload":{"type":"function_call_output","id":"fco2","call_id":"call_ls_ok","output":"{\"output\":\"Exit code: 1 mentioned in docs\",\"metadata\":{\"exit_code\":0,\"duration_seconds\":0.1}}"}}`,
		})

		if !s.HasErrors {
			t.Error("expected Session.HasErrors = true")
		}
		results := allToolResults(s)
		if len(results) != 2 {
			t.Fatalf("expected 2 tool results, got %d", len(results))
		}
		if !results[0].IsError {
			t.Errorf("results[0] = %+v, want IsError=true for metadata.exit_code=2", results[0])
		}
		if results[1].IsError {
			t.Errorf("results[1] = %+v, want IsError=false for metadata.exit_code=0", results[1])
		}
	})

	t.Run("JSON metadata exit_code zero keeps Session.HasErrors false", func(t *testing.T) {
		s := writeAndParseRollout(t, NewCodex(), []string{
			`{"timestamp":"2026-12-05T11:01:00Z","type":"session_meta","payload":{"id":"sess-shape-b0","cwd":"/tmp/proj"}}`,
			`{"timestamp":"2026-12-05T11:01:01Z","type":"response_item","payload":{"type":"message","id":"m1","role":"user","content":[{"type":"input_text","text":"Status"}]}}`,
			`{"timestamp":"2026-12-05T11:01:02Z","type":"response_item","payload":{"type":"function_call","id":"fc1","call_id":"call_fc_ok","name":"shell","arguments":"{\"command\":[\"git\",\"status\"]}"}}`,
			`{"timestamp":"2026-12-05T11:01:03Z","type":"response_item","payload":{"type":"function_call_output","id":"fco1","call_id":"call_fc_ok","output":"{\"output\":\"clean\",\"metadata\":{\"exit_code\":0,\"duration_seconds\":0.05}}"}}`,
		})

		if s.HasErrors {
			t.Error("expected Session.HasErrors = false")
		}
		results := allToolResults(s)
		if len(results) != 1 || results[0].IsError {
			t.Errorf("results = %+v, want 1 result with IsError=false", results)
		}
	})

	t.Run("plain-text exit status headers", func(t *testing.T) {
		s := writeAndParseRollout(t, NewCodex(), []string{
			`{"timestamp":"2026-12-05T11:02:00Z","type":"session_meta","payload":{"id":"sess-shape-b-text","cwd":"/tmp/proj"}}`,
			`{"timestamp":"2026-12-05T11:02:01Z","type":"response_item","payload":{"type":"message","id":"m1","role":"user","content":[{"type":"input_text","text":"Run commands"}]}}`,
			`{"timestamp":"2026-12-05T11:02:02Z","type":"response_item","payload":{"type":"function_call","id":"fc1","call_id":"c_proc_fail","name":"exec_command","arguments":"{}"}}`,
			`{"timestamp":"2026-12-05T11:02:03Z","type":"response_item","payload":{"type":"function_call_output","id":"fco1","call_id":"c_proc_fail","output":"Chunk ID: a1\nWall time: 0.05 seconds\nProcess exited with code 127\nOutput:\nsh: missing: not found\n"}}`,
			`{"timestamp":"2026-12-05T11:02:04Z","type":"response_item","payload":{"type":"function_call","id":"fc2","call_id":"c_exit_fail","name":"shell","arguments":"{}"}}`,
			`{"timestamp":"2026-12-05T11:02:05Z","type":"response_item","payload":{"type":"function_call_output","id":"fco2","call_id":"c_exit_fail","output":"Exit code: 1\nWall time: 0.1 seconds\nOutput:\nfatal: bad flag\n"}}`,
			`{"timestamp":"2026-12-05T11:02:06Z","type":"response_item","payload":{"type":"function_call","id":"fc3","call_id":"c_proc_ok","name":"exec_command","arguments":"{}"}}`,
			`{"timestamp":"2026-12-05T11:02:07Z","type":"response_item","payload":{"type":"function_call_output","id":"fco3","call_id":"c_proc_ok","output":"Chunk ID: a2\nWall time: 0.02 seconds\nProcess exited with code 0\nOutput:\nExit code: 1 inside file body\n"}}`,
		})

		if !s.HasErrors {
			t.Error("expected Session.HasErrors = true")
		}
		results := allToolResults(s)
		if len(results) != 3 {
			t.Fatalf("expected 3 tool results, got %d", len(results))
		}
		if !results[0].IsError {
			t.Errorf("c_proc_fail IsError = false, want true")
		}
		if !results[1].IsError {
			t.Errorf("c_exit_fail IsError = false, want true")
		}
		if results[2].IsError {
			t.Errorf("c_proc_ok IsError = true, want false when header exit code is 0")
		}
	})

	t.Run("plain-text without Output separator bounds header scan", func(t *testing.T) {
		s := writeAndParseRollout(t, NewCodex(), []string{
			`{"timestamp":"2026-12-05T11:03:00Z","type":"session_meta","payload":{"id":"sess-shape-b-no-sep","cwd":"/tmp/proj"}}`,
			`{"timestamp":"2026-12-05T11:03:01Z","type":"response_item","payload":{"type":"message","id":"m1","role":"user","content":[{"type":"input_text","text":"Inspect log output"}]}}`,
			`{"timestamp":"2026-12-05T11:03:02Z","type":"response_item","payload":{"type":"function_call","id":"fc1","call_id":"c_body_line10","name":"exec_command","arguments":"{}"}}`,
			`{"timestamp":"2026-12-05T11:03:03Z","type":"response_item","payload":{"type":"function_call_output","id":"fco1","call_id":"c_body_line10","output":"line 1\nline 2\nline 3\nline 4\nline 5\nline 6\nline 7\nline 8\nline 9\nExit code: 1\n"}}`,
			`{"timestamp":"2026-12-05T11:03:04Z","type":"response_item","payload":{"type":"function_call","id":"fc2","call_id":"c_hdr_line2","name":"exec_command","arguments":"{}"}}`,
			`{"timestamp":"2026-12-05T11:03:05Z","type":"response_item","payload":{"type":"function_call_output","id":"fco2","call_id":"c_hdr_line2","output":"Chunk ID: a9\nExit code: 1\nWall time: 0.1 seconds\n"}}`,
		})

		results := allToolResults(s)
		if len(results) != 2 {
			t.Fatalf("expected 2 tool results, got %d", len(results))
		}
		if results[0].ToolUseID != "c_body_line10" || results[0].IsError {
			t.Errorf("c_body_line10 IsError = %v, want false when Exit code: 1 is on line 10 without Output: separator", results[0].IsError)
		}
		if results[1].ToolUseID != "c_hdr_line2" || !results[1].IsError {
			t.Errorf("c_hdr_line2 IsError = %v, want true when Exit code: 1 is on line 2 without Output: separator", results[1].IsError)
		}
	})
}

func TestCodexParser_ParseLine_ToolResultIsError(t *testing.T) {
	p := NewCodex()
	tests := []struct {
		name      string
		line      string
		wantError bool
	}{
		{
			name:      "JSON metadata exit_code 1",
			line:      `{"timestamp":"2026-12-05T12:00:00Z","type":"response_item","payload":{"type":"function_call_output","id":"fco1","call_id":"c1","output":"{\"output\":\"err\",\"metadata\":{\"exit_code\":1}}"}}`,
			wantError: true,
		},
		{
			name:      "JSON metadata exit_code 0",
			line:      `{"timestamp":"2026-12-05T12:00:01Z","type":"response_item","payload":{"type":"function_call_output","id":"fco2","call_id":"c2","output":"{\"output\":\"ok\",\"metadata\":{\"exit_code\":0}}"}}`,
			wantError: false,
		},
		{
			name:      "plain-text Process exited with code 2",
			line:      `{"timestamp":"2026-12-05T12:00:02Z","type":"response_item","payload":{"type":"custom_tool_call_output","id":"ctco1","call_id":"c3","output":"Process exited with code 2\nOutput:\nfailed\n"}}`,
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg, _, parseErr := p.ParseLine([]byte(tt.line))
			if parseErr != nil {
				t.Fatalf("ParseLine: %v", parseErr)
			}
			if msg == nil || len(msg.ToolResults) != 1 {
				t.Fatalf("expected 1 ToolResult, got %+v", msg)
			}
			if msg.ToolResults[0].IsError != tt.wantError {
				t.Errorf("IsError = %v, want %v", msg.ToolResults[0].IsError, tt.wantError)
			}
		})
	}
}

func TestCodexParser_StatelessAcrossFiles(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)
	t.Setenv("USERPROFILE", tmp)

	p := NewCodex()

	// Parse a failing rollout with an unconsumed trailing CommandExecution error.
	failing := writeAndParseRollout(t, p, []string{
		`{"timestamp":"2026-12-05T12:10:00Z","type":"session_meta","payload":{"id":"sess-dirty","cwd":"/tmp/proj"}}`,
		`{"timestamp":"2026-12-05T12:10:01Z","type":"response_item","payload":{"type":"message","id":"m1","role":"user","content":[{"type":"input_text","text":"Run failing cmd"}]}}`,
		`{"timestamp":"2026-12-05T12:10:02Z","type":"event_msg","payload":{"type":"item_completed","item":{"type":"CommandExecution","id":"exec-orphan","exit_code":1}}}`,
	})
	if !failing.HasErrors {
		t.Fatal("expected failing session HasErrors = true")
	}

	// Reusing the same *Codex instance on a clean rollout must not leak error state.
	cleanSessions, parseErr := p.ParseFile(codexFixture(codexFixtureProbe))
	if parseErr != nil {
		t.Fatalf("ParseFile(probe): %v", parseErr)
	}
	if len(cleanSessions) != 1 {
		t.Fatalf("expected 1 session, got %d", len(cleanSessions))
	}
	clean := cleanSessions[0]
	if clean.HasErrors {
		t.Error("expected clean session HasErrors = false")
	}
	for _, tr := range allToolResults(clean) {
		if tr.IsError {
			t.Errorf("unexpected IsError=true leaked into clean session: %+v", tr)
		}
	}
}
