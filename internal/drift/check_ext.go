//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package drift

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	"github.com/ActiveMemory/ctx/internal/claude"
	cfgClaude "github.com/ActiveMemory/ctx/internal/config/claude"
	cfgDrift "github.com/ActiveMemory/ctx/internal/config/drift"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	"github.com/ActiveMemory/ctx/internal/config/file"
	"github.com/ActiveMemory/ctx/internal/config/fs"
	cfgHook "github.com/ActiveMemory/ctx/internal/config/hook"
	"github.com/ActiveMemory/ctx/internal/config/marker"
	"github.com/ActiveMemory/ctx/internal/config/token"
	ctxIo "github.com/ActiveMemory/ctx/internal/io"
	"github.com/ActiveMemory/ctx/internal/rc"
	"github.com/ActiveMemory/ctx/internal/steering"
	"github.com/ActiveMemory/ctx/internal/trigger"
)

// supportedTools lists the valid tool identifiers for ctx. The
// invalid-tool warning prints this list, so a new tool needs no
// text change.
var supportedTools = []string{
	cfgHook.ToolClaude,
	cfgHook.ToolCursor,
	cfgHook.ToolCline,
	cfgHook.ToolKiro,
	cfgHook.ToolCodex,
	cfgHook.ToolAgy,
	cfgHook.ToolFreeHand,
}

// checkSteeringTools validates that all steering files reference only
// supported tool identifiers in their tools list.
//
// Parameters:
//   - report: Report to append warnings to (modified in place)
func checkSteeringTools(report *Report) {
	steeringDir := rc.SteeringDir()

	files, err := steering.LoadAll(steeringDir)
	if err != nil {
		// Directory doesn't exist or can't be read; skip silently.
		report.Passed = append(report.Passed, cfgDrift.CheckSteeringTools)
		return
	}

	found := false
	for _, sf := range files {
		for _, tool := range sf.Tools {
			if !slices.Contains(supportedTools, tool) {
				report.Warnings = append(report.Warnings, Issue{
					File: filepath.Base(sf.Path),
					Type: cfgDrift.IssueInvalidTool,
					Message: fmt.Sprintf(
						desc.Text(text.DescKeyDriftInvalidTool), tool,
						strings.Join(supportedTools, token.CommaSpace),
					),
				})
				found = true
			}
		}
	}

	if !found {
		report.Passed = append(report.Passed, cfgDrift.CheckSteeringTools)
	}
}

// checkHookPerms scans hook directories for scripts that lack the
// executable permission bit.
//
// Parameters:
//   - report: Report to append warnings to (modified in place)
func checkHookPerms(report *Report) {
	hooksDir := rc.HooksDir()

	// Scan the raw directories to find scripts without the executable bit.
	// We don't use trigger.Discover here because it skips non-executable scripts.
	found := false
	for _, ht := range trigger.ValidTypes() {
		typeDir := filepath.Join(hooksDir, ht)
		entries, readErr := os.ReadDir(typeDir)
		if readErr != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			info, infoErr := e.Info()
			if infoErr != nil {
				continue
			}
			if info.Mode().Perm()&fs.ExecBitMask == 0 {
				report.Warnings = append(report.Warnings, Issue{
					File:    filepath.Join(ht, e.Name()),
					Type:    cfgDrift.IssueHookNoExec,
					Message: desc.Text(text.DescKeyDriftHookNoExec),
					Path:    filepath.Join(typeDir, e.Name()),
				})
				found = true
			}
		}
	}

	if !found {
		report.Passed = append(report.Passed, cfgDrift.CheckHookPerms)
	}
}

