//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package flag

// PrefixLong is a CLI flag prefix for display formatting.
const PrefixLong = "--"

// Add command flag names: used for both flag registration and error display.
const (
	Application = "application"
	Branch      = "branch"
	Commit      = "commit"
	Consequence = "consequence"
	Context     = "context"
	File        = "file"
	Lesson      = "lesson"
	Plan        = "plan"
	Priority    = "priority"
	Rationale   = "rationale"
	Section     = "section"
)

// Flag shorthand letters for the add command.
const (
	ShortApplication = "a"
	ShortContext     = "c"
	ShortFile        = "f"
	ShortLesson      = "l"
	ShortPriority    = "p"
	ShortRationale   = "r"
	ShortSection     = "s"
)

// Agent command flag names.
const (
	Budget   = "budget"
	Cooldown = "cooldown"
	Follow   = "follow"
	Format   = "format"
	Session  = "session"
	Skill    = "skill"
)

// Shared flag names used across commands.
const (
	Action      = "action"
	After       = "after"
	All         = "all"
	AllProjects = "all-projects"
	Append      = "append"
	Archive     = "archive"
	BaseURL     = "base-url"
	Blob        = "blob"
	Build       = "build"
	Caller      = "caller"
	Check       = "check"
	Commands    = "commands"
	Completion  = "completion"
	Daemon      = "daemon"
	DataDir     = "data-dir"
	Days        = "days"
	Dir         = "dir"
	DryRun      = "dry-run"
	Event       = "event"

	IncludeHub      = "include-hub"
	Depth           = "depth"
	Fix             = "fix"
	Force           = "force"
	Reset           = "reset"
	Full            = "full"
	Hook            = "hook"
	JSON            = "json"
	JSONFile        = "json-file"
	Join            = "join"
	KeepFrontmatter = "keep-frontmatter"
	Key             = "key"
	Label           = "label"
	Last            = "last"
	Latest          = "latest"
	Limit           = "limit"
	Max             = "max"
	MaxIterations   = "max-iterations"
	Merge           = "merge"
	Mode            = "mode"
	Note            = "note"
	Message         = "message"
	Minimal         = "minimal"
	NoPluginEnable  = "no-plugin-enable"
	NoSteeringInit  = "no-steering-init"
	Out             = "out"
	Output          = "output"
	Path            = "path"
	Plugin          = "plugin"
	Prepend         = "prepend"
	Project         = "project"
	Prompt          = "prompt"
	Quiet           = "quiet"
	RaftBind        = "raft-bind"
	Raw             = "raw"
	Record          = "record"
	Regenerate      = "regenerate"
	Scope           = "scope"
	Peers           = "peers"
	Port            = "port"
	Report          = "report"
	Serve           = "serve"
	Share           = "share"
	Show            = "show"
	SessionID       = "session-id"
	Skills          = "skills"
	Tag             = "tag"
	Tool            = "tool"
	Token           = "token"
	Type            = "type"
	Variant         = "variant"
	Verbose         = "verbose"
	Width           = "width"
	Write           = "write"
	Yes             = "yes"
)

// Shorthand letters for shared flags.
const (
	ShortAfter         = "a"
	ShortAll           = "A"
	ShortCompletion    = "c"
	ShortEvent         = "e"
	ShortForce         = "f"
	ShortHook          = "K"
	ShortFollow        = "f"
	ShortJSON          = "j"
	ShortKey           = "k"
	ShortLast          = "n"
	ShortMaxIterations = "M"
	ShortMinimal       = "m"
	ShortOutput        = "o"
	ShortQuiet         = "q"
	ShortProject       = "p"
	ShortPrompt        = "p"
	ShortSessionID     = "s"
	ShortShow          = "S"
	ShortTag           = "t"
	ShortTool          = "t"
	ShortVerbose       = "v"
	ShortWrite         = "w"
	ShortYes           = "y"
)

// CLI flag names used in multiple commands.
const (
	Log   = "log"
	Since = "since"
	Until = "until"
)

// Handover-write body flag names. Used by the
// `ctx handover write` subcommand to bind body flags via the
// shared flagbind helpers.
const (
	// Summary is the --summary flag for `ctx handover write`.
	Summary = "summary"
	// Facts is the --facts flag for `ctx handover write`.
	Facts = "facts"
	// Verified is the --verified flag for `ctx handover write`.
	Verified = "verified"
	// DeadEnds is the --dead-ends flag for `ctx handover write`.
	DeadEnds = "dead-ends"
	// Next is the --next flag for `ctx handover write`.
	Next = "next"
	// Highlights is the --highlights flag for
	// `ctx handover write`.
	Highlights = "highlights"
	// OpenQuestions is the --open-questions flag for
	// `ctx handover write`.
	OpenQuestions = "open-questions"
	// NoFold is the --no-fold flag for `ctx handover write`.
	NoFold = "no-fold"
	// IncludeHandover is the --include-handover flag for
	// `ctx agent`.
	IncludeHandover = "include-handover"
	// Turns is the --turns flag for `ctx journal source`.
	Turns = "turns"
	// Grep is the --grep flag for `ctx journal source`.
	Grep = "grep"
	// MaxChars is the --max-chars flag for `ctx journal source`.
	MaxChars = "max-chars"
	// Regime is the --regime flag for `ctx loop`.
	Regime = "regime"
	// ShortRegime is the -r shorthand for --regime on `ctx loop`.
	ShortRegime = "r"
	// MaxTurns is the --max-turns flag for `ctx loop`.
	MaxTurns = "max-turns"
)

// Dream command flag names.
const (
	// Lookback is the --lookback flag for `ctx dream`.
	Lookback = "lookback"
	// Source is the --source flag for `ctx dream`.
	Source = "source"
)
