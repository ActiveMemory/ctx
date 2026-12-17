//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package index

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestBuildSession_WithSessionID(t *testing.T) {
	dir := t.TempDir()

	// File with session_id in frontmatter.
	content := "---\ndate: \"2026-01-15\"\n" +
		"session_id: \"abc12345-full-uuid\"\n" +
		"---\n\n# Test\n"
	fname := "2026-01-15-fix-auth-abc12345.md"
	writeErr := os.WriteFile(
		filepath.Join(dir, fname), []byte(content), 0600,
	)
	if writeErr != nil {
		t.Fatal(writeErr)
	}

	idx := Session(dir)

	if got, ok := idx["abc12345-full-uuid"]; !ok {
		t.Error("expected session_id key in index")
	} else if got != fname {
		t.Errorf(
			"index[session_id] = %q, want %q",
			got, fname,
		)
	}
}

func TestBuildSession_ShortIDFallback(t *testing.T) {
	dir := t.TempDir()

	// Legacy file without session_id (no frontmatter with session_id).
	content := "---\ndate: \"2026-01-15\"\n" +
		"---\n\n# old-slug\n"
	fname := "2026-01-15-old-slug-abc12345.md"
	writeErr := os.WriteFile(
		filepath.Join(dir, fname), []byte(content), 0600,
	)
	if writeErr != nil {
		t.Fatal(writeErr)
	}

	idx := Session(dir)

	if got, ok := idx["abc12345"]; !ok {
		t.Error("expected short ID key in index")
	} else if got != fname {
		t.Errorf(
			"index[shortID] = %q, want %q",
			got, fname,
		)
	}
}

func TestBuildSession_SkipsMultipartFiles(t *testing.T) {
	dir := t.TempDir()

	// Base file.
	base := "---\ndate: \"2026-01-15\"\n---\n\n# test\n"
	baseFile := "2026-01-15-test-slug-abc12345.md"
	writeErr := os.WriteFile(
		filepath.Join(dir, baseFile), []byte(base), 0600,
	)
	if writeErr != nil {
		t.Fatal(writeErr)
	}
	// Multipart file (-p2).
	part := "---\ndate: \"2026-01-15\"\n---\n\n# test part 2\n"
	partFile := "2026-01-15-test-slug-abc12345-p2.md"
	writeErr = os.WriteFile(
		filepath.Join(dir, partFile), []byte(part), 0600,
	)
	if writeErr != nil {
		t.Fatal(writeErr)
	}

	idx := Session(dir)

	// Should only have one entry for the short ID.
	if got, ok := idx["abc12345"]; !ok {
		t.Error("expected short ID key in index")
	} else if got != "2026-01-15-test-slug-abc12345.md" {
		t.Errorf("index[shortID] = %q, want base file", got)
	}
}

func TestBuildSession_EmptyDir(t *testing.T) {
	dir := t.TempDir()
	idx := Session(dir)
	if len(idx) != 0 {
		t.Errorf("expected empty index, got %d entries", len(idx))
	}
}

func TestBuildSession_NonexistentDir(t *testing.T) {
	idx := Session("/nonexistent/path/to/journal")
	if len(idx) != 0 {
		t.Errorf("expected empty index for nonexistent dir, got %d entries", len(idx))
	}
}

func TestLookupSessionFile(t *testing.T) {
	idx := map[string]string{
		"abc12345-full-uuid": "2026-01-15-fix-auth-abc12345.md",
		"def67890":           "2026-01-16-old-slug-def67890.md",
	}

	tests := []struct {
		name      string
		sessionID string
		want      string
	}{
		{"full ID match", "abc12345-full-uuid", "2026-01-15-fix-auth-abc12345.md"},
		{
			"short ID fallback",
			"def67890-some-longer-id",
			"2026-01-16-old-slug-def67890.md",
		},
		{"no match", "xxxxxxxx-unknown", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := LookupSessionFile(idx, tt.sessionID)
			if got != tt.want {
				t.Errorf("LookupSessionFile(%q) = %q, want %q", tt.sessionID, got, tt.want)
			}
		})
	}
}

