//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package io

import (
	"os"
	"path/filepath"
	"testing"
)

// TestSafeLockFile_HeldThenReleased checks that a second attempt on a
// held lock reports "held" without an error, that the lock file stays
// on disk after release, and that the path can be locked again.
func TestSafeLockFile_HeldThenReleased(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".lock")

	first, acquired, firstErr := SafeLockFile(path, 0o600)
	if firstErr != nil || !acquired {
		t.Fatalf("first SafeLockFile = %v, %v; want acquired", acquired, firstErr)
	}

	second, acquired, secondErr := SafeLockFile(path, 0o600)
	if secondErr != nil || acquired || second != nil {
		t.Fatalf("SafeLockFile while held = %v, %v, %v; want not acquired",
			second, acquired, secondErr)
	}

	if unlockErr := SafeReleaseLock(first); unlockErr != nil {
		t.Fatalf("SafeReleaseLock: %v", unlockErr)
	}
	if _, statErr := os.Stat(path); statErr != nil {
		t.Fatalf("lock file should stay after SafeReleaseLock: %v", statErr)
	}

	third, acquired, thirdErr := SafeLockFile(path, 0o600)
	if thirdErr != nil || !acquired {
		t.Fatalf("SafeLockFile after release = %v, %v; want acquired",
			acquired, thirdErr)
	}
	if unlockErr := SafeReleaseLock(third); unlockErr != nil {
		t.Fatalf("SafeReleaseLock: %v", unlockErr)
	}
}

// TestSafeLockFile_LeftoverFile checks that a lock file left behind by a
// killed holder does not block the next lock.
func TestSafeLockFile_LeftoverFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".lock")
	if seedErr := os.WriteFile(path, nil, 0o600); seedErr != nil {
		t.Fatalf("seed leftover lock file: %v", seedErr)
	}

	lock, acquired, lockErr := SafeLockFile(path, 0o600)
	if lockErr != nil || !acquired {
		t.Fatalf("SafeLockFile over leftover file = %v, %v; want acquired",
			acquired, lockErr)
	}
	if unlockErr := SafeReleaseLock(lock); unlockErr != nil {
		t.Fatalf("SafeReleaseLock: %v", unlockErr)
	}
}
