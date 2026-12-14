//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package checkpersistence

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	"github.com/ActiveMemory/ctx/internal/assets/read/lookup"
	"github.com/ActiveMemory/ctx/internal/cli/system/core/persistence"
	"github.com/ActiveMemory/ctx/internal/cli/system/core/time"
	cfgAgy "github.com/ActiveMemory/ctx/internal/config/agy"
	cfgCtx "github.com/ActiveMemory/ctx/internal/config/ctx"
	"github.com/ActiveMemory/ctx/internal/config/dir"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	"github.com/ActiveMemory/ctx/internal/config/file"
	"github.com/ActiveMemory/ctx/internal/config/nudge"
	"github.com/ActiveMemory/ctx/internal/config/stats"
	"github.com/ActiveMemory/ctx/internal/entity"
	"github.com/ActiveMemory/ctx/internal/rc"
)

func TestMain(m *testing.M) {
	lookup.Init()
	os.Exit(m.Run())
}

// TestRun_DepthGate pins the context-depth gate at prompt 20, where
// the schedule nudges: a measured usage below the checkpoint holds the
// nudge back, even a known 0 (under 1% of a 1M window), and an unknown
// usage (no token count) falls back to the prompt-count schedule.
func TestRun_DepthGate(t *testing.T) {
	window := cfgAgy.ContextWindowGemini
	cases := []struct {
		name  string
		usage entity.Stats
		nudge bool
	}{
		{
			name:  "under 1% of the window",
			usage: entity.Stats{Tokens: 5_000, Pct: 0, WindowSize: window},
		},
		{
			name:  "below the checkpoint",
			usage: entity.Stats{Tokens: 300_000, Pct: 28, WindowSize: window},
		},
		{
			name:  "past the checkpoint",
			usage: entity.Stats{Tokens: 700_000, Pct: 66, WindowSize: window},
			nudge: true,
		},
		{
			name:  "unknown usage",
			usage: entity.Stats{WindowSize: window},
			nudge: true,
		},
	}
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			project := t.TempDir()
			ctxDir := filepath.Join(project, dir.Context)
			stateDir := filepath.Join(ctxDir, dir.State)
			if mkErr := os.MkdirAll(stateDir, 0o750); mkErr != nil {
				t.Fatalf("MkdirAll: %v", mkErr)
			}
			for _, f := range cfgCtx.FilesRequired {
				p := filepath.Join(ctxDir, f)
				if wErr := os.WriteFile(p, []byte("# "+f+"\n"), 0o600); wErr != nil {
					t.Fatalf("WriteFile(%s): %v", p, wErr)
				}
			}
			t.Chdir(project)
			rc.Reset()
			t.Cleanup(rc.Reset)

			sessionID := "sess-depth-" + strconv.Itoa(i)
			persistence.WriteState(
				filepath.Join(stateDir, nudge.PersistencePrefix+sessionID),
				persistence.State{
					Count: 19, LastMtime: time.GetLatestMtime(ctxDir),
				},
			)
			line, marshalErr := json.Marshal(c.usage)
			if marshalErr != nil {
				t.Fatalf("Marshal: %v", marshalErr)
			}
			statsFile := filepath.Join(
				stateDir, stats.FilePrefix+sessionID+file.ExtJSONL,
			)
			if wErr := os.WriteFile(
				statsFile, append(line, '\n'), 0o600,
			); wErr != nil {
				t.Fatalf("WriteFile: %v", wErr)
			}

			stdin, createErr := os.CreateTemp(t.TempDir(), "stdin-*.json")
			if createErr != nil {
				t.Fatalf("CreateTemp: %v", createErr)
			}
			t.Cleanup(func() { _ = stdin.Close() })
			payload := `{"session_id":"` + sessionID + `"}`
			if _, wErr := stdin.WriteString(payload); wErr != nil {
				t.Fatalf("WriteString: %v", wErr)
			}
			if _, seekErr := stdin.Seek(0, 0); seekErr != nil {
				t.Fatalf("Seek: %v", seekErr)
			}

			cmd := &cobra.Command{}
			var buf bytes.Buffer
			cmd.SetOut(&buf)
			if err := Run(cmd, stdin); err != nil {
				t.Fatalf("Run: %v", err)
			}
			title := desc.Text(text.DescKeyCheckPersistenceBoxTitle)
			if got := strings.Contains(buf.String(), title); got != c.nudge {
				t.Errorf("nudged = %v, want %v; output %q",
					got, c.nudge, buf.String())
			}
		})
	}
}
