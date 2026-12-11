//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

// Package version compares the binary and plugin
// versions and checks encryption key age for the
// check-version hook. It provides helpers that the hook
// layer calls to build nudge boxes when action is needed.
//
// # Semantic Version Parsing
//
// [ParseMajorMinor] extracts the major and minor version
// numbers from a semver string like "1.2.3". Returns
// ok=false for unparseable versions.
//
// # Version Mismatch Check
//
// [CheckMismatch] compares the binary's major.minor with
// the plugin's: the embedded plugin manifest, or under
// Antigravity the installed plugin copy that fired the
// hook. When they differ it prints a mismatch nudge and
// emits a relay notification. Dev builds and unparsable
// versions are not compared.
//
// # Key Rotation Check
//
// [CheckKeyAge] checks whether the encryption key at
// rc.KeyPath is older than the configured rotation
// threshold (rc.KeyRotationDays). When the key exceeds
// the threshold:
//
//  1. A nudge message is loaded from the hook template
//     system, with the key age in days as a variable
//  2. The message is wrapped in a NudgeBox with a relay
//     prefix for the agent session
//  3. A notification is emitted via the notify package
//     and relayed to the session
//
// Returns an empty string when the key is fresh or does
// not exist.
package version
