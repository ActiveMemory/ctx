//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package checkreminder

import (
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	remindStore "github.com/ActiveMemory/ctx/internal/cli/remind/core/store"
	coreCheck "github.com/ActiveMemory/ctx/internal/cli/system/core/check"
	"github.com/ActiveMemory/ctx/internal/cli/system/core/nudge"
	coreProv "github.com/ActiveMemory/ctx/internal/cli/system/core/provenance"
	coreSession "github.com/ActiveMemory/ctx/internal/cli/system/core/session"
	"github.com/ActiveMemory/ctx/internal/cli/system/core/state"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	"github.com/ActiveMemory/ctx/internal/config/hook"
	"github.com/ActiveMemory/ctx/internal/config/reminder"
	cfgTime "github.com/ActiveMemory/ctx/internal/config/time"
	"github.com/ActiveMemory/ctx/internal/config/token"
	"github.com/ActiveMemory/ctx/internal/config/warn"
	logWarn "github.com/ActiveMemory/ctx/internal/log/warn"
)

// Run executes the check-reminders hook logic.
//
// Reads hook input from stdin, loads pending reminders, filters to those
// that are due today or earlier, then emits a relay box with provenance
// (session, branch, commit) and the reminder list. Provenance is
// emitted even when no reminders are due; in Antigravity mode only in
// an initialized project, on the first call of a turn
// (session.AgyTurnStart). Non-fatal on all errors.
//
// Parameters:
//   - cmd: Cobra command for output
//   - stdin: standard input for hook JSON
//
// Returns:
//   - error: Always nil (hook errors are non-fatal)
func Run(cmd *cobra.Command, stdin *os.File) error {
	input, sessionID, paused := coreCheck.Preamble(cmd, stdin)

	initialized, initErr := state.Initialized()
	if initErr != nil {
		logWarn.Warn(warn.StateInitializedProbe, initErr)
	}
	// The Antigravity plugin's hooks run in every workspace, and the
	// per-turn gate needs .context/state/: outside a ctx project the
	// hook prints nothing.
	if coreSession.Agy() && !initialized {
		return nil
	}
	if !coreSession.AgyTurnStart(
		hook.CheckReminder, sessionID, input.InvocationNum,
	) {
		return nil
	}

	// Provenance prints first, regardless of paused state (and,
	// outside Antigravity mode, of initialized state).
	coreProv.Emit(cmd, input.SessionID)

	if !initialized || paused {
		return nil
	}

	reminders, readErr := remindStore.Read()
	if readErr != nil || len(reminders) == 0 {
		return nil
	}

	today := time.Now().Format(cfgTime.DateFormat)
	var due []remindStore.Reminder
	for _, r := range reminders {
		if r.After == nil || *r.After <= today {
			due = append(due, r)
		}
	}

	if len(due) == 0 {
		return nil
	}

	var reminderList string
	for _, r := range due {
		reminderList += fmt.Sprintf(
			desc.Text(text.DescKeyCheckReminderItemFormat)+
				token.NewlineLF,
			r.ID, r.Message,
		)
	}

	fallback := reminderList +
		token.NewlineLF +
		desc.Text(text.DescKeyCheckReminderDismissHint) +
		token.NewlineLF +
		desc.Text(text.DescKeyCheckReminderDismissAllHint)
	vars := map[string]any{reminder.VarList: reminderList}
	relayMsg := fmt.Sprintf(
		desc.Text(text.DescKeyCheckReminderNudgeFormat),
		len(due),
	)
	return nudge.LoadAndEmit(cmd,
		hook.CheckReminder, hook.VariantReminders,
		vars, fallback,
		desc.Text(text.DescKeyCheckReminderRelayPrefix),
		desc.Text(text.DescKeyCheckReminderBoxTitle),
		relayMsg, input.SessionID, "",
	)
}
