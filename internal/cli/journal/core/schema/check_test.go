//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package schema

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ActiveMemory/ctx/internal/config/parser"
	"github.com/ActiveMemory/ctx/internal/journal/schema"
)

// TestCheck_ScansSessionFilesOnly pins which files the schema check
// validates: every .jsonl session file under the root, nested ones
// included, but no sidechain transcript under subagents/ and no
// non-JSONL file.
func TestCheck_ScansSessionFilesOnly(t *testing.T) {
	root := t.TempDir()
	want := []string{
		filepath.Join(root, "s1.jsonl"),
		filepath.Join(root, "nested", "s2.jsonl"),
	}
	skipped := []string{
		filepath.Join(root, "s1", parser.DirSubagents, "agent-a.jsonl"),
		filepath.Join(root, "s1", "tool-results", "r.txt"),
	}
	for _, p := range append(append([]string{}, want...), skipped...) {
		if mkErr := os.MkdirAll(filepath.Dir(p), 0o750); mkErr != nil {
			t.Fatal(mkErr)
		}
		// One malformed line per file: the finding lists every
		// file the check opened.
		if wErr := os.WriteFile(p, []byte("x\n"), 0o600); wErr != nil {
			t.Fatal(wErr)
		}
	}

	c, checkErr := Check(CheckOpts{Dir: root})
	if checkErr != nil {
		t.Fatalf("Check: %v", checkErr)
	}
	if c.Meta.FilesScanned != len(want) {
		t.Errorf("FilesScanned = %d, want %d",
			c.Meta.FilesScanned, len(want))
	}
	var files map[string]bool
	for _, f := range c.Findings {
		if f.Type == schema.MalformedLine {
			files = f.Files
		}
	}
	if len(files) != len(want) {
		t.Errorf("malformed-line files = %v, want %v", files, want)
	}
	for _, p := range want {
		if !files[p] {
			t.Errorf("%s was not validated", p)
		}
	}
}
