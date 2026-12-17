//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package dream

// Redaction placeholder tokens, delimiters, and path normalization
// constants used when sanitizing raw session transcript excerpts into
// EpisodeDigest fields.
const (
	// TokenProjectRoot replaces absolute project-root paths in redacted
	// episode text.
	TokenProjectRoot = "<project>"
	// TokenHomeDir replaces absolute user home directory paths in
	// redacted episode text.
	TokenHomeDir = "~"
	// TokenRedacted masks secret values and credentials in episode text.
	TokenRedacted = "[REDACTED]"
	// TokenBearerRedacted replaces matched Bearer authorization tokens.
	TokenBearerRedacted = "Bearer " + TokenRedacted
	// ReplaceSecretAssign is the regexp replacement template preserving
	// the secret key name and separator while masking the value.
	ReplaceSecretAssign = "${1}${2}" + TokenRedacted
	// ReplaceSecretPrefix is the regexp replacement template preserving
	// the captured prefix in group 1 while masking the credential.
	ReplaceSecretPrefix = "${1}" + TokenRedacted
	// ReplaceURLUserinfo is the regexp replacement template preserving
	// the URL scheme in group 1 while masking the user:password@ part.
	ReplaceURLUserinfo = ReplaceSecretPrefix + "@"
	// UntrustedCloseMarker is the literal closing delimiter escaped
	// inside untrusted transcript payloads before envelope wrapping.
	UntrustedCloseMarker = "UNTRUSTED>>>"
	// PathSeparators lists both Unix and Windows path separator runes
	// trimmed when normalizing root prefixes.
	PathSeparators = "/\\"
	// DoubleBackslash is the JSON-escaped Windows path separator.
	DoubleBackslash = "\\\\"
	// PathTailStopChars lists delimiter characters that terminate a
	// path segment during trailing-backslash normalization.
	PathTailStopChars = "\"'`()[]{}<>,;:"
	// ExtExe is the Windows executable extension stripped when
	// normalizing command names for probe and verification matching.
	ExtExe = ".exe"
	// ExtJSON is the file extension for persisted EpisodeDigest files
	// under dreams/episodes/.
	ExtJSON = ".json"
)

// Tool, skill, and subcommand name constants used by episode noise
// filtering and wrap-up detection.
const (
	// EpisodeToolSkill is the folded tool name for skill invocations.
	EpisodeToolSkill = "skill"
	// EpisodeSkillWrapUp is the canonical wrap-up skill identifier.
	EpisodeSkillWrapUp = "ctx-wrap-up"
	// EpisodeCmdCtx is the ctx CLI binary name.
	EpisodeCmdCtx = "ctx"
	// EpisodeSubcmdHandover is the handover subcommand group of ctx.
	EpisodeSubcmdHandover = "handover"
	// EpisodeSubcmdWrite is the write action of ctx handover.
	EpisodeSubcmdWrite = "write"
	// EpisodeCmdTest is the POSIX test command name.
	EpisodeCmdTest = "test"
	// EpisodeCmdCommand is the POSIX command builtin name.
	EpisodeCmdCommand = "command"
	// EpisodeFlagCommandV is the POSIX command lookup flag (-v).
	EpisodeFlagCommandV = "-v"
	// EpisodeCmdGit is the git binary name.
	EpisodeCmdGit = "git"
	// EpisodeGitSubcmdGrep is the git grep subcommand.
	EpisodeGitSubcmdGrep = "grep"
	// EpisodeGitSubcmdCheckIgnore is the git check-ignore subcommand.
	EpisodeGitSubcmdCheckIgnore = "check-ignore"
	// EpisodeGitSubcmdDiff is the git diff subcommand.
	EpisodeGitSubcmdDiff = "diff"
)

