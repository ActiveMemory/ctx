//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package freehandpostturn

import (
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/cli/journal/core/execute"
	"github.com/ActiveMemory/ctx/internal/cli/journal/core/index"
	"github.com/ActiveMemory/ctx/internal/cli/journal/core/plan"
	cfgDir "github.com/ActiveMemory/ctx/internal/config/dir"
	cFlag "github.com/ActiveMemory/ctx/internal/config/flag"
	cfgFreeHand "github.com/ActiveMemory/ctx/internal/config/freehand"
	"github.com/ActiveMemory/ctx/internal/config/fs"
	cfgJournal "github.com/ActiveMemory/ctx/internal/config/journal"
	ctxContext "github.com/ActiveMemory/ctx/internal/context/validate"
	"github.com/ActiveMemory/ctx/internal/entity"
	"github.com/ActiveMemory/ctx/internal/exec/daemon"
	ctxIo "github.com/ActiveMemory/ctx/internal/io"
	"github.com/ActiveMemory/ctx/internal/journal/parser"
	"github.com/ActiveMemory/ctx/internal/journal/state"
	"github.com/ActiveMemory/ctx/internal/rc"
	writeRecall "github.com/ActiveMemory/ctx/internal/write/journal"
)

// ResolveContextRoot walks upward from startDir in pure Go looking for
// the enclosing git repository boundary (.git directory or worktree
// file) that also contains a sibling .context/ directory. Stray
// .context/ directories outside a git root are ignored, and the walk
// stops at the first git boundary so a non-ctx git repository nested
// inside a workspace never matches an outer .context/ directory.
//
// Parameters:
//   - startDir: starting working directory path
//
// Returns:
//   - string: resolved git repository root containing .context/, or ""
//   - bool: true when a git root with sibling .context/ was found
func ResolveContextRoot(startDir string) (string, bool) {
	trimmed := strings.TrimSpace(startDir)
	if trimmed == "" {
		return "", false
	}

	cur, absErr := filepath.Abs(trimmed)
	if absErr != nil {
		cur = filepath.Clean(trimmed)
	}

	for {
		if gitBoundary(cur) {
			if dirExists(filepath.Join(cur, cfgDir.Context)) {
				return cur, true
			}
			return "", false
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return "", false
		}
		cur = parent
	}
}

// Run executes the FreeHand post-turn hook workflow.
//
// Reads a bounded JSON [Payload] from stdin with a timeout. When the
// payload names a session whose `log/journal.jsonl` exists, resolves
// the enclosing repository root containing .context/ (preferring the
// `"project"` recorded in the session's `session.json` for worktree
// sessions, falling back to `payload.CWD` and then `os.Getwd`), and
// spawns a detached `ctx system freehand-post-turn --session-id <id>` worker
// anchored at that root, which imports that one session
// ([ImportSession]). Always returns nil per the observational hook
// contract; spawn failures are logged as warnings.
//
// Parameters:
//   - stdin: input stream carrying the FreeHand hook JSON payload
//   - spawner: process launcher (nil defaults to [daemon.StartInDir])
//
// Returns:
//   - error: always nil
func Run(stdin io.Reader, spawner Spawner) error {
	payload := readPayload(stdin)

	id := strings.TrimSpace(payload.Session)
	sessDir := sessionDir(id)
	if sessDir == "" {
		return nil
	}
	if _, statErr := ctxIo.SafeStat(filepath.Join(
		sessDir, cfgFreeHand.DirLog, cfgFreeHand.FileJournalJSONL,
	)); statErr != nil {
		return nil
	}

	startDir := resolveSessionProject(sessDir)
	if startDir == "" {
		startDir = strings.TrimSpace(payload.CWD)
	}
	if startDir == "" {
		wd, wdErr := os.Getwd()
		if wdErr != nil {
			return nil
		}
		startDir = wd
	}

	repoRoot, found := ResolveContextRoot(startDir)
	if !found {
		return nil
	}

	binPath, exeErr := os.Executable()
	if exeErr != nil || binPath == "" {
		return nil
	}

	if spawner == nil {
		spawner = daemon.StartInDir
	}

	args := []string{
		cfgFreeHand.CmdSystem,
		cfgFreeHand.CmdFreeHandPostTurn,
		cFlag.PrefixLong + cFlag.SessionID,
		id,
	}
	if _, spawnErr := spawner(repoRoot, binPath, args); spawnErr != nil {
		warnErr(spawnErr)
	}

	return nil
}

