//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

// Package callctx picks the context for the hub calls the
// "ctx connection" commands make.
//
// The connection commands used to call the hub with
// context.Background(), which nothing can cancel. On the
// command line that is harmless: the user presses Ctrl-C. In
// the MCP server it is not: the server handles one request at
// a time, so a hub that accepts the connection and then
// stalls would hold every later request.
//
// [From] returns the command's own context instead. The CLI
// root runs commands with a background context, so behavior
// there is unchanged; the MCP command bridge runs them with a
// deadline, and the hub client's gRPC calls end when it
// passes.
package callctx
