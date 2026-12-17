//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package freehandpostturn

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/cli/journal/core/index"
	cfgCtx "github.com/ActiveMemory/ctx/internal/config/ctx"
	cfgDir "github.com/ActiveMemory/ctx/internal/config/dir"
	cFlag "github.com/ActiveMemory/ctx/internal/config/flag"
	cfgFreeHand "github.com/ActiveMemory/ctx/internal/config/freehand"
	cfgGit "github.com/ActiveMemory/ctx/internal/config/git"
	cfgJournal "github.com/ActiveMemory/ctx/internal/config/journal"
	logWarn "github.com/ActiveMemory/ctx/internal/log/warn"
	"github.com/ActiveMemory/ctx/internal/rc"
)

// FreeHand 0.1.3 journal.jsonl records as its writer emits them
// (microsoft/FreeHand commit 76605265a2a4e86ded91e1491f138fb24df7fad2,
// Agent.journal in src/freehand/runtime/agent.py L885-L888: `ts`,
// `turn`, `kind`, then the call's fields, json.dumps): a user prompt
// (L1657) and its assistant reply (L1811) for each of two completed
// turns, and a reasoning record (L1152) that carries no user prose.
const (
	fhUser1     = `{"ts": 1796541312.408, "turn": 0, "kind": "user", "text": "List the files in this project.", "images": 0}`
	fhReply1    = `{"ts": 1796541319.876, "turn": 1, "kind": "assistant", "text": "The project has three files: README.md, go.mod and main.go."}`
	fhUser2     = `{"ts": 1796541395.121, "turn": 1, "kind": "user", "text": "Count the Go files.", "images": 0}`
	fhReply2    = `{"ts": 1796541401.404, "turn": 2, "kind": "assistant", "text": "There are 2 Go files in this repository."}`
	fhReasoning = `{"ts": 1796541316.931, "turn": 1, "kind": "reasoning", "text": "Listing the project directory to see its files."}`

	fhSessA = "20261206-101500-a1b2c3"
	fhSessB = "20261206-102000-d4e5f6"
)

// writeFreeHandSession lays out a session directory the way FreeHand's
// session.create (src/freehand/session.py L571, same commit) and
// Agent.journal do: session.json naming project as the repository
// (skipped when project is empty) and log/journal.jsonl holding
// records (skipped when there are none).
func writeFreeHandSession(
	t *testing.T, sessDir, project string, records ...string,
) {
	t.Helper()
	logDir := filepath.Join(sessDir, cfgFreeHand.DirLog)
	if mkErr := os.MkdirAll(logDir, 0o755); mkErr != nil {
		t.Fatalf("mkdir session log dir: %v", mkErr)
	}
	if project != "" {
		meta, marshalErr := json.MarshalIndent(map[string]any{
			"id":          filepath.Base(sessDir),
			"cwd":         project,
			"project":     project,
			"created":     "2026-12-06T10:15:00+0300",
			"interactive": true,
			"title":       "List project files",
		}, "", " ")
		if marshalErr != nil {
			t.Fatalf("marshal session.json: %v", marshalErr)
		}
		if writeErr := os.WriteFile(
			filepath.Join(sessDir, cfgFreeHand.FileSessionJSON),
			append(meta, '\n'), 0o644,
		); writeErr != nil {
			t.Fatalf("write session.json: %v", writeErr)
		}
	}
	if len(records) > 0 {
		appendRecords(t, sessDir, records...)
	}
}

// appendRecords appends journal.jsonl records to a session, as each
// completed FreeHand turn does.
func appendRecords(t *testing.T, sessDir string, records ...string) {
	t.Helper()
	f, openErr := os.OpenFile(
		filepath.Join(sessDir, cfgFreeHand.DirLog, cfgFreeHand.FileJournalJSONL),
		os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600,
	)
	if openErr != nil {
		t.Fatalf("open journal.jsonl: %v", openErr)
	}
	if _, writeErr := f.WriteString(strings.Join(records, "\n") + "\n"); writeErr != nil {
		t.Fatalf("append journal.jsonl: %v", writeErr)
	}
	if closeErr := f.Close(); closeErr != nil {
		t.Fatalf("close journal.jsonl: %v", closeErr)
	}
}

// makeCtxRepo returns a git repository root that holds a .context/
// initialized the way ctx init leaves it (every required file).
func makeCtxRepo(t *testing.T) string {
	t.Helper()
	repo := t.TempDir()
	for _, name := range []string{cfgGit.DotDir, cfgDir.Context} {
		if mkErr := os.Mkdir(filepath.Join(repo, name), 0o755); mkErr != nil {
			t.Fatalf("mkdir %s: %v", name, mkErr)
		}
	}
	for _, f := range cfgCtx.FilesRequired {
		if writeErr := os.WriteFile(
			filepath.Join(repo, cfgDir.Context, f), []byte("# "+f+"\n"), 0o600,
		); writeErr != nil {
			t.Fatalf("write %s: %v", f, writeErr)
		}
	}
	return repo
}

func evalPath(t *testing.T, p string) string {
	t.Helper()
	resolved, evalErr := filepath.EvalSymlinks(p)
	if evalErr != nil {
		return filepath.Clean(p)
	}
	return filepath.Clean(resolved)
}

