//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package dream

import (
	"path"
	"path/filepath"

	cfgDir "github.com/ActiveMemory/ctx/internal/config/dir"
	cfgDream "github.com/ActiveMemory/ctx/internal/config/dream"
)

// statePath returns the absolute path to the state file within the
// dreams/ notebook under dreamsDir.
//
// Parameters:
//   - dreamsDir: absolute path to the dreams/ notebook directory
//
// Returns:
//   - string: <dreamsDir>/state.json
func statePath(dreamsDir string) string {
	return filepath.Join(dreamsDir, cfgDream.FileState)
}

// ledgerPath returns the absolute path to the ledger file within the
// dreams/ notebook under dreamsDir.
//
// Parameters:
//   - dreamsDir: absolute path to the dreams/ notebook directory
//
// Returns:
//   - string: <dreamsDir>/ledger.md
func ledgerPath(dreamsDir string) string {
	return filepath.Join(dreamsDir, cfgDream.FileLedger)
}

// snapshotPath returns where SnapshotEvidence freezes a digest for a
// run, as a slash-separated path relative to the project root.
//
// Parameters:
//   - run: the run directory base name (dreams/<run>/)
//   - file: the digest file name
//
// Returns:
//   - string: dreams/<run>/episodes/<file>
func snapshotPath(run, file string) string {
	return path.Join(cfgDir.Dreams, run, cfgDream.DirEpisodes, file)
}
