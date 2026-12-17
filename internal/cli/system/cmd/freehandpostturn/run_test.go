//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package freehandpostturn

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/ActiveMemory/ctx/internal/assets/read/lookup"
	coreFH "github.com/ActiveMemory/ctx/internal/cli/system/core/freehandpostturn"
	cfgDir "github.com/ActiveMemory/ctx/internal/config/dir"
	embedCmd "github.com/ActiveMemory/ctx/internal/config/embed/cmd"
	cFlag "github.com/ActiveMemory/ctx/internal/config/flag"
	cfgFreeHand "github.com/ActiveMemory/ctx/internal/config/freehand"
	cfgGit "github.com/ActiveMemory/ctx/internal/config/git"
	logWarn "github.com/ActiveMemory/ctx/internal/log/warn"
)

func TestMain(m *testing.M) {
	lookup.Init()
	os.Exit(m.Run())
}

func evalPath(t *testing.T, p string) string {
	t.Helper()
	resolved, evalErr := filepath.EvalSymlinks(p)
	if evalErr != nil {
		return filepath.Clean(p)
	}
	return filepath.Clean(resolved)
}

// writeSessionJournal points FREEHAND_HOME at a temporary directory
// and creates an empty `sessions/<id>/log/journal.jsonl` there, the
// file whose presence lets the hook spawn its worker.
func writeSessionJournal(t *testing.T, id string) {
	t.Helper()
	fhHome := t.TempDir()
	t.Setenv(cfgFreeHand.EnvHome, fhHome)
	logDir := filepath.Join(
		fhHome, cfgFreeHand.DirSessions, id, cfgFreeHand.DirLog,
	)
	if mkErr := os.MkdirAll(logDir, 0o755); mkErr != nil {
		t.Fatalf("mkdirAll log: %v", mkErr)
	}
	journal := filepath.Join(logDir, cfgFreeHand.FileJournalJSONL)
	if writeErr := os.WriteFile(journal, nil, 0o600); writeErr != nil {
		t.Fatalf("write journal.jsonl: %v", writeErr)
	}
}

// stdinTrap fails the test when the command reads its input stream.
type stdinTrap struct{ t *testing.T }

func (s stdinTrap) Read([]byte) (int, error) {
	s.t.Error("stdin was read")
	return 0, io.EOF
}

func TestCmdMetadata(t *testing.T) {
	c := Cmd()
	if c.Use != embedCmd.UseSystemFreeHandPostTurn {
		t.Errorf("Use = %q, want %q", c.Use, embedCmd.UseSystemFreeHandPostTurn)
	}
	// The hook spawns its worker with cfgFreeHand's copies of the
	// command path; they must keep matching the registered commands.
	if cfgFreeHand.CmdSystem != embedCmd.UseSystem {
		t.Errorf("cfgFreeHand.CmdSystem = %q, want %q",
			cfgFreeHand.CmdSystem, embedCmd.UseSystem)
	}
	if cfgFreeHand.CmdFreeHandPostTurn != c.Use {
		t.Errorf("cfgFreeHand.CmdFreeHandPostTurn = %q, want %q",
			cfgFreeHand.CmdFreeHandPostTurn, c.Use)
	}
	if c.Flags().Lookup(cFlag.SessionID) == nil {
		t.Errorf("flag --%s is not registered", cFlag.SessionID)
	}
	if !c.Hidden {
		t.Error("expected Hidden = true")
	}
	if c.Short == "" {
		t.Error("expected non-empty Short description")
	}
	if c.Long == "" {
		t.Error("expected non-empty Long description")
	}
	if c.Example == "" {
		t.Error("expected non-empty Example")
	}
	if c.RunE == nil {
		t.Error("expected non-nil RunE")
	}
}

