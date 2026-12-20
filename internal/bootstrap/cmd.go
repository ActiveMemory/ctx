//	/    ctx:                         https://ctx.ist
//
// ,'`./    do you remember?
//
//	`.,'\
//	  \    Copyright 2026-present Context contributors.
//	                SPDX-License-Identifier: Apache-2.0

package bootstrap

import (
	"os"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	"github.com/ActiveMemory/ctx/internal/cli/gate"
	cfgBootstrap "github.com/ActiveMemory/ctx/internal/config/bootstrap"
	"github.com/ActiveMemory/ctx/internal/config/embed/cmd"
	embedFlag "github.com/ActiveMemory/ctx/internal/config/embed/flag"
	"github.com/ActiveMemory/ctx/internal/config/flag"
	writeBootstrap "github.com/ActiveMemory/ctx/internal/write/bootstrap"
)

// version is set at build time via `ldflags`:
//
//	-X github.com/ActiveMemory/ctx/internal/bootstrap.version=$(cat VERSION)
var version = cfgBootstrap.DefaultVersion

// RootCmd creates and returns the root cobra command for the ctx CLI.
//
// The root command provides the entry point for all ctx subcommands and
// displays help information when invoked without arguments.
//
// Returns:
//   - *cobra.Command: The configured root command with usage and version info
func RootCmd() *cobra.Command {
	short, long := desc.Command(cmd.DescKeyCtx)

	c := &cobra.Command{
		Use:     cmd.DescKeyCtx,
		Short:   short,
		Long:    long,
		Example: desc.Example(cmd.DescKeyCtx),
		Version: version,
		// Cobra auto-prints returned errors to standard error by default;
		// main.go also prints them via writeErr.With, producing a
		// double-printed error. Silence cobra's path so writeErr is
		// the sole printer. (SilenceUsage stays per-return so
		// genuine cobra parse errors keep their help dump.)
		SilenceErrors: true,
		// The gate lives in internal/cli/gate so the MCP command
		// bridge applies the same checks to the commands it runs.
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			return gate.Check(cmd)
		},
	}

	// Cobra's c.Print() defaults to stderr (OutOrStderr). Set stdout
	// explicitly so all subcommands inherit the correct output, and shell
	// redirection (>) works as expected.
	c.SetOut(os.Stdout)

	// Append a community footer to the root help output only.
	defaultHelp := c.HelpFunc()
	c.SetHelpFunc(func(helpCmd *cobra.Command, args []string) {
		defaultHelp(helpCmd, args)
		if helpCmd == c {
			writeBootstrap.CommunityFooter(helpCmd)
		}
	})

	c.PersistentFlags().String(
		flag.Tool,
		"",
		desc.Flag(embedFlag.DescKeyTool),
	)

	return c
}
