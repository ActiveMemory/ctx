//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package pass

import (
	"path/filepath"
	"time"

	"github.com/spf13/cobra"

	dreamPaths "github.com/ActiveMemory/ctx/internal/cli/dream/core/paths"
	cfgDream "github.com/ActiveMemory/ctx/internal/config/dream"
	cFlag "github.com/ActiveMemory/ctx/internal/config/flag"
	cfgFs "github.com/ActiveMemory/ctx/internal/config/fs"
	cfgWarn "github.com/ActiveMemory/ctx/internal/config/warn"
	engine "github.com/ActiveMemory/ctx/internal/dream"
	errCli "github.com/ActiveMemory/ctx/internal/err/cli"
	errDream "github.com/ActiveMemory/ctx/internal/err/dream"
	ctxIo "github.com/ActiveMemory/ctx/internal/io"
	logWarn "github.com/ActiveMemory/ctx/internal/log/warn"
	"github.com/ActiveMemory/ctx/internal/rc"
	writeDream "github.com/ActiveMemory/ctx/internal/write/dream"
)

// CheckBounds rejects a zero or negative --max, --lookback, or
// --budget. The flag defaults come from rc and are always positive, so
// a non-positive value was typed by the user; Run would otherwise
// replace it with the default without a word. Direct Run callers keep
// zero as "unset".
//
// Parameters:
//   - maxN: the --max value
//   - lookback: the --lookback value
//   - budget: the --budget value
//
// Returns:
//   - error: a flag validation error naming the first non-positive
//     flag (checked in max, lookback, budget order); nil otherwise
func CheckBounds(maxN, lookback, budget int) error {
	if maxN <= 0 {
		return errCli.FlagNotPositive(cFlag.Max, maxN)
	}
	if lookback <= 0 {
		return errCli.FlagNotPositive(cFlag.Lookback, lookback)
	}
	if budget <= 0 {
		return errCli.FlagNotPositive(cFlag.Budget, budget)
	}
	return nil
}

// Run executes one dream pass. It normalizes options, validates the
// source scope before touching disk or checking cadence, resolves paths,
// checks the auto-trigger gate, acquires dreams/.lock, prunes run
// directories and episode digests older than dream.retention_days (a
// failure only warns), scans ideas/ and/or project session episodes,
// short-circuits on clean deltas while persisting clean session
// fingerprints, stages the ctx-dream skill into the staging directory
// dreams/staging/<ts>/, and invokes the configured executor. The
// executor gets only the Read, Grep, Glob, and Write tools, may write
// only under the staging directory, and gets no MCP servers. Run then
// assigns every proposal ID, merges proposals that share one, drops
// each one that is invalid, cites a missing digest, or falls below
// the session threshold, with a printed reason, into
// proposals.invalid.json, freezes the digests each kept proposal cites
// into the staging directory, and publishes it as dreams/<ts>/ with
// one rename, so review never lists a run before it is validated. The
// pass fails on an executor failure, on a repository change outside
// the staging directory, on a missing or unreadable proposals.json, on
// a digest it cannot freeze, and on a failed publish, such as an
// existing dreams/<ts>/: the failmark is written and the staging
// directory moves to dreams/failed/<ts>/, out of review, with state
// untouched so the next pass retries. Otherwise merged state is
// persisted, the failmark is cleared, and a run digest is printed.
//
// Parameters:
//   - cmd: cobra command for output and the executor's stream wiring
//   - opts: the resolved run parameters
//
// Returns:
//   - error: a validation, resolution, lock, scan, executor, proposal
//     read, snapshot or rewrite, publish, or persistence failure; nil
//     on the empty-delta and lock-held exit-0 paths
func Run(cmd *cobra.Command, opts Opts) error {
	opts = normalizeOpts(opts)
	if !engine.SourceKnown(opts.Source) {
		return errDream.InvalidSource(opts.Source)
	}

	loc, locErr := dreamPaths.Resolve()
	if locErr != nil {
		return locErr
	}
	if mkErr := ctxIo.SafeMkdirAll(
		loc.Dreams, cfgFs.PermRestrictedDir,
	); mkErr != nil {
		return errDream.Mkdir(loc.Dreams, mkErr)
	}

	if !opts.Force && !dreamDue(loc.Dreams) {
		writeDream.Nothing(cmd)
		return nil
	}

	lockPath := filepath.Join(loc.Dreams, cfgDream.FileLock)
	lock, acquired, lockErr := ctxIo.SafeLockFile(lockPath, cfgFs.PermSecret)
	if lockErr != nil {
		return errDream.LockAcquire(lockPath, lockErr)
	}
	if !acquired {
		writeDream.Locked(cmd)
		return nil
	}
	defer func() {
		if unlockErr := ctxIo.SafeReleaseLock(lock); unlockErr != nil {
			logWarn.Warn(cfgWarn.Close, lockPath, unlockErr)
		}
	}()

	if pruneErr := engine.Prune(
		loc.Dreams, rc.DreamRetentionDays(), time.Now(),
	); pruneErr != nil {
		logWarn.Warn(cfgWarn.DreamPrune, pruneErr)
	}

	prior, stateErr := engine.LoadState(loc.Dreams)
	if stateErr != nil {
		return stateErr
	}

	sel, scanErr := selectSources(loc, prior, opts)
	if scanErr != nil {
		return scanErr
	}

	totalDelta := len(sel.ideasDelta) + len(sel.episodes.ActionableDelta)
	if totalDelta == 0 {
		if len(sel.episodes.CleanStates) > 0 {
			if cleanErr := mergeAndSaveStates(
				loc.Dreams, prior, sel.episodes.CleanStates,
			); cleanErr != nil {
				return cleanErr
			}
		}
		writeDream.Nothing(cmd)
		return nil
	}

	stamp := time.Now().UTC().Format(cfgDream.RunTimeLayout)
	runDir := filepath.Join(loc.Dreams, stamp)
	stagingDir := filepath.Join(loc.Dreams, cfgDream.DirStaging, stamp)
	if runMkErr := ctxIo.SafeMkdirAll(
		stagingDir, cfgFs.PermRestrictedDir,
	); runMkErr != nil {
		return errDream.Mkdir(stagingDir, runMkErr)
	}

	if execErr := invoke(cmd, loc, stagingDir, opts, sel); execErr != nil {
		failRun(cmd, loc.Dreams, stagingDir)
		return execErr
	}

	valid, validateErr := validateRun(
		cmd, loc.Root, loc.Dreams, stagingDir, sel.ideasCurrent,
	)
	if validateErr != nil {
		failRun(cmd, loc.Dreams, stagingDir)
		return validateErr
	}
	if mvErr := ctxIo.SafeRename(stagingDir, runDir); mvErr != nil {
		failRun(cmd, loc.Dreams, stagingDir)
		return errDream.PublishRun(runDir, mvErr)
	}
	if saveErr := persistState(loc.Dreams, prior, sel); saveErr != nil {
		return saveErr
	}
	clearFailmark(loc.Dreams)
	writeDream.Digest(cmd, totalDelta, valid)
	return nil
}
