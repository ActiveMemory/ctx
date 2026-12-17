//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package system

import (
	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	"github.com/ActiveMemory/ctx/internal/cli/parent"
	"github.com/ActiveMemory/ctx/internal/cli/system/cmd/blocknonpathctx"
	sysBootstrap "github.com/ActiveMemory/ctx/internal/cli/system/cmd/bootstrap"
	"github.com/ActiveMemory/ctx/internal/cli/system/cmd/checkceremony"
	"github.com/ActiveMemory/ctx/internal/cli/system/cmd/checkcontextsize"
	"github.com/ActiveMemory/ctx/internal/cli/system/cmd/checkfreshness"
	"github.com/ActiveMemory/ctx/internal/cli/system/cmd/checkhubsync"
	"github.com/ActiveMemory/ctx/internal/cli/system/cmd/checkjournal"
	"github.com/ActiveMemory/ctx/internal/cli/system/cmd/checkknowledge"
	"github.com/ActiveMemory/ctx/internal/cli/system/cmd/checkmapstaleness"
	"github.com/ActiveMemory/ctx/internal/cli/system/cmd/checkmemorydrift"
	"github.com/ActiveMemory/ctx/internal/cli/system/cmd/checkpersistence"
	"github.com/ActiveMemory/ctx/internal/cli/system/cmd/checkreminder"
	"github.com/ActiveMemory/ctx/internal/cli/system/cmd/checkresource"
	"github.com/ActiveMemory/ctx/internal/cli/system/cmd/checkskilldiscovery"
	"github.com/ActiveMemory/ctx/internal/cli/system/cmd/checktaskcompletion"
	"github.com/ActiveMemory/ctx/internal/cli/system/cmd/checkversion"
	"github.com/ActiveMemory/ctx/internal/cli/system/cmd/contextloadgate"
	"github.com/ActiveMemory/ctx/internal/cli/system/cmd/freehandpostturn"
	"github.com/ActiveMemory/ctx/internal/cli/system/cmd/heartbeat"
	"github.com/ActiveMemory/ctx/internal/cli/system/cmd/markjournal"
	"github.com/ActiveMemory/ctx/internal/cli/system/cmd/markwrappedup"
	"github.com/ActiveMemory/ctx/internal/cli/system/cmd/pause"
	"github.com/ActiveMemory/ctx/internal/cli/system/cmd/postcommit"
	"github.com/ActiveMemory/ctx/internal/cli/system/cmd/qareminder"
	"github.com/ActiveMemory/ctx/internal/cli/system/cmd/resume"
	sessEvent "github.com/ActiveMemory/ctx/internal/cli/system/cmd/sessionevent"
	"github.com/ActiveMemory/ctx/internal/cli/system/cmd/specsnudge"
	"github.com/ActiveMemory/ctx/internal/cli/system/cmd/statusline"
	coreSession "github.com/ActiveMemory/ctx/internal/cli/system/core/session"
	"github.com/ActiveMemory/ctx/internal/cli/unknown"
	"github.com/ActiveMemory/ctx/internal/config/embed/cmd"
	embedFlag "github.com/ActiveMemory/ctx/internal/config/embed/flag"
	cFlag "github.com/ActiveMemory/ctx/internal/config/flag"
	writeSetup "github.com/ActiveMemory/ctx/internal/write/setup"
)

// Cmd returns the "ctx system" parent command.
//
// Hosts hidden Claude Code hook plumbing and agent-only commands.
// User-facing maintenance commands (prune, sysinfo, usage) are
// top-level; hook-facing commands (event, message, notify, pause,
// resume) live under "ctx hook". Both groups are registered in
// internal/bootstrap/group.go. Bootstrap remains here as
// agent-only plumbing.
//
// Hook subcommands implement Claude Code hook logic as native Go
// binaries and are not intended for direct user invocation.
//
// Returns:
//   - *cobra.Command: Parent command with hook plumbing subcommands
func Cmd() *cobra.Command {
	c := parent.Cmd(cmd.DescKeySystem, cmd.UseSystem,
		sysBootstrap.Cmd(),
		blocknonpathctx.Cmd(),
		checkceremony.Cmd(),
		checkcontextsize.Cmd(),
		checkfreshness.Cmd(),
		checkhubsync.Cmd(),
		checkjournal.Cmd(),
		checkknowledge.Cmd(),
		checkmapstaleness.Cmd(),
		checkmemorydrift.Cmd(),
		checkpersistence.Cmd(),
		checkskilldiscovery.Cmd(),
		checkreminder.Cmd(),
		checkresource.Cmd(),
		checktaskcompletion.Cmd(),
		checkversion.Cmd(),
		contextloadgate.Cmd(),
		freehandpostturn.Cmd(),
		heartbeat.Cmd(),
		markjournal.Cmd(),
		markwrappedup.Cmd(),
		pause.Cmd(),
		postcommit.Cmd(),
		qareminder.Cmd(),
		resume.Cmd(),
		sessEvent.Cmd(),
		specsnudge.Cmd(),
		statusline.Cmd(),
	)
	// An unknown `ctx system <verb>` must fail loud instead of dumping
	// help at exit 0, which a UserPromptSubmit hook reads as success
	// and injects every prompt: it emits a verbatim relay and exits
	// non-zero. Under Antigravity the failed run queues the relay for
	// the next inject event, prints nothing and exits 0, because a
	// non-zero exit fails a PreToolUse hook closed. system is Hidden,
	// so RootCmd's PersistentPreRunE early-returns and this RunE is
	// reachable without context/git preconditions. See
	// specs/system-unknown-subcommand-relay.md.
	c.RunE = unknown.HandlerFor(unknown.SystemConfig)
	// Antigravity reads one JSON object per hook run, so hooks only
	// record steps or a deny and the run answers once, when RunE
	// returns (cobra skips PostRun after an error). Steps the response
	// cannot carry wait in the pending queue.
	for _, sub := range append([]*cobra.Command{c}, c.Commands()...) {
		if sub.RunE == nil {
			continue
		}
		run := sub.RunE
		sub.RunE = func(cmd *cobra.Command, args []string) (runErr error) {
			defer func() {
				for _, step := range writeSetup.AgyRespond(cmd, runErr) {
					coreSession.QueuePendingAgy(step)
				}
			}()
			return run(cmd, args)
		}
	}
	// --caller names the hook runner: Antigravity's hooks.json passes
	// `--caller agy`, which selects its hook protocol (see
	// check.ReadInput). session-event keeps its own --caller.
	c.PersistentFlags().String(
		cFlag.Caller, "", desc.Flag(embedFlag.DescKeySystemCaller),
	)
	// Acceptable discard: MarkHidden only errors on an unknown flag
	// name, and the flag is registered just above.
	_ = c.PersistentFlags().MarkHidden(cFlag.Caller)
	return c
}