// checkSyncStaleness compares synced tool-native files against what
// steering.SyncTool would produce. If they differ, the synced file
// is stale.
//
// Parameters:
//   - report: Report to append warnings to (modified in place)
func checkSyncStaleness(report *Report) {
	steeringDir := rc.SteeringDir()

	files, err := steering.LoadAll(steeringDir)
	if err != nil {
		// No steering files; nothing to check.
		report.Passed = append(report.Passed, cfgDrift.CheckSyncStaleness)
		return
	}

	if len(files) == 0 {
		report.Passed = append(report.Passed, cfgDrift.CheckSyncStaleness)
		return
	}

	// Tool-native outputs are written to the project root, which
	// under the explicit-context-dir model is the parent of the
	// declared context directory. Using CWD here broke checks when
	// `ctx drift` was invoked from a subdirectory (spec:
	// specs/explicit-context-dir.md).
	root, ok := projectRoot(report)
	if !ok {
		return
	}

	found := false
	// Check only tools "in play": those with an existing synced
	// output. A project that never synced a tool (e.g. Claude-only)
	// is not nagged to generate outputs for editors it does not use.
	for _, tool := range steering.SyncableTools() {
		if !steering.Synced(steeringDir, root, tool) {
			continue
		}
		stale := steering.StaleFiles(steeringDir, root, tool)
		for _, name := range stale {
			report.Warnings = append(report.Warnings, Issue{
				File:    name,
				Type:    cfgDrift.IssueStaleSyncFile,
				Message: desc.Text(text.DescKeyDriftStaleSyncFile),
				Path: fmt.Sprintf(
					desc.Text(text.DescKeyDriftToolSuffix),
					name, tool),
			})
			found = true
		}
	}

	if !found {
		report.Passed = append(report.Passed, cfgDrift.CheckSyncStaleness)
	}
}

// checkRCTool validates that the .ctxrc tool field contains a supported
// tool identifier.
//
// Parameters:
//   - report: Report to append warnings to (modified in place)
func checkRCTool(report *Report) {
	tool := rc.Tool()

	// Empty tool field is valid: it means no tool is configured.
	if tool == "" {
		report.Passed = append(report.Passed, cfgDrift.CheckRCTool)
		return
	}

	if !slices.Contains(supportedTools, tool) {
		report.Warnings = append(report.Warnings, Issue{
			File: file.CtxRC,
			Type: cfgDrift.IssueInvalidTool,
			Message: fmt.Sprintf(
				desc.Text(text.DescKeyDriftInvalidTool), tool,
				strings.Join(supportedTools, token.CommaSpace),
			),
		})
		return
	}

	report.Passed = append(report.Passed, cfgDrift.CheckRCTool)
}

// checkAgentsBridge warns when CLAUDE.md imports an AGENTS.md that is
// missing or has no ctx block: Claude Code then loads no ctx
// instructions through the bridge.
//
// The import is looked up in CLAUDE.md's ctx block when it has one
// (the bridge ctx init writes), otherwise in the whole file (an
// import of the user's own, which init leaves as the only route).
//
// Parameters:
//   - report: Report to append warnings to (modified in place)
func checkAgentsBridge(report *Report) {
	root, ok := projectRoot(report)
	if !ok {
		return
	}
	content, readErr := ctxIo.SafeReadFile(root, cfgClaude.Md)
	if readErr != nil {
		// No readable CLAUDE.md: no bridge to check.
		report.Passed = append(report.Passed, cfgDrift.CheckAgentsBridge)
		return
	}
	scope := string(content)
	if _, block, found := strings.Cut(scope, marker.CtxStart); found {
		scope, _, _ = strings.Cut(block, marker.CtxEnd)
	}
	// A missing or unreadable AGENTS.md has no ctx block either.
	agents, agentsErr := ctxIo.SafeReadFile(root, cfgHook.FileAgentsMd)
	if !claude.Imports(scope, cfgHook.FileAgentsMd) ||
		(agentsErr == nil && claude.AgentsMarked(string(agents))) {
		report.Passed = append(report.Passed, cfgDrift.CheckAgentsBridge)
		return
	}
	report.Warnings = append(report.Warnings, Issue{
		File: cfgClaude.Md,
		Type: cfgDrift.IssueBridgeTarget,
		Message: fmt.Sprintf(
			desc.Text(text.DescKeyDriftBridgeTarget), cfgHook.FileAgentsMd,
		),
	})
}

// projectRoot returns the project root, the parent of the declared
// context directory, so a check run from a subdirectory still sees
// the right tree.
//
// Parameters:
//   - report: Report to append the resolution warning to
//
// Returns:
//   - string: The project root
//   - bool: False if the context directory could not be resolved
//     (the warning is already in report)
func projectRoot(report *Report) (string, bool) {
	ctxDir, ctxErr := rc.ContextDir()
	if ctxErr != nil {
		report.Warnings = append(report.Warnings, Issue{
			Message: ctxErr.Error(),
		})
		return "", false
	}
	return filepath.Dir(ctxDir), true
}
