//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

// Package copilotcli deploys the **GitHub Copilot CLI
// integration**: hook scripts, agent definitions, skills,
// instructions, and MCP configuration that give the Copilot
// CLI feature parity with the Claude Code integration ctx
// ships natively.
//
// Copilot CLI is a different beast from Copilot Chat: it
// runs in the terminal, dispatches via shell scripts under
// `.github/hooks/`, and consumes a different config file
// format. This package handles all of that.
//
// # Public Surface
//
//   - **[Deploy]**: the single public entry point
//     called from the setup command. Orchestrates
//     every artifact below.
//
// # What Gets Deployed
//
//   - **`.github/hooks/ctx-hooks.json`**: the hook
//     manifest declaring which `ctx system` command
//     fires on each lifecycle event (sessionStart,
//     preToolUse, postToolUse, sessionEnd). Commands
//     run with a repo-root cwd; no wrapper scripts
//     are shipped.
//   - **`.github/skills/`**: the same skills
//     ctx ships under
//     `internal/assets/integrations/copilot-cli/skills/`.
//   - **`.github/agents/ctx.md`**: the agent definition.
//   - **`.github/instructions/context.instructions.md`**:
//     the persistent rules Copilot CLI loads on every
//     prompt.
//   - **MCP config**: for Copilot CLI's MCP client so
//     `ctx mcp` is available.
//
// # Idempotency
//
// Each deployment helper checks for an existing
// destination before writing; a present file is left
// alone (preserving user edits). Skills are the
// exception: a SKILL.md that differs from the shipped
// copy is refreshed, local edits included, so
// rerunning setup after an upgrade brings the skills
// up to date. Skills are deployed in sorted name order; a
// SKILL.md that is a symlink or another non-regular file,
// or that cannot be read, stops the deployment at that
// skill with an error (leaving remaining skills untouched
// until fixed and rerun).
//
// # Concurrency
//
// Filesystem-bound and stateless.
package copilotcli
