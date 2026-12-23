//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package bridge

import (
	"time"

	"github.com/spf13/cobra"
)

// Param maps one MCP tool argument to one CLI argument.
//
// Fields:
//   - Name: MCP argument name (a [field] constant)
//   - Flag: CLI flag name without dashes; empty for a positional
//     argument. Positionals are passed in declaration order
//   - Type: JSON Schema type ([schema.String], [schema.Integer],
//     or [schema.Boolean]). A boolean is always a flag
//   - DescKey: text key of the argument description
//   - Required: reject the call when the argument is absent or
//     empty
//   - MaxLen: byte cap for a string value; zero means
//     [cfg.MaxOptsFieldLen]
//   - Enum: allowed values, advertised in the schema and enforced
//     before the command runs
//   - Split: split a string on commas into several positionals
//   - InProject: the value is a file path that must stay inside
//     the project root; a path that escapes it is rejected
//   - Content: the value is free text written into context files;
//     Markdown structure in it is escaped like ctx_add content
//   - Stage: turns the value into a file the command reads, for
//     content a client cannot put on disk itself. It returns the
//     file's path, which is passed in place of the value, and a
//     cleanup that removes the file once the command has run.
//     Staging happens only after every argument has passed
//     validation
type Param struct {
	Name      string
	Flag      string
	Type      string
	DescKey   string
	Required  bool
	MaxLen    int
	Enum      []string
	Split     bool
	InProject bool
	Content   bool
	Stage     StageFunc
}

// StageFunc writes an argument's inline content to a file.
//
// Parameters:
//   - value: the validated argument value
//   - args: all MCP arguments of the call
//
// Returns:
//   - string: path of the staged file
//   - func(): removes the staged file
//   - error: the content is unusable or the write failed
type StageFunc func(
	value string, args map[string]interface{},
) (string, func(), error)

// Tool declares an MCP tool that runs one ctx CLI command.
//
// Fields:
//   - Name: MCP tool name (a [tool] constant)
//   - DescKey: text key of the tool description
//   - Cmd: constructor of the cobra command to run; a fresh
//     command is built for every call
//   - Params: the tool's arguments
//   - Fixed: arguments passed on every call, before positionals
//   - OneOf: argument names of which at least one must be given;
//     empty means no such rule
//   - Conflicts: argument names of which at most one may be given
//   - Detached: when set, the command path (e.g. "dream") to run
//     as a detached ctx process instead of in-process, for work
//     that outlives a tool call
//   - Timeout: bound on an in-process run, for commands that talk
//     to the network; zero means no bound
//   - ReadOnly: the tool never writes (MCP readOnlyHint)
//   - Destructive: the tool can delete or overwrite (MCP
//     destructiveHint); stated explicitly for every writing tool,
//     because MCP reads an omitted hint as true
//   - Idempotent: repeating the call changes nothing further
//   - Writes: the tool writes context; governance records a
//     successful call that is not a dry run
//   - Loads: the tool loads context; governance records it
type Tool struct {
	Name        string
	DescKey     string
	Cmd         func() *cobra.Command
	Params      []Param
	Fixed       []string
	OneOf       []string
	Conflicts   []string
	Detached    []string
	Timeout     time.Duration
	ReadOnly    bool
	Destructive bool
	Idempotent  bool
	Writes      bool
	Loads       bool
}
