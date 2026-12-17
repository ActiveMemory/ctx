//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package budget

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	cfgHandover "github.com/ActiveMemory/ctx/internal/config/handover"
	"github.com/ActiveMemory/ctx/internal/config/token"
	ctxToken "github.com/ActiveMemory/ctx/internal/context/token"
	"github.com/ActiveMemory/ctx/internal/entity"
	"github.com/ActiveMemory/ctx/internal/parse"
)

// srcLine is the source line ctx agent puts before the brief.
const srcLine = "Source: .context/handovers/20261208T090000Z-resume.md " +
	"(generated 2026-12-08T09:00:00Z, branch main, commit abc1234; " +
	"HEAD is now def5678)"

// longText is section text far over any small handover cap.
var longText = strings.Repeat("alpha beta gamma ", 200)

// briefOf joins the five execution-brief sections in written order.
func briefOf(summary, facts, verified, dead, next string) string {
	return strings.Join([]string{
		cfgHandover.SectionSummary, summary,
		cfgHandover.SectionFacts, facts,
		cfgHandover.SectionVerified, verified,
		cfgHandover.SectionDeadEnds, dead,
		cfgHandover.SectionNext, next,
	}, "\n\n")
}

// fencedLog is verification text holding a long fenced test log.
var fencedLog = "Ran the package tests:\n\n```text\n" +
	strings.Repeat("ok  github.com/ActiveMemory/ctx/internal/x 0.1s\n", 200) +
	"```\n\nAll green."

// fencedFacts holds a "## " line inside a code fence.
const fencedFacts = "```sh\nmake build\n## step two\nmake test\n```"

// inlineSpan opens a line with an inline code span, which opens no
// code fence under CommonMark.
const inlineSpan = "```make test``` passed"

// unclosedLog is verification text whose fenced log is never closed.
var unclosedLog = "Ran the package tests:\n\n```text\n" +
	strings.Repeat("ok  github.com/ActiveMemory/ctx/internal/x 0.1s\n", 200)

// shortUnclosed is verification text with a short fence never closed.
const shortUnclosed = "Ran:\n\n```text\nok x 0.1s"

// quotedNext quotes an older brief's Next session in a closed fence.
var quotedNext = "Old brief, quoted:\n\n```markdown\n" +
	cfgHandover.SectionNext + "\n\nOLD-NEXT " + longText + "\n```"

// quotedPRBody quotes a pull request body that starts with one of
// ctx's headings, in a closed fence.
var quotedPRBody = "Opened the PR with this body:\n\n```markdown\n" +
	cfgHandover.SectionSummary + "\n\nFixes the fence reader.\n\n" +
	"## Test plan\n\n- go test\n```\n\nCI green. " + longText

// listFences are verification texts whose fenced block sits in a
// list item, its opener on the marker line.
var listFences = []string{
	"- ```sh\n  make test\n  ```",
	"  - ```sh\n    make test\n    ```",
	"10. ~~~\n    make test\n    ~~~",
	"-\t```sh\n\tmake test\n\t```",
	"- ```sh\n\tmake test\n\t```",
}

// fencedNext is a Next session holding a closed fenced command block.
const fencedNext = "NEXT-MARKER run:\n\n```bash\nmake lint\n```"

// checkFit fails when got is over budget or not valid UTF-8.
func checkFit(t *testing.T, got string, budget int) {
	t.Helper()
	if n := ctxToken.EstimateString(got); n > budget {
		t.Fatalf("estimate %d over budget %d:\n%s", n, budget, got)
	}
	if !utf8.ValidString(got) {
		t.Fatalf("invalid UTF-8: %q", got)
	}
}

// fenceLeak returns the code fence s leaves open at its end, read
// as CommonMark reads it, or "" when none.
func fenceLeak(s string) string {
	open := ""
	for _, line := range strings.Split(s, "\n") {
		open = parse.FenceAfter(open, line)
	}
	return open
}

// checkFences fails when got leaves a code fence open or keeps the
// handover's priority sections from nesting under the packet heading.
func checkFences(t *testing.T, got string) {
	t.Helper()
	if f := fenceLeak(got); f != "" {
		t.Fatalf("fence %q left open:\n%s", f, got)
	}
	nested := nestHeadings(got)
	for _, h := range []string{
		cfgHandover.SectionDeadEnds, cfgHandover.SectionNext,
	} {
		if !strings.Contains(nested, "#"+h) {
			t.Errorf("want %q nested in:\n%s", h, nested)
		}
	}
}

