//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package plan

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	srcFmt "github.com/ActiveMemory/ctx/internal/cli/journal/core/source/format"
	"github.com/ActiveMemory/ctx/internal/config/fs"
	"github.com/ActiveMemory/ctx/internal/entity"
	"github.com/ActiveMemory/ctx/internal/journal/state"
)

// session builds a minimal, non-empty session pointing at a real
// source transcript so growth detection can stat it.
func buildSession(t *testing.T, id, sourceFile string) *entity.Session {
	t.Helper()
	return &entity.Session{
		ID:           id,
		Tool:         "claude-code",
		Project:      "proj",
		SourceFile:   sourceFile,
		StartTime:    time.Date(2026, 1, 15, 10, 30, 0, 0, time.UTC),
		EndTime:      time.Date(2026, 1, 15, 11, 0, 0, 0, time.UTC),
		Duration:     30 * time.Minute,
		TurnCount:    1,
		FirstUserMsg: "Hello there",
		Messages: []entity.Message{
			{
				Role: "user", Text: "Hello there",
				Timestamp: time.Date(2026, 1, 15, 10, 30, 0, 0, time.UTC),
			},
		},
	}
}

// writeSource writes a transcript file and returns its path and stat.
func writeSource(t *testing.T, path, content string) (mtime, size int64) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), fs.PermFile); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	return info.ModTime().Unix(), info.Size()
}

func emptyIndex() map[string]string { return map[string]string{} }

func keepOpts() entity.ImportOpts {
	return entity.ImportOpts{All: true, KeepFrontmatter: true}
}

// planOnce runs Import and returns the single-part plan (sessions here
// have one message, so exactly one action).
func planOnce(
	s *entity.Session, journalDir string, st *state.State,
) entity.FileAction {
	p := Import(
		[]*entity.Session{s}, journalDir, emptyIndex(), st, keepOpts(), false,
	)
	return p.Actions[0]
}

func TestImport_NewSession(t *testing.T) {
	dir := t.TempDir()
	src := dir + "/sess-new.jsonl"
	writeSource(t, src, "line one\n")
	s := buildSession(t, "sess-new", src)

	st := &state.State{
		Version:  state.CurrentVersion,
		Entries:  map[string]state.File{},
		Sessions: map[string]state.Source{},
	}

	p := Import(
		[]*entity.Session{s}, dir, emptyIndex(), st, keepOpts(), false,
	)
	fa := p.Actions[0]
	if fa.Action != entity.ActionNew {
		t.Errorf("Action = %v, want ActionNew", fa.Action)
	}
	// Plan stashes the source observation so execute can commit it after
	// the write succeeds; it must NOT be committed to state at plan time
	// (a failed write would then strand the un-rendered growth).
	if _, ok := p.Sources["sess-new"]; !ok {
		t.Error("source observation should be stashed in the plan")
	}
	if _, ok := st.SessionSource("sess-new"); ok {
		t.Error("plan must not commit source stats to state; execute does")
	}
}

func TestImport_Unchanged(t *testing.T) {
	dir := t.TempDir()
	src := dir + "/sess-u.jsonl"
	mtime, size := writeSource(t, src, "line one\n")
	s := buildSession(t, "sess-u", src)

	// First: discover the output filename/path via a New plan.
	st := &state.State{
		Version:  state.CurrentVersion,
		Entries:  map[string]state.File{},
		Sessions: map[string]state.Source{},
	}
	fa := planOnce(s, dir, st)

	// Simulate the entry existing and the source already recorded.
	if err := os.WriteFile(fa.Path, []byte("body"), fs.PermFile); err != nil {
		t.Fatal(err)
	}
	st.Sessions["sess-u"] = state.Source{
		SourceFile: src, SourceMtime: mtime, SourceSize: size,
	}

	got := planOnce(s, dir, st)
	if got.Action != entity.ActionSkip {
		t.Errorf("Action = %v, want ActionSkip (unchanged)", got.Action)
	}
}

