//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package check

import (
	"os"
	"path/filepath"

	cfgCodex "github.com/ActiveMemory/ctx/internal/config/codex"
	"github.com/ActiveMemory/ctx/internal/config/dir"
	"github.com/ActiveMemory/ctx/internal/config/warn"
	"github.com/ActiveMemory/ctx/internal/entity"
	"github.com/ActiveMemory/ctx/internal/journal/parser"
	logWarn "github.com/ActiveMemory/ctx/internal/log/warn"
	"github.com/ActiveMemory/ctx/internal/rc"
)

// anchor moves an Antigravity hook into its ctx project. Antigravity
// runs hook commands in the folder holding hooks.json and passes the
// workspace only on stdin, so the command cannot cd first. A hook run
// from a .agents folder belongs to the project holding that folder, so
// only that project is tried. Other hooks, such as the plugin's, try
// the current directory, the agent cwd, then each workspace root. The
// first candidate holding a .context directory wins. No match leaves
// the directory unchanged.
//
// Parameters:
//   - input: parsed Antigravity hook input
func anchor(input entity.HookInput) {
	wd, wdErr := os.Getwd()
	if wdErr != nil {
		logWarn.Warn(warn.Getwd, wdErr)
		return
	}
	candidates := []string{wd}
	payload := append([]string{input.CWD}, input.WorkspacePaths...)
	if filepath.Base(wd) == cfgCodex.DirAgents {
		candidates = append(candidates, filepath.Dir(wd))
		payload = nil
	}
	for _, raw := range payload {
		// Antigravity sends plain absolute paths; a file:// URI is
		// converted defensively.
		p := parser.WorkspacePath(raw)
		if raw == "" || !filepath.IsAbs(p) {
			continue
		}
		if _, statErr := os.Stat(p); statErr != nil {
			logWarn.Warn(warn.AgyAnchor, p, statErr)
			continue
		}
		candidates = append(candidates, p)
	}
	for _, c := range candidates {
		info, statErr := os.Stat(filepath.Join(c, dir.Context))
		if statErr != nil || !info.IsDir() {
			continue
		}
		if c == wd {
			return
		}
		if chErr := os.Chdir(c); chErr != nil {
			logWarn.Warn(warn.AgyAnchor, c, chErr)
			continue
		}
		rc.Reset()
		return
	}
}
