//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package dream_test

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	cfgDream "github.com/ActiveMemory/ctx/internal/config/dream"
	cfgSession "github.com/ActiveMemory/ctx/internal/config/session"
	"github.com/ActiveMemory/ctx/internal/dream"
	"github.com/ActiveMemory/ctx/internal/entity"
	"github.com/ActiveMemory/ctx/internal/journal/parser"
)

// writeJSONLLines writes lines as LF-terminated JSONL into dir/name and
// returns the resulting file path.
func writeJSONLLines(
	t *testing.T, dir, name string, lines []string,
) string {
	t.Helper()
	path := filepath.Join(dir, name)
	body := strings.Join(lines, "\n") + "\n"
	if wrErr := writeFixture(path, body); wrErr != nil {
		t.Fatalf("write fixture %s: %v", path, wrErr)
	}
	return path
}

// parseSingleSession invokes parser.ParseFile and asserts that exactly
// one non-nil session with the expected tool identifier is returned.
func parseSingleSession(
	t *testing.T, path, wantTool string,
) *entity.Session {
	t.Helper()
	sessions, parseErr := parser.ParseFile(path)
	if parseErr != nil {
		t.Fatalf("parser.ParseFile(%s): %v", path, parseErr)
	}
	if len(sessions) != 1 || sessions[0] == nil {
		t.Fatalf("parser.ParseFile(%s): got %d sessions (%+v), want 1 non-nil",
			path, len(sessions), sessions)
	}
	if sessions[0].Tool != wantTool {
		t.Fatalf("session.Tool = %q, want %q", sessions[0].Tool, wantTool)
	}
	return sessions[0]
}

// collectToolResults flattens all ToolResults across a session's
// messages in chronological order.
func collectToolResults(sess *entity.Session) []entity.ToolResult {
	var out []entity.ToolResult
	for _, msg := range sess.Messages {
		out = append(out, msg.ToolResults...)
	}
	return out
}

