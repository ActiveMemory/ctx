//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package pass_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/ActiveMemory/ctx/internal/assets/read/lookup"
)

// fakeExecutorPath holds the compiled fake executor binary built once
// per test suite so every pass integration test stays hermetic and
// works identically on Windows and Unix.
var fakeExecutorPath string

const fakeExecGoMod = "module fakeexec\n\ngo 1.21\n"

const fakeExecMainSrc = `package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"time"
)

type markerRecord struct {
	Args []string ` + "`json:\"args\"`" + `
	Cwd  string   ` + "`json:\"cwd\"`" + `
	Runs []string ` + "`json:\"runs\"`" + `
}

func main() {
	cwd, cwdErr := os.Getwd()
	if cwdErr != nil {
		fmt.Fprintf(os.Stderr, "fake-exec getwd: %v\n", cwdErr)
		os.Exit(2)
	}

	dreamsDir := os.Getenv("FAKE_EXEC_DREAMS_DIR")
	if dreamsDir == "" {
		dreamsDir = filepath.Join(cwd, "dreams")
	}

	if marker := os.Getenv("FAKE_EXEC_MARKER"); marker != "" {
		runs, runsErr := runDirs(dreamsDir)
		if runsErr != nil {
			fmt.Fprintf(os.Stderr, "fake-exec list runs: %v\n", runsErr)
			os.Exit(2)
		}
		rec := markerRecord{
			Args: os.Args[1:],
			Cwd:  cwd,
			Runs: runs,
		}
		payload, marshalErr := json.Marshal(rec)
		if marshalErr != nil {
			fmt.Fprintf(os.Stderr, "fake-exec marshal marker: %v\n", marshalErr)
			os.Exit(2)
		}
		if wrErr := os.WriteFile(marker, payload, 0o600); wrErr != nil {
			fmt.Fprintf(os.Stderr, "fake-exec write marker: %v\n", wrErr)
			os.Exit(2)
		}
	}

	if touch := os.Getenv("FAKE_EXEC_TOUCH"); touch != "" {
		f, openErr := os.OpenFile(filepath.Join(cwd, touch),
			os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
		if openErr != nil {
			fmt.Fprintf(os.Stderr, "fake-exec touch: %v\n", openErr)
			os.Exit(2)
		}
		_, wrErr := f.WriteString("x")
		closeErr := f.Close()
		if wrErr != nil || closeErr != nil {
			fmt.Fprintf(os.Stderr, "fake-exec touch: %v %v\n", wrErr, closeErr)
			os.Exit(2)
		}
	}

	if proposals := os.Getenv("FAKE_EXEC_PROPOSALS"); proposals != "" {
		runDir, findErr := newestRunDir(filepath.Join(dreamsDir, "staging"))
		if findErr != nil {
			fmt.Fprintf(os.Stderr, "fake-exec find run dir: %v\n", findErr)
			os.Exit(2)
		}
		target := filepath.Join(runDir, "proposals.json")
		if wrErr := os.WriteFile(target, []byte(proposals), 0o600); wrErr != nil {
			fmt.Fprintf(os.Stderr, "fake-exec write proposals: %v\n", wrErr)
			os.Exit(2)
		}
	}

	if exitStr := os.Getenv("FAKE_EXEC_EXIT"); exitStr != "" {
		code, convErr := strconv.Atoi(exitStr)
		if convErr != nil {
			fmt.Fprintf(os.Stderr, "fake-exec parse exit code: %v\n", convErr)
			os.Exit(2)
		}
		if code != 0 {
			os.Exit(code)
		}
	}
}

func runDirs(dir string) ([]string, error) {
	entries, readErr := os.ReadDir(dir)
	if readErr != nil {
		return nil, readErr
	}
	names := []string{}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if _, parseErr := time.Parse("20060102T150405Z", e.Name()); parseErr == nil {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	return names, nil
}

func newestRunDir(dir string) (string, error) {
	names, readErr := runDirs(dir)
	if readErr != nil {
		return "", readErr
	}
	if len(names) == 0 {
		return "", fmt.Errorf("no timestamped run dir under %s", dir)
	}
	return filepath.Join(dir, names[len(names)-1]), nil
}
`

// buildFakeExecutor compiles the fake executor binary once into dir
// with GOWORK=off so workspace mode never interferes with the isolated
// temporary module.
func buildFakeExecutor(dir string) (string, error) {
	modPath := filepath.Join(dir, "go.mod")
	if wrErr := os.WriteFile(modPath, []byte(fakeExecGoMod), 0o600); wrErr != nil {
		return "", fmt.Errorf("write go.mod: %w", wrErr)
	}
	srcPath := filepath.Join(dir, "main.go")
	if wrErr := os.WriteFile(srcPath, []byte(fakeExecMainSrc), 0o600); wrErr != nil {
		return "", fmt.Errorf("write main.go: %w", wrErr)
	}

	var cmd *exec.Cmd
	var binName string
	if runtime.GOOS == "windows" {
		binName = "fake-exec.exe"
		cmd = exec.Command("go", "build", "-o", "fake-exec.exe", ".")
	} else {
		binName = "fake-exec"
		cmd = exec.Command("go", "build", "-o", "fake-exec", ".")
	}
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off", "CGO_ENABLED=0")
	if out, runErr := cmd.CombinedOutput(); runErr != nil {
		return "", fmt.Errorf("build fake executor: %w\n%s", runErr, string(out))
	}
	return filepath.Join(dir, binName), nil
}

// TestMain initializes the embedded text-asset lookup and compiles the
// hermetic fake executor binary once before running the suite.
func TestMain(m *testing.M) {
	lookup.Init()

	buildDir, mkErr := os.MkdirTemp("", "ctx-dream-fake-exec-*")
	if mkErr != nil {
		fmt.Fprintf(os.Stderr, "pass_test: create build dir: %v\n", mkErr)
		os.Exit(1)
	}
	binPath, buildErr := buildFakeExecutor(buildDir)
	if buildErr != nil {
		_ = os.RemoveAll(buildDir)
		fmt.Fprintf(os.Stderr, "pass_test: %v\n", buildErr)
		os.Exit(1)
	}
	fakeExecutorPath = binPath

	code := m.Run()
	_ = os.RemoveAll(buildDir)
	os.Exit(code)
}
