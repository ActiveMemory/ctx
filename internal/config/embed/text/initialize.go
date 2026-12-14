//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package text

// DescKeys for init setup and abort messages.
const (
	// DescKeyWriteInitAborted is the text key for write init aborted messages.
	DescKeyWriteInitAborted = "write.init-aborted"
	// DescKeyWriteInitBackup is the text key for write init backup messages.
	DescKeyWriteInitBackup = "write.init-backup"
	// DescKeyWriteInitCreatedDir is the text key for write init created dir
	// messages.
	DescKeyWriteInitCreatedDir = "write.init-created-dir"
	// DescKeyWriteInitCreatingRootFiles is the text key for write init creating
	// root files messages.
	DescKeyWriteInitCreatingRootFiles = "write.init-creating-root-files"
	// DescKeyWriteInitCtxContentExists is the text key for write init ctx content
	// exists messages.
	DescKeyWriteInitCtxContentExists = "write.init-ctx-content-exists"
	// DescKeyWriteInitCtxContentOutdated is the text key for the notice
	// that a file's ctx block is out of date and was left alone.
	DescKeyWriteInitCtxContentOutdated = "write.init-ctx-content-outdated"
	// DescKeyWriteInitCtxContentMissing is the text key for the notice
	// that a file without ctx content was left alone, unasked.
	DescKeyWriteInitCtxContentMissing = "write.init-ctx-content-missing"
	// DescKeyWriteInitBridgeSkipped is the text key for the notice that
	// CLAUDE.md was left alone because AGENTS.md has no current ctx
	// block.
	DescKeyWriteInitBridgeSkipped = "write.init-bridge-skipped"
	// DescKeyWriteInitBridgeSkippedUnmanaged is the text key for the
	// notice that CLAUDE.md was left alone because AGENTS.md was
	// refused, could not be read, or could not be written under
	// --merge.
	DescKeyWriteInitBridgeSkippedUnmanaged = "write.init-bridge-skipped-unmanaged"
	// DescKeyWriteInitAlreadyImports is the text key for the notice that
	// CLAUDE.md already imports AGENTS.md and was left alone.
	DescKeyWriteInitAlreadyImports = "write.init-already-imports"
	// DescKeyWriteInitExistsSkipped is the text key for write init exists skipped
	// messages.
	DescKeyWriteInitExistsSkipped = "write.init-exists-skipped"
)

// DescKeys for init file creation output.
const (
	// DescKeyWriteInitFileCreated is the text key for write init file created
	// messages.
	DescKeyWriteInitFileCreated = "write.init-file-created"
	// DescKeyWriteInitFileExistsNoCtx is the text key for write init file exists
	// no ctx messages.
	DescKeyWriteInitFileExistsNoCtx = "write.init-file-exists-no-ctx"
	// DescKeyWriteInitStatuslineDeployed is the text key for write init
	// statusline deployed messages.
	DescKeyWriteInitStatuslineDeployed = "write.init-statusline-deployed"
	// DescKeyWriteInitStatuslineBackedUp is the text key for write init
	// statusline backed up messages.
	DescKeyWriteInitStatuslineBackedUp = "write.init-statusline-backed-up"
	// DescKeyWriteInitStatuslineRestored is the text key for write init
	// statusline restored messages.
	DescKeyWriteInitStatuslineRestored = "write.init-statusline-restored"
	// DescKeyWriteInitStatuslineRemoved is the text key for write init
	// statusline removed messages.
	DescKeyWriteInitStatuslineRemoved = "write.init-statusline-removed"
)

// DescKeys for init gitignore output.
const (
	// DescKeyWriteInitGitignoreReview is the text key for write init gitignore
	// review messages.
	DescKeyWriteInitGitignoreReview = "write.init-gitignore-review"
	// DescKeyWriteInitGitignoreUpdated is the text key for write init gitignore
	// updated messages.
	DescKeyWriteInitGitignoreUpdated = "write.init-gitignore-updated"
)

// DescKeys for init Makefile output.
const (
	// DescKeyWriteInitMakefileAppended is the text key for write init makefile
	// appended messages.
	DescKeyWriteInitMakefileAppended = "write.init-makefile-appended"
	// DescKeyWriteInitMakefileCreated is the text key for write init makefile
	// created messages.
	DescKeyWriteInitMakefileCreated = "write.init-makefile-created"
	// DescKeyWriteInitMakefileIncludes is the text key for write init makefile
	// includes messages.
	DescKeyWriteInitMakefileIncludes = "write.init-makefile-includes"
)

