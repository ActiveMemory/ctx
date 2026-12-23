//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

// Package status reports the state of the memory bridge
// for "ctx memory status" and for the MCP server.
//
// # Overview
//
// [Report] prints the dashboard: the source MEMORY.md
// location, the mirror path, the last sync time, line
// counts for source and mirror, the drift line, and the
// archive count. It returns whether the source has drifted
// from the mirror and never ends the process.
//
// # Why It Is Separate From the Command
//
// The CLI command turns drift into exit code 2 so scripts
// can test for it. That exit belongs to the command, not to
// the report: the MCP server calls [Report] through the
// command bridge, and a tool call that exited the process
// would end the server. Keeping the report here lets both
// callers print the same text.
package status
