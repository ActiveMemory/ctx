//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package assets

import (
	"os"
	"strings"
	"testing"
	"time"

	execDaemon "github.com/ActiveMemory/ctx/internal/exec/daemon"
)

const (
	envStubMode = "CTX_TEST_SESSION_END_STUB"
	envStubArgs = "CTX_TEST_STUB_ARGS_FILE"
	envStubDone = "CTX_TEST_STUB_DONE_FILE"
)

// runSessionEndStub lets the test binary act as a `ctx` stub on PATH
// during TestSessionEndHooksDetach: in "launcher" mode it records its
// invocation and spawns a detached "child" process through
// execDaemon.Start (the same detach path coreJournal.StartImport
// uses); in "child" mode it sleeps long enough to catch any shell
// holding stdout/stderr pipes open and then writes a marker file.
func runSessionEndStub(mode string) int {
	switch mode {
	case "child":
		time.Sleep(1500 * time.Millisecond)
		if p := os.Getenv(envStubDone); p != "" {
			_ = os.WriteFile(p, []byte("done\n"), 0o600)
		}
		return 0
	case "launcher":
		cwd, _ := os.Getwd()
		if p := os.Getenv(envStubArgs); p != "" {
			line := strings.Join(os.Args[1:], " ") + "|" + cwd + "\n"
			_ = os.WriteFile(p, []byte(line), 0o600)
		}
		exe, exeErr := os.Executable()
		if exeErr != nil {
			return 2
		}
		if envErr := os.Setenv(envStubMode, "child"); envErr != nil {
			return 3
		}
		if _, startErr := execDaemon.Start(exe, []string{}); startErr != nil {
			return 4
		}
		return 0
	default:
		return 5
	}
}

func TestMain(m *testing.M) {
	if mode := os.Getenv(envStubMode); mode != "" {
		os.Exit(runSessionEndStub(mode))
	}
	// Cannot import lookup.Init() here (cycle: assets → lookup → assets).
	// The assets test suite does not exercise desc lookups directly, so
	// no YAML loading is needed. Tests that require desc lookups live in
	// their own packages with proper TestMain calls.
	os.Exit(m.Run())
}