func TestImport_GrownCtxOwned(t *testing.T) {
	dir := t.TempDir()
	src := dir + "/sess-g.jsonl"
	mtime, size := writeSource(t, src, "line one\nline two\n")
	s := buildSession(t, "sess-g", src)

	st := &state.State{
		Version:  state.CurrentVersion,
		Entries:  map[string]state.File{},
		Sessions: map[string]state.Source{},
	}
	fa := planOnce(s, dir, st)

	// The file exists with a body ctx wrote (matching render hash), and
	// the recorded source stats are older than the current source.
	body := "the rendered body"
	if err := os.WriteFile(fa.Path, []byte(body), fs.PermFile); err != nil {
		t.Fatal(err)
	}
	st.Entries[fa.Filename] = state.File{
		Exported: "2026-01-15", RenderHash: state.HashRender(body),
	}
	st.Sessions["sess-g"] = state.Source{
		SourceFile: src, SourceMtime: mtime - 100, SourceSize: size - 5,
	}

	got := planOnce(s, dir, st)
	if got.Action != entity.ActionRegenerate {
		t.Errorf("Action = %v, want ActionRegenerate (grown, ctx-owned)",
			got.Action)
	}
}

func TestImport_GrownForeignEdit(t *testing.T) {
	dir := t.TempDir()
	src := dir + "/sess-f.jsonl"
	mtime, size := writeSource(t, src, "line one\nline two\n")
	s := buildSession(t, "sess-f", src)

	st := &state.State{
		Version:  state.CurrentVersion,
		Entries:  map[string]state.File{},
		Sessions: map[string]state.Source{},
	}
	fa := planOnce(s, dir, st)

	// The body on disk does NOT match the recorded hash: a human edited it.
	if err := os.WriteFile(
		fa.Path, []byte("HAND EDITED body"), fs.PermFile,
	); err != nil {
		t.Fatal(err)
	}
	st.Entries[fa.Filename] = state.File{
		Exported: "2026-01-15", RenderHash: state.HashRender("original body"),
	}
	st.Sessions["sess-f"] = state.Source{
		SourceFile: src, SourceMtime: mtime - 100, SourceSize: size - 5,
	}

	got := planOnce(s, dir, st)
	if got.Action != entity.ActionForeignEdit {
		t.Errorf("Action = %v, want ActionForeignEdit (grown, edited)",
			got.Action)
	}
}

func TestImport_GrownNoHashTreatedAsEdited(t *testing.T) {
	dir := t.TempDir()
	src := dir + "/sess-p.jsonl"
	mtime, size := writeSource(t, src, "line one\nline two\n")
	s := buildSession(t, "sess-p", src)

	st := &state.State{
		Version:  state.CurrentVersion,
		Entries:  map[string]state.File{},
		Sessions: map[string]state.Source{},
	}
	fa := planOnce(s, dir, st)

	// Existing file, but no recorded render hash (pre-v2 entry).
	if err := os.WriteFile(fa.Path, []byte("body"), fs.PermFile); err != nil {
		t.Fatal(err)
	}
	st.Entries[fa.Filename] = state.File{Exported: "2026-01-15"}
	st.Sessions["sess-p"] = state.Source{
		SourceFile: src, SourceMtime: mtime - 100, SourceSize: size - 5,
	}

	got := planOnce(s, dir, st)
	if got.Action != entity.ActionForeignEdit {
		t.Errorf("Action = %v, want ActionForeignEdit (no hash → treat edited)",
			got.Action)
	}
}

func TestImport_AdoptV1Session(t *testing.T) {
	dir := t.TempDir()
	src := dir + "/sess-a.jsonl"
	writeSource(t, src, "line one\n")
	s := buildSession(t, "sess-a", src)

	st := &state.State{
		Version:  state.CurrentVersion,
		Entries:  map[string]state.File{},
		Sessions: map[string]state.Source{},
	}
	fa := planOnce(s, dir, st)

	// File exists (imported under v1) but the session is untracked.
	if err := os.WriteFile(fa.Path, []byte("body"), fs.PermFile); err != nil {
		t.Fatal(err)
	}
	// Fresh state: session NOT in Sessions map.
	st2 := &state.State{
		Version:  state.CurrentVersion,
		Entries:  map[string]state.File{},
		Sessions: map[string]state.Source{},
	}

	p := Import(
		[]*entity.Session{s}, dir, emptyIndex(), st2, keepOpts(), false,
	)
	got := p.Actions[0]
	if got.Action != entity.ActionSkip {
		t.Errorf("Action = %v, want ActionSkip (adopt)", got.Action)
	}
	// Adoption stashes the source observation in the plan (execute commits
	// it) without re-rendering.
	if _, ok := p.Sources["sess-a"]; !ok {
		t.Error("adoption should stash source stats in the plan")
	}
	// A pre-v2 entry is adopted as ctx-owned: its render hash is
	// backfilled now so a later growth sweep can self-heal it instead of
	// mistaking the absent hash for a hand edit.
	if st2.RenderHash(got.Filename) == "" {
		t.Error("adoption should backfill the render hash")
	}
}

