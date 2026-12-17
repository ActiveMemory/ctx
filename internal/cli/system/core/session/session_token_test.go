//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package session

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/ActiveMemory/ctx/internal/cli/system/core/state"
	"github.com/ActiveMemory/ctx/internal/config/agy"
	"github.com/ActiveMemory/ctx/internal/config/claude"
	"github.com/ActiveMemory/ctx/internal/config/file"
	"github.com/ActiveMemory/ctx/internal/config/stats"
	"github.com/ActiveMemory/ctx/internal/entity"
	"github.com/ActiveMemory/ctx/internal/rc"
	"github.com/ActiveMemory/ctx/internal/testutil/testctx"
)

func TestModelContextWindow(t *testing.T) {
	tests := []struct {
		name  string
		model string
		want  int
	}{
		{name: "empty model", model: "", want: 0},
		{name: "unknown model", model: "gpt-4", want: 0},
		{
			name:  "claude opus is always 1M",
			model: "claude-opus-4-6-20260205",
			want:  claude.ContextWindow1M,
		},
		{
			name:  "claude sonnet is 200k",
			model: "claude-sonnet-4-6-20260205",
			want:  rc.DefaultContextWindow,
		},
		{
			name:  "claude fable is always 1M",
			model: "claude-fable-5",
			want:  claude.ContextWindow1M,
		},
		{
			name:  "claude mythos is always 1M",
			model: "claude-mythos-5",
			want:  claude.ContextWindow1M,
		},
		{
			name:  "claude sonnet 5 is 1M as standard",
			model: "claude-sonnet-5",
			want:  claude.ContextWindow1M,
		},
		{
			name:  "claude with 1m suffix",
			model: "claude-opus-4-6[1m]",
			want:  claude.ContextWindow1M,
		},
		{
			name:  "claude with 1M uppercase",
			model: "claude-sonnet-4-6[1M]",
			want:  claude.ContextWindow1M,
		},
		{
			name:  "gemini model id",
			model: "gemini-3.1-pro-high",
			want:  agy.ContextWindowGemini,
		},
		{
			name:  "gemini display name",
			model: "Gemini 3 Pro (High)",
			want:  agy.ContextWindowGemini,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ModelContextWindow(tt.model)
			if got != tt.want {
				t.Errorf("ModelContextWindow(%q) = %d, want %d", tt.model, got, tt.want)
			}
		})
	}
}

func TestLatestSessionPct(t *testing.T) {
	// Set up a temp state dir.
	tmpDir := t.TempDir()
	state.SetDirForTest(tmpDir)
	t.Cleanup(func() { state.SetDirForTest("") })

	sessionID := "test-session-pct"

	t.Run("no stats file is unknown", func(t *testing.T) {
		got, known := LatestPct("nonexistent-session")
		if got != 0 || known {
			t.Errorf("LatestPct(nonexistent) = %d, %v, want 0, false",
				got, known)
		}
	})

	writeEntries := func(t *testing.T, id string, entries []entity.Stats) {
		t.Helper()
		path := filepath.Join(tmpDir, stats.FilePrefix+id+file.ExtJSONL)
		f, createErr := os.Create(path)
		if createErr != nil {
			t.Fatal(createErr)
		}
		for _, e := range entries {
			data, marshalErr := json.Marshal(e)
			if marshalErr != nil {
				t.Fatal(marshalErr)
			}
			if _, writeErr := f.Write(append(data, '\n')); writeErr != nil {
				t.Fatal(writeErr)
			}
		}
		if closeErr := f.Close(); closeErr != nil {
			t.Fatal(closeErr)
		}
	}

	t.Run("reads latest pct from stats JSONL", func(t *testing.T) {
		// Write two stats entries; the second should win.
		writeEntries(t, sessionID, []entity.Stats{
			{Tokens: 10_000, Pct: 5, Prompt: 1, Event: "silent"},
			{Tokens: 24_000, Pct: 12, Prompt: 2, Event: "silent"},
		})

		got, known := LatestPct(sessionID)
		if got != 12 || !known {
			t.Errorf("LatestPct(%q) = %d, %v, want 12, true",
				sessionID, got, known)
		}
	})

	t.Run("a line without tokens is unknown", func(t *testing.T) {
		id := sessionID + "-unknown"
		writeEntries(t, id, []entity.Stats{
			{Tokens: 24_000, Pct: 12, Prompt: 1, Event: "silent"},
			{Tokens: 0, Pct: 0, Prompt: 2, Event: "silent"},
		})

		got, known := LatestPct(id)
		if got != 0 || known {
			t.Errorf("LatestPct(%q) = %d, %v, want 0, false", id, got, known)
		}
	})

	t.Run("under 1% of the window is a known 0", func(t *testing.T) {
		id := sessionID + "-tiny"
		writeEntries(t, id, []entity.Stats{{
			Tokens: 5_000, Pct: 0, WindowSize: agy.ContextWindowGemini,
			Prompt: 1, Event: "silent",
		}})

		got, known := LatestPct(id)
		if got != 0 || !known {
			t.Errorf("LatestPct(%q) = %d, %v, want 0, true", id, got, known)
		}
	})
}