func makePayloadJSON(t *testing.T, cwd string) string {
	t.Helper()
	raw, marshalErr := json.Marshal(map[string]any{
		"event":   "post_turn",
		"session": "fh-session-123",
		"cwd":     cwd,
		"extra":   true,
	})
	if marshalErr != nil {
		t.Fatalf("marshal payload: %v", marshalErr)
	}
	return string(raw)
}

func TestResolveContextRoot(t *testing.T) {
	t.Run("repo root with git dir and context", func(t *testing.T) {
		repo := t.TempDir()
		if mkErr := os.Mkdir(filepath.Join(repo, cfgGit.DotDir), 0o755); mkErr != nil {
			t.Fatalf("mkdir .git: %v", mkErr)
		}
		if mkErr := os.Mkdir(filepath.Join(repo, cfgDir.Context), 0o755); mkErr != nil {
			t.Fatalf("mkdir .context: %v", mkErr)
		}

		got, ok := ResolveContextRoot(repo)
		if !ok {
			t.Fatal("expected ok=true, got false")
		}
		if evalPath(t, got) != evalPath(t, repo) {
			t.Errorf("got %q, want %q", got, repo)
		}
	})

	t.Run("nested subdir resolves to repo root", func(t *testing.T) {
		repo := t.TempDir()
		if mkErr := os.Mkdir(filepath.Join(repo, cfgGit.DotDir), 0o755); mkErr != nil {
			t.Fatalf("mkdir .git: %v", mkErr)
		}
		if mkErr := os.Mkdir(filepath.Join(repo, cfgDir.Context), 0o755); mkErr != nil {
			t.Fatalf("mkdir .context: %v", mkErr)
		}
		nested := filepath.Join(repo, "a", "b", "c")
		if mkErr := os.MkdirAll(nested, 0o755); mkErr != nil {
			t.Fatalf("mkdirAll nested: %v", mkErr)
		}

		got, ok := ResolveContextRoot(nested)
		if !ok {
			t.Fatal("expected ok=true, got false")
		}
		if evalPath(t, got) != evalPath(t, repo) {
			t.Errorf("got %q, want %q", got, repo)
		}
	})

	t.Run("worktree git file with context", func(t *testing.T) {
		wt := t.TempDir()
		gitFile := filepath.Join(wt, cfgGit.DotDir)
		if writeErr := os.WriteFile(gitFile, []byte("gitdir: /tmp/main/.git/worktrees/wt\n"), 0o644); writeErr != nil {
			t.Fatalf("write .git file: %v", writeErr)
		}
		if mkErr := os.Mkdir(filepath.Join(wt, cfgDir.Context), 0o755); mkErr != nil {
			t.Fatalf("mkdir .context: %v", mkErr)
		}
		sub := filepath.Join(wt, "pkg", "sub")
		if mkErr := os.MkdirAll(sub, 0o755); mkErr != nil {
			t.Fatalf("mkdirAll sub: %v", mkErr)
		}

		got, ok := ResolveContextRoot(sub)
		if !ok {
			t.Fatal("expected ok=true for worktree, got false")
		}
		if evalPath(t, got) != evalPath(t, wt) {
			t.Errorf("got %q, want %q", got, wt)
		}
	})

	t.Run("stops at non-ctx git dir boundary", func(t *testing.T) {
		outer := t.TempDir()
		if mkErr := os.Mkdir(filepath.Join(outer, cfgGit.DotDir), 0o755); mkErr != nil {
			t.Fatalf("mkdir outer .git: %v", mkErr)
		}
		if mkErr := os.Mkdir(filepath.Join(outer, cfgDir.Context), 0o755); mkErr != nil {
			t.Fatalf("mkdir outer .context: %v", mkErr)
		}
		inner := filepath.Join(outer, "other-repo")
		if mkErr := os.MkdirAll(filepath.Join(inner, cfgGit.DotDir), 0o755); mkErr != nil {
			t.Fatalf("mkdir inner .git: %v", mkErr)
		}
		sub := filepath.Join(inner, "src", "app")
		if mkErr := os.MkdirAll(sub, 0o755); mkErr != nil {
			t.Fatalf("mkdirAll sub: %v", mkErr)
		}

		got, ok := ResolveContextRoot(sub)
		if ok || got != "" {
			t.Errorf("got (%q, %v), want (\"\", false) at git boundary", got, ok)
		}
	})

	t.Run("stops at non-ctx worktree git file boundary", func(t *testing.T) {
		outer := t.TempDir()
		if mkErr := os.Mkdir(filepath.Join(outer, cfgGit.DotDir), 0o755); mkErr != nil {
			t.Fatalf("mkdir outer .git: %v", mkErr)
		}
		if mkErr := os.Mkdir(filepath.Join(outer, cfgDir.Context), 0o755); mkErr != nil {
			t.Fatalf("mkdir outer .context: %v", mkErr)
		}
		inner := filepath.Join(outer, "other-wt")
		if mkErr := os.MkdirAll(inner, 0o755); mkErr != nil {
			t.Fatalf("mkdir inner: %v", mkErr)
		}
		if writeErr := os.WriteFile(filepath.Join(inner, cfgGit.DotDir), []byte("gitdir: /tmp/other\n"), 0o644); writeErr != nil {
			t.Fatalf("write inner .git file: %v", writeErr)
		}
		sub := filepath.Join(inner, "sub")
		if mkErr := os.MkdirAll(sub, 0o755); mkErr != nil {
			t.Fatalf("mkdir sub: %v", mkErr)
		}

		got, ok := ResolveContextRoot(sub)
		if ok || got != "" {
			t.Errorf("got (%q, %v), want (\"\", false) at worktree boundary", got, ok)
		}
	})

	t.Run("context file instead of directory is ignored", func(t *testing.T) {
		repo := t.TempDir()
		if mkErr := os.Mkdir(filepath.Join(repo, cfgGit.DotDir), 0o755); mkErr != nil {
			t.Fatalf("mkdir .git: %v", mkErr)
		}
		if writeErr := os.WriteFile(filepath.Join(repo, cfgDir.Context), []byte("not a dir"), 0o644); writeErr != nil {
			t.Fatalf("write .context file: %v", writeErr)
		}

		got, ok := ResolveContextRoot(repo)
		if ok || got != "" {
			t.Errorf("got (%q, %v), want (\"\", false) when .context is a file", got, ok)
		}
	})

	t.Run("context dir without git returns false", func(t *testing.T) {
		root := t.TempDir()
		if mkErr := os.Mkdir(filepath.Join(root, cfgDir.Context), 0o755); mkErr != nil {
			t.Fatalf("mkdir .context: %v", mkErr)
		}
		sub := filepath.Join(root, "deep", "dir")
		if mkErr := os.MkdirAll(sub, 0o755); mkErr != nil {
			t.Fatalf("mkdirAll sub: %v", mkErr)
		}

		got, ok := ResolveContextRoot(sub)
		if ok || got != "" {
			t.Errorf("got (%q, %v), want (\"\", false) when .git is absent", got, ok)
		}
	})

	t.Run("skips stray nested context and resolves repo root", func(t *testing.T) {
		repo := t.TempDir()
		if mkErr := os.Mkdir(filepath.Join(repo, cfgGit.DotDir), 0o755); mkErr != nil {
			t.Fatalf("mkdir .git: %v", mkErr)
		}
		if mkErr := os.Mkdir(filepath.Join(repo, cfgDir.Context), 0o755); mkErr != nil {
			t.Fatalf("mkdir repo .context: %v", mkErr)
		}
		sub := filepath.Join(repo, "sub")
		if mkErr := os.MkdirAll(filepath.Join(sub, cfgDir.Context), 0o755); mkErr != nil {
			t.Fatalf("mkdir stray sub/.context: %v", mkErr)
		}
		leaf := filepath.Join(sub, "leaf")
		if mkErr := os.MkdirAll(leaf, 0o755); mkErr != nil {
			t.Fatalf("mkdir leaf: %v", mkErr)
		}

		got, ok := ResolveContextRoot(leaf)
		if !ok {
			t.Fatal("expected ok=true, got false")
		}
		if evalPath(t, got) != evalPath(t, repo) {
			t.Errorf("got %q, want repo root %q (skipping stray sub/.context)", got, repo)
		}
	})

	t.Run("skips stray nested context when repo lacks root context", func(t *testing.T) {
		repo := t.TempDir()
		if mkErr := os.Mkdir(filepath.Join(repo, cfgGit.DotDir), 0o755); mkErr != nil {
			t.Fatalf("mkdir .git: %v", mkErr)
		}
		sub := filepath.Join(repo, "sub")
		if mkErr := os.MkdirAll(filepath.Join(sub, cfgDir.Context), 0o755); mkErr != nil {
			t.Fatalf("mkdir stray sub/.context: %v", mkErr)
		}
		leaf := filepath.Join(sub, "leaf")
		if mkErr := os.MkdirAll(leaf, 0o755); mkErr != nil {
			t.Fatalf("mkdir leaf: %v", mkErr)
		}

		got, ok := ResolveContextRoot(leaf)
		if ok || got != "" {
			t.Errorf("got (%q, %v), want (\"\", false) when only sub/.context exists", got, ok)
		}
	})

	t.Run("absent context returns false", func(t *testing.T) {
		plain := t.TempDir()
		if mkErr := os.Mkdir(filepath.Join(plain, cfgGit.DotDir), 0o755); mkErr != nil {
			t.Fatalf("mkdir .git: %v", mkErr)
		}
		sub := filepath.Join(plain, "nested")
		if mkErr := os.MkdirAll(sub, 0o755); mkErr != nil {
			t.Fatalf("mkdir nested: %v", mkErr)
		}

		got, ok := ResolveContextRoot(sub)
		if ok || got != "" {
			t.Errorf("got (%q, %v), want (\"\", false)", got, ok)
		}
	})

	t.Run("empty and whitespace startDir", func(t *testing.T) {
		for _, input := range []string{"", "   ", "\t\n"} {
			got, ok := ResolveContextRoot(input)
			if ok || got != "" {
				t.Errorf("ResolveContextRoot(%q) = (%q, %v), want (\"\", false)", input, got, ok)
			}
		}
	})
}

