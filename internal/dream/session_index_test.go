//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package dream_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	cfgDir "github.com/ActiveMemory/ctx/internal/config/dir"
	cfgDream "github.com/ActiveMemory/ctx/internal/config/dream"
	"github.com/ActiveMemory/ctx/internal/dream"
	"github.com/ActiveMemory/ctx/internal/entity"
	errDream "github.com/ActiveMemory/ctx/internal/err/dream"
	"github.com/ActiveMemory/ctx/internal/journal/parser"
)

// claudeTranscriptAt writes a Claude Code transcript of one friction
// session run in cwd to home/.claude/projects/proj/name, stamps it two
// hours old so the quiet window never hides it, and returns its path.
// Each extra string appends a user turn.
func claudeTranscriptAt(
	t *testing.T, home, name, sessionID, cwd, firstUser string,
	extra ...string,
) string {
	t.Helper()
	b := newClaudeBuilder(
		t, sessionID, "main", time.Now().Add(-3*time.Hour),
	)
	b.cwd = cwd
	b.addUser(firstUser)
	b.addBash(
		"git fetch upstream", "fatal: schannel SEC_E_NO_CREDENTIALS", true,
	)
	b.addBash(
		"git -c http.sslBackend=openssl fetch upstream",
		"From https://example.com/repo", false,
	)
	for _, text := range extra {
		b.addUser(text)
	}
	dir := filepath.Join(home, ".claude", "projects", "proj")
	path := writeJSONLLines(t, dir, name, b.lines)
	old := time.Now().Add(-2 * time.Hour)
	if chErr := os.Chtimes(path, old, old); chErr != nil {
		t.Fatalf("chtimes %s: %v", path, chErr)
	}
	return path
}

// indexedPass runs the indexed finder once over the isolated home. It
// returns the sorted base names of the files that reached the parser
// and, per session found, the base name of its source file.
func indexedPass(
	t *testing.T, root, dreamsDir string,
) ([]string, map[string]string) {
	t.Helper()
	var parsed []string
	scan := func(
		cwd string,
		keep func(path string, info os.FileInfo) bool,
		additionalDirs ...string,
	) ([]*entity.Session, error) {
		return parser.FindSessionsForCWDFiltered(
			cwd,
			func(path string, info os.FileInfo) bool {
				if !keep(path, info) {
					return false
				}
				parsed = append(parsed, filepath.Base(path))
				return true
			},
			additionalDirs...,
		)
	}
	sessions, findErr := dream.IndexedSessionFinder(dreamsDir, scan)(root)
	if findErr != nil {
		t.Fatalf("indexed finder: %v", findErr)
	}
	found := make(map[string]string, len(sessions))
	for _, s := range sessions {
		found[s.ID] = filepath.Base(s.SourceFile)
	}
	slices.Sort(parsed)
	return parsed, found
}

// storedIndex mirrors the on-disk shape of dreams/sessions-index.json.
type storedIndex struct {
	Version int                        `json:"version"`
	Project string                     `json:"project"`
	Files   map[string]json.RawMessage `json:"files"`
}

// readIndex decodes dreams/sessions-index.json and returns it with its
// raw bytes.
func readIndex(t *testing.T, dreamsDir string) (storedIndex, string) {
	t.Helper()
	raw, readErr := os.ReadFile(
		filepath.Join(dreamsDir, cfgDream.FileSessionIndex),
	)
	if readErr != nil {
		t.Fatalf("read index: %v", readErr)
	}
	var idx storedIndex
	if decErr := json.Unmarshal(raw, &idx); decErr != nil {
		t.Fatalf("decode index: %v\n%s", decErr, raw)
	}
	return idx, string(raw)
}

// writeIndex encodes idx into dreams/sessions-index.json.
func writeIndex(t *testing.T, dreamsDir string, idx storedIndex) {
	t.Helper()
	raw, encErr := json.Marshal(idx)
	if encErr != nil {
		t.Fatalf("encode index: %v", encErr)
	}
	if wrErr := writeFixture(
		filepath.Join(dreamsDir, cfgDream.FileSessionIndex), string(raw),
	); wrErr != nil {
		t.Fatalf("write index: %v", wrErr)
	}
}

