//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

// Package agy implements project-local and plugin deployment logic
// for the Google Antigravity integration.
//
// Deploys .agents/hooks.json (lifecycle hooks),
// ~/.gemini/config/mcp_config.json (MCP server), AGENTS.md, and
// .agents/skills/ (skills and references). When the ctx Antigravity
// plugin is enabled, hooks, MCP, and skills are skipped to avoid
// running them twice.
//
// Every hook command is written behind the ctx-absent guard
// ([agy.GuardHooks]), so a host without ctx on PATH runs no hook
// instead of failing each one. Windows is the exception: Antigravity
// runs hook commands through `cmd /c` there, which cannot run the
// POSIX guard, so the commands stay bare and setup warns.
//
// DeployPlugin installs the plugin embedded in the binary into
// <ConfigDir>/plugins/ctx/, the directory `agy plugin install`
// copies a checkout into.
package agy
