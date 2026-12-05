//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package regex

import "regexp"

// CodexExitCode matches the exit-status header line in plain-text
// Codex CLI command outputs ("Process exited with code N" or
// "Exit code: N") and captures the signed integer exit code in
// group 1. Consumed by internal/journal/parser to mark non-zero
// ToolResult executions as errors.
var CodexExitCode = regexp.MustCompile(
	`(?m)^(?:Process exited with code|Exit code:)\s+(-?\d+)\b`,
)
