//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package agy

import (
	"io/fs"
	"os"
	"path/filepath"

	"github.com/ActiveMemory/ctx/internal/config/dir"
	errFs "github.com/ActiveMemory/ctx/internal/err/fs"
	errSetup "github.com/ActiveMemory/ctx/internal/err/setup"
)

// pruneSkills removes the files under <pluginDir>/skills that the
// embedded plugin no longer ships, then the directories that leaves
// empty, so a skill dropped from a newer ctx does not linger after
// an upgrade. Files outside skills/ are kept.
//
// Parameters:
//   - pluginDir: installed plugin directory
//   - keep: embedded plugin files keyed by path relative to pluginDir
//
// Returns:
//   - int: number of files removed
//   - error: Non-nil if walking, reading, or removing fails
func pruneSkills(pluginDir string, keep map[string][]byte) (int, error) {
	root := filepath.Join(pluginDir, dir.Skills)
	var dirs, stale []string
	walkErr := filepath.WalkDir(root,
		func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				dirs = append(dirs, p)
				return nil
			}
			rel, relErr := filepath.Rel(pluginDir, p)
			if relErr != nil {
				return relErr
			}
			if _, ok := keep[rel]; !ok {
				stale = append(stale, p)
			}
			return nil
		})
	if walkErr != nil {
		return 0, errFs.ReadDirectory(root, walkErr)
	}
	for _, p := range stale {
		if rmErr := os.Remove(p); rmErr != nil {
			return 0, errSetup.PluginPrune(p, rmErr)
		}
	}
	// Children come after their parent in walk order; index 0 is the
	// skills root itself, which stays.
	for i := len(dirs) - 1; i > 0; i-- {
		entries, readErr := os.ReadDir(dirs[i])
		if readErr != nil {
			return 0, errFs.ReadDirectory(dirs[i], readErr)
		}
		if len(entries) > 0 {
			continue
		}
		if rmErr := os.Remove(dirs[i]); rmErr != nil {
			return 0, errSetup.PluginPrune(dirs[i], rmErr)
		}
	}
	return len(stale), nil
}
