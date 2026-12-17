//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package session

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ActiveMemory/ctx/internal/config/agy"
	"github.com/ActiveMemory/ctx/internal/config/hook"
	"github.com/ActiveMemory/ctx/internal/config/regex"
	cfgSession "github.com/ActiveMemory/ctx/internal/config/session"
)

// stdinWith returns a file holding content, standing in for stdin.
func stdinWith(t *testing.T, content string) *os.File {
	t.Helper()
	path := filepath.Join(t.TempDir(), "stdin")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write stdin: %v", err)
	}
	f, err := os.Open(path) //nolint:gosec // G304: test temp file
	if err != nil {
		t.Fatalf("open stdin: %v", err)
	}
	t.Cleanup(func() { _ = f.Close() })
	return f
}

// setSessionEnv clears every session-ID variable ResolveID reads,
// so the agent running the tests cannot leak its own session ID
// into them, and then sets name to value (name "" sets nothing).
func setSessionEnv(t *testing.T, name, value string) {
	t.Helper()
	for _, v := range hook.SessionIDEnvVars {
		t.Setenv(v, "")
	}
	if name != "" {
		t.Setenv(name, value)
	}
}

// TestResolveID_Order pins where an interactive session id comes
// from. The environment step keeps `ctx hook pause`, run from the
// agent's shell (the /ctx-pause skill), on the id the tool sends in
// its hook input: each variable is the one that tool sets in the
// shell commands it runs.
func TestResolveID_Order(t *testing.T) {
	const envID = "ses_dd0794edaffedYFgsfK5SUu1nO"
	cases := []struct {
		name  string
		stdin string
		env   string
		want  string
	}{
		{"envelope wins", `{"session_id":"abc"}`,
			hook.EnvClaudeSessionID, "abc"},
		{"camelCase envelope wins", `{"sessionId":"abc"}`,
			hook.EnvClaudeSessionID, "abc"},
		{"Claude Code", "", hook.EnvClaudeSessionID, envID},
		{"Codex", "", hook.EnvCodexThreadID, envID},
		{"OpenCode 2", "", hook.EnvOpenCodeSessionID, envID},
		{"Pi", "", hook.EnvPiSessionID, envID},
		{"Antigravity", "", agy.EnvConversationID, envID},
		{"unknown when neither", "", "", cfgSession.IDUnknown},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			setSessionEnv(t, tc.env, envID)
			if got := ResolveID(stdinWith(t, tc.stdin)); got != tc.want {
				t.Fatalf("ResolveID() = %q, want %q", got, tc.want)
			}
		})
	}
}

// TestResolveID_OpenCodeFirst pins OPENCODE_SESSION_ID ahead of an
// inherited CLAUDE_CODE_SESSION_ID: OpenCode 2 started from a Claude
// Code shell keeps pausing its own session, as it did when
// OPENCODE_SESSION_ID was the only variable read.
func TestResolveID_OpenCodeFirst(t *testing.T) {
	setSessionEnv(t, hook.EnvClaudeSessionID, "outer-claude")
	t.Setenv(hook.EnvOpenCodeSessionID, "ses_inner")
	if got := ResolveID(stdinWith(t, "")); got != "ses_inner" {
		t.Fatalf("ResolveID() = %q, want %q", got, "ses_inner")
	}
}

// TestResolveID_OpenCodeBeforeAntigravity pins OPENCODE_SESSION_ID
// ahead of ANTIGRAVITY_CONVERSATION_ID, preserving main's order.
func TestResolveID_OpenCodeBeforeAntigravity(t *testing.T) {
	setSessionEnv(t, agy.EnvConversationID, "3f2b8c1e-9d4a-4c7b-8e21-0a1b2c3d4e5f")
	t.Setenv(hook.EnvOpenCodeSessionID, "ses_inner")
	if got := ResolveID(stdinWith(t, "")); got != "ses_inner" {
		t.Fatalf("ResolveID() = %q, want %q", got, "ses_inner")
	}
}

