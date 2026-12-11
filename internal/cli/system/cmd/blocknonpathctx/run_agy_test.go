//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package blocknonpathctx

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	coreSession "github.com/ActiveMemory/ctx/internal/cli/system/core/session"
	"github.com/ActiveMemory/ctx/internal/config/agy"
	cFlag "github.com/ActiveMemory/ctx/internal/config/flag"
	"github.com/ActiveMemory/ctx/internal/config/hook"
	writeSetup "github.com/ActiveMemory/ctx/internal/write/setup"
)

func writeTempFile(t *testing.T, content string) *os.File {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "hook-stdin-*.json")
	if err != nil {
		t.Fatalf("CreateTemp: %v", err)
	}
	if _, err := f.WriteString(content); err != nil {
		t.Fatalf("WriteString: %v", err)
	}
	if _, err := f.Seek(0, 0); err != nil {
		t.Fatalf("Seek: %v", err)
	}
	return f
}

// TestRun_AgyDenyOrSilent checks the PreToolUse contract: the
// response written at exit is a deny with its reason, and every other
// run prints nothing, because Antigravity reads `allow` as
// auto-approve and `{}` as a deny.
func TestRun_AgyDenyOrSilent(t *testing.T) {
	t.Cleanup(func() { coreSession.SetAgyMode(false, "", "", "") })

	// 1. Deny case: relative path invocation "./ctx task list"
	denyJSON := `{
		"conversationId": "sess-deny",
		"hookEventName": "PreToolUse",
		"toolCall": {
			"name": "run_command",
			"args": {
				"CommandLine": "./ctx task list"
			}
		}
	}`
	denyFile := writeTempFile(t, denyJSON)
	defer func() { _ = denyFile.Close() }()

	cmd := &cobra.Command{}
	cmd.Flags().String(cFlag.Caller, hook.ToolAgy, "")
	var buf bytes.Buffer
	cmd.SetOut(&buf)

	err := Run(cmd, denyFile)
	writeSetup.AgyRespond(cmd, err)
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	if !coreSession.Agy() {
		t.Fatal("--caller agy did not select the Antigravity protocol")
	}

	if strings.Count(buf.String(), "\n") != 1 {
		t.Errorf("deny output %q is not exactly one line", buf.String())
	}
	out := strings.TrimSpace(buf.String())
	var denyResp struct {
		Decision string `json:"decision"`
		Reason   string `json:"reason"`
	}
	if unmarshalErr := json.Unmarshal([]byte(out), &denyResp); unmarshalErr != nil {
		t.Fatalf("expected valid JSON deny output, got %q (err: %v)", out, unmarshalErr)
	}
	if denyResp.Decision != agy.DecisionDeny {
		t.Errorf("decision = %q, want %q", denyResp.Decision, agy.DecisionDeny)
	}
	if denyResp.Reason == "" {
		t.Error("expected non-empty reason on deny")
	}

	// 2. Silent case: legitimate PATH invocation "ctx task list"
	coreSession.SetAgyMode(false, "", "", "")
	allowJSON := `{
		"conversationId": "sess-allow",
		"hookEventName": "PreToolUse",
		"toolCall": {
			"name": "run_command",
			"args": {
				"CommandLine": "ctx task list"
			}
		}
	}`
	allowFile := writeTempFile(t, allowJSON)
	defer func() { _ = allowFile.Close() }()

	buf.Reset()
	cmd.SetOut(&buf)

	err = Run(cmd, allowFile)
	writeSetup.AgyRespond(cmd, err)
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	if !coreSession.Agy() {
		t.Fatal("PATH ctx run left the Antigravity protocol")
	}

	if buf.Len() != 0 {
		t.Errorf("PATH ctx output = %q, want nothing", buf.String())
	}

	// 3. Bail case: empty command prints nothing
	coreSession.SetAgyMode(false, "", "", "")
	emptyJSON := `{
		"conversationId": "sess-empty",
		"hookEventName": "PreToolUse",
		"toolCall": {
			"name": "run_command",
			"args": {
				"CommandLine": ""
			}
		}
	}`
	emptyFile := writeTempFile(t, emptyJSON)
	defer func() { _ = emptyFile.Close() }()

	buf.Reset()
	cmd.SetOut(&buf)

	err = Run(cmd, emptyFile)
	writeSetup.AgyRespond(cmd, err)
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	if !coreSession.Agy() {
		t.Fatal("empty command run left the Antigravity protocol")
	}

	if buf.Len() != 0 {
		t.Errorf("empty command output = %q, want nothing", buf.String())
	}
}

// TestRun_ClaudeBlocksRelativeCtx checks that a hook run without
// --caller keeps the Claude protocol: a relative ctx invocation gets
// a Claude block response, not an Antigravity decision.
func TestRun_ClaudeBlocksRelativeCtx(t *testing.T) {
	t.Cleanup(func() { coreSession.SetAgyMode(false, "", "", "") })
	stdin := writeTempFile(t,
		`{"session_id":"claude-block","tool_input":{"command":"./ctx status"}}`)
	defer func() { _ = stdin.Close() }()

	cmd := &cobra.Command{}
	var buf bytes.Buffer
	cmd.SetOut(&buf)
	if err := Run(cmd, stdin); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	if coreSession.Agy() {
		t.Error("a hook without --caller entered Antigravity mode")
	}
	var resp struct {
		Decision string `json:"decision"`
	}
	out := strings.TrimSpace(buf.String())
	if jsonErr := json.Unmarshal([]byte(out), &resp); jsonErr != nil {
		t.Fatalf("output %q is not one JSON object: %v", out, jsonErr)
	}
	if resp.Decision != hook.DecisionBlock {
		t.Errorf("decision = %q, want %q", resp.Decision, hook.DecisionBlock)
	}
}
