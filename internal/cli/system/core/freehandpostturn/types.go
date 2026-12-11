//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package freehandpostturn

// Payload models the JSON object FreeHand pipes to stdin when
// invoking the post_turn lifecycle hook.
//
// Fields:
//   - Event: lifecycle hook name (e.g. "post_turn")
//   - Session: FreeHand session identifier
//   - CWD: working directory of the active FreeHand session
type Payload struct {
	Event   string `json:"event"`
	Session string `json:"session"`
	CWD     string `json:"cwd"`
}

// sessionMeta models the subset of FreeHand's per-session
// `session.json` metadata needed to map a worktree session back to
// its real repository path.
//
// Fields:
//   - Project: repository path recorded when the session was created
type sessionMeta struct {
	Project string `json:"project"`
}

// Spawner starts a detached background child process in dir using
// binPath and args, returning the child PID. Passing nil to [Run]
// defaults to [daemon.StartInDir].
type Spawner func(dir, binPath string, args []string) (int, error)