func TestImport_UnreadableSourceDegradesToSkip(t *testing.T) {
	dir := t.TempDir()
	src := dir + "/gone.jsonl" // never created
	s := buildSession(t, "sess-x", src)

	st := &state.State{
		Version:  state.CurrentVersion,
		Entries:  map[string]state.File{},
		Sessions: map[string]state.Source{},
	}
	// Discover filename with a throwaway source so the plan can run.
	tmpSrc := dir + "/tmp.jsonl"
	writeSource(t, tmpSrc, "x\n")
	probe := buildSession(t, "sess-x", tmpSrc)
	fa := planOnce(probe, dir, &state.State{
		Version: state.CurrentVersion, Entries: map[string]state.File{},
		Sessions: map[string]state.Source{},
	})

	// The entry exists and the session is "seen", but the source is gone.
	if err := os.WriteFile(fa.Path, []byte("body"), fs.PermFile); err != nil {
		t.Fatal(err)
	}
	st.Sessions["sess-x"] = state.Source{
		SourceFile: src, SourceMtime: 1, SourceSize: 1,
	}

	got := planOnce(s, dir, st)
	if got.Action != entity.ActionSkip {
		t.Errorf("Action = %v, want ActionSkip (unreadable source)", got.Action)
	}
}

// TestImport_ShrinkIsRewrite: the same transcript got smaller, so the
// re-render drops content the entry holds. It is a rewrite, counted as
// RegenCount (the interactive sweep confirms), never as growth.
func TestImport_ShrinkIsRewrite(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "sess-s.jsonl")
	mtime, size := writeSource(t, src, "line one\n")
	s := buildSession(t, "sess-s", src)

	st := &state.State{
		Version:  state.CurrentVersion,
		Entries:  map[string]state.File{},
		Sessions: map[string]state.Source{},
	}
	fa := planOnce(s, dir, st)

	body := "the rendered body"
	if err := os.WriteFile(fa.Path, []byte(body), fs.PermFile); err != nil {
		t.Fatal(err)
	}
	st.Entries[fa.Filename] = state.File{
		Exported: "2026-01-15", RenderHash: state.HashRender(body),
	}
	st.Sessions["sess-s"] = state.Source{
		SourceFile: src, SourceMtime: mtime - 100, SourceSize: size + 5,
	}

	p := Import(
		[]*entity.Session{s}, dir, emptyIndex(), st, keepOpts(), false,
	)
	if p.Actions[0].Action != entity.ActionRegenerate ||
		p.RegenCount != 1 || p.GrownCount != 0 {
		t.Errorf("shrink: Action=%v RegenCount=%d GrownCount=%d, "+
			"want ActionRegenerate, 1, 0",
			p.Actions[0].Action, p.RegenCount, p.GrownCount)
	}
}

// TestImport_FallbackSlugFilename covers a Copilot-shaped session: Slug
// carries the raw customTitle and the first prompt has no ASCII letters
// or digits, so the filename comes from the slug.ForTitle Slug fallback.
func TestImport_FallbackSlugFilename(t *testing.T) {
	tests := []struct {
		name     string
		title    string
		existing bool
	}{
		{"safe title keeps its name", "My Chat", true},
		{"non-ASCII title keeps its name", "認証エラーを修正", true},
		{"slash and colon stay in the journal", "Fix /api/v1: crash", false},
		{"traversal stays in the journal", "a/../../../escape", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			src := filepath.Join(dir, "src.jsonl")
			writeSource(t, src, "x\n")
			s := buildSession(t, "c0ffee12-copilot", src)
			s.Tool = "copilot"
			s.Slug = tt.title
			s.FirstUserMsg = "認証エラー 🎉"
			s.Messages[0].Text = s.FirstUserMsg

			idx := emptyIndex()
			if tt.existing {
				// The name earlier releases wrote: the title verbatim.
				old := srcFmt.JournalFilename(s, tt.title)
				oldPath := filepath.Join(dir, old)
				if err := os.WriteFile(
					oldPath, []byte("body"), fs.PermFile,
				); err != nil {
					t.Fatal(err)
				}
				idx[s.ID] = old
			}
			st := &state.State{
				Version:  state.CurrentVersion,
				Entries:  map[string]state.File{},
				Sessions: map[string]state.Source{},
			}

			p := Import(
				[]*entity.Session{s}, dir, idx, st, keepOpts(), false,
			)
			if len(p.RenameOps) != 0 {
				t.Errorf("RenameOps = %+v, want none", p.RenameOps)
			}
			fa := p.Actions[0]
			if got := filepath.Dir(fa.Path); got != dir {
				t.Errorf("entry dir = %q, want %q (path %q)", got, dir, fa.Path)
			}
			if tt.existing && fa.Filename != idx[s.ID] {
				t.Errorf("Filename = %q, want %q", fa.Filename, idx[s.ID])
			}
		})
	}
}

