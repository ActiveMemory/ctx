//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package importer

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	"github.com/ActiveMemory/ctx/internal/cli/journal/core/extract"
	"github.com/ActiveMemory/ctx/internal/config/dir"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	"github.com/ActiveMemory/ctx/internal/config/fs"
	"github.com/ActiveMemory/ctx/internal/journal/state"
	"github.com/ActiveMemory/ctx/internal/testutil/testctx"
)

// sandbox builds an empty project in a temp tree that is also the home
// directory, so session discovery stays inside it on every OS. It
// returns the project root and its journal directory.
func sandbox(t *testing.T) (root, journalDir string) {
	t.Helper()
	// Resolve symlinks (macOS /var -> /private/var) so the session's
	// project path matches the working directory.
	root, evalErr := filepath.EvalSymlinks(t.TempDir())
	if evalErr != nil {
		t.Fatal(evalErr)
	}
	testctx.Declare(t, root)
	for _, key := range []string{
		"USERPROFILE", "APPDATA", "LOCALAPPDATA", "CODEX_HOME", "COPILOT_HOME",
	} {
		t.Setenv(key, root)
	}

	ctxDir := filepath.Join(root, dir.Context)
	journalDir = filepath.Join(ctxDir, dir.Journal)
	for _, d := range []string{filepath.Join(ctxDir, dir.Sessions), journalDir} {
		if mkErr := os.MkdirAll(d, fs.PermExec); mkErr != nil {
			t.Fatal(mkErr)
		}
	}
	return root, journalDir
}

// renameFixture builds a project whose only session is a Markdown
// session already imported under another name, so an import plans
// exactly one rename. It returns the journal directory and the path
// of the existing entry.
func renameFixture(t *testing.T) (journalDir, oldPath string) {
	t.Helper()
	root, journalDir := sandbox(t)
	sessionDir := filepath.Join(root, dir.Context, dir.Sessions)
	writeFile(t, filepath.Join(sessionDir, "notes.md"),
		"# Session: 2026-01-15 - Fix login\n\n## What Was Done\n- Fixed it\n")
	oldPath = filepath.Join(journalDir, "2026-01-15-old-name-notes.md")
	writeFile(t, oldPath, "---\nsession_id: \"notes\"\n---\n\n# old\n")
	return journalDir, oldPath
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), fs.PermFile); err != nil {
		t.Fatal(err)
	}
}

// runImport executes the import command with args and returns its
// combined output.
func runImport(t *testing.T, args ...string) string {
	t.Helper()
	c := Cmd()
	var out bytes.Buffer
	c.SetOut(&out)
	c.SetErr(&out)
	c.SetArgs(args)
	if execErr := c.Execute(); execErr != nil {
		t.Fatalf("import %v: %v\n%s", args, execErr, out.String())
	}
	return out.String()
}

func TestRun_DryRunReportsRenamesWithoutApplyingThem(t *testing.T) {
	journalDir, oldPath := renameFixture(t)

	out := runImport(t, "--all", "--dry-run")

	entries, readErr := os.ReadDir(journalDir)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if len(entries) != 1 || entries[0].Name() != filepath.Base(oldPath) {
		var names []string
		for _, e := range entries {
			names = append(names, e.Name())
		}
		t.Errorf("journal after --dry-run = %v, want only %s",
			names, filepath.Base(oldPath))
	}
	want := fmt.Sprintf(
		desc.Text(text.DescKeyWriteJournalImportPartRename), 1,
	)
	if !strings.Contains(out, want) {
		t.Errorf("dry-run output %q does not report %q", out, want)
	}
}

func TestRun_ImportAppliesRenames(t *testing.T) {
	journalDir, oldPath := renameFixture(t)

	out := runImport(t, "--all", "--yes")

	if _, statErr := os.Stat(oldPath); !os.IsNotExist(statErr) {
		t.Errorf("old entry %s still present (stat: %v)", oldPath, statErr)
	}
	matches, globErr := filepath.Glob(
		filepath.Join(journalDir, "*-fix-login-notes.md"),
	)
	if globErr != nil {
		t.Fatal(globErr)
	}
	if len(matches) != 1 {
		t.Errorf("renamed entries = %v, want one *-fix-login-notes.md", matches)
	}
	want := fmt.Sprintf(desc.Text(text.DescKeyWriteJournalSourceRenamed), 1)
	if !strings.Contains(out, want) {
		t.Errorf("import output %q does not report %q", out, want)
	}
}

