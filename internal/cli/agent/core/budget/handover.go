//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package budget

import (
	"cmp"
	"slices"
	"strings"
	"unicode"

	cfgAgent "github.com/ActiveMemory/ctx/internal/config/agent"
	cfgHandover "github.com/ActiveMemory/ctx/internal/config/handover"
	"github.com/ActiveMemory/ctx/internal/config/regex"
	"github.com/ActiveMemory/ctx/internal/config/token"
	cfgWarn "github.com/ActiveMemory/ctx/internal/config/warn"
	ctxToken "github.com/ActiveMemory/ctx/internal/context/token"
	logWarn "github.com/ActiveMemory/ctx/internal/log/warn"
	"github.com/ActiveMemory/ctx/internal/parse"
)

// balanceFences closes every code fence body leaves open.
//
// ctx handover write closes a fence a field leaves open, so this
// matters for an older or hand-edited file. A fence (read as
// parse.FenceAfter reads it) that closedLater finds no closer for
// ends before the first of ctx's own headings inside it (an exact
// line in cfgHandover.Sections), so a pasted log left open does not
// hide the sections after it. A fence still open at the end is
// closed there. A fence closed later, such as a quoted brief, stays
// code, ctx's headings in it included.
//
// Parameters:
//   - body: Handover markdown body with LF line endings
//
// Returns:
//   - string: body with a closing line for each fence it left open
func balanceFences(body string) string {
	lines := strings.Split(body, token.NewlineLF)
	out := make([]string, 0, len(lines))
	open := ""
	for i, line := range lines {
		open = parse.FenceAfter(open, line)
		if open != "" && slices.Contains(cfgHandover.Sections, line) &&
			!closedLater(open, lines[i+1:]) {
			out = append(out, open, "")
			open = ""
		}
		out = append(out, line)
	}
	if open != "" {
		out = append(out, open)
	}
	return strings.Join(out, token.NewlineLF)
}

// closedLater reports whether a line in rest closes the fence open.
//
// A line that opens a fence of its own and cannot close open, such
// as "```sh", shows the writer took open for closed: it pairs with
// the next closer, which then does not count. A bare closing line
// still counts, so a block opened by a bare fence line after an
// unclosed one reads as its closer.
//
// Parameters:
//   - open: Fence open before rest
//   - rest: Lines that follow
//
// Returns:
//   - bool: True when a line in rest closes open
func closedLater(open string, rest []string) bool {
	inner := ""
	for _, line := range rest {
		if inner != "" {
			inner = parse.FenceAfter(inner, line)
			continue
		}
		if parse.FenceAfter(open, line) == "" {
			return true
		}
		if !regex.CodeFenceCloser.MatchString(line) {
			inner = parse.FenceAfter("", line)
		}
	}
	return false
}

// splitSections splits a handover body at its level-two headings.
//
// Each section starts with its heading line. Text before the first
// heading forms a section of its own. A heading line inside a code
// fence (read as parse.FenceAfter reads it) is code and starts no
// section.
//
// Parameters:
//   - body: Trimmed handover markdown body from balanceFences
//
// Returns:
//   - []string: Trimmed sections in document order
func splitSections(body string) []string {
	lines := strings.Split(body, token.NewlineLF)
	var sections []string
	start, open := 0, ""
	for i, line := range lines {
		open = parse.FenceAfter(open, line)
		if i == 0 || open != "" ||
			!strings.HasPrefix(line, token.HeadingLevelTwoStart) {
			continue
		}
		sections = append(sections, strings.TrimSpace(
			strings.Join(lines[start:i], token.NewlineLF),
		))
		start = i
	}
	return append(sections, strings.TrimSpace(
		strings.Join(lines[start:], token.NewlineLF),
	))
}