func TestRunSpawnsFromNestedPayloadCWD(t *testing.T) {
	repo := t.TempDir()
	if mkErr := os.Mkdir(filepath.Join(repo, cfgGit.DotDir), 0o755); mkErr != nil {
		t.Fatalf("mkdir .git: %v", mkErr)
	}
	if mkErr := os.Mkdir(filepath.Join(repo, cfgDir.Context), 0o755); mkErr != nil {
		t.Fatalf("mkdir .context: %v", mkErr)
	}
	nested := filepath.Join(repo, "internal", "pkg")
	if mkErr := os.MkdirAll(nested, 0o755); mkErr != nil {
		t.Fatalf("mkdirAll nested: %v", mkErr)
	}
	// No session.json: the payload cwd locates the repository.
	fhHome := t.TempDir()
	t.Setenv(cfgFreeHand.EnvHome, fhHome)
	writeFreeHandSession(t,
		filepath.Join(fhHome, cfgFreeHand.DirSessions, "fh-session-123"), "",
		fhUser1, fhReply1,
	)

	var calls int
	var gotDir string
	var gotBin string
	var gotArgs []string
	spawner := func(dir, binPath string, args []string) (int, error) {
		calls++
		gotDir = dir
		gotBin = binPath
		gotArgs = append([]string(nil), args...)
		return 4242, nil
	}

	payload := makePayloadJSON(t, "  "+nested+"  ")
	if runErr := Run(strings.NewReader(payload), spawner); runErr != nil {
		t.Fatalf("Run returned error: %v", runErr)
	}

	if calls != 1 {
		t.Fatalf("spawner called %d times, want 1", calls)
	}
	if evalPath(t, gotDir) != evalPath(t, repo) {
		t.Errorf("spawner dir = %q, want %q", gotDir, repo)
	}
	if gotBin == "" {
		t.Error("spawner binPath is empty")
	}
	wantArgs := []string{
		cfgFreeHand.CmdSystem,
		cfgFreeHand.CmdFreeHandPostTurn,
		cFlag.PrefixLong + cFlag.SessionID,
		"fh-session-123",
	}
	if !reflect.DeepEqual(gotArgs, wantArgs) {
		t.Errorf("spawner args = %v, want %v", gotArgs, wantArgs)
	}
}