func TestRun_DeclinedPromptLeavesRenamesUnapplied(t *testing.T) {
	journalDir, oldPath := renameFixture(t)
	// A second session whose entry exists under its planned name makes
	// --regenerate ask for confirmation.
	sessionDir := filepath.Join(filepath.Dir(journalDir), dir.Sessions)
	writeFile(t, filepath.Join(sessionDir, "other.md"),
		"# Session: 2026-01-15 - Other work\n\n## What Was Done\n- More\n")
	runImport(t, "--all", "--yes")
	// Move the renamed entry back so the next import plans the rename
	// again.
	renamed := filepath.Join(journalDir, "*-fix-login-notes.md")
	matches, globErr := filepath.Glob(renamed)
	if globErr != nil || len(matches) != 1 {
		t.Fatalf("setup import: %v, %v", matches, globErr)
	}
	if mvErr := os.Rename(matches[0], oldPath); mvErr != nil {
		t.Fatal(mvErr)
	}

	answer := filepath.Join(t.TempDir(), "answer")
	writeFile(t, answer, "n\n")
	stdin, openErr := os.Open(answer)
	if openErr != nil {
		t.Fatal(openErr)
	}
	origStdin := os.Stdin
	os.Stdin = stdin
	t.Cleanup(func() {
		os.Stdin = origStdin
		if closeErr := stdin.Close(); closeErr != nil {
			t.Log(closeErr)
		}
	})

	out := runImport(t, "--all", "--regenerate")

	if _, statErr := os.Stat(oldPath); statErr != nil {
		t.Errorf("declined import renamed %s: %v", oldPath, statErr)
	}
	matches, globErr = filepath.Glob(renamed)
	if globErr != nil {
		t.Fatal(globErr)
	}
	if len(matches) != 0 {
		t.Errorf("declined import created %v", matches)
	}
	want := fmt.Sprintf(
		desc.Text(text.DescKeyWriteJournalImportPartRename), 1,
	)
	if !strings.Contains(out, want) {
		t.Errorf("prompt summary %q does not report %q", out, want)
	}
}

// TestRun_RenameKeepsEntryContent renames entries that ctx must not
// rewrite: the renamed file keeps its frontmatter and body byte for
// byte, and the dry run counts the entry once, as a skip.
func TestRun_RenameKeepsEntryContent(t *testing.T) {
	tests := []struct {
		name    string
		lock    string
		skipKey string
	}{
		{"locked", "locked: true\n", text.DescKeyWriteJournalImportPartSkipLock},
		{"enriched and edited", "", text.DescKeyWriteJournalImportPartSkip},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			journalDir, oldPath := renameFixture(t)
			content := "---\nsession_id: \"notes\"\n" + tt.lock +
				"topics: [probe-topic]\n---\n\n# old\n\nHAND EDIT\n"
			writeFile(t, oldPath, content)

			out := runImport(t, "--all", "--dry-run")
			for _, key := range []string{
				text.DescKeyWriteJournalImportPartRename, tt.skipKey,
			} {
				if want := fmt.Sprintf(desc.Text(key), 1); !strings.Contains(
					out, want,
				) {
					t.Errorf("dry-run output %q does not report %q", out, want)
				}
			}
			newPart := fmt.Sprintf(
				desc.Text(text.DescKeyWriteJournalImportPartNew), 1,
			)
			if strings.Contains(out, newPart) {
				t.Errorf("dry-run output %q reports %q", out, newPart)
			}

			runImport(t, "--all", "--yes")

			matches, globErr := filepath.Glob(
				filepath.Join(journalDir, "*-fix-login-notes.md"),
			)
			if globErr != nil || len(matches) != 1 {
				t.Fatalf("renamed entries = %v (%v), want one", matches, globErr)
			}
			got, readErr := os.ReadFile(matches[0])
			if readErr != nil {
				t.Fatal(readErr)
			}
			if string(got) != content {
				t.Errorf("renamed entry =\n%s\nwant\n%s", got, content)
			}
		})
	}
}

// TestRun_RenameKeepsAnotherEntry imports a session whose entry would
// be renamed onto a name that another session's entry holds: both
// files keep their content, and no rename is reported.
func TestRun_RenameKeepsAnotherEntry(t *testing.T) {
	journalDir, oldPath := renameFixture(t)
	// The first import renames the fixture entry, which gives the name
	// the next import plans the rename onto.
	runImport(t, "--all", "--yes")
	matches, globErr := filepath.Glob(
		filepath.Join(journalDir, "*-fix-login-notes.md"),
	)
	if globErr != nil || len(matches) != 1 {
		t.Fatalf("setup import: %v, %v", matches, globErr)
	}
	target := matches[0]
	// Another session's entry takes that name, and the session's own
	// entry is back under the old name.
	other := "---\nsession_id: \"other\"\n---\n\n# other\n\nOTHER BODY\n"
	own := "---\nsession_id: \"notes\"\n---\n\n# old\n"
	writeFile(t, target, other)
	writeFile(t, oldPath, own)

	for _, args := range [][]string{
		{"--all", "--dry-run"}, {"--all", "--yes"},
	} {
		out := runImport(t, args...)

		for path, want := range map[string]string{target: other, oldPath: own} {
			got, readErr := os.ReadFile(path)
			if readErr != nil {
				t.Fatal(readErr)
			}
			if string(got) != want {
				t.Errorf("import %v: %s =\n%s\nwant\n%s", args, path, got, want)
			}
		}
		for _, key := range []string{
			text.DescKeyWriteJournalImportPartRename,
			text.DescKeyWriteJournalSourceRenamed,
		} {
			if rename := fmt.Sprintf(desc.Text(key), 1); strings.Contains(
				out, rename,
			) {
				t.Errorf("import %v output %q reports %q", args, out, rename)
			}
		}
	}
}

