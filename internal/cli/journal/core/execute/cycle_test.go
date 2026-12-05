//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package execute_test

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/cli/journal/core/execute"
	"github.com/ActiveMemory/ctx/internal/cli/journal/core/plan"
	"github.com/ActiveMemory/ctx/internal/config/fs"
	"github.com/ActiveMemory/ctx/internal/config/journal"
	"github.com/ActiveMemory/ctx/internal/config/session"
	"github.com/ActiveMemory/ctx/internal/entity"
	"github.com/ActiveMemory/ctx/internal/journal/parser"
	"github.com/ActiveMemory/ctx/internal/journal/state"
)

// TestImportCycle_SelfHealAndForeignEdit drives the real import
// pipeline (plan.Import → execute.Import → state round-trip) through
// the full self-healing lifecycle: a New import, an Unchanged no-op, a
// Grown re-render that self-heals, and a hand-edited entry that a later
// growth must never clobber. This is the integration seam the planner
// unit tests do not cover: execute's write, render-hash stamping, and
// state persistence across sweeps.
func TestImportCycle_SelfHealAndForeignEdit(t *testing.T) {
	jdir := t.TempDir()
	srcDir := t.TempDir()
	src := filepath.Join(srcDir, "sess.jsonl")
	writeAll(t, src, "line one\n")

	s := &entity.Session{
		ID:         "cycle-1",
		Tool:       "claude-code",
		Project:    "proj",
		SourceFile: src,
		StartTime:  time.Date(2026, 1, 15, 10, 30, 0, 0, time.UTC),
		EndTime:    time.Date(2026, 1, 15, 11, 0, 0, 0, time.UTC),
		Messages: []entity.Message{
			{Role: "user", Text: "first message"},
		},
	}
	opts := entity.ImportOpts{All: true, KeepFrontmatter: true}
	cmd := discardCmd()
	idx := map[string]string{}

	load := func() *state.State {
		st, err := state.Load(jdir)
		if err != nil {
			t.Fatalf("state load: %v", err)
		}
		return st
	}
	save := func(st *state.State) {
		if err := st.Save(jdir); err != nil {
			t.Fatalf("state save: %v", err)
		}
	}

	// --- 1. New import: renders the entry, records source + render hash.
	st := load()
	p := plan.Import([]*entity.Session{s}, jdir, idx, st, opts, false)
	if p.Actions[0].Action != entity.ActionNew {
		t.Fatalf("first run action = %v, want ActionNew", p.Actions[0].Action)
	}
	execute.Import(cmd, p, st, opts)
	entryPath := p.Actions[0].Path
	filename := p.Actions[0].Filename
	if !fileExists(entryPath) {
		t.Fatal("New import should have written the entry file")
	}
	if st.RenderHash(filename) == "" {
		t.Error("New import should record a render hash")
	}
	if _, ok := st.SessionSource("cycle-1"); !ok {
		t.Error("New import should record the source stats")
	}
	save(st)

	// --- 2. Unchanged: source untouched → skip, byte-identical file.
	before := readAll(t, entryPath)
	st = load()
	p = plan.Import([]*entity.Session{s}, jdir, idx, st, opts, false)
	if p.Actions[0].Action != entity.ActionSkip {
		t.Fatalf("unchanged action = %v, want ActionSkip", p.Actions[0].Action)
	}
	execute.Import(cmd, p, st, opts)
	if readAll(t, entryPath) != before {
		t.Error("Unchanged sweep must leave the entry byte-identical")
	}

	// --- 3. Grown, ctx-owned: source grows (size changes) and the
	// transcript now parses to more messages → re-render, self-heal.
	writeAll(t, src, "line one\nline two\nline three\n")
	s.Messages = append(s.Messages,
		entity.Message{Role: "assistant", Text: "a reply that grows the entry"},
	)
	st = load()
	p = plan.Import([]*entity.Session{s}, jdir, idx, st, opts, false)
	if p.Actions[0].Action != entity.ActionRegenerate {
		t.Fatalf("grown action = %v, want ActionRegenerate", p.Actions[0].Action)
	}
	// A grown re-render is counted as Grown, not Regen, so a routine
	// interactive sweep never trips the regenerate confirmation prompt.
	if p.GrownCount != 1 || p.RegenCount != 0 {
		t.Errorf("grown sweep: GrownCount=%d RegenCount=%d, want 1 and 0",
			p.GrownCount, p.RegenCount)
	}
	execute.Import(cmd, p, st, opts)
	grown := readAll(t, entryPath)
	if grown == before {
		t.Error("Grown re-render should update the entry body")
	}
	if st.RenderHash(filename) == "" {
		t.Error("Grown re-render should refresh the render hash")
	}
	save(st)

	// --- 4. Foreign edit: a human edits the body, then the source grows
	// again. The grown sweep must detect the edit and leave it untouched.
	edited := grown + "\n\n> hand-written note the next sweep must preserve\n"
	writeAll(t, entryPath, edited)
	writeAll(t, src, "line one\nline two\nline three\nline four\n")
	s.Messages = append(s.Messages,
		entity.Message{Role: "user", Text: "a third message"},
	)
	st = load()
	p = plan.Import([]*entity.Session{s}, jdir, idx, st, opts, false)
	if p.Actions[0].Action != entity.ActionForeignEdit {
		t.Fatalf("foreign-edit action = %v, want ActionForeignEdit",
			p.Actions[0].Action)
	}
	execute.Import(cmd, p, st, opts)
	if readAll(t, entryPath) != edited {
		t.Error("a hand-edited entry must survive a Grown sweep byte-identical")
	}
}