func TestRunNoOpWhenContextAbsent(t *testing.T) {
	writeSessionJournal(t, "sess-no-ctx")
	repo := t.TempDir()
	if mkErr := os.Mkdir(filepath.Join(repo, cfgGit.DotDir), 0o755); mkErr != nil {
		t.Fatalf("mkdir .git: %v", mkErr)
	}
	sub := filepath.Join(repo, "nested", "dir")
	if mkErr := os.MkdirAll(sub, 0o755); mkErr != nil {
		t.Fatalf("mkdirAll sub: %v", mkErr)
	}

	raw, marshalErr := json.Marshal(coreFH.Payload{
		Event:   "post_turn",
		Session: "sess-no-ctx",
		CWD:     sub,
	})
	if marshalErr != nil {
		t.Fatalf("marshal payload: %v", marshalErr)
	}

	var outBuf, errBuf bytes.Buffer
	in := strings.NewReader(string(raw))
	c := Cmd()
	c.SetIn(in)
	c.SetOut(&outBuf)
	c.SetErr(&errBuf)

	if runErr := Run(c, ""); runErr != nil {
		t.Fatalf("Run returned error: %v", runErr)
	}
	if in.Len() != 0 {
		t.Errorf("hook mode left %d stdin bytes unread", in.Len())
	}
	if outBuf.Len() != 0 {
		t.Errorf("expected empty stdout, got %q", outBuf.String())
	}
	if errBuf.Len() != 0 {
		t.Errorf("expected empty stderr, got %q", errBuf.String())
	}
}

func TestRunMalformedAndEmptyStdinNoOp(t *testing.T) {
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

	for _, tc := range []struct {
		name  string
		stdin string
	}{
		{name: "empty stdin", stdin: ""},
		{name: "malformed stdin", stdin: "{broken json"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var outBuf, errBuf bytes.Buffer
			c := Cmd()
			c.SetIn(strings.NewReader(tc.stdin))
			c.SetOut(&outBuf)
			c.SetErr(&errBuf)

			if runErr := Run(c, ""); runErr != nil {
				t.Fatalf("Run returned error: %v", runErr)
			}
			if outBuf.Len() != 0 || errBuf.Len() != 0 {
				t.Errorf("unexpected output: stdout=%q stderr=%q",
					outBuf.String(), errBuf.String())
			}
		})
	}
}

func TestRunWithSessionIDNeverReadsStdin(t *testing.T) {
	t.Setenv(cfgFreeHand.EnvHome, t.TempDir())
	t.Chdir(t.TempDir())
	restore := logWarn.SetSink(io.Discard)
	t.Cleanup(restore)

	c := Cmd()
	c.SetIn(stdinTrap{t: t})
	c.SetOut(io.Discard)
	c.SetErr(io.Discard)

	if runErr := Run(c, "missing-id"); runErr != nil {
		t.Fatalf("Run returned error: %v", runErr)
	}
}

func TestCoreRunInjectedSpawnerFromNestedSubdir(t *testing.T) {
	writeSessionJournal(t, "sess-nested")
	repo := t.TempDir()
	if mkErr := os.Mkdir(filepath.Join(repo, cfgGit.DotDir), 0o755); mkErr != nil {
		t.Fatalf("mkdir .git: %v", mkErr)
	}
	if mkErr := os.Mkdir(filepath.Join(repo, cfgDir.Context), 0o755); mkErr != nil {
		t.Fatalf("mkdir .context: %v", mkErr)
	}
	nested := filepath.Join(repo, "cmd", "sub")
	if mkErr := os.MkdirAll(nested, 0o755); mkErr != nil {
		t.Fatalf("mkdirAll nested: %v", mkErr)
	}

	raw, marshalErr := json.Marshal(coreFH.Payload{
		Event:   "post_turn",
		Session: "sess-nested",
		CWD:     nested,
	})
	if marshalErr != nil {
		t.Fatalf("marshal payload: %v", marshalErr)
	}

	var gotDir, gotBin string
	var gotArgs []string
	var calls int
	spawner := coreFH.Spawner(
		func(dir, binPath string, args []string) (int, error) {
			calls++
			gotDir = dir
			gotBin = binPath
			gotArgs = append([]string(nil), args...)
			return 999, nil
		},
	)

	if runErr := coreFH.Run(
		strings.NewReader(string(raw)), spawner,
	); runErr != nil {
		t.Fatalf("coreFH.Run returned error: %v", runErr)
	}

	if calls != 1 {
		t.Fatalf("spawner called %d times, want 1", calls)
	}
	if evalPath(t, gotDir) != evalPath(t, repo) {
		t.Errorf("dir = %q, want %q", gotDir, repo)
	}
	if gotBin == "" {
		t.Error("expected non-empty binPath")
	}
	wantArgs := []string{
		cfgFreeHand.CmdSystem,
		cfgFreeHand.CmdFreeHandPostTurn,
		cFlag.PrefixLong + cFlag.SessionID,
		"sess-nested",
	}
	if !reflect.DeepEqual(gotArgs, wantArgs) {
		t.Errorf("args = %v, want %v", gotArgs, wantArgs)
	}
}