// writeClaudeSession writes a Claude Code transcript under the sandbox
// home: n messages that alternate user and assistant, the first one
// being prompt.
func writeClaudeSession(t *testing.T, root, id, prompt string, n int) {
	t.Helper()
	cwd, mErr := json.Marshal(root)
	if mErr != nil {
		t.Fatal(mErr)
	}
	start := time.Date(2026, 1, 15, 10, 30, 0, 0, time.UTC)
	var sb strings.Builder
	for i := 0; i < n; i++ {
		role, msg := "user", fmt.Sprintf("message %d", i)
		if i%2 == 1 {
			role = "assistant"
		}
		if i == 0 {
			msg = prompt
		}
		ts := start.Add(time.Duration(i) * time.Second).Format(time.RFC3339)
		fmt.Fprintf(&sb, `{"uuid":"m%d","sessionId":%q,"type":%q,`+
			`"timestamp":%q,"cwd":%s,"version":"2.1.0","message":`+
			`{"role":%q,"content":[{"type":"text","text":%q}]}}`+"\n",
			i, id, role, ts, cwd, role, msg)
	}
	projDir := filepath.Join(root, dir.Claude, dir.Projects, "proj")
	if mkErr := os.MkdirAll(projDir, fs.PermExec); mkErr != nil {
		t.Fatal(mkErr)
	}
	writeFile(t, filepath.Join(projDir, id+".jsonl"), sb.String())
}

// TestRun_NameHeldByEarlierImport imports a session whose file name is
// held by the entry of a session imported earlier: the two IDs share
// their short ID and the first prompt. The entry keeps its content
// when the second session arrives and when it grows, and the second
// session gets an entry of its own, named with its full ID.
func TestRun_NameHeldByEarlierImport(t *testing.T) {
	root, journalDir := sandbox(t)
	const first = "c0ffee12-0000-4000-8000-000000000001"
	const second = "c0ffee12-0000-4000-8000-000000000002"
	writeClaudeSession(t, root, first, "Same name", 3)
	runImport(t, "--all", "--yes")
	entries, globErr := filepath.Glob(
		filepath.Join(journalDir, "*-same-name-c0ffee12.md"),
	)
	if globErr != nil || len(entries) != 1 {
		t.Fatalf("first import wrote %v (%v)", entries, globErr)
	}
	want, readErr := os.ReadFile(entries[0])
	if readErr != nil {
		t.Fatal(readErr)
	}

	// The first transcript is gone, so the first session is in no later
	// batch and only its entry holds the name. The second session
	// arrives with 3 messages, then grows to 5.
	if rmErr := os.Remove(filepath.Join(
		root, dir.Claude, dir.Projects, "proj", first+".jsonl",
	)); rmErr != nil {
		t.Fatal(rmErr)
	}
	for _, n := range []int{3, 5} {
		writeClaudeSession(t, root, second, "Same name", n)
		runImport(t, "--all", "--yes")

		got, gotErr := os.ReadFile(entries[0])
		if gotErr != nil {
			t.Fatal(gotErr)
		}
		if string(got) != string(want) {
			t.Errorf("entry after the other session's %d messages =\n%s\nwant\n%s",
				n, got, want)
		}
		own, ownErr := filepath.Glob(
			filepath.Join(journalDir, "*-same-name-"+second+".md"),
		)
		if ownErr != nil || len(own) != 1 {
			t.Errorf("the other session (%d messages) has entries %v (%v), "+
				"want one named with its full ID", n, own, ownErr)
		}
	}
}