// TestImportCycle_FailedWriteDoesNotAdvanceSource locks in the M1
// invariant: if a grown session's write fails, its recorded source stat
// must NOT advance. Otherwise the next sweep sees grown=false and
// silently forgets the un-rendered growth (permanent for a completed
// session). The stat is committed by execute only after a clean write.
func TestImportCycle_FailedWriteDoesNotAdvanceSource(t *testing.T) {
	jdir := t.TempDir()
	srcDir := t.TempDir()
	src := filepath.Join(srcDir, "sess.jsonl")
	writeAll(t, src, "line one\n")

	s := &entity.Session{
		ID: "cycle-fail", Tool: "claude-code", Project: "proj",
		SourceFile: src,
		StartTime:  time.Date(2026, 1, 15, 10, 30, 0, 0, time.UTC),
		Messages:   []entity.Message{{Role: "user", Text: "first message"}},
	}
	opts := entity.ImportOpts{All: true, KeepFrontmatter: true}
	cmd := discardCmd()
	idx := map[string]string{}

	// New import establishes the entry and records the source stat.
	st, err := state.Load(jdir)
	if err != nil {
		t.Fatalf("state load: %v", err)
	}
	p := plan.Import([]*entity.Session{s}, jdir, idx, st, opts, false)
	execute.Import(cmd, p, st, opts)
	entryPath := p.Actions[0].Path
	recBefore, ok := st.SessionSource("cycle-fail")
	if !ok {
		t.Fatal("New import should record the source stat")
	}
	if saveErr := st.Save(jdir); saveErr != nil {
		t.Fatalf("state save: %v", saveErr)
	}

	// Grow the source so the next plan is a Regenerate.
	writeAll(t, src, "line one\nline two\nline three\n")
	s.Messages = append(s.Messages,
		entity.Message{Role: "assistant", Text: "a reply that grows the entry"},
	)
	st, err = state.Load(jdir)
	if err != nil {
		t.Fatalf("state reload: %v", err)
	}
	p = plan.Import([]*entity.Session{s}, jdir, idx, st, opts, false)
	if p.Actions[0].Action != entity.ActionRegenerate {
		t.Fatalf("grown action = %v, want ActionRegenerate", p.Actions[0].Action)
	}

	// Sabotage the write: replace the entry file with a directory so
	// SafeWriteFile fails deterministically.
	if rmErr := os.Remove(entryPath); rmErr != nil {
		t.Fatalf("remove entry: %v", rmErr)
	}
	if mkErr := os.Mkdir(entryPath, fs.PermExec); mkErr != nil {
		t.Fatalf("mkdir entry: %v", mkErr)
	}

	execute.Import(cmd, p, st, opts)

	recAfter, ok := st.SessionSource("cycle-fail")
	if !ok {
		t.Fatal("source record should still exist after a failed write")
	}
	if recAfter.SourceMtime != recBefore.SourceMtime ||
		recAfter.SourceSize != recBefore.SourceSize {
		t.Errorf("failed write advanced the source stat: before=%+v after=%+v",
			recBefore, recAfter)
	}
}

