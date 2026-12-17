//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package io

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSafeWriteFileAtomic_CreatesNewFile(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "config.json")

	want := []byte(`{"key":"value"}`)
	if err := SafeWriteFileAtomic(target, want, 0o644); err != nil {
		t.Fatalf("SafeWriteFileAtomic: %v", err)
	}

	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("read back: %v", err)
	}
	if string(got) != string(want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSafeWriteFileAtomic_OverwritesExisting(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "config.json")

	if err := os.WriteFile(target, []byte("old"), 0o644); err != nil {
		t.Fatalf("seed: %v", err)
	}

	want := []byte("new")
	if err := SafeWriteFileAtomic(target, want, 0o644); err != nil {
		t.Fatalf("SafeWriteFileAtomic: %v", err)
	}

	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("read back: %v", err)
	}
	if string(got) != string(want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSafeWriteFileAtomic_LeavesNoTempFiles(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "config.json")

	if err := SafeWriteFileAtomic(target, []byte("data"), 0o644); err != nil {
		t.Fatalf("SafeWriteFileAtomic: %v", err)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("readdir: %v", err)
	}
	for _, e := range entries {
		if strings.Contains(e.Name(), ".tmp.") {
			t.Errorf("temp file leaked: %s", e.Name())
		}
	}
}

func TestSafeWriteFileAtomic_AppliesPerm(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "config.json")

	if err := SafeWriteFileAtomic(target, []byte("data"), 0o600); err != nil {
		t.Fatalf("SafeWriteFileAtomic: %v", err)
	}

	info, err := os.Stat(target)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Errorf("perm = %o, want 0600", got)
	}
}

func TestExistingPerm_FallbackForMissingFile(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "absent.json")
	if got := ExistingPerm(missing, 0o600); got != 0o600 {
		t.Errorf("ExistingPerm(missing) = %o, want fallback 0600", got)
	}
}

func TestExistingPerm_KeepsExistingMode(t *testing.T) {
	// A read-only file is the one non-default mode Windows reports
	// too (as 0444), so this runs on every platform.
	target := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(target, []byte("{}"), 0o600); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if err := os.Chmod(target, 0o400); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(target, 0o600) })
	info, err := os.Stat(target)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	// 0400 on Linux and macOS, 0444 on Windows; never the fallback.
	want := info.Mode().Perm()
	if got := ExistingPerm(target, 0o644); got != want {
		t.Errorf("ExistingPerm(existing) = %o, want %o", got, want)
	}
}

func TestSafeTryLockStale_TakesOverOnlyStaleLocks(t *testing.T) {
	lock := filepath.Join(t.TempDir(), "import.lock")
	if err := os.WriteFile(lock, nil, 0o600); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if ok, err := SafeTryLockStale(lock, 0o600, time.Hour); err != nil || ok {
		t.Fatalf("fresh lock: acquired=%v err=%v, want held", ok, err)
	}
	old := time.Now().Add(-2 * time.Hour)
	if err := os.Chtimes(lock, old, old); err != nil {
		t.Fatalf("chtimes: %v", err)
	}
	if ok, err := SafeTryLockStale(lock, 0o600, time.Hour); err != nil || !ok {
		t.Fatalf("stale lock: acquired=%v err=%v, want taken over", ok, err)
	}
	// The takeover leaves a fresh lock, which the next caller finds held.
	if ok, err := SafeTryLockStale(lock, 0o600, time.Hour); err != nil || ok {
		t.Fatalf("after takeover: acquired=%v err=%v, want held", ok, err)
	}
}

func TestSafeWriteNewFile_RefusesExisting(t *testing.T) {
	target := filepath.Join(t.TempDir(), "h.md")
	if err := SafeWriteNewFile(target, []byte("first"), 0o600); err != nil {
		t.Fatalf("create: %v", err)
	}
	err := SafeWriteNewFile(target, []byte("second"), 0o600)
	if !errors.Is(err, os.ErrExist) {
		t.Fatalf("want os.ErrExist; got %v", err)
	}
	got, readErr := os.ReadFile(target)
	if readErr != nil {
		t.Fatalf("read back: %v", readErr)
	}
	if string(got) != "first" {
		t.Errorf("existing file changed: %q", got)
	}
}
