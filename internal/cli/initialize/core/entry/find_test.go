//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package entry

import "testing"

// TestFindInsertionPoint verifies the exact byte offset after an
// opening H1 and its blank lines, including an H1-only file with or
// without a trailing newline and a CRLF file, and that a file not
// opening with an H1 gets offset 0.
func TestFindInsertionPoint(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    int
	}{
		{"empty", "", 0},
		{"blank lines only", "\n\n", 0},
		{"H1 without newline", "# Project", 9},
		{"H1 with newline", "# Project\n", 10},
		{"H1 then blank lines", "# Project\n\n", 11},
		{"blank lines around H1", "\n# Project\n   \n", 15},
		{"H1 then text", "# Project\n\nText\n", 11},
		{"CRLF H1 then text", "# Project\r\n\r\nText\r\n", 13},
		{"H2 first", "## Sub\n\nText\n", 0},
		{"text first", "Text\n# Project\n", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FindInsertionPoint(tt.content)
			if got != tt.want {
				t.Errorf("FindInsertionPoint(%q) = %d, want %d",
					tt.content, got, tt.want)
			}
		})
	}
}