// TestImportCycle_GrowthDuringParseIsNotLost: a live transcript gains
// a line after the parser read it but before the import recorded its
// stat. The recorded stat must be the parse-time one, so the next sweep
// sees growth and renders the tail instead of skipping it forever.
func TestImportCycle_GrowthDuringParseIsNotLost(t *testing.T) {
	jdir := t.TempDir()
	src := filepath.Join(t.TempDir(), "sess.jsonl")
	writeAll(t, src, "line one\n")

	s := &entity.Session{
		ID: "cycle-race", Tool: "claude-code", Project: "proj",
		SourceFile: src, SourceStat: statSource(t, src),
		StartTime: time.Date(2026, 1, 15, 10, 30, 0, 0, time.UTC),
		Messages:  []entity.Message{{Role: "user", Text: "first message"}},
	}
	writeAll(t, src, "line one\nline two\n") // grows mid-import
	opts := entity.ImportOpts{All: true, KeepFrontmatter: true}
	st, err := state.Load(jdir)
	if err != nil {
		t.Fatalf("state load: %v", err)
	}
	p := plan.Import([]*entity.Session{s}, jdir, map[string]string{}, st, opts, false)
	execute.Import(discardCmd(), p, st, opts)

	// The next sweep parses both lines.
	s.SourceStat = statSource(t, src)
	s.Messages = append(s.Messages,
		entity.Message{Role: "assistant", Text: "second message"},
	)
	p = plan.Import([]*entity.Session{s}, jdir, map[string]string{}, st, opts, false)
	if p.Actions[0].Action != entity.ActionRegenerate {
		t.Fatalf("next sweep action = %v, want ActionRegenerate (tail unrendered)",
			p.Actions[0].Action)
	}
}

// statSource mimics the parser: the stat it takes just before reading.
func statSource(t *testing.T, path string) *entity.SourceObservation {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	return &entity.SourceObservation{
		SourceFile: path, Mtime: info.ModTime().Unix(), Size: info.Size(),
	}
}

// switchOpts are the import flags of a plain `ctx journal import --all`.
var switchOpts = entity.ImportOpts{All: true, KeepFrontmatter: true}

// switchedEntry imports a session as an entry of parts parts, then
// points the session at a one-message transcript, the way a Codex
// parent entry once rendered from a sub-agent rollout that carried the
// parent's ID resolves to the parent's own rollout. It returns the
// session, the journal state, the first import's actions and the old
// transcript path; the caller plans the switch.
func switchedEntry(
	t *testing.T, jdir string, parts int,
) (*entity.Session, *state.State, []entity.FileAction, string) {
	t.Helper()
	srcDir := t.TempDir()
	long := filepath.Join(srcDir, "sub.jsonl")
	short := filepath.Join(srcDir, "own.jsonl")
	writeAll(t, long, "long transcript\n")
	writeAll(t, short, "short\n")

	msgs := make([]entity.Message, (parts-1)*journal.MaxMessagesPerPart+1)
	for i := range msgs {
		msgs[i] = entity.Message{Role: "user", Text: "a message"}
	}
	s := &entity.Session{
		ID: "cycle-switch", Tool: "codex", Project: "proj",
		SourceFile: long,
		StartTime:  time.Date(2026, 1, 15, 10, 30, 0, 0, time.UTC),
		Messages:   msgs,
	}
	st, loadErr := state.Load(jdir)
	if loadErr != nil {
		t.Fatalf("state load: %v", loadErr)
	}
	p := planSwitch(s, jdir, st)
	if len(p.Actions) != parts {
		t.Fatalf("first import planned %d parts, want %d",
			len(p.Actions), parts)
	}
	execute.Import(discardCmd(), p, st, switchOpts)

	s.SourceFile = short
	s.Messages = msgs[:1]
	return s, st, p.Actions, long
}

