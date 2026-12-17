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
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/ActiveMemory/ctx/internal/cli/journal/core/source/frontmatter"
	"github.com/ActiveMemory/ctx/internal/config/claude"
	cfgCodex "github.com/ActiveMemory/ctx/internal/config/codex"
	cfgCopilot "github.com/ActiveMemory/ctx/internal/config/copilot"
	cfgFreeHand "github.com/ActiveMemory/ctx/internal/config/freehand"
	cfgHook "github.com/ActiveMemory/ctx/internal/config/hook"
	"github.com/ActiveMemory/ctx/internal/config/session"
	"github.com/ActiveMemory/ctx/internal/config/token"
	"github.com/ActiveMemory/ctx/internal/entity"
	logWarn "github.com/ActiveMemory/ctx/internal/log/warn"
	"github.com/ActiveMemory/ctx/internal/slug"
)

// mustMarshal serializes v to JSON, failing the test on error.
func mustMarshal(t *testing.T, v any) string {
	t.Helper()
	data, marshalErr := json.Marshal(v)
	if marshalErr != nil {
		t.Fatal(marshalErr)
	}
	return string(data)
}

// freehandSessionFixture creates a FreeHand session directory layout
// under root/sessions/<id>/ and returns (sessionDir, journalPath).
func freehandSessionFixture(
	t *testing.T,
	root, id, sessionJSON, configJSON, metaJSON string,
	outputs map[string]string,
	journalLines []string,
) (string, string) {
	t.Helper()

	sessDir := filepath.Join(root, cfgFreeHand.DirSessions, id)
	logDir := filepath.Join(sessDir, cfgFreeHand.DirLog)
	outDir := filepath.Join(logDir, cfgFreeHand.DirOutputs)
	if mkErr := os.MkdirAll(outDir, 0750); mkErr != nil {
		t.Fatal(mkErr)
	}

	if sessionJSON != "" {
		sessPath := filepath.Join(sessDir, cfgFreeHand.FileSessionJSON)
		if writeErr := os.WriteFile(
			sessPath, []byte(sessionJSON), 0600,
		); writeErr != nil {
			t.Fatal(writeErr)
		}
	}

	if configJSON != "" {
		cfgPath := filepath.Join(sessDir, cfgFreeHand.FileConfig)
		if writeErr := os.WriteFile(
			cfgPath, []byte(configJSON), 0600,
		); writeErr != nil {
			t.Fatal(writeErr)
		}
	}

	if metaJSON != "" {
		stateDir := filepath.Join(sessDir, cfgFreeHand.DirState)
		if mkErr := os.MkdirAll(stateDir, 0750); mkErr != nil {
			t.Fatal(mkErr)
		}
		metaPath := filepath.Join(stateDir, cfgFreeHand.FileMetaJSON)
		if writeErr := os.WriteFile(
			metaPath, []byte(metaJSON), 0600,
		); writeErr != nil {
			t.Fatal(writeErr)
		}
	}

	for name, body := range outputs {
		outPath := filepath.Join(outDir, name)
		if mkErr := os.MkdirAll(filepath.Dir(outPath), 0750); mkErr != nil {
			t.Fatal(mkErr)
		}
		if writeErr := os.WriteFile(
			outPath, []byte(body), 0600,
		); writeErr != nil {
			t.Fatal(writeErr)
		}
	}

	journalPath := filepath.Join(logDir, cfgFreeHand.FileJournalJSONL)
	content := strings.Join(journalLines, "\n")
	if content != "" {
		content += "\n"
	}
	if writeErr := os.WriteFile(
		journalPath, []byte(content), 0600,
	); writeErr != nil {
		t.Fatal(writeErr)
	}

	return sessDir, journalPath
}

