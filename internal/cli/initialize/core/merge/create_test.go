//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package merge

import (
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/config/marker"
	"github.com/ActiveMemory/ctx/internal/entity"
)

// TestOrCreateUnreadableFileKept verifies that an existing file
// that cannot be read is reported as an error and left untouched,
// not treated as absent and overwritten with the template.
func TestOrCreateUnreadableFileKept(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("permission semantics differ on windows")
	}
	if os.Geteuid() == 0 {
		t.Skip("root bypasses permission checks")
	}
	path := filepath.Join(t.TempDir(), "AGENTS.md")
	original := "# Team rules\n\nhand-written\n"
	if writeErr := os.WriteFile(
		path, []byte(original), 0o600,
	); writeErr != nil {
		t.Fatal(writeErr)
	}
	// Write-only: the read fails, a write would succeed.
	if chmodErr := os.Chmod(path, 0o200); chmodErr != nil {
		t.Fatal(chmodErr)
	}
	t.Cleanup(func() {
		if chmodErr := os.Chmod(path, 0o600); chmodErr != nil {
			t.Log(chmodErr)
		}
	})

	created, mergeErr := OrCreate(&cobra.Command{}, entity.MergeParams{
		Filename:    path,
		MarkerStart: marker.AgentsStart,
		MarkerEnd:   marker.AgentsEnd,
		TemplateContent: []byte(
			"# Project Context\n\n" + marker.AgentsStart +
				"\nctx block\n" + marker.AgentsEnd + "\n",
		),
		AutoMerge: true,
	})
	if mergeErr == nil || created {
		t.Fatalf(
			"OrCreate() = (%v, %v), want (false, read error)",
			created, mergeErr,
		)
	}

	if chmodErr := os.Chmod(path, 0o600); chmodErr != nil {
		t.Fatal(chmodErr)
	}
	got, readErr := os.ReadFile(path)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if string(got) != original {
		t.Errorf("unreadable file was overwritten: got %q", got)
	}
}

// crlf returns s with every LF line ending turned into CRLF.
func crlf(s string) string {
	return strings.ReplaceAll(s, "\n", "\r\n")
}

// TestOrCreateMergeSeams verifies where and how the ctx block joins an
// existing file: an H1-only file must not panic, the block and the
// blank lines around it take the line ending most of the file's lines
// use, whatever the template uses, and the merged file ends with
// exactly one line ending.
func TestOrCreateMergeSeams(t *testing.T) {
	block := marker.AgentsStart + "\nBODY\n" + marker.AgentsEnd
	tpl := "# Project Context\n\n" + block + "\n"
	tests := []struct {
		name     string
		existing string
		want     string
	}{
		{"H1 without newline", "# Project",
			"# Project\n\n" + block + "\n"},
		{"H1 with newline", "# Project\n",
			"# Project\n\n" + block + "\n"},
		{"H1 then text", "# Project\n\nText\n",
			"# Project\n\n" + block + "\n\nText\n"},
		{"CRLF H1 only", "# Project\r\n",
			crlf("# Project\n\n" + block + "\n")},
		{"CRLF H1 then text", "# Project\r\n\r\nText\r\n",
			crlf("# Project\n\n" + block + "\n\nText\n")},
		{"CRLF leading blank lines", "\r\n\r\nText\r\n",
			crlf(block + "\n\nText\n")},
		{"mostly CRLF", "# Project\n\r\nA\r\nB\r\n",
			crlf("# Project\n\n" + block + "\n\nA\nB\n")},
		{"mostly LF", "# Project\n\nA\nB\r\n",
			"# Project\n\n" + block + "\n\nA\nB\r\n"},
		{"empty", "", block + "\n"},
	}
	for _, tt := range tests {
		for _, template := range []string{tpl, crlf(tpl)} {
			t.Run(tt.name, func(t *testing.T) {
				t.Chdir(t.TempDir())
				name := "AGENTS.md"
				if err := os.WriteFile(
					name, []byte(tt.existing), 0o600,
				); err != nil {
					t.Fatal(err)
				}
				cmd := &cobra.Command{}
				cmd.SetOut(io.Discard)
				if _, err := OrCreate(cmd, entity.MergeParams{
					Filename:        name,
					MarkerStart:     marker.AgentsStart,
					MarkerEnd:       marker.AgentsEnd,
					TemplateContent: []byte(template),
					AutoMerge:       true,
				}); err != nil {
					t.Fatalf("OrCreate: %v", err)
				}
				got, readErr := os.ReadFile(name)
				if readErr != nil {
					t.Fatal(readErr)
				}
				if string(got) != tt.want {
					t.Errorf("merged = %q, want %q", got, tt.want)
				}
			})
		}
	}
}

