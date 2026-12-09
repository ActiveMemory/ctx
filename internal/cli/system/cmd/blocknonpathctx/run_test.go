//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package blocknonpathctx_test

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/cli/system/cmd/blocknonpathctx"
	"github.com/ActiveMemory/ctx/internal/config/ctx"
	"github.com/ActiveMemory/ctx/internal/config/dir"
	"github.com/ActiveMemory/ctx/internal/rc"
)

// run feeds payload to block-non-path-ctx inside an initialized
// throwaway project and returns the decoded JSON it printed, or nil
// when it printed nothing.
func run(t *testing.T, payload string) map[string]string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	project := t.TempDir()
	ctxDir := filepath.Join(project, dir.Context)
	if mkErr := os.MkdirAll(ctxDir, 0o750); mkErr != nil {
		t.Fatalf("MkdirAll(%s): %v", ctxDir, mkErr)
	}
	for _, f := range ctx.FilesRequired {
		p := filepath.Join(ctxDir, f)
		if wErr := os.WriteFile(p, []byte("# "+f+"\n"), 0o600); wErr != nil {
			t.Fatalf("WriteFile(%s): %v", p, wErr)
		}
	}
	t.Chdir(project)
	rc.Reset()
	t.Cleanup(rc.Reset)

	stdin := filepath.Join(t.TempDir(), "stdin")
	if wErr := os.WriteFile(stdin, []byte(payload), 0o600); wErr != nil {
		t.Fatalf("write stdin: %v", wErr)
	}
	f, openErr := os.Open(stdin) //nolint:gosec // G304: test temp file
	if openErr != nil {
		t.Fatalf("open stdin: %v", openErr)
	}
	t.Cleanup(func() { _ = f.Close() })

	var out bytes.Buffer
	cmd := &cobra.Command{}
	cmd.SetOut(&out)
	cmd.SetErr(io.Discard)
	if runErr := blocknonpathctx.Run(cmd, f); runErr != nil {
		t.Fatalf("Run() error = %v, want nil", runErr)
	}
	if strings.TrimSpace(out.String()) == "" {
		return nil
	}
	var got map[string]string
	if jsonErr := json.Unmarshal(out.Bytes(), &got); jsonErr != nil {
		t.Fatalf("output is not one JSON object: %v\n%s", jsonErr, out.String())
	}
	return got
}

// claude builds the envelope Claude Code sends for a shell command.
func claude(t *testing.T, command string) string {
	t.Helper()
	data, mErr := json.Marshal(map[string]any{
		"session_id": "s-1",
		"tool_input": map[string]string{"command": command},
	})
	if mErr != nil {
		t.Fatalf("marshal envelope: %v", mErr)
	}
	return string(data)
}

// camel builds the camelCase preToolUse envelope GitHub Copilot CLI
// sends. GitHub types toolArgs unknown, so args goes in as given: an
// object, or a string holding the JSON of one.
func camel(t *testing.T, args any) string {
	t.Helper()
	data, mErr := json.Marshal(map[string]any{
		"sessionId": "cop-1",
		"timestamp": 1,
		"cwd":       ".",
		"toolName":  "bash",
		"toolArgs":  args,
	})
	if mErr != nil {
		t.Fatalf("marshal envelope: %v", mErr)
	}
	return string(data)
}

// TestRun_ClaudeCodeBlock pins the answer Claude Code reads: a
// decision of "block" with the reason, and no Copilot CLI keys.
func TestRun_ClaudeCodeBlock(t *testing.T) {
	got := run(t, claude(t, "./ctx status"))
	if got["decision"] != "block" || got["reason"] == "" {
		t.Fatalf("got %v, want decision=block with a reason", got)
	}
	if _, has := got["permissionDecision"]; has {
		t.Fatalf("Claude Code answer carries permissionDecision: %v", got)
	}
}

// TestRun_CopilotCLIDeny is the security block in GitHub Copilot CLI:
// a preToolUse payload that carries the command in toolArgs is denied
// in the keys Copilot CLI's preToolUse reads, for every blocked form.
func TestRun_CopilotCLIDeny(t *testing.T) {
	commands := []string{
		"./ctx status",
		"go run ./cmd/ctx status",
		"/home/dev/ctx/ctx status",
	}
	for _, command := range commands {
		object := map[string]string{"command": command}
		encoded, mErr := json.Marshal(object)
		if mErr != nil {
			t.Fatalf("marshal args: %v", mErr)
		}
		for _, args := range []any{object, string(encoded)} {
			got := run(t, camel(t, args))
			if got["permissionDecision"] != "deny" ||
				got["permissionDecisionReason"] == "" {
				t.Fatalf("%q as %T: got %v, want deny with a reason",
					command, args, got)
			}
			if _, has := got["decision"]; has {
				t.Fatalf("Copilot CLI answer carries decision: %v", got)
			}
		}
	}
}

// TestRun_CopilotCLIAllowsPathCtx keeps the hook silent for ctx run
// from PATH and for tools that carry no command.
func TestRun_CopilotCLIAllowsPathCtx(t *testing.T) {
	fromPath := map[string]string{"command": "ctx status"}
	if got := run(t, camel(t, fromPath)); got != nil {
		t.Fatalf("ctx from PATH was answered: %v", got)
	}
	noCommand := map[string]string{"path": "a.go"}
	if got := run(t, camel(t, noCommand)); got != nil {
		t.Fatalf("a tool without a command was answered: %v", got)
	}
}
