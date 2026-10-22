//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package claude

// Claude Code integration file names.
const (
	// Binary is the Claude Code CLI binary name, resolved
	// via exec.LookPath to detect whether Claude Code is
	// installed on the user's machine.
	Binary = "claude"

	// Md is the Claude Code configuration file in the project root.
	Md = "CLAUDE.md"
	// ImportPrefix starts a word in CLAUDE.md that imports another
	// file, as in "@AGENTS.md".
	ImportPrefix = "@"

	// Settings is the Claude Code local settings file.
	Settings = ".claude/settings.local.json"
	// SettingsGolden is the golden image of the Claude Code settings.
	SettingsGolden = ".claude/settings.golden.json"

	// FieldPermissions is the settings.local.json key for permissions.
	FieldPermissions = "permissions"
	// FieldStatusLine is the settings.local.json key for the status line.
	FieldStatusLine = "statusLine"

	// StatusLineType is the statusLine entry type for executable commands.
	StatusLineType = "command"
	// StatusLineCommand is the command ctx deploys as the status line.
	StatusLineCommand = "ctx system statusline"
	// PreviousStatusLine is the backup file (under .context/state/) holding
	// a pre-existing statusLine entry displaced by ctx init.
	PreviousStatusLine = "previous-statusline.json"

	// GlobalSettings is the Claude Code global settings file.
	// Located at ~/.claude/settings.json (not the project-local one).
	GlobalSettings = "settings.json"
	// InstalledPlugins is the Claude Code installed plugins registry.
	// Located at ~/.claude/plugins/installed_plugins.json.
	InstalledPlugins = "plugins/installed_plugins.json"
	// KnownMarketplaces is the Claude Code marketplaces registry.
	// Located at ~/.claude/plugins/known_marketplaces.json.
	// Used to resolve a plugin's source clone path when it was
	// installed from a `directory`-sourced marketplace (dev flow).
	KnownMarketplaces = "plugins/known_marketplaces.json"

	// PluginMarketplaceID is the marketplace identifier for the
	// ctx plugin (right-hand side of the @ in [PluginID]).
	PluginMarketplaceID = "activememory-ctx"
	// PluginSourceDirectory is the source type recorded in
	// known_marketplaces.json for filesystem-sourced
	// installs, the dev-loop install path.
	PluginSourceDirectory = "directory"
	// PluginSourceGitHub is the source type recorded for
	// marketplace installs from the Anthropic-hosted
	// GitHub repo.
	PluginSourceGitHub = "github"

	// PluginID is the ctx plugin identifier in Claude Code.
	PluginID = "ctx@activememory-ctx"

	// KeyEnabledPlugins is the JSON key for enabled plugins
	// in Claude Code settings.
	KeyEnabledPlugins = "enabledPlugins"

	// PluginScope is the permission scope prefix for plugin-scoped skills.
	PluginScope = "ctx:"
	// PluginScopeWildcard is the wildcard suffix for plugin-scoped permissions.
	PluginScopeWildcard = ":*"

	// PermSkillPrefix is the opening token of a Claude Code skill permission.
	PermSkillPrefix = "Skill("
	// PermSkillSuffix is the closing token of a Claude Code skill permission.
	PermSkillSuffix = ")"
)
