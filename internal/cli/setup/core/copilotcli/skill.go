//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package copilotcli

import (
	"bytes"
	"path/filepath"
	"sort"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/assets/read/agent"
	"github.com/ActiveMemory/ctx/internal/config/fs"
	cfgHook "github.com/ActiveMemory/ctx/internal/config/hook"
	errFs "github.com/ActiveMemory/ctx/internal/err/fs"
	ctxIo "github.com/ActiveMemory/ctx/internal/io"
	"github.com/ActiveMemory/ctx/internal/validate"
	writeSetup "github.com/ActiveMemory/ctx/internal/write/setup"
)

// deploySkills creates .github/skills/<name>/SKILL.md for each
// embedded Copilot CLI skill template. Identical files are skipped;
// a file that differs from the shipped copy is refreshed, so
// rerunning setup after an upgrade replaces skill text an older ctx
// shipped. A refresh also replaces local edits, and is reported as a
// refresh. As in the Codex, OpenCode and Pi deployers, a SKILL.md
// that is a symlink or another non-regular file, or that cannot be
// read, is an error: setup neither writes through a link nor
// replaces a file it could not compare. Skills are processed in sorted
// name order and deployment stops at the first error, leaving later
// skills untouched until the target is fixed and setup is rerun.
//
// Parameters:
//   - cmd: Cobra command for output messages
//
// Returns:
//   - error: Non-nil if a target is not a regular file, or a skill
//     read or file write fails
func deploySkills(cmd *cobra.Command) error {
	skills, readErr := agent.CopilotCLISkills()
	if readErr != nil {
		return readErr
	}

	// Iterate in sorted order so that a run that stops at an error
	// leaves the same skills written every time.
	names := make([]string, 0, len(skills))
	for name := range skills {
		names = append(names, name)
	}
	sort.Strings(names)

	skillsBase := filepath.Join(cfgHook.DirGitHub, cfgHook.DirGitHubSkills)
	for _, name := range names {
		content := skills[name]
		skillDir := filepath.Join(skillsBase, name)
		target := filepath.Join(skillDir, cfgHook.FileSKILLMd)

		exists, validateErr := validate.ManagedTarget(target)
		if validateErr != nil {
			return validateErr
		}
		if exists {
			existing, existingErr := ctxIo.SafeReadUserFile(target)
			if existingErr != nil {
				return errFs.FileRead(target, existingErr)
			}
			if bytes.Equal(existing, content) {
				writeSetup.InfoCopilotCLISkipped(cmd, target)
				continue
			}
		}

		if mkErr := ctxIo.SafeMkdirAll(skillDir, fs.PermExec); mkErr != nil {
			return mkErr
		}
		if wErr := ctxIo.SafeWriteFileAtomic(
			target, content, fs.PermFile,
		); wErr != nil {
			return wErr
		}
		if exists {
			writeSetup.InfoCopilotCLIRefreshed(cmd, target)
			continue
		}
		writeSetup.InfoCopilotCLICreated(cmd, target)
	}
	return nil
}
