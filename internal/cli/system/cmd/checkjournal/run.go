//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package checkjournal

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	coreCheck "github.com/ActiveMemory/ctx/internal/cli/system/core/check"
	coreJournal "github.com/ActiveMemory/ctx/internal/cli/system/core/journal"
	"github.com/ActiveMemory/ctx/internal/cli/system/core/message"
	"github.com/ActiveMemory/ctx/internal/cli/system/core/nudge"
	"github.com/ActiveMemory/ctx/internal/config/dir"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	"github.com/ActiveMemory/ctx/internal/config/env"
	"github.com/ActiveMemory/ctx/internal/config/file"
	"github.com/ActiveMemory/ctx/internal/config/hook"
	"github.com/ActiveMemory/ctx/internal/config/journal"
	internalIo "github.com/ActiveMemory/ctx/internal/io"
	"github.com/ActiveMemory/ctx/internal/journal/parser"
	"github.com/ActiveMemory/ctx/internal/notify"
	writeSetup "github.com/ActiveMemory/ctx/internal/write/setup"
)

// Run executes the check-journal hook logic.
//
// Checks for unimported sessions (Claude Code, Antigravity, Codex,
// Copilot Chat and Copilot CLI) and unenriched journal entries, then
// emits a journal reminder nudge if either is found. Stays silent when
// no session source exists. Throttled to once per day.
//
// Parameters:
//   - cmd: Cobra command for output
//   - stdin: standard input for hook JSON
//
// Returns:
//   - error: relay failure of the journal nudge; nil otherwise
func Run(cmd *cobra.Command, stdin *os.File) error {
	input, _, ctxDir, tmpDir, ok := coreCheck.FullPreamble(cmd, stdin)
	bailSilently := !ok
	if bailSilently {
		return nil
	}
	remindedFile := filepath.Join(tmpDir, journal.ThrottleID)
	claudeProjectsDir := filepath.Join(
		os.Getenv(env.Home), journal.ClaudeProjectsSubdir,
	)

	// Only remind once per day
	if coreCheck.DailyThrottled(remindedFile) {
		return nil
	}

	// Bail out if the journal directory or every session source is missing
	jDir := filepath.Join(ctxDir, dir.Journal)
	if _, statErr := os.Stat(jDir); os.IsNotExist(statErr) {
		return nil
	}
	// .jsonl session trees; Antigravity is counted per transcript.
	var sessionDirs []string
	if _, statErr := internalIo.SafeStat(
		claudeProjectsDir,
	); !os.IsNotExist(statErr) {
		sessionDirs = append(sessionDirs, claudeProjectsDir)
	}
	sessionDirs = append(sessionDirs, parser.CodexSessionDirs()...)
	sessionDirs = append(sessionDirs, parser.CopilotSessionDirs()...)
	sessionDirs = append(sessionDirs, parser.CopilotCLISessionDirs()...)
	if len(sessionDirs) == 0 && len(parser.AgySessionDirs()) == 0 {
		return nil
	}

	// Stage 1: Unimported sessions from every source
	newestJournal := coreJournal.NewestMtime(jDir, file.ExtMarkdown)
	unimported := coreJournal.CountNewerAgyTranscripts(newestJournal)
	for _, sessionDir := range sessionDirs {
		unimported += coreJournal.CountNewerFiles(
			sessionDir, file.ExtJSONL, newestJournal,
		)
	}

	// Stage 2: Unenriched entries
	unenriched := coreJournal.CountUnenriched(jDir)

	if unimported == 0 && unenriched == 0 {
		return nil
	}

	vars := map[string]any{
		journal.VarUnimportedCount: unimported,
		journal.VarUnenrichedCount: unenriched,
	}

	var variant, fallback string
	switch {
	case unimported > 0 && unenriched > 0:
		variant = hook.VariantBoth
		fallback = fmt.Sprintf(desc.Text(
			text.DescKeyCheckJournalFallbackBoth), unimported, unenriched,
		)
	case unimported > 0:
		variant = hook.VariantUnimported
		fallback = fmt.Sprintf(desc.Text(
			text.DescKeyCheckJournalFallbackUnimported), unimported,
		)
	default:
		variant = hook.VariantUnenriched
		fallback = fmt.Sprintf(desc.Text(
			text.DescKeyCheckJournalFallbackUnenriched), unenriched,
		)
	}

	content := message.Load(hook.CheckJournal, variant, vars, fallback)
	if content == "" {
		return nil
	}

	boxTitle := desc.Text(text.DescKeyCheckJournalBoxTitle)
	relayPrefix := desc.Text(text.DescKeyCheckJournalRelayPrefix)

	writeSetup.Nudge(cmd, message.NudgeBox(relayPrefix, boxTitle, content))

	ref := notify.NewTemplateRef(hook.CheckJournal, variant, vars)
	journalMsg := fmt.Sprintf(desc.Text(text.DescKeyRelayPrefixFormat),
		hook.CheckJournal, fmt.Sprintf(
			desc.Text(text.DescKeyCheckJournalRelayFormat),
			unimported, unenriched,
		))
	emitErr := nudge.EmitAndRelay(journalMsg, input.SessionID, ref)
	if emitErr != nil {
		return emitErr
	}

	internalIo.TouchFile(remindedFile)
	return nil
}
