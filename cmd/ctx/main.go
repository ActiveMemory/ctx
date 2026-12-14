//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

// package main is the main entry point of the app.
package main

import (
	"os"

	"github.com/ActiveMemory/ctx/internal/assets/read/lookup"
	"github.com/ActiveMemory/ctx/internal/bootstrap"
	coreSession "github.com/ActiveMemory/ctx/internal/cli/system/core/session"
	writeErr "github.com/ActiveMemory/ctx/internal/write/err"
)

// main is the entry point of the application.
func main() {
	lookup.Init()
	cmd := bootstrap.Initialize(bootstrap.RootCmd())

	if err := cmd.Execute(); err != nil {
		writeErr.With(cmd, err)
		// Antigravity discards a failed hook's stdout and fails a
		// PreToolUse hook closed. Exit 0 so what the hook already
		// printed (one JSON object, or nothing) stays its answer; the
		// error above goes to stderr, which Antigravity logs.
		if coreSession.Agy() {
			return
		}
		os.Exit(1)
	}
}
