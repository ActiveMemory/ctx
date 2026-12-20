//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

// Package bridge runs ctx CLI commands on behalf of MCP tools,
// so an MCP tool behaves exactly like the command it stands
// for.
//
// The CLI's logic prints through a *cobra.Command and reads
// its options from flags. Re-implementing each command as an
// MCP handler would duplicate that rendering and drift on the
// next CLI change. The bridge instead declares a tool as a
// mapping onto a command and executes the real command
// in-process, returning what it printed.
//
// # Declaring a Tool
//
// A [Tool] names the MCP tool, the constructor of the cobra
// command it runs, and its [Param] list. Each Param maps one
// MCP argument to a flag or a positional argument and carries
// its JSON type and length cap. The declarations themselves
// live in the catalog subpackage, the only package that
// imports the CLI command packages.
//
// A declaration also states what the command itself cannot
// enforce for a client on the other end of a protocol: that a
// path argument stays inside the project (InProject), that
// free text is escaped before it reaches a context file
// (Content), that a value is one of a set (Enum), that one
// of several alternative arguments is given (OneOf,
// Conflicts), and that a call to the network is bounded
// (Timeout).
//
// # Running a Tool
//
//   - [Def] generates the tools/list definition, JSON Schema
//     included, from the declaration.
//   - [Argv] validates the MCP arguments and builds the
//     argument vector. Flags are written as "--name=value"
//     and positionals follow "--", so no client-supplied
//     value can be read as a flag.
//   - [Exec] attaches a freshly built command to a root that
//     has the persistent --tool flag and the CLI's pre-run
//     gate, captures stdout and stderr, feeds it an empty
//     stdin, and executes it. A panic in the command comes
//     back as an error, and a timeout cancels its context.
//   - [Call] ties these together and, for a tool marked
//     Detached, starts the command as a separate ctx process
//     instead, for work that outlives a tool call.
//
// # Why In-Process
//
// Parity holds by construction: flag defaults, argument
// validation, .ctxrc handling, and output are the CLI's own.
// A fresh command per call means no flag state survives
// between calls, and nothing the command prints reaches the
// process's stdout, which carries the JSON-RPC stream.
//
// See specs/mcp-cli-parity.md.
package bridge
