//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package journal

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	cfgAgy "github.com/ActiveMemory/ctx/internal/config/agy"
	cfgCodex "github.com/ActiveMemory/ctx/internal/config/codex"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
)

// isolateSessionSources points every session source at a fresh temp
// tree, makes it the working directory, and returns it. $AGY_HOME is
// <tree>/agy; the other tool homes stay empty.
func isolateSessionSources(t *testing.T) string {
	t.Helper()
	tmp := t.TempDir()
	none := filepath.Join(tmp, "none")
	for _, key := range []string{"HOME", "USERPROFILE", "APPDATA", "LOCALAPPDATA"} {
		t.Setenv(key, tmp)
	}
	t.Setenv(cfgCodex.EnvHome, none)
	t.Setenv("COPILOT_HOME", none)
	t.Setenv(cfgAgy.EnvHome, filepath.Join(tmp, "agy"))
	t.Chdir(tmp)
	return tmp
}

// TestSource_ShowAmbiguousShortIDs runs `journal source --show` against
// two Markdown sessions whose file-name IDs are short, with a query
// that is a prefix of both (a query equal to one ID selects that
// session outright): the ambiguous-match path must report the matches.
func TestSource_ShowAmbiguousShortIDs(t *testing.T) {
	tmp := isolateSessionSources(t)

	sessions := filepath.Join(tmp, ".context", "sessions")
	if err := os.MkdirAll(sessions, 0o750); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"abcdefgh.md", "abcdefghi.md"} {
		body := "# 2026-01-15 topic\n\n## Summary\n\nnotes\n"
		if err := os.WriteFile(
			filepath.Join(sessions, name), []byte(body), 0o600,
		); err != nil {
			t.Fatal(err)
		}
	}

	cmd := Cmd()
	var stderr bytes.Buffer
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetErr(&stderr)
	cmd.SetArgs([]string{"source", "--show", "abcdefg", "--all-projects"})
	err := cmd.Execute()
	want := desc.Text(text.DescKeyErrSessionAmbiguousQuery)
	if err == nil || err.Error() != want {
		t.Fatalf("Execute() error = %v, want %q", err, want)
	}
	if !strings.Contains(stderr.String(), "abcdefghi") {
		t.Errorf("stderr does not list the matches:\n%s", stderr.String())
	}
}

// TestSource_ShowToolUsageSorted runs `journal source --show` on an
// Antigravity conversation whose tool calls arrive out of order: the
// Tool Usage list must be sorted by tool name on every run.
func TestSource_ShowToolUsageSorted(t *testing.T) {
	tmp := isolateSessionSources(t)

	logs := filepath.Join(tmp, "agy", cfgAgy.DirAntigravityCLI,
		cfgAgy.DirBrain, "conv-tools", cfgAgy.DirSystemGenerated,
		cfgAgy.DirLogs)
	if err := os.MkdirAll(logs, 0o750); err != nil {
		t.Fatal(err)
	}
	var calls []string
	for _, name := range []string{
		"write_file", "run_command", "read_file", "edit_file",
		"grep_search", "run_command",
	} {
		calls = append(calls, `{"name":"`+name+`","args":{}}`)
	}
	transcript := `{"step_index":0,"source":"USER_EXPLICIT",` +
		`"type":"USER_INPUT","status":"DONE",` +
		`"created_at":"2026-11-06T23:30:00Z","content":"hi"}` + "\n" +
		`{"step_index":1,"source":"MODEL","type":"PLANNER_RESPONSE",` +
		`"status":"DONE","created_at":"2026-11-06T23:30:01Z",` +
		`"content":"ok","tool_calls":[` + strings.Join(calls, ",") + "]}\n"
	if err := os.WriteFile(
		filepath.Join(logs, cfgAgy.FileTranscriptJSONL),
		[]byte(transcript), 0o600,
	); err != nil {
		t.Fatal(err)
	}

	want := []string{
		"edit_file: 1", "grep_search: 1", "read_file: 1",
		"run_command: 2", "write_file: 1",
	}
	// Map iteration order is random per run; run repeatedly so an
	// unsorted range over the counts map cannot pass by chance.
	for range 10 {
		cmd := Cmd()
		var stdout bytes.Buffer
		cmd.SetOut(&stdout)
		cmd.SetErr(&bytes.Buffer{})
		cmd.SetArgs([]string{
			"source", "--show", "conv-tools", "--all-projects",
		})
		if err := cmd.Execute(); err != nil {
			t.Fatalf("Execute() error = %v", err)
		}
		out := stdout.String()
		last := -1
		for _, line := range want {
			i := strings.Index(out, line)
			if i <= last {
				t.Fatalf("%q missing or out of order:\n%s", line, out)
			}
			last = i
		}
	}
}