// Friction classification kinds, formatting templates, and extraction
// ceilings used when building deterministic EpisodeDigest records.
const (
	// FrictionKindRetryPivot labels a friction chain resolved by a
	// flag, command, or approach pivot (or passing retry after repeats).
	FrictionKindRetryPivot = "retry_pivot"
	// FrictionKindRepeatedError labels an unresolved sequence of two or
	// more repeated non-probe tool failures.
	FrictionKindRepeatedError = "repeated_error"
	// FmtResolvedBy formats the turn number where a friction chain
	// terminated with a clean exit.
	FmtResolvedBy = "exit 0 on turn %d"
	// EpisodeMinSessionPrefix is the minimum length required when
	// matching a truncated journal frontmatter session_id prefix.
	EpisodeMinSessionPrefix = 8
	// MaxFailedCallsPerChain caps failed call entries retained in a
	// single FrictionChain.
	MaxFailedCallsPerChain = 10
	// MaxFrictionChains caps FrictionChain entries retained per digest.
	MaxFrictionChains = 20
	// MaxHighChurnFiles caps ChurnFile entries retained per digest.
	MaxHighChurnFiles = 20
	// MaxUserCorrections caps UserCorrection entries retained per digest.
	MaxUserCorrections = 20
	// MaxVerificationCommands caps unique green verification commands
	// retained per digest.
	MaxVerificationCommands = 20
	// ChurnMinEdits is the minimum non-error edit count required before
	// a file qualifies as high-churn.
	ChurnMinEdits = 3
	// ChurnMinInterleavedErrors is the minimum interleaved non-probe
	// error count required before a file qualifies as high-churn.
	ChurnMinInterleavedErrors = 1
	// MinEpisodeSessions is the number of distinct sessions an episode
	// proposal must cite; a single session passes only through the
	// high-cost pivot exception.
	MinEpisodeSessions = 2
	// PivotMinFailures is the failed-call count a resolved friction
	// chain needs for one unwrapped session to stand on its own.
	PivotMinFailures = 3
)

// Shared literal tokens reused across episode filter and verification
// tables.
const (
	// episodeTokenCmd is the folded "cmd" token shared by shell tool
	// input keys and the Windows cmd shell wrapper.
	episodeTokenCmd = "cmd"
	// episodeSubcmdCheck is the folded "check" verification subcommand
	// shared across cargo, make, and ruff.
	episodeSubcmdCheck = "check"
)

// EpisodeShellTools lists folded tool names across harnesses that
// execute shell commands.
var EpisodeShellTools = []string{
	"bash",
	"exec",
	"exec_command",
	"shell",
	"local_shell_call",
	"run_command",
	"terminal",
	"shell_command",
}

// EpisodeEditTools lists folded tool names across harnesses that
// create, edit, or patch files.
var EpisodeEditTools = []string{
	"edit",
	"write",
	"multiedit",
	"notebookedit",
	"apply_patch",
	"str_replace",
	"str_replace_editor",
	"edit_file",
	"write_file",
	"patch",
}

// EpisodeSearchTools lists folded read-only search tool names whose
// no-match errors are harmless boolean probes.
var EpisodeSearchTools = []string{
	"grep",
	"glob",
}

// EpisodeToolInputKeys lists folded JSON keys that hold the command
// payload inside a shell ToolUse input object, in priority order.
var EpisodeToolInputKeys = []string{
	"command",
	episodeTokenCmd,
	"commandline",
}

// EpisodeShellWrappers lists folded shell binary names unwrapped when
// a shell tool encodes argv as ["bash", "-lc", "<script>"].
var EpisodeShellWrappers = []string{
	"bash",
	"sh",
	"zsh",
	"pwsh",
	"powershell",
	episodeTokenCmd,
}

// EpisodeShellExecFlags lists folded flags that introduce an inline
// script argument to a shell wrapper binary.
var EpisodeShellExecFlags = []string{
	"-c",
	"-lc",
	"-command",
	"/c",
}

// EpisodeFatalErrorMarkers lists folded substrings in an error snippet
// indicating a genuine command syntax, flag, permission, or missing
// binary failure rather than a harmless boolean probe exit.
var EpisodeFatalErrorMarkers = []string{
	"command not found",
	"not recognized as",
	"unknown flag",
	"unknown option",
	"illegal option",
	"unexpected argument",
	"invalid option",
	"unrecognized",
	"usage:",
	"permission denied",
	"syntax error",
	"fatal:",
}

