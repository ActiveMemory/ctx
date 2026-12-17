//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package source

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	srcFmt "github.com/ActiveMemory/ctx/internal/cli/journal/core/source/format"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	"github.com/ActiveMemory/ctx/internal/config/flag"
	"github.com/ActiveMemory/ctx/internal/config/journal"
	"github.com/ActiveMemory/ctx/internal/config/time"
	"github.com/ActiveMemory/ctx/internal/config/token"
	"github.com/ActiveMemory/ctx/internal/entity"
	"github.com/ActiveMemory/ctx/internal/parse"
	writeRecall "github.com/ActiveMemory/ctx/internal/write/journal"
)

// runSelectiveShow handles --turns and --grep show modes for a session.
//
// Parameters:
//   - cmd: Cobra command for output stream
//   - session: Target session to inspect
//   - opts: Source command options
//
// Returns:
//   - error: Non-nil on invalid --turns (RunShow checks it first)
func runSelectiveShow(
	cmd *cobra.Command, session *entity.Session, opts Opts,
) error {
	total := len(session.Messages)
	start := 1
	end := total
	if opts.Turns != "" {
		var rangeErr error
		start, end, rangeErr = ParseTurnRange(opts.Turns, total)
		if rangeErr != nil {
			return rangeErr
		}
	}

	sid := session.ID
	if total == 0 || start > total {
		writeRecall.TurnRangePastEnd(cmd, sid, total, start)
		return nil
	}

	if opts.Grep != "" {
		renderGrepMatches(cmd, session, sid, start, end, opts)
		return nil
	}

	renderTurnSlice(cmd, session, sid, start, end, opts)
	return nil
}

// renderGrepMatches searches [start, end] for the --grep text and prints
// one line per matching turn, each with its own --turns window, then a
// follow-up --turns hint for the first match. The match listing is capped
// at opts.MaxChars characters (0 = unlimited); at least one match is
// always shown, and a cut listing ends with the number of matches left
// out and the command that lists the rest. That command names the
// session by its full ID, so it does not move to a newer session the way
// a rerun under an implicit --latest would, and it single-quotes the
// query for a POSIX shell.
//
// Parameters:
//   - cmd: Cobra command for output stream
//   - session: Target session
//   - sid: Full session ID for hints
//   - start: 1-based inclusive start turn
//   - end: 1-based inclusive end turn
//   - opts: Source command options
func renderGrepMatches(
	cmd *cobra.Command,
	session *entity.Session,
	sid string,
	start, end int,
	opts Opts,
) {
	searched := end - start + 1
	matches := MatchTurns(session.Messages, start, end, opts.Grep)
	if len(matches) == 0 {
		writeRecall.GrepMatchesEmpty(cmd, opts.Grep, sid, searched)
		return
	}
	total := len(session.Messages)
	flags := hintFlags(opts.AllProjects, opts.MaxChars)
	writeRecall.GrepMatchesHeader(cmd, sid, len(matches), searched)
	var out strings.Builder
	used := 0
	for i, m := range matches {
		winStart, winEnd := matchWindow(m.Turn, total)
		line := token.PrefixListDash + fmt.Sprintf(
			desc.Text(text.DescKeyWriteJournalSourceGrepLine),
			m.Turn, m.Role, m.Timestamp, winStart, winEnd, m.Snippet,
		) + token.NewlineLF
		used += utf8.RuneCountInString(line)
		if opts.MaxChars > 0 && i > 0 && used > opts.MaxChars {
			query := token.SingleQuote + strings.ReplaceAll(
				opts.Grep, token.SingleQuote, token.ShellEscapedSingleQuote,
			) + token.SingleQuote
			_, _ = fmt.Fprintf(
				&out,
				desc.Text(text.DescKeyWriteJournalSourceGrepTruncated),
				len(matches)-i, opts.MaxChars,
				sid, query, m.Turn, end, flags,
			)
			break
		}
		out.WriteString(line)
	}
	writeRecall.TextBlock(
		cmd, strings.TrimRight(out.String(), token.NewlineLF),
	)
	hintStart, hintEnd := matchWindow(matches[0].Turn, total)
	writeRecall.GrepMatchesHint(cmd, sid, hintStart, hintEnd, flags)
}