func TestEpisodeCrossHarness(t *testing.T) {
	t.Run("claude_code_friction_pivot_and_malformed_line", func(t *testing.T) {
		isolateEpisodeEnv(t)
		proj := "/home/dev/work/ctx"
		home := "/home/dev"
		dir := t.TempDir()

		path := writeJSONLLines(t, dir, "claude-friction.jsonl", []string{
			`{"uuid":"u1","sessionId":"claude-sess-001","type":"user","timestamp":"2026-12-05T10:00:00Z","cwd":"/home/dev/work/ctx","gitBranch":"feat/dream-v2","version":"2.1.90","message":{"role":"user","content":[{"type":"text","text":"Sync /home/dev/work/ctx/main.go with ghp_1234567890abcdef"}]}}`,
			`{"uuid":"a1","parentUuid":"u1","sessionId":"claude-sess-001","type":"assistant","timestamp":"2026-12-05T10:00:05Z","cwd":"/home/dev/work/ctx","gitBranch":"feat/dream-v2","version":"2.1.90","message":{"role":"assistant","content":[{"type":"tool_use","id":"tu-1","name":"Bash","input":{"command":"git fetch upstream"}}]}}`,
			`{"uuid":"u2","parentUuid":"a1","sessionId":"claude-sess-001","type":"user","timestamp":"2026-12-05T10:00:07Z","cwd":"/home/dev/work/ctx","gitBranch":"feat/dream-v2","version":"2.1.90","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"tu-1","is_error":true,"content":"fatal: unable to access 'https://example.com/repo.git/': schannel: SEC_E_NO_CREDENTIALS"}]}}`,
			`{"uuid":"bad-line","sessionId":"claude-sess-001","type":"assistant","message":{"content":[{"type":"text","text":"truncated`,
			`{"uuid":"a2","parentUuid":"u2","sessionId":"claude-sess-001","type":"assistant","timestamp":"2026-12-05T10:00:15Z","cwd":"/home/dev/work/ctx","gitBranch":"feat/dream-v2","version":"2.1.90","message":{"role":"assistant","content":[{"type":"tool_use","id":"tu-2","name":"Bash","input":{"command":"git -c http.sslBackend=openssl fetch upstream"}}]}}`,
			`{"uuid":"u3","parentUuid":"a2","sessionId":"claude-sess-001","type":"user","timestamp":"2026-12-05T10:00:18Z","cwd":"/home/dev/work/ctx","gitBranch":"feat/dream-v2","version":"2.1.90","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"tu-2","is_error":false,"content":"From https://example.com/repo\n * branch main -> FETCH_HEAD"}]}}`,
			`{"uuid":"a3","parentUuid":"u3","sessionId":"claude-sess-001","type":"assistant","timestamp":"2026-12-05T10:00:25Z","cwd":"/home/dev/work/ctx","gitBranch":"feat/dream-v2","version":"2.1.90","message":{"role":"assistant","content":[{"type":"tool_use","id":"tu-3","name":"Bash","input":{"command":"go test ./internal/dream"}}]}}`,
			`{"uuid":"u4","parentUuid":"a3","sessionId":"claude-sess-001","type":"user","timestamp":"2026-12-05T10:00:30Z","cwd":"/home/dev/work/ctx","gitBranch":"feat/dream-v2","version":"2.1.90","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"tu-3","is_error":false,"content":"ok  \tgithub.com/ActiveMemory/ctx/internal/dream\t0.42s"}]}}`,
		})

		sess := parseSingleSession(t, path, cfgSession.ToolClaudeCode)
		if !sess.HasErrors {
			t.Errorf("session.HasErrors = false, want true")
		}
		results := collectToolResults(sess)
		if len(results) != 3 {
			t.Fatalf("len(ToolResults) = %d, want 3", len(results))
		}
		if !results[0].IsError || results[1].IsError || results[2].IsError {
			t.Errorf("ToolResults IsError = [%v %v %v], want [true false false]",
				results[0].IsError, results[1].IsError, results[2].IsError)
		}

		digest, hasSignal := dream.BuildEpisodeDigest(sess, dream.EpisodeOpts{
			ProjectRoot: proj,
			HomeDir:     home,
		})
		if !hasSignal {
			t.Fatalf("hasSignal = false, want true; digest = %+v", digest)
		}
		if digest.Tool != cfgSession.ToolClaudeCode {
			t.Errorf("digest.Tool = %q, want %q", digest.Tool, cfgSession.ToolClaudeCode)
		}
		if len(digest.FrictionChains) != 1 {
			t.Fatalf("len(FrictionChains) = %d, want 1 (%+v)",
				len(digest.FrictionChains), digest.FrictionChains)
		}

		fc := digest.FrictionChains[0]
		if fc.Kind != cfgDream.FrictionKindRetryPivot {
			t.Errorf("Kind = %q, want %q", fc.Kind, cfgDream.FrictionKindRetryPivot)
		}
		if !strings.Contains(fc.PivotAction, "http.sslBackend=openssl") {
			t.Errorf("PivotAction = %q, want substring http.sslBackend=openssl", fc.PivotAction)
		}
		if len(fc.FailedCalls) != 1 {
			t.Fatalf("len(FailedCalls) = %d, want 1", len(fc.FailedCalls))
		}
		errSnip := fc.FailedCalls[0].ErrorSnippet
		if !strings.HasPrefix(errSnip, cfgDream.UntrustedOpen) ||
			!strings.HasSuffix(errSnip, cfgDream.UntrustedClose) ||
			!strings.Contains(errSnip, "SEC_E_NO_CREDENTIALS") {
			t.Errorf("ErrorSnippet = %q, want untrusted-wrapped schannel error", errSnip)
		}

		goal := digest.FirstUserGoal
		if !strings.HasPrefix(goal, cfgDream.UntrustedOpen) ||
			!strings.HasSuffix(goal, cfgDream.UntrustedClose) {
			t.Errorf("FirstUserGoal missing untrusted wrapper: %q", goal)
		}
		if !strings.Contains(goal, cfgDream.TokenProjectRoot) {
			t.Errorf("FirstUserGoal = %q, want %q placeholder", goal, cfgDream.TokenProjectRoot)
		}
		if !strings.Contains(goal, cfgDream.TokenRedacted) {
			t.Errorf("FirstUserGoal = %q, want %q placeholder", goal, cfgDream.TokenRedacted)
		}
		if strings.Contains(goal, proj) || strings.Contains(goal, "ghp_") {
			t.Errorf("FirstUserGoal leaked raw project path or token: %q", goal)
		}

		if !slices.Contains(digest.VerificationCommands, "go test ./internal/dream") {
			t.Errorf("VerificationCommands = %v, want go test ./internal/dream",
				digest.VerificationCommands)
		}
	})

	t.Run("codex_rollout_friction_pivot_and_malformed_line", func(t *testing.T) {
		isolateEpisodeEnv(t)
		proj := "/home/dev/work/ctx"
		home := "/home/dev"
		dir := t.TempDir()

		path := writeJSONLLines(t, dir, "rollout-2026-12-05T10-00-00-codex-sess-001.jsonl", []string{
			`{"timestamp":"2026-12-05T10:00:00Z","type":"session_meta","payload":{"id":"codex-sess-001","timestamp":"2026-12-05T10:00:00Z","cwd":"/home/dev/work/ctx","originator":"codex_exec","cli_version":"0.148.0","git":{"branch":"feat/dream-v2"}}}`,
			`{"timestamp":"2026-12-05T10:00:01Z","type":"response_item","payload":{"type":"message","id":"m1","role":"user","content":[{"type":"input_text","text":"Sync /home/dev/work/ctx/main.go with sk-1234567890abcdef"}]}}`,
			`{"timestamp":"2026-12-05T10:00:05Z","type":"response_item","payload":{"type":"function_call","id":"fc1","call_id":"call_fetch_fail","name":"exec_command","arguments":"{\"cmd\":\"git fetch upstream\"}"}}`,
			`{"timestamp":"2026-12-05T10:00:07Z","type":"response_item","payload":{"type":"function_call_output","id":"fco1","call_id":"call_fetch_fail","output":"Exit code: 128\nWall time: 0.2 seconds\nOutput:\nfatal: unable to access 'https://example.com/repo.git/': schannel: SEC_E_NO_CREDENTIALS\n"}}`,
			`{bad json truncated mid-rollout`,
			`{"timestamp":"2026-12-05T10:00:15Z","type":"response_item","payload":{"type":"function_call","id":"fc2","call_id":"call_fetch_ok","name":"exec_command","arguments":"{\"cmd\":\"git -c http.sslBackend=openssl fetch upstream\"}"}}`,
			`{"timestamp":"2026-12-05T10:00:18Z","type":"response_item","payload":{"type":"function_call_output","id":"fco2","call_id":"call_fetch_ok","output":"Exit code: 0\nWall time: 0.4 seconds\nOutput:\nFrom https://example.com/repo\n * branch main -> FETCH_HEAD\n"}}`,
			`{"timestamp":"2026-12-05T10:00:25Z","type":"response_item","payload":{"type":"function_call","id":"fc3","call_id":"call_verify","name":"exec_command","arguments":"{\"cmd\":\"go test ./internal/dream\"}"}}`,
			`{"timestamp":"2026-12-05T10:00:30Z","type":"response_item","payload":{"type":"function_call_output","id":"fco3","call_id":"call_verify","output":"Exit code: 0\nWall time: 0.5 seconds\nOutput:\nok  \tgithub.com/ActiveMemory/ctx/internal/dream\t0.42s\n"}}`,
		})

		sess := parseSingleSession(t, path, cfgSession.ToolCodex)
		if !sess.HasErrors {
			t.Errorf("session.HasErrors = false, want true")
		}
		results := collectToolResults(sess)
		if len(results) != 3 {
			t.Fatalf("len(ToolResults) = %d, want 3", len(results))
		}
		if results[0].ToolUseID != "call_fetch_fail" || !results[0].IsError {
			t.Errorf("results[0] = %+v, want call_fetch_fail with IsError=true", results[0])
		}
		if results[1].ToolUseID != "call_fetch_ok" || results[1].IsError {
			t.Errorf("results[1] = %+v, want call_fetch_ok with IsError=false", results[1])
		}
		if results[2].ToolUseID != "call_verify" || results[2].IsError {
			t.Errorf("results[2] = %+v, want call_verify with IsError=false", results[2])
		}

		digest, hasSignal := dream.BuildEpisodeDigest(sess, dream.EpisodeOpts{
			ProjectRoot: proj,
			HomeDir:     home,
		})
		if !hasSignal {
			t.Fatalf("hasSignal = false, want true; digest = %+v", digest)
		}
		if digest.Tool != cfgSession.ToolCodex {
			t.Errorf("digest.Tool = %q, want %q", digest.Tool, cfgSession.ToolCodex)
		}
		if len(digest.FrictionChains) != 1 {
			t.Fatalf("len(FrictionChains) = %d, want 1 (%+v)",
				len(digest.FrictionChains), digest.FrictionChains)
		}

		fc := digest.FrictionChains[0]
		if fc.Kind != cfgDream.FrictionKindRetryPivot {
			t.Errorf("Kind = %q, want %q", fc.Kind, cfgDream.FrictionKindRetryPivot)
		}
		if !strings.Contains(fc.PivotAction, "http.sslBackend=openssl") {
			t.Errorf("PivotAction = %q, want substring http.sslBackend=openssl", fc.PivotAction)
		}
		if len(fc.FailedCalls) != 1 {
			t.Fatalf("len(FailedCalls) = %d, want 1", len(fc.FailedCalls))
		}
		errSnip := fc.FailedCalls[0].ErrorSnippet
		if !strings.HasPrefix(errSnip, cfgDream.UntrustedOpen) ||
			!strings.HasSuffix(errSnip, cfgDream.UntrustedClose) ||
			!strings.Contains(errSnip, "SEC_E_NO_CREDENTIALS") {
			t.Errorf("ErrorSnippet = %q, want untrusted-wrapped schannel error", errSnip)
		}

		goal := digest.FirstUserGoal
		if !strings.HasPrefix(goal, cfgDream.UntrustedOpen) ||
			!strings.HasSuffix(goal, cfgDream.UntrustedClose) ||
			!strings.Contains(goal, cfgDream.TokenProjectRoot) ||
			!strings.Contains(goal, cfgDream.TokenRedacted) ||
			strings.Contains(goal, proj) ||
			strings.Contains(goal, "sk-") {
			t.Errorf("FirstUserGoal = %q, want redacted untrusted goal", goal)
		}

		if !slices.Contains(digest.VerificationCommands, "go test ./internal/dream") {
			t.Errorf("VerificationCommands = %v, want go test ./internal/dream",
				digest.VerificationCommands)
		}
	})

	t.Run("codex_item_completed_exit_code_friction_pivot", func(t *testing.T) {
		isolateEpisodeEnv(t)
		proj := "/home/dev/work/ctx"
		home := "/home/dev"
		dir := t.TempDir()

		path := writeJSONLLines(t, dir, "rollout-2026-12-05T10-10-00-codex-sess-002.jsonl", []string{
			`{"timestamp":"2026-12-05T10:10:00Z","type":"session_meta","payload":{"id":"codex-sess-002","timestamp":"2026-12-05T10:10:00Z","cwd":"/home/dev/work/ctx","originator":"codex_exec","cli_version":"0.148.0"}}`,
			`{"timestamp":"2026-12-05T10:10:01Z","type":"response_item","payload":{"type":"message","id":"m1","role":"user","content":[{"type":"input_text","text":"Fetch upstream via local_shell_call"}]}}`,
			`{"timestamp":"2026-12-05T10:10:02Z","type":"response_item","payload":{"type":"local_shell_call","id":"lsc1","call_id":"call_ls_fail","action":{"type":"exec","command":["git","fetch","upstream"]}}}`,
			`{"timestamp":"2026-12-05T10:10:03Z","type":"event_msg","payload":{"type":"item_completed","item":{"type":"CommandExecution","id":"exec-1","call_id":"call_ls_fail","exit_code":128}}}`,
			`{"timestamp":"2026-12-05T10:10:04Z","type":"response_item","payload":{"type":"function_call_output","id":"fco1","call_id":"call_ls_fail","output":"fatal: unable to access: schannel: SEC_E_NO_CREDENTIALS\n"}}`,
			`not-valid-json-line`,
			`{"timestamp":"2026-12-05T10:10:10Z","type":"response_item","payload":{"type":"local_shell_call","id":"lsc2","call_id":"call_ls_ok","action":{"type":"exec","command":["git","-c","http.sslBackend=openssl","fetch","upstream"]}}}`,
			`{"timestamp":"2026-12-05T10:10:11Z","type":"event_msg","payload":{"type":"item_completed","item":{"type":"CommandExecution","id":"exec-2","call_id":"call_ls_ok","exit_code":0}}}`,
			`{"timestamp":"2026-12-05T10:10:12Z","type":"response_item","payload":{"type":"function_call_output","id":"fco2","call_id":"call_ls_ok","output":"From https://example.com/repo\n"}}`,
			`{"timestamp":"2026-12-05T10:10:15Z","type":"response_item","payload":{"type":"local_shell_call","id":"lsc3","call_id":"call_ls_test","action":{"type":"exec","command":["go","test","./internal/dream"]}}}`,
			`{"timestamp":"2026-12-05T10:10:16Z","type":"event_msg","payload":{"type":"item_completed","item":{"type":"CommandExecution","id":"exec-3","call_id":"call_ls_test","exit_code":0}}}`,
			`{"timestamp":"2026-12-05T10:10:17Z","type":"response_item","payload":{"type":"function_call_output","id":"fco3","call_id":"call_ls_test","output":"ok github.com/ActiveMemory/ctx/internal/dream\n"}}`,
		})

		sess := parseSingleSession(t, path, cfgSession.ToolCodex)
		results := collectToolResults(sess)
		if len(results) != 3 {
			t.Fatalf("len(ToolResults) = %d, want 3", len(results))
		}
		if !results[0].IsError || results[1].IsError || results[2].IsError {
			t.Errorf("item_completed IsError = [%v %v %v], want [true false false]",
				results[0].IsError, results[1].IsError, results[2].IsError)
		}

		digest, hasSignal := dream.BuildEpisodeDigest(sess, dream.EpisodeOpts{
			ProjectRoot: proj,
			HomeDir:     home,
		})
		if !hasSignal {
			t.Fatalf("hasSignal = false, want true; digest = %+v", digest)
		}
		if len(digest.FrictionChains) != 1 {
			t.Fatalf("len(FrictionChains) = %d, want 1 (%+v)",
				len(digest.FrictionChains), digest.FrictionChains)
		}
		fc := digest.FrictionChains[0]
		if fc.Kind != cfgDream.FrictionKindRetryPivot {
			t.Errorf("Kind = %q, want %q", fc.Kind, cfgDream.FrictionKindRetryPivot)
		}
		if !strings.Contains(fc.PivotAction, "http.sslBackend=openssl") {
			t.Errorf("PivotAction = %q, want substring http.sslBackend=openssl", fc.PivotAction)
		}
		if !slices.Contains(digest.VerificationCommands, "go test ./internal/dream") {
			t.Errorf("VerificationCommands = %v, want go test ./internal/dream",
				digest.VerificationCommands)
		}
	})

	t.Run("codex_custom_tool_call_exec", func(t *testing.T) {
		isolateEpisodeEnv(t)
		proj := "/home/dev/work/ctx"
		home := "/home/dev"
		dir := t.TempDir()

		// Probe-only custom_tool_call "exec" session: harmless rg exit 1
		// must produce zero friction and hasSignal=false.
		probeOnlyPath := writeJSONLLines(t, dir, "rollout-2026-12-05T10-20-00-codex-exec-probe.jsonl", []string{
			`{"timestamp":"2026-12-05T10:20:00Z","type":"session_meta","payload":{"id":"codex-exec-probe-001","timestamp":"2026-12-05T10:20:00Z","cwd":"/home/dev/work/ctx","originator":"codex_exec","cli_version":"0.148.0"}}`,
			`{"timestamp":"2026-12-05T10:20:01Z","type":"response_item","payload":{"type":"message","id":"m1","role":"user","content":[{"type":"input_text","text":"Check if marker exists"}]}}`,
			`{"timestamp":"2026-12-05T10:20:02Z","type":"response_item","payload":{"type":"custom_tool_call","id":"ctc1","call_id":"call_rg_only","name":"exec","input":"rg nonexistent_symbol internal/"}}`,
			`{"timestamp":"2026-12-05T10:20:03Z","type":"event_msg","payload":{"type":"item_completed","item":{"type":"CommandExecution","id":"exec-rg-1","call_id":"call_rg_only","exit_code":1}}}`,
			`{"timestamp":"2026-12-05T10:20:04Z","type":"response_item","payload":{"type":"custom_tool_call_output","id":"ctco1","call_id":"call_rg_only","output":"Script completed\nWall time 0.1 seconds\nOutput:\n"}}`,
		})
		probeSess := parseSingleSession(t, probeOnlyPath, cfgSession.ToolCodex)
		if !probeSess.HasErrors {
			t.Errorf("probe-only session expected raw parser HasErrors=true")
		}
		probeDigest, probeSignal := dream.BuildEpisodeDigest(probeSess, dream.EpisodeOpts{
			ProjectRoot: proj,
			HomeDir:     home,
		})
		if probeSignal || len(probeDigest.FrictionChains) != 0 {
			t.Fatalf("harmless rg probe via custom_tool_call exec produced friction: hasSignal=%v digest=%+v",
				probeSignal, probeDigest)
		}

		// Mixed session: harmless rg exit-1 probe + failing exec ->
		// flag-change pivot -> passing exec + green go test ./...
		path := writeJSONLLines(t, dir, "rollout-2026-12-05T10-25-00-codex-exec-pivot.jsonl", []string{
			`{"timestamp":"2026-12-05T10:25:00Z","type":"session_meta","payload":{"id":"codex-exec-pivot-001","timestamp":"2026-12-05T10:25:00Z","cwd":"/home/dev/work/ctx","originator":"codex_exec","cli_version":"0.148.0"}}`,
			`{"timestamp":"2026-12-05T10:25:01Z","type":"response_item","payload":{"type":"message","id":"m1","role":"user","content":[{"type":"input_text","text":"Fetch upstream and verify tests via codex exec"}]}}`,
			`{"timestamp":"2026-12-05T10:25:02Z","type":"response_item","payload":{"type":"custom_tool_call","id":"ctc1","call_id":"call_rg","name":"exec","input":"rg needle internal/"}}`,
			`{"timestamp":"2026-12-05T10:25:03Z","type":"event_msg","payload":{"type":"item_completed","item":{"type":"CommandExecution","id":"exec-1","call_id":"call_rg","exit_code":1}}}`,
			`{"timestamp":"2026-12-05T10:25:04Z","type":"response_item","payload":{"type":"custom_tool_call_output","id":"ctco1","call_id":"call_rg","output":"Script completed\nWall time 0.1 seconds\nOutput:\n"}}`,
			`{"timestamp":"2026-12-05T10:25:05Z","type":"response_item","payload":{"type":"custom_tool_call","id":"ctc2","call_id":"call_fetch_fail","name":"exec","input":"git fetch upstream"}}`,
			`{"timestamp":"2026-12-05T10:25:06Z","type":"event_msg","payload":{"type":"item_completed","item":{"type":"CommandExecution","id":"exec-2","call_id":"call_fetch_fail","exit_code":128}}}`,
			`{"timestamp":"2026-12-05T10:25:07Z","type":"response_item","payload":{"type":"custom_tool_call_output","id":"ctco2","call_id":"call_fetch_fail","output":"Script completed\nWall time 0.2 seconds\nOutput:\nfatal: unable to access 'https://example.com/repo.git/': schannel: SEC_E_NO_CREDENTIALS\n"}}`,
			`{"timestamp":"2026-12-05T10:25:10Z","type":"response_item","payload":{"type":"custom_tool_call","id":"ctc3","call_id":"call_fetch_ok","name":"exec","input":"git -c http.sslBackend=openssl fetch upstream"}}`,
			`{"timestamp":"2026-12-05T10:25:11Z","type":"event_msg","payload":{"type":"item_completed","item":{"type":"CommandExecution","id":"exec-3","call_id":"call_fetch_ok","exit_code":0}}}`,
			`{"timestamp":"2026-12-05T10:25:12Z","type":"response_item","payload":{"type":"custom_tool_call_output","id":"ctco3","call_id":"call_fetch_ok","output":"Script completed\nWall time 0.3 seconds\nOutput:\nFrom https://example.com/repo\n * branch main -> FETCH_HEAD\n"}}`,
			`{"timestamp":"2026-12-05T10:25:15Z","type":"response_item","payload":{"type":"custom_tool_call","id":"ctc4","call_id":"call_test","name":"exec","input":"go test ./..."}}`,
			`{"timestamp":"2026-12-05T10:25:16Z","type":"event_msg","payload":{"type":"item_completed","item":{"type":"CommandExecution","id":"exec-4","call_id":"call_test","exit_code":0}}}`,
			`{"timestamp":"2026-12-05T10:25:17Z","type":"response_item","payload":{"type":"custom_tool_call_output","id":"ctco4","call_id":"call_test","output":"Script completed\nWall time 1.0 seconds\nOutput:\nok  \tgithub.com/ActiveMemory/ctx/internal/dream\t0.42s\n"}}`,
		})

		sess := parseSingleSession(t, path, cfgSession.ToolCodex)
		results := collectToolResults(sess)
		if len(results) != 4 {
			t.Fatalf("len(ToolResults) = %d, want 4", len(results))
		}
		if !results[0].IsError || !results[1].IsError || results[2].IsError || results[3].IsError {
			t.Errorf("ToolResults IsError = [%v %v %v %v], want [true true false false]",
				results[0].IsError, results[1].IsError, results[2].IsError, results[3].IsError)
		}

		digest, hasSignal := dream.BuildEpisodeDigest(sess, dream.EpisodeOpts{
			ProjectRoot: proj,
			HomeDir:     home,
		})
		if !hasSignal {
			t.Fatalf("hasSignal = false, want true; digest = %+v", digest)
		}
		if len(digest.FrictionChains) != 1 {
			t.Fatalf("len(FrictionChains) = %d, want 1 (%+v)",
				len(digest.FrictionChains), digest.FrictionChains)
		}
		fc := digest.FrictionChains[0]
		if fc.Kind != cfgDream.FrictionKindRetryPivot {
			t.Errorf("Kind = %q, want %q", fc.Kind, cfgDream.FrictionKindRetryPivot)
		}
		if len(fc.FailedCalls) != 1 || fc.FailedCalls[0].Tool != "exec" {
			t.Errorf("FailedCalls = %+v, want 1 exec failure (rg probe must be filtered)", fc.FailedCalls)
		}
		if fc.PivotAction == "" || !strings.Contains(fc.PivotAction, "http.sslBackend=openssl") {
			t.Errorf("PivotAction = %q, want non-empty pivot containing http.sslBackend=openssl", fc.PivotAction)
		}
		if fc.ResolvedBy == "" {
			t.Errorf("ResolvedBy = empty, want non-empty resolution turn")
		}
		if !slices.Contains(digest.VerificationCommands, "go test ./...") {
			t.Errorf("VerificationCommands = %v, want go test ./...", digest.VerificationCommands)
		}
	})

	t.Run("clean_routine_sessions_cross_harness_parity", func(t *testing.T) {
		isolateEpisodeEnv(t)
		proj := "/home/dev/work/ctx"
		home := "/home/dev"
		dir := t.TempDir()

		claudePath := writeJSONLLines(t, dir, "claude-clean.jsonl", []string{
			`{"uuid":"c1","sessionId":"claude-clean-001","type":"user","timestamp":"2026-12-05T11:00:00Z","cwd":"/home/dev/work/ctx","version":"2.1.90","message":{"role":"user","content":[{"type":"text","text":"Add helper and run tests"}]}}`,
			`{"uuid":"c2","parentUuid":"c1","sessionId":"claude-clean-001","type":"assistant","timestamp":"2026-12-05T11:00:02Z","cwd":"/home/dev/work/ctx","version":"2.1.90","message":{"role":"assistant","content":[{"type":"tool_use","id":"ct1","name":"Bash","input":{"command":"rg needle internal/"}}]}}`,
			`{"uuid":"c3","parentUuid":"c2","sessionId":"claude-clean-001","type":"user","timestamp":"2026-12-05T11:00:03Z","cwd":"/home/dev/work/ctx","version":"2.1.90","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"ct1","is_error":true,"content":""}]}}`,
			`{"uuid":"c4","parentUuid":"c3","sessionId":"claude-clean-001","type":"assistant","timestamp":"2026-12-05T11:00:05Z","cwd":"/home/dev/work/ctx","version":"2.1.90","message":{"role":"assistant","content":[{"type":"tool_use","id":"ct2","name":"Bash","input":{"command":"go test ./internal/dream"}}]}}`,
			`{"uuid":"c5","parentUuid":"c4","sessionId":"claude-clean-001","type":"user","timestamp":"2026-12-05T11:00:07Z","cwd":"/home/dev/work/ctx","version":"2.1.90","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"ct2","is_error":true,"content":"--- FAIL: TestHelper\nFAIL\tgithub.com/ActiveMemory/ctx/internal/dream"}]}}`,
			`{"uuid":"c6","parentUuid":"c5","sessionId":"claude-clean-001","type":"assistant","timestamp":"2026-12-05T11:00:10Z","cwd":"/home/dev/work/ctx","version":"2.1.90","message":{"role":"assistant","content":[{"type":"tool_use","id":"ct3","name":"Edit","input":{"file_path":"/home/dev/work/ctx/internal/dream/foo.go"}}]}}`,
			`{"uuid":"c7","parentUuid":"c6","sessionId":"claude-clean-001","type":"user","timestamp":"2026-12-05T11:00:11Z","cwd":"/home/dev/work/ctx","version":"2.1.90","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"ct3","is_error":false,"content":"ok"}]}}`,
			`{"uuid":"c8","parentUuid":"c7","sessionId":"claude-clean-001","type":"assistant","timestamp":"2026-12-05T11:00:15Z","cwd":"/home/dev/work/ctx","version":"2.1.90","message":{"role":"assistant","content":[{"type":"tool_use","id":"ct4","name":"Bash","input":{"command":"go test ./internal/dream"}}]}}`,
			`{"uuid":"c9","parentUuid":"c8","sessionId":"claude-clean-001","type":"user","timestamp":"2026-12-05T11:00:18Z","cwd":"/home/dev/work/ctx","version":"2.1.90","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"ct4","is_error":false,"content":"ok  \tgithub.com/ActiveMemory/ctx/internal/dream\t0.30s"}]}}`,
		})

		codexPath := writeJSONLLines(t, dir, "rollout-2026-12-05T11-00-00-codex-clean-001.jsonl", []string{
			`{"timestamp":"2026-12-05T11:00:00Z","type":"session_meta","payload":{"id":"codex-clean-001","timestamp":"2026-12-05T11:00:00Z","cwd":"/home/dev/work/ctx","originator":"codex_exec","cli_version":"0.148.0"}}`,
			`{"timestamp":"2026-12-05T11:00:01Z","type":"response_item","payload":{"type":"message","id":"m1","role":"user","content":[{"type":"input_text","text":"Add helper and run tests"}]}}`,
			`{"timestamp":"2026-12-05T11:00:02Z","type":"response_item","payload":{"type":"function_call","id":"fc1","call_id":"call_rg","name":"exec_command","arguments":"{\"cmd\":\"rg needle internal/\"}"}}`,
			`{"timestamp":"2026-12-05T11:00:03Z","type":"response_item","payload":{"type":"function_call_output","id":"fco1","call_id":"call_rg","output":"Exit code: 1\nWall time: 0.05 seconds\nOutput:\n"}}`,
			`{"timestamp":"2026-12-05T11:00:05Z","type":"response_item","payload":{"type":"function_call","id":"fc2","call_id":"call_tdd_fail","name":"exec_command","arguments":"{\"cmd\":\"go test ./internal/dream\"}"}}`,
			`{"timestamp":"2026-12-05T11:00:07Z","type":"response_item","payload":{"type":"function_call_output","id":"fco2","call_id":"call_tdd_fail","output":"Exit code: 1\nWall time: 0.3 seconds\nOutput:\n--- FAIL: TestHelper\nFAIL\tgithub.com/ActiveMemory/ctx/internal/dream\n"}}`,
			`{"timestamp":"2026-12-05T11:00:10Z","type":"response_item","payload":{"type":"custom_tool_call","id":"ctc1","call_id":"call_patch","name":"apply_patch","input":"*** Begin Patch\n*** Update File: /home/dev/work/ctx/internal/dream/foo.go\n@@\n-old\n+new\n*** End Patch\n"}}`,
			`{"timestamp":"2026-12-05T11:00:11Z","type":"response_item","payload":{"type":"custom_tool_call_output","id":"ctco1","call_id":"call_patch","output":"Success. Updated files."}}`,
			`{"timestamp":"2026-12-05T11:00:15Z","type":"response_item","payload":{"type":"function_call","id":"fc3","call_id":"call_tdd_pass","name":"exec_command","arguments":"{\"cmd\":\"go test ./internal/dream\"}"}}`,
			`{"timestamp":"2026-12-05T11:00:18Z","type":"response_item","payload":{"type":"function_call_output","id":"fco3","call_id":"call_tdd_pass","output":"Exit code: 0\nWall time: 0.2 seconds\nOutput:\nok  \tgithub.com/ActiveMemory/ctx/internal/dream\t0.30s\n"}}`,
		})

		opts := dream.EpisodeOpts{
			ProjectRoot: proj,
			HomeDir:     home,
		}
		cases := []struct {
			name     string
			path     string
			wantTool string
		}{
			{
				name:     "claude_code_clean",
				path:     claudePath,
				wantTool: cfgSession.ToolClaudeCode,
			},
			{
				name:     "codex_clean",
				path:     codexPath,
				wantTool: cfgSession.ToolCodex,
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				sess := parseSingleSession(t, tc.path, tc.wantTool)
				if !sess.HasErrors {
					t.Errorf("expected parser to capture raw probe/TDD errors on %s", tc.name)
				}
				digest, hasSignal := dream.BuildEpisodeDigest(sess, opts)
				if hasSignal {
					t.Fatalf("%s: hasSignal = true, want false; digest = %+v", tc.name, digest)
				}
				if len(digest.FrictionChains) != 0 {
					t.Errorf("%s: FrictionChains = %+v, want empty", tc.name, digest.FrictionChains)
				}
				if len(digest.HighChurnFiles) != 0 {
					t.Errorf("%s: HighChurnFiles = %+v, want empty", tc.name, digest.HighChurnFiles)
				}
				if len(digest.UserCorrections) != 0 {
					t.Errorf("%s: UserCorrections = %+v, want empty", tc.name, digest.UserCorrections)
				}
				if !slices.Contains(digest.VerificationCommands, "go test ./internal/dream") {
					t.Errorf("%s: VerificationCommands = %v, want go test ./internal/dream",
						tc.name, digest.VerificationCommands)
				}
			})
		}
	})
}
