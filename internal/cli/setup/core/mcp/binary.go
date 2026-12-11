//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package mcp

import (
	"os"
	"os/exec"
	"path/filepath"

	mcpServer "github.com/ActiveMemory/ctx/internal/config/mcp/server"
)

// Binary returns the ctx binary an MCP client should launch.
//
// Tools started from a desktop launcher do not inherit the shell's
// PATH, so a bare "ctx" can fail to spawn there. The name is resolved
// to an absolute path through exec.LookPath; when ctx is not on PATH
// (setup run as ./ctx or by full path before installation) the
// running binary's own path is used. The bare name is returned only
// when neither lookup succeeds.
//
// Returns:
//   - string: Absolute path to ctx, or the bare command name
func Binary() string {
	bin := mcpServer.Command
	if resolved, err := exec.LookPath(bin); err == nil {
		if abs, absErr := filepath.Abs(resolved); absErr == nil {
			bin = abs
		}
	} else if self, selfErr := os.Executable(); selfErr == nil {
		bin = self
	}
	return bin
}
