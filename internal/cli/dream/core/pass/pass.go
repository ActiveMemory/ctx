//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package pass

import (
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"

	dreamPaths "github.com/ActiveMemory/ctx/internal/cli/dream/core/paths"
	cfgDream "github.com/ActiveMemory/ctx/internal/config/dream"
	cfgFs "github.com/ActiveMemory/ctx/internal/config/fs"
	engine "github.com/ActiveMemory/ctx/internal/dream"
	errDream "github.com/ActiveMemory/ctx/internal/err/dream"
	ctxIo "github.com/ActiveMemory/ctx/internal/io"
	writeDream "github.com/ActiveMemory/ctx/internal/write/dream"
)

// Run executes one dream pass. It normalizes options, validates the
// source scope before touching disk or checking cadence, resolves paths,
// checks the auto-trigger gate, acquires dreams/.lock, scans ideas/
// and/or project session episodes, short-circuits on clean deltas while
// persisting clean session fingerprints, invokes the configured
// executor (fail-loud with a failmark), validates emitted proposals,
// removes the failed run directory on executor or validation failure so
// partial or invalid proposals never surface in review, persists merged
// state only after validation succeeds, and prints a run digest.
//
// Parameters:
//   - cmd: cobra command for output and the executor's stream wiring
//   - opts: the resolved run parameters
//
// Returns:
//   - error: a validation, resolution, lock, scan, executor, proposal
//     validation, or persistence failure; nil on the empty-delta and
//     lock-held exit-0 paths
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
	acquired, lockErr := ctxIo.SafeTryLock(lockPath, cfgFs.PermSecret)
	if lockErr != nil {
		return errDream.LockAcquire(lockPath, lockErr)
	}
	if !acquired {
		writeDream.Locked(cmd)
		return nil
	}
	defer func() { _ = ctxIo.SafeUnlock(lockPath) }()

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

	runDir := filepath.Join(
		loc.Dreams, time.Now().UTC().Format(cfgDream.RunTimeLayout),
	)
	if runMkErr := ctxIo.SafeMkdirAll(
		runDir, cfgFs.PermRestrictedDir,
	); runMkErr != nil {
		return errDream.Mkdir(runDir, runMkErr)
	}

	if execErr := invoke(cmd, loc, runDir, opts, sel); execErr != nil {
		writeFailmark(cmd, loc.Dreams)
		_ = os.RemoveAll(runDir)
		return execErr
	}

	valid, validateErr := validateRun(runDir)
	if validateErr != nil {
		_ = os.RemoveAll(runDir)
		return validateErr
	}
	if saveErr := persistState(loc.Dreams, prior, sel); saveErr != nil {
		return saveErr
	}
	writeDream.Digest(cmd, totalDelta, valid)
	return nil
}