func TestRunNoOpWithoutContext(t *testing.T) {
	repo := t.TempDir()
	if mkErr := os.Mkdir(filepath.Join(repo, cfgGit.DotDir), 0o755); mkErr != nil {
		t.Fatalf("mkdir .git: %v", mkErr)
	}
	sub := filepath.Join(repo, "sub")
	if mkErr := os.MkdirAll(sub, 0o755); mkErr != nil {
		t.Fatalf("mkdir sub: %v", mkErr)
	}
	// The session exists, so the missing .context/ is what stops it.
	fhHome := t.TempDir()
	t.Setenv(cfgFreeHand.EnvHome, fhHome)
	writeFreeHandSession(t,
		filepath.Join(fhHome, cfgFreeHand.DirSessions, "fh-session-123"), "",
		fhUser1, fhReply1,
	)

	calls := 0
	spawner := func(_, _ string, _ []string) (int, error) {
		calls++
		return 1, nil
	}

	start := time.Now()
	payload := makePayloadJSON(t, sub)
	if runErr := Run(strings.NewReader(payload), spawner); runErr != nil {
		t.Fatalf("Run returned error: %v", runErr)
	}
	elapsed := time.Since(start)

	if calls != 0 {
		t.Errorf("spawner called %d times, want 0", calls)
	}
	if elapsed > 500*time.Millisecond {
		t.Errorf("no-op took %v, expected fast return", elapsed)
	}
}

func TestRunToleratesMalformedAndEmptyStdin(t *testing.T) {
	repo := t.TempDir()
	if mkErr := os.Mkdir(filepath.Join(repo, cfgGit.DotDir), 0o755); mkErr != nil {
		t.Fatalf("mkdir .git: %v", mkErr)
	}
	if mkErr := os.Mkdir(filepath.Join(repo, cfgDir.Context), 0o755); mkErr != nil {
		t.Fatalf("mkdir .context: %v", mkErr)
	}
	nested := filepath.Join(repo, "sub", "leaf")
	if mkErr := os.MkdirAll(nested, 0o755); mkErr != nil {
		t.Fatalf("mkdirAll nested: %v", mkErr)
	}
	t.Setenv(cfgFreeHand.EnvHome, t.TempDir())

	origDir, wdErr := os.Getwd()
	if wdErr != nil {
		t.Fatalf("getwd: %v", wdErr)
	}
	if chdirErr := os.Chdir(nested); chdirErr != nil {
		t.Fatalf("chdir: %v", chdirErr)
	}
	t.Cleanup(func() {
		if err := os.Chdir(origDir); err != nil {
			t.Log(err)
		}
	})

	oversized := `{"cwd":"` + strings.Repeat("a", cfgFreeHand.MaxStdinBytes+1024) + `"}`
	var nilFile *os.File

	cases := []struct {
		name   string
		reader io.Reader
	}{
		{name: "empty reader", reader: strings.NewReader("")},
		{name: "nil reader", reader: nil},
		{name: "typed nil os.File", reader: nilFile},
		{name: "malformed json", reader: strings.NewReader("{not json")},
		{name: "json array", reader: strings.NewReader("[1,2,3]")},
		{name: "missing cwd field", reader: strings.NewReader(`{"event":"post_turn"}`)},
		{name: "whitespace cwd field", reader: strings.NewReader(`{"cwd":"   "}`)},
		{name: "oversized json", reader: strings.NewReader(oversized)},
	}

	// Even from inside a ctx repository, a payload without a session
	// names nothing to import.
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			spawner := func(_, _ string, _ []string) (int, error) {
				calls++
				return 100, nil
			}

			if runErr := Run(tc.reader, spawner); runErr != nil {
				t.Fatalf("Run returned error: %v", runErr)
			}
			if calls != 0 {
				t.Fatalf("spawner called %d times, want 0 (no session)", calls)
			}
		})
	}
}

