//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

// Package daemon starts detached background
// processes: the hub server and the journal imports
// that the Antigravity Stop hook and the FreeHand
// post-turn hook launch.
//
// # Starting a Daemon
//
// Start and [StartInDir] launch a detached background
// process with the given binary path and arguments.
// They return the PID of the started process without
// waiting for it to exit. The child process is fully
// detached from the parent session so it survives when
// the parent exits.
//
//	pid, err := daemon.Start("/usr/bin/ctx", args)
//	pid, err := daemon.StartInDir(repoRoot, "/usr/bin/ctx", args)
//
// # Platform Detachment
//
// The detachAttrs function returns platform-specific
// SysProcAttr values:
//
//   - Unix: sets Setsid to create a new session,
//     making the child a session leader that is
//     independent of the parent terminal.
//   - Windows: sets CREATE_NEW_PROCESS_GROUP to
//     disable CTRL+C propagation and HideWindow
//     to suppress the console window flash.
//
// # Process Isolation
//
// The started process has nil stdin, stdout, and stderr,
// ensuring it does not hold open the parent's file
// descriptors. This prevents the parent from hanging
// on exit or failing handle cleanup while waiting for
// the child to close its stdio streams.
package daemon
