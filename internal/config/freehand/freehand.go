//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package freehand

// FreeHand CLI binary and home directory layout.
const (
	// BinaryName is the FreeHand CLI binary name probed on PATH.
	BinaryName = "freehand"
	// EnvHome is the environment variable that relocates the FreeHand
	// home directory.
	EnvHome = "FREEHAND_HOME"
	// DirHome is the default FreeHand home directory name under $HOME
	// (overridden by [EnvHome]).
	DirHome = ".freehand"
	// FileConfig is the global FreeHand configuration file name
	// (`~/.freehand/config.json`) and per-session config snapshot name.
	FileConfig = "config.json"
	// DirSessions is the sessions directory under the FreeHand home.
	DirSessions = "sessions"
	// DirLog is the per-session log subdirectory holding journal.jsonl
	// and tool outputs.
	DirLog = "log"
	// DirOutputs is the per-session tool output subdirectory under
	// [DirLog].
	DirOutputs = "outputs"
	// DirImages is the per-session images subdirectory skipped during
	// session discovery.
	DirImages = "images"
	// DirState is the per-session runtime state subdirectory holding
	// token accounting metadata.
	DirState = ".state"
	// DirSnapshotsGit is the bare git repository FreeHand stores inside
	// a session for file snapshots; skipped during session discovery.
	DirSnapshotsGit = "snapshots.git"
	// FileSessionJSON is the per-session metadata file name.
	FileSessionJSON = "session.json"
	// FileMetaJSON is the per-session token metadata file name under
	// [DirState].
	FileMetaJSON = "meta.json"
	// FileJournalJSONL is the append-only session transcript file name
	// under [DirLog].
	FileJournalJSONL = "journal.jsonl"
	// FileTaskMd is the task statement file written by headless
	// `freehand -p` sessions at the session root.
	FileTaskMd = "task.md"
	// SingleQuote is the POSIX shell single-quote delimiter used when
	// quoting executable paths.
	SingleQuote = "'"
	// SingleQuoteEscape replaces an embedded single quote inside a
	// POSIX single-quoted string.
	SingleQuoteEscape = "'\\''"
)

// FreeHand global config.json keys and values.
const (
	// KeyHooks is the top-level JSON key for lifecycle hooks in
	// config.json.
	KeyHooks = "hooks"
	// KeyPostTurn is the hooks subkey invoked after each interactive
	// turn completes.
	KeyPostTurn = "post_turn"
	// KeyCommand is the shell command key inside a hook entry object.
	KeyCommand = "command"
	// KeyTimeoutS is the per-hook timeout key (seconds) inside a hook
	// entry object.
	KeyTimeoutS = "timeout_s"
	// KeyProjects is the top-level JSON key mapping repository paths
	// to trust levels in config.json.
	KeyProjects = "projects"
	// TrustTrusted is the projects map value for a trusted repository.
	TrustTrusted = "trusted"
	// TrustUntrusted is the projects map value for an explicitly
	// untrusted repository.
	TrustUntrusted = "untrusted"
	// PostTurnTimeoutSec is the default timeout_s written for the ctx
	// post_turn hook entry.
	PostTurnTimeoutSec = 5
	// ConfigIndent is the indent FreeHand's own settings writer uses
	// for config.json (Python json.dumps with indent=1). ctx re-indents
	// merged files with it, so in a file FreeHand wrote, a ctx write
	// changes only the lines of the hook it edits.
	ConfigIndent = " "
	// EmptyConfig is the empty JSON object a missing or blank
	// config.json is merged into.
	EmptyConfig = "{}"
)

// Hook invocation CLI tokens and stdin reading bounds.
const (
	// CmdSystem is the top-level ctx system subcommand name used when
	// formatting the FreeHand post_turn hook command and spawning its
	// detached worker.
	CmdSystem = "system"
	// CmdFreeHandPostTurn is the ctx system subcommand FreeHand's
	// post_turn hook runs (`ctx system freehand-post-turn`), used when
	// formatting and detecting the hook and spawning its detached
	// worker.
	CmdFreeHandPostTurn = "freehand-post-turn"
	// MaxStdinBytes caps the post_turn stdin JSON payload read by
	// `ctx system freehand-post-turn`.
	MaxStdinBytes = 64 * 1024
	// StdinReadTimeoutSec is the maximum time (seconds) to wait for
	// stdin JSON in `ctx system freehand-post-turn`.
	StdinReadTimeoutSec = 2
)

// Windows executable extensions recognized for the ctx binary in
// FreeHand hook commands.
const (
	// ExtExe is the Windows executable suffix.
	ExtExe = ".exe"
	// ExtCmd is the Windows command script suffix.
	ExtCmd = ".cmd"
	// ExtBat is the Windows batch file suffix.
	ExtBat = ".bat"
	// ExtCom is the legacy Windows/DOS command suffix.
	ExtCom = ".com"
)

// Journal JSONL event kinds recorded in log/journal.jsonl.
const (
	// KindUser is a user message event.
	KindUser = "user"
	// KindAssistant is an assistant prose event.
	KindAssistant = "assistant"
	// KindReasoning is a model reasoning/thinking event.
	KindReasoning = "reasoning"
	// KindToolCall is a tool invocation event.
	KindToolCall = "tool_call"
	// KindToolResult is a completed tool output event.
	KindToolResult = "tool_result"
	// KindToolError is a failed tool invocation event.
	KindToolError = "tool_error"
	// KindRewind is a conversation rollback event truncating prior
	// turns from the N-th non-queued user message onward.
	KindRewind = "rewind"
	// KindModelCall is a model API request/usage accounting event.
	KindModelCall = "model_call"
	// KindTranscriptEdit records an in-place context edit performed
	// by the model or user.
	KindTranscriptEdit = "transcript_edit"
	// KindTranscriptRevert records a failed transcript edit that was
	// rolled back by FreeHand.
	KindTranscriptRevert = "transcript_revert"
	// KindInterrupt records a user-interrupted turn.
	KindInterrupt = "interrupt"
	// KindRefusal records a model refusal to continue.
	KindRefusal = "refusal"
	// KindTurnEnd records a terminal turn error status and summary.
	KindTurnEnd = "turn_end"
	// StatusError is the [KindTurnEnd] status value for a failed turn.
	StatusError = "error"
)

