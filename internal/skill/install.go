//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package skill

import (
	"errors"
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
// A skill already installed under that name is replaced by the new
// copy, and only once the copy is complete. The source may be given
// in any spelling (relative, through a symbolic link); it is refused
// when it contains the skills directory or is the installed skill.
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
	info, statErr := ctxIo.SafeStat(destDir)
	if statErr != nil && !errors.Is(statErr, os.ErrNotExist) {
		return nil, errSkill.CreateDest(statErr)
	}
	if statErr == nil && !info.IsDir() {
		return nil, errSkill.NotValidDir(sk.Name)
	}

	// The source is compared with where the copy lands as real
	// absolute paths, directory by directory: ".", a link to the
	// project root, and its name in another case are the same
	// directory as its absolute path.
	realSource, sourceErr := realPath(source)
	if sourceErr != nil {
		return nil, errSkill.NotValidSource(sourceErr)
	}
	realSkills, skillsErr := realPath(skillsDir)
	if skillsErr != nil {
		return nil, errSkill.CreateDest(skillsErr)
	}
	// Copying a directory into its own subtree never ends.
	if within(realSource, realSkills) {
		return nil, errSkill.SourceContainsDest(source)
	}
	// Installing a skill from its installed copy reads the files
	// it is replacing.
	if within(filepath.Join(realSkills, sk.Name), realSource) {
		return nil, errSkill.SourceInsideDest(source, sk.Name)
	}

	// The copy is made next to the skill and moved into place
	// when it is complete, so a failed install leaves a skill
	// that is already installed as it was.
	stage := stagePath(skillsDir)
	if mkdirErr := ctxIo.SafeMkdirAll(
		stage, fs.PermRestrictedDir,
	); mkdirErr != nil {
		return nil, errSkill.CreateDest(mkdirErr)
	}
	copyErr := copyDir(source, stage)
	if copyErr == nil {
		// A manifest that is a symbolic link was read above and
		// skipped by the copy; the staged copy is not a skill.
		_, copyErr = ctxIo.SafeStat(
			filepath.Join(stage, cfgSkill.SkillManifest),
		)
	}
	if copyErr == nil {
		copyErr = replaceDir(stage, destDir)
	}
	if copyErr != nil {
		if rmErr := os.RemoveAll(stage); rmErr != nil {
			logWarn.Warn(cfgWarn.Remove, stage, rmErr)
		}
		return nil, errSkill.Install(sk.Name, copyErr)
	}

	sk.Dir = destDir
	return sk, nil
}