func TestIndexedSessionFinder(t *testing.T) {
	// layout writes this project's session, another project's
	// session, and an executor-only session run in the project.
	layout := func(t *testing.T) (home, root, dreamsDir, foreign string) {
		t.Helper()
		home = isolateEpisodeEnv(t)
		root, dreamsDir = fixtureRepo(t)
		claudeTranscriptAt(t, home, "own.jsonl", "sess-own", root,
			"Fix the fetch")
		foreign = claudeTranscriptAt(t, home, "foreign.jsonl",
			"sess-foreign", t.TempDir(), "Fix the other fetch")
		claudeTranscriptAt(t, home, "exec.jsonl", "sess-exec", root,
			cfgDream.ExecutorPromptPrefix+"at SKILL.md in discipline mode")
		return home, root, dreamsDir, foreign
	}

	t.Run("unchanged_tree_parses_only_own_files", func(t *testing.T) {
		home, root, dreamsDir, _ := layout(t)

		parsed, found := indexedPass(t, root, dreamsDir)
		want := []string{"exec.jsonl", "foreign.jsonl", "own.jsonl"}
		if !reflect.DeepEqual(parsed, want) {
			t.Fatalf("pass 1 parsed %v, want %v", parsed, want)
		}
		if found["sess-own"] != "own.jsonl" {
			t.Fatalf("pass 1 sessions = %v, want sess-own", found)
		}

		parsed, found = indexedPass(t, root, dreamsDir)
		if !reflect.DeepEqual(parsed, []string{"own.jsonl"}) {
			t.Errorf("pass 2 parsed %v, want [own.jsonl]", parsed)
		}
		wantFound := map[string]string{"sess-own": "own.jsonl"}
		if !reflect.DeepEqual(found, wantFound) {
			t.Errorf("pass 2 sessions = %v, want %v", found, wantFound)
		}

		idx, raw := readIndex(t, dreamsDir)
		if idx.Version != cfgDream.SessionIndexVersion {
			t.Errorf("index version = %d", idx.Version)
		}
		if len(idx.Files) != 2 {
			t.Errorf("index holds %d files, want 2:\n%s", len(idx.Files), raw)
		}
		for _, leak := range []string{"jsonl", "sess-", ".claude", home, root} {
			quoted, _ := json.Marshal(leak)
			if strings.Contains(raw, strings.Trim(string(quoted), `"`)) {
				t.Errorf("index leaks %q:\n%s", leak, raw)
			}
		}
	})

	t.Run("changed_negative_file_is_parsed_again", func(t *testing.T) {
		home, root, dreamsDir, _ := layout(t)
		indexedPass(t, root, dreamsDir)

		claudeTranscriptAt(t, home, "foreign.jsonl", "sess-foreign",
			t.TempDir(), "Fix the other fetch", "and again")
		parsed, _ := indexedPass(t, root, dreamsDir)
		want := []string{"foreign.jsonl", "own.jsonl"}
		if !reflect.DeepEqual(parsed, want) {
			t.Errorf("parsed %v, want %v", parsed, want)
		}
	})

	t.Run("deleted_file_leaves_the_index", func(t *testing.T) {
		_, root, dreamsDir, foreign := layout(t)
		indexedPass(t, root, dreamsDir)

		if rmErr := os.Remove(foreign); rmErr != nil {
			t.Fatalf("remove: %v", rmErr)
		}
		indexedPass(t, root, dreamsDir)
		if idx, raw := readIndex(t, dreamsDir); len(idx.Files) != 1 {
			t.Errorf("index holds %d files, want 1:\n%s", len(idx.Files), raw)
		}
	})

	t.Run("richest_copy_wins_on_every_pass", func(t *testing.T) {
		home, root, dreamsDir, _ := layout(t)
		claudeTranscriptAt(t, home, "own-full.jsonl", "sess-own", root,
			"Fix the fetch", "Use the openssl backend", "Thanks")

		for pass := 1; pass <= 2; pass++ {
			_, found := indexedPass(t, root, dreamsDir)
			if found["sess-own"] != "own-full.jsonl" {
				t.Errorf("pass %d: sess-own from %q, want own-full.jsonl",
					pass, found["sess-own"])
			}
		}
	})

	t.Run("stale_or_foreign_index_is_rebuilt", func(t *testing.T) {
		all := []string{"exec.jsonl", "foreign.jsonl", "own.jsonl"}
		for _, tc := range []struct {
			name  string
			spoil func(*storedIndex)
		}{
			{"other_version", func(i *storedIndex) { i.Version++ }},
			{"other_project", func(i *storedIndex) { i.Project = "other" }},
		} {
			t.Run(tc.name, func(t *testing.T) {
				_, root, dreamsDir, _ := layout(t)
				indexedPass(t, root, dreamsDir)
				idx, _ := readIndex(t, dreamsDir)
				tc.spoil(&idx)
				writeIndex(t, dreamsDir, idx)

				parsed, _ := indexedPass(t, root, dreamsDir)
				if !reflect.DeepEqual(parsed, all) {
					t.Errorf("parsed %v, want %v", parsed, all)
				}
				if rebuilt, _ := readIndex(t, dreamsDir); rebuilt.Version !=
					cfgDream.SessionIndexVersion || len(rebuilt.Files) != 2 {
					t.Errorf("index not rebuilt: %+v", rebuilt)
				}
			})
		}
		t.Run("corrupt", func(t *testing.T) {
			_, root, dreamsDir, _ := layout(t)
			if wrErr := writeFixture(filepath.Join(
				dreamsDir, cfgDream.FileSessionIndex,
			), "{not json"); wrErr != nil {
				t.Fatalf("write: %v", wrErr)
			}
			parsed, _ := indexedPass(t, root, dreamsDir)
			if !reflect.DeepEqual(parsed, all) {
				t.Errorf("parsed %v, want %v", parsed, all)
			}
			readIndex(t, dreamsDir)
		})
	})

	t.Run("guard_refuses_index_outside_ignored_dreams", func(t *testing.T) {
		home := isolateEpisodeEnv(t)
		root := t.TempDir()
		gitInitNoDreamsIgnore(t, root)
		dreamsDir := filepath.Join(root, cfgDir.Dreams)
		claudeTranscriptAt(t, home, "foreign.jsonl", "sess-foreign",
			t.TempDir(), "Fix the other fetch")

		_, findErr := dream.IndexedSessionFinder(
			dreamsDir, parser.FindSessionsForCWDFiltered,
		)(root)
		indexPath := filepath.Join(dreamsDir, cfgDream.FileSessionIndex)
		want := errDream.GuardRefused(errDream.Leak(indexPath).Error())
		if findErr == nil || findErr.Error() != want.Error() {
			t.Fatalf("error = %v, want %v", findErr, want)
		}
		if _, statErr := os.Stat(indexPath); !os.IsNotExist(statErr) {
			t.Errorf("refused index was written: %v", statErr)
		}
	})

	t.Run("default_finder_matches_plain_scan", func(t *testing.T) {
		_, root, dreamsDir, _ := layout(t)
		states := func(finder dream.SessionFinder) []string {
			t.Helper()
			res, err := dream.ScanAndSyncEpisodes(
				root, dreamsDir, "", nil, time.Hour, 50, 50, finder,
			)
			if err != nil {
				t.Fatalf("ScanAndSyncEpisodes: %v", err)
			}
			var out []string
			for _, st := range append(res.ProcessedStates, res.CleanStates...) {
				out = append(out, st.Path+" "+st.Hash)
			}
			slices.Sort(out)
			return out
		}

		plain := states(func(r string) ([]*entity.Session, error) {
			return parser.FindSessionsForCWD(r)
		})
		if len(plain) != 1 {
			t.Fatalf("plain scan states = %v, want sess-own only", plain)
		}
		for pass := 1; pass <= 2; pass++ {
			if got := states(nil); !reflect.DeepEqual(got, plain) {
				t.Errorf("pass %d states = %v, want %v", pass, got, plain)
			}
		}
		readIndex(t, dreamsDir)
	})
}