// planSwitch plans a plain import of s alone.
func planSwitch(
	s *entity.Session, jdir string, st *state.State,
) entity.ImportPlan {
	return plan.Import(
		[]*entity.Session{s}, jdir, map[string]string{}, st, switchOpts,
		false,
	)
}

// wantRemoves fails unless p re-renders part 1 and removes exactly the
// given parts.
func wantRemoves(t *testing.T, p entity.ImportPlan, parts ...string) {
	t.Helper()
	got := make([]string, len(p.Actions))
	want := []string{fmt.Sprint(entity.ActionRegenerate)}
	for i, fa := range p.Actions {
		got[i] = fmt.Sprint(fa.Action)
		if i > 0 {
			got[i] += " " + fa.Filename
		}
	}
	for _, name := range parts {
		want = append(want, fmt.Sprint(entity.ActionRemove)+" "+name)
	}
	if strings.Join(got, ",") != strings.Join(want, ",") ||
		p.RemoveCount != len(parts) {
		t.Fatalf("switch plan = %v (RemoveCount %d), want %v",
			got, p.RemoveCount, want)
	}
}

// TestImportCycle_SourceSwitchRemovesStaleParts covers an entry whose
// source switches to a shorter transcript. The re-render needs fewer
// parts; the parts past the new count are orphans and are removed,
// except the ones a human edited or locked.
func TestImportCycle_SourceSwitchRemovesStaleParts(t *testing.T) {
	jdir := t.TempDir()
	s, st, old, _ := switchedEntry(t, jdir, 5)
	base, part2, part3, part4, part5 := old[0], old[1], old[2], old[3],
		old[4]

	// Part 2 stays as ctx wrote it. A human annotates part 3, locks
	// part 4 (`ctx journal lock` marks every part in state) and adds a
	// `locked: true` frontmatter to part 5.
	edited := readAll(t, part3.Path) + "\n> hand-written note\n"
	writeAll(t, part3.Path, edited)
	st.Mark(part4.Filename, session.FrontmatterLocked)
	locked := "---\nlocked: true\n---\n\n" + readAll(t, part5.Path)
	writeAll(t, part5.Path, locked)

	p := planSwitch(s, jdir, st)
	wantRemoves(t, p, part2.Filename)
	execute.Import(discardCmd(), p, st, switchOpts)

	if fileExists(part2.Path) {
		t.Error("the stale part 2 should be removed")
	}
	if st.RenderHash(part2.Filename) != "" {
		t.Error("state should forget the removed part")
	}
	if readAll(t, part3.Path) != edited {
		t.Error("a hand-edited stale part must be kept byte-identical")
	}
	if !fileExists(part4.Path) || readAll(t, part5.Path) != locked {
		t.Error("a locked stale part must be kept")
	}
	if !fileExists(base.Path) {
		t.Error("the entry itself must be re-rendered, not removed")
	}
}

