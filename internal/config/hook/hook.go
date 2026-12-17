//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package hook

import "github.com/ActiveMemory/ctx/internal/config/agy"

// Hook name constants: used for Load, NewTemplateRef, notify.Send,
// and log.Append to avoid magic strings.
const (
	// BlockNonPathCtx is the hook name for blocking non-PATH ctx invocations.
	BlockNonPathCtx = "block-non-path-ctx"
	// CheckCeremony is the hook name for ceremony usage checks.
	CheckCeremony = "check-ceremony"
	// CheckContextSize is the hook name for context window size checks.
	CheckContextSize = "check-context-size"
	// CheckFreshness is the hook name for technology constant freshness checks.
	CheckFreshness = "check-freshness"
	// CheckJournal is the hook name for journal health checks.
	CheckJournal = "check-journal"
	// CheckKnowledge is the hook name for knowledge file health checks.
	CheckKnowledge = "check-knowledge"
	// CheckMapStaleness is the hook name for architecture map staleness checks.
	CheckMapStaleness = "check-map-staleness"
	// CheckMemoryDrift is the hook name for memory drift checks.
	CheckMemoryDrift = "check-memory-drift"
	// CheckPersistence is the hook name for context persistence nudges.
	CheckPersistence = "check-persistence"
	// CheckReminder is the hook name for session reminder checks.
	CheckReminder = "check-reminder"
	// CheckResource is the hook name for resource usage checks.
	CheckResource = "check-resource"
	// CheckTaskCompletion is the hook name for task completion nudges.
	CheckTaskCompletion = "check-task-completion"
	// CheckVersion is the hook name for version mismatch checks.
	CheckVersion = "check-version"
	// CheckSkillDiscovery is the hook name for skill discovery nudges.
	CheckSkillDiscovery = "check-skill-discovery"
	// Heartbeat is the hook name for session heartbeat events.
	Heartbeat = "heartbeat"
	// PostCommit is the hook name for post-commit nudges.
	PostCommit = "post-commit"
	// QAReminder is the hook name for QA reminder gates.
	QAReminder = "qa-reminder"
	// SessionEvent is the hook name for session lifecycle events.
	SessionEvent = "session-event"
	// SpecsNudge is the hook name for specs directory nudges.
	SpecsNudge = "specs-nudge"
	// VersionDrift is the hook name for version drift nudges.
	VersionDrift = "version-drift"
	// System is the relay-event hook label for the `ctx system`
	// group itself (used by the unknown-subcommand relay, which is
	// not a check-* hook but still records a relay event).
	System = "system"
	// Hook is the relay-event hook label for the `ctx hook` group
	// itself (used by the unknown-subcommand relay when a `ctx hook`
	// verb drifts out of the binary; records a relay event).
	Hook = "hook"
)

// Supported integration tool names for ctx setup command.
const (
	ToolAgents      = "agents"
	ToolAgy         = "agy"
	ToolAider       = "aider"
	ToolAntigravity = "antigravity"
	ToolBash        = "Bash"
	ToolClaude      = "claude"
	ToolClaudeCode  = "claude-code"
	ToolCopilot     = "copilot"
	ToolCopilotCLI  = "copilot-cli"
	ToolCursor      = "cursor"
	ToolFreeHand    = "freehand"
	ToolKiro        = "kiro"
	ToolCline       = "cline"
	ToolCodex       = "codex"
	ToolOpenCode    = "opencode"
	ToolPi          = "pi"
	ToolWindsurf    = "windsurf"
)

// Copilot integration paths.
const (
	DirGitHub               = ".github"
	DirGitHubAgents         = "agents"
	DirGitHubHooks          = "hooks"
	DirGitHubInstructions   = "instructions"
	DirGitHubSkills         = "skills"
	FileAgentsMd            = "AGENTS.md"
	FileAgentsCtxMd         = "ctx.md"
	FileCopilotInstructions = "copilot-instructions.md"
	FileCopilotCLIHooksJSON = "ctx-hooks.json"
	FileInstructionsCtxMd   = "context.instructions.md"
	FileSKILLMd             = "SKILL.md"
)