// ImportSession is the detached worker [Run] spawns after each
// completed turn. It imports one FreeHand session,
// `$FREEHAND_HOME/sessions/<sessionID>/log/journal.jsonl`, into the
// journal of the initialized ctx project in the working directory,
// scanning no other session or tool. The import plan is the
// growth-aware one of `ctx journal import --all`: a new session is
// written, a grown one is re-rendered, and a locked or hand-edited
// entry is left as it is. It holds `.context/journal/.import.lock`
// around state load, plan, execute, and save (skipping cleanly when
// another import holds the lock and reclaiming locks older than
// [cfgJournal.LockStaleAge]), matching `ctx journal import`.
//
// Unsafe IDs, sessions without user prose and a .context/ that
// ctx init has not initialized import nothing, silently, as every
// hook does before ctx init. An unknown ID (no journal.jsonl), a
// missing .context/ and any other failure import nothing either and
// are logged as warnings, never returned: the detached worker has
// no terminal to report them to.
//
// Parameters:
//   - cmd: Cobra command receiving the per-entry import output
//   - sessionID: FreeHand session identifier
//
// Returns:
//   - error: always nil
func ImportSession(cmd *cobra.Command, sessionID string) error {
	sessDir := sessionDir(sessionID)
	if sessDir == "" {
		return nil
	}
	transcript := filepath.Join(
		sessDir, cfgFreeHand.DirLog, cfgFreeHand.FileJournalJSONL,
	)
	if _, statErr := ctxIo.SafeStat(transcript); statErr != nil {
		warnErr(statErr)
		return nil
	}
	sessions, parseErr := parser.ParseFile(transcript)
	if parseErr != nil {
		warnErr(parseErr)
		return nil
	}
	if len(sessions) == 0 {
		return nil
	}

	ctxDir, ctxErr := rc.RequireContextDir()
	if ctxErr != nil {
		warnErr(ctxErr)
		return nil
	}
	if !ctxContext.Initialized(ctxDir) {
		return nil
	}
	journalDir := filepath.Join(ctxDir, cfgDir.Journal)
	if mkErr := ctxIo.SafeMkdirAll(journalDir, fs.PermExec); mkErr != nil {
		warnErr(mkErr)
		return nil
	}
	lockPath := filepath.Join(journalDir, cfgJournal.FileLock)
	locked, lockErr := ctxIo.SafeTryLockStale(
		lockPath, fs.PermSecret, cfgJournal.LockStaleAge,
	)
	if lockErr != nil {
		warnErr(lockErr)
		return nil
	}
	if !locked {
		writeRecall.ImportLocked(cmd, lockPath)
		return nil
	}
	defer func() { _ = ctxIo.SafeUnlock(lockPath) }()
	jState, loadErr := state.Load(journalDir)
	if loadErr != nil {
		warnErr(loadErr)
		return nil
	}

	opts := entity.ImportOpts{KeepFrontmatter: true}
	importPlan := plan.Import(
		sessions, journalDir, index.Session(journalDir), jState, opts, false,
	)
	for _, rop := range importPlan.RenameOps {
		plan.Rename(journalDir, rop, jState)
	}
	execute.Import(cmd, importPlan, jState, opts)
	if saveErr := jState.Save(journalDir); saveErr != nil {
		warnErr(saveErr)
	}
	return nil
}