// isolateFreeHandEnv pins home and tool env vars to temp directories so
// discovery tests never touch the developer's real filesystem.
func isolateFreeHandEnv(t *testing.T, freehandHomeDir string) {
	t.Helper()
	fakeHome := t.TempDir()
	t.Setenv("HOME", fakeHome)
	t.Setenv("USERPROFILE", fakeHome)
	t.Setenv("APPDATA", filepath.Join(fakeHome, "appdata"))
	t.Setenv("LOCALAPPDATA", filepath.Join(fakeHome, "localappdata"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(fakeHome, "xdg"))
	t.Setenv(cfgFreeHand.EnvHome, freehandHomeDir)
	t.Setenv(cfgCodex.EnvHome, filepath.Join(fakeHome, "no-codex"))
	t.Setenv(cfgHook.EnvCopilotHome, filepath.Join(fakeHome, "no-copilot"))
}

const (
	// freehandFixtureInteractive is an interactive session: tool calls,
	// a shared command, a context edit and its revert, a failed turn, a
	// queued message, an interrupt, a refusal, a rewound turn and the
	// kinds the parser ignores.
	freehandFixtureInteractive = "20261206-101500-a1b2c3"
	// freehandFixtureHeadless is a `freehand -p` session: task.md and
	// no user record.
	freehandFixtureHeadless = "20261206-102000-d4e5f6"
)

// freehandFixture returns a path under testdata/freehand/sessions.
//
// The fixtures are built from the FreeHand 0.1.3 writer calls at
// microsoft/FreeHand commit 76605265a2a4e86ded91e1491f138fb24df7fad2,
// not captured from a real session. Every journal.jsonl record follows
// Agent.journal (src/freehand/runtime/agent.py L885-L888): `ts`, `turn`,
// `kind`, then the call's fields, written by json.dumps. Writer lines in
// runtime/agent.py: user L1657, queued user L1699, shared command L1642,
// reasoning L1152, model_call L1381, tool_call L1824, tool_result L1566,
// tool_error L1838, assistant L1811, transcript_edit L1042,
// transcript_revert L1733, turn_end L1664, interrupt L1673, refusal
// L989, api_switch L947, compaction L1480, progress_reminder L1710 and
// finish L1601; changes and rewind in src/freehand/control.py L753 and
// L962. session.json follows session.create (session.py L571), output
// names out_path (agent.py L1486) and the headless task.md cli.py L607.
// Paths use the /home/user placeholder; config.json and meta.json keep
// a subset of the writer's keys, and files the parser never reads
// (transcript.json, prompt.md, snapshots.git) are left out.
//
// Parameters:
//   - parts: path elements below the sessions directory
//
// Returns:
//   - string: the joined fixture path
func freehandFixture(parts ...string) string {
	return filepath.Join(append(
		[]string{"testdata", "freehand", "sessions"}, parts...,
	)...)
}

func TestFreeHandParser_Matches(t *testing.T) {
	p := NewFreeHand()
	root := t.TempDir()

	// Fast path: <session>/log/journal.jsonl with sibling session.json.
	_, journalPath := freehandSessionFixture(
		t, root, "sess-match",
		`{"id":"sess-match","project":"/repo/app"}`,
		"", "", nil,
		[]string{`{"kind":"user","ts":1775978131.0,"text":"hello"}`},
	)
	if !p.Matches(journalPath) {
		t.Error("should match FreeHand session log/journal.jsonl")
	}

	// Fallback: log/journal.jsonl without session.json, known kind and
	// positive ts.
	_, sniffPath := freehandSessionFixture(
		t, root, "sess-sniff", "", "", "", nil,
		[]string{`{"kind":"user","ts":1775978131.5,"text":"hi"}`},
	)
	if !p.Matches(sniffPath) {
		t.Error("should match log/journal.jsonl via first-line sniff")
	}

	// Negative: valid FreeHand line, but journal.jsonl outside log/.
	looseJournal := filepath.Join(root, cfgFreeHand.FileJournalJSONL)
	if writeErr := os.WriteFile(
		looseJournal,
		[]byte(`{"kind":"user","ts":1775978131.5,"text":"hi"}`+"\n"),
		0600,
	); writeErr != nil {
		t.Fatal(writeErr)
	}
	if p.Matches(looseJournal) {
		t.Error("should not match journal.jsonl outside a log/ directory")
	}
	// A direct ParseFile call names no session for it either.
	if got, parseErr := p.ParseFile(looseJournal); got != nil || parseErr != nil {
		t.Errorf("ParseFile(loose journal) = %v, %v; want nil, nil",
			got, parseErr)
	}

	// Negative: Claude Code fixture.
	if p.Matches(claudeFixture(claudeFixtureValid)) {
		t.Error("should not match Claude Code fixture")
	}
	// Negative: Codex fixture.
	if p.Matches(codexFixture(codexFixtureProbe)) {
		t.Error("should not match Codex fixture")
	}
	// Negative: Copilot Chat fixture.
	copilotChatDir := filepath.Join(root, "ws", cfgCopilot.DirChatSessions)
	if mkErr := os.MkdirAll(copilotChatDir, 0750); mkErr != nil {
		t.Fatal(mkErr)
	}
	copilotChatPath := filepath.Join(copilotChatDir, "chat-1.jsonl")
	copilotChatLine := `{"kind":0,"v":{"version":3,"creationDate":1775978000000,"sessionId":"cop-chat-1","requests":[]}}` + "\n"
	if writeErr := os.WriteFile(
		copilotChatPath, []byte(copilotChatLine), 0600,
	); writeErr != nil {
		t.Fatal(writeErr)
	}
	if !NewCopilot().Matches(copilotChatPath) {
		t.Fatal("sanity: Copilot Chat parser should match its fixture")
	}
	if p.Matches(copilotChatPath) {
		t.Error("should not match Copilot Chat fixture")
	}
	// Negative: Copilot CLI fixture. The Copilot CLI parser claims
	// files only under its home.
	t.Setenv(
		cfgHook.EnvCopilotHome, filepath.Join(root, cfgHook.DirCopilotHome),
	)
	copilotCLIDir := filepath.Join(
		root, cfgHook.DirCopilotHome, cfgFreeHand.DirSessions,
	)
	if mkErr := os.MkdirAll(copilotCLIDir, 0750); mkErr != nil {
		t.Fatal(mkErr)
	}
	copilotCLIPath := filepath.Join(copilotCLIDir, "cli-1.jsonl")
	copilotCLILine := `{"id":"m1","sessionId":"cli-1","role":"user","type":"message","text":"hello copilot","timestamp":"2026-04-12T10:00:00Z"}` + "\n"
	if writeErr := os.WriteFile(
		copilotCLIPath, []byte(copilotCLILine), 0600,
	); writeErr != nil {
		t.Fatal(writeErr)
	}
	if !NewCopilotCLI().Matches(copilotCLIPath) {
		t.Fatal("sanity: Copilot CLI parser should match its fixture")
	}
	if p.Matches(copilotCLIPath) {
		t.Error("should not match Copilot CLI fixture")
	}
	// Negative: non-JSONL file.
	mdFile := filepath.Join(root, "notes.md")
	if writeErr := os.WriteFile(
		mdFile, []byte("# Session: 2026-04-12 - Notes\n"), 0600,
	); writeErr != nil {
		t.Fatal(writeErr)
	}
	if p.Matches(mdFile) {
		t.Error("should not match Markdown file")
	}
	// Negative: log/journal.jsonl without session.json whose first line
	// has an unknown kind or a zero ts.
	_, badKind := freehandSessionFixture(
		t, root, "sess-bad-kind", "", "", "", nil,
		[]string{`{"kind":"unknown_kind","ts":1775978131.0}`},
	)
	if p.Matches(badKind) {
		t.Error("should not match unknown event kind")
	}
	_, zeroTS := freehandSessionFixture(
		t, root, "sess-zero-ts", "", "", "", nil,
		[]string{`{"kind":"user","ts":0,"text":"hi"}`},
	)
	if p.Matches(zeroTS) {
		t.Error("should not match FreeHand line with zero ts")
	}
}

func TestFreeHandParser_ScanIgnoresSiblingJSONL(t *testing.T) {
	root := t.TempDir()
	isolateFreeHandEnv(t, root)
	sessDir, journalPath := freehandSessionFixture(
		t, root, "sess-sibling",
		`{"id":"sess-sibling","project":"/repo/app"}`,
		"", "", nil,
		[]string{`{"kind":"user","ts":1775978131.0,"text":"live"}`},
	)
	// A richer FreeHand-shaped sibling would inherit the session's ID
	// and win the richest-copy dedupe if the parser claimed it.
	sibling := filepath.Join(sessDir, cfgFreeHand.DirLog, "journal.bak.jsonl")
	staleLines := `{"kind":"user","ts":1775978001.0,"text":"stale 1"}` + "\n" +
		`{"kind":"user","ts":1775978002.0,"text":"stale 2"}` + "\n"
	if writeErr := os.WriteFile(
		sibling, []byte(staleLines), 0600,
	); writeErr != nil {
		t.Fatal(writeErr)
	}

	sessions, parseErrs, scanErr := ScanDirectoryWithErrors(
		filepath.Join(root, cfgFreeHand.DirSessions), nil,
	)
	if scanErr != nil {
		t.Fatal(scanErr)
	}
	if len(parseErrs) != 0 {
		t.Fatalf("parseErrs: %v", parseErrs)
	}
	if len(sessions) != 1 {
		t.Fatalf("ScanDirectory() returned %d sessions, want 1", len(sessions))
	}
	if sessions[0].SourceFile != journalPath {
		t.Errorf(
			"SourceFile = %s, want %s", sessions[0].SourceFile, journalPath,
		)
	}
}

func TestFreeHandParser_ParseFile_FullFixture(t *testing.T) {
	root := t.TempDir()
	sessionJSON := `{
		"id": "fh-20260412-abc",
		"title": "Refactor auth middleware",
		"project": "/workspace/myrepo",
		"cwd": "/workspace/myrepo",
		"created": "2026-04-12T10:15:30+0300"
	}`
	configJSON := `{"model": "claude-sonnet-4-6"}`
	metaJSON := `{"input_tokens": 4200, "output_tokens": 950}`
	outputs := map[string]string{
		"t001_c1.txt": "$ go test ./...\nok  \tgithub.com/example/pkg\t0.42s\n",
		"t002_c1.txt": "$ echo a\necho b\na\nb\n",
		"t003_c1.txt": "$ keep literal dollar\npatched 1 file\n",
	}

	firstPrompt := "<context>\ncwd: /workspace/myrepo\n</context>\n\n" +
		"Please inspect </context> handling and run tests."
	secondPrompt := "<context>resumed env</context>\n\nFollow up with </context> literal"
	firstLine := mustMarshal(t, map[string]any{
		"kind": "user", "ts": 1775978135.0, "text": firstPrompt,
	})
	secondLine := mustMarshal(t, map[string]any{
		"kind": "user", "ts": 1775978160.0, "text": secondPrompt,
	})

	lines := []string{
		firstLine,
		`{"kind":"reasoning","ts":1775978136.0,"text":"Check test suite first."}`,
		`{"kind":"tool_call","ts":1775978137.0,"tool":"bash","args":"{\"command\": \"go test ./...\"}"}`,
		`{"kind":"tool_result","ts":1775978138.2,"tool":"bash","output":"log/outputs/t001_c1.txt","exit_code":0,"duration_s":1.2}`,
		`{"kind":"tool_call","ts":1775978140.0,"tool":"bash","args":"{\"command\": \"echo a\\necho b\"}"}`,
		`{"kind":"tool_result","ts":1775978140.5,"tool":"bash","output":"log/outputs/t002_c1.txt","exit_code":0,"duration_s":0.5}`,
		`{"kind":"tool_call","ts":1775978142.0,"tool":"apply_patch","args":"{\"patch\": \"*** Begin Patch\"}"}`,
		`{"kind":"tool_result","ts":1775978142.1,"tool":"apply_patch","output":"log/outputs/t003_c1.txt"}`,
		`{"kind":"transcript_edit","ts":1775978145.0,"when":"mid-turn","items_before":10,"items_after":6,"tokens_before":4000,"tokens_after_est":2200}`,
		`{"kind":"assistant","ts":1775978148.0,"text":"All tests pass."}`,
		`{"kind":"transcript_edit","ts":1775978155.0,"when":"between turns","items_before":9,"items_after":5}`,
		secondLine,
		`{"kind":"tool_call","ts":1775978165.0,"tool":"finish","args":"{\"summary\": \"Wrapped up cleanly.\"}"}`,
		`{"kind":"model_call","ts":1775978166.0,"model":"fallback-model","input_tokens":100,"output_tokens":50}`,
	}

	_, journalPath := freehandSessionFixture(
		t, root, "fh-20260412-abc",
		sessionJSON, configJSON, metaJSON, outputs, lines,
	)

	// Parse via registry auto-detect to verify dispatch too.
	sessions, parseErr := ParseFile(journalPath)
	if parseErr != nil {
		t.Fatalf("ParseFile: %v", parseErr)
	}
	if len(sessions) != 1 {
		t.Fatalf("expected 1 session, got %d", len(sessions))
	}
	s := sessions[0]

	if s.Tool != session.ToolFreeHand {
		t.Errorf("Tool = %q, want %q", s.Tool, session.ToolFreeHand)
	}
	if s.ID != "fh-20260412-abc" {
		t.Errorf("ID = %q", s.ID)
	}
	if s.Slug != "refactor-auth-middleware" {
		t.Errorf("Slug = %q", s.Slug)
	}
	if s.CWD != "/workspace/myrepo" || s.Project != "myrepo" {
		t.Errorf("CWD/Project = %q/%q", s.CWD, s.Project)
	}
	if s.Model != "claude-sonnet-4-6" {
		t.Errorf("Model = %q", s.Model)
	}
	if s.HasErrors {
		t.Error("HasErrors should be false on clean session")
	}

	// +0300 timestamp: 2026-04-12T10:15:30+0300 == 2026-04-12T07:15:30Z.
	wantStart := time.Date(2026, 4, 12, 7, 15, 30, 0, time.UTC)
	if !s.StartTime.Equal(wantStart) {
		t.Errorf("StartTime = %v, want %v", s.StartTime, wantStart)
	}
	wantEnd := time.Unix(1775978166, 0).UTC()
	if !s.EndTime.Equal(wantEnd) {
		t.Errorf("EndTime = %v, want %v", s.EndTime, wantEnd)
	}
	if s.Duration != wantEnd.Sub(wantStart) {
		t.Errorf("Duration = %v, want %v", s.Duration, wantEnd.Sub(wantStart))
	}

	// .state/meta.json tokens take precedence over model_call sum.
	if s.TotalTokensIn != 4200 || s.TotalTokensOut != 950 ||
		s.TotalTokens != 5150 {
		t.Errorf(
			"tokens = %d/%d/%d, want 4200/950/5150",
			s.TotalTokensIn, s.TotalTokensOut, s.TotalTokens,
		)
	}

	// Leading <context> stripped on every non-context user message while
	// preserving inner </context>.
	users := textMessages(s, claude.RoleUser)
	if len(users) != 2 {
		t.Fatalf("expected 2 user prose messages, got %d", len(users))
	}
	wantFirst := "Please inspect </context> handling and run tests."
	if users[0].Text != wantFirst {
		t.Errorf("first user text = %q, want %q", users[0].Text, wantFirst)
	}
	if s.FirstUserMsg != wantFirst {
		t.Errorf("FirstUserMsg = %q, want %q", s.FirstUserMsg, wantFirst)
	}
	wantSecond := "Follow up with </context> literal"
	if users[1].Text != wantSecond {
		t.Errorf("second user text = %q, want %q", users[1].Text, wantSecond)
	}

	// Reasoning merged onto the immediately following bash tool_call.
	tools := s.AllToolUses()
	if len(tools) != 3 {
		t.Fatalf("expected 3 tool uses (finish is prose), got %d", len(tools))
	}
	if tools[0].ID != "fh-call-1" || tools[0].Name != cfgFreeHand.ToolBash {
		t.Errorf("tool[0] = %+v", tools[0])
	}
	if s.Messages[1].Thinking != "Check test suite first." {
		t.Errorf("expected reasoning merged on tool_call, got %q", s.Messages[1].Thinking)
	}

	// Collect tool results: single-line bash, multiline bash, apply_patch.
	var results []entity.ToolResult
	for _, m := range s.Messages {
		results = append(results, m.ToolResults...)
	}
	if len(results) != 3 {
		t.Fatalf("expected 3 tool results, got %d", len(results))
	}
	if results[0].ToolUseID != "fh-call-1" ||
		results[0].Content != "ok  \tgithub.com/example/pkg\t0.42s\n[exit 0, 1.2s]" ||
		results[0].IsError {
		t.Errorf("bash result[0] = %+v", results[0])
	}
	if results[1].ToolUseID != "fh-call-2" ||
		results[1].Content != "a\nb\n[exit 0, 0.5s]" {
		t.Errorf("multiline bash result[1] = %+v", results[1])
	}
	// apply_patch must NOT strip leading "$ " line.
	if results[2].ToolUseID != "fh-call-3" ||
		results[2].Content != "$ keep literal dollar\npatched 1 file" {
		t.Errorf("apply_patch result[2] = %+v", results[2])
	}

	// Check transcript_edit notes (model + user) and finish summary prose.
	assistants := textMessages(s, claude.RoleAssistant)
	wantAssistants := []string{
		"[context edited: 10 -> 6 items, 4000 -> 2200 tokens]" +
			token.MetaSeparator + cfgFreeHand.ActorModel,
		"All tests pass.",
		"[context edited: 9 -> 5 items]" +
			token.MetaSeparator + cfgFreeHand.ActorUser,
		"Wrapped up cleanly.",
	}
	if len(assistants) != len(wantAssistants) {
		t.Fatalf(
			"assistant texts = %d (%+v), want %d",
			len(assistants), assistants, len(wantAssistants),
		)
	}
	for i, want := range wantAssistants {
		if assistants[i].Text != want {
			t.Errorf("assistant[%d] = %q, want %q", i, assistants[i].Text, want)
		}
	}

	// TurnCount: 2 user prose + 3 tool-result user messages = 5.
	if s.TurnCount != 5 {
		t.Errorf("TurnCount = %d, want 5", s.TurnCount)
	}
}

func TestFreeHandParser_ParseFile_ErrorsTimeoutGCAndTruncation(t *testing.T) {
	root := t.TempDir()
	oversize := "$ dump\n" + strings.Repeat("x", cfgFreeHand.MaxOutputBytes+4096)
	outputs := map[string]string{
		"fail.txt":    "$ false\nboom\n",
		"timeout.txt": "$ sleep 99\nstill running\n",
		"big.txt":     oversize,
	}

	lines := []string{
		`{"kind":"user","ts":1775978200.0,"text":"Run failing checks"}`,
		`{"kind":"tool_call","ts":1775978201.0,"tool":"bash","args":"{\"command\": \"false\"}"}`,
		`{"kind":"tool_result","ts":1775978201.4,"tool":"bash","output":"log/outputs/fail.txt","exit_code":1,"duration_s":0.4}`,
		`{"kind":"tool_call","ts":1775978202.0,"tool":"bash","args":"{\"command\": \"sleep 99\"}"}`,
		`{"kind":"tool_result","ts":1775978232.0,"tool":"bash","output":"log/outputs/timeout.txt","killed":true,"duration_s":30.0}`,
		`{"kind":"tool_call","ts":1775978233.0,"tool":"bash","args":"{\"command\": \"gc-exit\"}"}`,
		`{"kind":"tool_result","ts":1775978233.5,"tool":"bash","output":"log/outputs/reclaimed-by-gc.txt","exit_code":2,"duration_s":0.5}`,
		`{"kind":"tool_call","ts":1775978234.0,"tool":"bash","args":"{\"command\": \"gc-killed\"}"}`,
		`{"kind":"tool_result","ts":1775978264.0,"tool":"bash","output":"log/outputs/reclaimed-timeout.txt","killed":true,"duration_s":30.0}`,
		`{"kind":"tool_call","ts":1775978265.0,"tool":"bash","args":"{\"command\": \"dump\"}"}`,
		`{"kind":"tool_result","ts":1775978265.1,"tool":"bash","output":"log/outputs/big.txt","exit_code":0,"duration_s":0.1}`,
		`{"kind":"tool_call","ts":1775978266.0,"tool":"bash","args":"{\"command\": \"broken\"}"}`,
		`{"kind":"tool_error","ts":1775978266.2,"tool":"bash","error":"spawn failed"}`,
		`{"kind":"transcript_revert","ts":1775978267.0,"error":"invalid JSON in transcript.json"}`,
		`{"kind":"tool_call","ts":1775978268.0,"tool":"bash","args":"{\"command\": \"hang\"}"}`,
		`{"kind":"interrupt","ts":1775978269.0}`,
		`{"kind":"interrupt","ts":1775978269.5}`,
		`{"kind":"tool_call","ts":1775978269.7,"tool":"bash","args":"{\"command\": \"abandoned\"}"}`,
		`{"kind":"assistant","ts":1775978269.8,"text":"Moving on."}`,
		`{"kind":"refusal","ts":1775978270.0}`,
		`{"kind":"reasoning","ts":1775978270.5,"text":"Trailing thought."}`,
		`{"kind":"model_call","ts":1775978271.0,"model":"gpt-5.4","input_tokens":300,"output_tokens":120}`,
		`{"kind":"model_call","ts":1775978272.0,"model":"gpt-5.4","input_tokens":200,"output_tokens":80}`,
	}

	_, journalPath := freehandSessionFixture(
		t, root, "sess-errors", "", "", "", outputs, lines,
	)

	sessions, parseErr := NewFreeHand().ParseFile(journalPath)
	if parseErr != nil {
		t.Fatalf("ParseFile: %v", parseErr)
	}
	if len(sessions) != 1 {
		t.Fatalf("expected 1 session, got %d", len(sessions))
	}
	s := sessions[0]

	if !s.HasErrors {
		t.Error("HasErrors should be true")
	}
	// Fallback ID/Slug from sessionDir basename when session.json is absent.
	if s.ID != "sess-errors" || s.Slug != "sess-errors" {
		t.Errorf("ID/Slug = %q/%q, want sess-errors", s.ID, s.Slug)
	}
	// Fallback Model & Tokens from model_call sum when config/meta absent.
	if s.Model != "gpt-5.4" {
		t.Errorf("Model = %q, want gpt-5.4", s.Model)
	}
	if s.TotalTokensIn != 500 || s.TotalTokensOut != 200 ||
		s.TotalTokens != 700 {
		t.Errorf(
			"tokens = %d/%d/%d, want 500/200/700",
			s.TotalTokensIn, s.TotalTokensOut, s.TotalTokens,
		)
	}

	var results []entity.ToolResult
	var apiErrors int
	var foundRevertToolUse bool
	var foundRefusal bool
	for _, m := range s.Messages {
		results = append(results, m.ToolResults...)
		if m.IsApiError {
			apiErrors++
		}
		for _, tu := range m.ToolUses {
			if tu.Name == cfgFreeHand.ToolTranscriptEdit {
				foundRevertToolUse = true
			}
		}
		if m.Text == cfgFreeHand.RefusalMarker && m.IsApiError {
			foundRefusal = true
		}
	}

	// Expected 8 ToolResults:
	// 0: fail.txt (IsError)
	// 1: timeout.txt (IsError)
	// 2: gc-exit (IsError)
	// 3: gc-killed (IsError)
	// 4: big.txt (!IsError, bounded to MaxOutputBytes)
	// 5: tool_error (IsError)
	// 6: transcript_revert (IsError)
	// 7: interrupt (IsError)
	if len(results) != 8 {
		t.Fatalf("expected 8 tool results, got %d: %+v", len(results), results)
	}
	if !results[0].IsError || results[0].Content != "boom\n[exit 1, 0.4s]" {
		t.Errorf("result[0] = %+v", results[0])
	}
	if !results[1].IsError ||
		results[1].Content != "still running\n[killed after 30.0s]" {
		t.Errorf("result[1] = %+v", results[1])
	}
	if !results[2].IsError ||
		results[2].Content != "[output unavailable; exit 2, 0.5s]" {
		t.Errorf("result[2] = %+v", results[2])
	}
	if !results[3].IsError ||
		results[3].Content != "[output unavailable; killed after 30.0s]" {
		t.Errorf("result[3] = %+v", results[3])
	}
	if results[4].IsError {
		t.Errorf("big.txt should not be error: %+v", results[4])
	}
	if !strings.Contains(results[4].Content, cfgFreeHand.OutputTruncatedMarker) {
		t.Errorf("big.txt missing truncation marker: tail=%q",
			results[4].Content[max(0, len(results[4].Content)-64):])
	}
	if len(results[4].Content) > cfgFreeHand.MaxOutputBytes+64 {
		t.Errorf(
			"big.txt exceeded MaxOutputBytes bound: len=%d",
			len(results[4].Content),
		)
	}
	if !results[5].IsError || results[5].Content != "spawn failed" {
		t.Errorf("tool_error result[5] = %+v", results[5])
	}
	if !results[6].IsError ||
		results[6].Content != "invalid JSON in transcript.json" {
		t.Errorf("transcript_revert result[6] = %+v", results[6])
	}
	if !results[7].IsError ||
		results[7].Content != cfgFreeHand.InterruptedMarker {
		t.Errorf("interrupt result[7] = %+v", results[7])
	}
	if !foundRevertToolUse {
		t.Error("expected synthetic transcript_edit ToolUse on transcript_revert")
	}
	if !foundRefusal {
		t.Error("expected refusal assistant message with IsApiError=true")
	}
	if apiErrors != 2 {
		t.Errorf("expected 2 IsApiError messages (revert + refusal), got %d", apiErrors)
	}
	// Verify standalone interrupt note and trailing reasoning flush.
	var foundStandaloneInterrupt bool
	var foundTrailingThought bool
	for _, m := range s.Messages {
		if m.BelongsToAssistant() && m.Text == cfgFreeHand.InterruptedMarker {
			foundStandaloneInterrupt = true
		}
		if m.BelongsToAssistant() && m.Thinking == "Trailing thought." {
			foundTrailingThought = true
		}
	}
	if !foundStandaloneInterrupt {
		t.Error("expected standalone assistant [interrupted] note")
	}
	if !foundTrailingThought {
		t.Error("expected trailing reasoning to be flushed at EOF")
	}
}

func TestFreeHandParser_ParseFile_OutputPathSecurity(t *testing.T) {
	root := t.TempDir()
	secretPath := filepath.Join(root, "secret.txt")
	if writeErr := os.WriteFile(
		secretPath, []byte("TOP_SECRET_VALUE"), 0600,
	); writeErr != nil {
		t.Fatal(writeErr)
	}

	absSecret := mustMarshal(t, map[string]any{
		"kind": "tool_result", "ts": 1775978304.0, "tool": "bash",
		"output": secretPath, "exit_code": 0, "duration_s": 0.1,
	})

	lines := []string{
		`{"kind":"user","ts":1775978300.0,"text":"Test path containment"}`,
		`{"kind":"tool_call","ts":1775978301.0,"tool":"bash","args":"{\"command\": \"cat\"}"}`,
		`{"kind":"tool_result","ts":1775978301.1,"tool":"bash","output":"../../secret.txt","exit_code":0,"duration_s":0.1}`,
		`{"kind":"tool_call","ts":1775978302.0,"tool":"bash","args":"{\"command\": \"cat\"}"}`,
		`{"kind":"tool_result","ts":1775978302.1,"tool":"bash","output":"log/outputs/../../session.json","exit_code":0,"duration_s":0.1}`,
		`{"kind":"tool_call","ts":1775978303.0,"tool":"bash","args":"{\"command\": \"cat\"}"}`,
		`{"kind":"tool_result","ts":1775978303.1,"tool":"bash","output":"../../outputs/evil.txt","exit_code":0,"duration_s":0.1}`,
		`{"kind":"tool_call","ts":1775978303.2,"tool":"bash","args":"{\"command\": \"cat\"}"}`,
		`{"kind":"tool_result","ts":1775978303.3,"tool":"bash","output":"../../etc/passwd","exit_code":0,"duration_s":0.1}`,
		`{"kind":"tool_call","ts":1775978303.4,"tool":"bash","args":"{\"command\": \"cat\"}"}`,
		`{"kind":"tool_result","ts":1775978303.5,"tool":"bash","output":"/etc/passwd","exit_code":0,"duration_s":0.1}`,
		`{"kind":"tool_call","ts":1775978303.6,"tool":"bash","args":"{\"command\": \"cat\"}"}`,
		absSecret,
		`{"kind":"tool_call","ts":1775978305.0,"tool":"bash","args":"{\"command\": \"cat\"}"}`,
		`{"kind":"tool_result","ts":1775978305.1,"tool":"bash","output":"log/outputs/link.txt","exit_code":0,"duration_s":0.1}`,
		`{"kind":"tool_call","ts":1775978306.0,"tool":"bash","args":"{\"command\": \"cat\"}"}`,
		`{"kind":"tool_result","ts":1775978306.1,"tool":"bash","output":"log/outputs/sublink/secret.txt","exit_code":0,"duration_s":0.1}`,
	}

	sessDir, journalPath := freehandSessionFixture(
		t, root, "sess-sec",
		`{"id":"sess-sec","project":"/repo/sec"}`, "", "",
		map[string]string{"evil.txt": "$ cat\nSHOULD_NOT_READ_VIA_TRAVERSAL\n"},
		lines,
	)

	// Attempt to create both a file symlink and a directory symlink inside
	// log/outputs/ pointing outside the session directory.
	outDir := filepath.Join(sessDir, cfgFreeHand.DirLog, cfgFreeHand.DirOutputs)
	fileLinkErr := os.Symlink(secretPath, filepath.Join(outDir, "link.txt"))
	if fileLinkErr != nil {
		t.Logf("os.Symlink(file) unavailable: %v", fileLinkErr)
	}
	dirLinkErr := os.Symlink(root, filepath.Join(outDir, "sublink"))
	if dirLinkErr != nil {
		t.Logf("os.Symlink(dir) unavailable: %v", dirLinkErr)
	}

	sessions, parseErr := NewFreeHand().ParseFile(journalPath)
	if parseErr != nil {
		t.Fatalf("ParseFile should succeed despite unsafe outputs: %v", parseErr)
	}
	if len(sessions) != 1 {
		t.Fatalf("expected 1 session, got %d", len(sessions))
	}

	var results []entity.ToolResult
	for _, m := range sessions[0].Messages {
		results = append(results, m.ToolResults...)
	}
	if len(results) != 8 {
		t.Fatalf("expected 8 tool results, got %d", len(results))
	}

	wantFallback := "[output unavailable; exit 0, 0.1s]"
	for i, tr := range results {
		if tr.Content != wantFallback {
			t.Errorf(
				"unsafe output[%d] = %q, want %q",
				i, tr.Content, wantFallback,
			)
		}
		if strings.Contains(tr.Content, "TOP_SECRET_VALUE") ||
			strings.Contains(tr.Content, "sess-sec") ||
			strings.Contains(tr.Content, "SHOULD_NOT_READ") {
			t.Errorf("unsafe output[%d] leaked protected content: %q", i, tr.Content)
		}
	}

	// Symlinked `log/outputs` directory pointing outside session MUST be rejected.
	outsideDir := filepath.Join(root, "outside-outputs")
	if mkErr := os.MkdirAll(outsideDir, 0750); mkErr != nil {
		t.Fatal(mkErr)
	}
	if writeErr := os.WriteFile(
		filepath.Join(outsideDir, "t001_c1.txt"),
		[]byte("$ cat\nSYMLINKED_OUTPUTS_LEAK\n"), 0600,
	); writeErr != nil {
		t.Fatal(writeErr)
	}
	symSessDir, symJournalPath := freehandSessionFixture(
		t, root, "sess-sym-outdir",
		`{"id":"sess-sym-outdir","project":"/repo/sec"}`, "", "", nil,
		[]string{
			`{"kind":"user","ts":1775978310.0,"text":"Test symlinked outputs dir"}`,
			`{"kind":"tool_call","ts":1775978311.0,"tool":"bash","args":"{\"command\": \"cat\"}"}`,
			`{"kind":"tool_result","ts":1775978311.1,"tool":"bash","output":"log/outputs/t001_c1.txt","exit_code":0,"duration_s":0.1}`,
		},
	)
	symOutDir := filepath.Join(symSessDir, cfgFreeHand.DirLog, cfgFreeHand.DirOutputs)
	if rmErr := os.RemoveAll(symOutDir); rmErr != nil {
		t.Fatal(rmErr)
	}
	if outLinkErr := os.Symlink(outsideDir, symOutDir); outLinkErr != nil {
		t.Logf("os.Symlink(outputs dir) unavailable: %v", outLinkErr)
	} else {
		symSessions, symErr := NewFreeHand().ParseFile(symJournalPath)
		if symErr != nil {
			t.Fatalf("ParseFile (symlinked outputs dir): %v", symErr)
		}
		var symResults []entity.ToolResult
		for _, m := range symSessions[0].Messages {
			symResults = append(symResults, m.ToolResults...)
		}
		if len(symResults) != 1 || symResults[0].Content != wantFallback {
			t.Errorf("symlinked outputs dir was not rejected: %+v", symResults)
		}
	}

	if fileLinkErr != nil || dirLinkErr != nil {
		t.Log("os.Symlink unavailable in this environment; leaf missing fallback verified")
	}
}

func TestFreeHandParser_ParseFile_Rewind(t *testing.T) {
	root := t.TempDir()
	lines := []string{
		`{"kind":"user","ts":1775978400.0,"text":"<context>env</context>\n\nTurn one"}`,
		`{"kind":"user","ts":1775978401.0,"text":"queued note","queued":true}`,
		`{"kind":"user","ts":1775978401.5,"text":"<context>refresh</context>","context_only":true}`,
		`{"kind":"assistant","ts":1775978402.0,"text":"Reply one"}`,
		`{"kind":"user","ts":1775978410.0,"text":"Abandoned turn two"}`,
		`{"kind":"tool_call","ts":1775978411.0,"tool":"bash","args":"{\"command\": \"rm -rf nope\"}"}`,
		`{"kind":"assistant","ts":1775978412.0,"text":"Abandoned reply two"}`,
		`{"kind":"rewind","ts":1775978415.0,"users":1}`,
		`{"kind":"user","ts":1775978420.0,"text":"Kept turn two"}`,
		`{"kind":"assistant","ts":1775978422.0,"text":"Kept reply two"}`,
	}

	_, journalPath := freehandSessionFixture(
		t, root, "sess-rewind",
		`{"id":"sess-rewind","project":"/repo/rw"}`, "", "", nil, lines,
	)

	sessions, parseErr := NewFreeHand().ParseFile(journalPath)
	if parseErr != nil {
		t.Fatalf("ParseFile: %v", parseErr)
	}
	if len(sessions) != 1 {
		t.Fatalf("expected 1 session, got %d", len(sessions))
	}
	s := sessions[0]

	users := textMessages(s, claude.RoleUser)
	wantUsers := []string{"Turn one", "queued note", "Kept turn two"}
	if len(users) != len(wantUsers) {
		t.Fatalf("users = %+v, want %v", users, wantUsers)
	}
	for i, want := range wantUsers {
		if users[i].Text != want {
			t.Errorf("user[%d] = %q, want %q", i, users[i].Text, want)
		}
	}

	assistants := textMessages(s, claude.RoleAssistant)
	wantAssistants := []string{"Reply one", "Kept reply two"}
	if len(assistants) != len(wantAssistants) {
		t.Fatalf("assistants = %+v, want %v", assistants, wantAssistants)
	}
	for i, want := range wantAssistants {
		if assistants[i].Text != want {
			t.Errorf("assistant[%d] = %q, want %q", i, assistants[i].Text, want)
		}
	}
	if len(s.AllToolUses()) != 0 {
		t.Errorf("abandoned tool call survived rewind: %+v", s.AllToolUses())
	}

	// Rewind to users=0 with nothing after yields nil (zero prose).
	_, zeroPath := freehandSessionFixture(
		t, root, "sess-rewind-zero", "", "", "", nil,
		[]string{
			`{"kind":"user","ts":1775978500.0,"text":"Gone"}`,
			`{"kind":"rewind","ts":1775978501.0,"users":0}`,
		},
	)
	emptySessions, emptyErr := NewFreeHand().ParseFile(zeroPath)
	if emptyErr != nil {
		t.Fatalf("ParseFile (rewind 0): %v", emptyErr)
	}
	if emptySessions != nil {
		t.Errorf("expected nil after rewind to 0 users, got %+v", emptySessions)
	}

	// Multiple consecutive rewinds plus out-of-range users=99 (no-op).
	_, multiPath := freehandSessionFixture(
		t, root, "sess-rewind-multi", "", "", "", nil,
		[]string{
			`{"kind":"user","ts":1775978510.0,"text":"Turn 1"}`,
			`{"kind":"assistant","ts":1775978511.0,"text":"Reply 1"}`,
			`{"kind":"user","ts":1775978512.0,"text":"Turn 2"}`,
			`{"kind":"assistant","ts":1775978513.0,"text":"Reply 2"}`,
			`{"kind":"user","ts":1775978514.0,"text":"Turn 3"}`,
			`{"kind":"assistant","ts":1775978515.0,"text":"Reply 3"}`,
			`{"kind":"rewind","ts":1775978516.0,"users":99}`,
			`{"kind":"rewind","ts":1775978517.0,"users":2}`,
			`{"kind":"rewind","ts":1775978518.0,"users":1}`,
			`{"kind":"user","ts":1775978519.0,"text":"Turn 2 kept"}`,
			`{"kind":"assistant","ts":1775978520.0,"text":"Reply 2 kept"}`,
		},
	)
	multiSessions, multiErr := NewFreeHand().ParseFile(multiPath)
	if multiErr != nil {
		t.Fatalf("ParseFile (multi rewind): %v", multiErr)
	}
	if len(multiSessions) != 1 {
		t.Fatalf("expected 1 session after multi rewind, got %d", len(multiSessions))
	}
	multiUsers := textMessages(multiSessions[0], claude.RoleUser)
	wantMultiUsers := []string{"Turn 1", "Turn 2 kept"}
	if len(multiUsers) != len(wantMultiUsers) {
		t.Fatalf("multi rewind users = %+v, want %v", multiUsers, wantMultiUsers)
	}
	for i, want := range wantMultiUsers {
		if multiUsers[i].Text != want {
			t.Errorf("multi user[%d] = %q, want %q", i, multiUsers[i].Text, want)
		}
	}

	// Out-of-range negative users (-1) clamps to 0.
	_, negEmptyPath := freehandSessionFixture(
		t, root, "sess-rewind-neg-empty", "", "", "", nil,
		[]string{
			`{"kind":"user","ts":1775978530.0,"text":"Dropped"}`,
			`{"kind":"rewind","ts":1775978531.0,"users":-1}`,
		},
	)
	negEmpty, negEmptyErr := NewFreeHand().ParseFile(negEmptyPath)
	if negEmptyErr != nil {
		t.Fatalf("ParseFile (rewind -1 empty): %v", negEmptyErr)
	}
	if negEmpty != nil {
		t.Errorf("expected nil after rewind users=-1 with no follow-up, got %+v", negEmpty)
	}

	_, negFollowPath := freehandSessionFixture(
		t, root, "sess-rewind-neg-follow", "", "", "", nil,
		[]string{
			`{"kind":"user","ts":1775978540.0,"text":"Dropped"}`,
			`{"kind":"assistant","ts":1775978541.0,"text":"Dropped reply"}`,
			`{"kind":"rewind","ts":1775978542.0,"users":-1}`,
			`{"kind":"user","ts":1775978543.0,"text":"Fresh start"}`,
			`{"kind":"assistant","ts":1775978544.0,"text":"Fresh reply"}`,
		},
	)
	negFollow, negFollowErr := NewFreeHand().ParseFile(negFollowPath)
	if negFollowErr != nil {
		t.Fatalf("ParseFile (rewind -1 follow): %v", negFollowErr)
	}
	if len(negFollow) != 1 {
		t.Fatalf("expected 1 session after rewind -1 + follow-up, got %d", len(negFollow))
	}
	negUsers := textMessages(negFollow[0], claude.RoleUser)
	if len(negUsers) != 1 || negUsers[0].Text != "Fresh start" {
		t.Errorf("neg rewind users = %+v, want [Fresh start]", negUsers)
	}
}

func TestFreeHandParser_ParseFile_WorktreeAndForkedSlug(t *testing.T) {
	root := t.TempDir()
	sessionJSON := `{
		"id": "fh-fork-1",
		"title": "Add parser (branch)",
		"project": "/repos/ctx",
		"cwd": "/tmp/freehand-wt-999",
		"created": "2026-04-12T07:15:30Z",
		"worktree": {"branch": "feat/freehand-integration"}
	}`
	longPrompt := strings.Repeat("a", session.PreviewMaxLen+25)
	userLine := mustMarshal(t, map[string]any{
		"kind": "user", "ts": 1775978132.0, "text": longPrompt,
	})

	_, journalPath := freehandSessionFixture(
		t, root, "fh-fork-1",
		sessionJSON, "", "", nil,
		[]string{userLine},
	)

	sessions, parseErr := NewFreeHand().ParseFile(journalPath)
	if parseErr != nil {
		t.Fatalf("ParseFile: %v", parseErr)
	}
	if len(sessions) != 1 {
		t.Fatalf("expected 1 session, got %d", len(sessions))
	}
	s := sessions[0]

	if s.CWD != "/repos/ctx" {
		t.Errorf("CWD = %q, want canonical project /repos/ctx", s.CWD)
	}
	if s.Project != "ctx" {
		t.Errorf("Project = %q, want ctx", s.Project)
	}
	if s.GitBranch != "feat/freehand-integration" {
		t.Errorf("GitBranch = %q", s.GitBranch)
	}
	if s.Slug != "add-parser-branch" {
		t.Errorf("Slug = %q", s.Slug)
	}
	wantStart := time.Date(2026, 4, 12, 7, 15, 30, 0, time.UTC)
	if !s.StartTime.Equal(wantStart) {
		t.Errorf("StartTime = %v, want %v", s.StartTime, wantStart)
	}
	if !strings.HasSuffix(s.FirstUserMsg, token.Ellipsis) ||
		len(s.FirstUserMsg) != session.PreviewMaxLen+len(token.Ellipsis) {
		t.Errorf("unexpected FirstUserMsg preview len=%d", len(s.FirstUserMsg))
	}
}

func TestFreeHandParser_ParseFile_WriterArgsAndSyntheticCallIDs(t *testing.T) {
	root := t.TempDir()
	outputs := map[string]string{
		"alpha.txt": "$ echo line1\necho line2\nline1\nline2\n",
		"beta.txt":  "$ echo beta\nbeta-out\n",
	}

	alphaArgs := mustMarshal(t, map[string]string{
		"command": "echo line1\necho line2",
	})
	finishArgs := mustMarshal(t, map[string]string{
		"summary": "Finished via JSON-string args.",
	})

	// FreeHand 0.1.3 writes no call_id; stray ones must not steer pairing.
	lines := []string{
		`{"kind":"user","ts":1775978550.0,"text":"Run two commands"}`,
		mustMarshal(t, map[string]any{
			"kind":    "tool_call",
			"ts":      1775978551.0,
			"tool":    "bash",
			"call_id": "call-alpha",
			"args":    alphaArgs,
		}),
		`{"kind":"tool_result","ts":1775978552.0,"tool":"bash","call_id":"call-other","output":"log/outputs/alpha.txt","exit_code":0,"duration_s":0.2}`,
		`{"kind":"tool_call","ts":1775978553.0,"tool":"bash","args":"{\"command\": \"echo beta\"}"}`,
		`{"kind":"tool_result","ts":1775978554.0,"tool":"bash","output":"log/outputs/beta.txt","exit_code":0,"duration_s":0.1}`,
		`{"kind":"tool_call","ts":1775978554.5,"tool":"finish","args":{"summary":"Object args are not a writer shape."}}`,
		mustMarshal(t, map[string]any{
			"kind": "tool_call",
			"ts":   1775978555.0,
			"tool": "finish",
			"args": finishArgs,
		}),
		`{"kind":"tool_result","ts":1775978555.1,"tool":"finish","text":"ok"}`,
	}

	_, journalPath := freehandSessionFixture(
		t, root, "sess-callid",
		`{"id":"sess-callid","project":"/repo/cid"}`, "", "", outputs, lines,
	)

	sessions, parseErr := NewFreeHand().ParseFile(journalPath)
	if parseErr != nil {
		t.Fatalf("ParseFile: %v", parseErr)
	}
	if len(sessions) != 1 {
		t.Fatalf("expected 1 session, got %d", len(sessions))
	}
	s := sessions[0]

	tools := s.AllToolUses()
	if len(tools) != 2 {
		t.Fatalf("expected 2 tool uses, got %d: %+v", len(tools), tools)
	}
	if tools[0].ID != "fh-call-1" || tools[0].Input != alphaArgs {
		t.Errorf("tool[0] = %+v, want id=fh-call-1 input=%s", tools[0], alphaArgs)
	}
	if tools[1].ID != "fh-call-2" || tools[1].Input != `{"command": "echo beta"}` {
		t.Errorf("tool[1] = %+v, want id=fh-call-2", tools[1])
	}

	var results []entity.ToolResult
	for _, m := range s.Messages {
		results = append(results, m.ToolResults...)
	}
	if len(results) != 2 {
		t.Fatalf("expected 2 tool results (finish dropped), got %d: %+v", len(results), results)
	}
	if results[0].ToolUseID != "fh-call-1" ||
		results[0].Content != "line1\nline2\n[exit 0, 0.2s]" {
		t.Errorf("result[0] = %+v, want fh-call-1 with multiline header stripped", results[0])
	}
	if results[1].ToolUseID != "fh-call-2" ||
		results[1].Content != "beta-out\n[exit 0, 0.1s]" {
		t.Errorf("result[1] = %+v, want fh-call-2", results[1])
	}

	// The object-args finish is dropped; only the writer-shaped one renders.
	assistants := textMessages(s, claude.RoleAssistant)
	if len(assistants) != 1 || assistants[0].Text != "Finished via JSON-string args." {
		t.Errorf("assistants = %+v, want finish summary from JSON-string args", assistants)
	}
}

func TestFreeHandParser_ParseFile_NonASCIIPromptUnsafeTitleSlug(t *testing.T) {
	root := t.TempDir()
	sessMeta := mustMarshal(t, map[string]any{
		"id":      "fh-unsafe-title",
		"title":   "../../Fix /api/v1: crash (branch)",
		"project": "/repo/app",
	})
	userLine := mustMarshal(t, map[string]any{
		"kind": "user",
		"ts":   1775978560.0,
		"text": "認証エラーを修正 🎉",
	})

	_, journalPath := freehandSessionFixture(
		t, root, "fh-unsafe-title", sessMeta, "", "", nil, []string{userLine},
	)

	sessions, parseErr := NewFreeHand().ParseFile(journalPath)
	if parseErr != nil {
		t.Fatalf("ParseFile: %v", parseErr)
	}
	if len(sessions) != 1 {
		t.Fatalf("expected 1 session, got %d", len(sessions))
	}

	gotSlug, gotTitle := slug.ForTitle(sessions[0], "")
	wantSlug := "fix-api-v1-crash-branch"
	if gotSlug != wantSlug {
		t.Errorf("slug.ForTitle() slug = %q, want %q", gotSlug, wantSlug)
	}
	if gotTitle != "" {
		t.Errorf("slug.ForTitle() title = %q, want empty", gotTitle)
	}
	if strings.ContainsAny(gotSlug, "/\\:") || strings.Contains(gotSlug, "..") {
		t.Errorf("slug.ForTitle() returned unsafe path slug %q", gotSlug)
	}
}

func TestFreeHandParser_ParseFile_UnusableTitleFallsBackToID(t *testing.T) {
	for _, title := range []string{"../../../", "認証エラー"} {
		t.Run(title, func(t *testing.T) {
			root := t.TempDir()
			sessMeta := mustMarshal(t, map[string]any{
				"id":      "fh-no-title",
				"title":   title,
				"project": "/repo/app",
			})
			userLine := mustMarshal(t, map[string]any{
				"kind": "user", "ts": 1775978570.0, "text": "🎉",
			})

			_, journalPath := freehandSessionFixture(
				t, root, "fh-no-title", sessMeta, "", "", nil,
				[]string{userLine},
			)

			sessions, parseErr := NewFreeHand().ParseFile(journalPath)
			if parseErr != nil {
				t.Fatalf("ParseFile: %v", parseErr)
			}
			if len(sessions) != 1 {
				t.Fatalf("expected 1 session, got %d", len(sessions))
			}
			s := sessions[0]

			if s.Slug != "fh-no-title" {
				t.Errorf("Slug = %q, want the session ID fh-no-title", s.Slug)
			}
			gotSlug, gotTitle := slug.ForTitle(s, "")
			if gotSlug != "fh-no-title" || gotTitle != "" {
				t.Errorf("slug.ForTitle() = (%q, %q), want (fh-no-title, empty)",
					gotSlug, gotTitle)
			}
			heading := frontmatter.ResolveHeading(gotTitle, s.Slug, "")
			if heading != "fh-no-title" {
				t.Errorf("ResolveHeading() = %q, want fh-no-title", heading)
			}
		})
	}
}

func TestFreeHandParser_ParseFile_IDFromDirectoryName(t *testing.T) {
	for _, metaID := range []string{"../../evil", "/../../X"} {
		t.Run(metaID, func(t *testing.T) {
			root := t.TempDir()
			sessMeta := mustMarshal(t, map[string]any{
				"id":      metaID,
				"project": "/repo/app",
			})
			userLine := mustMarshal(t, map[string]any{
				"kind": "user", "ts": 1775978580.0, "text": "Fix the build",
			})

			_, journalPath := freehandSessionFixture(
				t, root, "fh-safe-id", sessMeta, "", "", nil,
				[]string{userLine},
			)

			sessions, parseErr := NewFreeHand().ParseFile(journalPath)
			if parseErr != nil {
				t.Fatalf("ParseFile: %v", parseErr)
			}
			if len(sessions) != 1 {
				t.Fatalf("expected 1 session, got %d", len(sessions))
			}
			s := sessions[0]

			if s.ID != "fh-safe-id" {
				t.Errorf("ID = %q, want the session directory name fh-safe-id",
					s.ID)
			}
			if strings.ContainsAny(s.Slug, "/\\:") ||
				strings.Contains(s.Slug, "..") {
				t.Errorf("Slug = %q, want a filename-safe slug", s.Slug)
			}
		})
	}
}

func TestFreeHandParser_ParseFile_ZeroProseAndMalformed(t *testing.T) {
	root := t.TempDir()

	// Zero-prose: context_only + empty-after-context-strip + model_call.
	_, zeroPath := freehandSessionFixture(
		t, root, "sess-empty",
		`{"id":"sess-empty","project":"/repo/x"}`, "", "", nil,
		[]string{
			`{"kind":"user","ts":1775978600.0,"text":"<context>only</context>","context_only":true}`,
			`{"kind":"user","ts":1775978601.0,"text":"<context>only</context>   "}`,
			`{"kind":"model_call","ts":1775978602.0,"model":"m1","input_tokens":10,"output_tokens":5}`,
		},
	)
	zeroSessions, zeroErr := NewFreeHand().ParseFile(zeroPath)
	if zeroErr != nil {
		t.Fatalf("ParseFile (zero prose): %v", zeroErr)
	}
	if zeroSessions != nil {
		t.Errorf("expected nil for zero-prose session, got %+v", zeroSessions)
	}

	// Malformed lines and torn trailing line are skipped cleanly.
	_, malPath := freehandSessionFixture(
		t, root, "sess-malformed",
		`{"id":"sess-malformed","cwd":"/repo/fallback"}`, "", "", nil,
		[]string{
			"not json at all",
			`{"kind":"user","ts":1775978700.0,"text":"survives malformed"}`,
			`{"kind":"assistant","ts":1775978701.0,"text":"truncated`,
		},
	)
	malSessions, malErr := NewFreeHand().ParseFile(malPath)
	if malErr != nil {
		t.Fatalf("ParseFile (malformed): %v", malErr)
	}
	if len(malSessions) != 1 || len(malSessions[0].Messages) != 1 {
		t.Fatalf("expected 1 session with 1 message, got %+v", malSessions)
	}
	if malSessions[0].CWD != "/repo/fallback" {
		t.Errorf("CWD fallback = %q, want /repo/fallback", malSessions[0].CWD)
	}
}

func TestFreeHandParser_ParseLine(t *testing.T) {
	p := NewFreeHand()
	tests := []struct {
		name       string
		line       string
		wantMsg    bool
		wantErr    bool
		wantRole   string
		wantText   string
		wantAPIErr bool
	}{
		{
			name: "empty line",
			line: "",
		},
		{
			name:    "invalid JSON",
			line:    "{not valid",
			wantErr: true,
		},
		{
			name:     "user with context stripped",
			line:     `{"kind":"user","ts":1775978800.0,"text":"<context>env</context>\n\nHello"}`,
			wantMsg:  true,
			wantRole: claude.RoleUser,
			wantText: "Hello",
		},
		{
			name: "context_only user skipped",
			line: `{"kind":"user","ts":1775978800.0,"text":"<context>env</context>","context_only":true}`,
		},
		{
			name:     "assistant prose",
			line:     `{"kind":"assistant","ts":1775978801.0,"text":"Done."}`,
			wantMsg:  true,
			wantRole: claude.RoleAssistant,
			wantText: "Done.",
		},
		{
			name:     "reasoning",
			line:     `{"kind":"reasoning","ts":1775978801.5,"text":"Thinking"}`,
			wantMsg:  true,
			wantRole: claude.RoleAssistant,
		},
		{
			name:     "finish tool_call becomes assistant prose",
			line:     `{"kind":"tool_call","ts":1775978802.0,"tool":"finish","args":"{\"summary\": \"All set\"}"}`,
			wantMsg:  true,
			wantRole: claude.RoleAssistant,
			wantText: "All set",
		},
		{
			// FreeHand 0.1.3 writes args as a JSON-encoded string only.
			name: "finish tool_call with object args dropped",
			line: `{"kind":"tool_call","ts":1775978802.1,"tool":"finish","args":{"summary":"All set"}}`,
		},
		{
			name:     "bash tool_call",
			line:     `{"kind":"tool_call","ts":1775978802.5,"tool":"bash","args":"{\"command\": \"pwd\"}"}`,
			wantMsg:  true,
			wantRole: claude.RoleAssistant,
		},
		{
			name:     "tool_result stateless",
			line:     `{"kind":"tool_result","ts":1775978803.0,"tool":"bash","exit_code":0,"duration_s":0.2}`,
			wantMsg:  true,
			wantRole: claude.RoleUser,
		},
		{
			name: "finish tool_result skipped",
			line: `{"kind":"tool_result","ts":1775978803.2,"tool":"finish","text":"done"}`,
		},
		{
			name:     "tool_error",
			line:     `{"kind":"tool_error","ts":1775978803.5,"tool":"bash","error":"boom"}`,
			wantMsg:  true,
			wantRole: claude.RoleUser,
		},
		{
			name:     "transcript_edit",
			line:     `{"kind":"transcript_edit","ts":1775978804.0,"items_before":4,"items_after":2}`,
			wantMsg:  true,
			wantRole: claude.RoleAssistant,
			wantText: "[context edited: 4 -> 2 items]" +
				token.MetaSeparator + cfgFreeHand.ActorModel,
		},
		{
			name:     "transcript_edit with tokens_after_est",
			line:     `{"kind":"transcript_edit","ts":1775978804.1,"when":"mid-turn","items_before":10,"items_after":6,"tokens_before":4000,"tokens_after_est":2200}`,
			wantMsg:  true,
			wantRole: claude.RoleAssistant,
			wantText: "[context edited: 10 -> 6 items, 4000 -> 2200 tokens]" +
				token.MetaSeparator + cfgFreeHand.ActorModel,
		},
		{
			name:     "transcript_edit without an estimate falls back to items",
			line:     `{"kind":"transcript_edit","ts":1775978804.2,"when":"mid-turn","items_before":12,"items_after":8,"tokens_before":4000,"tokens_after":2100,"tokens_after_est":null}`,
			wantMsg:  true,
			wantRole: claude.RoleAssistant,
			wantText: "[context edited: 12 -> 8 items]" +
				token.MetaSeparator + cfgFreeHand.ActorModel,
		},
		{
			name:     "transcript_edit with a zero estimate",
			line:     `{"kind":"transcript_edit","ts":1775978804.3,"when":"mid-turn","items_before":10,"items_after":0,"tokens_before":4000,"tokens_after_est":0}`,
			wantMsg:  true,
			wantRole: claude.RoleAssistant,
			wantText: "[context edited: 10 -> 0 items, 4000 -> 0 tokens]" +
				token.MetaSeparator + cfgFreeHand.ActorModel,
		},
		{
			name:     "transcript_edit ignores actor key",
			line:     `{"kind":"transcript_edit","ts":1775978804.4,"when":"mid-turn","actor":"user","items_before":4,"items_after":2}`,
			wantMsg:  true,
			wantRole: claude.RoleAssistant,
			wantText: "[context edited: 4 -> 2 items]" +
				token.MetaSeparator + cfgFreeHand.ActorModel,
		},
		{
			name:       "transcript_revert",
			line:       `{"kind":"transcript_revert","ts":1775978805.0,"error":"corrupt"}`,
			wantMsg:    true,
			wantRole:   claude.RoleAssistant,
			wantText:   "corrupt",
			wantAPIErr: true,
		},
		{
			name:     "interrupt",
			line:     `{"kind":"interrupt","ts":1775978806.0}`,
			wantMsg:  true,
			wantRole: claude.RoleAssistant,
			wantText: cfgFreeHand.InterruptedMarker,
		},
		{
			name:       "refusal",
			line:       `{"kind":"refusal","ts":1775978807.0}`,
			wantMsg:    true,
			wantRole:   claude.RoleAssistant,
			wantText:   cfgFreeHand.RefusalMarker,
			wantAPIErr: true,
		},
		{
			name:       "turn_end error",
			line:       `{"ts":1775978807.5,"turn":2,"kind":"turn_end","status":"error","summary":"API 500 error"}`,
			wantMsg:    true,
			wantRole:   claude.RoleAssistant,
			wantText:   "API 500 error",
			wantAPIErr: true,
		},
		{
			name: "turn_end ok skipped",
			line: `{"ts":1775978807.6,"turn":1,"kind":"turn_end","status":"ok","summary":"done"}`,
		},
		{
			name: "rewind skipped",
			line: `{"kind":"rewind","ts":1775978808.0,"users":1}`,
		},
		{
			name: "model_call skipped",
			line: `{"kind":"model_call","ts":1775978809.0,"model":"m"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg, sessID, parseErr := p.ParseLine([]byte(tt.line))
			if (parseErr != nil) != tt.wantErr {
				t.Fatalf("ParseLine error = %v, wantErr %v", parseErr, tt.wantErr)
			}
			if sessID != "" {
				t.Errorf("sessID = %q, want empty", sessID)
			}
			if !tt.wantMsg {
				if msg != nil {
					t.Errorf("got message %+v, want nil", msg)
				}
				return
			}
			if msg == nil {
				t.Fatal("got nil message, want non-nil")
			}
			if msg.Role != tt.wantRole {
				t.Errorf("Role = %q, want %q", msg.Role, tt.wantRole)
			}
			if msg.Text != tt.wantText {
				t.Errorf("Text = %q, want %q", msg.Text, tt.wantText)
			}
			if msg.IsApiError != tt.wantAPIErr {
				t.Errorf("IsApiError = %v, want %v", msg.IsApiError, tt.wantAPIErr)
			}
		})
	}
}

func TestFreeHandParser_ContextualSkipDir(t *testing.T) {
	root := t.TempDir()

	claudeLine := `{"uuid":"u1","sessionId":"cc-generic","slug":"cc","type":"user","timestamp":"2026-04-12T10:00:00Z","cwd":"/repo/generic","version":"2.1.0","message":{"role":"user","content":[{"type":"text","text":"generic session"}]}}` + "\n"
	decoyClaudeLine := `{"uuid":"u2","sessionId":"cc-decoy","slug":"decoy","type":"user","timestamp":"2026-04-12T10:00:00Z","cwd":"/repo/decoy","version":"2.1.0","message":{"role":"user","content":[{"type":"text","text":"should be skipped"}]}}` + "\n"

	// 1. Real FreeHand session containing snapshots.git, log/outputs, and
	// images directories — decoy .jsonl inside those MUST be skipped.
	sessDir, _ := freehandSessionFixture(
		t, root, "fh-real",
		`{"id":"fh-real","project":"/repo/real"}`, "", "", nil,
		[]string{`{"kind":"user","ts":1775978900.0,"text":"real freehand"}`},
	)
	for _, decoyDir := range []string{
		filepath.Join(sessDir, cfgFreeHand.DirSnapshotsGit),
		filepath.Join(sessDir, cfgFreeHand.DirLog, cfgFreeHand.DirOutputs),
		filepath.Join(sessDir, cfgFreeHand.DirImages),
	} {
		if mkErr := os.MkdirAll(decoyDir, 0750); mkErr != nil {
			t.Fatal(mkErr)
		}
		if writeErr := os.WriteFile(
			filepath.Join(decoyDir, "decoy.jsonl"), []byte(decoyClaudeLine), 0600,
		); writeErr != nil {
			t.Fatal(writeErr)
		}
	}

	// 2. Generic user directories named `outputs/` and `images/` (and
	// `log/outputs/` without sibling `journal.jsonl`) MUST NOT be skipped!
	genericOutputs := filepath.Join(root, "user-project", cfgFreeHand.DirOutputs)
	genericImages := filepath.Join(root, "user-project", cfgFreeHand.DirImages)
	genericLogOut := filepath.Join(
		root, "other-project", cfgFreeHand.DirLog, cfgFreeHand.DirOutputs,
	)
	genericSnap := filepath.Join(root, "user-project", cfgFreeHand.DirSnapshotsGit)
	for i, d := range []string{
		genericOutputs, genericImages, genericLogOut, genericSnap,
	} {
		if mkErr := os.MkdirAll(d, 0750); mkErr != nil {
			t.Fatal(mkErr)
		}
		id := []string{"cc-gen-1", "cc-gen-2", "cc-gen-3", "cc-gen-4"}[i]
		line := bytes.ReplaceAll([]byte(claudeLine), []byte("cc-generic"), []byte(id))
		if writeErr := os.WriteFile(
			filepath.Join(d, id+".jsonl"), line, 0600,
		); writeErr != nil {
			t.Fatal(writeErr)
		}
	}

	sessions, parseErrs, scanErr := ScanDirectoryWithErrors(root, nil)
	if scanErr != nil {
		t.Fatalf("ScanDirectoryWithErrors: %v", scanErr)
	}
	if len(parseErrs) != 0 {
		t.Fatalf("parseErrs: %v", parseErrs)
	}

	found := make(map[string]bool)
	for _, s := range sessions {
		found[s.ID] = true
	}

	if found["cc-decoy"] {
		t.Error("decoy inside FreeHand internal dirs should have been skipped")
	}
	for _, wantID := range []string{
		"fh-real", "cc-gen-1", "cc-gen-2", "cc-gen-3", "cc-gen-4",
	} {
		if !found[wantID] {
			t.Errorf("expected session %q to be discovered; found=%v", wantID, found)
		}
	}
}

func TestFreeHandSessionDirs_And_FindSessionsForCWD(t *testing.T) {
	// Absent sessions directory -> nil.
	emptyHome := t.TempDir()
	isolateFreeHandEnv(t, emptyHome)
	if got := FreeHandSessionDirs(); got != nil {
		t.Errorf("expected nil when sessions dir absent, got %v", got)
	}

	// File where sessions dir should be -> nil.
	fileHome := t.TempDir()
	if writeErr := os.WriteFile(
		filepath.Join(fileHome, cfgFreeHand.DirSessions), []byte("x"), 0600,
	); writeErr != nil {
		t.Fatal(writeErr)
	}
	isolateFreeHandEnv(t, fileHome)
	if got := FreeHandSessionDirs(); got != nil {
		t.Errorf("expected nil when sessions path is a file, got %v", got)
	}

	// Default ~/.freehand/sessions when FREEHAND_HOME is unset.
	fakeUserHome := t.TempDir()
	defaultSessions := filepath.Join(
		fakeUserHome, cfgFreeHand.DirHome, cfgFreeHand.DirSessions,
	)
	if mkErr := os.MkdirAll(defaultSessions, 0750); mkErr != nil {
		t.Fatal(mkErr)
	}
	t.Setenv("HOME", fakeUserHome)
	t.Setenv("USERPROFILE", fakeUserHome)
	t.Setenv(cfgFreeHand.EnvHome, "")
	gotDefault := FreeHandSessionDirs()
	if len(gotDefault) != 1 || gotDefault[0] != defaultSessions {
		t.Errorf("default FreeHandSessionDirs() = %v, want [%s]", gotDefault, defaultSessions)
	}

	// A set FREEHAND_HOME is used verbatim, as FreeHand does: a
	// whitespace-only value is not trimmed into the ~/.freehand fallback.
	t.Setenv(cfgFreeHand.EnvHome, "   ")
	if got := FreeHandSessionDirs(); got != nil {
		t.Errorf("whitespace FreeHandSessionDirs() = %v, want nil (no fallback)", got)
	}

	// FREEHAND_HOME override + trash/ exclusion + FindSessionsForCWD.
	fhHome := t.TempDir()
	isolateFreeHandEnv(t, fhHome)

	targetRepo := filepath.Join(t.TempDir(), "my-freehand-repo")
	if mkErr := os.MkdirAll(targetRepo, 0750); mkErr != nil {
		t.Fatal(mkErr)
	}
	sessMeta := mustMarshal(t, map[string]any{
		"id":      "fh-cwd-match",
		"title":   "Worktree session",
		"project": targetRepo,
		"cwd":     filepath.Join(t.TempDir(), "deleted-wt"),
	})
	freehandSessionFixture(
		t, fhHome, "fh-cwd-match", sessMeta, "", "", nil,
		[]string{`{"kind":"user","ts":1775979000.0,"text":"Find me by project"}`},
	)

	// Session inside trash/ MUST NOT be scanned.
	trashDir := filepath.Join(fhHome, "trash", "fh-trashed", cfgFreeHand.DirLog)
	if mkErr := os.MkdirAll(trashDir, 0750); mkErr != nil {
		t.Fatal(mkErr)
	}
	trashMeta := mustMarshal(t, map[string]any{
		"id": "fh-trashed", "project": targetRepo,
	})
	if writeErr := os.WriteFile(
		filepath.Join(fhHome, "trash", "fh-trashed", cfgFreeHand.FileSessionJSON),
		[]byte(trashMeta), 0600,
	); writeErr != nil {
		t.Fatal(writeErr)
	}
	if writeErr := os.WriteFile(
		filepath.Join(trashDir, cfgFreeHand.FileJournalJSONL),
		[]byte(`{"kind":"user","ts":1775979001.0,"text":"Trashed"}`+"\n"),
		0600,
	); writeErr != nil {
		t.Fatal(writeErr)
	}

	// Verify registered tool lookup.
	if find(session.ToolFreeHand) == nil {
		t.Fatal("expected FreeHand parser registered")
	}

	found, findErr := FindSessionsForCWD(targetRepo)
	if findErr != nil {
		t.Fatalf("FindSessionsForCWD: %v", findErr)
	}
	if len(found) != 1 || found[0].ID != "fh-cwd-match" {
		t.Fatalf("FindSessionsForCWD() = %+v, want [fh-cwd-match]", found)
	}
}

func TestFreeHandParser_ParseFile_HeadlessTaskMd(t *testing.T) {
	root := t.TempDir()

	// Pure headless `freehand -p`: task.md holds the opening task and
	// log/journal.jsonl emits NO user event.
	sessID := "20261206-180000-aa11bb"
	sessDir := filepath.Join(root, cfgFreeHand.DirSessions, sessID)
	absOut := filepath.Join(sessDir, cfgFreeHand.DirLog, cfgFreeHand.DirOutputs, "t001_c1.txt")
	lines := []string{
		`{"ts":1775979100.0,"turn":1,"kind":"reasoning","text":"Inspect failing test."}`,
		mustMarshal(t, map[string]any{
			"ts":   1775979101.0,
			"turn": 1,
			"kind": "tool_call",
			"tool": "bash",
			"args": `{"command":"pytest -q"}`,
		}),
		mustMarshal(t, map[string]any{
			"ts":         1775979102.0,
			"turn":       1,
			"kind":       "tool_result",
			"tool":       "bash",
			"output":     absOut,
			"exit_code":  0,
			"duration_s": 0.6,
		}),
		`{"ts":1775979103.0,"turn":1,"kind":"assistant","text":"Bug fixed and tests pass."}`,
		`{"ts":1775979104.0,"turn":1,"kind":"model_call","model":"gpt-5.4","input_tokens":500,"output_tokens":120}`,
		`{"ts":1775979104.5,"turn":1,"kind":"turn_end","status":"ok","summary":"done"}`,
	}

	_, journalPath := freehandSessionFixture(
		t, root, sessID,
		`{"id":"20261206-180000-aa11bb","title":"Fix headless bug","project":"/repo/app"}`,
		`{"model":"gpt-5.4"}`, "",
		map[string]string{"t001_c1.txt": "$ pytest -q\n5 passed in 0.4s\n"},
		lines,
	)
	taskPath := filepath.Join(sessDir, cfgFreeHand.FileTaskMd)
	if writeErr := os.WriteFile(
		taskPath,
		[]byte("<context>\ncwd: /repo/app\n</context>\n\nFix the bug\n"),
		0600,
	); writeErr != nil {
		t.Fatal(writeErr)
	}

	sessions, parseErr := NewFreeHand().ParseFile(journalPath)
	if parseErr != nil {
		t.Fatalf("ParseFile (headless -p): %v", parseErr)
	}
	if len(sessions) != 1 {
		t.Fatalf("expected 1 headless session, got %d", len(sessions))
	}
	s := sessions[0]

	users := textMessages(s, claude.RoleUser)
	if len(users) != 1 || users[0].Text != "Fix the bug" {
		t.Fatalf("headless user messages = %+v, want [Fix the bug]", users)
	}
	if s.FirstUserMsg != "Fix the bug" {
		t.Errorf("FirstUserMsg = %q, want Fix the bug", s.FirstUserMsg)
	}
	if !users[0].Timestamp.Equal(time.Unix(1775979100, 0).UTC()) {
		t.Errorf("synthetic task TS = %v, want earliest event TS", users[0].Timestamp)
	}
	var results []entity.ToolResult
	for _, m := range s.Messages {
		results = append(results, m.ToolResults...)
	}
	if len(results) != 1 || results[0].Content != "5 passed in 0.4s\n[exit 0, 0.6s]" {
		t.Errorf("headless bash result = %+v", results)
	}
	assistants := textMessages(s, claude.RoleAssistant)
	if len(assistants) != 1 || assistants[0].Text != "Bug fixed and tests pass." {
		t.Errorf("headless assistants = %+v", assistants)
	}

	// Headless -p resumed interactively later: task.md must still prepend
	// before the initial assistant turn even though a later user event exists.
	resumedDir, resumedJournal := freehandSessionFixture(
		t, root, "20261206-180500-cc22dd",
		`{"id":"20261206-180500-cc22dd","project":"/repo/app"}`, "", "", nil,
		[]string{
			`{"ts":1775979200.0,"turn":1,"kind":"assistant","text":"Initial fix done."}`,
			`{"ts":1775979210.0,"turn":2,"kind":"user","text":"<context>resume</context>\n\nAdd a test too"}`,
			`{"ts":1775979215.0,"turn":2,"kind":"assistant","text":"Added regression test."}`,
		},
	)
	if writeErr := os.WriteFile(
		filepath.Join(resumedDir, cfgFreeHand.FileTaskMd),
		[]byte("<context>env</context>\n\nOriginal headless task"),
		0600,
	); writeErr != nil {
		t.Fatal(writeErr)
	}
	resumedSessions, resumedErr := NewFreeHand().ParseFile(resumedJournal)
	if resumedErr != nil || len(resumedSessions) != 1 {
		t.Fatalf("ParseFile (resumed headless): %v / %+v", resumedErr, resumedSessions)
	}
	resumedUsers := textMessages(resumedSessions[0], claude.RoleUser)
	if len(resumedUsers) != 2 ||
		resumedUsers[0].Text != "Original headless task" ||
		resumedUsers[1].Text != "Add a test too" {
		t.Errorf("resumed headless users = %+v", resumedUsers)
	}

	// Symlinked task.md pointing outside session MUST be rejected.
	secretFile := filepath.Join(root, "secret-task.txt")
	if writeErr := os.WriteFile(secretFile, []byte("SECRET_TASK"), 0600); writeErr != nil {
		t.Fatal(writeErr)
	}
	symTaskDir, symTaskJournal := freehandSessionFixture(
		t, root, "20261206-181000-ee33ff",
		`{"id":"20261206-181000-ee33ff","project":"/repo/app"}`, "", "", nil,
		[]string{`{"ts":1775979300.0,"turn":1,"kind":"assistant","text":"Done."}`},
	)
	if linkErr := os.Symlink(
		secretFile, filepath.Join(symTaskDir, cfgFreeHand.FileTaskMd),
	); linkErr != nil {
		t.Logf("os.Symlink(task.md) unavailable: %v", linkErr)
	} else {
		symSess, symErr := NewFreeHand().ParseFile(symTaskJournal)
		if symErr != nil {
			t.Fatalf("ParseFile (symlink task.md): %v", symErr)
		}
		if symSess != nil {
			t.Errorf("symlinked task.md should be ignored (zero prose -> nil), got %+v", symSess)
		}
	}
}

func TestFreeHandParser_ParseFile_RejectedToolCallSinglePending(t *testing.T) {
	root := t.TempDir()
	outputs := map[string]string{
		"t001_c2.txt": "$ echo B1\necho B2\nB1\nB2\n",
		"t001_c3.txt": "$ echo C\nC-out\n",
		"t001_c4.txt": "$ echo D\nD-out\n",
	}

	lines := []string{
		`{"ts":1775979400.0,"kind":"user","text":"Run commands"}`,
		// A is rejected (e.g. pre_bash hook or bad timeout_s): NO tool_result.
		mustMarshal(t, map[string]any{
			"ts":   1775979401.0,
			"kind": "tool_call",
			"tool": "bash",
			"args": `{"command":"echo A1\necho A2"}`,
		}),
		// B replaces pending slot; its result MUST attach to B, never A.
		mustMarshal(t, map[string]any{
			"ts":   1775979402.0,
			"kind": "tool_call",
			"tool": "bash",
			"args": `{"command":"echo B1\necho B2"}`,
		}),
		`{"ts":1775979402.3,"kind":"tool_result","tool":"bash","output":"log/outputs/t001_c2.txt","exit_code":1,"duration_s":0.3}`,
		// C followed by mismatched apply_patch result: stays unmatched, then bash result pairs with C.
		mustMarshal(t, map[string]any{
			"ts":   1775979403.0,
			"kind": "tool_call",
			"tool": "bash",
			"args": `{"command":"echo C"}`,
		}),
		`{"ts":1775979403.1,"kind":"tool_result","tool":"apply_patch","text":"stray patch result"}`,
		`{"ts":1775979403.2,"kind":"tool_result","tool":"bash","output":"log/outputs/t001_c3.txt","exit_code":0,"duration_s":0.1}`,
		// D followed by finish clears pending slot; stray result must NOT attach to D.
		mustMarshal(t, map[string]any{
			"ts":   1775979404.0,
			"kind": "tool_call",
			"tool": "bash",
			"args": `{"command":"echo D"}`,
		}),
		mustMarshal(t, map[string]any{
			"ts":   1775979405.0,
			"kind": "tool_call",
			"tool": "finish",
			"args": `{"summary":"All done."}`,
		}),
		`{"ts":1775979405.1,"kind":"tool_result","tool":"bash","output":"log/outputs/t001_c4.txt","exit_code":0,"duration_s":0.1}`,
	}

	_, journalPath := freehandSessionFixture(
		t, root, "sess-single-pending",
		`{"id":"sess-single-pending","project":"/repo/app"}`, "", "", outputs, lines,
	)

	sessions, parseErr := NewFreeHand().ParseFile(journalPath)
	if parseErr != nil {
		t.Fatalf("ParseFile: %v", parseErr)
	}
	if len(sessions) != 1 {
		t.Fatalf("expected 1 session, got %d", len(sessions))
	}
	s := sessions[0]

	tools := s.AllToolUses()
	if len(tools) != 4 {
		t.Fatalf("expected 4 tool uses (A,B,C,D), got %d: %+v", len(tools), tools)
	}
	if tools[0].ID != "fh-call-1" || tools[1].ID != "fh-call-2" ||
		tools[2].ID != "fh-call-3" || tools[3].ID != "fh-call-4" {
		t.Fatalf("unexpected tool IDs: %+v", tools)
	}

	var results []entity.ToolResult
	for _, m := range s.Messages {
		results = append(results, m.ToolResults...)
	}
	if len(results) != 4 {
		t.Fatalf("expected 4 tool results, got %d: %+v", len(results), results)
	}

	// Result 0 MUST attach strictly to B (fh-call-2), with multiline $ <B> stripped and IsError=true.
	if results[0].ToolUseID != "fh-call-2" ||
		!results[0].IsError ||
		results[0].Content != "B1\nB2\n[exit 1, 0.3s]" {
		t.Errorf("result[0] (for B) = %+v", results[0])
	}
	// Verify A (fh-call-1) has NO tool result attached.
	for i, r := range results {
		if r.ToolUseID == "fh-call-1" {
			t.Errorf("result[%d] erroneously attached to rejected call A: %+v", i, r)
		}
	}
	// Result 1 (mismatched apply_patch) left unmatched (empty ToolUseID).
	if results[1].ToolUseID != "" || results[1].Content != "stray patch result" {
		t.Errorf("result[1] (mismatched) = %+v", results[1])
	}
	// Result 2 (bash) still pairs cleanly with C (fh-call-3).
	if results[2].ToolUseID != "fh-call-3" || results[2].Content != "C-out\n[exit 0, 0.1s]" {
		t.Errorf("result[2] (for C) = %+v", results[2])
	}
	// Result 3 (after finish) left unmatched (finish cleared D).
	if results[3].ToolUseID != "" {
		t.Errorf("result[3] (after finish) erroneously attached to %q", results[3].ToolUseID)
	}
}

func TestFreeHandParser_ParseFile_OutputPathSymlinkHomeAndMoved(t *testing.T) {
	root := t.TempDir()
	realHome := filepath.Join(root, "real-freehand")
	outputs := map[string]string{
		"t001_c1.txt": "$ echo moved-posix\nmoved-posix\n",
		"t002_c1.txt": "$ echo moved-win\nmoved-win\n",
		"t003_c1.txt": "$ echo symlink-home\nsymlink-home\n",
	}

	linkHome := filepath.Join(root, "link-freehand")
	symlinkOK := os.Symlink(realHome, linkHome) == nil
	sessID := "20261206-181500-112233"
	unresolvedOut := filepath.Join(
		linkHome, cfgFreeHand.DirSessions, sessID,
		cfgFreeHand.DirLog, cfgFreeHand.DirOutputs, "t003_c1.txt",
	)

	lines := []string{
		`{"ts":1775979500.0,"kind":"user","text":"Check relocated outputs"}`,
		mustMarshal(t, map[string]any{
			"ts":   1775979501.0,
			"kind": "tool_call",
			"tool": "bash",
			"args": `{"command":"echo moved-posix"}`,
		}),
		`{"ts":1775979501.1,"kind":"tool_result","tool":"bash","output":"/old-home/.freehand/sessions/fork-parent/log/outputs/t001_c1.txt","exit_code":0,"duration_s":0.1}`,
		mustMarshal(t, map[string]any{
			"ts":   1775979502.0,
			"kind": "tool_call",
			"tool": "bash",
			"args": `{"command":"echo moved-win"}`,
		}),
		mustMarshal(t, map[string]any{
			"ts":         1775979502.1,
			"kind":       "tool_result",
			"tool":       "bash",
			"output":     `C:\Users\old\.freehand\sessions\fork-parent\log\outputs\t002_c1.txt`,
			"exit_code":  0,
			"duration_s": 0.1,
		}),
		mustMarshal(t, map[string]any{
			"ts":   1775979503.0,
			"kind": "tool_call",
			"tool": "bash",
			"args": `{"command":"echo symlink-home"}`,
		}),
		mustMarshal(t, map[string]any{
			"ts":         1775979503.1,
			"kind":       "tool_result",
			"tool":       "bash",
			"output":     unresolvedOut,
			"exit_code":  0,
			"duration_s": 0.1,
		}),
	}

	_, realJournal := freehandSessionFixture(
		t, realHome, sessID,
		`{"id":"20261206-181500-112233","project":"/repo/moved"}`, "", "",
		outputs, lines,
	)

	check := func(t *testing.T, journalPath string) {
		t.Helper()
		sessions, parseErr := NewFreeHand().ParseFile(journalPath)
		if parseErr != nil {
			t.Fatalf("ParseFile(%s): %v", journalPath, parseErr)
		}
		if len(sessions) != 1 {
			t.Fatalf("expected 1 session, got %d", len(sessions))
		}
		var results []entity.ToolResult
		for _, m := range sessions[0].Messages {
			results = append(results, m.ToolResults...)
		}
		want := []string{
			"moved-posix\n[exit 0, 0.1s]",
			"moved-win\n[exit 0, 0.1s]",
			"symlink-home\n[exit 0, 0.1s]",
		}
		if len(results) != len(want) {
			t.Fatalf("results = %+v, want %d", results, len(want))
		}
		for i, w := range want {
			if results[i].Content != w {
				t.Errorf("result[%d] = %q, want %q", i, results[i].Content, w)
			}
		}
	}

	// Parse via resolved realHome path while journal contains moved & linkHome paths.
	check(t, realJournal)

	// Also parse via symlinked linkHome path when OS permits symlinks.
	if symlinkOK {
		linkJournal := filepath.Join(
			linkHome, cfgFreeHand.DirSessions, sessID,
			cfgFreeHand.DirLog, cfgFreeHand.FileJournalJSONL,
		)
		check(t, linkJournal)
	} else {
		t.Log("os.Symlink unavailable; verified moved POSIX/Windows and unresolved paths via realHome")
	}
}

func TestFreeHandParser_ParseFile_RealOnDiskFormat(t *testing.T) {
	root := t.TempDir()
	sessID := "20261206-180000-abc123"
	sessDir := filepath.Join(root, cfgFreeHand.DirSessions, sessID)
	absOut1 := filepath.Join(sessDir, cfgFreeHand.DirLog, cfgFreeHand.DirOutputs, "t001_c1.txt")
	absOut2 := filepath.Join(sessDir, cfgFreeHand.DirLog, cfgFreeHand.DirOutputs, "t001_c2.txt")

	lines := []string{
		`{"ts":1775979600.125,"turn":1,"kind":"user","text":"<context>\ncwd: /repo/py\n</context>\n\nRun pytest and fix failures"}`,
		`{"ts":1775979601.0,"turn":1,"kind":"reasoning","text":"Run pytest first."}`,
		`{"ts":1775979601.5,"turn":1,"kind":"tool_call","tool":"bash","args":"{\"command\":\"pytest -q\"}"}`,
		mustMarshal(t, map[string]any{
			"ts":         1775979602.5,
			"turn":       1,
			"kind":       "tool_result",
			"tool":       "bash",
			"output":     absOut1,
			"exit_code":  0,
			"duration_s": 1.0,
		}),
		`{"ts":1775979603.0,"turn":1,"kind":"tool_call","tool":"apply_patch","args":"{\"patch\":\"*** Begin Patch\"}"}`,
		mustMarshal(t, map[string]any{
			"ts":     1775979603.2,
			"turn":   1,
			"kind":   "tool_result",
			"tool":   "apply_patch",
			"output": absOut2,
		}),
		`{"ts":1775979604.0,"turn":1,"kind":"tool_call","tool":"finish","args":"{\"summary\":\"All 12 tests passed.\"}"}`,
		`{"ts":1775979604.1,"turn":1,"kind":"model_call","model":"claude-sonnet-4-6","input_tokens":800,"output_tokens":200}`,
		`{"ts":1775979604.2,"turn":1,"kind":"turn_end","status":"ok","summary":"All 12 tests passed."}`,
	}

	_, journalPath := freehandSessionFixture(
		t, root, sessID,
		`{"id":"20261206-180000-abc123","title":"Run pytest","project":"/repo/py","created":"2026-12-06T18:00:00+0000"}`,
		`{"model":"claude-sonnet-4-6"}`, "",
		map[string]string{
			"t001_c1.txt": "$ pytest -q\n12 passed in 0.8s\n",
			"t001_c2.txt": "Updated 1 file\n",
		},
		lines,
	)

	sessions, parseErr := NewFreeHand().ParseFile(journalPath)
	if parseErr != nil {
		t.Fatalf("ParseFile (real 0.1.3 format): %v", parseErr)
	}
	if len(sessions) != 1 {
		t.Fatalf("expected 1 session, got %d", len(sessions))
	}
	s := sessions[0]

	tools := s.AllToolUses()
	if len(tools) != 2 {
		t.Fatalf("expected 2 tool uses, got %d: %+v", len(tools), tools)
	}
	if tools[0].ID != "fh-call-1" || tools[0].Input != `{"command":"pytest -q"}` {
		t.Errorf("tool[0] = %+v", tools[0])
	}
	if tools[1].ID != "fh-call-2" || tools[1].Input != `{"patch":"*** Begin Patch"}` {
		t.Errorf("tool[1] = %+v", tools[1])
	}

	var results []entity.ToolResult
	for _, m := range s.Messages {
		results = append(results, m.ToolResults...)
	}
	if len(results) != 2 {
		t.Fatalf("expected 2 tool results, got %d", len(results))
	}
	if results[0].ToolUseID != "fh-call-1" ||
		results[0].Content != "12 passed in 0.8s\n[exit 0, 1.0s]" {
		t.Errorf("result[0] = %+v", results[0])
	}
	if results[1].ToolUseID != "fh-call-2" || results[1].Content != "Updated 1 file" {
		t.Errorf("result[1] = %+v", results[1])
	}

	assistants := textMessages(s, claude.RoleAssistant)
	if len(assistants) != 1 || assistants[0].Text != "All 12 tests passed." {
		t.Errorf("assistants = %+v", assistants)
	}
}

func TestFreeHandParser_ParseFile_ContextStripEveryUserMessage(t *testing.T) {
	root := t.TempDir()
	lines := []string{
		`{"ts":1775979700.0,"kind":"user","text":"<context>env0</context>\n\nDiscarded turn"}`,
		`{"ts":1775979701.0,"kind":"rewind","users":0}`,
		`{"ts":1775979702.0,"kind":"user","text":"<context>env1</context>\n\nFirst after rewind with </context> literal"}`,
		`{"ts":1775979703.0,"kind":"assistant","text":"Ack 1"}`,
		`{"ts":1775979704.0,"kind":"user","text":"<context>env2</context>\n\nSecond after resume with </context> kept"}`,
		`{"ts":1775979705.0,"kind":"user","text":"Keep mid-text <context>tag</context> intact"}`,
	}

	_, journalPath := freehandSessionFixture(
		t, root, "sess-ctx-multi",
		`{"id":"sess-ctx-multi","project":"/repo/app"}`, "", "", nil, lines,
	)

	sessions, parseErr := NewFreeHand().ParseFile(journalPath)
	if parseErr != nil || len(sessions) != 1 {
		t.Fatalf("ParseFile: %v / %+v", parseErr, sessions)
	}

	users := textMessages(sessions[0], claude.RoleUser)
	want := []string{
		"First after rewind with </context> literal",
		"Second after resume with </context> kept",
		"Keep mid-text <context>tag</context> intact",
	}
	if len(users) != len(want) {
		t.Fatalf("users = %+v, want %v", users, want)
	}
	for i, w := range want {
		if users[i].Text != w {
			t.Errorf("user[%d] = %q, want %q", i, users[i].Text, w)
		}
	}
}

func TestFreeHandParser_ParseFile_TurnEndError(t *testing.T) {
	root := t.TempDir()
	lines := []string{
		`{"ts":1775979800.0,"turn":1,"kind":"user","text":"Deploy service"}`,
		`{"ts":1775979801.0,"turn":1,"kind":"assistant","text":"Starting step 1."}`,
		`{"ts":1775979802.0,"turn":1,"kind":"turn_end","status":"ok","summary":"Step 1 complete"}`,
		`{"ts":1775979805.0,"turn":2,"kind":"user","text":"Continue"}`,
		`{"ts":1775979806.0,"turn":2,"kind":"turn_end","status":"error","summary":"API 500 error"}`,
	}

	_, journalPath := freehandSessionFixture(
		t, root, "sess-turn-end",
		`{"id":"sess-turn-end","project":"/repo/app"}`, "", "", nil, lines,
	)

	sessions, parseErr := NewFreeHand().ParseFile(journalPath)
	if parseErr != nil || len(sessions) != 1 {
		t.Fatalf("ParseFile: %v / %+v", parseErr, sessions)
	}
	s := sessions[0]
	if !s.HasErrors {
		t.Error("expected HasErrors=true after error turn_end")
	}

	assistants := textMessages(s, claude.RoleAssistant)
	if len(assistants) != 2 {
		t.Fatalf("expected 2 assistant messages (step 1 + error turn_end), got %+v", assistants)
	}
	if assistants[0].Text != "Starting step 1." || assistants[0].IsApiError {
		t.Errorf("assistant[0] = %+v", assistants[0])
	}
	if assistants[1].Text != "API 500 error" || !assistants[1].IsApiError {
		t.Errorf("assistant[1] = %+v, want API 500 error with IsApiError=true", assistants[1])
	}
}

func TestFreeHandParser_ParseFile_UTF8SafeTruncation(t *testing.T) {
	root := t.TempDir()

	// Exact MaxOutputBytes: MUST NOT be truncated.
	header := "$ dump\n"
	exactBody := header + strings.Repeat("a", cfgFreeHand.MaxOutputBytes-len(header))

	// Multibyte UTF-8 runes straddling MaxOutputBytes:
	// - 4-byte emoji 🎉 with 1, 2, or 3 bytes inside the limit
	// - 3-byte CJK 認 with 2 bytes inside the limit
	emoji4 := "🎉" // 4 bytes
	cjk3 := "認"   // 3 bytes
	padTo := func(keepPrefixBytes int) string {
		return header + strings.Repeat("b", cfgFreeHand.MaxOutputBytes-len(header)-keepPrefixBytes)
	}

	outputs := map[string]string{
		"t001_c1.txt": exactBody,
		"t001_c2.txt": padTo(1) + emoji4 + "tail",
		"t001_c3.txt": padTo(2) + emoji4 + "tail",
		"t001_c4.txt": padTo(3) + emoji4 + "tail",
		"t001_c5.txt": padTo(2) + cjk3 + "tail",
	}

	lines := []string{
		`{"ts":1775979900.0,"kind":"user","text":"Dump UTF-8 outputs"}`,
		`{"ts":1775979901.0,"kind":"tool_call","tool":"bash","args":"{\"command\":\"dump\"}"}`,
		`{"ts":1775979901.1,"kind":"tool_result","tool":"bash","output":"log/outputs/t001_c1.txt","exit_code":0,"duration_s":0.1}`,
		`{"ts":1775979902.0,"kind":"tool_call","tool":"bash","args":"{\"command\":\"dump\"}"}`,
		`{"ts":1775979902.1,"kind":"tool_result","tool":"bash","output":"log/outputs/t001_c2.txt","exit_code":0,"duration_s":0.1}`,
		`{"ts":1775979903.0,"kind":"tool_call","tool":"bash","args":"{\"command\":\"dump\"}"}`,
		`{"ts":1775979903.1,"kind":"tool_result","tool":"bash","output":"log/outputs/t001_c3.txt","exit_code":0,"duration_s":0.1}`,
		`{"ts":1775979904.0,"kind":"tool_call","tool":"bash","args":"{\"command\":\"dump\"}"}`,
		`{"ts":1775979904.1,"kind":"tool_result","tool":"bash","output":"log/outputs/t001_c4.txt","exit_code":0,"duration_s":0.1}`,
		`{"ts":1775979905.0,"kind":"tool_call","tool":"bash","args":"{\"command\":\"dump\"}"}`,
		`{"ts":1775979905.1,"kind":"tool_result","tool":"bash","output":"log/outputs/t001_c5.txt","exit_code":0,"duration_s":0.1}`,
	}

	_, journalPath := freehandSessionFixture(
		t, root, "sess-utf8-trunc",
		`{"id":"sess-utf8-trunc","project":"/repo/app"}`, "", "", outputs, lines,
	)

	sessions, parseErr := NewFreeHand().ParseFile(journalPath)
	if parseErr != nil || len(sessions) != 1 {
		t.Fatalf("ParseFile: %v / %+v", parseErr, sessions)
	}

	var results []entity.ToolResult
	for _, m := range sessions[0].Messages {
		results = append(results, m.ToolResults...)
	}
	if len(results) != 5 {
		t.Fatalf("expected 5 results, got %d", len(results))
	}

	// Result 0: exact MaxOutputBytes must NOT have truncation marker.
	if strings.Contains(results[0].Content, cfgFreeHand.OutputTruncatedMarker) {
		t.Error("exact MaxOutputBytes file should not be marked truncated")
	}

	// Results 1..4: must be valid UTF-8, have no split rune / replacement char,
	// and end with OutputTruncatedMarker before status footer.
	wantSuffix := cfgFreeHand.OutputTruncatedMarker + "\n[exit 0, 0.1s]"
	for i := 1; i < len(results); i++ {
		c := results[i].Content
		if !utf8.ValidString(c) {
			t.Errorf("result[%d] contains invalid UTF-8 after truncation", i)
		}
		if strings.ContainsRune(c, utf8.RuneError) {
			t.Errorf("result[%d] contains RuneError after truncation", i)
		}
		if !strings.HasSuffix(c, wantSuffix) {
			t.Errorf("result[%d] tail = %q, want suffix %q", i, c[max(0, len(c)-64):], wantSuffix)
		}
		if strings.Contains(c, emoji4) || strings.Contains(c, cjk3) {
			t.Errorf("result[%d] retained partial boundary rune", i)
		}
	}
}

// TestFreeHandWriterFixtures parses the writer-derived 0.1.3 sessions
// under testdata/freehand (see freehandFixture). Output checks use
// substrings so a CRLF checkout of the fixtures passes too.
func TestFreeHandWriterFixtures(t *testing.T) {
	isolateFreeHandEnv(t, t.TempDir())
	p := NewFreeHand()

	parse := func(t *testing.T, id string) *entity.Session {
		t.Helper()
		path := freehandFixture(
			id, cfgFreeHand.DirLog, cfgFreeHand.FileJournalJSONL,
		)
		if !p.Matches(path) {
			t.Fatalf("Matches(%s) = false", path)
		}
		sessions, parseErr := p.ParseFile(path)
		if parseErr != nil || len(sessions) != 1 {
			t.Fatalf("ParseFile(%s) = %+v, %v", path, sessions, parseErr)
		}
		return sessions[0]
	}
	// shape names each message: its role, "call:<tool>" or "result".
	shape := func(s *entity.Session) []string {
		out := make([]string, 0, len(s.Messages))
		for _, m := range s.Messages {
			switch {
			case len(m.ToolUses) > 0:
				out = append(out, "call:"+m.ToolUses[0].Name)
			case len(m.ToolResults) > 0:
				out = append(out, "result")
			default:
				out = append(out, m.Role)
			}
		}
		return out
	}
	checkShape := func(t *testing.T, s *entity.Session, want []string) {
		t.Helper()
		got := shape(s)
		if strings.Join(got, ",") != strings.Join(want, ",") {
			t.Fatalf("messages =\n%v\nwant\n%v", got, want)
		}
	}
	checkResult := func(
		t *testing.T, m entity.Message, id string, isErr bool,
		contains []string, suffix string,
	) {
		t.Helper()
		r := m.ToolResults[0]
		if r.ToolUseID != id || r.IsError != isErr {
			t.Errorf("result %s = %+v, want id %s, IsError %v",
				id, r, id, isErr)
		}
		for _, sub := range contains {
			if !strings.Contains(r.Content, sub) {
				t.Errorf("result %s lacks %q: %q", id, sub, r.Content)
			}
		}
		if !strings.HasSuffix(r.Content, suffix) {
			t.Errorf("result %s = %q, want suffix %q", id, r.Content, suffix)
		}
		if strings.Contains(r.Content, cfgFreeHand.OutputCmdPrefix) {
			t.Errorf("result %s keeps the command header: %q",
				id, r.Content)
		}
	}

	t.Run("interactive", func(t *testing.T) {
		s := parse(t, freehandFixtureInteractive)

		if s.ID != freehandFixtureInteractive ||
			s.Slug != "list-project-files" ||
			s.CWD != "/home/user/projects/probe" || s.Project != "probe" ||
			s.Model != "claude-opus-5-5" ||
			s.TotalTokensIn != 61949 || s.TotalTokensOut != 1949 {
			t.Errorf("metadata = %+v", s)
		}
		if _, offset := s.StartTime.Zone(); offset != 3*60*60 ||
			!s.StartTime.Equal(time.Unix(1796541300, 0)) {
			t.Errorf("StartTime = %v, want 2026-12-06T10:15:00+03:00",
				s.StartTime)
		}
		if s.TurnCount != 14 || !s.HasErrors {
			t.Errorf("TurnCount = %d, HasErrors = %v, want 14, true",
				s.TurnCount, s.HasErrors)
		}
		if s.FirstUserMsg != "List the files in this project." {
			t.Errorf("FirstUserMsg = %q (context block not stripped?)",
				s.FirstUserMsg)
		}
		// The date prefix is shared by same-day sessions; the hex
		// suffix is not.
		if got := ShortID(s); got != "a1b2c3" {
			t.Errorf("ShortID = %q, want a1b2c3", got)
		}

		// The shared command, the rewound turn and the changes,
		// api_switch, compaction and progress_reminder records add no
		// messages.
		checkShape(t, s, []string{
			"user", "call:bash", "result", "assistant",
			"assistant", "user", "call:transcript_edit", "result",
			"call:bash", "result", "call:bash", "result", "assistant",
			"user", "call:bash", "result", "user", "call:bash", "result",
			"user", "assistant",
			"user", "call:bash", "result", "call:bash", "result",
			"assistant",
		})
		var ids []string
		for _, u := range s.AllToolUses() {
			ids = append(ids, u.ID)
		}
		if got := strings.Join(ids, ","); got != "fh-call-1,fh-call-2,"+
			"fh-call-3,fh-call-4,fh-call-5,fh-call-6,fh-call-7,fh-call-8" {
			t.Errorf("tool use IDs = %s", got)
		}
		for _, m := range s.Messages {
			for _, gone := range []string{
				"I ran this command myself", "build directory",
			} {
				if strings.Contains(m.Text, gone) {
					t.Errorf("message %q should not be imported", m.Text)
				}
			}
		}

		msgs := s.Messages
		if msgs[1].Thinking == "" ||
			msgs[1].ToolUses[0].Input != `{"command": "ls"}` {
			t.Errorf("ls call = %+v", msgs[1])
		}
		checkResult(t, msgs[2], "fh-call-1", false,
			[]string{"README.md", "main.go"}, "[exit 0, 0.0s]")
		if !strings.Contains(msgs[4].Text, "6 -> 5 items, 4362 -> 3911") ||
			!strings.HasSuffix(msgs[4].Text, cfgFreeHand.ActorUser) {
			t.Errorf("context edit note = %q", msgs[4].Text)
		}
		if !msgs[6].IsApiError {
			t.Errorf("transcript_revert call = %+v", msgs[6])
		}
		checkResult(t, msgs[7], "fh-call-2", true,
			[]string{"No tool call found"}, "}")
		checkResult(t, msgs[9], "fh-call-3", true,
			[]string{"--- FAIL: TestGreeting"}, "[exit 1, 3.5s]")
		checkResult(t, msgs[11], "fh-call-4", true,
			[]string{"BlockingIOError"}, "unavailable)")
		if !msgs[12].IsApiError || !strings.Contains(msgs[12].Text, "503") {
			t.Errorf("turn_end = %+v", msgs[12])
		}
		checkResult(t, msgs[15], "fh-call-5", false, nil, "[exit 0, 0.6s]")
		if msgs[16].Text != "Only run the main package tests." {
			t.Errorf("queued user = %+v", msgs[16])
		}
		checkResult(t, msgs[18], "fh-call-6", true, nil,
			cfgFreeHand.InterruptedMarker)
		if !msgs[20].IsApiError ||
			msgs[20].Text != cfgFreeHand.RefusalMarker {
			t.Errorf("refusal = %+v", msgs[20])
		}
		checkResult(t, msgs[23], "fh-call-7", false, nil, "[exit 0, 38.6s]")
		if msgs[26].Text !=
			"The race build passed; the result is in notes.md." {
			t.Errorf("last reply = %+v", msgs[26])
		}
	})

	t.Run("headless", func(t *testing.T) {
		s := parse(t, freehandFixtureHeadless)

		if s.ID != freehandFixtureHeadless ||
			s.Slug != freehandFixtureHeadless ||
			s.Project != "probe" || s.Model != "gpt-6.1-sol" ||
			s.TotalTokensIn != 8085 || s.TotalTokensOut != 59 {
			t.Errorf("metadata = %+v", s)
		}
		if !s.StartTime.Equal(time.Unix(1796541600, 0)) {
			t.Errorf("StartTime = %v", s.StartTime)
		}
		if got := ShortID(s); got != "d4e5f6" {
			t.Errorf("ShortID = %q, want d4e5f6", got)
		}
		if s.TurnCount != 2 || s.HasErrors {
			t.Errorf("TurnCount = %d, HasErrors = %v, want 2, false",
				s.TurnCount, s.HasErrors)
		}
		// The prompt comes from task.md; finish adds no message.
		checkShape(t, s, []string{"user", "call:bash", "result", "assistant"})
		if s.Messages[0].Text != "Count the Go files in this repository." {
			t.Errorf("task prompt = %q", s.Messages[0].Text)
		}
		checkResult(t, s.Messages[2], "fh-call-1", false,
			[]string{"3"}, "[exit 0, 0.0s]")
		if s.Messages[3].Text != "There are 3 Go files in this repository." {
			t.Errorf("reply = %+v", s.Messages[3])
		}
	})
}

// TestFreeHandParser_ParseFile_UnknownKindWarnsOnce checks that a kind
// FreeHand 0.1.3 does not write is skipped with one warning per
// process, naming the kind and the tested version, while the rest of
// each session imports. Not parallel: the warning sink is global.
func TestFreeHandParser_ParseFile_UnknownKindWarnsOnce(t *testing.T) {
	root := t.TempDir()
	isolateFreeHandEnv(t, root)
	const kind = "future_kind"
	freehandWarnedKinds.Delete(kind)
	t.Cleanup(func() { freehandWarnedKinds.Delete(kind) })
	var sink bytes.Buffer
	t.Cleanup(logWarn.SetSink(&sink))

	p := NewFreeHand()
	for _, id := range []string{"sess-unknown-1", "sess-unknown-2"} {
		_, path := freehandSessionFixture(
			t, root, id, "", "", "", nil, []string{
				`{"ts":1796541300.5,"turn":1,"kind":"user","text":"hello"}`,
				`{"ts":1796541301.5,"turn":1,"kind":"` + kind + `"}`,
				`{"ts":1796541302.5,"turn":1,"kind":"assistant","text":"hi"}`,
			},
		)
		sessions, parseErr := p.ParseFile(path)
		if parseErr != nil || len(sessions) != 1 ||
			len(sessions[0].Messages) != 2 {
			t.Fatalf("ParseFile(%s) = %+v, %v", id, sessions, parseErr)
		}
	}

	got := sink.String()
	if n := strings.Count(got, `"`+kind+`"`); n != 1 {
		t.Errorf("%s named %d times, want once:\n%s", kind, n, got)
	}
	if !strings.Contains(got, "FreeHand "+cfgFreeHand.TestedVersion) {
		t.Errorf("warning does not name the tested version:\n%s", got)
	}
}

// TestFreeHandParser_ParseFile_TestedKindsNoWarning pins the 23 kinds
// FreeHand 0.1.3 writes: each is handled or recognized, so a journal
// holding all of them parses without a warning naming it. The list is
// literal on purpose; it mirrors upstream, not the parser's constants.
// Not parallel: the warning sink is global, and it may also hold the
// once-per-process rc warning, which names no journal.
func TestFreeHandParser_ParseFile_TestedKindsNoWarning(t *testing.T) {
	root := t.TempDir()
	isolateFreeHandEnv(t, root)
	var sink bytes.Buffer
	t.Cleanup(logWarn.SetSink(&sink))

	kinds := []string{
		"user", "assistant", "reasoning", "tool_call", "tool_result",
		"tool_error", "rewind", "model_call", "transcript_edit",
		"transcript_revert", "interrupt", "refusal", "turn_end",
		"changes", "api_switch", "tool_result_repair", "finish",
		"progress_reminder", "image_strip", "reasoning_strip",
		"input_transformations", "compaction", "compaction_failed",
	}
	lines := make([]string, 0, len(kinds))
	for _, kind := range kinds {
		freehandWarnedKinds.Delete(kind)
		// users=99 keeps the rewind from cutting anything.
		lines = append(lines, `{"ts":1796541300.5,"turn":1,"kind":"`+
			kind+`","text":"hello","users":99}`)
	}
	_, path := freehandSessionFixture(
		t, root, "sess-tested-kinds", "", "", "", nil, lines,
	)
	sessions, parseErr := NewFreeHand().ParseFile(path)
	if parseErr != nil || len(sessions) != 1 {
		t.Fatalf("ParseFile = %+v, %v", sessions, parseErr)
	}
	if got := sink.String(); strings.Contains(got, path) {
		t.Errorf("tested kinds warned:\n%s", got)
	}
}
