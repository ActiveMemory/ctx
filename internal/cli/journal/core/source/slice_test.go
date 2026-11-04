//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package source

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/config/journal"
	"github.com/ActiveMemory/ctx/internal/config/token"
	"github.com/ActiveMemory/ctx/internal/entity"
)

func TestParseTurnRange(t *testing.T) {
	tests := []struct {
		name      string
		spec      string
		total     int
		wantStart int
		wantEnd   int
		wantErr   bool
	}{
		{
			name:      "valid range",
			spec:      "2:5",
			total:     10,
			wantStart: 2,
			wantEnd:   5,
		},
		{
			name:      "single turn shorthand",
			spec:      "7",
			total:     10,
			wantStart: 7,
			wantEnd:   7,
		},
		{
			name:      "clamps end to totalTurns",
			spec:      "8:25",
			total:     10,
			wantStart: 8,
			wantEnd:   10,
		},
		{
			name:    "rejects zero start",
			spec:    "0:5",
			total:   10,
			wantErr: true,
		},
		{
			name:    "rejects inverted range",
			spec:    "8:3",
			total:   10,
			wantErr: true,
		},
		{
			name:    "rejects non-numeric",
			spec:    "abc:def",
			total:   10,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotStart, gotEnd, err := ParseTurnRange(tt.spec, tt.total)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ParseTurnRange(%q) error = %v, wantErr %v",
					tt.spec, err, tt.wantErr)
			}
			if !tt.wantErr {
				if gotStart != tt.wantStart || gotEnd != tt.wantEnd {
					t.Errorf("ParseTurnRange(%q) = (%d, %d), want (%d, %d)",
						tt.spec, gotStart, gotEnd, tt.wantStart, tt.wantEnd)
				}
			}
		})
	}
}

func TestMatchTurns_AndSelectiveRender(t *testing.T) {
	ts := time.Date(2026, 11, 4, 14, 22, 10, 0, time.UTC)
	msgs := []entity.Message{
		{
			Role:      "user",
			Timestamp: ts,
			Text:      "Investigate pad test failure",
		},
		{
			Role:      "user",
			Timestamp: ts.Add(5 * time.Second),
			ToolResults: []entity.ToolResult{
				{
					Content: "1→FAIL internal/cli/pad: cipher: message authentication failed",
					IsError: true,
				},
			},
		},
		{
			Role:      "assistant",
			Timestamp: ts.Add(10 * time.Second),
			Text:      "The pad test overwrote the user key.",
		},
	}

	matches := MatchTurns(msgs, 1, 3, "cipher: message")
	if len(matches) != 1 {
		t.Fatalf("MatchTurns() returned %d matches, want 1", len(matches))
	}
	if matches[0].Turn != 2 {
		t.Errorf("match turn = %d, want 2", matches[0].Turn)
	}
	if !strings.Contains(matches[0].Snippet, "cipher: message authentication") {
		t.Errorf("unexpected snippet %q", matches[0].Snippet)
	}

	// Verify bounded rendering and next: continuation banner.
	sess := &entity.Session{
		ID:       "96765858-aaaa-bbbb",
		Slug:     "pad-debug",
		Messages: msgs,
	}
	var out bytes.Buffer
	cmd := &cobra.Command{}
	cmd.SetOut(&out)

	if err := runSelectiveShow(cmd, sess, Opts{
		Turns:    "1:2",
		MaxChars: 6000,
	}); err != nil {
		t.Fatalf("runSelectiveShow() error = %v", err)
	}
	rendered := out.String()
	if !strings.Contains(rendered, "next: ctx journal source --show 96765858-aaaa-bbbb --turns 3:3") {
		t.Errorf("expected next continuation command in:\n%s", rendered)
	}

	out.Reset()
	if err := runSelectiveShow(cmd, sess, Opts{
		Grep:     "cipher",
		MaxChars: 6000,
	}); err != nil {
		t.Fatalf("runSelectiveShow(grep) error = %v", err)
	}
	grepped := out.String()
	for _, want := range []string{
		"Turn 2 (Tool Output, ",
		"--show 96765858-aaaa-bbbb --turns ",
	} {
		if !strings.Contains(grepped, want) {
			t.Errorf("missing %q in:\n%s", want, grepped)
		}
	}
	if strings.Contains(grepped, "1→") {
		t.Errorf("line-number prefix not stripped:\n%s", grepped)
	}
}