// Upstream FreeHand release the journal parser was verified against.
const (
	// TestedVersion is the FreeHand release whose journal.jsonl
	// writers the parser mirrors: tag v0.1.3 of microsoft/FreeHand,
	// PyPI freehand-ai 0.1.3. The unknown event kind warning names it.
	TestedVersion = "0.1.3"
)

// Journal event kinds FreeHand [TestedVersion] writes that the parser
// recognizes but does not render. Naming them keeps the unknown kind
// warning for kinds newer than that release.
const (
	// KindChanges lists the files a turn changed; only the web
	// interface writes it.
	KindChanges = "changes"
	// KindAPISwitch records a model switch that converted the
	// transcript to another provider's API format.
	KindAPISwitch = "api_switch"
	// KindToolResultRepair records the error results given to tool
	// calls left without one when the agent process stopped.
	KindToolResultRepair = "tool_result_repair"
	// KindFinish records a run's final status and summary, which
	// FreeHand also writes to log/result.md.
	KindFinish = "finish"
	// KindProgressReminder records a progress reminder the harness
	// added for the model.
	KindProgressReminder = "progress_reminder"
	// KindImageStrip records the removal of attached images after the
	// API rejected one.
	KindImageStrip = "image_strip"
	// KindReasoningStrip records the removal of earlier reasoning
	// items after the API rejected them.
	KindReasoningStrip = "reasoning_strip"
	// KindInputTransformations records input the provider API
	// changed, such as dropped thinking blocks.
	KindInputTransformations = "input_transformations"
	// KindCompaction records a rolling compaction of the transcript.
	KindCompaction = "compaction"
	// KindCompactionFailed records a failed compaction attempt.
	KindCompactionFailed = "compaction_failed"
)

// Journal parser tool names, tags, keys, and output bounds.
const (
	// ToolBash is FreeHand's shell execution tool name.
	ToolBash = "bash"
	// ToolApplyPatch is the patch application tool name.
	ToolApplyPatch = "apply_patch"
	// ToolFinish is the turn-completion summary tool name.
	ToolFinish = "finish"
	// ToolTranscriptEdit is the synthetic tool name representing a
	// transcript edit event.
	ToolTranscriptEdit = "transcript_edit"
	// TagContextOpen opens the injected <context> prefix FreeHand
	// prepends to the first user message.
	TagContextOpen = "<context>"
	// TagContextClose closes the injected <context> prefix FreeHand
	// prepends to the first user message.
	TagContextClose = "</context>"
	// WhenBetweenTurns marks a queued user message injected between
	// turns rather than starting a new rewindable user turn.
	WhenBetweenTurns = "between turns"
	// ActorUser identifies a user-initiated transcript edit.
	ActorUser = "user"
	// ActorModel identifies a model-initiated transcript edit.
	ActorModel = "model"
	// CallIDPrefix is the prefix for the synthetic tool call IDs the
	// parser assigns; journal records carry no call ID.
	CallIDPrefix = "fh-call-"
	// OutputCmdPrefix is the leading `$ ` command header line in
	// FreeHand log/outputs/tNNN_cK.txt files.
	OutputCmdPrefix = "$ "
	// MaxOutputBytes caps bytes read from a single log/outputs file.
	MaxOutputBytes = 256 * 1024
	// OutputTruncatedMarker is appended when a tool output file exceeds
	// [MaxOutputBytes].
	OutputTruncatedMarker = "\n...[output truncated]"
	// KeyBashCommand is the JSON argument key holding the command
	// string for a bash tool call.
	KeyBashCommand = "command"
	// KeyFinishSummary is the JSON argument key holding the summary
	// string for a finish tool call.
	KeyFinishSummary = "summary"
)

// Journal parser fallback notes and status markers.
const (
	// FmtContextEditItems formats a transcript_edit note when only
	// item counts changed or token counts are unavailable.
	FmtContextEditItems = "[context edited: %d -> %d items]"
	// FmtContextEditTokens formats a transcript_edit note with both
	// item and token count transitions.
	FmtContextEditTokens = "[context edited: %d -> %d items, %d -> %d tokens]"
	// FmtExitStatus formats a bash exit code and duration summary.
	FmtExitStatus = "[exit %d, %.1fs]"
	// FmtKilledTimeout formats a timed-out bash command summary.
	FmtKilledTimeout = "[killed after %.1fs]"
	// FmtOutputUnavailable formats the fallback when an output file
	// was reclaimed by `freehand gc` or rejected as unsafe.
	FmtOutputUnavailable = "[output unavailable; exit %d, %.1fs]"
	// FmtOutputUnavailableKilled formats the fallback when a timed-out
	// command's output file is unavailable.
	FmtOutputUnavailableKilled = "[output unavailable; killed after %.1fs]"
	// InterruptedMarker is the note emitted for an interrupt event.
	InterruptedMarker = "[interrupted]"
	// RefusalMarker is the note emitted for a refusal event.
	RefusalMarker = "[model declined to continue]"
)