func TestRunSpawnErrorWarnsAndReturnsNil(t *testing.T) {
	repo := t.TempDir()
	if mkErr := os.Mkdir(filepath.Join(repo, cfgGit.DotDir), 0o755); mkErr != nil {
		t.Fatalf("mkdir .git: %v", mkErr)
	}
	if mkErr := os.Mkdir(filepath.Join(repo, cfgDir.Context), 0o755); mkErr != nil {
		t.Fatalf("mkdir .context: %v", mkErr)
	}
	fhHome := t.TempDir()
	t.Setenv(cfgFreeHand.EnvHome, fhHome)
	writeFreeHandSession(t,
		filepath.Join(fhHome, cfgFreeHand.DirSessions, "fh-session-123"), "",
		fhUser1, fhReply1,
	)

	var warnBuf bytes.Buffer
	restore := logWarn.SetSink(&warnBuf)
	defer restore()

	spawner := func(_, _ string, _ []string) (int, error) {
		return 0, os.ErrPermission
	}

	payload := makePayloadJSON(t, repo)
	if runErr := Run(strings.NewReader(payload), spawner); runErr != nil {
		t.Fatalf("Run returned error on spawn failure: %v", runErr)
	}

	gotWarn := warnBuf.String()
	if !strings.Contains(gotWarn, cfgFreeHand.CmdFreeHandPostTurn) {
		t.Errorf("warning %q missing %q", gotWarn, cfgFreeHand.CmdFreeHandPostTurn)
	}
	if !strings.Contains(gotWarn, os.ErrPermission.Error()) {
		t.Errorf("warning %q missing error %q", gotWarn, os.ErrPermission.Error())
	}
}

func TestRunTimesOutOnUnclosedPipe(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping 2s stdin timeout test in short mode")
	}

	nonCtx := t.TempDir()
	if mkErr := os.Mkdir(filepath.Join(nonCtx, cfgGit.DotDir), 0o755); mkErr != nil {
		t.Fatalf("mkdir .git: %v", mkErr)
	}
	origDir, wdErr := os.Getwd()
	if wdErr != nil {
		t.Fatalf("getwd: %v", wdErr)
	}
	if chdirErr := os.Chdir(nonCtx); chdirErr != nil {
		t.Fatalf("chdir: %v", chdirErr)
	}
	t.Cleanup(func() {
		if err := os.Chdir(origDir); err != nil {
			t.Log(err)
		}
	})

	r, w, pipeErr := os.Pipe()
	if pipeErr != nil {
		t.Fatalf("os.Pipe: %v", pipeErr)
	}
	t.Cleanup(func() {
		if err := w.Close(); err != nil {
			t.Log(err)
		}
		if err := r.Close(); err != nil {
			t.Log(err)
		}
	})

	calls := 0
	spawner := func(_, _ string, _ []string) (int, error) {
		calls++
		return 1, nil
	}

	start := time.Now()
	if runErr := Run(r, spawner); runErr != nil {
		t.Fatalf("Run returned error: %v", runErr)
	}
	elapsed := time.Since(start)

	if calls != 0 {
		t.Errorf("spawner called %d times, want 0", calls)
	}
	maxWait := time.Duration(cfgFreeHand.StdinReadTimeoutSec+2) * time.Second
	if elapsed > maxWait {
		t.Errorf("timeout took %v, exceeded bound %v", elapsed, maxWait)
	}
}

func TestRunPrefersSessionProjectOverWorktreeCWD(t *testing.T) {
	fhHome := t.TempDir()
	t.Setenv(cfgFreeHand.EnvHome, fhHome)

	mainRepo := t.TempDir()
	if mkErr := os.Mkdir(filepath.Join(mainRepo, cfgGit.DotDir), 0o755); mkErr != nil {
		t.Fatalf("mkdir main .git: %v", mkErr)
	}
	if mkErr := os.Mkdir(filepath.Join(mainRepo, cfgDir.Context), 0o755); mkErr != nil {
		t.Fatalf("mkdir main .context: %v", mkErr)
	}

	wtDir := t.TempDir()
	if writeErr := os.WriteFile(
		filepath.Join(wtDir, cfgGit.DotDir),
		[]byte("gitdir: "+filepath.Join(mainRepo, cfgGit.DotDir, "worktrees", "wt")+"\n"),
		0o644,
	); writeErr != nil {
		t.Fatalf("write wt .git: %v", writeErr)
	}
	if mkErr := os.Mkdir(filepath.Join(wtDir, cfgDir.Context), 0o755); mkErr != nil {
		t.Fatalf("mkdir wt .context: %v", mkErr)
	}

	const sessID = "20261206-180000-abc123"
	writeFreeHandSession(t,
		filepath.Join(fhHome, cfgFreeHand.DirSessions, sessID), mainRepo,
		fhUser1, fhReply1,
	)

	payloadRaw, marshalErr := json.Marshal(map[string]any{
		"event":   "post_turn",
		"session": sessID,
		"cwd":     wtDir,
	})
	if marshalErr != nil {
		t.Fatalf("marshal payload: %v", marshalErr)
	}

	var calls int
	var gotDir string
	var gotArgs []string
	spawner := func(dir, _ string, args []string) (int, error) {
		calls++
		gotDir = dir
		gotArgs = append([]string(nil), args...)
		return 1001, nil
	}

	if runErr := Run(bytes.NewReader(payloadRaw), spawner); runErr != nil {
		t.Fatalf("Run returned error: %v", runErr)
	}
	if calls != 1 {
		t.Fatalf("spawner called %d times, want 1", calls)
	}
	if evalPath(t, gotDir) != evalPath(t, mainRepo) {
		t.Errorf("spawner dir = %q, want main repo %q (not worktree %q)", gotDir, mainRepo, wtDir)
	}
	wantArgs := []string{
		cfgFreeHand.CmdSystem,
		cfgFreeHand.CmdFreeHandPostTurn,
		cFlag.PrefixLong + cFlag.SessionID,
		sessID,
	}
	if !reflect.DeepEqual(gotArgs, wantArgs) {
		t.Errorf("spawner args = %v, want %v", gotArgs, wantArgs)
	}
}

