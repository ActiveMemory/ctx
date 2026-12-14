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

// TestResolveID_Order pins where an interactive session id comes
// from. The environment steps keep `ctx hook pause`, run by hand
// inside OpenCode 2 or Antigravity, on the id the host sends in its
// hook envelopes.
func TestResolveID_Order(t *testing.T) {
	const envID = "ses_dd0794edaffedYFgsfK5SUu1nO"
	const agyID = "3f2b8c1e-9d4a-4c7b-8e21-0a1b2c3d4e5f"
	cases := []struct {
		name   string
		stdin  string
		env    string
		agyEnv string
		want   string
	}{
		{"envelope wins", `{"session_id":"abc"}`, envID, agyID, "abc"},
		{"environment when stdin is empty", "", envID, agyID, envID},
		{"antigravity environment when stdin is empty", "", "", agyID,
			agyID},
		{"unknown when neither", "", "", "", cfgSession.IDUnknown},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv(hook.EnvOpenCodeSessionID, tc.env)
			t.Setenv(agy.EnvConversationID, tc.agyEnv)
			if got := ResolveID(stdinWith(t, tc.stdin)); got != tc.want {
				t.Fatalf("ResolveID() = %q, want %q", got, tc.want)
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
