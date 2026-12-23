//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package skill

import (
	"crypto/rand"
	"errors"
	"os"
	"path/filepath"

	cfgSkill "github.com/ActiveMemory/ctx/internal/config/skill"
	cfgWarn "github.com/ActiveMemory/ctx/internal/config/warn"
	logWarn "github.com/ActiveMemory/ctx/internal/log/warn"
)

// realPath returns path as an absolute path with symbolic links
// resolved, so two spellings of one directory compare equal. A
// path that does not exist yet is resolved through its deepest
// existing ancestor.
//
// Parameters:
//   - path: relative or absolute path
//
// Returns:
//   - string: the absolute, link-free path
//   - error: the working directory could not be read
func realPath(path string) (string, error) {
	abs, absErr := filepath.Abs(path)
	if absErr != nil {
		return "", absErr
	}
	existing, rest := abs, ""
	for {
		resolved, linkErr := filepath.EvalSymlinks(existing)
		if linkErr == nil {
			return filepath.Join(resolved, rest), nil
		}
		parent := filepath.Dir(existing)
		if parent == existing {
			return abs, nil
		}
		rest = filepath.Join(filepath.Base(existing), rest)
		existing = parent
	}
}

// within reports whether path is root or lies below it. Each
// directory from path upwards is compared with root as a file, not
// as a string, so a spelling that differs only in case on a
// case-insensitive filesystem is still the same directory. Parts
// of path that do not exist yet are passed over; a root that does
// not exist contains nothing.
//
// Parameters:
//   - root: absolute, link-free directory
//   - path: absolute, link-free path to test
//
// Returns:
//   - bool: true when path is root or inside it
func within(root, path string) bool {
	rootInfo, rootErr := os.Stat(root)
	if rootErr != nil {
		return false
	}
	for current := path; ; {
		info, statErr := os.Stat(current)
		if statErr == nil && os.SameFile(rootInfo, info) {
			return true
		}
		parent := filepath.Dir(current)
		if parent == current {
			return false
		}
		current = parent
	}
}

// stagePath returns a fresh path under skillsDir for an install
// to copy into before the copy takes the skill's place.
//
// Parameters:
//   - skillsDir: root directory where skills are installed
//
// Returns:
//   - string: a path that does not exist yet
func stagePath(skillsDir string) string {
	return filepath.Join(skillsDir, cfgSkill.StagePrefix+rand.Text())
}

// replaceDir moves the staged copy to dest. A skill already at
// dest is moved aside first and deleted only once the staged copy
// is in place; if that move fails, the skill is put back.
//
// Parameters:
//   - stage: directory holding the complete new copy
//   - dest: the skill's directory, <skillsDir>/<name>
//
// Returns:
//   - error: a rename failed. dest is as it was before the call,
//     unless the error also carries a failure to put the skill
//     back: it is then still complete under the name that error
//     gives
func replaceDir(stage, dest string) error {
	retired := stage + cfgSkill.RetiredSuffix
	retireErr := os.Rename(dest, retired)
	if retireErr != nil && !errors.Is(retireErr, os.ErrNotExist) {
		return retireErr
	}
	if moveErr := os.Rename(stage, dest); moveErr != nil {
		if retireErr == nil {
			return errors.Join(moveErr, os.Rename(retired, dest))
		}
		return moveErr
	}
	if retireErr == nil {
		if rmErr := os.RemoveAll(retired); rmErr != nil {
			logWarn.Warn(cfgWarn.Remove, retired, rmErr)
		}
	}
	return nil
}
