//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package daemon

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const daemonHelperOutEnv = "CTX_DAEMON_TEST_OUT"

// TestStartInDirHelper is invoked as a detached child subprocess by
// TestStartInDir. When the trigger env var is unset it returns
// immediately.
func TestStartInDirHelper(t *testing.T) {
	outPath := os.Getenv(daemonHelperOutEnv)
	if outPath == "" {
		return
	}
	wd, wdErr := os.Getwd()
	if wdErr != nil {
		t.Fatal(wdErr)
	}
	if writeErr := os.WriteFile(outPath, []byte(wd), 0o600); writeErr != nil {
		t.Fatal(writeErr)
	}
}

func TestStartInDir(t *testing.T) {
	workDir := t.TempDir()
	outPath := filepath.Join(t.TempDir(), "cwd.txt")
	t.Setenv(daemonHelperOutEnv, outPath)

	pid, startErr := StartInDir(
		workDir, os.Args[0],
		[]string{"-test.run=^TestStartInDirHelper$"},
	)
	if startErr != nil {
		t.Fatalf("StartInDir() error = %v", startErr)
	}
	if pid <= 0 {
		t.Fatalf("StartInDir() pid = %d; want > 0", pid)
	}

	// Wait for the child to exit, not just for its output: Windows
	// keeps a running process's working directory open, so
	// t.TempDir cleanup could not remove workDir while it runs.
	child, findErr := os.FindProcess(pid)
	if findErr != nil {
		t.Fatalf("FindProcess(%d) error = %v", pid, findErr)
	}
	state, waitErr := child.Wait()
	if waitErr != nil {
		t.Fatalf("Wait() error = %v", waitErr)
	}
	if !state.Success() {
		t.Fatalf("detached helper exited with %v", state)
	}
	gotRaw, readErr := os.ReadFile(outPath)
	if readErr != nil {
		t.Fatalf("read helper output: %v", readErr)
	}

	wantDir, wantErr := filepath.EvalSymlinks(workDir)
	if wantErr != nil {
		wantDir = workDir
	}
	gotDir, gotErr := filepath.EvalSymlinks(strings.TrimSpace(string(gotRaw)))
	if gotErr != nil {
		gotDir = strings.TrimSpace(string(gotRaw))
	}
	if gotDir != wantDir {
		t.Errorf("child cwd = %q; want %q", gotDir, wantDir)
	}
}

func TestStartInDir_InvalidBinary(t *testing.T) {
	missingBin := filepath.Join(t.TempDir(), "no-such-binary")
	pid, startErr := StartInDir(t.TempDir(), missingBin, nil)
	if startErr == nil {
		t.Fatalf("StartInDir(missing binary) = pid %d, nil; want error", pid)
	}
	if pid != 0 {
		t.Errorf("StartInDir(missing binary) pid = %d; want 0", pid)
	}
}

func TestStartInDir_MissingDir(t *testing.T) {
	missingDir := filepath.Join(t.TempDir(), "no-such-dir")
	pid, startErr := StartInDir(
		missingDir, os.Args[0],
		[]string{"-test.run=^$"},
	)
	if startErr == nil {
		t.Fatalf("StartInDir(missing dir) = pid %d, nil; want error", pid)
	}
	if pid != 0 {
		t.Errorf("StartInDir(missing dir) pid = %d; want 0", pid)
	}
}