func TestUsagePct(t *testing.T) {
	tests := []struct {
		name   string
		tokens int
		window int
		want   int
	}{
		{name: "unknown tokens", tokens: 0, window: 200_000, want: 0},
		{name: "unknown window", tokens: 1_000, window: 0, want: 0},
		{name: "half", tokens: 100_000, window: 200_000, want: 50},
		{
			name:   "under 1% of a Gemini window",
			tokens: 5_000, window: agy.ContextWindowGemini, want: 0,
		},
		{
			name:   "clamped past a misdetected window",
			tokens: 487_000, window: 100_000, want: 100,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := UsagePct(tt.tokens, tt.window); got != tt.want {
				t.Errorf("UsagePct(%d, %d) = %d, want %d",
					tt.tokens, tt.window, got, tt.want)
			}
		})
	}
}

// TestFirstAndLastUsage verifies that the start reader returns the
// first request's size and the tail reader the latest one, both
// skipping non-assistant lines that mention usage fields.
func TestFirstAndLastUsage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "session"+file.ExtJSONL)
	jsonl := `{"type":"user","message":{"role":"user","content":"usage input_tokens"}}
{"type":"assistant","message":{"role":"assistant","model":"claude-sonnet-4-6","usage":{"input_tokens":4,"cache_creation_input_tokens":19996}}}
{"type":"assistant","message":{"role":"assistant","model":"claude-sonnet-4-6","usage":{"input_tokens":2,"cache_read_input_tokens":31998}}}
`
	if writeErr := os.WriteFile(path, []byte(jsonl), 0o600); writeErr != nil {
		t.Fatal(writeErr)
	}

	start, startErr := firstUsage(path)
	if startErr != nil || start != 20000 {
		t.Errorf("firstUsage() = %d, %v; want 20000, nil", start, startErr)
	}
	last, lastErr := ParseLastUsageAndModel(path)
	if lastErr != nil || last.Tokens != 32000 ||
		last.Model != "claude-sonnet-4-6" {
		t.Errorf("ParseLastUsageAndModel() = %+v, %v; want 32000", last, lastErr)
	}
}

// TestFindJSONLPathDoesNotMaterializeContext verifies that calling
// FindJSONLPath in a project that has not run "ctx init" does not
// silently create a phantom .context/ (or .context/state/) directory
// as a side effect of cache writeback.
//
// Provenance.Emit is intentionally unconditional, so it must be safe
// to call from any hook regardless of init state.
func TestFindJSONLPathDoesNotMaterializeContext(t *testing.T) {
	tmpDir := t.TempDir()
	t.Chdir(tmpDir)
	ctxPath := testctx.Declare(t, tmpDir)

	// Sanity: the .context/ dir does not exist yet.
	if _, statErr := os.Stat(ctxPath); !os.IsNotExist(statErr) {
		t.Fatalf("precondition: %s should not exist; statErr=%v",
			ctxPath, statErr)
	}

	path, err := FindJSONLPath("any-session-id")
	if err != nil {
		t.Fatalf("FindJSONLPath returned error: %v", err)
	}
	if path != "" {
		t.Errorf("FindJSONLPath returned %q, want empty (uninitialized project)",
			path)
	}

	// The .context/ directory must NOT have been materialized.
	if _, statErr := os.Stat(ctxPath); !os.IsNotExist(statErr) {
		t.Errorf("FindJSONLPath materialized %s in an uninitialized project; statErr=%v",
			ctxPath, statErr)
	}
}
