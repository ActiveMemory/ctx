//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

// Package gate holds the pre-run check every ctx command
// passes before it runs: an initialized `.context/` in the
// working directory, inside a git working tree.
//
// The check used to be a closure on the root command. It
// lives here so that the two places that execute commands
// call one function: the root command built by
// [internal/bootstrap], and the MCP command bridge in
// [internal/mcp/bridge], which runs commands on a root of
// its own and cannot import bootstrap without an import
// cycle.
//
// # What Is Exempt
//
// [Check] returns nil without looking at the filesystem for
// hidden commands, cobra's shell-completion subcommands,
// commands annotated with [cli.AnnotationSkipInit], and
// grouping commands that have no Run or RunE.
//
// # What Is Required
//
// For every other command [Check] requires, in order: that
// `$PWD/.context/` exists, that it has been initialized,
// and that `$PWD/.git/` exists next to it. Each failure
// returns the actionable error the CLI prints and silences
// cobra's usage dump.
package gate
