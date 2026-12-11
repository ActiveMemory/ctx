//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package plan

import (
	"os"
	"path/filepath"
	"strings"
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

// TestRename_FailedFileMoveKeepsOldState checks that when a part's
// os.Rename fails, its state entry stays under the old filename and is
// neither moved nor re-hashed under the new name, while parts that did
// move still update normally.
func TestRename_FailedFileMoveKeepsOldState(t *testing.T) {
	dir := t.TempDir()
	body1 := "[Next](old-p2.md)\n"
	body2 := "[Previous](old.md)\n"
	hash2 := state.HashRender(body2)
	st := &state.State{
		Version: state.CurrentVersion,
		Entries: map[string]state.File{
			"old.md":    {RenderHash: state.HashRender(body1)},
			"old-p2.md": {RenderHash: hash2, Locked: "2026-01-15"},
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
	// Non-empty directory at new-p2.md forces os.Rename to fail even as root.
	blocker := filepath.Join(dir, "new-p2.md")
	if err := os.Mkdir(blocker, fs.PermExec); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(
		filepath.Join(blocker, "keep"), []byte("x"), fs.PermFile,
	); err != nil {
		t.Fatal(err)
	}

	Rename(dir, entity.RenameOp{OldBase: "old", NewBase: "new", NumParts: 2}, st)

	if st.RenderHash("old.md") != "" {
		t.Errorf("moved part 1 kept old state: %+v", st.Entries)
	}
	if got, want := st.RenderHash("new.md"),
		state.HashRender("[Next](new-p2.md)\n"); got != want {
		t.Errorf("new.md hash = %q, want %q", got, want)
	}
	if got := st.RenderHash("old-p2.md"); got != hash2 {
		t.Errorf("failed part 2 lost old hash: got %q, want %q", got, hash2)
	}
	if !st.Locked("old-p2.md") {
		t.Error("failed part 2 lost locked mark under old name")
	}
	if _, ok := st.Entries["new-p2.md"]; ok {
		t.Errorf("failed part 2 moved state to new-p2.md: %+v", st.Entries)
	}
}

func emptyState() *state.State {
	return &state.State{
		Version:  state.CurrentVersion,
		Entries:  map[string]state.File{},
		Sessions: map[string]state.Source{},
	}
}

// writeEntries writes one journal file per name, each with its own
// name as body.
func writeEntries(t *testing.T, dir string, names ...string) {
	t.Helper()
	for _, name := range names {
		if err := os.WriteFile(
			filepath.Join(dir, name), []byte(name), fs.PermFile,
		); err != nil {
			t.Fatal(err)
		}
	}
}

// TestHeldByOtherFile covers the check that keeps a rename from
// replacing a file: a different file under a part's new name blocks
// the rename, whether or not the old part exists.
func TestHeldByOtherFile(t *testing.T) {
	tests := []struct {
		name  string
		files []string
		want  bool
	}{
		{"new names free", []string{"old.md", "old-p2.md"}, false},
		{"part 1 held", []string{"old.md", "old-p2.md", "new.md"}, true},
		{"part 2 held", []string{"old.md", "old-p2.md", "new-p2.md"}, true},
		{"part 2 held, old part 2 missing", []string{"old.md", "new-p2.md"}, true},
		{"a part past the count", []string{"old.md", "new-p3.md"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			writeEntries(t, dir, tt.files...)
			if got := heldByOtherFile(dir, "old", "new", 2); got != tt.want {
				t.Errorf("heldByOtherFile = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestHeldByOtherFile_SameFile covers a new name that resolves to the
// entry's own file, as a name that differs only in letter case does on
// a case-insensitive file system: the rename is not blocked. The hard
// link gives the entry a second name on every file system.
func TestHeldByOtherFile_SameFile(t *testing.T) {
	dir := t.TempDir()
	writeEntries(t, dir, "old.md")
	if heldByOtherFile(dir, "old", "OLD", 1) {
		t.Error("a rename that changes only letter case is blocked")
	}
	if linkErr := os.Link(
		filepath.Join(dir, "old.md"), filepath.Join(dir, "new.md"),
	); linkErr != nil {
		t.Skipf("hard links unavailable: %v", linkErr)
	}
	if heldByOtherFile(dir, "old", "new", 1) {
		t.Error("the entry's own file under the new name blocks the rename")
	}
}

// TestHeldByOtherSession covers the check that keeps a session from
// taking another session's entry for its own: only an entry whose
// frontmatter names a different session ID is held.
func TestHeldByOtherSession(t *testing.T) {
	tests := []struct {
		name      string
		entry     string
		sessionID string
		want      bool
	}{
		{"no entry", "", "own", false},
		{"no frontmatter", "body", "own", false},
		{"no session ID", "---\ntitle: \"x\"\n---\n\nbody\n", "own", false},
		{"own ID", "---\nsession_id: \"own\"\n---\n\nbody\n", "own", false},
		{"another ID", "---\nsession_id: \"other\"\n---\n\nbody\n", "own", true},
		{
			"own ID in quote characters",
			"---\nsession_id: \"'own'\"\n---\n\nbody\n", "'own'", false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "entry.md")
			if tt.entry != "" {
				if err := os.WriteFile(
					path, []byte(tt.entry), fs.PermFile,
				); err != nil {
					t.Fatal(err)
				}
			}
			if got := heldByOtherSession(path, tt.sessionID); got != tt.want {
				t.Errorf("heldByOtherSession = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestImport_RenameOntoAnotherEntry covers a session whose entry would
// be renamed onto a name another session's entry holds. The rename
// would replace that entry, so none is planned and the session keeps
// its entry under the old name.
func TestImport_RenameOntoAnotherEntry(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "sess-held.jsonl")
	writeSource(t, src, "x\n")
	s := buildSession(t, "sess-held", src)

	target := planOnce(s, dir, emptyState()).Filename
	old := "2026-01-15-old-name-sess-hel.md"
	writeEntries(t, dir, target, old)

	p := Import(
		[]*entity.Session{s}, dir, map[string]string{s.ID: old},
		emptyState(), keepOpts(), false,
	)
	if len(p.RenameOps) != 0 {
		t.Errorf("RenameOps = %+v, want none", p.RenameOps)
	}
	if got := p.Actions[0]; got.Filename != old ||
		got.Action != entity.ActionSkip {
		t.Errorf("Filename = %q, Action = %v, want %q, ActionSkip",
			got.Filename, got.Action, old)
	}
}

// TestImport_CaseOnlyRename covers an entry whose new name differs
// from the old one only in letter case: on a case-insensitive file
// system the new name resolves to the entry itself, and the rename is
// still planned.
func TestImport_CaseOnlyRename(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "sess-case.jsonl")
	writeSource(t, src, "x\n")
	s := buildSession(t, "sess-case", src)

	target := planOnce(s, dir, emptyState()).Filename
	old := strings.ToUpper(strings.TrimSuffix(target, ".md")) + ".md"
	writeEntries(t, dir, old)

	p := Import(
		[]*entity.Session{s}, dir, map[string]string{s.ID: old},
		emptyState(), keepOpts(), false,
	)
	if len(p.RenameOps) != 1 {
		t.Fatalf("RenameOps = %+v, want one", p.RenameOps)
	}
	if got := p.Actions[0].Filename; got != target {
		t.Errorf("Filename = %q, want %q", got, target)
	}
}

// TestImport_SameNameInOneBatch covers two sessions that map to one
// file name in a single import, one of them holding an entry under an
// older name. Whichever is planned first takes the name: the other
// keeps its old name, or is skipped when it has no entry yet, so
// neither write nor rename replaces an entry.
func TestImport_SameNameInOneBatch(t *testing.T) {
	const old = "2026-01-15-old-name-fix-auth.md"
	setup := func(t *testing.T) (
		dir string, fresh, renamed *entity.Session, target string,
	) {
		t.Helper()
		dir = t.TempDir()
		freshSrc := filepath.Join(dir, "fresh.jsonl")
		renamedSrc := filepath.Join(dir, "renamed.jsonl")
		writeSource(t, freshSrc, "x\n")
		writeSource(t, renamedSrc, "y\n")
		// The IDs differ only in a character a file name cannot hold,
		// so both sessions get the same file name, and the full-ID
		// name a taken short name falls back to is the same too.
		fresh = buildSession(t, "fix:auth", freshSrc)
		renamed = buildSession(t, "fix/auth", renamedSrc)
		target = planOnce(fresh, dir, emptyState()).Filename
		writeEntries(t, dir, old)
		return dir, fresh, renamed, target
	}

	t.Run("new entry first, rename second", func(t *testing.T) {
		dir, fresh, renamed, target := setup(t)
		p := Import(
			[]*entity.Session{fresh, renamed}, dir,
			map[string]string{renamed.ID: old}, emptyState(), keepOpts(), false,
		)
		if len(p.RenameOps) != 0 {
			t.Errorf("RenameOps = %+v, want none", p.RenameOps)
		}
		if got := p.Actions[0]; got.Filename != target ||
			got.Action != entity.ActionNew {
			t.Errorf("first: Filename = %q, Action = %v, want %q, ActionNew",
				got.Filename, got.Action, target)
		}
		if got := p.Actions[1].Filename; got != old {
			t.Errorf("second: Filename = %q, want the old name %q", got, old)
		}
	})

	t.Run("rename first, new entry second", func(t *testing.T) {
		dir, fresh, renamed, target := setup(t)
		p := Import(
			[]*entity.Session{renamed, fresh}, dir,
			map[string]string{renamed.ID: old}, emptyState(), keepOpts(), false,
		)
		if len(p.RenameOps) != 1 {
			t.Fatalf("RenameOps = %+v, want one", p.RenameOps)
		}
		if got := p.Actions[0].Filename; got != target {
			t.Errorf("first: Filename = %q, want %q", got, target)
		}
		if got := p.Actions[1]; got.Session != fresh ||
			got.Action != entity.ActionSkip || p.NewCount != 0 {
			t.Errorf("second: Action = %v, NewCount = %d, want ActionSkip, 0",
				got.Action, p.NewCount)
		}
		// A skipped session is not recorded as seen, so a later import
		// plans it again.
		if _, ok := p.Sources[fresh.ID]; ok {
			t.Error("the skipped session's source is stashed as imported")
		}
	})
}

// TestImport_NameHeldByEarlierImport covers a session without an entry
// whose file name is held by the entry another session wrote in an
// earlier import. Taking that entry for its own would record the
// session against it, and the session's next growth would replace the
// entry's body, as a forced import would at once. The session is
// skipped and not recorded, wherever the entry's own session comes in
// the batch.
func TestImport_NameHeldByEarlierImport(t *testing.T) {
	dir := t.TempDir()
	heldSrc := filepath.Join(dir, "held.jsonl")
	lateSrc := filepath.Join(dir, "late.jsonl")
	writeSource(t, heldSrc, "x\n")
	writeSource(t, lateSrc, "y\n")
	// The IDs differ only in a character a file name cannot hold,
	// so both sessions get the same file name, and the full-ID
	// name a taken short name falls back to is the same too.
	held := buildSession(t, "fix:auth", heldSrc)
	late := buildSession(t, "fix/auth", lateSrc)
	name := planOnce(held, dir, emptyState()).Filename
	if err := os.WriteFile(
		filepath.Join(dir, name),
		[]byte("---\nsession_id: \"fix:auth\"\n---\n\n# held\n"),
		fs.PermFile,
	); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name   string
		batch  []*entity.Session
		single bool
	}{
		{"alone", []*entity.Session{late}, false},
		{"alone, imported by ID", []*entity.Session{late}, true},
		{"before the entry's session", []*entity.Session{late, held}, false},
		{"after the entry's session", []*entity.Session{held, late}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := Import(
				tt.batch, dir, map[string]string{held.ID: name},
				emptyState(), keepOpts(), tt.single,
			)
			for _, a := range p.Actions {
				if a.Action != entity.ActionSkip {
					t.Errorf("%s: Action = %v, want ActionSkip",
						a.Session.ID, a.Action)
				}
			}
			if _, ok := p.Sources[late.ID]; ok {
				t.Error("the session is stashed as imported " +
					"against another session's entry")
			}
		})
	}
}

func TestImport_SwitchKeepsStalePartsOfEditedEntry(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "own.jsonl")
	mtime, size := writeSource(t, src, "line one\n")
	s := buildSession(t, "sess-s", src)

	st := &state.State{
		Version:  state.CurrentVersion,
		Entries:  map[string]state.File{},
		Sessions: map[string]state.Source{},
	}
	fa := planOnce(s, dir, st)

	// The entry was rendered in two parts from another transcript, and
	// a human has since edited part 1. Part 2 is as ctx wrote it.
	if err := os.WriteFile(
		fa.Path, []byte("HAND EDITED body"), fs.PermFile,
	); err != nil {
		t.Fatal(err)
	}
	st.Entries[fa.Filename] = state.File{
		RenderHash: state.HashRender("original body"),
	}
	part2 := fa.BaseName + "-p2.md"
	if err := os.WriteFile(
		filepath.Join(dir, part2), []byte("part two"), fs.PermFile,
	); err != nil {
		t.Fatal(err)
	}
	st.Entries[part2] = state.File{RenderHash: state.HashRender("part two")}
	st.Sessions["sess-s"] = state.Source{
		SourceFile:  filepath.Join(dir, "sub.jsonl"),
		SourceMtime: mtime, SourceSize: size,
	}

	// The edited entry is left as it is, so its part 2 stays too.
	p := Import(
		[]*entity.Session{s}, dir, emptyIndex(), st, keepOpts(), false,
	)
	if len(p.Actions) != 1 || p.Actions[0].Action != entity.ActionForeignEdit {
		t.Errorf("plan = %+v, want only ActionForeignEdit", p.Actions)
	}
}

// TestImport_SameNameSessionsGetDistinctEntries: two sessions with the
// same date, first prompt and ID prefix (parallel `codex exec` runs;
// Codex IDs are time-ordered UUIDv7) map to one short name. A session
// whose short name is taken, earlier in the batch or by an indexed
// entry of another session, is named with its full ID instead.
func TestImport_SameNameSessionsGetDistinctEntries(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "rollout.jsonl")
	writeSource(t, src, "line one\n")
	a := buildSession(t, "019a0000-1111-7000-8000-000000000001", src)
	b := buildSession(t, "019a0000-4444-7000-8000-000000000004", src)
	st := &state.State{
		Version:  state.CurrentVersion,
		Entries:  map[string]state.File{},
		Sessions: map[string]state.Source{},
	}
	names := func(p entity.ImportPlan) []string {
		var got []string
		for _, fa := range p.Actions {
			got = append(got, fa.Filename)
		}
		return got
	}

	p := Import(
		[]*entity.Session{a, b}, dir, emptyIndex(), st, keepOpts(), false,
	)
	got := names(p)
	short, long := got[0], got[1]
	if short == long || !strings.HasSuffix(long, "-"+b.ID+".md") ||
		strings.Contains(short, a.ID) {
		t.Fatalf("names = %v, want a short name and b's full-ID name", got)
	}

	// Once both entries exist, the order of the batch changes nothing.
	idx := map[string]string{a.ID: short, b.ID: long}
	p = Import([]*entity.Session{b, a}, dir, idx, st, keepOpts(), false)
	if got = names(p); got[0] != long || got[1] != short ||
		len(p.RenameOps) != 0 {
		t.Errorf("names = %v, renames = %v, want [%s %s] and none",
			got, p.RenameOps, long, short)
	}

	// An entry of b's holding the short name (an import without this
	// check wrote b over a's entry) moves a to its full-ID name.
	idx = map[string]string{b.ID: short}
	p = Import([]*entity.Session{a}, dir, idx, st, keepOpts(), false)
	if got = names(p); !strings.HasSuffix(got[0], "-"+a.ID+".md") {
		t.Errorf("names = %v, want a's full-ID name", got)
	}

	// The holder of the short name is renamed (enrichment gave it a
	// title), which frees the short name: b keeps its full-ID name and
	// is not renamed back, whatever the order of the batch.
	retitled := strings.Replace(short, "hello-there", "fix-login", 1)
	if retitled == short {
		t.Fatalf("short name %q does not hold the first-prompt slug", short)
	}
	if err := os.WriteFile(
		filepath.Join(dir, retitled),
		[]byte("---\ntitle: \"Fix login\"\n---\n\nbody\n"), fs.PermFile,
	); err != nil {
		t.Fatal(err)
	}
	idx = map[string]string{a.ID: retitled, b.ID: long}
	for _, batch := range [][]*entity.Session{{a, b}, {b, a}} {
		p = Import(batch, dir, idx, st, keepOpts(), false)
		byID := map[string]string{}
		for _, fa := range p.Actions {
			byID[fa.Session.ID] = fa.Filename
		}
		if byID[a.ID] != retitled || byID[b.ID] != long ||
			len(p.RenameOps) != 0 {
			t.Errorf("names = %v, renames = %v, want a at %s, b at %s, none",
				byID, p.RenameOps, retitled, long)
		}
	}
}