// shareSections splits avail tokens among handover sections.
//
// Text before the first heading (such as a source line) ranks above
// every execution-brief section. These share avail by max-min fair
// share, after the lowest-priority ones are dropped until each one
// left can get its whole size or at least the minimum share. Other
// sections get what is left over, in document order. Every share
// includes the separator that follows its section.
//
// Parameters:
//   - sections: Sections from splitSections
//   - avail: Tokens available to all sections
//
// Returns:
//   - []int: Token share per section; 0 drops the section
func shareSections(sections []string, avail int) []int {
	sep := ctxToken.EstimateString(token.DoubleNewline)
	minShare := cfgAgent.HandoverSectionMinTokens + sep
	need := make([]int, len(sections))
	for i, s := range sections {
		need[i] = ctxToken.EstimateString(s) + sep
	}
	var brief []int
	if !strings.HasPrefix(sections[0], token.HeadingLevelTwoStart) {
		brief = append(brief, 0)
	}
	for _, h := range cfgHandover.BriefSections {
		i := slices.IndexFunc(sections, func(s string) bool {
			head, _, _ := strings.Cut(s, token.NewlineLF)
			return head == h
		})
		if i >= 0 {
			brief = append(brief, i)
		}
	}
	for len(brief) > 1 {
		floor := 0
		for _, i := range brief {
			floor += min(need[i], minShare)
		}
		if floor <= avail {
			break
		}
		brief = brief[:len(brief)-1]
	}

	alloc := make([]int, len(sections))
	order := slices.Clone(brief)
	slices.SortStableFunc(order, func(a, b int) int {
		return cmp.Compare(need[a], need[b])
	})
	for k, i := range order {
		alloc[i] = max(0, min(need[i], avail/(len(order)-k)))
		avail -= alloc[i]
	}
	for i := range sections {
		if slices.Contains(brief, i) {
			continue
		}
		if a := min(need[i], avail); a == need[i] || a >= minShare {
			alloc[i] = a
			avail -= a
		}
	}
	return alloc
}

// cutSection fits one handover section into budget tokens.
//
// A section that does not fit keeps its heading line; its text is cut
// at the last whitespace that fits and ends as cutTail ends it. A cut
// that would leave less than the minimum share drops the section.
//
// Parameters:
//   - section: Section from splitSections
//   - budget: Tokens available to the section
//
// Returns:
//   - string: Whole or cut section, or empty string when dropped
func cutSection(section string, budget int) string {
	if ctxToken.EstimateString(section) <= budget {
		return section
	}
	if budget < cfgAgent.HandoverSectionMinTokens {
		return ""
	}
	head, body := "", section
	if strings.HasPrefix(section, token.HeadingLevelTwoStart) {
		line, rest, _ := strings.Cut(section, token.NewlineLF)
		head, body = line+token.DoubleNewline, strings.TrimSpace(rest)
	}
	room := budget*token.CharsPerToken - len(head) -
		len(token.Ellipsis)
	if room <= 0 {
		return ""
	}
	if len(body) <= room {
		return head + body
	}
	for reserve := 0; ; {
		cut := strings.ToValidUTF8(body[:max(room-reserve, 0)], "")
		if i := strings.LastIndexFunc(cut, unicode.IsSpace); i > 0 {
			cut = cut[:i]
		}
		cut = strings.TrimRightFunc(cut, unicode.IsSpace)
		tail := cutTail(cut)
		if extra := len(tail) - len(token.Ellipsis); extra > reserve {
			reserve = extra
			continue
		}
		return head + cut + tail
	}
}

// cutTail returns the text that ends a cut: the ellipsis, on a line
// of its own after a line that opens or closes a code fence, then a
// line that closes the fence the cut leaves open. The ellipsis line
// is indented as that fence is: in a list item an unindented line
// ends the item and its fence, and the closing line would then open
// a new one. Fences are read as parse.FenceAfter reads them.
//
// Parameters:
//   - cut: Section text cut at a word boundary
//
// Returns:
//   - string: Ellipsis with any line break and closing fence
func cutTail(cut string) string {
	tail, open, fenceLine := token.Ellipsis, "", false
	for _, line := range strings.Split(cut, token.NewlineLF) {
		next := parse.FenceAfter(open, line)
		open, fenceLine = next, next != open
	}
	if fenceLine {
		run := strings.TrimLeft(open, token.Space)
		tail = token.NewlineLF + open[:len(open)-len(run)] + tail
	}
	if open != "" {
		tail += token.NewlineLF + open
	}
	return tail
}

// warnHandoverSqueezed warns on stderr when a loaded handover was
// supplied to packet assembly but could not fit in the remaining
// token budget (either after Tier 1 or inside [FitHandover]).
//
// Parameters:
//   - handoverBody: Loaded handover body passed to packet assembly
//   - fitted: Handover body kept in the assembled packet
//   - tokenBudget: Total packet token budget
func warnHandoverSqueezed(
	handoverBody, fitted string, tokenBudget int,
) {
	if strings.TrimSpace(handoverBody) != "" && fitted == "" {
		logWarn.Warn(cfgWarn.HandoverBudgetSqueezed, tokenBudget)
	}
}