// Copilot CLI home directory and MCP config.
const (
	// DirCopilotHome is the default Copilot CLI config directory name.
	DirCopilotHome = ".copilot"
	// EnvCopilotHome is the environment variable to override the config dir.
	EnvCopilotHome = "COPILOT_HOME"
	// FileMCPConfigJSON is the MCP server configuration file name.
	FileMCPConfigJSON = "mcp-config.json"
	// KeyMCPServers is the top-level JSON key in mcp-config.json.
	KeyMCPServers = "mcpServers"
	// MCPServerType is the server type value for local MCP servers.
	MCPServerType = "local"
	// KeyType is the JSON key for MCP server type.
	KeyType = "type"
	// KeyCommand is the JSON key for MCP server command.
	KeyCommand = "command"
	// KeyArgs is the JSON key for MCP server args.
	KeyArgs = "args"
	// KeyEnabled is the JSON key for the MCP server enabled flag
	// (used by OpenCode's McpLocalConfig schema).
	KeyEnabled = "enabled"
	// KeyTools is the JSON key for MCP server tools filter.
	KeyTools = "tools"
	// ToolsWildcard is the wildcard value for MCP tools access.
	ToolsWildcard = "*"
)

// OpenCode integration paths.
const (
	// DirOpenCode is the OpenCode project config directory.
	DirOpenCode = ".opencode"
	// DirOpenCodePlugins is the OpenCode plugins subdirectory.
	DirOpenCodePlugins = "plugins"
	// DirOpenCodeSkills is the OpenCode skills subdirectory.
	DirOpenCodeSkills = "skills"
	// DirXDGConfig is the XDG base config directory name (.config).
	DirXDGConfig = ".config"
	// DirOpenCodeHome is the OpenCode global config directory under $HOME/.config.
	DirOpenCodeHome = "opencode"
	// EnvOpenCodeHome overrides the global config directory path.
	EnvOpenCodeHome = "OPENCODE_HOME"
	// FileOpenCodeJSON is the OpenCode config file name.
	FileOpenCodeJSON = "opencode.json"
	// KeyMCP is the top-level JSON key for MCP in opencode.json.
	KeyMCP = "mcp"
	// FileIndexTs is the embedded-asset filename for the OpenCode
	// plugin source. The setup deploys this content to a flat file
	// under [DirOpenCodePlugins], NOT preserving the index.ts name.
	// OpenCode only auto-loads top-level files in .opencode/plugins/,
	// so subdirectory layouts (.opencode/plugins/<name>/index.ts)
	// are silently ignored.
	FileIndexTs = "index.ts"
	// FileOpenCodePluginDeploy is the deployment filename for the
	// OpenCode plugin under .opencode/plugins/. Must be a flat
	// .ts/.js file directly under the plugins directory; see
	// FileIndexTs for the auto-load discovery rule.
	FileOpenCodePluginDeploy = "ctx.ts"
	// KeyOpenCodeServers is the OpenCode 2 key nesting MCP servers
	// under [KeyMCP] (mcp.servers.<name>). OpenCode 1 keys servers
	// directly under [KeyMCP].
	KeyOpenCodeServers = "servers"
)

// Variables AI tools set in the shell commands they run, naming the
// session that ran them. `ctx hook pause` and `ctx hook resume`, run
// from a skill, get no hook input on stdin and read these instead.
const (
	// EnvClaudeSessionID is set by Claude Code in its Bash and
	// PowerShell tool commands; it matches the session_id of its
	// hook input.
	EnvClaudeSessionID = "CLAUDE_CODE_SESSION_ID"
	// EnvCodexThreadID is set by Codex in its shell commands to the
	// current thread (session) ID.
	EnvCodexThreadID = "CODEX_THREAD_ID"
	// EnvOpenCodeSessionID is the variable OpenCode 2 exports to the
	// shell commands it runs, naming the session that ran them.
	EnvOpenCodeSessionID = "OPENCODE_SESSION_ID"
	// EnvPiSessionID is set by Pi in the commands its bash and
	// powershell tools run.
	EnvPiSessionID = "PI_SESSION_ID"
)

