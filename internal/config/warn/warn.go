//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package warn

// Format strings for file I/O warnings. Each takes (path, error).
const (
	// Close is the format for file close failures.
	Close = "close %s: %v"

	// Write is the format for file write failures.
	Write = "write %s: %v"

	// Remove is the format for file remove failures.
	Remove = "remove %s: %v"
	// SkillSkipSymlink is the stderr format for a symbolic link
	// left out of a skill install: its target is not part of the
	// skill directory. Arg: the link's path.
	SkillSkipSymlink = "skill: skip symbolic link %s"

	// Mkdir is the format for directory creation failures.
	Mkdir = "mkdir %s: %v"

	// Rename is the format for file rename failures.
	Rename = "rename %s: %v"

	// Read is the format for file read failures.
	Read = "read %s: %v"

	// Walk is the format for directory walk failures.
	Walk = "walk %s: %v"

	// Getwd is the format for working directory resolution failures.
	Getwd = "getwd: %v"

	// AgyAnchor is the format for an Antigravity hook that cannot
	// move into a workspace directory named on stdin.
	AgyAnchor = "agy: cannot anchor to %s: %v"

	// Marshal is the format for JSON marshal failures. Takes (error).
	Marshal = "marshal: %v"

	// Readdir is the format for directory read failures.
	Readdir = "readdir %s: %v"

	// CloseResponse is the format for HTTP response body close failures.
	CloseResponse = "close response body: %v"

	// ParseConfig is the format for config file parse failures.
	ParseConfig = "warning: failed to parse %s: %v (using defaults)"

	// AgyPluginState is the format for an Antigravity plugin.json or
	// config.json that cannot be read or parsed. Takes (path, error).
	// The ctx plugin's enabled state is then unknown, so detection
	// fails closed and `ctx setup agy --write` deploys the
	// project-local hooks.
	AgyPluginState = "warning: failed to load %s: %v " +
		"(treating the ctx Antigravity plugin as not enabled)"

	// CopilotClose is the format for Copilot CLI file close failures.
	CopilotClose = "copilot-cli: close %s: %v"

	// RelayUnknownSubcommand is the format for a best-effort relay
	// failure when `ctx system` reports an unknown subcommand. The
	// stdout box already reached the agent; this only logs that the
	// event-log/webhook leg could not be recorded.
	RelayUnknownSubcommand = "relay unknown-subcommand event: %v"

	// JSONEncode is the JSON-safe error for encoding failures.
	JSONEncode = `{"error": "json encode: %v"}`

	// ContextDirResolve is the stderr format for unexpected
	// rc.ContextDir failures in hook paths that must not propagate.
	// The declared-vs-undeclared split is matched with errors.Is at
	// each call site; this constant is used only when that match
	// fails, which should never happen with the current single-error
	// return but catches future regressions loudly.
	ContextDirResolve = "resolve context dir: %v"

	// RCNoContextDir is the stderr message emitted by rc.load when
	// it observes ErrNoCtxHere. Exempt commands (init,
	// activate, doctor, hub *, etc.) legitimately reach this state;
	// they call accessors and want defaults. Operating commands
	// should never reach it because [bootstrap/cmd.go]'s
	// PersistentPreRunE gate calls RequireContextDir first. The
	// warning is the breadcrumb that catches a missed-gate
	// regression: an operating command added without the gate
	// would silently get default config (token_budget = 8000,
	// auto_archive = true, etc.) regardless of what the user's
	// .ctxrc says, with no diagnostic. This message makes the
	// silence visible so the call site can be evaluated.
	RCNoContextDir = "rc.RC: no .context/ at $PWD; " +
		"defaults applied " +
		"(investigate calling command if unexpected)"

	// ReadMapTracking is the stderr format for map-tracking.json
	// read / parse failures in the check-map-staleness hook. The
	// hook can't fail the user's tool call, so it logs and returns
	// nil; the log line keeps the failure visible instead of having
	// the staleness check silently stop firing.
	ReadMapTracking = "read map tracking: %v"

	// ReadStartTokens is the stderr format for failures reading a
	// session's first-request size in the check-context-size hook.
	// The EoCC nudge then treats the start as unknown and still fires.
	ReadStartTokens = "read session start tokens: %v"

	// CheckKnowledge is the stderr format for check-knowledge hook
	// failures downstream of rc.ContextDir resolution. Same shape
	// as ReadMapTracking: hook surfaces the error rather than
	// silently going dark.
	CheckKnowledge = "check knowledge: %v"

	// HubConnectedProbe is the stderr format for failures inside
	// [hubsync.Connected] beyond "no context dir declared" and
	// "connect file missing." Surfacing the error keeps operators
	// from wondering why the hub silently stopped syncing after a
	// broken .ctxrc or permissions regression.
	HubConnectedProbe = "probe hub connection: %v"

	// JournalScanDir is the stderr format for a failed session-
	// directory scan during journal querying, and for a dream pass
	// that cannot read the .context/journal/ entries it enriches
	// digests from. One unreadable dir should not silently drop its
	// sessions or entries from the result.
	JournalScanDir = "scan journal dir %s: %v"

	// JournalScanFile is the stderr format for a journal file read
	// that stopped early: an I/O error or a line past the scanner
	// limit. Takes (path, error). Without it the file's sessions,
	// or the workspace they map to, drop out unseen.
	JournalScanFile = "scan journal file %s: %v"

	// JournalScanDirFile is the stderr format for a session file that
	// a parser claimed but could not parse during a journal directory
	// scan. Takes the error, which already names the file, so the
	// line reads like [JournalScanFile].
	JournalScanDirFile = "scan journal file %v"

	// JournalImportStart is the stderr format for a detached journal
	// import that could not be started from the Antigravity Stop
	// hook. The hook still succeeds; the next import catches up.
	JournalImportStart = "start journal import: %v"

	// DreamSkipSession is the stderr format for a session transcript
	// the dream pass cannot stat. Takes (session ID, error). The
	// session is skipped for this pass and left out of
	// dreams/state.json, so it is retried on the next pass; one
	// unreadable transcript must not abort the ideas/ triage or the
	// other sessions.
	DreamSkipSession = "dream: skip session %s: %v"

	// DreamRemoveDigest is the stderr format for a stale episode
	// digest the dream pass cannot delete after its session lost
	// every friction signal. Takes (path, error). The pass continues
	// and leaves the session out of dreams/state.json, so the next
	// pass retries the removal.
	DreamRemoveDigest = "dream: remove stale digest %s: %v"

	// FreeHandUnknownKind is the stderr format for a FreeHand journal
	// event kind the parser does not recognize. Takes (journal path,
	// kind, the FreeHand version ctx was tested with).
	FreeHandUnknownKind = "freehand: %s: skipped unknown journal " +
		"event kind %q (ctx is tested with FreeHand %s)"

	// DriftReload is the stderr format for a failed context reload
	// during the drift post-fix re-check. On failure the prior
	// context is reused, so the re-displayed report may be stale.
	DriftReload = "reload context for drift re-check: %v"

	// CloseHubClient is the stderr format for a failed hub gRPC
	// client/connection close. The close runs in a defer after the
	// command's real work, so the error is not actionable but should
	// not vanish.
	CloseHubClient = "close hub client: %v"

	// HubFanOutSlowListener is the stderr format for a listener
	// disconnected because its fan-out buffer was full. Takes the
	// cumulative disconnect count. The broadcaster cannot block on
	// a slow subscriber and will not drop entries silently, so the
	// listener is cut loose instead; without this warning the only
	// record of it was a counter nothing read.
	HubFanOutSlowListener = "hub fanout: disconnected slow listener " +
		"(buffer full); cumulative disconnects: %d"

	// HubClusterPeers is the stderr format for a failed Raft
	// configuration read inside the Status RPC. Takes the error.
	// Status is a diagnostic: losing the peer count is not a
	// reason to deny the operator the rest of the response, so
	// the handler warns and reports zero peers instead of
	// failing the call.
	HubClusterPeers = "hub cluster: read raft configuration: %v"

	// HubReplicateAppend is the stderr format for a failed
	// [Store.Append] inside the follower replication stream. The
	// loop is best-effort and has no return path, so a dropped
	// append would silently lose a replicated entry; warning keeps
	// the loss visible.
	HubReplicateAppend = "hub replicate append: %v"

	// HubReplicateDial is the stderr format for a failed gRPC
	// client construction toward the master. Takes (masterAddr,
	// error). Like every replication warning, it fires once per
	// attempt; the loop retries on its own interval.
	HubReplicateDial = "hub replicate dial %s: %v"

	// HubReplicateStream is the stderr format for a failed sync
	// stream open toward the master. Takes (masterAddr, error).
	HubReplicateStream = "hub replicate open stream %s: %v"

	// HubReplicateSend is the stderr format for a failed sync
	// request send on the replication stream. Takes (masterAddr,
	// error).
	HubReplicateSend = "hub replicate send request %s: %v"

	// HubReplicateCloseSend is the stderr format for a failed
	// half-close of the replication stream. Takes (masterAddr,
	// error).
	HubReplicateCloseSend = "hub replicate close send %s: %v"

	// HubReplicateRecv is the stderr format for a transport
	// failure while receiving replicated entries. Takes
	// (masterAddr, error). io.EOF (the normal end of a sync
	// stream) and caller shutdown are deliberately not warned;
	// see replicateOnce.
	HubReplicateRecv = "hub replicate recv %s: %v"

	// StateInitializedProbe is the stderr format for failures
	// inside [state.Initialized] beyond "no context dir declared."
	// Hooks bail on false either way, but a visible warning shows
	// operators why the hook stopped firing instead of letting the
	// failure vanish into the gap between "initialized" and "not."
	StateInitializedProbe = "probe state initialized: %v"

	// StateDirProbe is the stderr format for failures inside
	// [state.Dir] beyond "no context dir declared." Callers use
	// the returned path as a filepath.Join base; a warning here
	// explains why the state directory resolution went sideways
	// before the caller surfaces an empty-path error.
	StateDirProbe = "probe state dir: %v"

	// SteeringUnfilled is the stderr format for steering files
	// that still carry the cfgSteering.Tombstone placeholder
	// marker. The file is skipped on every load path (agent
	// context packet, MCP ctx_steering_get, sync to Cursor /
	// Cline / Kiro). The warning is the breadcrumb that tells
	// the user a scaffolded steering file is silently inert
	// until the tombstone line is removed.
	SteeringUnfilled = "skipping unfilled steering file %s " +
		"(remove the tombstone line to activate)"

	// TemplateRender is the stderr format for an embedded-template
	// render failure. Parse is gated by TestTemplatesParse and the
	// data is typed, so Execute cannot fail in a correct build; the
	// warning catches a future regression loudly instead of letting
	// [tpl.RenderOr]'s fallback silently blank a section.
	TemplateRender = "render template: %v"

	// HandoverSkipped is the stderr format for a newest handover
	// that ctx agent cannot read or parse. The packet leaves the
	// handover out rather than fall back to an older one.
	HandoverSkipped = "handover left out of the packet: %v"

	// HandoverHeadUnresolved is the stderr format for a git HEAD
	// that ctx agent cannot resolve while checking the latest
	// handover. The handover is kept, without the branch check.
	HandoverHeadUnresolved = "cannot resolve HEAD to check " +
		"the latest handover's branch: %v"

	// HandoverOtherBranch is the stderr format for a latest
	// handover written on another branch, which ctx agent leaves
	// out of the packet. Takes (path, its branch, current branch).
	HandoverOtherBranch = "skipping latest handover %s: written " +
		"on branch %s, current branch is %s"

	// HandoverBudgetSqueezed is the stderr format for a loaded
	// handover that ctx agent leaves out because the remaining
	// token budget is too small to fit it. Takes (budget).
	HandoverBudgetSqueezed = "skipping latest handover: " +
		"does not fit in token budget %d"
)

