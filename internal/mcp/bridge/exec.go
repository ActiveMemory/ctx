//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package bridge

import (
	"bytes"
	"context"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	"github.com/ActiveMemory/ctx/internal/cli/gate"
	embedCmd "github.com/ActiveMemory/ctx/internal/config/embed/cmd"
	embedFlag "github.com/ActiveMemory/ctx/internal/config/embed/flag"
	cFlag "github.com/ActiveMemory/ctx/internal/config/flag"
	errMcp "github.com/ActiveMemory/ctx/internal/err/mcp"
)

// Exec runs a ctx CLI command in-process and returns what it
// printed.
//
// The command is attached to a root built for this one call. That
// root carries the persistent --tool flag and the pre-run gate of
// the real root ([gate.Check]), sends stdout and stderr to one
// buffer, and has an empty stdin, so a command that prompts reads
// EOF instead of the MCP transport. Nothing is written to the
// process's own stdout, which carries the JSON-RPC stream.
//
// The server is long-lived and single-threaded, so one command
// must not take it down or hold it forever: a panic in the
// command comes back as an error, and a positive timeout cancels
// the command's context when it expires. The timeout bounds only
// commands that honor their context, which the network commands
// do.
//
// Parameters:
//   - c: a freshly built command; it must not have a parent
//   - argv: its arguments, as built by [Argv]
//   - timeout: bound on the run; zero or negative means none
//
// Returns:
//   - string: everything the command printed
//   - error: the command's error, a flag or argument error, a
//     timeout, or a recovered panic
func Exec(
	c *cobra.Command, argv []string, timeout time.Duration,
) (output string, runErr error) {
	root := &cobra.Command{
		Use:           embedCmd.DescKeyCtx,
		SilenceErrors: true,
		SilenceUsage:  true,
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			return gate.Check(cmd)
		},
	}
	root.PersistentFlags().String(
		cFlag.Tool, "", desc.Flag(embedFlag.DescKeyTool),
	)
	root.AddCommand(c)

	var buf bytes.Buffer
	root.SetOut(&buf)
	root.SetErr(&buf)
	root.SetIn(strings.NewReader(""))
	root.SetArgs(append([]string{c.Name()}, argv...))

	ctx := context.Background()
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}

	defer func() {
		if recovered := recover(); recovered != nil {
			output = buf.String()
			runErr = errMcp.CommandPanic(c.Name(), recovered)
		}
	}()

	runErr = root.ExecuteContext(ctx)
	return buf.String(), runErr
}