// TestOrCreateRefresh verifies that a refreshed ctx block and the
// blank lines around it take the line ending most of the lines
// outside the old block use, whatever the template and the old block
// use, that the text outside the markers is kept, except the
// template's title an earlier ctx left above the block of a file with
// its own H1 above the title (outside fenced code), and that the
// original file is backed up to the backup
// directory as <name>.bak, with nothing written next to it.
func TestOrCreateRefresh(t *testing.T) {
	block := marker.AgentsStart + "\nBODY\n" + marker.AgentsEnd
	old := marker.AgentsStart + "\nOLD\n" + marker.AgentsEnd
	// An earlier ctx wrote its whole LF template into CRLF files:
	// more LF lines than the file's own CRLF ones.
	longOld := marker.AgentsStart + strings.Repeat("\nOLD", 20) + "\n" +
		marker.AgentsEnd
	title := "# Project Context"
	tpl := title + "\n\n" + block + "\n"
	tests := []struct {
		name     string
		existing string
		want     string
	}{
		{"LF file", "# P\n\n" + old + "\n\nText\n",
			"# P\n\n" + block + "\n\nText\n"},
		{"CRLF file", crlf("# P\n\n" + old + "\n\nText\n"),
			crlf("# P\n\n" + block + "\n\nText\n")},
		{"mostly CRLF, LF first line", "# P\n\r\n" + crlf(old) +
			"\r\n\r\nText\r\n",
			crlf("# P\n\n" + block + "\n\nText\n")},
		{"CRLF file with only the title and the block",
			crlf(title + "\n\n" + old + "\n"),
			crlf(title + "\n\n" + block + "\n")},
		{"CRLF file, LF title merged below the H1",
			"# P\r\n\r\n\n" + title + "\n\n" + longOld + "\n\nA\r\nB\r\n",
			crlf("# P\n\n" + block + "\n\nA\nB\n")},
		{"CRLF file, LF title appended",
			"# P\r\n\r\nText\r\n\n" + title + "\n\n" + longOld + "\n",
			crlf("# P\n\nText\n\n" + block + "\n")},
		{"CRLF H1-only file, LF title appended",
			"# P\r\n\n" + title + "\n\n" + longOld + "\n",
			crlf("# P\n\n" + block + "\n")},
		// The former setup writer appended the whole template, title
		// included, and the former init merge put it below the H1.
		{"title appended", "# P\n\nText\n\n" + title + "\n\n" + old + "\n",
			"# P\n\nText\n\n" + block + "\n"},
		{"title appended to a file without a final newline",
			"# P\n\nText\n" + title + "\n\n" + old + "\n",
			"# P\n\nText\n\n" + block + "\n"},
		{"title merged below the H1",
			"# P\n\n\n" + title + "\n\n" + old + "\n\nText\n",
			"# P\n\n" + block + "\n\nText\n"},
		{"CRLF title appended",
			crlf("# P\n\nText\n\n" + title + "\n\n" + old + "\n"),
			crlf("# P\n\nText\n\n" + block + "\n")},
		{"title opens the file", title + "\n\n" + old + "\n\nText\n",
			title + "\n\n" + block + "\n\nText\n"},
		{"title is the only H1", "Text\n\n" + title + "\n\n" + old + "\n",
			"Text\n\n" + title + "\n\n" + block + "\n"},
		{"comment above the H1",
			"<!-- lint -->\n# P\n\nText\n\n" + title + "\n\n" + old + "\n",
			"<!-- lint -->\n# P\n\nText\n\n" + block + "\n"},
		{"badge line above the H1",
			"[![CI](x.svg)](x)\n\n# P\n\n" + title + "\n\n" + old + "\n",
			"[![CI](x.svg)](x)\n\n# P\n\n" + block + "\n"},
		{"H1 only inside a fence above the title",
			"```\n# P\n```\n\n" + title + "\n\n" + old + "\n",
			"```\n# P\n```\n\n" + title + "\n\n" + block + "\n"},
		{"other heading above the block",
			"# P\n\n## Rules\n\n" + old + "\n",
			"# P\n\n## Rules\n\n" + block + "\n"},
	}
	for _, tt := range tests {
		for _, template := range []string{tpl, crlf(tpl)} {
			t.Run(tt.name, func(t *testing.T) {
				t.Chdir(t.TempDir())
				name := "AGENTS.md"
				if err := os.WriteFile(
					name, []byte(tt.existing), 0o600,
				); err != nil {
					t.Fatal(err)
				}
				backupDir := filepath.Join(".context", ".backup-init-run")
				cmd := &cobra.Command{}
				cmd.SetOut(io.Discard)
				if _, err := OrCreate(cmd, entity.MergeParams{
					Filename:        name,
					MarkerStart:     marker.AgentsStart,
					MarkerEnd:       marker.AgentsEnd,
					TemplateContent: []byte(template),
					Force:           true,
					BackupDir:       backupDir,
				}); err != nil {
					t.Fatalf("OrCreate: %v", err)
				}
				got, readErr := os.ReadFile(name)
				if readErr != nil {
					t.Fatal(readErr)
				}
				if string(got) != tt.want {
					t.Errorf("refreshed = %q, want %q", got, tt.want)
				}
				bak, bakErr := os.ReadFile(
					filepath.Join(backupDir, name+".bak"),
				)
				if bakErr != nil || string(bak) != tt.existing {
					t.Errorf("backup = %q (%v), want the original", bak, bakErr)
				}
				if baks, _ := filepath.Glob("*.bak"); len(baks) != 0 {
					t.Errorf("backup written next to the file: %v", baks)
				}
			})
		}
	}
}
