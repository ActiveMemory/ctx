//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package mcp

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	mcpServer "github.com/ActiveMemory/ctx/internal/config/mcp/server"
)

func TestBinary_ResolvesPathEntryToAbsolute(t *testing.T) {
	binDir := t.TempDir()
	name := mcpServer.Command
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	fake := filepath.Join(binDir, name)
	if err := os.WriteFile(fake, []byte("fake"), 0o755); err != nil {
		t.Fatalf("seed fake ctx: %v", err)
	}
	t.Setenv("PATH", binDir)

	got := Binary()
	// filepath.Abs may canonicalize through symlinks (/var and
	// /private/var on macOS), so compare the resolved forms.
	gotResolved, _ := filepath.EvalSymlinks(got)
	wantResolved, _ := filepath.EvalSymlinks(fake)
	if gotResolved != wantResolved {
		t.Fatalf("Binary() = %q, want %q", got, fake)
	}
}

func TestBinary_FallsBackToRunningBinary(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	self, err := os.Executable()
	if err != nil {
		t.Skipf("os.Executable unavailable: %v", err)
	}
	if got := Binary(); got != self {
		t.Fatalf("Binary() = %q, want running binary %q", got, self)
	}
}
