//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package skill

// SkillManifest is the expected filename inside each
// skill directory.
const SkillManifest = "SKILL.md"

// StagePrefix starts the name of the directory an install copies
// into before it takes the skill's place. The leading dot keeps
// it apart from skill names.
const StagePrefix = ".install-"

// RetiredSuffix ends the name an installed skill carries while
// the copy replacing it moves into place.
const RetiredSuffix = ".old"

// NameTrailing holds the characters a skill name may not end in:
// Windows drops them from the end of a file name, so such a name
// opens a different directory from the one it spells.
const NameTrailing = ". "