func TestMatchSessions_ExactIDWins(t *testing.T) {
	sessions := []*entity.Session{
		{ID: "2026-01-15-fix-api-v2", Slug: "2026-01-15-fix-api-v2"},
		{ID: "2026-01-15-fix-api", Slug: "2026-01-15-fix-api"},
	}
	got := matchSessions(sessions, "2026-01-15-FIX-API")
	if len(got) != 1 || got[0].ID != "2026-01-15-fix-api" {
		t.Errorf("exact ID: got %d matches, want only 2026-01-15-fix-api",
			len(got))
	}
	if got := matchSessions(sessions, "2026-01-15-fix"); len(got) != 2 {
		t.Errorf("prefix: got %d matches, want 2", len(got))
	}
}

func TestMatchTurns_LiteralMetacharacters(t *testing.T) {
	msgs := []entity.Message{
		{Role: "user", Text: "retrying the error handler"},
		{
			Role: "user",
			ToolResults: []entity.ToolResult{{
				Content: "dial: [ERROR] connection refused (0x1f)",
			}},
		},
	}
	for _, q := range []string{
		"[ERROR] connection refused (0x1f)",
		"[error] CONNECTION REFUSED (0X1F)",
	} {
		got := MatchTurns(msgs, 1, 2, q)
		if len(got) != 1 || got[0].Turn != 2 {
			t.Errorf("MatchTurns(%q) = %+v, want turn 2 only", q, got)
		}
	}
	if got := MatchTurns(msgs, 1, 2, "error.*"); len(got) != 0 {
		t.Errorf(`MatchTurns("error.*") = %+v, want no match`, got)
	}
}

func TestMatchTurns_UnicodeFold(t *testing.T) {
	text := "\u212Aelvin scale readings drift" // U+212A KELVIN SIGN
	msgs := []entity.Message{{Role: "user", Text: text}}
	got := MatchTurns(msgs, 1, 1, "kelvin")
	if len(got) != 1 || !strings.Contains(got[0].Snippet, text) {
		t.Errorf("MatchTurns(kelvin) = %+v, want one match showing %q",
			got, text)
	}
}

// grepSession builds a session of n user turns whose text comes from body.
func grepSession(n int, body func(turn int) string) *entity.Session {
	ts := time.Date(2026, 11, 4, 14, 22, 10, 0, time.UTC)
	msgs := make([]entity.Message, 0, n)
	for turn := 1; turn <= n; turn++ {
		msgs = append(msgs, entity.Message{
			Role: "user", Timestamp: ts, Text: body(turn),
		})
	}
	return &entity.Session{ID: "96765858-aaaa-bbbb", Messages: msgs}
}

// renderSelective runs runSelectiveShow and returns what it printed.
func renderSelective(t *testing.T, sess *entity.Session, opts Opts) string {
	t.Helper()
	var out bytes.Buffer
	cmd := &cobra.Command{}
	cmd.SetOut(&out)
	if err := runSelectiveShow(cmd, sess, opts); err != nil {
		t.Fatalf("runSelectiveShow() error = %v", err)
	}
	return out.String()
}