// EpisodeProbeHeads lists folded single-command heads that perform
// read-only boolean existence or search probes.
var EpisodeProbeHeads = []string{
	"rg",
	"ripgrep",
	"grep",
	"egrep",
	"fgrep",
	"which",
	"pgrep",
	"test-path",
	"get-command",
	"[",
	"[[",
}

// EpisodeTestProbeFlags lists POSIX test flags recognized as read-only
// boolean probes.
var EpisodeTestProbeFlags = []string{
	"-f",
	"-d",
	"-e",
	"-s",
	"-n",
	"-z",
}

// EpisodeGitDiffProbeFlags lists git diff flags that signal a pure
// boolean exit-status probe.
var EpisodeGitDiffProbeFlags = []string{
	"--quiet",
	"--exit-code",
}

// EpisodeGitValueFlags lists folded git global flags that consume the
// immediately following token as their value (covering both -C and -c).
var EpisodeGitValueFlags = []string{
	"-c",
	"--git-dir",
	"--work-tree",
}

// EpisodeVerifySingleTools lists folded single-word verification tools
// (linters, type checkers, test runners) captured when green.
var EpisodeVerifySingleTools = []string{
	"golangci-lint",
	"staticcheck",
	"pytest",
	"vitest",
	"jest",
	"mypy",
	"tsc",
	"eslint",
	"flake8",
}

// EpisodeVerifyTwoWord maps folded verification command heads to their
// recognized subcommands captured when exiting cleanly.
var EpisodeVerifyTwoWord = map[string][]string{
	"go":    {EpisodeCmdTest, "vet", "build"},
	"npm":   {EpisodeCmdTest},
	"pnpm":  {EpisodeCmdTest},
	"yarn":  {EpisodeCmdTest},
	"bun":   {EpisodeCmdTest},
	"cargo": {EpisodeCmdTest, "clippy", episodeSubcmdCheck},
	"make": {
		EpisodeCmdTest, episodeSubcmdCheck, "lint", "audit", "build",
	},
	"ruff": {episodeSubcmdCheck},
	"ctx":  {"drift", "status", "doctor"},
}

// EpisodeEditPathKeys lists folded JSON keys holding target file paths
// inside file-editing ToolUse inputs.
var EpisodeEditPathKeys = []string{
	"file_path",
	"path",
	"target_file",
	"filename",
	"notebook_path",
}

// EpisodePatchInputKeys lists folded JSON keys that may carry an
// apply_patch unified patch body containing file headers.
var EpisodePatchInputKeys = []string{
	"patch",
	"input",
	"diff",
}

// EpisodeSummaryInputKeys lists folded JSON keys inspected in priority
// order when summarizing non-shell, non-edit failing tool calls.
var EpisodeSummaryInputKeys = []string{
	"command",
	episodeTokenCmd,
	"commandline",
	"file_path",
	"path",
	"target_file",
	"filename",
	"pattern",
	"query",
	"url",
}

// EpisodeDirChangeHeads lists folded directory-changing shell commands
// skipped when locating the primary command in a compound invocation.
var EpisodeDirChangeHeads = []string{
	"cd",
	"pushd",
	"set-location",
}

// EpisodeSubcommandTools lists folded CLI executables whose first
// non-flag argument identifies their subcommand for family matching.
var EpisodeSubcommandTools = []string{
	"go",
	"ctx",
	"cargo",
	"npm",
	"pnpm",
	"yarn",
	"bun",
	"make",
	"ruff",
	"docker",
	"kubectl",
	"gh",
}

// EpisodeReadOnlyHeads lists folded read-only shell commands that
// inspect files or environment state without resolving an open
// failure window.
var EpisodeReadOnlyHeads = []string{
	"ls",
	"dir",
	"cat",
	"head",
	"tail",
	"pwd",
	"echo",
	"wc",
	"find",
	"stat",
	"file",
	"env",
	"printenv",
	"true",
	"cd",
	"get-content",
	"get-childitem",
	"select-string",
}

// EpisodeGitReadOnlySubcmds lists folded read-only git subcommands
// that inspect repository state without resolving an active failure.
var EpisodeGitReadOnlySubcmds = []string{
	"status",
	"log",
	"show",
	"diff",
	"branch",
	"remote",
	"rev-parse",
	"ls-files",
	"describe",
	"tag",
}