func TestExtractSessionID(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    string
	}{
		{
			"with session_id",
			"---\ndate: \"2026-01-15\"\nsession_id: \"abc12345-uuid\"\n---\n\n# Test\n",
			"abc12345-uuid",
		},
		{
			"without session_id",
			"---\ndate: \"2026-01-15\"\n---\n\n# Test\n",
			"",
		},
		{
			"no frontmatter",
			"# Just a heading\nSome text\n",
			"",
		},
		{
			"unquoted session_id",
			"---\nsession_id: abc12345-uuid\n---\n\n# Test\n",
			"abc12345-uuid",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ExtractSessionID(tt.content)
			if got != tt.want {
				t.Errorf("ExtractSessionID() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestExtractFrontmatterField(t *testing.T) {
	content := "---\ndate: \"2026-01-15\"\n" +
		"title: \"Fix Auth Bug\"\n" +
		"session_id: \"abc-123\"\n---\n\n# Test\n"

	tests := []struct {
		field string
		want  string
	}{
		{"title", "Fix Auth Bug"},
		{"session_id", "abc-123"},
		{"date", "2026-01-15"},
		{"missing", ""},
	}
	for _, tt := range tests {
		t.Run(tt.field, func(t *testing.T) {
			got := ExtractFrontmatterField(content, tt.field)
			if got != tt.want {
				t.Errorf(
					"ExtractFrontmatterField(%q) = %q, want %q",
					tt.field, got, tt.want,
				)
			}
		})
	}
}

func TestRenameJournalFiles(t *testing.T) {
	dir := t.TempDir()

	// Create old base file.
	oldBase := "2026-01-15-old-slug-abc12345"
	if writeErr := os.WriteFile(
		filepath.Join(dir, oldBase+".md"),
		[]byte("# old content"),
		0600,
	); writeErr != nil {
		t.Fatal(writeErr)
	}

	newBase := "2026-01-15-fix-auth-abc12345"
	moved := RenameJournalFiles(dir, oldBase, newBase, 1)
	if !slices.Equal(moved, []bool{true}) {
		t.Errorf("moved = %v, want [true]", moved)
	}

	// Old file should not exist.
	if _, statErr := os.Stat(filepath.Join(dir, oldBase+".md")); statErr == nil {
		t.Error("old file should not exist after rename")
	}
	// New file should exist.
	if _, statErr := os.Stat(filepath.Join(dir, newBase+".md")); statErr != nil {
		t.Error("new file should exist after rename")
	}
}

func TestRenameJournalFiles_Multipart(t *testing.T) {
	dir := t.TempDir()

	oldBase := "2026-01-15-old-slug-abc12345"
	newBase := "2026-01-15-fix-auth-abc12345"

	// Create base and part files with nav links.
	baseContent := "# old\n[Next →](" + oldBase + "-p2.md)\n"
	p2Content := "# old p2\n[← Previous](" +
		oldBase + ".md)\n[Next →](" +
		oldBase + "-p3.md)\n"
	p3Content := "# old p3\n[← Previous](" + oldBase + "-p2.md)\n"

	for fname, content := range map[string]string{
		oldBase + ".md":    baseContent,
		oldBase + "-p2.md": p2Content,
		oldBase + "-p3.md": p3Content,
	} {
		writeErr := os.WriteFile(
			filepath.Join(dir, fname),
			[]byte(content), 0600,
		)
		if writeErr != nil {
			t.Fatal(writeErr)
		}
	}

	moved := RenameJournalFiles(dir, oldBase, newBase, 3)
	if !slices.Equal(moved, []bool{true, true, true}) {
		t.Errorf("moved = %v, want [true true true]", moved)
	}

	// Verify all old files are gone.
	for _, suffix := range []string{".md", "-p2.md", "-p3.md"} {
		if _, statErr := os.Stat(filepath.Join(dir, oldBase+suffix)); statErr == nil {
			t.Errorf("old file %s should not exist", oldBase+suffix)
		}
	}

	// Verify all new files exist.
	for _, suffix := range []string{".md", "-p2.md", "-p3.md"} {
		if _, statErr := os.Stat(filepath.Join(dir, newBase+suffix)); statErr != nil {
			t.Errorf("new file %s should exist", newBase+suffix)
		}
	}

	// Verify nav links were updated.
	data, readErr := os.ReadFile(filepath.Join(dir, newBase+"-p2.md"))
	if readErr != nil {
		t.Fatal(readErr)
	}
	content := string(data)
	if !strings.Contains(content, newBase+".md") {
		t.Error("p2 should link to new base file")
	}
	if !strings.Contains(content, newBase+"-p3.md") {
		t.Error("p2 should link to new p3 file")
	}
	if strings.Contains(content, oldBase) {
		t.Error("p2 should not contain old base name")
	}
}

func TestRenameJournalFiles_PartialFailureAndClamp(t *testing.T) {
	dir := t.TempDir()
	oldBase := "2026-01-15-old-slug-abc12345"
	newBase := "2026-01-15-fix-auth-abc12345"

	if err := os.WriteFile(
		filepath.Join(dir, oldBase+".md"),
		[]byte("[Next]("+oldBase+"-p2.md)\n"), 0o600,
	); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(
		filepath.Join(dir, oldBase+"-p2.md"),
		[]byte("[Prev]("+oldBase+".md)\n"), 0o600,
	); err != nil {
		t.Fatal(err)
	}
	// Block part 2 rename with a non-empty directory (fails even as root).
	blocker := filepath.Join(dir, newBase+"-p2.md")
	if err := os.Mkdir(blocker, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(
		filepath.Join(blocker, "keep"), []byte("x"), 0o600,
	); err != nil {
		t.Fatal(err)
	}

	moved := RenameJournalFiles(dir, oldBase, newBase, 2)
	if !slices.Equal(moved, []bool{true, false}) {
		t.Errorf("moved = %v, want [true false]", moved)
	}
	if _, err := os.Stat(filepath.Join(dir, oldBase+"-p2.md")); err != nil {
		t.Errorf("unmoved old part 2 missing: %v", err)
	}

	// numParts < 1 clamps to 1 and reports true when source is absent.
	if got := RenameJournalFiles(dir, "absent", "other", 0); !slices.Equal(
		got, []bool{true},
	) {
		t.Errorf("clamped moved = %v, want [true]", got)
	}
}

func TestUpdateMovedNavLinks_SkipsUnmovedTarget(t *testing.T) {
	dir := t.TempDir()
	foreign := "# foreign mentioning old-base\n"
	if err := os.WriteFile(
		filepath.Join(dir, "new-base.md"),
		[]byte("[Next](old-base-p2.md)\n"), 0o600,
	); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(
		filepath.Join(dir, "new-base-p2.md"), []byte(foreign), 0o600,
	); err != nil {
		t.Fatal(err)
	}

	updateMovedNavLinks(dir, "new-base", "old-base", []bool{true, false})

	gotP1, err := os.ReadFile(filepath.Join(dir, "new-base.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(gotP1), "new-base-p2.md") {
		t.Errorf("moved part 1 not updated: %q", string(gotP1))
	}
	gotP2, err := os.ReadFile(filepath.Join(dir, "new-base-p2.md"))
	if err != nil {
		t.Fatal(err)
	}
	if string(gotP2) != foreign {
		t.Errorf("unmoved part 2 modified: got %q, want %q",
			string(gotP2), foreign)
	}
}
