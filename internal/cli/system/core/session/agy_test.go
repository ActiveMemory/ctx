//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package session

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	agyHook "github.com/ActiveMemory/ctx/internal/agy"
	"github.com/ActiveMemory/ctx/internal/config/agy"
	"github.com/ActiveMemory/ctx/internal/config/claude"
	cfgCtx "github.com/ActiveMemory/ctx/internal/config/ctx"
	"github.com/ActiveMemory/ctx/internal/config/dir"
	"github.com/ActiveMemory/ctx/internal/config/file"
	"github.com/ActiveMemory/ctx/internal/config/hook"
	logWarn "github.com/ActiveMemory/ctx/internal/log/warn"
	"github.com/ActiveMemory/ctx/internal/rc"
	"github.com/ActiveMemory/ctx/internal/testutil/testctx"
)

func writeInitializedProject(t *testing.T, tempDir string) string {
	t.Helper()
	ctxDir := filepath.Join(tempDir, dir.Context)
	if mkErr := os.MkdirAll(ctxDir, 0o750); mkErr != nil {
		t.Fatalf("MkdirAll(%s): %v", ctxDir, mkErr)
	}
	for _, f := range cfgCtx.FilesRequired {
		p := filepath.Join(ctxDir, f)
		if wErr := os.WriteFile(p, []byte("# "+f+"\n"), 0o600); wErr != nil {
			t.Fatalf("WriteFile(%s): %v", p, wErr)
		}
	}
	return ctxDir
}

func TestAgyModeState(t *testing.T) {
	// Ensure clean initial state
	SetAgyMode(false, "", "", "")
	if Agy() {
		t.Fatal("expected Agy() to be false initially")
	}

	SetAgyMode(true, "sess-123", "/path/to/transcript.jsonl", "gemini-pro")
	if !Agy() {
		t.Error("expected Agy() to be true")
	}
	if got := AgyTranscriptPath(); got != "/path/to/transcript.jsonl" {
		t.Errorf("AgyTranscriptPath() = %q, want %q", got, "/path/to/transcript.jsonl")
	}
	if got := AgyModelName(); got != "gemini-pro" {
		t.Errorf("AgyModelName() = %q, want %q", got, "gemini-pro")
	}

	// Reset
	SetAgyMode(false, "", "", "")
	if Agy() {
		t.Error("expected Agy() to be false after reset")
	}
}

func TestQueueAndDrainPendingAgy(t *testing.T) {
	tmpDir := t.TempDir()
	origWd, _ := os.Getwd()
	defer func() {
		_ = os.Chdir(origWd)
		rc.Reset()
	}()
	_ = os.Chdir(tmpDir)
	writeInitializedProject(t, tmpDir)
	rc.Reset()

	sessionID := "test-session-42"
	SetAgyMode(true, sessionID, "", "")
	defer SetAgyMode(false, "", "", "")

	// Initially empty
	drained := DrainPendingAgy()
	if len(drained) != 0 {
		t.Errorf("expected empty drain, got: %v", drained)
	}

	// Queue two nudges (plus a duplicate of the first)
	QueuePendingAgy("first nudge")
	QueuePendingAgy("first nudge")
	QueuePendingAgy("second nudge\nmultiline")

	// Drain
	drained = DrainPendingAgy()
	if len(drained) != 2 {
		t.Fatalf("DrainPendingAgy len = %d, want 2 (%+v)", len(drained), drained)
	}
	if drained[0] != "first nudge" {
		t.Errorf("drained[0] = %q, want %q", drained[0], "first nudge")
	}
	if drained[1] != "second nudge\nmultiline" {
		t.Errorf("drained[1] = %q, want %q", drained[1], "second nudge\nmultiline")
	}

	// Next drain should be empty
	drainedAgain := DrainPendingAgy()
	if len(drainedAgain) != 0 {
		t.Errorf("expected empty second drain, got: %v", drainedAgain)
	}

	// A claim left behind by a failed remove is never delivered.
	stateDir := filepath.Join(tmpDir, dir.Context, dir.State)
	queue := filepath.Join(
		stateDir, agy.PrefixPendingQueue+sessionID+file.ExtTxt,
	)
	stale := []byte("stale" + agy.PendingDelimiter)
	if wErr := os.WriteFile(queue+agy.SuffixClaim, stale, 0o600); wErr != nil {
		t.Fatal(wErr)
	}
	QueuePendingAgy("fresh")
	if got := DrainPendingAgy(); len(got) != 1 || got[0] != "fresh" {
		t.Errorf("drain with stale claim = %v, want [fresh]", got)
	}
	entries, readErr := os.ReadDir(stateDir)
	if readErr != nil {
		t.Fatal(readErr)
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), agy.PrefixPendingQueue) {
			t.Errorf("queue file left after drain: %s", e.Name())
		}
	}
}

