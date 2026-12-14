//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package parser

import (
	"os"
	"path/filepath"
	"runtime"
	"sync"

	cfgCopilot "github.com/ActiveMemory/ctx/internal/config/copilot"
	"github.com/ActiveMemory/ctx/internal/config/env"
	cfgHook "github.com/ActiveMemory/ctx/internal/config/hook"
)

// copilotCLIRoots returns the directories [CopilotCLISessionDirs]
// checks, whether or not they exist. It reads only the environment,
// so [CopilotCLI.Matches] can call it for every probed file.
//
// Returns:
//   - []string: candidate session directories; nil when the home
//     directory cannot be determined
func copilotCLIRoots() []string {
	copilotHome := os.Getenv(cfgHook.EnvCopilotHome)
	if copilotHome == "" {
		home, homeErr := os.UserHomeDir()
		if homeErr != nil {
			return nil
		}
		copilotHome = filepath.Join(home, cfgHook.DirCopilotHome)
	}

	// Check common session subdirectories
	candidates := []string{cfgCopilot.DirSessions, cfgCopilot.DirHistory}
	var roots []string
	for _, sub := range candidates {
		roots = append(roots, filepath.Join(copilotHome, sub))
	}

	// On Windows, also check under LOCALAPPDATA
	if runtime.GOOS == env.OSWindows {
		localAppData := os.Getenv(env.LocalAppData)
		if localAppData != "" {
			for _, sub := range candidates {
				roots = append(roots, filepath.Join(
					localAppData, cfgCopilot.CLIAppName, sub,
				))
			}
		}
	}

	return roots
}

// resolvedCLIRoots memoizes [filepath.EvalSymlinks] of each Copilot
// CLI session root, keyed by the root. [CopilotCLI.Matches] runs for
// every file a scan probes, and resolving the roots on every call made
// scans several times slower. [CopilotCLISessionDirs] clears it, so
// a root created or relinked since the last scan is resolved again.
var resolvedCLIRoots sync.Map

// resolvedCLIRoot returns root with its symlinks resolved, or root
// itself when it cannot be resolved (for example, it does not exist).
// The result is memoized in [resolvedCLIRoots].
//
// Parameters:
//   - root: a directory [copilotCLIRoots] returns
//
// Returns:
//   - string: the resolved root, or root
func resolvedCLIRoot(root string) string {
	if cached, ok := resolvedCLIRoots.Load(root); ok {
		if resolved, isString := cached.(string); isString {
			return resolved
		}
	}
	resolved, evalErr := filepath.EvalSymlinks(root)
	if evalErr != nil {
		resolved = root
	}
	resolvedCLIRoots.Store(root, resolved)
	return resolved
}
