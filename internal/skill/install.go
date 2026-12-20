//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package skill

import (
	"os"
	"path/filepath"

	"github.com/ActiveMemory/ctx/internal/config/fs"
	cfgSkill "github.com/ActiveMemory/ctx/internal/config/skill"
	cfgWarn "github.com/ActiveMemory/ctx/internal/config/warn"
	errSkill "github.com/ActiveMemory/ctx/internal/err/skill"
	ctxIo "github.com/ActiveMemory/ctx/internal/io"
	logWarn "github.com/ActiveMemory/ctx/internal/log/warn"
)

// Install copies a skill from the source directory into skillsDir/<name>/.
// The source must contain a valid SKILL.md with parseable YAML frontmatter.
// The skill name is derived from the parsed frontmatter.
//
// Parameters:
//   - source: path to the directory containing the skill.
//   - skillsDir: root directory where skills are installed.
//
// Returns:
//   - *Skill: the installed skill metadata.
//   - error: non-nil if the source is invalid or the copy fails.
func Install(source, skillsDir string) (*Skill, error) {
	manifestPath := filepath.Join(source, cfgSkill.SkillManifest)

	data, readErr := ctxIo.SafeReadUserFile(manifestPath)
	if readErr != nil {
		return nil, errSkill.NotValidSource(readErr)
	}

	sk, parseErr := parseManifest(data, filepath.Base(source), source)
	if parseErr != nil {
		return nil, errSkill.InvalidManifest(cfgSkill.SkillManifest, parseErr)
	}

	if sk.Name == "" {
		return nil, errSkill.MissingName(cfgSkill.SkillManifest)
	}

	if nameErr := checkName(sk.Name); nameErr != nil {
		return nil, nameErr
	}

	destDir := filepath.Join(skillsDir, sk.Name)
	if linkErr := checkRealDir(destDir, sk.Name); linkErr != nil {
		return nil, linkErr
	}
	// Copying a directory into its own subtree never ends.
	if rel, relErr := filepath.Rel(source, skillsDir); relErr == nil &&
		filepath.IsLocal(rel) {
		return nil, errSkill.SourceContainsDest(source)
	}
	if mkdirErr := ctxIo.SafeMkdirAll(
		destDir, fs.PermRestrictedDir,
	); mkdirErr != nil {
		return nil, errSkill.CreateDest(mkdirErr)
	}

	if copyErr := copyDir(source, destDir); copyErr != nil {
		// Clean up partial copy on failure.
		if rmErr := os.RemoveAll(destDir); rmErr != nil {
			logWarn.Warn(cfgWarn.Remove, destDir, rmErr)
		}
		return nil, errSkill.Install(sk.Name, copyErr)
	}

	sk.Dir = destDir
	return sk, nil
}
