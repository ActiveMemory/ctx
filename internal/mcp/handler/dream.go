//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package handler

import (
	"path/filepath"
	"strings"
	"time"

	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	dreamPaths "github.com/ActiveMemory/ctx/internal/cli/dream/core/paths"
	cfgDream "github.com/ActiveMemory/ctx/internal/config/dream"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	engine "github.com/ActiveMemory/ctx/internal/dream"
	"github.com/ActiveMemory/ctx/internal/entity"
	ctxIo "github.com/ActiveMemory/ctx/internal/io"
)

// DreamStatus reports the state of the dreams/ notebook: how many
// passes have published a run, the newest run, how many proposals
// await review, whether a pass holds the notebook lock right now,
// whether the last pass failed, and what the last pass started
// with ctx_dream_run printed. That tool returns before the pass
// has even decided whether it is due, so this is where a client
// finds out what happened.
//
// Parameters:
//   - d: runtime dependencies carrying the context directory
//
// Returns:
//   - string: status lines, or a no-runs message
//   - error: path resolution, lock, ledger, or proposal read error
func DreamStatus(d *entity.MCPDeps) (string, error) {
	loc, locErr := dreamPaths.Resolve()
	if locErr != nil {
		return "", locErr
	}
	runs, runsErr := engine.RunDirs(loc.Dreams)
	if runsErr != nil {
		return "", runsErr
	}
	running, runningErr := dreamRunning(loc.Dreams)
	if runningErr != nil {
		return "", runningErr
	}
	_, failStatErr := ctxIo.SafeStat(
		filepath.Join(loc.Dreams, cfgDream.FileFailed),
	)
	failed := failStatErr == nil
	logText, logTime := spawnLog(d.ContextDir, cfgDream.ArgDream)

	if len(runs) == 0 && !running && !failed && logText == "" {
		return desc.Text(text.DescKeyMCPDreamStatusNone), nil
	}

	ledger, ledgerErr := engine.ReadLedger(loc.Dreams)
	if ledgerErr != nil {
		return "", ledgerErr
	}
	pending, pendingErr := engine.PendingAcrossRuns(
		loc.Root, loc.Dreams, ledger,
	)
	if pendingErr != nil {
		return "", pendingErr
	}

	latest := desc.Text(text.DescKeyMCPDreamStatusNoRun)
	if len(runs) > 0 {
		latest = filepath.Base(runs[len(runs)-1])
	}

	var sb strings.Builder
	ctxIo.SafeFprintf(
		&sb, desc.Text(text.DescKeyMCPDreamStatusFormat),
		len(runs), latest, len(pending), running, failed,
	)
	if logText != "" {
		ctxIo.SafeFprintf(
			&sb, desc.Text(text.DescKeyMCPDreamStatusLog),
			logTime.UTC().Format(time.RFC3339), logText,
		)
	}
	return sb.String(), nil
}
