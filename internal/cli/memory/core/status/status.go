//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package status

import (
	"path/filepath"
	"time"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/cli/memory/core/count"
	"github.com/ActiveMemory/ctx/internal/cli/memory/core/resolve"
	"github.com/ActiveMemory/ctx/internal/config/dir"
	"github.com/ActiveMemory/ctx/internal/config/memory"
	cfgTime "github.com/ActiveMemory/ctx/internal/config/time"
	errMemory "github.com/ActiveMemory/ctx/internal/err/memory"
	"github.com/ActiveMemory/ctx/internal/format"
	"github.com/ActiveMemory/ctx/internal/io"
	mem "github.com/ActiveMemory/ctx/internal/memory"
	writeMem "github.com/ActiveMemory/ctx/internal/write/memory"
)

// Report prints memory bridge status including source location,
// last sync time, line counts, drift indicator, and archive count,
// and reports drift to the caller instead of exiting. The MCP
// server calls it directly: a tool call must never end the
// process.
//
// Parameters:
//   - cmd: Cobra command for output routing.
//
// Returns:
//   - bool: true when the source differs from the mirror.
//   - error: on discovery failure.
func Report(cmd *cobra.Command) (bool, error) {
	contextDir, projectRoot, err := resolve.ContextAndRoot(cmd)
	if err != nil {
		return false, err
	}

	sourcePath, discoverErr := mem.DiscoverPath(projectRoot)
	if discoverErr != nil {
		writeMem.BridgeHeader(cmd)
		writeMem.SourceNotActive(cmd)
		return false, errMemory.NotFound()
	}

	writeMem.BridgeHeader(cmd)
	writeMem.Source(cmd, sourcePath)
	writeMem.Mirror(cmd, memory.PathMemoryMirror)

	// Last sync time
	state, _ := mem.LoadState(contextDir)
	if state.LastSync != nil {
		ago := time.Since(*state.LastSync).Truncate(time.Minute)
		writeMem.LastSync(cmd,
			state.LastSync.Local().Format(cfgTime.DateTimeFmt),
			format.Duration(ago))
	} else {
		writeMem.LastSyncNever(cmd)
	}

	writeMem.StatusSeparator(cmd)

	// Source line count
	hasDrift := mem.HasDrift(contextDir, sourcePath)
	if sourceData, readErr := io.SafeReadFile(
		filepath.Dir(sourcePath), filepath.Base(sourcePath),
	); readErr == nil {
		writeMem.SourceLines(cmd, count.FileLines(sourceData), hasDrift)
	}

	// Mirror line count
	memoryDir := filepath.Join(contextDir, dir.Memory)
	if mirrorData, readErr := io.SafeReadFile(
		memoryDir, memory.Mirror,
	); readErr == nil {
		writeMem.MirrorLines(cmd, count.FileLines(mirrorData))
	} else {
		writeMem.MirrorNotSynced(cmd)
	}

	// Drift
	if hasDrift {
		writeMem.DriftDetected(cmd)
	} else {
		writeMem.DriftNone(cmd)
	}

	// Archives
	archiveCount := mem.ArchiveCount(contextDir)
	writeMem.Archives(cmd, archiveCount, dir.MemoryArchive)

	return hasDrift, nil
}
