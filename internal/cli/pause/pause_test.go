//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package pause

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	cfgCtx "github.com/ActiveMemory/ctx/internal/config/ctx"
	"github.com/ActiveMemory/ctx/internal/config/dir"
	"github.com/ActiveMemory/ctx/internal/rc"
)

func setupStateDir(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	ctxDir := filepath.Join(root, dir.Context)
	if mkErr := os.MkdirAll(ctxDir, 0o750); mkErr != nil {
		t.Fatal(mkErr)
	}
	// Seed the required files so state.Dir() considers the project
	// initialized. Without these, state.Dir() returns
	// errCtx.ErrNotInitialized to prevent the cross-IDE hook leak
	// (see specs/state-dir-no-mkdir-when-uninitialized.md).
	for _, f := range cfgCtx.FilesRequired {
		if wrErr := os.WriteFile(
			filepath.Join(ctxDir, f), []byte("# stub"), 0o600,
		); wrErr != nil {
			t.Fatalf("seed required file %s: %v", f, wrErr)
		}
	}
	t.Chdir(root)
	rc.Reset()
	stateDir := filepath.Join(ctxDir, dir.State)
	if mkErr := os.MkdirAll(stateDir, 0o750); mkErr != nil {
		t.Fatal(mkErr)
	}
	return ctxDir
}

func TestCmd_WithSessionIDFlag(t *testing.T) {
	setupStateDir(t)

	cmd := Cmd()
	var buf bytes.Buffer
	cmd.SetOut(&buf)
	cmd.SetArgs([]string{"--session-id", "test-abc"})

	if runErr := cmd.Execute(); runErr != nil {
		t.Fatalf("unexpected error: %v", runErr)
	}

	got := buf.String()
	want := "paused for session test-abc"
	if !strings.Contains(got, want) {
		t.Errorf("output = %q, want it to contain %q", got, want)
	}
}

func TestCmd_DefaultsToEmptySessionID(t *testing.T) {
	setupStateDir(t)

	cmd := Cmd()
	var buf bytes.Buffer
	cmd.SetOut(&buf)
	cmd.SetArgs([]string{})

	if runErr := cmd.Execute(); runErr != nil {
		t.Fatalf("unexpected error: %v", runErr)
	}

	got := buf.String()
	want := "paused for session"
	if !strings.Contains(got, want) {
		t.Errorf("output = %q, want it to contain %q", got, want)
	}
}

func TestCmd_SanitizesSessionIDFlag(t *testing.T) {
	ctxDir := setupStateDir(t)
	cases := []struct {
		raw  string
		want string
	}{
		{"y/../../../escape2", "yescape2"},
		{"../..", "unknown"},
	}
	for _, tc := range cases {
		cmd := Cmd()
		var buf bytes.Buffer
		cmd.SetOut(&buf)
		cmd.SetArgs([]string{"--session-id", tc.raw})
		if runErr := cmd.Execute(); runErr != nil {
			t.Fatalf("pause(%q): %v", tc.raw, runErr)
		}
		if !strings.Contains(buf.String(), "paused for session "+tc.want) {
			t.Errorf("output(%q) = %q, want %q", tc.raw, buf.String(), tc.want)
		}
		marker := filepath.Join(ctxDir, dir.State, "ctx-paused-"+tc.want)
		if _, statErr := os.Stat(marker); statErr != nil {
			t.Errorf("expected marker %s: %v", marker, statErr)
		}
	}
}