func TestFitHandover_FactsOverflowKeepsNextAndDeadEnds(t *testing.T) {
	body := briefOf(
		"Implemented section-aware fitting for the latest handover.",
		strings.Repeat("internal/x/y.go:12 returns ErrFoo when bar is nil; ", 60),
		"go test ./internal/cli/agent/... passed after the change.",
		"DEADEND-MARKER: line-based truncation drops later sections.",
		"NEXT-MARKER: run make lint and open the PR.",
	)
	got := AssemblePacket(&entity.Context{}, 4000, nil, "", nil, body).Handover
	checkFit(t, got, 600)
	for _, want := range []string{
		cfgHandover.SectionSummary, cfgHandover.SectionFacts,
		cfgHandover.SectionVerified, cfgHandover.SectionDeadEnds,
		cfgHandover.SectionNext, "DEADEND-MARKER", "NEXT-MARKER",
		desc.Text(text.DescKeyAgentHandoverTruncated),
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	_, rest, _ := strings.Cut(got, cfgHandover.SectionFacts)
	facts, _, _ := strings.Cut(rest, cfgHandover.SectionVerified)
	if !strings.HasSuffix(strings.TrimSpace(facts), token.Ellipsis) {
		t.Errorf("want Established facts cut with an ellipsis:\n%s", got)
	}
}

func TestFitHandover_LegacyLongSummaryKeepsNext(t *testing.T) {
	body := cfgHandover.SectionSummary + "\n\n" +
		strings.Repeat("word ", 700) + "\n\n" +
		cfgHandover.SectionNext + "\n\nNEXT-MARKER do X"
	got := FitHandover(body, 600)
	checkFit(t, got, 600)
	if !strings.Contains(got, "NEXT-MARKER do X") ||
		!strings.Contains(got, "word...") {
		t.Errorf("want whole Next and a cut Summary:\n%s", got)
	}
}

func TestFitHandover_CutsInsideOversizedSection(t *testing.T) {
	got := FitHandover(
		cfgHandover.SectionNext+"\n\n"+strings.Repeat("y", 3000), 600,
	)
	checkFit(t, got, 600)
	if !strings.HasPrefix(got, cfgHandover.SectionNext+"\n\nyyyy") ||
		!strings.Contains(got, "y...") {
		t.Errorf("want Next cut inside its text:\n%s", got)
	}
}

func TestFitHandover_MultibyteCutStaysValidUTF8(t *testing.T) {
	body := briefOf("s", strings.Repeat("日本語", 900), "v", "d", "n")
	checkFit(t, FitHandover(body, 300), 300)
}

func TestFitHandover_TinyBudgetDropsLowPriorityFirst(t *testing.T) {
	got := FitHandover(briefOf(
		longText, longText, longText, "DEAD "+longText, "NEXT "+longText,
	), 90)
	checkFit(t, got, 90)
	if !strings.Contains(got, cfgHandover.SectionNext) ||
		!strings.Contains(got, cfgHandover.SectionDeadEnds) ||
		strings.Contains(got, cfgHandover.SectionVerified) {
		t.Errorf("want Next and Dead ends kept, Verified dropped:\n%s", got)
	}
}

func TestFitHandover_OptionalSectionsTakeLeftovers(t *testing.T) {
	body := briefOf("s", "f", "v", "d", "n") + "\n\n" +
		cfgHandover.SectionHighlights + "\n\n" + longText
	got := FitHandover(body, 200)
	checkFit(t, got, 200)
	if !strings.Contains(got, cfgHandover.SectionNext+"\n\nn") {
		t.Errorf("want the brief sections whole:\n%s", got)
	}
}

func TestFitHandover_LeadingTextKeptFirst(t *testing.T) {
	got := FitHandover(srcLine+"\n\n"+briefOf(
		longText, longText, longText, "DEAD "+longText, "NEXT "+longText,
	), 90)
	checkFit(t, got, 90)
	if !strings.HasPrefix(got, srcLine) {
		t.Errorf("want the source line first:\n%s", got)
	}
}

func TestFitHandover_CutInsideFenceClosesIt(t *testing.T) {
	got := FitHandover(briefOf("s", "f", fencedLog, "DEAD", "NEXT"), 600)
	checkFit(t, got, 600)
	checkFences(t, got)
	if !strings.Contains(got, "...\n```") {
		t.Errorf("want the log cut and its fence closed:\n%s", got)
	}
}

func TestFitHandover_HeadingInsideFenceIsCode(t *testing.T) {
	body := briefOf(longText, fencedFacts, longText, "DEAD", "NEXT")
	if n := len(splitSections(body)); n != 5 {
		t.Fatalf("got %d sections, want 5", n)
	}
	got := FitHandover(body, 150)
	checkFit(t, got, 150)
	checkFences(t, got)
}

func TestFitHandover_InlineSpanOpensNoFence(t *testing.T) {
	body := briefOf(longText, "f", inlineSpan+"\n\n"+longText,
		"DEAD-MARKER", "NEXT-MARKER")
	if n := len(splitSections(body)); n != 5 {
		t.Fatalf("got %d sections, want 5", n)
	}
	got := FitHandover(body, 150)
	checkFit(t, got, 150)
	checkFences(t, got)
	for _, want := range []string{inlineSpan, "DEAD-MARKER", "NEXT-MARKER"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
}

func TestFitHandover_UnclosedFenceEndsAtCtxHeading(t *testing.T) {
	body := briefOf(longText, "f", unclosedLog, "DEAD-MARKER", "NEXT-MARKER")
	if n := len(splitSections(balanceFences(body))); n != 5 {
		t.Fatalf("got %d sections, want 5", n)
	}
	got := FitHandover(body, 150)
	checkFit(t, got, 150)
	checkFences(t, got)
	for _, want := range []string{"DEAD-MARKER", "NEXT-MARKER"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
}

func TestFitHandover_UnclosedFenceClosedAtAnyBudget(t *testing.T) {
	short := briefOf(longText, "f", shortUnclosed, "DEAD", "NEXT")
	for _, budget := range []int{150, 5000} {
		got := FitHandover(short, budget)
		checkFit(t, got, budget)
		checkFences(t, got)
	}
	long := briefOf(longText, "f", unclosedLog, "DEAD", "NEXT")
	checkFences(t, FitHandover(long, 5000))
}

func TestSplitSections_QuotedCtxHeadingIsCode(t *testing.T) {
	quoted := "```markdown\n" + cfgHandover.SectionNext + "\n\nold\n```"
	got := splitSections(briefOf("s", quoted, "v", "d", "n"))
	if len(got) != 5 || !strings.Contains(got[1], cfgHandover.SectionNext) {
		t.Fatalf("want the quoted heading kept in section 2 of 5: %q", got)
	}
}

func TestFitHandover_QuotedNextKeepsRealNext(t *testing.T) {
	body := briefOf(longText, quotedNext, longText, "DEAD", "REAL-NEXT")
	for _, budget := range []int{150, 300, 600, 1200} {
		got := FitHandover(body, budget)
		checkFit(t, got, budget)
		checkFences(t, got)
		if !strings.Contains(got, cfgHandover.SectionNext+"\n\nREAL-NEXT") {
			t.Errorf("budget %d: want the real Next session:\n%s",
				budget, got)
		}
	}
}

func TestFitHandover_QuotedPRBodyStaysCode(t *testing.T) {
	body := briefOf(longText, "f", quotedPRBody, "DEAD", "NEXT")
	for _, budget := range []int{600, 1200} {
		got := FitHandover(body, budget)
		checkFit(t, got, budget)
		checkFences(t, got)
		if !strings.Contains(got, "Fixes the fence reader.") {
			t.Errorf("budget %d: want the quote kept:\n%s", budget, got)
		}
	}
}

func TestBalanceFences(t *testing.T) {
	next := cfgHandover.SectionNext
	quote := "```md\n" + next + "\n```"
	tests := []struct{ name, in, want string }{
		{"no fence", "a\n\n" + next + "\n\nb", "a\n\n" + next + "\n\nb"},
		{"closed quote", quote, quote},
		{
			"unclosed before heading",
			"```text\nlog\n\n" + next + "\n\nn",
			"```text\nlog\n\n```\n\n" + next + "\n\nn",
		},
		{"unclosed at end", "~~~~ sh\nlog", "~~~~ sh\nlog\n~~~~"},
		{"other heading is code", "```\n## Custom", "```\n## Custom\n```"},
		{
			"closed quote, then unclosed log",
			quote + "\n\n```text\nlog\n\n" + next,
			quote + "\n\n```text\nlog\n\n```\n\n" + next,
		},
		{"two closed quotes", quote + "\n\n" + quote, quote + "\n\n" + quote},
		{
			"unclosed, then a fenced block",
			"```text\nlog\n\n" + next + "\n\n```sh\nx\n```",
			"```text\nlog\n\n```\n\n" + next + "\n\n```sh\nx\n```",
		},
		{
			"list item fence",
			listFences[0] + "\n\n" + next,
			listFences[0] + "\n\n" + next,
		},
	}
	for _, tt := range tests {
		if got := balanceFences(tt.in); got != tt.want {
			t.Errorf("%s: got %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestFitHandover_ListItemFenceStaysClosed(t *testing.T) {
	for _, v := range listFences {
		body := briefOf("s", "f", v, "DEAD", "NEXT")
		if got := FitHandover(body, 5000); got != body {
			t.Errorf("%q: want the body unchanged, got:\n%s", v, got)
		}
		if n := len(splitSections(body)); n != 5 {
			t.Errorf("%q: got %d sections, want 5", v, n)
		}
	}
}

func TestFitHandover_UnclosedLogThenFencedBlock(t *testing.T) {
	for _, log := range []string{shortUnclosed, unclosedLog} {
		body := briefOf(longText, "f", log, "DEAD-MARKER", fencedNext)
		if n := len(splitSections(balanceFences(body))); n != 5 {
			t.Fatalf("got %d sections, want 5", n)
		}
		for _, budget := range []int{150, 600, 1200, 5000} {
			got := FitHandover(body, budget)
			checkFit(t, got, budget)
			checkFences(t, got)
			for _, want := range []string{"DEAD-MARKER", "NEXT-MARKER"} {
				if !strings.Contains(got, want) {
					t.Errorf("budget %d: missing %q in:\n%s",
						budget, want, got)
				}
			}
		}
	}
}

func TestFitHandover_CRLFReadsLikeLF(t *testing.T) {
	body := briefOf(longText, "f", unclosedLog, "DEAD-MARKER", "NEXT-MARKER")
	crlf := strings.ReplaceAll(body, "\n", "\r\n")
	for _, budget := range []int{90, 150, 600, 5000} {
		got, want := FitHandover(crlf, budget), FitHandover(body, budget)
		if got != want {
			t.Errorf("budget %d: got\n%q\nwant\n%q", budget, got, want)
		}
	}
}

func TestCutSection_KeepsFenceLinesWhole(t *testing.T) {
	head := cfgHandover.SectionVerified + "\n\n"
	x := strings.Repeat("x", 300)
	tests := []struct{ name, body, want string }{
		{"inside", "```\ncode " + x, "```\ncode...\n```"},
		{"opener", "Log:\n\n```text\n" + x, "Log:\n\n```text\n...\n```"},
		{"closer", "```\ncode\n```\n\n" + x, "```\ncode\n```\n..."},
		{"tilde", "~~~~\ncode " + x, "~~~~\ncode...\n~~~~"},
		{"inline span", inlineSpan + "\n" + x, inlineSpan + "..."},
		{"backtick info", "``` a`b " + x, "``` a`b..."},
		{"short closer", "````\n```\ncode " + x, "````\n```\ncode...\n````"},
		{"other closer", "~~~\n```\ncode " + x, "~~~\n```\ncode...\n~~~"},
		{"indent 3", "Log:\n   ```\ncode " + x, "Log:\n   ```\ncode...\n```"},
		{"indent 4", "Log:\n    ```\ncode " + x, "Log:\n    ```\ncode..."},
		{"item opener", "Ran:\n\n- ```text\n  " + x,
			"Ran:\n\n- ```text\n  ...\n  ```"},
	}
	for _, tt := range tests {
		if got := cutSection(head+tt.body, 32); got != head+tt.want {
			t.Errorf("%s: got %q, want %q", tt.name, got, head+tt.want)
		}
	}
}

func TestFitHandover_NeverExceedsBudget(t *testing.T) {
	all := briefOf(longText, longText, longText, longText, longText)
	bodies := []string{
		briefOf("s", strings.Repeat("日本語", 900), "v", "d", "n"),
		briefOf(longText, "f", longText, "d", "n"),
		briefOf("", "", "", "", ""),
		"# Title\n\n" + longText + "\n\n## Custom\n\n" + longText,
		cfgHandover.SectionNext + "\n\n\n\n\n\n\n\nshort",
		srcLine + "\n\n" + all,
		longText + "\n\n" + all,
		briefOf(longText, fencedFacts, fencedLog, "d", "n"),
		briefOf("s", "~~~~\n"+longText+"\n~~~~", fencedLog, "d", "n"),
		briefOf(longText, "f", inlineSpan+"\n\n"+longText, "d", "n"),
		briefOf(longText, "f", unclosedLog, "d", "n"),
		briefOf(longText, "f", shortUnclosed, "d", "n"),
		briefOf(longText, quotedNext, quotedPRBody, "d", "n"),
		briefOf(longText, "f", unclosedLog, "d", fencedNext),
		briefOf(longText, listFences[1], longText, "d", "n"),
		briefOf("s", "f", "Ran:\n\n- ```text\n  "+
			strings.Repeat("x", 6000)+"\n  ```", "d", "n"),
	}
	for bi, b := range bodies {
		for budget := 0; budget <= 1500; budget++ {
			got := FitHandover(b, budget)
			if n := ctxToken.EstimateString(got); n > budget {
				t.Fatalf("body %d budget %d: estimate %d", bi, budget, n)
			}
			if !utf8.ValidString(got) {
				t.Fatalf("body %d budget %d: invalid UTF-8", bi, budget)
			}
			if fenceLeak(got) != "" {
				t.Fatalf("body %d budget %d: open fence:\n%s", bi, budget, got)
			}
		}
	}
}
