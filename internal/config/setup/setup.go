//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package setup

// Display names for supported integration tools.
const (
	// DisplayKiro is the display name for Kiro.
	DisplayKiro = "Kiro"
	// DisplayCursor is the display name for Cursor.
	DisplayCursor = "Cursor"
	// DisplayCline is the display name for Cline.
	DisplayCline = "Cline"
)

// Kiro configuration paths.
const (
	// DirKiro is the Kiro editor config directory.
	DirKiro = ".kiro"
	// DirSettings is the Kiro settings subdirectory.
	DirSettings = "settings"
	// FileMCPJSON is the Kiro MCP server config file name.
	FileMCPJSON = "mcp.json"
	// MCPConfigPathKiro is the deployed MCP config path.
	MCPConfigPathKiro = DirKiro + "/settings/mcp.json"
	// SteeringDeployPathKiro is the deployed steering
	// path for Kiro.
	SteeringDeployPathKiro = DirKiro + "/steering/"
)

// Cursor configuration paths.
const (
	// DirCursor is the Cursor editor config directory.
	DirCursor = ".cursor"
	// FileMCPJSONCursor is the Cursor MCP config file.
	FileMCPJSONCursor = "mcp.json"
	// MCPConfigPathCursor is the deployed MCP config path.
	MCPConfigPathCursor = DirCursor + "/mcp.json"
	// SteeringPathCursor is the deployed steering path
	// for Cursor.
	SteeringPathCursor = DirCursor + "/rules/"
)

// OpenCode configuration paths.
const (
	// MCPConfigPathOpenCode is the OpenCode MCP config path used as a
	// fallback in user-facing warnings when globalConfigPath() cannot
	// resolve the actual path (e.g. UserHomeDir failure).
	MCPConfigPathOpenCode = "~/.config/opencode/opencode.json"
)

// Cline configuration paths.
const (
	// MCPConfigPathCline is the deployed MCP config path.
	MCPConfigPathCline = ".vscode/mcp.json"
	// SteeringPathCline is the deployed steering path
	// for Cline.
	SteeringPathCline = ".clinerules/"
)

// Codex configuration paths (project-local route).
const (
	// HooksPathCodex is the deployed hooks manifest path.
	HooksPathCodex = ".codex/hooks.json"
	// MCPConfigPathCodex is the deployed project config path
	// that receives the [mcp_servers.ctx] table.
	MCPConfigPathCodex = ".codex/config.toml"
	// SkillsPathCodex is the deployed skills directory.
	SkillsPathCodex = ".agents/skills/"
)

// Antigravity configuration paths (project-local route).
const (
	// HooksPathAgy is the deployed hooks manifest path.
	HooksPathAgy = ".agents/hooks.json"
	// SkillsPathAgy is the deployed skills directory. It is shared
	// with Codex and other Agent Skills readers, so every writer
	// deploys the same embedded tree (the Codex skills).
	SkillsPathAgy = SkillsPathCodex
)

// FreeHand configuration paths.
const (
	// SkillsPathFreeHand is the project skills directory FreeHand
	// reads in trusted repositories. FreeHand-specific: the
	// .agents/skills/ tree belongs to the Codex setup.
	SkillsPathFreeHand = ".freehand/skills/"
)
