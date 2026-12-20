//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package bridge

import (
	"fmt"
	"strings"

	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	"github.com/ActiveMemory/ctx/internal/config/token"
	"github.com/ActiveMemory/ctx/internal/entity"
	errMcp "github.com/ActiveMemory/ctx/internal/err/mcp"
)

// Call runs a bridged tool: it builds the argument vector from
// the MCP arguments, then either executes the command in-process
// or, for a detached tool, starts it as a separate ctx process
// and returns at once.
//
// Parameters:
//   - d: runtime dependencies; Spawn starts detached commands
//   - t: the tool declaration
//   - args: MCP tool arguments as decoded from JSON
//
// Returns:
//   - string: the command's output, or the detached-start notice
//   - error: argument validation error, the command's failure
//     with its output, or a start error
func Call(
	d *entity.MCPDeps, t Tool, args map[string]interface{},
) (string, error) {
	argv, cleanup, argvErr := Argv(t, args)
	if argvErr != nil {
		return "", argvErr
	}
	defer cleanup()

	if len(t.Detached) > 0 {
		pid, startErr := d.Spawn(append(
			append([]string{}, t.Detached...), argv...,
		))
		if startErr != nil {
			return "", errMcp.Detach(
				strings.Join(t.Detached, token.Space), startErr,
			)
		}
		return fmt.Sprintf(
			desc.Text(text.DescKeyMCPBridgeDetached),
			strings.Join(t.Detached, token.Space), pid,
		), nil
	}

	output, runErr := Exec(t.Cmd(), argv, t.Timeout)
	if runErr != nil {
		return "", errMcp.CommandFailed(output, runErr)
	}
	return output, nil
}