// TestImportCycle_SourceSwitchKeepsPartsWhenEntryWriteFails: when the
// re-render of part 1 fails, part 1 still links to the old parts, so
// they must stay until a later sweep writes part 1.
func TestImportCycle_SourceSwitchKeepsPartsWhenEntryWriteFails(
	t *testing.T,
) {
	jdir := t.TempDir()
	s, st, old, long := switchedEntry(t, jdir, 3)

	p := planSwitch(s, jdir, st)
	wantRemoves(t, p, old[1].Filename, old[2].Filename)

	// Sabotage the write of part 1, as in
	// TestImportCycle_FailedWriteDoesNotAdvanceSource.
	if rmErr := os.Remove(old[0].Path); rmErr != nil {
		t.Fatalf("remove entry: %v", rmErr)
	}
	if mkErr := os.Mkdir(old[0].Path, fs.PermExec); mkErr != nil {
		t.Fatalf("mkdir entry: %v", mkErr)
	}
	execute.Import(discardCmd(), p, st, switchOpts)

	if !fileExists(old[1].Path) || !fileExists(old[2].Path) {
		t.Error("parts were removed although part 1 was not re-rendered")
	}
	if rec, _ := st.SessionSource(s.ID); rec.SourceFile != long {
		t.Errorf("failed write advanced the source to %q", rec.SourceFile)
	}
}

// TestImportCycle_FailedRemoveIsRetried: a stale part that cannot be
// deleted keeps the session's source stat where it was, so the next
// sweep plans the removal again. With three parts, part 2 is deleted
// and part 3 is not: the next sweep still finds part 3 past the gap.
func TestImportCycle_FailedRemoveIsRetried(t *testing.T) {
	for _, parts := range []int{2, 3} {
		t.Run(fmt.Sprintf("%d parts", parts), func(t *testing.T) {
			jdir := t.TempDir()
			s, st, old, long := switchedEntry(t, jdir, parts)
			last := old[parts-1]
			body := readAll(t, last.Path)

			p := planSwitch(s, jdir, st)
			var stale []string
			for _, fa := range old[1:] {
				stale = append(stale, fa.Filename)
			}
			wantRemoves(t, p, stale...)

			// A non-empty directory in place of the last part:
			// os.Remove fails on every OS.
			if rmErr := os.Remove(last.Path); rmErr != nil {
				t.Fatalf("remove last part: %v", rmErr)
			}
			if mkErr := os.Mkdir(last.Path, fs.PermExec); mkErr != nil {
				t.Fatalf("mkdir last part: %v", mkErr)
			}
			writeAll(t, filepath.Join(last.Path, "keep"), "x")
			execute.Import(discardCmd(), p, st, switchOpts)

			if rec, _ := st.SessionSource(s.ID); rec.SourceFile != long {
				t.Errorf("failed remove advanced the source to %q",
					rec.SourceFile)
			}
			for _, fa := range old[1 : parts-1] {
				if fileExists(fa.Path) {
					t.Errorf("%s should be removed", fa.Filename)
				}
			}

			if rmErr := os.RemoveAll(last.Path); rmErr != nil {
				t.Fatalf("clear last part: %v", rmErr)
			}
			writeAll(t, last.Path, body)
			wantRemoves(t, planSwitch(s, jdir, st), last.Filename)
		})
	}
}

