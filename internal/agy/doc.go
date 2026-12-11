//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

// Package agy provides Google Antigravity detection, home and
// configuration directory resolution, hooks manifest merging, MCP
// server configuration, and the per-invocation hook response state
// (mode flag, recorded steps, deny, event) with its JSON formatters.
//
// Antigravity (agy CLI and IDE) uses native plugins installed under
// ~/.gemini/config/plugins/ or project-local configurations under
// .agents/hooks.json and .agents/skills/. This package provides the
// inspection and merge primitives needed by ctx setup and ctx system.
// [GuardHooks] puts the ctx-absent guard in front of every command of
// a hooks manifest, for the hosts that run hooks through a POSIX
// shell.
//
// Hooks record steps ([AddStep]) or a deny ([Deny]); the hook
// response written at exit is chosen by the payload's event
// ([Event]), so a run prints at most one JSON object.
package agy
