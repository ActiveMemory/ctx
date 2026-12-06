//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package freehand

import (
	"bytes"
	"os"
	"path/filepath"
	"sort"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/assets/read/agent"
	coreAgents "github.com/ActiveMemory/ctx/internal/cli/setup/core/agents"
	"github.com/ActiveMemory/ctx/internal/codex"
	cfgAsset "github.com/ActiveMemory/ctx/internal/config/asset"
	"github.com/ActiveMemory/ctx/internal/config/fs"
	cfgHook "github.com/ActiveMemory/ctx/internal/config/hook"
	cfgSetup "github.com/ActiveMemory/ctx/internal/config/setup"
	errFs "github.com/ActiveMemory/ctx/internal/err/fs"
	ctxIo "github.com/ActiveMemory/ctx/internal/io"
	writeSetup "github.com/ActiveMemory/ctx/internal/write/setup"
)

// deploySkills writes `.freehand/skills/<name>/SKILL.md` and
// `references/` for every embedded Agent Skill. Identical files are
// skipped, stale ctx-managed skills are refreshed, and foreign files
// are left untouched with a notice.
//
// Parameters:
//   - cmd: Cobra command for output messages
//
// Returns:
//   - error: non-nil if directory creation, validation, or write fails
func deploySkills(cmd *cobra.Command) error {
	skills, readErr := agent.CodexSkills()
	if readErr != nil {
		return readErr
	}
	refs, refErr := agent.SkillReferences(cfgAsset.DirCodexSkills)
	if refErr != nil {
		return refErr
	}

	names := make([]string, 0, len(skills))
	for name := range skills {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		content := skills[name]
		skillDir := filepath.Join(cfgSetup.SkillsPathFreeHand, name)
		target := filepath.Join(skillDir, cfgHook.FileSKILLMd)
		if _, validateErr := validateManagedTarget(target); validateErr != nil {
			return validateErr
		}

		if existing, statErr := ctxIo.SafeReadUserFile(target); statErr == nil {
			if bytes.Equal(existing, content) {
				writeSetup.InfoFreeHandSkipped(cmd, target)
				if refDeployErr := coreAgents.DeployReferences(
					cmd, cfgSetup.SkillsPathFreeHand, name, refs[name],
					validateManagedTarget, writeSetup.InfoFreeHandCreated,
				); refDeployErr != nil {
					return refDeployErr
				}
				continue
			}
			if !codex.SkillManaged(existing, name) {
				writeSetup.InfoFreeHandRejected(cmd, target)
				continue
			}
		} else if !os.IsNotExist(statErr) {
			return errFs.FileRead(target, statErr)
		}

		if mkErr := ctxIo.SafeMkdirAll(
			skillDir, fs.PermExec,
		); mkErr != nil {
			return errFs.Mkdir(skillDir, mkErr)
		}

		if wErr := ctxIo.SafeWriteFile(
			target, content, fs.PermFile,
		); wErr != nil {
			return errFs.FileWrite(target, wErr)
		}
		writeSetup.InfoFreeHandCreated(cmd, target)
		if refDeployErr := coreAgents.DeployReferences(
			cmd, cfgSetup.SkillsPathFreeHand, name, refs[name],
			validateManagedTarget, writeSetup.InfoFreeHandCreated,
		); refDeployErr != nil {
			return refDeployErr
		}
	}

	return nil
}