// DescKeys for init merge and prompt output.
const (
	// DescKeyWriteInitMerged is the text key for write init merged messages.
	DescKeyWriteInitMerged = "write.init-merged"
	// DescKeyWriteInitNextStepsBlock is the text key for write init next steps
	// block messages.
	DescKeyWriteInitNextStepsBlock = "write.init-next-steps-block"
	// DescKeyWriteInitWorkflowTips is the text key for write init workflow tips
	// messages.
	DescKeyWriteInitWorkflowTips = "write.init-workflow-tips"
	// DescKeyWriteInitAnatomyPreamble is the text key for the
	// "what is .context/" primer prepended to GETTING_STARTED.md
	// at the project root. Names the project-root contract,
	// the basename guard, and the one-.context-per-project rule.
	// No format arguments.
	DescKeyWriteInitAnatomyPreamble = "write.init-anatomy-preamble"
	// DescKeyWriteInitNoChanges is the text key for write init no changes
	// messages.
	DescKeyWriteInitNoChanges = "write.init-no-changes"
	// DescKeyWriteInitResetPromptHeader is the text key for the
	// header line of the ctx init --reset confirmation prompt;
	// formats the populated essential file list that follows.
	// No format arguments.
	DescKeyWriteInitResetPromptHeader = "write.init-reset-prompt-header"
	// DescKeyWriteInitResetPromptDir is the text key for the
	// "directory: <path>" line in the reset prompt. Template
	// expects a single %s for the absolute .context/ path.
	DescKeyWriteInitResetPromptDir = "write.init-reset-prompt-dir"
	// DescKeyWriteInitResetPromptFile is the text key for one
	// populated-file bullet under the reset prompt header.
	// Template expects a single %s for the file basename.
	DescKeyWriteInitResetPromptFile = "write.init-reset-prompt-file"
	// DescKeyWriteInitResetPromptFooter is the text key for the
	// trailer text after the file list (backup notice and the
	// y/N prompt). No format arguments.
	DescKeyWriteInitResetPromptFooter = "write.init-reset-prompt-footer"
	// DescKeyWriteInitBackupWritten is the text key for the
	// post-backup confirmation line printed by ctx init --reset.
	// Template expects a single %s for the absolute backup
	// directory path.
	DescKeyWriteInitBackupWritten = "write.init-backup-written"
)

// DescKeys for ctx init refusal and reset error messages.
const (
	// DescKeyErrInitContextPopulated is the text key for the
	// human-readable wrapper around ErrContextPopulated. Template
	// expects four %s arguments: directory, populated file list,
	// recovery flag name (--reset), and backup path placeholder.
	DescKeyErrInitContextPopulated = "err.init-context-populated"
	// DescKeyErrInitResetRequiresInteractive is the text key for
	// the human-readable wrapper around ErrResetRequiresInteractive.
	// No format arguments.
	DescKeyErrInitResetRequiresInteractive = "err.init-reset-requires-interactive"
	// DescKeyErrInitBackupMkdir is the text key for backup-dir
	// creation failures. Template expects a %s path and a %w cause.
	DescKeyErrInitBackupMkdir = "err.init-backup-mkdir"
	// DescKeyErrInitBackupRead is the text key for source-read
	// failures during backup. Template expects a %s path and a %w cause.
	DescKeyErrInitBackupRead = "err.init-backup-read"
	// DescKeyErrInitBackupWrite is the text key for backup-target
	// write failures. Template expects a %s path and a %w cause.
	DescKeyErrInitBackupWrite = "err.init-backup-write"
	// DescKeyErrInitContextPopulatedMsg is the text key for the
	// context-populated sentinel's own `.Error()` string (the
	// prefix interpolated via `%w` by DescKeyErrInitContextPopulated).
	DescKeyErrInitContextPopulatedMsg = "err.init.context-populated-msg"
	// DescKeyErrInitResetRequiresInteractiveMsg is the text key for
	// the reset-requires-interactive sentinel's own `.Error()`
	// string (the prefix interpolated via `%w` by
	// DescKeyErrInitResetRequiresInteractive).
	DescKeyErrInitResetRequiresInteractiveMsg = "err.init.reset-requires-interactive-msg"
)