// TestRun_RenameMovesPartState renames an unchanged two-part entry:
// the state of every part, not only the first, follows its file, and
// its render hash matches the body after the nav-link rewrite, so a
// later growth sweep still proves the parts are ctx's own and
// completes them.
func TestRun_RenameMovesPartState(t *testing.T) {
	root, journalDir := sandbox(t)
	const id = "c0ffee12-0000-4000-8000-000000000001"
	writeClaudeSession(t, root, id, "Old name", 201)
	runImport(t, "--all", "--yes")

	oldBase, globErr := filepath.Glob(
		filepath.Join(journalDir, "*-old-name-c0ffee12.md"),
	)
	if globErr != nil || len(oldBase) != 1 {
		t.Fatalf("first import wrote %v (%v)", oldBase, globErr)
	}
	// An enriched title changes the slug; the transcript stays as is.
	data, readErr := os.ReadFile(oldBase[0])
	if readErr != nil {
		t.Fatal(readErr)
	}
	writeFile(t, oldBase[0], strings.Replace(
		string(data), "---\n", "---\ntitle: \"Fix login\"\n", 1,
	))
	oldPart2 := strings.TrimSuffix(
		filepath.Base(oldBase[0]), ".md",
	) + "-p2.md"

	runImport(t, "--all", "--yes")

	newPart2, globErr := filepath.Glob(
		filepath.Join(journalDir, "*-fix-login-c0ffee12-p2.md"),
	)
	if globErr != nil || len(newPart2) != 1 {
		t.Fatalf("renamed part 2 = %v (%v), want one", newPart2, globErr)
	}
	st, loadErr := state.Load(journalDir)
	if loadErr != nil {
		t.Fatal(loadErr)
	}
	newPart1 := strings.TrimSuffix(newPart2[0], "-p2.md") + ".md"
	for _, p := range []string{newPart1, newPart2[0]} {
		body, bodyErr := os.ReadFile(p)
		if bodyErr != nil {
			t.Fatal(bodyErr)
		}
		want := state.HashRender(extract.StripFrontmatter(string(body)))
		if got := st.RenderHash(filepath.Base(p)); got != want {
			t.Errorf("render hash of %s = %q, want %q (its body)", p, got, want)
		}
	}
	if st.RenderHash(oldPart2) != "" {
		t.Errorf("render hash left under the old name %s", oldPart2)
	}

	// The session grows: both parts are completed, not left as edited.
	writeClaudeSession(t, root, id, "Old name", 205)
	out := runImport(t, "--all", "--yes")
	if edited := desc.Text(text.DescKeyLabelReasonEdited); strings.Contains(
		out, edited,
	) {
		t.Errorf("growth import output %q reports %q", out, edited)
	}
	grown, grownErr := os.ReadFile(newPart2[0])
	if grownErr != nil {
		t.Fatal(grownErr)
	}
	if !strings.Contains(string(grown), "message 204") {
		t.Errorf("part 2 after growth lacks message 204:\n%s", grown)
	}
}

// TestRun_RenameKeepsMultiPartContent renames a locked two-part entry:
// each part keeps its frontmatter and body, except that the links
// between the parts follow the new file name.
func TestRun_RenameKeepsMultiPartContent(t *testing.T) {
	root, journalDir := sandbox(t)
	const id = "c0ffee12-0000-4000-8000-000000000001"
	writeClaudeSession(t, root, id, "Old name", 201)
	runImport(t, "--all", "--yes")

	part1, globErr := filepath.Glob(
		filepath.Join(journalDir, "*-old-name-c0ffee12.md"),
	)
	if globErr != nil || len(part1) != 1 {
		t.Fatalf("first import wrote %v (%v)", part1, globErr)
	}
	oldBase := strings.TrimSuffix(filepath.Base(part1[0]), ".md")
	data, readErr := os.ReadFile(part1[0])
	if readErr != nil {
		t.Fatal(readErr)
	}
	content1 := strings.Replace(string(data), "---\n",
		"---\ntitle: \"Fix login\"\nlocked: true\n", 1) + "\nHAND EDIT\n"
	writeFile(t, part1[0], content1)
	data, readErr = os.ReadFile(filepath.Join(journalDir, oldBase+"-p2.md"))
	if readErr != nil {
		t.Fatal(readErr)
	}
	content2 := string(data)
	if !strings.Contains(content2, oldBase+".md") {
		t.Fatalf("part 2 does not link to part 1:\n%s", content2)
	}

	runImport(t, "--all", "--yes")

	newBase := strings.Replace(oldBase, "old-name", "fix-login", 1)
	for name, want := range map[string]string{
		newBase + ".md":    strings.ReplaceAll(content1, oldBase, newBase),
		newBase + "-p2.md": strings.ReplaceAll(content2, oldBase, newBase),
	} {
		got, gotErr := os.ReadFile(filepath.Join(journalDir, name))
		if gotErr != nil {
			t.Fatal(gotErr)
		}
		if string(got) != want {
			t.Errorf("renamed %s =\n%s\nwant\n%s", name, got, want)
		}
	}
}
