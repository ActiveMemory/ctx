//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

// Package opencode wraps the OpenCode CLI binary.
//
// # Version Probe
//
// Version runs `opencode --version` under a timeout and returns the
// raw output. `ctx setup opencode` uses it to tell OpenCode 1 from
// OpenCode 2, which need different plugins and MCP config shapes.
//
// # Errors
//
// A missing binary returns the exec.LookPath error, so callers can
// treat "not installed" and "did not answer" alike: both fall back
// to an explicit default rather than failing setup.
package opencode