// DescKeys for init permission setup output.
const (
	// DescKeyWriteInitPermsAllow is the text key for write init perms allow
	// messages.
	DescKeyWriteInitPermsAllow = "write.init-perms-allow"
	// DescKeyWriteInitPermsAllowDeny is the text key for write init perms allow
	// deny messages.
	DescKeyWriteInitPermsAllowDeny = "write.init-perms-allow-deny"
	// DescKeyWriteInitPermsDeduped is the text key for write init perms deduped
	// messages.
	DescKeyWriteInitPermsDeduped = "write.init-perms-deduped"
	// DescKeyWriteInitPermsDeny is the text key for write init perms deny
	// messages.
	DescKeyWriteInitPermsDeny = "write.init-perms-deny"
	// DescKeyWriteInitPermsMergedDeduped is the text key for write init perms
	// merged deduped messages.
	DescKeyWriteInitPermsMergedDeduped = "write.init-perms-merged-deduped"
)

// DescKeys for init plugin enablement output.
const (
	// DescKeyWriteInitPluginAlreadyEnabled is the text key for write init plugin
	// already enabled messages.
	DescKeyWriteInitPluginAlreadyEnabled = "write.init-plugin-already-enabled"
	// DescKeyWriteInitPluginEnabled is the text key for write init plugin enabled
	// messages.
	DescKeyWriteInitPluginEnabled = "write.init-plugin-enabled"
	// DescKeyWriteInitPluginSkipped is the text key for write init plugin skipped
	// messages.
	DescKeyWriteInitPluginSkipped = "write.init-plugin-skipped"
	// DescKeyWriteInitPluginLocalAlreadyEnabled is the text key for write init
	// plugin already enabled locally messages.
	DescKeyWriteInitPluginLocalAlreadyEnabled = "write.init-plugin-local-already-enabled"
	// DescKeyWriteInitPluginLocalEnabled is the text key for write init plugin
	// enabled locally messages.
	DescKeyWriteInitPluginLocalEnabled = "write.init-plugin-local-enabled"
)

// DescKeys for Claude Code setup-state guidance blocks.
// These are stage-aware hints printed by `ctx init` (as a
// post-script) and `ctx setup claude-code` (as the primary
// output) depending on whether the claude binary is on PATH
// and whether the ctx plugin is installed/enabled.
const (
	// DescKeyWriteInitClaudeAbsent is shown when the claude
	// binary is not on PATH. Walks the user through installing
	// Claude Code first, then the ctx plugin.
	DescKeyWriteInitClaudeAbsent = "write.init-claude-absent"
	// DescKeyWriteInitClaudePluginMissing is shown when claude
	// is present but the ctx plugin is not installed. Walks
	// through the dev-symlink install flow with user-scope
	// guidance to avoid the local-install enablement gotcha.
	DescKeyWriteInitClaudePluginMissing = "write.init-claude-plugin-missing"
	// DescKeyWriteInitAgyHint is the one-line post-init hint shown
	// when the agy binary is on PATH but neither the project-local
	// hooks manifest nor the ctx Antigravity plugin is present.
	DescKeyWriteInitAgyHint = "write.init-agy-hint"
	// DescKeyWriteInitCodexHint is the one-line post-init hint shown
	// when the codex binary is on PATH but neither the project-local
	// hooks manifest nor the ctx Codex plugin is present.
	DescKeyWriteInitCodexHint = "write.init-codex-hint"
	// DescKeyWriteInitClaudeReady is shown when claude is
	// present and the plugin is installed and enabled: a
	// multi-line confirmation with plugin details (scope,
	// version, source, clone path, enablement).
	DescKeyWriteInitClaudeReady = "write.init-claude-ready"
	// DescKeyWriteInitClaudeReadyMinimal is the fallback
	// one-line confirmation used when plugin metadata can't
	// be parsed.
	DescKeyWriteInitClaudeReadyMinimal = "write.init-claude-ready-minimal"
	// DescKeyWriteSetupClaudeReady is the setup-command
	// success message with the same plugin details block.
	DescKeyWriteSetupClaudeReady = "write.setup-claude-ready"
	// DescKeyWriteSetupClaudeReadyMinimal is the fallback
	// setup-command message used when plugin metadata
	// can't be parsed.
	DescKeyWriteSetupClaudeReadyMinimal = "write.setup-claude-ready-minimal"
)

