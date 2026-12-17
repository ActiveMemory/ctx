//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

// Package sessionevent implements the hidden
// "ctx system session-event" cobra subcommand.
//
// Editor integrations call this command to signal
// session lifecycle boundaries (start or end). The
// event is recorded in the event log and broadcast
// as a notification so downstream consumers can
// react to session transitions.
//
// # Usage
//
//	ctx system session-event \
//	    --type <start|end> --caller <editor>
//
// # Flags
//
//	--type     Required. The event type: "start" or
//	           "end". Any other value returns an error.
//	--caller   Required. Identifier for the calling
//	           editor or integration, for example
//	           "vscode" or "cursor".
//
// # Behavior
//
// The command validates the event type, then:
//
//   - Formats a human-readable message containing
//     the event type and caller.
//   - Appends the message to the event log under the
//     "session" category.
//   - Sends a notification on the session channel
//     with a template ref keyed to the event type.
//   - Prints a confirmation line to stdout.
//
// The command is a no-op when the context directory
// is not initialized.
//
// # Detached Journal Import Callers
//
// With --caller agy (Antigravity Stop, once per turn),
// --caller claude, --caller claude-code, or --caller
// codex (SessionEnd), the command records nothing and
// prints nothing:
// "--type end" starts a detached
// "ctx journal import --all --yes" in the workspace
// instead (core/journal.StartImport), and a failed
// start is only a stderr warning. Only --caller agy
// reads stdin to anchor the workspace; claude and
// codex hooks already anchor cwd in their prologue
// and never block on stdin.
//
// # Output
//
// Prints a one-line confirmation of the recorded
// event including the type and caller.
//
// # Delegation
//
// Event logging uses log/event. Notifications use
// the notify package. Output formatting uses
// write/session. The detached import uses
// core/journal.
package sessionevent