// TestImportCycle_CodexSubagentsSkipped drives a Codex store holding a
// parent rollout and two sub-agent rollouts through scan, plan and
// execute. The sub-agents share the parent's date, first prompt and
// UUIDv7 prefix, so as sessions of their own they would all map to
// one journal filename. Every session the import records must have
// an entry of its own: here only the parent's.
func TestImportCycle_CodexSubagentsSkipped(t *testing.T) {
	store := t.TempDir()
	jdir := t.TempDir()
	const parentID = "019a0000-1111-7000-8000-000000000001"
	rollouts := map[string]string{
		parentID: `{"timestamp":"2026-08-23T10:00:00.000Z","type":"session_meta","payload":{"id":"019a0000-1111-7000-8000-000000000001","timestamp":"2026-08-23T10:00:00.000Z","cwd":"/home/user/projects/probe","originator":"codex_cli_rs","source":"cli"}}
{"timestamp":"2026-08-23T10:00:01.000Z","type":"response_item","payload":{"type":"message","role":"user","content":[{"type":"input_text","text":"Review the parser package"}]}}
{"timestamp":"2026-08-23T10:00:40.000Z","type":"response_item","payload":{"type":"message","role":"assistant","content":[{"type":"output_text","text":"Parent answer"}]}}
`,
		"019a0000-2222-7000-8000-000000000002": `{"timestamp":"2026-08-23T10:00:20.000Z","type":"session_meta","payload":{"id":"019a0000-2222-7000-8000-000000000002","parent_thread_id":"019a0000-1111-7000-8000-000000000001","timestamp":"2026-08-23T10:00:20.000Z","cwd":"/home/user/projects/probe","originator":"codex_cli_rs","source":{"subagent":{"thread_spawn":{"parent_thread_id":"019a0000-1111-7000-8000-000000000001","depth":1}}}}}
{"timestamp":"2026-08-23T10:00:00.000Z","type":"session_meta","payload":{"id":"019a0000-1111-7000-8000-000000000001","timestamp":"2026-08-23T10:00:00.000Z","cwd":"/home/user/projects/probe","originator":"codex_cli_rs","source":"cli"}}
{"timestamp":"2026-08-23T10:00:01.000Z","type":"response_item","payload":{"type":"message","role":"user","content":[{"type":"input_text","text":"Review the parser package"}]}}
{"timestamp":"2026-08-23T10:00:21.000Z","type":"response_item","payload":{"type":"message","role":"user","content":[{"type":"input_text","text":"Check codex.go"}]}}
{"timestamp":"2026-08-23T10:00:30.000Z","type":"response_item","payload":{"type":"message","role":"assistant","content":[{"type":"output_text","text":"Sub-agent answer"}]}}
`,
		"019a0000-3333-7000-8000-000000000003": `{"timestamp":"2026-08-23T10:00:25.000Z","type":"session_meta","payload":{"id":"019a0000-3333-7000-8000-000000000003","timestamp":"2026-08-23T10:00:25.000Z","cwd":"/home/user/projects/probe","originator":"codex_cli_rs","source":{"subagent":"review"}}}
{"timestamp":"2026-08-23T10:00:26.000Z","type":"response_item","payload":{"type":"message","role":"user","content":[{"type":"input_text","text":"Review the parser package"}]}}
{"timestamp":"2026-08-23T10:00:35.000Z","type":"response_item","payload":{"type":"message","role":"assistant","content":[{"type":"output_text","text":"Review answer"}]}}
`,
	}
	for id, body := range rollouts {
		writeAll(t, filepath.Join(store, "rollout-2026-08-23T10-00-00-"+
			id+".jsonl"), body)
	}

	sessions, parseErrs, scanErr := parser.ScanDirectoryWithErrors(store, nil)
	if scanErr != nil {
		t.Fatalf("scan: %v", scanErr)
	}
	if len(parseErrs) != 0 {
		t.Fatalf("parseErrs: %v", parseErrs)
	}
	st, loadErr := state.Load(jdir)
	if loadErr != nil {
		t.Fatalf("state load: %v", loadErr)
	}
	opts := entity.ImportOpts{All: true, KeepFrontmatter: true}
	p := plan.Import(sessions, jdir, map[string]string{}, st, opts, false)
	execute.Import(discardCmd(), p, st, opts)

	entries, readErr := os.ReadDir(jdir)
	if readErr != nil {
		t.Fatalf("read journal: %v", readErr)
	}
	if len(entries) != len(st.Sessions) {
		t.Errorf("%d journal files for %d recorded sessions",
			len(entries), len(st.Sessions))
	}
	if _, ok := st.SessionSource(parentID); !ok || len(st.Sessions) != 1 {
		t.Errorf("recorded sessions = %v, want only the parent",
			st.Sessions)
	}
}

func discardCmd() *cobra.Command {
	cmd := &cobra.Command{}
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	return cmd
}

func writeAll(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), fs.PermFile); err != nil {
		t.Fatal(err)
	}
}

func readAll(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
