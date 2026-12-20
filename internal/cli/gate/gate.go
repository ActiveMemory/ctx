//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package gate

import (
	"errors"
	"os"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/config/cli"
	ctxContext "github.com/ActiveMemory/ctx/internal/context/validate"
	errGitmeta "github.com/ActiveMemory/ctx/internal/err/gitmeta"
	errInit "github.com/ActiveMemory/ctx/internal/err/initialize"
	"github.com/ActiveMemory/ctx/internal/gitmeta"
	"github.com/ActiveMemory/ctx/internal/rc"
)

// Check is the pre-run gate every ctx command passes before its
// RunE: the working directory must hold an initialized `.context/`
// inside a git working tree. Administrative commands are exempt.
//
// It is the root command's PersistentPreRunE, and the MCP command
// bridge runs it for the commands it executes, so a command is
// gated the same way on both paths.
//
// Parameters:
//   - cmd: the command about to run
//
// Returns:
//   - error: nil when the command may run; otherwise the actionable
//     error (no context directory, not initialized, no git tree)
func Check(cmd *cobra.Command) error {
	// Skip every downstream check for administrative commands
	// that must run without a declared or initialized context:
	//   - Hidden commands (e.g. ctx system bootstrap; hooks
	//     supply their own guards).
	//   - Cobra's built-in shell-completion subcommands.
	//   - Commands annotated with AnnotationSkipInit (init,
	//     guide, why, doctor, config switch/status, hub *).
	//   - Grouping commands without a Run / RunE of their own
	//     (they just print help for their subtree).
	if cmd.Hidden {
		// Hook output is machine-read: a RunE error must
		// not append the usage text to stdout. Flag-parse
		// and argument errors come before this hook and
		// keep it.
		cmd.SilenceUsage = true
		return nil
	}
	if p := cmd.Parent(); p != nil && p.Name() == cli.CmdCompletion {
		return nil
	}
	if _, ok := cmd.Annotations[cli.AnnotationSkipInit]; ok {
		return nil
	}
	if cmd.RunE == nil && cmd.Run == nil {
		return nil
	}

	// Under the cwd-anchored model
	// (spec: specs/cwd-anchored-context.md), every non-exempt
	// command requires `$PWD/.context/` to exist as a
	// directory. RequireContextDir wraps the single os.Stat
	// and returns errCtx.ErrNoCtxHere when absent. The
	// project root is the cwd itself by contract.
	ctxDir, reqErr := rc.RequireContextDir()
	if reqErr != nil {
		// Actionable error, not a usage problem. Suppress
		// cobra's help dump so the call-to-action stays
		// the only thing on stderr. Genuine cobra errors
		// (unknown subcommand, bad flag) still print usage
		// because they happen before PreRunE runs.
		cmd.SilenceUsage = true
		return reqErr
	}

	// Require initialization: the cwd's .context/ must
	// have been initialized before other commands operate.
	if !ctxContext.Initialized(ctxDir) {
		cmd.SilenceUsage = true
		return errInit.NotInitialized()
	}

	// Phase RG: require git as architectural precondition.
	// `.context/` and `.git/` are siblings by contract, so
	// `$PWD/.git/` must exist alongside the `.context/` we
	// just validated.
	cwd, cwdErr := os.Getwd()
	if cwdErr != nil {
		cmd.SilenceUsage = true
		return cwdErr
	}
	if gitErr := gitmeta.RequireGitTree(); gitErr != nil {
		cmd.SilenceUsage = true
		if errors.Is(gitErr, errGitmeta.ErrMissingGitTree) {
			return errGitmeta.MissingGitTreeForCmd(
				cmd.Name(), cwd,
			)
		}
		return gitErr
	}

	return nil
}