func TestRunSkipsSessionWithoutJournal(t *testing.T) {
	fhHome := t.TempDir()
	t.Setenv(cfgFreeHand.EnvHome, fhHome)
	repo := makeCtxRepo(t)
	// session.json only: the session has journaled nothing yet.
	writeFreeHandSession(t,
		filepath.Join(fhHome, cfgFreeHand.DirSessions, "fh-session-123"), repo,
	)

	calls := 0
	spawner := func(_, _ string, _ []string) (int, error) {
		calls++
		return 1, nil
	}
	payload := makePayloadJSON(t, repo)
	if runErr := Run(strings.NewReader(payload), spawner); runErr != nil {
		t.Fatalf("Run returned error: %v", runErr)
	}
	if calls != 0 {
		t.Errorf("spawner called %d times, want 0 (no journal.jsonl)", calls)
	}
}

// unsafeSessionIDs are payload session IDs that must never be joined
// under $FREEHAND_HOME/sessions/.
var unsafeSessionIDs = []string{"../evil", `..\evil`, "nested/evil", ".", ".."}

// plantDecoySessions writes a journaled session, naming project as its
// repository, wherever an unsafe ID would resolve if it were joined
// under $FREEHAND_HOME/sessions/.
func plantDecoySessions(t *testing.T, fhHome, project string) {
	t.Helper()
	sessions := filepath.Join(fhHome, cfgFreeHand.DirSessions)
	for _, decoy := range []string{
		filepath.Join(fhHome, "evil"),
		filepath.Join(sessions, `..\evil`),
		filepath.Join(sessions, "nested", "evil"),
		sessions,
		fhHome,
	} {
		writeFreeHandSession(t, decoy, project, fhUser1, fhReply1)
	}
}

func TestRunRejectsUnsafeSessionIDTraversal(t *testing.T) {
	fhHome := t.TempDir()
	t.Setenv(cfgFreeHand.EnvHome, fhHome)
	plantDecoySessions(t, fhHome, makeCtxRepo(t))
	realRepo := makeCtxRepo(t)

	for _, badSession := range unsafeSessionIDs {
		t.Run(badSession, func(t *testing.T) {
			payloadRaw, mErr := json.Marshal(map[string]any{
				"event":   "post_turn",
				"session": badSession,
				"cwd":     realRepo,
			})
			if mErr != nil {
				t.Fatalf("marshal payload: %v", mErr)
			}

			calls := 0
			spawner := func(_, _ string, _ []string) (int, error) {
				calls++
				return 1002, nil
			}
			if runErr := Run(bytes.NewReader(payloadRaw), spawner); runErr != nil {
				t.Fatalf("Run returned error: %v", runErr)
			}
			if calls != 0 {
				t.Errorf("spawner called %d times, want 0 (unsafe ID)", calls)
			}
		})
	}
}

// importFixture isolates every home ImportSession could read, makes a
// fresh ctx repository the working directory (the detached worker runs
// in the repository root), and returns the FreeHand home, the
// repository root and a command whose output is discarded.
func importFixture(t *testing.T) (fhHome, repo string, cmd *cobra.Command) {
	t.Helper()
	userHome := t.TempDir()
	t.Setenv("HOME", userHome)
	t.Setenv("USERPROFILE", userHome)
	fhHome = t.TempDir()
	t.Setenv(cfgFreeHand.EnvHome, fhHome)
	repo = makeCtxRepo(t)
	t.Chdir(repo)
	rc.Reset()
	t.Cleanup(rc.Reset)
	restore := logWarn.SetSink(io.Discard)
	t.Cleanup(restore)
	cmd = &cobra.Command{}
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	return fhHome, repo, cmd
}

// journalEntry returns the path of the journal entry imported for
// sessionID, failing the test when there is none.
func journalEntry(t *testing.T, repo, sessionID string) string {
	t.Helper()
	journalDir := filepath.Join(repo, cfgDir.Context, cfgDir.Journal)
	name := index.Session(journalDir)[sessionID]
	if name == "" {
		t.Fatalf("no journal entry for session %s", sessionID)
	}
	return filepath.Join(journalDir, name)
}

// readText returns the content of path, failing the test on error.
func readText(t *testing.T, path string) string {
	t.Helper()
	data, readErr := os.ReadFile(path)
	if readErr != nil {
		t.Fatalf("read %s: %v", path, readErr)
	}
	return string(data)
}

