//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package handler

import (
	"path/filepath"

	"github.com/ActiveMemory/ctx/internal/config/dir"
	"github.com/ActiveMemory/ctx/internal/config/mcp/cfg"
)

// SpawnLogPath returns the file that receives the output of a
// ctx command a tool started in the background:
// .context/state/mcp-<command>.log. A start empties it unless an
// earlier run of the command is still writing to it.
//
// Parameters:
//   - contextDir: absolute path to the .context/ directory
//   - command: the top-level command that was started ("dream")
//
// Returns:
//   - string: path of that command's background log
func SpawnLogPath(contextDir, command string) string {
	return filepath.Join(
		contextDir, dir.State,
		cfg.SpawnLogPrefix+command+cfg.SpawnLogExt,
	)
}
