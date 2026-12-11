//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package agent

import (
	"io/fs"
	"path/filepath"

	"github.com/ActiveMemory/ctx/internal/assets"
	"github.com/ActiveMemory/ctx/internal/config/asset"
)

// AgyHooksJSON reads the embedded Antigravity hooks manifest.
//
// Returns:
//   - []byte: JSON content from agy/hooks.json
//   - error: Non-nil if the file is not found or read fails
func AgyHooksJSON() ([]byte, error) {
	return assets.FS.ReadFile(asset.PathAgyHooksJSON)
}

// AgyPluginFiles returns every file of the embedded Antigravity
// plugin, keyed by its OS-native path relative to the plugin root.
//
// Returns:
//   - map[string][]byte: file content by relative path
//   - error: Non-nil if walking or reading the embedded tree fails
func AgyPluginFiles() (map[string][]byte, error) {
	files := make(map[string][]byte)
	walkErr := fs.WalkDir(assets.FS, asset.DirAgy,
		func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			content, readErr := assets.FS.ReadFile(p)
			if readErr != nil {
				return readErr
			}
			rel, relErr := filepath.Rel(
				asset.DirAgy, filepath.FromSlash(p),
			)
			if relErr != nil {
				return relErr
			}
			files[rel] = content
			return nil
		})
	if walkErr != nil {
		return nil, walkErr
	}
	return files, nil
}