func TestImportSessionWritesOnlyTheNamedSession(t *testing.T) {
	fhHome, repo, cmd := importFixture(t)
	sessions := filepath.Join(fhHome, cfgFreeHand.DirSessions)
	writeFreeHandSession(t, filepath.Join(sessions, fhSessA), repo,
		fhUser1, fhReply1)
	writeFreeHandSession(t, filepath.Join(sessions, fhSessB), repo,
		fhUser2, fhReply2)

	// A Claude Code transcript of the same repository, where a
	// project-wide `ctx journal import --all` would find it.
	userHome, homeErr := os.UserHomeDir()
	if homeErr != nil {
		t.Fatalf("user home: %v", homeErr)
	}
	claudeDir := filepath.Join(userHome, cfgDir.Claude, cfgDir.Projects, "p")
	if mkErr := os.MkdirAll(claudeDir, 0o755); mkErr != nil {
		t.Fatalf("mkdir claude projects: %v", mkErr)
	}
	claudeLine, marshalErr := json.Marshal(map[string]any{
		"uuid":      "u1",
		"sessionId": "cc-other",
		"slug":      "cc",
		"type":      "user",
		"timestamp": "2026-12-06T10:00:00Z",
		"cwd":       repo,
		"version":   "2.1.0",
		"message": map[string]any{
			"role": "user",
			"content": []map[string]any{
				{"type": "text", "text": "A Claude Code session."},
			},
		},
	})
	if marshalErr != nil {
		t.Fatalf("marshal claude line: %v", marshalErr)
	}
	if writeErr := os.WriteFile(
		filepath.Join(claudeDir, "cc-other.jsonl"),
		append(claudeLine, '\n'), 0o644,
	); writeErr != nil {
		t.Fatalf("write claude transcript: %v", writeErr)
	}

	if importErr := ImportSession(cmd, fhSessA); importErr != nil {
		t.Fatalf("ImportSession: %v", importErr)
	}

	imported := index.Session(
		filepath.Join(repo, cfgDir.Context, cfgDir.Journal),
	)
	if len(imported) != 1 || imported[fhSessA] == "" {
		t.Fatalf("journal entries = %v, want only session %s",
			imported, fhSessA)
	}
	entry := readText(t, journalEntry(t, repo, fhSessA))
	if !strings.Contains(entry, "README.md, go.mod and main.go") {
		t.Errorf("entry misses the assistant reply:\n%s", entry)
	}
}

func TestImportSessionRerendersGrownSession(t *testing.T) {
	fhHome, repo, cmd := importFixture(t)
	sessDir := filepath.Join(fhHome, cfgFreeHand.DirSessions, fhSessA)
	writeFreeHandSession(t, sessDir, repo, fhUser1, fhReply1)

	if importErr := ImportSession(cmd, fhSessA); importErr != nil {
		t.Fatalf("first ImportSession: %v", importErr)
	}
	entry := journalEntry(t, repo, fhSessA)
	const grownReply = "There are 2 Go files in this repository."
	if strings.Contains(readText(t, entry), grownReply) {
		t.Fatal("entry holds the second turn before it was journaled")
	}

	// The next completed turn appends to the same journal.
	appendRecords(t, sessDir, fhUser2, fhReply2)
	if importErr := ImportSession(cmd, fhSessA); importErr != nil {
		t.Fatalf("second ImportSession: %v", importErr)
	}
	if got := readText(t, entry); !strings.Contains(got, grownReply) {
		t.Errorf("grown entry misses the second turn:\n%s", got)
	}
}

func TestImportSessionKeepsHandEditedEntry(t *testing.T) {
	fhHome, repo, cmd := importFixture(t)
	sessDir := filepath.Join(fhHome, cfgFreeHand.DirSessions, fhSessA)
	writeFreeHandSession(t, sessDir, repo, fhUser1, fhReply1)

	if importErr := ImportSession(cmd, fhSessA); importErr != nil {
		t.Fatalf("first ImportSession: %v", importErr)
	}
	entry := journalEntry(t, repo, fhSessA)
	edited := readText(t, entry) + "\n> A note written by hand.\n"
	if writeErr := os.WriteFile(entry, []byte(edited), 0o644); writeErr != nil {
		t.Fatalf("hand-edit entry: %v", writeErr)
	}

	// The session grows after the hand edit; the edit must survive.
	appendRecords(t, sessDir, fhUser2, fhReply2)
	if importErr := ImportSession(cmd, fhSessA); importErr != nil {
		t.Fatalf("second ImportSession: %v", importErr)
	}
	if got := readText(t, entry); got != edited {
		t.Errorf("hand-edited entry was rewritten:\n%s", got)
	}
}

func TestImportSessionImportsNothingForUnsafeOrEmptySessions(t *testing.T) {
	fhHome, repo, cmd := importFixture(t)
	plantDecoySessions(t, fhHome, repo)
	writeFreeHandSession(t,
		filepath.Join(fhHome, cfgFreeHand.DirSessions, "no-prose"), repo,
		fhReasoning,
	)
	journalDir := filepath.Join(repo, cfgDir.Context, cfgDir.Journal)

	ids := append([]string{"", "missing-session", "no-prose"},
		unsafeSessionIDs...)
	for _, id := range ids {
		t.Run(id, func(t *testing.T) {
			if importErr := ImportSession(cmd, id); importErr != nil {
				t.Fatalf("ImportSession(%q) = %v, want nil", id, importErr)
			}
			if _, statErr := os.Stat(journalDir); !errors.Is(
				statErr, fs.ErrNotExist,
			) {
				t.Errorf("ImportSession(%q) created %s (stat: %v)",
					id, journalDir, statErr)
			}
		})
	}
}

