//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package parser

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	cfgCopilot "github.com/ActiveMemory/ctx/internal/config/copilot"
)

// TestCopilotParseFile_LongPatchLine checks that a Copilot Chat session
// whose kind=2 response patch is longer than 4 MiB (VS Code writes
// lines of tens of MiB) is parsed instead of failing with
// bufio.ErrTooLong.
func TestCopilotParseFile_LongPatchLine(t *testing.T) {
	dir := filepath.Join(t.TempDir(), cfgCopilot.DirChatSessions)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	reply := strings.Repeat("x", 5<<20)
	content := `{"kind":0,"v":{"version":3,"creationDate":1767322800000,` +
		`"sessionId":"long-patch","requests":[{"requestId":"r1",` +
		`"timestamp":1767322800000,"message":{"text":"hi"}}]}}` + "\n" +
		`{"kind":2,"k":["requests",0,"response"],` +
		`"v":[{"value":"` + reply + `"}]}` + "\n"
	path := filepath.Join(dir, "long-patch.jsonl")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	p := NewCopilot()
	if !p.Matches(path) {
		t.Fatalf("Matches(%s) = false", path)
	}
	sessions, err := p.ParseFile(path)
	if err != nil {
		t.Fatalf("ParseFile: %v", err)
	}
	if len(sessions) != 1 || len(sessions[0].Messages) != 2 {
		t.Fatalf("ParseFile = %+v, want one session with two messages",
			sessions)
	}
	if got := len(sessions[0].Messages[1].Text); got < len(reply) {
		t.Errorf("assistant text is %d bytes, want at least %d",
			got, len(reply))
	}
}
