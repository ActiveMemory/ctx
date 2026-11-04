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
