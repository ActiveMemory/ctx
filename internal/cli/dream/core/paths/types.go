//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package paths

// Resolved holds the dream working locations for one invocation.
//
// Fields:
//   - Root: absolute project root (parent of .context)
//   - Dreams: absolute path to the gitignored dreams/ notebook
//   - Ideas: absolute path to the ideas/ source directory
//   - Journal: absolute path to the .context/journal/ directory
//   - Episodes: absolute path to the dreams/episodes/ digest directory
type Resolved struct {
	// Root is the absolute project root (parent of .context).
	Root string
	// Dreams is the absolute path to the gitignored dreams/ notebook.
	Dreams string
	// Ideas is the absolute path to the ideas/ source directory.
	Ideas string
	// Journal is the absolute path to the .context/journal/ directory.
	Journal string
	// Episodes is the absolute path to the dreams/episodes/ digest
	// directory.
	Episodes string
}
