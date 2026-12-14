//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package nudge

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ActiveMemory/ctx/internal/cli/system/core/state"
	"github.com/ActiveMemory/ctx/internal/config/hook"
	cfgSession "github.com/ActiveMemory/ctx/internal/config/session"
)

// TestPauseMarkerPath pins the pause marker inside the state
// directory for every session ID: pause, resume and the hooks all
// build the marker here, so a hostile ID cannot name another file.
func TestPauseMarkerPath(t *testing.T) {
	stateDir := filepath.Join(t.TempDir(), "state")
	state.SetDirForTest(stateDir)
	t.Cleanup(func() { state.SetDirForTest("") })

	const uuid = "3f2b8c1e-9d4a-4c7b-8e21-0a1b2c3d4e5f"
	unknown := hook.PrefixPauseMarker + cfgSession.IDUnknown
	tests := []struct {
		name string
		id   string
		want string
	}{
		{"uuid unchanged", uuid, hook.PrefixPauseMarker + uuid},
		{"opencode id unchanged", "ses_dd0794edaffedYFgsfK5SUu1nO",
			hook.PrefixPauseMarker + "ses_dd0794edaffedYFgsfK5SUu1nO"},
		{"traversal stripped", "../../x", hook.PrefixPauseMarker + "x"},
		{"empty after sanitize", "/..", unknown},
		{"empty", "", unknown},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, pathErr := PauseMarkerPath(tt.id)
			if pathErr != nil {
				t.Fatalf("PauseMarkerPath(%q): %v", tt.id, pathErr)
			}
			if want := filepath.Join(stateDir, tt.want); got != want {
				t.Errorf("PauseMarkerPath(%q) = %q, want %q",
					tt.id, got, want)
			}
		})
	}
}

// TestResumeKeepsFilesOutsideState runs Resume with a traversal ID
// and checks that the file the raw ID names survives.
func TestResumeKeepsFilesOutsideState(t *testing.T) {
	root := t.TempDir()
	stateDir := filepath.Join(root, "state")
	if mkErr := os.MkdirAll(stateDir, 0o750); mkErr != nil {
		t.Fatal(mkErr)
	}
	state.SetDirForTest(stateDir)
	t.Cleanup(func() { state.SetDirForTest("") })

	victim := filepath.Join(root, "x")
	if wErr := os.WriteFile(victim, []byte("keep"), 0o600); wErr != nil {
		t.Fatal(wErr)
	}
	if resumeErr := Resume("../../../x"); resumeErr != nil {
		t.Fatalf("Resume: %v", resumeErr)
	}
	if _, statErr := os.Stat(victim); statErr != nil {
		t.Errorf("file outside state removed: %v", statErr)
	}
}
