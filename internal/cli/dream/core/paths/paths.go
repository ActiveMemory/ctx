//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package paths

import (
	"path/filepath"

	cfgDir "github.com/ActiveMemory/ctx/internal/config/dir"
	cfgDream "github.com/ActiveMemory/ctx/internal/config/dream"
	"github.com/ActiveMemory/ctx/internal/rc"
)

// Resolve derives the project root from the cwd-anchored context
// directory and computes the dreams/, ideas/, journal/, and
// dreams/episodes/ paths under it.
//
// Returns:
//   - Resolved: the project root, dreams/, ideas/, journal/, and
//     episodes/ paths
//   - error: the ContextDir resolver failure, propagated unchanged
func Resolve() (Resolved, error) {
	ctxDir, ctxErr := rc.ContextDir()
	if ctxErr != nil {
		return Resolved{}, ctxErr
	}
	root := filepath.Dir(ctxDir)
	dreams := filepath.Join(root, cfgDir.Dreams)
	return Resolved{
		Root:     root,
		Dreams:   dreams,
		Ideas:    filepath.Join(root, cfgDir.Ideas),
		Journal:  filepath.Join(ctxDir, cfgDir.Journal),
		Episodes: filepath.Join(dreams, cfgDream.DirEpisodes),
	}, nil
}
