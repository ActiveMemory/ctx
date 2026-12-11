//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package agy

// Antigravity CLI binary, directories, and plugin keys.
const (
	// Binary is the Antigravity CLI binary name.
	Binary = "agy"
	// DirConfig is the config directory name under Home (~/.gemini/config).
	DirConfig = "config"
	// DirPlugins is the plugins directory name under DirConfig.
	DirPlugins = "plugins"
	// PluginName is the ctx plugin name in the Antigravity manifest.
	PluginName = "ctx"
	// KeyCtx is the top-level hook group key in hooks.json.
	KeyCtx = "ctx"
	// KeyDisabled is the disabled flag key in plugin.json.
	KeyDisabled = "disabled"
	// FileConfigJSON is the Antigravity global config filename under DirConfig.
	FileConfigJSON = "config.json"
	// KeyPlugins is the plugins map key in config.json.
	KeyPlugins = "plugins"
	// KeyEnabled is the enabled flag key in config.json plugin entries.
	KeyEnabled = "enabled"
)

// Antigravity model families and their context windows.
const (
	// ModelGemini identifies Gemini models in Antigravity model IDs and
	// display names; it is matched case-folded anywhere in the name.
	ModelGemini = "gemini"
	// ContextWindowGemini is the input token limit of the Gemini models
	// Antigravity runs (Gemini 2.5 and 3.x).
	ContextWindowGemini = 1_048_576
)

// Antigravity tool names reported in hook payloads.
const (
	// ToolRunCommand is the Antigravity tool name for shell commands.
	ToolRunCommand = "run_command"
	// ToolEditFile is the Antigravity tool name for editing files.
	ToolEditFile = "edit_file"
	// ToolWriteFile is the Antigravity tool name for writing files.
	ToolWriteFile = "write_file"
	// ToolReadFile is the Antigravity tool name for reading files.
	ToolReadFile = "read_file"
	// ToolEnterPlanMode is Antigravity's plan-mode tool (the
	// analogue of Claude Code's EnterPlanMode and Codex's
	// update_plan).
	ToolEnterPlanMode = "enter_plan_mode"
)

// Environment variable names for Antigravity integration.
const (
	// EnvHome is the environment variable that tells ctx where the
	// Antigravity home directory is (default ~/.gemini). Only ctx
	// reads it; it does not move Antigravity's own files.
	EnvHome = "AGY_HOME"
	// EnvConfigDir is the environment variable that tells ctx where
	// the Antigravity config directory is (default
	// $AGY_HOME/config). Only ctx reads it.
	EnvConfigDir = "AGY_CONFIG_DIR"
	// EnvConversationID is the variable Antigravity exports to the
	// commands its agent runs, naming the calling conversation (the
	// conversationId its hook envelopes carry).
	EnvConversationID = "ANTIGRAVITY_CONVERSATION_ID"
	// EnvPluginRoot is the environment variable Antigravity (agy CLI
	// 1.5.3 and later) sets on hook commands that come from a plugin.
	// It points to the folder of the installed plugin copy whose hook
	// is running.
	EnvPluginRoot = "PLUGIN_ROOT"
)

// Antigravity hook decision values. ctx only denies: `allow` would
// auto-approve the call, so PreToolUse hooks print nothing when they
// do not block.
const (
	// DecisionDeny blocks the tool execution with a reason.
	DecisionDeny = "deny"
)

// Antigravity lifecycle hook event names.
const (
	// EventSessionStart fires once, when a conversation starts.
	EventSessionStart = "SessionStart"
	// EventPreInvocation fires before each model call (every
	// agent-loop iteration, so several times per turn).
	EventPreInvocation = "PreInvocation"
	// EventPreToolUse fires before tool execution.
	EventPreToolUse = "PreToolUse"
	// EventPostToolUse fires after tool execution.
	EventPostToolUse = "PostToolUse"
	// EventPostInvocation fires after each iteration's tool calls
	// finish.
	EventPostInvocation = "PostInvocation"
	// EventStop fires when the execution loop ends (once per turn).
	// Antigravity has no session-end event.
	EventStop = "Stop"
)

// InjectEvents lists the events whose hook response may carry
// injectSteps. On any other event a hook's steps wait in the pending
// queue for the next of these.
var InjectEvents = map[string]bool{
	EventSessionStart:   true,
	EventPreInvocation:  true,
	EventPostInvocation: true,
}

// Antigravity pending queue and file tokens.
const (
	// PrefixPendingQueue is the file prefix for pending nudges
	// queued during PreToolUse/PostToolUse.
	PrefixPendingQueue = "agy-pending-"
	// PrefixTurnMarker is the file prefix for the per-check last-seen
	// invocationNum that runs per-prompt hooks once per turn.
	PrefixTurnMarker = "agy-turn-"
	// DirGemini is the Gemini home directory name under $HOME.
	DirGemini = ".gemini"
	// DirAntigravityCLI is the Antigravity CLI directory under
	// [DirGemini].
	DirAntigravityCLI = "antigravity-cli"
	// DirBrain is the brain directory under [DirAntigravityCLI].
	DirBrain = "brain"
	// DirSystemGenerated is the system-generated directory under
	// a brain session.
	DirSystemGenerated = ".system_generated"
	// DirLogs is the logs directory under [DirSystemGenerated].
	DirLogs = "logs"
	// DirSubagents is the directory under [DirSystemGenerated] where
	// a conversation records each subagent conversation it starts, as
	// <conversation-id>.json.
	DirSubagents = "subagents"
	// FileTranscriptJSONL is the session transcript filename.
	FileTranscriptJSONL = "transcript.jsonl"
	// EmptyJSON is the empty JSON object representation.
	EmptyJSON = "{}"
	// PendingDelimiter is the separator between queued pending
	// messages in the state file.
	PendingDelimiter = "\n---\n"
)

// Antigravity session transcript files, step types, sources, and tags.
const (
	// FileTranscriptFullJSONL is the full session transcript filename.
	FileTranscriptFullJSONL = "transcript_full.jsonl"
	// FileHistoryJSONL is the workspace history filename.
	FileHistoryJSONL = "history.jsonl"
	// StepTypeUserInput identifies user input steps in transcripts.
	StepTypeUserInput = "USER_INPUT"
	// StepTypePlannerResponse identifies assistant planner response steps.
	StepTypePlannerResponse = "PLANNER_RESPONSE"
	// StepTypeGeneric identifies generic steps in transcripts.
	StepTypeGeneric = "GENERIC"
	// SourceUserExplicit identifies explicit user-originated steps.
	SourceUserExplicit = "USER_EXPLICIT"
	// SourceModel identifies model-generated steps.
	SourceModel = "MODEL"
	// SourceSystem identifies system-generated steps.
	SourceSystem = "SYSTEM"
	// TagUserRequestOpen is the opening tag for user request blocks.
	TagUserRequestOpen = "<USER_REQUEST>"
	// TagUserRequestClose is the closing tag for user request blocks.
	TagUserRequestClose = "</USER_REQUEST>"
	// TagAdditionalMetadataOpen is the opening tag for additional metadata.
	TagAdditionalMetadataOpen = "<ADDITIONAL_METADATA>"
	// TagAdditionalMetadataClose is the closing tag for additional metadata.
	TagAdditionalMetadataClose = "</ADDITIONAL_METADATA>"
)