// TestQueuePendingAgyWarnsOnWriteFailure checks that a nudge the
// queue cannot store is reported instead of dropped in silence.
func TestQueuePendingAgyWarnsOnWriteFailure(t *testing.T) {
	tmpDir := t.TempDir()
	writeInitializedProject(t, tmpDir)
	t.Chdir(tmpDir)
	rc.Reset()
	t.Cleanup(rc.Reset)
	const sessionID = "sess-queue-fail"
	SetAgyMode(true, sessionID, "", "")
	t.Cleanup(func() { SetAgyMode(false, "", "", "") })

	// A directory where the queue file belongs makes the append fail.
	queue := filepath.Join(tmpDir, dir.Context, dir.State,
		agy.PrefixPendingQueue+sessionID+file.ExtTxt)
	if mkErr := os.MkdirAll(queue, 0o750); mkErr != nil {
		t.Fatal(mkErr)
	}
	var buf bytes.Buffer
	t.Cleanup(logWarn.SetSink(&buf))

	QueuePendingAgy("lost nudge")

	if !strings.Contains(buf.String(), queue) {
		t.Errorf("warning %q does not name %s", buf.String(), queue)
	}
}

// TestDrainPendingAgyWarnsOnReadFailure checks that a claimed queue
// the drain cannot read is reported instead of dropped in silence.
func TestDrainPendingAgyWarnsOnReadFailure(t *testing.T) {
	tmpDir := t.TempDir()
	writeInitializedProject(t, tmpDir)
	t.Chdir(tmpDir)
	rc.Reset()
	t.Cleanup(rc.Reset)
	const sessionID = "sess-drain-fail"
	SetAgyMode(true, sessionID, "", "")
	t.Cleanup(func() { SetAgyMode(false, "", "", "") })

	// A directory at the queue path is claimed by the rename, but
	// reading it fails.
	queue := filepath.Join(tmpDir, dir.Context, dir.State,
		agy.PrefixPendingQueue+sessionID+file.ExtTxt)
	if mkErr := os.MkdirAll(queue, 0o750); mkErr != nil {
		t.Fatal(mkErr)
	}
	var buf bytes.Buffer
	t.Cleanup(logWarn.SetSink(&buf))

	if got := DrainPendingAgy(); len(got) != 0 {
		t.Errorf("DrainPendingAgy() = %v, want none", got)
	}
	claim := queue + agy.SuffixClaim
	if !strings.Contains(buf.String(), claim) {
		t.Errorf("warning %q does not name %s", buf.String(), claim)
	}
}

