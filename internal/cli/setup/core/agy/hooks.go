//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package agy

import (
	"os"
	"path/filepath"
	"runtime"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/agy"
	"github.com/ActiveMemory/ctx/internal/assets/read/agent"
	"github.com/ActiveMemory/ctx/internal/config/env"
	"github.com/ActiveMemory/ctx/internal/config/fs"
	cfgSetup "github.com/ActiveMemory/ctx/internal/config/setup"
	errFs "github.com/ActiveMemory/ctx/internal/err/fs"
	ctxIo "github.com/ActiveMemory/ctx/internal/io"
	"github.com/ActiveMemory/ctx/internal/validate"
	writeErr "github.com/ActiveMemory/ctx/internal/write/err"
	writeSetup "github.com/ActiveMemory/ctx/internal/write/setup"
)

// guarded reports whether the hooks this host deploys carry the
// ctx-absent guard ([agy.GuardHooks]). The guard is POSIX shell, and
// on Windows Antigravity runs hook commands through `cmd /c`, where a
// guarded command exits 0 without running ctx.
//
// Returns:
//   - bool: false on Windows
func guarded() bool {
	return runtime.GOOS != env.OSWindows
}

// deployHooks creates or merges .agents/hooks.json from the embedded
// Antigravity hooks manifest, with every command guarded where the
// host allows it (see [guarded]).
//
// Parameters:
//   - cmd: Cobra command for output messages
//
// Returns:
//   - bool: true when written or up to date, false if unparseable
//   - error: non-nil if validation or write fails
func deployHooks(cmd *cobra.Command) (bool, error) {
	target := cfgSetup.HooksPathAgy
	if _, validateErr := validate.ManagedTarget(target); validateErr != nil {
		return false, validateErr
	}

	embedded, assetErr := agent.AgyHooksJSON()
	if assetErr != nil {
		return false, assetErr
	}
	if guarded() {
		embedded = agy.GuardHooks(embedded)
	}

	existing, readErr := ctxIo.SafeReadUserFile(target)
	if readErr != nil && !os.IsNotExist(readErr) {
		return false, errFs.FileRead(target, readErr)
	}

	out, outcome, mergeErr := agy.MergeHooks(existing, embedded)
	if mergeErr != nil {
		writeErr.WarnFile(cmd, target, mergeErr)
		return false, nil
	}
	if outcome == agy.OutcomeSkipped {
		writeSetup.InfoAgySkipped(cmd, target)
		return true, nil
	}

	if writeFileErr := writeManaged(
		target, out, fs.PermFile,
	); writeFileErr != nil {
		return false, writeFileErr
	}
	if outcome == agy.OutcomeMerged {
		writeSetup.InfoAgyMerged(cmd, target)
		return true, nil
	}
	writeSetup.InfoAgyCreated(cmd, target)
	return true, nil
}

// writeManaged writes a managed file atomically, creating its parent
// directory when needed. An existing file keeps its permission bits,
// so a config the user made private (it can hold tokens) is not
// widened; perm applies only to a new file.
//
// Parameters:
//   - target: file path
//   - content: bytes to write
//   - perm: permission bits for a newly created file
//
// Returns:
//   - error: Non-nil if directory creation or write fails
func writeManaged(target string, content []byte, perm os.FileMode) error {
	dir := filepath.Dir(target)
	if mkErr := ctxIo.SafeMkdirAll(dir, fs.PermExec); mkErr != nil {
		return errFs.Mkdir(dir, mkErr)
	}
	if wErr := ctxIo.SafeWriteFileAtomic(
		target, content, ctxIo.ExistingPerm(target, perm),
	); wErr != nil {
		return errFs.FileWrite(target, wErr)
	}
	return nil
}