// matchWindow returns the --turns window suggested around a matching turn:
// one turn before it and two after, clamped to the session.
//
// Parameters:
//   - turn: 1-based matching turn
//   - total: Total turns in the session
//
// Returns:
//   - int: 1-based inclusive window start
//   - int: 1-based inclusive window end
func matchWindow(turn, total int) (int, int) {
	return max(1, turn-1), min(total, turn+2)
}

// renderTurnSlice formats and prints turns [start, end] subject to
// opts.MaxChars, along with top and bottom continuation banners.
//
// The budget counts characters (runes). Rendering stops on a turn
// boundary, so next: starts at the first turn not shown. Only a first
// turn larger than the whole budget is cut: its head and tail are kept
// and the middle is replaced by a marker that gives the turn's size and
// the command that prints it whole.
//
// Parameters:
//   - cmd: Cobra command for output stream
//   - session: Target session
//   - sid: Full session ID for hints
//   - start: 1-based inclusive start turn
//   - end: 1-based inclusive end turn
//   - opts: Source command options (MaxChars 0 = unlimited)
func renderTurnSlice(
	cmd *cobra.Command,
	session *entity.Session,
	sid string,
	start, end int,
	opts Opts,
) {
	total := len(session.Messages)
	windowSize := max(1, end-start+1)
	var out strings.Builder
	used := 0
	actualEnd := start - 1

	for idx := start - 1; idx < end && idx < total; idx++ {
		turnBlock := formatSingleTurn(idx+1, session.Messages[idx])
		n := utf8.RuneCountInString(turnBlock)
		if opts.MaxChars > 0 && used+n > opts.MaxChars {
			if used > 0 {
				break
			}
			marker := fmt.Sprintf(
				desc.Text(text.DescKeyWriteJournalSourceTruncatedChars),
				n, sid, idx+1, hintFlags(opts.AllProjects, 0),
			)
			out.WriteString(elideMiddle(turnBlock, opts.MaxChars, marker))
			actualEnd = idx + 1
			break
		}
		out.WriteString(turnBlock)
		used += n
		actualEnd = idx + 1
	}

	nextStart := 0
	nextEnd := 0
	if actualEnd < total {
		nextStart = actualEnd + 1
		nextEnd = min(total, nextStart+windowSize-1)
	}

	body := strings.TrimRight(out.String(), token.NewlineLF)
	chars := utf8.RuneCountInString(body)
	flags := hintFlags(opts.AllProjects, opts.MaxChars)
	writeRecall.SectionHeader(
		cmd, 2, desc.Text(text.DescKeyLabelSectionConversation),
	)
	writeRecall.TurnRangeBanner(
		cmd, sid, start, actualEnd, total, chars, nextStart, nextEnd, flags,
	)
	writeRecall.BlankLine(cmd)
	writeRecall.TextBlock(cmd, body)
	writeRecall.TurnRangeBanner(
		cmd, sid, start, actualEnd, total, chars, nextStart, nextEnd, flags,
	)
}

// elideMiddle keeps the first and last runes of s that fit in budget and
// puts marker in place of the middle, so the end of a long tool output
// (test summary, panic) stays visible.
//
// Parameters:
//   - s: Rendered turn longer than budget runes
//   - budget: Number of runes of s to keep
//   - marker: Text that replaces the omitted middle
//
// Returns:
//   - string: Head, marker, and tail of s
func elideMiddle(s string, budget int, marker string) string {
	r := []rune(s)
	head := budget / 2
	return string(r[:head]) + marker + string(r[len(r)-(budget-head):])
}

