//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package validate

import (
	"os"
	"path/filepath"

	"github.com/ActiveMemory/ctx/internal/config/ctx"
)

// PopulatedFiles returns the basenames of the essential context
// files that already exist in contextDir.
//
// Used by ctx init to decide whether the context is populated.
// Returns nil when none of the essential files exist (the
// directory is effectively empty / never initialized).
//
// Parameters:
//   - contextDir: Absolute path to the context directory
//
// Returns:
//   - []string: Basenames of populated essential files
//     (subset of ctx.FilesRequired), in the canonical order
//     declared by FilesRequired.
func PopulatedFiles(contextDir string) []string {
	return ExistingFiles(contextDir, ctx.FilesRequired)
}

// ExistingFiles returns the names (relative to contextDir) that
// exist on disk, in the order given.
//
// Used by ctx init --reset to enumerate every file it is about
// to overwrite, so the prompt and the backup cover all of them.
//
// Parameters:
//   - contextDir: Absolute path to the context directory
//   - names: Paths relative to contextDir
//
// Returns:
//   - []string: The subset of names that exist
func ExistingFiles(contextDir string, names []string) []string {
	var present []string
	for _, name := range names {
		if _, statErr := os.Stat(filepath.Join(contextDir, name)); statErr == nil {
			present = append(present, name)
		}
	}
	return present
}