// TestResolveID_AntigravityBeforeClaude pins ANTIGRAVITY_CONVERSATION_ID
// ahead of CLAUDE_CODE_SESSION_ID, preserving main's order so an
// Antigravity session started from a Claude Code shell pauses itself.
func TestResolveID_AntigravityBeforeClaude(t *testing.T) {
	const agyID = "3f2b8c1e-9d4a-4c7b-8e21-0a1b2c3d4e5f"
	setSessionEnv(t, hook.EnvClaudeSessionID, "outer-claude")
	t.Setenv(agy.EnvConversationID, agyID)
	if got := ResolveID(stdinWith(t, "")); got != agyID {
		t.Fatalf("ResolveID() = %q, want %q", got, agyID)
	}
}

// TestResolveID_SanitizesEnvVars ensures environment session IDs pass
// through sanitize.SessionID so printed IDs match marker filenames, and
// a value that sanitizes to empty is skipped (falling back to unknown).
func TestResolveID_SanitizesEnvVars(t *testing.T) {
	setSessionEnv(t, hook.EnvClaudeSessionID, "y/../../../escape2")
	if got := ResolveID(stdinWith(t, "")); got != "yescape2" {
		t.Fatalf("ResolveID() = %q, want %q", got, "yescape2")
	}

	setSessionEnv(t, hook.EnvCodexThreadID, "../..")
	if got := ResolveID(stdinWith(t, "")); got != cfgSession.IDUnknown {
		t.Fatalf("ResolveID() = %q, want %q", got, cfgSession.IDUnknown)
	}
}

// TestReadInput_CopilotCLIPayloads feeds ReadInput the hook input
// shapes GitHub Copilot CLI documents (docs.github.com/en/copilot/
// reference/hooks-configuration). The camelCase events that `ctx setup
// copilot-cli` writes send sessionId; the PascalCase (VS Code
// compatible) events send session_id. Both must name the session,
// or every Copilot CLI session shares the "unknown" hook state.
func TestReadInput_CopilotCLIPayloads(t *testing.T) {
	const id = "3f2b8c1e-9d4a-4c7b-8e21-0a1b2c3d4e5f"
	cases := []struct {
		name  string
		stdin string
		want  string
	}{
		{"camelCase sessionStart", `{"sessionId":"` + id +
			`","timestamp":1704614400000,"cwd":"/repo",` +
			`"source":"new","initialPrompt":"Fix the build"}`, id},
		{"camelCase preToolUse", `{"sessionId":"` + id +
			`","timestamp":1704614600000,"cwd":"/repo",` +
			`"toolName":"bash","toolArgs":"{\"command\":\"ls\"}"}`, id},
		{"camelCase sessionEnd", `{"sessionId":"` + id +
			`","timestamp":1704618000000,"cwd":"/repo",` +
			`"reason":"complete"}`, id},
		{"PascalCase preToolUse", `{"hook_event_name":"PreToolUse",` +
			`"session_id":"` + id + `",` +
			`"timestamp":"2024-01-07T08:03:20Z",` +
			`"cwd":"/repo","tool_name":"bash",` +
			`"tool_input":{"command":"ls"}}`, id},
		{"session_id wins over sessionId",
			`{"session_id":"abc","sessionId":"xyz"}`, "abc"},
		{"neither", `{"timestamp":1704614400000,"cwd":"/repo"}`, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ReadInput(stdinWith(t, tc.stdin), "").SessionID
			if got != tc.want {
				t.Fatalf("ReadInput().SessionID = %q, want %q", got, tc.want)
			}
		})
	}
}

// TestSessionFileID pins which state files count as session-scoped,
// and so are pruned: files for OpenCode 2 sessions carry "ses_" ids,
// not UUIDs, and would otherwise pile up forever.
func TestSessionFileID(t *testing.T) {
	cases := map[string]bool{
		"persistence-nudge-3f2b8c1e-9d4a-4c7b-8e21-0a1b2c3d4e5f": true,
		"task-nudge-ses_dd0794edaffedYFgsfK5SUu1nO":              true,
		"ctx-paused-unknown":                                     false,
		"version-check":                                          false,
		"uses_short":                                             false,
	}
	for name, want := range cases {
		if got := regex.SessionFileID.MatchString(name); got != want {
			t.Errorf("SessionFileID(%q) = %v, want %v", name, got, want)
		}
	}
}
