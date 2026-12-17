//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package source

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	errSession "github.com/ActiveMemory/ctx/internal/err/session"
)

// TestRunShow_RejectsSelectiveFlagsBeforeOutput verifies that an invalid
// --turns or --max-chars fails before anything is printed, even though a
// session exists whose metadata would print first.
func TestRunShow_RejectsSelectiveFlagsBeforeOutput(t *testing.T) {
	home := t.TempDir()
	for _, key := range []string{
		"HOME", "USERPROFILE", "APPDATA", "LOCALAPPDATA",
		"COPILOT_HOME", "CODEX_HOME",
	} {
		t.Setenv(key, home)
	}
	project := filepath.Join(home, ".claude", "projects", "p")
	if err := os.MkdirAll(project, 0o700); err != nil {
		t.Fatal(err)
	}
	line := `{"uuid":"m1","sessionId":"sess-show-1","slug":"show",` +
		`"type":"user","timestamp":"2026-01-20T10:00:00Z",` +
		`"cwd":"/home/test","version":"2.1.0","message":{"role":"user",` +
		`"content":[{"type":"text","text":"hello"}]}}`
	if err := os.WriteFile(
		filepath.Join(project, "sess-show-1.jsonl"), []byte(line), 0o600,
	); err != nil {
		t.Fatal(err)
	}

	run := func(opts Opts) (string, error) {
		var out bytes.Buffer
		cmd := &cobra.Command{}
		cmd.SetOut(&out)
		cmd.SetErr(&out)
		opts.Latest, opts.AllProjects = true, true
		err := RunShow(cmd, nil, opts)
		return out.String(), err
	}

	// The fixture is found: a valid range prints the metadata.
	if out, err := run(Opts{Turns: "1", MaxChars: 6000}); err != nil ||
		!strings.Contains(out, "sess-show-1") {
		t.Fatalf("valid run: err = %v, output:\n%s", err, out)
	}

	tests := []struct {
		name    string
		opts    Opts
		wantErr error
	}{
		{
			"turns not a number", Opts{Turns: "abc", MaxChars: 6000},
			errSession.InvalidTurnRange("abc"),
		},
		{
			"turns end before start", Opts{Turns: "5:2", MaxChars: 6000},
			errSession.InvalidTurnRange("5:2"),
		},
		{
			"negative budget with turns", Opts{Turns: "1:2", MaxChars: -1},
			errSession.NegativeMaxChars(),
		},
		{
			"negative budget with grep", Opts{Grep: "hello", MaxChars: -1},
			errSession.NegativeMaxChars(),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := run(tt.opts)
			if err == nil || err.Error() != tt.wantErr.Error() {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if out != "" {
				t.Errorf("printed %q before failing", out)
			}
		})
	}
}
