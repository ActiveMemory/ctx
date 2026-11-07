//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package unknown

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	coreCheck "github.com/ActiveMemory/ctx/internal/cli/system/core/check"
	"github.com/ActiveMemory/ctx/internal/cli/system/core/message"
	"github.com/ActiveMemory/ctx/internal/cli/system/core/nudge"
	cfgSession "github.com/ActiveMemory/ctx/internal/config/session"
	"github.com/ActiveMemory/ctx/internal/config/warn"
	"github.com/ActiveMemory/ctx/internal/entity"
	errCli "github.com/ActiveMemory/ctx/internal/err/cli"
	logWarn "github.com/ActiveMemory/ctx/internal/log/warn"
	writeSetup "github.com/ActiveMemory/ctx/internal/write/setup"
)

// relay is the event-log + webhook relay leg, indirected through a
// package variable so tests can observe the call without a live
// webhook or an initialized context. Production binds it to
// [nudge.Relay].
var relay = nudge.Relay

// handle is [HandlerFor]'s closure body with the stdin source and the
// per-group [Config] injected for testability. Bare invocation prints
// help; an unknown verb emits the verbatim relay box (through the write
// layer; in Antigravity mode it is recorded, and the failed run queues
// it and leaves stdout empty), best-effort records the relay event when
// a session is present, suppresses cobra's help dump, and returns the
// unknown-subcommand error.
//
// Parameters:
//   - cmd: the group command (for output, --caller and SilenceUsage)
//   - args: leftover args; non-empty means an unknown subcommand
//   - stdin: hook-input source; the read is TTY-safe and
//     timeout-guarded
//   - cfg: the group's text keys and relay ref
//
// Returns:
//   - error: nil for a bare group invocation (help printed); otherwise
//     the unknown-subcommand error from [errCli.UnknownSubcommand].
func handle(
	cmd *cobra.Command, args []string, stdin *os.File, cfg Config,
) error {
	if len(args) == 0 {
		// Bare group (e.g. `ctx hook`): preserve help + exit 0.
		return cmd.Help()
	}
	verb := args[0]

	// Read stdin before writing: the hook input selects the output
	// protocol. The read is TTY-safe and timeout-guarded, so a manual
	// typo at a terminal yields no session without blocking.
	sid := coreCheck.ReadInput(cmd, stdin).SessionID
	if sid == "" {
		sid = cfgSession.IDUnknown
	}

	prefix := desc.Text(cfg.RelayPrefixKey)
	title := desc.Text(cfg.BoxTitleKey)
	body := fmt.Sprintf(desc.Text(cfg.BodyKey), verb)
	box := message.NudgeBox(prefix, title, body)
	writeSetup.Nudge(cmd, box)

	// Best-effort relay leg: only when a hook supplied a session on
	// stdin. A relay failure is logged, not returned: the box already
	// went out, and the user's real problem is the unknown verb.
	if sid != cfgSession.IDUnknown {
		msg := fmt.Sprintf(desc.Text(cfg.RelayMessageKey), verb)
		ref := entity.NewTemplateRef(cfg.HookName, cfg.Variant, nil)
		if relayErr := relay(msg, sid, ref); relayErr != nil {
			logWarn.Warn(warn.RelayUnknownSubcommand, relayErr)
		}
	}

	// Suppress cobra's help dump on error — that dump is the very
	// pollution this handler exists to kill.
	cmd.SilenceUsage = true
	return errCli.UnknownSubcommand(verb)
}