// SessionIDEnvVars lists the session-ID variables in the order
// session.ResolveID reads them; the first one that sanitizes to a
// non-empty ID wins. OpenCode 2 comes first, then Antigravity's
// conversation ID (preserving main's precedence so an Antigravity
// session started from a Claude Code shell pauses itself), then Claude
// Code, Codex, and Pi. GitHub Copilot CLI sets none, so a skill there
// passes --session-id.
var SessionIDEnvVars = []string{
	EnvOpenCodeSessionID, agy.EnvConversationID,
	EnvClaudeSessionID, EnvCodexThreadID, EnvPiSessionID,
}

// OpenCode major-version detection. OpenCode 2 cannot load OpenCode 1
// plugins, so setup probes the installed major version to pick the
// matching embedded plugin.
const (
	// BinOpenCode is the OpenCode CLI binary name probed on PATH.
	BinOpenCode = "opencode"
	// FlagVersion is the CLI flag that prints a binary's version.
	FlagVersion = "--version"
	// EnvOpenCodeMajor overrides version detection with a major
	// version ("1" or "2"); for machines where the OpenCode binary is
	// not on PATH at setup time.
	EnvOpenCodeMajor = "CTX_OPENCODE_MAJOR"
	// OpenCodeV2PluginImport is the import specifier only the
	// OpenCode 2 plugin source carries; the OpenCode 1 plugin imports
	// "@opencode-ai/plugin". Setup reads it to tell which generation
	// an earlier run deployed.
	OpenCodeV2PluginImport = `"@opencode/plugin"`
	// OpenCodeMajorV1 is the OpenCode 1.x major version.
	OpenCodeMajorV1 = 1
	// OpenCodeMajorV2 is the OpenCode 2.x major version.
	OpenCodeMajorV2 = 2
	// OpenCodeVersionProbeTimeout is the version probe's time limit in
	// seconds. The probe is killed at the limit, and setup waits up to
	// the same again for its output to close.
	OpenCodeVersionProbeTimeout = 5
)

// Pi integration paths.
const (
	// DirPi is the Pi project config directory.
	DirPi = ".pi"
	// DirPiExtensions is the Pi extensions subdirectory.
	DirPiExtensions = "extensions"
	// DirPiSkills is the Pi skills subdirectory.
	DirPiSkills = "skills"
	// FilePiExtensionDeploy is the deployment filename for the Pi
	// extension under .pi/extensions/. Pi auto-loads flat top-level
	// files in .pi/extensions/ (subdirectory form
	// .pi/extensions/<name>/index.ts is also supported, but v1 ships
	// a flat file for OpenCode symmetry).
	FilePiExtensionDeploy = "ctx.ts"
)

// Prefixes
const (
	// StdinReadTimeout is the maximum time to wait for hook JSON on stdin
	// before returning a zero-value input.
	StdinReadTimeout = 2

	// PrefixMemoryDriftThrottle is the state file prefix for per-session
	// memory drift nudge tombstones.
	PrefixMemoryDriftThrottle = "memory-drift-nudged-"
	// PrefixSkillDiscoveryGuard is the state file prefix for
	// the one-shot skill discovery nudge guard.
	PrefixSkillDiscoveryGuard = "skill-discovery-"
	// SkillDiscoveryThreshold is the prompt count at which the
	// skill discovery nudge fires.
	SkillDiscoveryThreshold = 25
	// PrefixPauseMarker is the state file prefix for session pause markers.
	PrefixPauseMarker = "ctx-paused-"
	// LabelPaused is the short status label emitted while hooks are paused.
	LabelPaused = "ctx:paused"
)

// Hook event names (Claude Code hook lifecycle stages).
const (
	// EventPreToolUse is the hook event for pre-tool-use hooks.
	EventPreToolUse = "PreToolUse"
	// EventPostToolUse is the hook event for post-tool-use hooks.
	EventPostToolUse = "PostToolUse"
)