func TestRenderTurnSlice_BudgetAndHints(t *testing.T) {
	ts := time.Date(2026, 11, 4, 14, 22, 10, 0, time.UTC)
	session := func(first, output string) *entity.Session {
		return &entity.Session{
			ID: "96765858-aaaa-bbbb",
			Messages: []entity.Message{
				{Role: "user", Timestamp: ts, Text: first},
				{
					Role:        "user",
					Timestamp:   ts,
					ToolResults: []entity.ToolResult{{Content: output}},
				},
				{Role: "assistant", Timestamp: ts, Text: "done"},
			},
		}
	}
	banner := func(out string) string {
		for _, line := range strings.Split(out, token.NewlineLF) {
			if strings.HasPrefix(line, "[session ") {
				return line
			}
		}
		return ""
	}

	t.Run("stops on a turn boundary", func(t *testing.T) {
		s := session(strings.Repeat("u", 3000), strings.Repeat("x", 3500)+"TAIL")
		out := renderSelective(t, s, Opts{Turns: "1:3", MaxChars: 6000})
		b := banner(out)
		if !strings.Contains(b, "turns 1:1 of 3") ||
			!strings.HasSuffix(b, "--turns 2:3") {
			t.Errorf("banner = %q", b)
		}
		if strings.Contains(out, "xxx") {
			t.Error("part of turn 2 rendered before the boundary")
		}
		next := renderSelective(t, s, Opts{Turns: "2:3", MaxChars: 6000})
		if !strings.Contains(next, "TAIL") {
			t.Error("next window does not show turn 2 in full")
		}
	})

	t.Run("oversized turn keeps head and tail", func(t *testing.T) {
		s := session("run the tests", strings.Repeat("ok\n", 3000)+"FAIL panic: boom")
		out := renderSelective(t, s, Opts{Turns: "2:2", MaxChars: 6000})
		for _, want := range []string{
			"### 2. [",
			"FAIL panic: boom",
			"whole turn: ctx journal source --show 96765858-aaaa-bbbb " +
				"--turns 2 --max-chars 0]",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("output lacks %q", want)
			}
		}
		if b := banner(out); !strings.HasSuffix(b, "--turns 3:3") {
			t.Errorf("banner = %q", b)
		}
	})

	t.Run("budget counts characters", func(t *testing.T) {
		s := session("run the tests", strings.Repeat("日本語", 3000))
		out := renderSelective(t, s, Opts{Turns: "2:2", MaxChars: 6000})
		if n := strings.Count(out, "日"); n < 1500 {
			t.Errorf("kept %d of 3000 '日'; budget counted bytes", n)
		}
		if !utf8.ValidString(out) {
			t.Error("output is not valid UTF-8")
		}
	})

	t.Run("hints repeat lookup and budget flags", func(t *testing.T) {
		s := session("run the tests", "FAIL panic: boom")
		cases := []struct {
			opts Opts
			want string
		}{
			{Opts{Turns: "1:1", MaxChars: 6000}, "--turns 2:2"},
			{
				Opts{Turns: "1:1", MaxChars: 6000, AllProjects: true},
				"--turns 2:2 --all-projects",
			},
			{
				Opts{Turns: "1:1", MaxChars: 20000},
				"--turns 2:2 --max-chars 20000",
			},
		}
		for _, c := range cases {
			b := banner(renderSelective(t, s, c.opts))
			if !strings.HasSuffix(b, c.want) {
				t.Errorf("banner = %q, want suffix %q", b, c.want)
			}
		}
		out := renderSelective(t, s, Opts{
			Grep: "panic", MaxChars: 6000, AllProjects: true,
		})
		if !strings.Contains(out, "--turns 1:3 --all-projects\n") {
			t.Errorf("grep hint lacks --all-projects:\n%s", out)
		}
	})
}

func TestRenderGrepMatches_MaxCharsBoundsListing(t *testing.T) {
	sess := grepSession(200, func(int) string { return "an error happened" })

	got := renderSelective(t, sess, Opts{Grep: "error", MaxChars: 500})
	shown, used := 0, 0
	for _, line := range strings.Split(got, token.NewlineLF) {
		if strings.HasPrefix(line, "- Turn ") {
			shown++
			used += utf8.RuneCountInString(line) + 1
		}
	}
	if shown == 0 || used > 500 {
		t.Fatalf("listed %d matches in %d chars, want 1+ within 500:\n%s",
			shown, used, got)
	}
	// The next command names the session, so a rerun after an implicit
	// --latest cannot land on a newer session.
	want := fmt.Sprintf(
		"[%d more matching turns, truncated at 500 chars] "+
			"next: ctx journal source --show 96765858-aaaa-bbbb "+
			"--grep 'error' --turns %d:200 --max-chars 500\n",
		200-shown, shown+1,
	)
	if !strings.Contains(got, want) {
		t.Errorf("missing %q in:\n%s", want, got)
	}

	// The query is single-quoted for a POSIX shell, and the lookup flag
	// is repeated.
	query := "it's `$HOME`"
	quoted := renderSelective(t, grepSession(
		200, func(int) string { return "see " + query },
	), Opts{Grep: query, MaxChars: 500, AllProjects: true})
	wantQuoted := "--grep 'it'\\''s `$HOME`' --turns "
	if !strings.Contains(quoted, wantQuoted) ||
		!strings.Contains(quoted, ":200 --all-projects --max-chars 500\n") {
		t.Errorf("next command lacks %q or the flags:\n%s",
			wantQuoted, quoted)
	}

	tiny := renderSelective(t, sess, Opts{Grep: "error", MaxChars: 1})
	if n := strings.Count(tiny, "- Turn "); n != 1 {
		t.Errorf("MaxChars 1 listed %d matches, want 1 (progress)", n)
	}

	all := renderSelective(t, sess, Opts{Grep: "error"})
	if n := strings.Count(all, "- Turn "); n != 200 ||
		strings.Contains(all, "truncated at") {
		t.Errorf("MaxChars 0 listed %d matches, want all 200", n)
	}
}

