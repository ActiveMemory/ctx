//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package journal

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ActiveMemory/ctx/internal/config/dir"
	cfgJournal "github.com/ActiveMemory/ctx/internal/config/journal"
	"github.com/ActiveMemory/ctx/internal/testutil/testctx"
)

// TestImport_SkipsWhileAnotherImportHoldsTheLock runs `journal import
// --all` while another import holds the journal lock. An import that
// loaded the state before the other one saved it would save stale
// render hashes over the new ones, and every later sweep would then
// skip the entry the other import re-rendered as hand-edited. So the
// import must skip without touching the state or the held lock. A
// lock older than LockStaleAge, left behind by a killed import, is
// taken over and released when the import finishes.
func TestImport_SkipsWhileAnotherImportHoldsTheLock(t *testing.T) {
	tmp := isolateSessionSources(t)
	ctxDir := testctx.Declare(t, tmp)

	sessions := filepath.Join(ctxDir, dir.Sessions)
	if err := os.MkdirAll(sessions, 0o750); err != nil {
		t.Fatal(err)
	}
	body := "# 2026-01-15 topic\n\n## Summary\n\nnotes\n"
	if err := os.WriteFile(
		filepath.Join(sessions, "abcdefgh.md"), []byte(body), 0o600,
	); err != nil {
		t.Fatal(err)
	}
	journalDir := filepath.Join(ctxDir, dir.Journal)
	if err := os.MkdirAll(journalDir, 0o750); err != nil {
		t.Fatal(err)
	}
	lock := filepath.Join(journalDir, cfgJournal.FileLock)
	if err := os.WriteFile(lock, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	statePath := filepath.Join(journalDir, cfgJournal.File)

	importAll := func() string {
		t.Helper()
		cmd := Cmd()
		var out bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetErr(&out)
		cmd.SetArgs([]string{"import", "--all", "--all-projects", "--yes"})
		if err := cmd.Execute(); err != nil {
			t.Fatalf("import: %v\n%s", err, out.String())
		}
		return out.String()
	}

	out := importAll()
	if _, err := os.Stat(statePath); !os.IsNotExist(err) {
		t.Fatalf("import ran under a held lock (state: %v):\n%s", err, out)
	}
	if _, err := os.Stat(lock); err != nil {
		t.Fatalf("skipped import touched the held lock: %v", err)
	}
	if !strings.Contains(out, cfgJournal.FileLock) {
		t.Errorf("skip note does not name the lock:\n%s", out)
	}

	stale := time.Now().Add(-2 * cfgJournal.LockStaleAge)
	if err := os.Chtimes(lock, stale, stale); err != nil {
		t.Fatal(err)
	}
	out = importAll()
	if _, err := os.Stat(statePath); err != nil {
		t.Fatalf("stale lock not taken over (state: %v):\n%s", err, out)
	}
	if _, err := os.Stat(lock); !os.IsNotExist(err) {
		t.Errorf("import left its lock behind: %v", err)
	}
}
