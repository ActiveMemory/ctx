//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

// Package blocknonpathctx implements the
// **`ctx system block-non-path-ctx`** hidden hook,
// which blocks invocations of ctx that bypass the
// PATH-installed binary.
//
// # What It Does
//
// The hook reads a JSON envelope from stdin and checks
// the command string against patterns that invoke ctx
// through non-standard paths:
//
//   - **./ctx or ../ctx**: relative path invocations
//   - **go run ./cmd/ctx**: source-level execution
//   - **/absolute/path/to/ctx**: absolute path calls
//     (with an exception for test binaries)
//
// When a match is found, a JSON block response is
// emitted to prevent execution, and a relay
// notification is sent explaining why the invocation
// was rejected. The block reason includes a
// constitution-suffix reminder about using the
// PATH-installed binary.
//
// # Input
//
// A JSON hook envelope on stdin with a ToolInput.Command
// field containing the shell command string. A GitHub
// Copilot CLI preToolUse envelope carries the command in
// toolArgs instead; [core/session.ReadInput] reads it
// from there.
//
// # Output
//
// On match: a JSON [entity.BlockResponse] with decision
// "block" and a human-readable reason appended with a
// constitution suffix. For a GitHub Copilot CLI envelope
// (one with toolArgs) the same reason goes out as an
// [entity.PermissionResponse] with permissionDecision
// "deny", the keys Copilot CLI's preToolUse reads; under
// Antigravity the reason becomes the deny the run writes
// at exit. On no
// match: no output.
//
// # Delegation
//
// [Cmd] builds the hidden cobra command. [Run] reads
// stdin via [core/session.ReadInput], tests each regex
// pattern, loads the variant message via
// [core/message.Load], and writes the block through
// [write/setup.Block], or through [write/setup.Deny] for
// a GitHub Copilot CLI envelope.
// Relay notifications go through [core/nudge.Relay].
package blocknonpathctx
