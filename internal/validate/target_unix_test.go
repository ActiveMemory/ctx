//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

//go:build unix

package validate

import (
	"path/filepath"
	"syscall"
	"testing"
)

// TestManagedTargetFIFO verifies that a named pipe is refused from
// its lstat mode alone, so ctx never opens it and blocks on the read.
func TestManagedTargetFIFO(t *testing.T) {
	path := filepath.Join(t.TempDir(), "AGENTS.md")
	if err := syscall.Mkfifo(path, 0o600); err != nil {
		t.Skipf("cannot create a FIFO here: %v", err)
	}
	exists, err := ManagedTarget(path)
	if exists || err == nil {
		t.Errorf(
			"ManagedTarget(FIFO) = (%v, %v), want (false, error)",
			exists, err,
		)
	}
}
