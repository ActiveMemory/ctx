//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package nudge

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ActiveMemory/ctx/internal/cli/system/core/state"
	cfgCtx "github.com/ActiveMemory/ctx/internal/config/ctx"
	"github.com/ActiveMemory/ctx/internal/config/event"
	"github.com/ActiveMemory/ctx/internal/config/stats"
	"github.com/ActiveMemory/ctx/internal/rc"
	"github.com/ActiveMemory/ctx/internal/testutil/testctx"
)

func TestEvaluateTrigger(t *testing.T) {
	tests := []struct {
		name            string
		pct             int
		checkpointFired bool
		wantEvent       string
		wantCheckpoint  bool
		wantWindow      bool
	}{
		{
			name:      "pct 0 no nudge",
			pct:       0,
			wantEvent: event.Silent,
		},
		{
			name:      "pct 30 no nudge",
			pct:       30,
			wantEvent: event.Silent,
		},
		{
			name:      "pct 59 no nudge",
			pct:       59,
			wantEvent: event.Silent,
		},
		{
			name:           "pct 60 fires checkpoint",
			pct:            60,
			wantEvent:      event.Checkpoint,
			wantCheckpoint: true,
		},
		{
			name:           "pct 75 fires checkpoint",
			pct:            75,
			wantEvent:      event.Checkpoint,
			wantCheckpoint: true,
		},
		{
			name:            "pct 65 checkpoint already fired is silent",
			pct:             65,
			checkpointFired: true,
			wantEvent:       event.Silent,
		},
		{
			name:            "pct 89 checkpoint already fired is silent",
			pct:             89,
			checkpointFired: true,
			wantEvent:       event.Silent,
		},
		{
			name:       "pct 90 fires window warning",
			pct:        90,
			wantEvent:  event.WindowWarning,
			wantWindow: true,
		},
		{
			name:       "pct 95 fires window warning",
			pct:        95,
			wantEvent:  event.WindowWarning,
			wantWindow: true,
		},
		{
			name:       "pct 100 fires window warning",
			pct:        100,
			wantEvent:  event.WindowWarning,
			wantWindow: true,
		},
		{
			name:            "pct 90 with checkpoint fired still fires window",
			pct:             90,
			checkpointFired: true,
			wantEvent:       event.WindowWarning,
			wantWindow:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := EvaluateTrigger(tt.pct, tt.checkpointFired)
			if got.Event != tt.wantEvent {
				t.Errorf("Event = %q, want %q", got.Event, tt.wantEvent)
			}
			if got.Checkpoint != tt.wantCheckpoint {
				t.Errorf("Checkpoint = %v, want %v",
					got.Checkpoint, tt.wantCheckpoint)
			}
			if got.Window != tt.wantWindow {
				t.Errorf("Window = %v, want %v", got.Window, tt.wantWindow)
			}
		})
	}
}

// TestEmitEoCCWarning_FiresOncePerClimb verifies the EoCC box wording
// and that the guard suppresses a second box until a re-arm.
func TestEmitEoCCWarning_FiresOncePerClimb(t *testing.T) {
	tmpDir := t.TempDir()
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = os.Chdir(origDir)
		rc.Reset()
	})

	ctxDir := filepath.Join(tmpDir, ".context")
	for _, sub := range []string{"state", "logs"} {
		if err := os.MkdirAll(filepath.Join(ctxDir, sub), 0o750); err != nil {
			t.Fatal(err)
		}
	}
	state.SetDirForTest(filepath.Join(ctxDir, "state"))
	t.Cleanup(func() { state.SetDirForTest("") })
	testctx.Declare(t, tmpDir)
	rc.Reset()

	logFile := filepath.Join(ctxDir, "logs", "check-context-size.log")
	box, emitErr := EmitEoCCWarning(logFile, "sess-eocc", 5, 32000, 30000)
	if emitErr != nil {
		t.Fatalf("EmitEoCCWarning() first call error = %v", emitErr)
	}
	if !strings.Contains(box, "EoCC Compaction Threshold") {
		t.Errorf("expected EoCC box title in %q", box)
	}
	if !strings.Contains(box, "ctx handover write") {
		t.Errorf("expected handover instruction in %q", box)
	}
	if !strings.Contains(box, "/ctx-remember") {
		t.Errorf("expected the fresh-session resume step in %q", box)
	}

	// A second call in the same climb is suppressed by the guard.
	secondBox, secondErr := EmitEoCCWarning(logFile, "sess-eocc", 6, 35000, 30000)
	if secondErr != nil {
		t.Fatalf("EmitEoCCWarning() second call error = %v", secondErr)
	}
	if secondBox != "" {
		t.Errorf("expected empty box on second call, got %q", secondBox)
	}
}

