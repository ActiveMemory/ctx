//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package asset

import "path"

// Embedded asset directory names.
const (
	DirAgy                        = "agy"
	DirAgyRules                   = "agy/rules"
	DirAgySkills                  = "agy/skills"
	DirClaude                     = "claude"
	DirClaudePlugin               = "claude/.claude-plugin"
	DirClaudeSkills               = "claude/skills"
	DirCodex                      = "codex"
	DirCodexPlugin                = "codex/.codex-plugin"
	DirCodexHooks                 = "codex/hooks"
	DirCodexSkills                = "codex/skills"
	DirCommands                   = "commands"
	DirCommandsText               = "commands/text"
	DirContext                    = "context"
	DirEntryTemplates             = "entry-templates"
	DirIntegrations               = "integrations"
	DirIntegrationsCopilot        = "integrations/copilot"
	DirIntegrationsCopilotCLI     = "integrations/copilot-cli"
	DirIntegrationsCopilotSkill   = "integrations/copilot-cli/skills"
	DirIntegrationsOpenCodePlugin = "integrations/opencode/plugin"
	DirIntegrationsOpenCodeSkill  = "integrations/opencode/skills"
	DirIntegrationsPiExtension    = "integrations/pi/extension"
	DirIntegrationsPiSkill        = "integrations/pi/skills"
	DirHooksMessages              = "hooks/messages"
	DirHooksTrace                 = "hooks/trace"
	DirI18nPlaceholders           = "i18n/placeholders"
	DirJournal                    = "journal"
	DirPermissions                = "permissions"
	DirProject                    = "project"
	DirSchema                     = "schema"
	DirWhy                        = "why"
)

// DirIntegrationsOpenCodePluginV2 holds the OpenCode 2 plugin. OpenCode
// 2 cannot load the OpenCode 1 plugin in DirIntegrationsOpenCodePlugin,
// so setup deploys one or the other by installed major version.
const DirIntegrationsOpenCodePluginV2 = "integrations/opencode/plugin-v2"

// JSON field keys used when parsing embedded asset files.
const (
	JSONKeyVersion = "version"
)

// Naming patterns used to construct embedded asset filenames.
const (
	// SuffixReadme is appended to a directory name to form the README
	// template filename (e.g., "specs" -> "specs-README.md").
	SuffixReadme = "-README.md"
)

// Embedded asset file names (leaf names only).
const (
	FileAGENTSUpperMd         = "AGENTS.md"
	FileAllowTxt              = "allow.txt"
	FileCLAUDEMd              = "CLAUDE.md"
	FileCommandsYAML          = "commands.yaml"
	FileAgentsMd              = "agents.md"
	FileAgentsCtxMd           = "agents-ctx.md"
	FileCopilotCLIHooksJSON   = "ctx-hooks.json"
	FileCopilotInstructionsMd = "copilot-instructions.md"
	FileCtxrcSchemaJSON       = "ctxrc.schema.json"
	FileDenyTxt               = "deny.txt"
	FileDotMCPJSON            = ".mcp.json"
	FileExamplesYAML          = "examples.yaml"
	FileExtraCSS              = "extra.css"
	FileFlagsYAML             = "flags.yaml"
	FileHooksJSON             = "hooks.json"
	FileMakefileCtx           = "Makefile.ctx"
	FileMCPConfigJSON         = "mcp_config.json"
	FilePluginJSON            = "plugin.json"
	FileRegistryYAML          = "registry.yaml"
	FileSKILLMd               = "SKILL.md"
)

// Locale identifiers for the i18n asset tree. Each
// locale's placeholder list lives at
// `<DirI18nPlaceholders>/<locale>.yaml`. Only `en` ships
// in v1; the directory structure is established now so
// `tr.yaml` etc. can land without a refactor.
const (
	LocaleEN = "en"
)

// Subdirectory name within a skill directory.
const (
	DirReferences = "references"
)

// Full embedded paths for files accessed directly.
var (
	PathAgyHooksJSON        = path.Join(DirAgy, FileHooksJSON)
	PathAgyMCPJSON          = path.Join(DirAgy, FileMCPConfigJSON)
	PathAgyPluginJSON       = path.Join(DirAgy, FilePluginJSON)
	PathAgyRulesAgentsMd    = path.Join(DirAgyRules, FileAGENTSUpperMd)
	PathCLAUDEMd            = path.Join(DirClaude, FileCLAUDEMd)
	PathPluginJSON          = path.Join(DirClaudePlugin, FilePluginJSON)
	PathCodexPluginJSON     = path.Join(DirCodexPlugin, FilePluginJSON)
	PathCodexHooksJSON      = path.Join(DirCodexHooks, FileHooksJSON)
	PathCodexMCPJSON        = path.Join(DirCodex, FileDotMCPJSON)
	PathCommandsYAML        = path.Join(DirCommands, FileCommandsYAML)
	PathFlagsYAML           = path.Join(DirCommands, FileFlagsYAML)
	PathExamplesYAML        = path.Join(DirCommands, FileExamplesYAML)
	PathAgentsMd            = path.Join(DirIntegrations, FileAgentsMd)
	PathAgentsCtxMd         = path.Join(DirIntegrationsCopilotCLI, FileAgentsCtxMd)
	PathCopilotCLIHooksJSON = path.Join(
		DirIntegrationsCopilotCLI, FileCopilotCLIHooksJSON)
	PathCopilotInstructions = path.Join(
		DirIntegrationsCopilot, FileCopilotInstructionsMd)
	PathInstructionsCtxMd = path.Join(
		DirIntegrationsCopilotCLI, "instructions-context.md")
	PathMessageRegistry = path.Join(DirHooksMessages, FileRegistryYAML)
	PathExtraCSS        = path.Join(DirJournal, FileExtraCSS)
	PathMakefileCtx     = path.Join(DirProject, FileMakefileCtx)
	PathAllowTxt        = path.Join(DirPermissions, FileAllowTxt)
	PathDenyTxt         = path.Join(DirPermissions, FileDenyTxt)
	PathCtxrcSchema     = path.Join(DirSchema, FileCtxrcSchemaJSON)
)
