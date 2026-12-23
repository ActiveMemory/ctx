//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package daemon

import (
	"os"
	"os/exec"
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

// StartLogged sends the child's output to the log and its wait
// function reaps the child without reporting a non-zero exit.
func TestStartLogged(t *testing.T) {
	sh, lookErr := exec.LookPath("sh")
	if lookErr != nil {
		t.Skipf("no sh on PATH: %v", lookErr)
	}
	logPath := filepath.Join(t.TempDir(), "child.log")
	logFile, createErr := os.Create(logPath)
	if createErr != nil {
		t.Fatal(createErr)
	}
	pid, wait, startErr := StartLogged(
		sh, []string{"-c", "echo out; echo err 1>&2; exit 3"}, logFile,
	)
	if closeErr := logFile.Close(); closeErr != nil {
		t.Fatal(closeErr)
	}
	if startErr != nil {
		t.Fatalf("StartLogged: %v", startErr)
	}
	if pid <= 0 {
		t.Errorf("pid = %d", pid)
	}
	if waitErr := wait(); waitErr != nil {
		t.Errorf("wait reported the child's exit status: %v", waitErr)
	}
	data, readErr := os.ReadFile(logPath)
	if readErr != nil {
		t.Fatal(readErr)
	}
	for _, want := range []string{"out", "err"} {
		if !strings.Contains(string(data), want) {
			t.Errorf("log missing %q: %q", want, data)
		}
	}
}

func TestStartLogged_InvalidBinary(t *testing.T) {
	logFile, createErr := os.Create(filepath.Join(t.TempDir(), "l"))
	if createErr != nil {
		t.Fatal(createErr)
	}
	defer func() { _ = logFile.Close() }()
	if _, _, err := StartLogged(
		filepath.Join(t.TempDir(), "nope"), nil, logFile,
	); err == nil {
		t.Error("StartLogged started a missing binary")
	}
}