func TestImportSessionSkipsUninitializedContext(t *testing.T) {
	fhHome, repo, cmd := importFixture(t)
	// A .context/ that ctx init never filled, such as another tool's.
	ctxDir := filepath.Join(repo, cfgDir.Context)
	for _, f := range cfgCtx.FilesRequired {
		if rmErr := os.Remove(filepath.Join(ctxDir, f)); rmErr != nil {
			t.Fatalf("remove %s: %v", f, rmErr)
		}
	}
	writeFreeHandSession(t,
		filepath.Join(fhHome, cfgFreeHand.DirSessions, fhSessA), repo,
		fhUser1, fhReply1,
	)

	if importErr := ImportSession(cmd, fhSessA); importErr != nil {
		t.Fatalf("ImportSession = %v, want nil", importErr)
	}
	// No journal/ also means no journal/.state.json.
	journalDir := filepath.Join(ctxDir, cfgDir.Journal)
	if _, statErr := os.Stat(journalDir); !errors.Is(
		statErr, fs.ErrNotExist,
	) {
		t.Errorf("ImportSession created %s (stat: %v)", journalDir, statErr)
	}
}

func TestImportSessionWarnsMissingJournal(t *testing.T) {
	fhHome, _, cmd := importFixture(t)
	var warnBuf bytes.Buffer
	restore := logWarn.SetSink(&warnBuf)
	t.Cleanup(restore)

	missing := filepath.Join(fhHome, cfgFreeHand.DirSessions,
		"missing-session", cfgFreeHand.DirLog, cfgFreeHand.FileJournalJSONL)
	_, statErr := os.Stat(missing)
	if statErr == nil {
		t.Fatalf("fixture: %s exists", missing)
	}

	if importErr := ImportSession(cmd, "missing-session"); importErr != nil {
		t.Fatalf("ImportSession = %v, want nil", importErr)
	}
	if got := warnBuf.String(); !strings.Contains(got, statErr.Error()) {
		t.Errorf("warning = %q, want the missing journal reported (%q)",
			got, statErr.Error())
	}
}

func TestImportSessionRespectsImportLock(t *testing.T) {
	t.Run("fresh lock skips without writing state", func(t *testing.T) {
		fhHome, repo, cmd := importFixture(t)
		writeFreeHandSession(t,
			filepath.Join(fhHome, cfgFreeHand.DirSessions, fhSessA), repo,
			fhUser1, fhReply1,
		)
		journalDir := filepath.Join(repo, cfgDir.Context, cfgDir.Journal)
		if mkErr := os.MkdirAll(journalDir, 0o755); mkErr != nil {
			t.Fatalf("mkdir journal: %v", mkErr)
		}
		statePath := filepath.Join(journalDir, ".state.json")
		sentinel := []byte("{\"sentinel\":true}\n")
		if writeErr := os.WriteFile(statePath, sentinel, 0o600); writeErr != nil {
			t.Fatalf("write sentinel state: %v", writeErr)
		}
		lockPath := filepath.Join(journalDir, cfgJournal.FileLock)
		if writeErr := os.WriteFile(lockPath, []byte("123\n"), 0o600); writeErr != nil {
			t.Fatalf("write lock: %v", writeErr)
		}

		if importErr := ImportSession(cmd, fhSessA); importErr != nil {
			t.Fatalf("ImportSession = %v, want nil", importErr)
		}
		if got := index.Session(journalDir); len(got) != 0 {
			t.Fatalf("imported under fresh lock: %v", got)
		}
		if got := readText(t, statePath); got != string(sentinel) {
			t.Fatalf("state modified under fresh lock: %q", got)
		}
		if _, statErr := os.Stat(lockPath); statErr != nil {
			t.Fatalf("fresh lock removed: %v", statErr)
		}
	})

	t.Run("stale lock is reclaimed and removed", func(t *testing.T) {
		fhHome, repo, cmd := importFixture(t)
		writeFreeHandSession(t,
			filepath.Join(fhHome, cfgFreeHand.DirSessions, fhSessA), repo,
			fhUser1, fhReply1,
		)
		journalDir := filepath.Join(repo, cfgDir.Context, cfgDir.Journal)
		if mkErr := os.MkdirAll(journalDir, 0o755); mkErr != nil {
			t.Fatalf("mkdir journal: %v", mkErr)
		}
		lockPath := filepath.Join(journalDir, cfgJournal.FileLock)
		if writeErr := os.WriteFile(lockPath, []byte("999\n"), 0o600); writeErr != nil {
			t.Fatalf("write stale lock: %v", writeErr)
		}
		staleTime := time.Now().Add(-(cfgJournal.LockStaleAge + time.Minute))
		if chErr := os.Chtimes(lockPath, staleTime, staleTime); chErr != nil {
			t.Fatalf("chtimes stale lock: %v", chErr)
		}

		if importErr := ImportSession(cmd, fhSessA); importErr != nil {
			t.Fatalf("ImportSession = %v, want nil", importErr)
		}
		if got := index.Session(journalDir); got[fhSessA] == "" {
			t.Fatalf("stale lock not reclaimed; entries = %v", got)
		}
		if _, statErr := os.Stat(lockPath); !errors.Is(statErr, fs.ErrNotExist) {
			t.Fatalf("lock still present after import: %v", statErr)
		}
	})
}
