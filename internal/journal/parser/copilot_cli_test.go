//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package parser

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	cfgCopilot "github.com/ActiveMemory/ctx/internal/config/copilot"
	"github.com/ActiveMemory/ctx/internal/config/env"
	cfgHook "github.com/ActiveMemory/ctx/internal/config/hook"
	"github.com/ActiveMemory/ctx/internal/config/session"
)

// TestFindSessions_CopilotCLIDirs checks that a Copilot CLI session in
// any directory CopilotCLISessionDirs lists is imported, also when the
// path has no ".copilot" in it: $COPILOT_HOME (set here to a directory
// named "copilot") and, on Windows, LOCALAPPDATA.
func TestFindSessions_CopilotCLIDirs(t *testing.T) {
	agyFindEnv(t)
	dirs := map[string]string{
		"cli-home": filepath.Join(
			os.Getenv(cfgHook.EnvCopilotHome), cfgCopilot.DirSessions,
		),
	}
	if runtime.GOOS == env.OSWindows {
		dirs["cli-local"] = filepath.Join(
			os.Getenv(env.LocalAppData), cfgCopilot.CLIAppName,
			cfgCopilot.DirHistory,
		)
	}
	for id, d := range dirs {
		if err := os.MkdirAll(d, 0o750); err != nil {
			t.Fatal(err)
		}
		line := `{"sessionId":"` + id + `","role":"user","type":"message",` +
			`"text":"hello","timestamp":"2026-01-02T03:04:05Z"}` + "\n"
		p := filepath.Join(d, id+".jsonl")
		if err := os.WriteFile(p, []byte(line), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	sessions, err := FindSessions()
	if err != nil {
		t.Fatalf("FindSessions: %v", err)
	}
	got := make(map[string]string, len(sessions))
	for _, s := range sessions {
		got[s.ID] = s.Tool
	}
	for id := range dirs {
		if got[id] != session.ToolCopilotCLI {
			t.Errorf("session %s: tool %q, want %q (found %v)",
				id, got[id], session.ToolCopilotCLI, got)
		}
	}
}
