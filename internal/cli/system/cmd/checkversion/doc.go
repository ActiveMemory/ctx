//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

// Package checkversion implements the
// **`ctx system check-version`** hidden hook, which
// warns when the ctx binary and the installed plugin
// are on different versions.
//
// # What It Does
//
// The hook compares the running binary version (from
// cobra's root command) against the embedded plugin
// version (from the Claude Code plugin manifest). If
// the major.minor components differ, it emits a nudge
// warning about the version mismatch and suggesting
// an upgrade.
//
// Under Antigravity the hook instead reads the
// plugin.json of the installed plugin copy that fired
// it, which Antigravity names in PLUGIN_ROOT, and uses
// the agy-mismatch message. Without PLUGIN_ROOT (hooks
// from a project-local .agents/hooks.json) the
// comparison is skipped.
//
// Dev builds (version string "dev") skip the
// comparison. If the embedded plugin version cannot be
// read, an error nudge is emitted instead.
//
// After the comparison, whatever it found, the hook
// checks the encryption key age and emits a rotation
// reminder when the key is older than
// key_rotation_days (default 90).
//
// # Input
//
// A JSON hook envelope on stdin with session metadata.
//
// # Output
//
// On version mismatch: a nudge box showing the binary
// and plugin versions with upgrade instructions.
// On an old key: a key rotation nudge box, after the
// mismatch box when there is one.
// Throttled, or no mismatch and no old key: no output.
//
// # Throttling
//
// The hook is throttled to fire at most once per day
// using a marker file in the state directory. Both
// checks run on every non-throttled day.
//
// # Delegation
//
// [Cmd] builds the hidden cobra command. [Run] reads
// stdin via [core/check.Preamble], compares the
// versions via [core/version.CheckMismatch], then
// checks the key age via [core/version.CheckKeyAge]
// and emits its nudge through [write/setup.Nudge].
package checkversion