// Pad history warning formats.
const (
	// PadHistoryPruneFile is the format for per-file prune
	// failures in the scratchpad history directory.
	// Takes (snapshot filename, error).
	PadHistoryPruneFile = "pad history: prune %s: %v"

	// PadHistoryPrune is the format for an overall prune
	// failure when iterating the scratchpad history.
	// Takes (error).
	PadHistoryPrune = "pad history: prune: %v"
)

// Dream review and retention warning formats.
const (
	// DreamSkipRun is the format for a run directory whose
	// proposals cannot be read; review skips the run.
	// Takes (run directory, error).
	DreamSkipRun = "dream: skip unreadable run %s: %v"

	// DreamSkipProposal is the format for a proposal that fails
	// validation at read time; review skips it.
	// Takes (proposal ID, run directory, error).
	DreamSkipProposal = "dream: skip invalid proposal %s in %s: %v"

	// DreamPruneFile is the format for a per-entry retention
	// prune failure under dreams/. Takes (path, error).
	DreamPruneFile = "dream: prune %s: %v"

	// DreamPrune is the format for an overall retention prune
	// failure at the start of a pass. Takes (error).
	DreamPrune = "dream: prune: %v"
)

// Notify webhook delivery warning formats. These fire only when a
// webhook IS configured but cannot be delivered — never when notify
// is simply unconfigured or the event is unsubscribed. Surfacing
// them keeps `ctx hook notify` honest: a webhook the user set up
// that silently drops (e.g. a project-local key absent in a git
// worktree, so decryption fails) reads as "working" when it is not.
const (
	// NotifyWebhookLoad is the format for a configured webhook that
	// could not be loaded or decrypted: an unreadable/wrong key, a
	// decrypt failure, or a resolver error. Takes (error).
	NotifyWebhookLoad = "notify: webhook configured but undeliverable: %v"

	// NotifyWebhookMarshal is the format for a payload marshal
	// failure on the notify fire path. Takes (error).
	NotifyWebhookMarshal = "notify: marshal payload: %v"

	// NotifyWebhookPost is the format for an HTTP POST failure when
	// delivering a notification (fire-and-forget, but visible).
	// Takes (error).
	NotifyWebhookPost = "notify: webhook POST failed: %v"
)

// Hubsync hook warning formats. The session-start hubsync hook
// must never block or fail the session, so [hubsync.Sync] keeps
// returning a (possibly empty) nudge string — these warnings are
// the only signal that a configured hub sync went wrong instead
// of merely finding nothing new.
const (
	// HubSyncLoadConfig is the format for a failed connection
	// config load. Takes (error).
	HubSyncLoadConfig = "hubsync: load connection config: %v"

	// HubSyncDial is the format for a rejected hub address at
	// client construction. Takes (addr, error).
	HubSyncDial = "hubsync: dial %s: %v"

	// HubSyncPull is the format for a failed Sync RPC. Takes
	// (addr, error). A genuine zero-entry result is not an
	// error and is never warned.
	HubSyncPull = "hubsync: sync from %s: %v"

	// HubSyncWrite is the format for a failed entry write after
	// a successful pull. Takes (count, error).
	HubSyncWrite = "hubsync: write %d entries: %v"
)

// Warn context identifiers.
const (
	// ResponseBody is the context label for HTTP response body
	// close errors.
	ResponseBody = "response body"
)
