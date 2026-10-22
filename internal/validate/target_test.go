//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package validate

import (
	"os"
	"path/filepath"
	"testing"

	errFs "github.com/ActiveMemory/ctx/internal/err/fs"
)

// TestManagedTarget verifies that a missing path is reported absent
// without an error, that a regular file (a hard link is one) is
// accepted, and that a directory or a symlink, dangling or not, is
// refused with the not-regular-file error.
func TestManagedTarget(t *testing.T) {
	regular := filepath.Join(t.TempDir(), "regular.md")
	if err := os.WriteFile(regular, []byte("# A\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		setup   func(path string) error
		exists  bool
		refused bool
	}{
		{"missing", func(string) error { return nil }, false, false},
		{"regular file", func(path string) error {
			return os.WriteFile(path, []byte("# B\n"), 0o600)
		}, true, false},
		{"hard link", func(path string) error {
			return os.Link(regular, path)
		}, true, false},
		{"directory", func(path string) error {
			return os.Mkdir(path, 0o750)
		}, false, true},
		{"symlink", func(path string) error {
			return os.Symlink(regular, path)
		}, false, true},
		{"dangling symlink", func(path string) error {
			return os.Symlink(filepath.Join(t.TempDir(), "absent.md"), path)
		}, false, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "AGENTS.md")
			if err := tt.setup(path); err != nil {
				t.Skipf("cannot create a %s here: %v", tt.name, err)
			}
			exists, err := ManagedTarget(path)
			if exists != tt.exists {
				t.Errorf("exists = %v, want %v", exists, tt.exists)
			}
			switch {
			case !tt.refused && err != nil:
				t.Errorf("unexpected error: %v", err)
			case tt.refused && (err == nil ||
				err.Error() != errFs.NotRegularFile(path).Error()):
				t.Errorf("error = %v, want the not-regular-file error", err)
			}
		})
	}
}