// DescKeys for init scratchpad setup output.
const (
	// DescKeyWriteInitScratchpadKeyCreated is the text key for write init
	// scratchpad key created messages.
	DescKeyWriteInitScratchpadKeyCreated = "write.init-scratchpad-key-created"
	// DescKeyWriteInitScratchpadNoKey is the text key for write init scratchpad
	// no key messages.
	DescKeyWriteInitScratchpadNoKey = "write.init-scratchpad-no-key"
	// DescKeyWriteInitScratchpadPlaintext is the text key for write init
	// scratchpad plaintext messages.
	DescKeyWriteInitScratchpadPlaintext = "write.init-scratchpad-plaintext"
)

// DescKeys for init skip and directory output.
const (
	// DescKeyWriteInitSkippedDir is the text key for write init skipped dir
	// messages.
	DescKeyWriteInitSkippedDir = "write.init-skipped-dir"
	// DescKeyWriteInitSkippedPlain is the text key for write init skipped plain
	// messages.
	DescKeyWriteInitSkippedPlain = "write.init-skipped-plain"
)

// DescKeys for init section update output.
const (
	// DescKeyWriteInitUpdatedCtxSection is the text key for write init updated
	// ctx section messages.
	DescKeyWriteInitUpdatedCtxSection = "write.init-updated-ctx-section"
)

// DescKeys for init completion output.
const (
	// DescKeyWriteInitGettingStartedSaved is the text key for write init getting
	// started saved messages.
	DescKeyWriteInitGettingStartedSaved = "write.init-getting-started-saved"
	// DescKeyWriteInitSettingUpPermissions is the text key for write init setting
	// up permissions messages.
	DescKeyWriteInitSettingUpPermissions = "write.init-setting-up-permissions"
	// DescKeyWriteInitWarnNonFatal is the text key for write init warn non fatal
	// messages.
	DescKeyWriteInitWarnNonFatal = "write.init-warn-non-fatal"
	// DescKeyWriteInitialized is the text key for write initialized messages.
	DescKeyWriteInitialized = "write.initialized"
)

// Init component labels for InfoWarnNonFatal diagnostic output.
const (
	// DescKeyInitLabelEntryTemplates is the text key for init label entry
	// templates messages.
	DescKeyInitLabelEntryTemplates = "init.label-entry-templates"
	// DescKeyInitLabelScratchpad is the text key for init label scratchpad
	// messages.
	DescKeyInitLabelScratchpad = "init.label-scratchpad"
	// DescKeyInitLabelProjectDirs is the text key for init label project dirs
	// messages.
	DescKeyInitLabelProjectDirs = "init.label-project-dirs"
	// DescKeyInitLabelPermissions is the text key for init label permissions
	// messages.
	DescKeyInitLabelPermissions = "init.label-permissions"
	// DescKeyInitLabelStatusline is the text key for init label statusline
	// messages.
	DescKeyInitLabelStatusline = "init.label-statusline"
	// DescKeyInitLabelPluginEnable is the text key for init label plugin enable
	// messages.
	DescKeyInitLabelPluginEnable = "init.label-plugin-enable"
	// DescKeyInitLabelSteering is the text key for init label steering
	// (foundation files scaffold) messages.
	DescKeyInitLabelSteering = "init.label-steering"
	// DescKeyInitLabelKB is the text key for init label kb editorial
	// pipeline scaffold messages.
	DescKeyInitLabelKB = "init.label-kb"
)

// Init confirmation prompts and mode labels.
const (
	// DescKeyInitConfirmAgents is the text key for the prompt before
	// init inserts the ctx block into an existing AGENTS.md.
	DescKeyInitConfirmAgents = "init.confirm-agents"
	// DescKeyInitConfirmClaude is the text key for the prompt before
	// init inserts the @AGENTS.md bridge into an existing CLAUDE.md.
	DescKeyInitConfirmClaude = "init.confirm-claude"
)