// hintFlags returns the flags a continuation command must repeat to
// select the same session with the same budget.
//
// Parameters:
//   - allProjects: Whether the session was looked up across projects
//   - maxChars: Character budget the command should use
//
// Returns:
//   - string: Space-prefixed flags, or "" when none are needed
func hintFlags(allProjects bool, maxChars int) string {
	var sb strings.Builder
	if allProjects {
		sb.WriteString(token.Space + flag.PrefixLong + flag.AllProjects)
	}
	if maxChars != journal.DefaultSelectiveMaxChars {
		sb.WriteString(token.Space + flag.PrefixLong + flag.MaxChars)
		sb.WriteString(token.Space + strconv.Itoa(maxChars))
	}
	return sb.String()
}

// formatSingleTurn renders a single message turn into Markdown text.
//
// Parameters:
//   - turnNum: 1-based turn index
//   - msg: Session message to format
//
// Returns:
//   - string: Rendered Markdown block for the turn
func formatSingleTurn(turnNum int, msg entity.Message) string {
	var sb strings.Builder
	nl := token.NewlineLF
	role := turnRoleLabel(msg)
	_, _ = fmt.Fprintf(
		&sb,
		desc.Text(text.DescKeyWriteJournalSourceConversationTurn),
		turnNum, role, msg.Timestamp.Format(time.Format),
	)
	sb.WriteString(nl)
	if msg.Text != "" {
		sb.WriteString(msg.Text + nl + nl)
	}
	for _, tu := range msg.ToolUses {
		_, _ = fmt.Fprintf(
			&sb,
			desc.Text(text.DescKeyWriteJournalSourceDetailString)+nl,
			desc.Text(text.DescKeyLabelInlineTool),
			srcFmt.ToolUse(tu),
		)
	}
	for _, tr := range msg.ToolResults {
		if tr.IsError {
			sb.WriteString(desc.Text(text.DescKeyLabelInlineError) + nl)
		}
		if tr.Content != "" {
			cleaned := parse.StripLineNumbers(tr.Content)
			_, _ = fmt.Fprintf(
				&sb,
				desc.Text(text.DescKeyWriteJournalSourceCodeBlock),
				cleaned,
			)
		}
	}
	if len(msg.ToolUses) > 0 || len(msg.ToolResults) > 0 {
		sb.WriteString(nl)
	}
	return sb.String()
}

// turnRoleLabel returns the localized display label for a message's role.
//
// Parameters:
//   - msg: Session message
//
// Returns:
//   - string: Role label ("User", "Assistant", or "Tool Output")
func turnRoleLabel(msg entity.Message) string {
	if msg.BelongsToAssistant() {
		return desc.Text(text.DescKeyLabelRoleAssistant)
	}
	if len(msg.ToolResults) > 0 && msg.Text == "" {
		return desc.Text(text.DescKeyLabelToolOutput)
	}
	return desc.Text(text.DescKeyLabelRoleUser)
}

// extractMatchSnippet extracts a single-line snippet of at most maxChars
// characters starting maxChars/2 characters before the match start. The
// window is measured from the match start only, so a long match (for
// example a long pasted query) is clipped, not printed whole.
//
// Parameters:
//   - textBody: Full text containing the match
//   - loc: Two-element byte index slice [start, end) from indexFold
//   - maxChars: Maximum snippet length in characters (runes)
//
// Returns:
//   - string: Single-line snippet with ellipses when clipped
func extractMatchSnippet(textBody string, loc []int, maxChars int) string {
	s := loc[0]
	for n := 0; s > 0 && n < maxChars/2; n++ {
		_, size := utf8.DecodeLastRuneInString(textBody[:s])
		s -= size
	}
	e := s
	for n := 0; e < len(textBody) && n < maxChars; n++ {
		_, size := utf8.DecodeRuneInString(textBody[e:])
		e += size
	}
	raw := strings.NewReplacer(
		token.NewlineCRLF, token.Space,
		string(token.NewlineCRLF[0]), token.Space,
		token.NewlineLF, token.Space,
	).Replace(textBody[s:e])
	raw = strings.TrimSpace(raw)
	if s > 0 {
		raw = token.Ellipsis + raw
	}
	if e < len(textBody) {
		raw += token.Ellipsis
	}
	return raw
}