// TestRearmEoCC verifies that RearmEoCC clears the guard so the nudge
// fires again on the next climb, and is a no-op without a guard.
func TestRearmEoCC(t *testing.T) {
	tmpDir := t.TempDir()
	ctxDir := testctx.Declare(t, tmpDir)
	stateDir := filepath.Join(ctxDir, "state")
	if err := os.MkdirAll(stateDir, 0o750); err != nil {
		t.Fatal(err)
	}
	state.SetDirForTest(stateDir)
	t.Cleanup(func() { state.SetDirForTest("") })
	logFile := filepath.Join(ctxDir, "logs", "check-context-size.log")
	guard := filepath.Join(stateDir, stats.ContextSizeEoCCNudgedPrefix+"sess-rearm")

	// No guard yet: a no-op that leaves the first climb armed.
	RearmEoCC("sess-rearm")
	box, emitErr := EmitEoCCWarning(logFile, "sess-rearm", 1, 32000, 30000)
	if emitErr != nil || box == "" {
		t.Fatalf("first climb: got %q, %v; want the EoCC box", box, emitErr)
	}

	RearmEoCC("sess-rearm")
	if _, statErr := os.Stat(guard); !os.IsNotExist(statErr) {
		t.Errorf("RearmEoCC should remove the guard, stat: %v", statErr)
	}
	box, emitErr = EmitEoCCWarning(logFile, "sess-rearm", 3, 31000, 30000)
	if emitErr != nil || !strings.Contains(box, "EoCC Compaction Threshold") {
		t.Errorf("next climb: got %q, %v; want the EoCC box", box, emitErr)
	}
}

// TestEmitEoCCWarning_SkipsUnreachableThreshold verifies that a
// threshold at or below the session's first request is skipped,
// logged once and marked as fired, while a higher one still fires.
func TestEmitEoCCWarning_SkipsUnreachableThreshold(t *testing.T) {
	tmpDir := t.TempDir()
	ctxDir := testctx.Declare(t, tmpDir)
	stateDir := filepath.Join(ctxDir, "state")
	if err := os.MkdirAll(stateDir, 0o750); err != nil {
		t.Fatal(err)
	}
	for _, name := range cfgCtx.FilesRequired {
		path := filepath.Join(ctxDir, name)
		if err := os.WriteFile(path, nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	state.SetDirForTest(stateDir)
	t.Cleanup(func() { state.SetDirForTest("") })

	// First request 20000 tokens, latest 32000.
	transcript := filepath.Join(tmpDir, "session.jsonl")
	jsonl := `{"type":"assistant","message":{"role":"assistant","usage":{"input_tokens":4,"cache_creation_input_tokens":19996}}}
{"type":"assistant","message":{"role":"assistant","usage":{"input_tokens":2,"cache_read_input_tokens":31998}}}
`
	if err := os.WriteFile(transcript, []byte(jsonl), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, sid := range []string{"sess-low", "sess-high"} {
		cache := filepath.Join(stateDir, stats.JsonlPathCachePrefix+sid)
		if err := os.WriteFile(cache, []byte(transcript), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	logFile := filepath.Join(ctxDir, "logs", "check-context-size.log")

	box, emitErr := EmitEoCCWarning(logFile, "sess-low", 2, 32000, 4000)
	if emitErr != nil || box != "" {
		t.Fatalf("below start: got %q, %v; want skip", box, emitErr)
	}
	logData, readErr := os.ReadFile(logFile)
	if readErr != nil || !strings.Contains(string(logData), "eocc-skipped") {
		t.Errorf("expected eocc-skipped in log, got %q (%v)", logData, readErr)
	}
	nudged := filepath.Join(stateDir, stats.ContextSizeEoCCNudgedPrefix+"sess-low")
	if _, statErr := os.Stat(nudged); statErr != nil {
		t.Errorf("skip should mark the session as nudged: %v", statErr)
	}

	box, emitErr = EmitEoCCWarning(logFile, "sess-high", 2, 32000, 30000)
	if emitErr != nil || !strings.Contains(box, "EoCC Compaction Threshold") {
		t.Errorf("above start: got %q, %v; want the EoCC box", box, emitErr)
	}
}