// TestImport_RenamedGrownEntry covers a grown session whose entry
// exists under an older name: the plan judges the existing file (its
// render hash is recorded under the old name) and targets the new
// name, so the entry is completed in place instead of replaced.
func TestImport_RenamedGrownEntry(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "sess-r.jsonl")
	mtime, size := writeSource(t, src, "line one\nline two\n")
	s := buildSession(t, "sess-r", src)

	old := "2026-01-15-old-name-sess-r.md"
	body := "the rendered body"
	if err := os.WriteFile(
		filepath.Join(dir, old), []byte(body), fs.PermFile,
	); err != nil {
		t.Fatal(err)
	}
	st := &state.State{
		Version: state.CurrentVersion,
		Entries: map[string]state.File{
			old: {Exported: "2026-01-15", RenderHash: state.HashRender(body)},
		},
		Sessions: map[string]state.Source{
			s.ID: {SourceFile: src, SourceMtime: mtime - 100, SourceSize: size - 5},
		},
	}

	p := Import(
		[]*entity.Session{s}, dir, map[string]string{s.ID: old}, st,
		keepOpts(), false,
	)
	if len(p.RenameOps) != 1 {
		t.Fatalf("RenameOps = %+v, want one", p.RenameOps)
	}
	got := p.Actions[0]
	if got.Action != entity.ActionRegenerate || p.GrownCount != 1 {
		t.Errorf("Action = %v, GrownCount = %d, want ActionRegenerate, 1",
			got.Action, p.GrownCount)
	}
	if got.Filename == old {
		t.Errorf("Filename = %q, want the new name", got.Filename)
	}
}

// TestRename_RehashesOwnedParts renames a two-part entry whose part 1
// is still ctx's last write and whose part 2 was edited by hand: part 1
// gets the hash of its body after the nav-link rewrite, part 2 keeps
// its old hash, so a growth sweep re-renders only part 1.
func TestRename_RehashesOwnedParts(t *testing.T) {
	dir := t.TempDir()
	body1 := "[Next](old-p2.md)\n"
	body2 := "[Previous](old.md)\nHAND EDIT\n"
	st := &state.State{
		Version: state.CurrentVersion,
		Entries: map[string]state.File{
			"old.md":    {RenderHash: state.HashRender(body1)},
			"old-p2.md": {RenderHash: state.HashRender("[Previous](old.md)\n")},
		},
		Sessions: map[string]state.Source{},
	}
	for name, body := range map[string]string{
		"old.md": body1, "old-p2.md": body2,
	} {
		if err := os.WriteFile(
			filepath.Join(dir, name), []byte(body), fs.PermFile,
		); err != nil {
			t.Fatal(err)
		}
	}

	Rename(dir, entity.RenameOp{OldBase: "old", NewBase: "new", NumParts: 2}, st)

	if got, want := st.RenderHash("new.md"),
		state.HashRender("[Next](new-p2.md)\n"); got != want {
		t.Errorf("new.md hash = %q, want %q (its rewritten body)", got, want)
	}
	if got, want := st.RenderHash("new-p2.md"),
		state.HashRender("[Previous](old.md)\n"); got != want {
		t.Errorf("new-p2.md hash = %q, want the old %q", got, want)
	}
	if st.RenderHash("old.md") != "" || st.RenderHash("old-p2.md") != "" {
		t.Errorf("state left under the old names: %+v", st.Entries)
	}
}
