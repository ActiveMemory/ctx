//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package parser

import (
	"path/filepath"

	cfgFreeHand "github.com/ActiveMemory/ctx/internal/config/freehand"
	"github.com/ActiveMemory/ctx/internal/freehand"
	ctxIo "github.com/ActiveMemory/ctx/internal/io"
)

// FreeHandSessionDirs returns the directory where FreeHand sessions are
// stored: `$FREEHAND_HOME/sessions` (the variable used verbatim, as
// FreeHand does), or `~/.freehand/sessions` when the variable is unset.
// Trashed sessions under `trash/` are never included.
//
// Returns:
//   - []string: the sessions directory, or nil when it does not exist
func FreeHandSessionDirs() []string {
	home, homeErr := freehand.Home()
	if homeErr != nil {
		return nil
	}

	sessionsDir := filepath.Join(home, cfgFreeHand.DirSessions)
	info, statErr := ctxIo.SafeStat(sessionsDir)
	if statErr != nil || !info.IsDir() {
		return nil
	}

	return []string{sessionsDir}
}
