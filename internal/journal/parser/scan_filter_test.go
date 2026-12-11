//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package parser

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/ActiveMemory/ctx/internal/entity"
)

// writeScanFixture writes one single-line Claude Code transcript per
// session ID under dir, plus a sidechain transcript under subagents/.
func writeScanFixture(t *testing.T, dir string, ids ...string) {
	t.Helper()
	line := `{"uuid":"m-%s","sessionId":"%s","slug":"s","type":"user",` +
		`"timestamp":"2026-01-20T08:00:00Z","cwd":"/test",` +
		`"version":"2.1.0","message":{"role":"user",` +
		`"content":[{"type":"text","text":"hi"}]}}`
	for _, id := range ids {
		path := filepath.Join(dir, id+".jsonl")
		body := []byte(fmt.Sprintf(line, id, id))
		if err := os.WriteFile(path, body, 0600); err != nil {
			t.Fatal(err)
		}
	}
	side := filepath.Join(dir, ids[0], "subagents")
	if err := os.MkdirAll(side, 0750); err != nil {
		t.Fatal(err)
	}
	agent := filepath.Join(side, "agent-a1.jsonl")
	body := []byte(fmt.Sprintf(line, "a1", ids[0]))
	if err := os.WriteFile(agent, body, 0600); err != nil {
		t.Fatal(err)
	}
}

func sessionIDs(sessions []*entity.Session) []string {
	ids := make([]string, 0, len(sessions))
	for _, s := range sessions {
		ids = append(ids, s.ID)
	}
	slices.Sort(ids)
	return ids
}

func TestScanDirectoryWithErrors_Keep(t *testing.T) {
	dir := t.TempDir()
	writeScanFixture(t, dir, "s1", "s2", "s3")

	t.Run("nil_keep_parses_every_file", func(t *testing.T) {
		sessions, parseErrs, err := ScanDirectoryWithErrors(dir, nil)
		if err != nil || len(parseErrs) != 0 {
			t.Fatalf("scan: err=%v parseErrs=%v", err, parseErrs)
		}
		want := []string{"s1", "s2", "s3"}
		if got := sessionIDs(sessions); !reflect.DeepEqual(got, want) {
			t.Errorf("sessions = %v, want %v", got, want)
		}
		plain, plainErr := ScanDirectory(dir, nil)
		if plainErr != nil {
			t.Fatal(plainErr)
		}
		if !reflect.DeepEqual(sessionIDs(plain), want) {
			t.Errorf("ScanDirectory = %v, want %v", sessionIDs(plain), want)
		}
	})

	t.Run("rejected_files_are_not_parsed", func(t *testing.T) {
		var seen []string
		keep := func(path string, info os.FileInfo) bool {
			seen = append(seen, filepath.Base(path))
			if info.Size() == 0 || info.IsDir() {
				t.Errorf("keep(%s): bad info %v", path, info)
			}
			return filepath.Base(path) == "s2.jsonl"
		}
		sessions, parseErrs, err := ScanDirectoryWithErrors(dir, keep)
		if err != nil || len(parseErrs) != 0 {
			t.Fatalf("scan: err=%v parseErrs=%v", err, parseErrs)
		}
		if got := sessionIDs(sessions); !reflect.DeepEqual(
			got, []string{"s2"},
		) {
			t.Errorf("sessions = %v, want [s2]", got)
		}
		slices.Sort(seen)
		want := []string{"s1.jsonl", "s2.jsonl", "s3.jsonl"}
		if !reflect.DeepEqual(seen, want) {
			t.Errorf("keep saw %v, want %v (never subagents/)", seen, want)
		}
		plain, plainErr := ScanDirectory(dir, keep)
		if plainErr != nil || !reflect.DeepEqual(
			sessionIDs(plain), []string{"s2"},
		) {
			t.Errorf("ScanDirectory = %v, %v; want [s2]",
				sessionIDs(plain), plainErr)
		}
	})
}

func TestCwdMatcher(t *testing.T) {
	sep := string(filepath.Separator)
	project := filepath.Join(sep, "home", "alice", "WORKSPACE", "proj")
	clone := filepath.Join(sep, "srv", "clone")
	macCopy := filepath.Join(sep, "Users", "bob", "WORKSPACE", "proj")
	other := filepath.Join(sep, "srv", "other")

	calls := map[string]int{}
	remote := func(dir string) string {
		calls[dir]++
		if dir == project || dir == clone {
			return "git@example.com:org/proj.git"
		}
		return ""
	}
	match := cwdMatcher(project, remote)

	cases := []struct {
		cwd  string
		want bool
	}{
		{clone, true},
		{other, false},
		{clone, true},
		{macCopy, true},
		{other, false},
		{project, true},
	}
	for i, c := range cases {
		got := match(&entity.Session{ID: fmt.Sprint(i), CWD: c.cwd})
		if got != c.want {
			t.Errorf("match(%s) = %v, want %v", c.cwd, got, c.want)
		}
	}
	for dir, n := range calls {
		if n != 1 {
			t.Errorf("remote(%s) called %d times, want 1", dir, n)
		}
	}
	if len(calls) != 4 {
		t.Errorf("remote looked up %d dirs, want 4: %v", len(calls), calls)
	}

	t.Run("exact_cwd_fallback_without_remote_or_home", func(t *testing.T) {
		looked := 0
		noRemote := func(string) string { looked++; return "" }
		exact := cwdMatcher(other, noRemote)
		if !exact(&entity.Session{CWD: other}) {
			t.Error("same cwd did not match")
		}
		if exact(&entity.Session{CWD: clone}) {
			t.Error("different cwd matched")
		}
		if looked != 1 {
			t.Errorf("remote called %d times, want 1 (project only)", looked)
		}
	})
}