func TestMatchTurns_SnippetFlattensCRLF(t *testing.T) {
	msgs := []entity.Message{{
		Role: "user",
		ToolResults: []entity.ToolResult{{Content: "PS> Get-ChildItem\r\n" +
			"Mode  Name\r\nd----  needle-dir\r\nprogress 10%\rmore\r\n"}},
	}}
	matches := MatchTurns(msgs, 1, 1, "needle")
	if len(matches) != 1 {
		t.Fatalf("MatchTurns() returned %d matches, want 1", len(matches))
	}
	snip := matches[0].Snippet
	if strings.ContainsAny(snip, "\r\n") ||
		!strings.Contains(snip, "Name d----  needle-dir progress 10% more") {
		t.Errorf("want a single-line snippet, got %q", snip)
	}
}

func TestMatchTurns_LongMatchSnippetIsCapped(t *testing.T) {
	blob := `{"status":"error","detail":"` +
		strings.Repeat("ş", 5000) + `"}`
	msgs := []entity.Message{{
		Role:        "user",
		ToolResults: []entity.ToolResult{{Content: blob}},
	}}
	matches := MatchTurns(msgs, 1, 1, strings.Repeat("ş", 300))
	if len(matches) != 1 {
		t.Fatalf("MatchTurns() returned %d matches, want 1", len(matches))
	}
	snip := matches[0].Snippet
	limit := journal.GrepSnippetMaxChars +
		2*utf8.RuneCountInString(token.Ellipsis)
	if n := utf8.RuneCountInString(snip); n > limit {
		t.Errorf("snippet is %d chars, want at most %d", n, limit)
	}
	if !utf8.ValidString(snip) ||
		!strings.Contains(snip, `"error","detail":"ş`) {
		t.Errorf("snippet must be valid UTF-8 and show the match: %q", snip)
	}
}

func TestRenderGrepMatches_PerMatchWindowAndSearchedCount(t *testing.T) {
	sess := grepSession(100, func(turn int) string {
		if turn == 1 || turn == 3 || turn == 90 || turn == 100 {
			return "needle"
		}
		return "hay"
	})

	got := renderSelective(t, sess, Opts{Grep: "needle", MaxChars: 6000})
	for _, want := range []string{
		"(4 of 100 turns)",
		"--turns 1:3): needle",
		"--turns 2:5): needle",
		"--turns 89:92): needle",
		"--turns 99:100): needle",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}

	sliced := renderSelective(t, sess, Opts{
		Grep: "needle", Turns: "80:100", MaxChars: 6000,
	})
	if !strings.Contains(sliced, "(2 of 21 turns)") {
		t.Errorf("header must count searched turns:\n%s", sliced)
	}
}

func TestRunSelectiveShow_EdgeCases(t *testing.T) {
	ts := time.Date(2026, 11, 4, 14, 22, 10, 0, time.UTC)
	sess := &entity.Session{
		ID: "96765858-aaaa-bbbb",
		Messages: []entity.Message{
			{Role: "user", Timestamp: ts, Text: "why does f(x) fail?"},
			{Role: "assistant", Timestamp: ts, Text: "x is nil there"},
			{Role: "user", Timestamp: ts, Text: "fix it"},
			{Role: "assistant", Timestamp: ts, Text: "fixed"},
		},
	}
	pastEnd := "session 96765858-aaaa-bbbb has 4 turns; " +
		"requested start 9 is past the end"
	tests := []struct {
		name string
		sess *entity.Session
		opts Opts
		want string
	}{
		{
			name: "no match",
			sess: sess,
			opts: Opts{Grep: "segfault", MaxChars: 6000},
			want: `No turns matched "segfault" in session ` +
				"96765858-aaaa-bbbb (4 turns searched).",
		},
		{
			name: "regex syntax is matched as text",
			sess: sess,
			opts: Opts{Grep: "(", MaxChars: 6000},
			want: "- Turn 1 (User, 14:22:10, --turns 1:3): " +
				"why does f(x) fail?",
		},
		{
			name: "start past the end",
			sess: sess,
			opts: Opts{Turns: "9:12", MaxChars: 6000},
			want: pastEnd,
		},
		{
			name: "grep with start past the end",
			sess: sess,
			opts: Opts{Turns: "9:12", Grep: "fix", MaxChars: 6000},
			want: pastEnd,
		},
		{
			name: "empty session",
			sess: &entity.Session{ID: sess.ID},
			opts: Opts{Grep: "fix", MaxChars: 6000},
			want: "session 96765858-aaaa-bbbb has 0 turns; " +
				"requested start 1 is past the end",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			cmd := &cobra.Command{}
			cmd.SetOut(&out)
			if err := runSelectiveShow(cmd, tt.sess, tt.opts); err != nil {
				t.Fatalf("runSelectiveShow() error = %v", err)
			}
			if !strings.Contains(out.String(), tt.want) {
				t.Errorf("missing %q in:\n%s", tt.want, out.String())
			}
		})
	}
}