// TestReadInputAgySanitizesSessionID feeds conversation IDs that
// hold path syntax and checks that the queue stays in the state
// directory and leaves files outside it alone.
func TestReadInputAgySanitizesSessionID(t *testing.T) {
	tmpDir := t.TempDir()
	writeInitializedProject(t, tmpDir)
	t.Chdir(tmpDir)
	rc.Reset()
	t.Cleanup(func() {
		SetAgyMode(false, "", "", "")
		rc.Reset()
	})
	outside := filepath.Join(tmpDir, "escape.txt")
	if wErr := os.WriteFile(outside, []byte("keep"), 0o600); wErr != nil {
		t.Fatal(wErr)
	}

	// JSON-escaped: the second ID decodes to backslash separators.
	for _, id := range []string{`/../../../escape`, `\\..\\..\\..\\escape`} {
		payload := `{"conversationId":"` + id + `"}`
		input := ReadInput(strings.NewReader(payload), hook.ToolAgy)
		if strings.ContainsAny(input.SessionID, `/\`) ||
			strings.Contains(input.SessionID, "..") {
			t.Errorf("SessionID = %q, want no path syntax", input.SessionID)
		}
		QueuePendingAgy("nudge")
		if got := DrainPendingAgy(); len(got) != 1 || got[0] != "nudge" {
			t.Errorf("DrainPendingAgy() = %v, want [nudge]", got)
		}
		data, readErr := os.ReadFile(outside) //nolint:gosec // test file
		if readErr != nil || string(data) != "keep" {
			t.Errorf("file outside state changed: %q, %v", data, readErr)
		}
	}
}

// TestReadInputSessionIDEveryHost checks the sanitization on the
// IDs of every host: real IDs pass unchanged, path syntax does not.
func TestReadInputSessionIDEveryHost(t *testing.T) {
	t.Cleanup(func() { SetAgyMode(false, "", "", "") })
	tests := []struct {
		name    string
		payload string
		caller  string
		want    string
	}{
		{"claude uuid",
			`{"session_id":"3f2b8c1e-9d4a-4c7b-8e21-0a1b2c3d4e5f"}`, "",
			"3f2b8c1e-9d4a-4c7b-8e21-0a1b2c3d4e5f"},
		{"opencode id",
			`{"session_id":"ses_dd0794edaffedYFgsfK5SUu1nO"}`, "",
			"ses_dd0794edaffedYFgsfK5SUu1nO"},
		{"antigravity uuid",
			`{"conversationId":"0a1b2c3d-4e5f-4a6b-8c7d-9e0f1a2b3c4d"}`,
			hook.ToolAgy, "0a1b2c3d-4e5f-4a6b-8c7d-9e0f1a2b3c4d"},
		{"claude traversal", `{"session_id":"../../x"}`, "", "x"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := ReadInput(strings.NewReader(tt.payload), tt.caller)
			if input.SessionID != tt.want {
				t.Errorf("SessionID = %q, want %q", input.SessionID, tt.want)
			}
		})
	}
}

func TestReadInputAgyNormalization(t *testing.T) {
	tmpDir := t.TempDir()
	origWd, _ := os.Getwd()
	defer func() {
		_ = os.Chdir(origWd)
		SetAgyMode(false, "", "", "")
	}()

	agyJSON := `{
		"conversationId": "conv-999",
		"workspacePaths": ["` + filepath.ToSlash(tmpDir) + `"],
		"transcriptPath": "/brain/conv-999/transcript.jsonl",
		"modelName": "gemini-2.0-flash",
		"hookEventName": "PreToolUse",
		"lastUserInput": "ctx task list",
		"toolCall": {
			"name": "run_command",
			"args": {
				"CommandLine": "git commit -m 'test'"
			}
		}
	}`

	input := ReadInput(strings.NewReader(agyJSON), hook.ToolAgy)

	if input.SessionID != "conv-999" {
		t.Errorf("SessionID = %q, want %q", input.SessionID, "conv-999")
	}
	if input.Prompt != "ctx task list" {
		t.Errorf("Prompt = %q, want %q", input.Prompt, "ctx task list")
	}
	if input.ToolName != "run_command" {
		t.Errorf("ToolName = %q, want %q", input.ToolName, "run_command")
	}
	if input.ToolInput.Command != "git commit -m 'test'" {
		t.Errorf("Command = %q, want %q", input.ToolInput.Command, "git commit -m 'test'")
	}
	if wd, _ := os.Getwd(); wd != origWd {
		t.Errorf("ReadInput changed the directory to %q", wd)
	}
	if !Agy() {
		t.Error("expected session.Agy() to be true")
	}
	if got := agyHook.Event(); got != agy.EventPreToolUse {
		t.Errorf("agy.Event() = %q, want %q", got, agy.EventPreToolUse)
	}
	if input.SessionID != "conv-999" {
		t.Errorf("input.SessionID = %q, want %q", input.SessionID, "conv-999")
	}

	// Now parse non-Agy input -> should reset Agy mode
	claudeJSON := `{"session_id": "claude-1", "tool_input": {"command": "ls"}}`
	ReadInput(strings.NewReader(claudeJSON), "")
	if Agy() {
		t.Error("expected session.Agy() to be reset to false")
	}
	if got := agyHook.Event(); got != "" {
		t.Errorf("agy.Event() = %q after a Claude payload, want empty", got)
	}
}

// TestReadInputNoCallerStaysClaude pins agy mode to the --caller
// flag: an Antigravity-shaped payload without it is parsed as a
// Claude payload, and ReadInput never changes the directory.
func TestReadInputNoCallerStaysClaude(t *testing.T) {
	ws := t.TempDir()
	origWd, _ := os.Getwd()
	t.Cleanup(func() { SetAgyMode(false, "", "", "") })
	payload := `{"session_id":"claude-2","conversationId":"conv-1",` +
		`"cwd":` + jsonString(t, ws) + `,` +
		`"workspacePaths":[` + jsonString(t, ws) + `]}`

	input := ReadInput(strings.NewReader(payload), "")

	if Agy() {
		t.Error("Agy() = true without --caller agy")
	}
	if input.SessionID != "claude-2" {
		t.Errorf("SessionID = %q, want %q", input.SessionID, "claude-2")
	}
	if wd, _ := os.Getwd(); wd != origWd {
		t.Errorf("ReadInput changed the directory to %q", wd)
	}
}

// TestAgyCaller lists the --caller values that select agy mode.
func TestAgyCaller(t *testing.T) {
	for caller, want := range map[string]bool{
		hook.ToolAgy:         true,
		hook.ToolAntigravity: true,
		"":                   false,
		"claude":             false,
		"AGY":                false,
	} {
		if got := AgyCaller(caller); got != want {
			t.Errorf("AgyCaller(%q) = %v, want %v", caller, got, want)
		}
	}
}

// jsonString returns s as a JSON string literal, the wire form of
// a path on every OS (backslashes escaped on Windows).
func jsonString(t *testing.T, s string) string {
	t.Helper()
	data, marshalErr := json.Marshal(s)
	if marshalErr != nil {
		t.Fatal(marshalErr)
	}
	return string(data)
}

func TestAgyConstants(t *testing.T) {
	if agy.ToolRunCommand != "run_command" {
		t.Errorf("unexpected ToolRunCommand: %s", agy.ToolRunCommand)
	}
	if agy.ToolEditFile != "edit_file" {
		t.Errorf("unexpected ToolEditFile: %s", agy.ToolEditFile)
	}
	if agy.ToolWriteFile != "write_file" {
		t.Errorf("unexpected ToolWriteFile: %s", agy.ToolWriteFile)
	}
	if agy.ToolReadFile != "read_file" {
		t.Errorf("unexpected ToolReadFile: %s", agy.ToolReadFile)
	}
	if agy.EnvConfigDir != "AGY_CONFIG_DIR" {
		t.Errorf("unexpected EnvConfigDir: %s", agy.EnvConfigDir)
	}
	if agy.EventSessionStart != "SessionStart" {
		t.Errorf("unexpected EventSessionStart: %s", agy.EventSessionStart)
	}
	if agy.EventPreInvocation != "PreInvocation" {
		t.Errorf("unexpected EventPreInvocation: %s", agy.EventPreInvocation)
	}
	if agy.EventPostInvocation != "PostInvocation" {
		t.Errorf("unexpected EventPostInvocation: %s", agy.EventPostInvocation)
	}
	if agy.EventStop != "Stop" {
		t.Errorf("unexpected EventStop: %s", agy.EventStop)
	}
}

func TestParseLastUsageAndModel_Agy(t *testing.T) {
	tempDir := t.TempDir()
	transcriptPath := filepath.Join(tempDir, agy.FileTranscriptJSONL)

	line := `{"step_index":1,"source":"MODEL","type":"PLANNER_RESPONSE",` +
		`"status":"DONE","created_at":"2026-11-06T23:30:04Z",` +
		`"input_tokens":7306,"cache_read_tokens":120,"output_tokens":225}` + "\n"
	if err := os.WriteFile(transcriptPath, []byte(line), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	SetAgyMode(true, "sess-test", transcriptPath, "gemini-2.5-pro")
	defer SetAgyMode(false, "", "", "")

	info, err := ParseLastUsageAndModel(transcriptPath)
	if err != nil {
		t.Fatalf("ParseLastUsageAndModel: %v", err)
	}

	if info.Tokens != 7426 {
		t.Errorf("Tokens = %d, want 7426 (7306+120)", info.Tokens)
	}
	if info.Model != "gemini-2.5-pro" {
		t.Errorf("Model = %q, want %q", info.Model, "gemini-2.5-pro")
	}
}

// TestParseLastUsageAndModel_AgyStepModel checks that the step's own
// model wins over the hook's modelName, which can be a selection
// such as "auto".
func TestParseLastUsageAndModel_AgyStepModel(t *testing.T) {
	tempDir := t.TempDir()
	transcriptPath := filepath.Join(tempDir, agy.FileTranscriptJSONL)

	line := `{"step_index":2,"source":"MODEL","type":"PLANNER_RESPONSE",` +
		`"model":"gemini-3-flash","input_tokens":900,` +
		`"cache_read_tokens":100,"output_tokens":12}` + "\n"
	if err := os.WriteFile(transcriptPath, []byte(line), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	SetAgyMode(true, "sess-test", transcriptPath, "auto")
	defer SetAgyMode(false, "", "", "")

	info, err := ParseLastUsageAndModel(transcriptPath)
	if err != nil {
		t.Fatalf("ParseLastUsageAndModel: %v", err)
	}
	if info.Tokens != 1000 {
		t.Errorf("Tokens = %d, want 1000 (900+100)", info.Tokens)
	}
	if info.Model != "gemini-3-flash" {
		t.Errorf("Model = %q, want the step's model %q",
			info.Model, "gemini-3-flash")
	}
}

// TestEffectiveContextWindow_AgySkipsClaudeSettings checks that
// Claude Code's settings never size an Antigravity session.
func TestEffectiveContextWindow_AgySkipsClaudeSettings(t *testing.T) {
	home := t.TempDir()
	testctx.Declare(t, home)
	t.Setenv("USERPROFILE", home)

	claudeDir := filepath.Join(home, dir.Claude)
	if err := os.MkdirAll(claudeDir, 0o700); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	settings := filepath.Join(claudeDir, claude.GlobalSettings)
	if err := os.WriteFile(
		settings, []byte(`{"model":"opus[1m]"}`), 0o600,
	); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	if got := EffectiveContextWindow(""); got != claude.ContextWindow1M {
		t.Fatalf("Claude Code: EffectiveContextWindow(\"\") = %d, want %d",
			got, claude.ContextWindow1M)
	}

	SetAgyMode(true, "sess-test", "", "")
	defer SetAgyMode(false, "", "", "")

	tests := []struct {
		model string
		want  int
	}{
		{model: "", want: rc.DefaultContextWindow},
		{model: "auto", want: rc.DefaultContextWindow},
		{model: "gemini-2.5-pro", want: agy.ContextWindowGemini},
		{model: "claude-sonnet-4-5", want: rc.DefaultContextWindow},
	}
	for _, tt := range tests {
		if got := EffectiveContextWindow(tt.model); got != tt.want {
			t.Errorf("agy: EffectiveContextWindow(%q) = %d, want %d",
				tt.model, got, tt.want)
		}
	}
}

// TestAgyTurnStart pins the per-turn gate: PreInvocation and
// PostInvocation fire once per model call, and invocationNum
// restarts each turn.
func TestAgyTurnStart(t *testing.T) {
	tmpDir := t.TempDir()
	origWd, _ := os.Getwd()
	t.Cleanup(func() {
		_ = os.Chdir(origWd)
		rc.Reset()
		SetAgyMode(false, "", "", "")
	})
	_ = os.Chdir(tmpDir)
	writeInitializedProject(t, tmpDir)
	rc.Reset()

	if !AgyTurnStart(hook.Heartbeat, "turn-session", 5) {
		t.Error("outside agy mode: want true")
	}

	SetAgyMode(true, "turn-session", "", "")

	cases := []struct {
		check string
		seq   []int
		want  []bool
	}{
		// 0-based, restarting each turn.
		{hook.Heartbeat, []int{0, 1, 2, 0, 0, 1},
			[]bool{true, false, false, true, true, false}},
		// 1-based; own marker, independent of the check above.
		{hook.CheckContextSize, []int{1, 2, 1, 1, 3},
			[]bool{true, false, true, true, false}},
		// Field absent (always 0): every call runs, as before.
		{hook.CheckReminder, []int{0, 0, 0}, []bool{true, true, true}},
	}
	for _, c := range cases {
		for i, n := range c.seq {
			got := AgyTurnStart(c.check, "turn-session", n)
			if got != c.want[i] {
				t.Errorf("%s call %d (invocationNum %d) = %v, want %v",
					c.check, i, n, got, c.want[i])
			}
		}
	}
}
