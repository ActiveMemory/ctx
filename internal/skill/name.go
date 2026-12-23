//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package skill

import (
	"os"
	"path/filepath"
	"strings"

	cfgSkill "github.com/ActiveMemory/ctx/internal/config/skill"
	"github.com/ActiveMemory/ctx/internal/config/token"
	errSkill "github.com/ActiveMemory/ctx/internal/err/skill"
)

// checkName rejects a skill name that is not a single folder
// name, or that ends in a dot or a space. Every skill lives at
// <skillsDir>/<name>, so a name with a path separator, an empty
// name, "." or ".." would make load, install, or remove act on a
// directory outside the skills directory: removing ".." would
// delete the whole context directory.
//
// Parameters:
//   - name: skill name from a caller or from a skill manifest
//
// Returns:
//   - error: nil for a plain folder name, [errSkill.InvalidName]
//     otherwise
func checkName(name string) error {
	// IsLocal turns away "", "..", and every absolute or escaping
	// path. Comparing with the last element turns away whatever
	// still holds a separator. "." is local and its own last
	// element, so it is named. Rooting the name and taking its
	// last element is not enough: "/" survives that, and joined
	// to the skills directory it is the skills directory itself.
	//
	// Windows drops dots and spaces from the end of a name, so
	// "..." or " " can open the skills directory and "a." the
	// skill "a". A name ending in either is refused everywhere.
	if name == token.Dot || !filepath.IsLocal(name) ||
		filepath.Base(name) != name ||
		strings.TrimRight(name, cfgSkill.NameTrailing) != name {
		return errSkill.InvalidName(name)
	}
	return nil
}

// checkRealDir rejects a skill directory that is a symbolic link.
// A link under the skills directory can point anywhere; following
// it would let load read, install overwrite, or remove delete a
// directory outside the skills directory. A path that does not
// exist is fine: the caller reports that itself.
//
// Parameters:
//   - dir: the skill's directory, <skillsDir>/<name>
//   - name: the skill name, for the error
//
// Returns:
//   - error: [errSkill.IsSymlink] when dir is a symbolic link
func checkRealDir(dir, name string) error {
	info, statErr := os.Lstat(dir)
	if statErr == nil && info.Mode()&os.ModeSymlink != 0 {
		return errSkill.IsSymlink(name)
	}
	return nil
}
