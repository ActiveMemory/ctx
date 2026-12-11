//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package journal

import "time"

// Journal state file.
const (
	// File is the processing state file in .context/journal/.
	File = ".state.json"
	// FileLock is the import lock file in .context/journal/. An
	// import holds it from loading File to saving it.
	FileLock = ".import.lock"
)

// LockStaleAge is the age past which FileLock is treated as left
// behind by a killed import and taken over.
const LockStaleAge = 10 * time.Minute
