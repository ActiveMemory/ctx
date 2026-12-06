//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package format

import (
	"strings"
	"testing"
	"time"

	"github.com/ActiveMemory/ctx/internal/config/session"
	"github.com/ActiveMemory/ctx/internal/entity"
)

// stubDuration implements the interface{ Minutes() float64 } used by Duration.
type stubDuration struct{ mins float64 }

func (d stubDuration) Minutes() float64 { return d.mins }

func TestFormatDuration(t *testing.T) {
	tests := []struct {
		name string
		mins float64
		want string
	}{
		{"zero", 0, "<1m"},
		{"sub-minute", 0.5, "<1m"},
		{"one minute", 1, "1m"},
		{"several minutes", 25, "25m"},
		{"fifty-nine minutes", 59, "59m"},
		{"exactly one hour", 60, "1h"},
		{"one hour thirty", 90, "1h30m"},
		{"two hours", 120, "2h"},
		{"two hours fifteen", 135, "2h15m"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Duration(stubDuration{tt.mins})
			if got != tt.want {
				t.Errorf("Duration(%v) = %q, want %q", tt.mins, got, tt.want)
			}
		})
	}
}

func TestFormatToolUse(t *testing.T) {
	tests := []struct {
		name string
		tool entity.ToolUse
		want string
	}{
		{
			name: "Read tool",
			tool: entity.ToolUse{Name: "Read", Input: `{"file_path":"/tmp/test.go"}`},
			want: "Read: /tmp/test.go",
		},
		{
			name: "Bash tool short",
			tool: entity.ToolUse{Name: "Bash", Input: `{"command":"ls -la"}`},
			want: "Bash: ls -la",
		},
		{
			name: "Bash tool truncated",
			tool: entity.ToolUse{
				Name:  "Bash",
				Input: `{"command":"` + strings.Repeat("x", 150) + `"}`,
			},
			want: "Bash: " + strings.Repeat("x", 100) + "...",
		},
		{
			name: "Grep tool",
			tool: entity.ToolUse{Name: "Grep", Input: `{"pattern":"TODO"}`},
			want: "Grep: TODO",
		},
		{
			name: "unknown tool",
			tool: entity.ToolUse{Name: "CustomTool", Input: `{"anything":"value"}`},
			want: "CustomTool",
		},
		{
			name: "invalid JSON",
			tool: entity.ToolUse{Name: "Read", Input: `not json`},
			want: "Read",
		},
		{
			name: "missing key",
			tool: entity.ToolUse{Name: "Read", Input: `{"other":"value"}`},
			want: "Read",
		},
		{
			name: "Write tool",
			tool: entity.ToolUse{Name: "Write", Input: `{"file_path":"/tmp/out.txt"}`},
			want: "Write: /tmp/out.txt",
		},
		{
			name: "WebSearch tool",
			tool: entity.ToolUse{Name: "WebSearch", Input: `{"query":"golang testing"}`},
			want: "WebSearch: golang testing",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ToolUse(tt.tool)
			if got != tt.want {
				t.Errorf("ToolUse() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestFormatPartNavigation(t *testing.T) {
	tests := []struct {
		name       string
		part       int
		totalParts int
		baseName   string
		wantPrev   bool
		wantNext   bool
		wantPartOf string
	}{
		{
			name:       "first of 3",
			part:       1,
			totalParts: 3,
			baseName:   "session",
			wantPrev:   false,
			wantNext:   true,
			wantPartOf: "**Part 1 of 3**",
		},
		{
			name:       "middle of 3",
			part:       2,
			totalParts: 3,
			baseName:   "session",
			wantPrev:   true,
			wantNext:   true,
			wantPartOf: "**Part 2 of 3**",
		},
		{
			name:       "last of 3",
			part:       3,
			totalParts: 3,
			baseName:   "session",
			wantPrev:   true,
			wantNext:   false,
			wantPartOf: "**Part 3 of 3**",
		},
		{
			name:       "part 2 of 2 prev links to base",
			part:       2,
			totalParts: 2,
			baseName:   "session",
			wantPrev:   true,
			wantNext:   false,
			wantPartOf: "**Part 2 of 2**",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := PartNavigation(tt.part, tt.totalParts, tt.baseName)
			if !strings.Contains(got, tt.wantPartOf) {
				t.Errorf("missing part indicator %q in:\n%s", tt.wantPartOf, got)
			}
			hasPrev := strings.Contains(got, "Previous")
			if hasPrev != tt.wantPrev {
				t.Errorf("hasPrev = %v, want %v", hasPrev, tt.wantPrev)
			}
			hasNext := strings.Contains(got, "Next")
			if hasNext != tt.wantNext {
				t.Errorf("hasNext = %v, want %v", hasNext, tt.wantNext)
			}
			// Part 2 of 2: prev should link to base.md, not p1
			if tt.part == 2 && tt.totalParts == 2 {
				if !strings.Contains(got, tt.baseName+".md") {
					t.Errorf(
						"part 2 of 2 should link prev to %s.md, got:\n%s",
						tt.baseName, got,
					)
				}
			}
			// Part 3 of 3: prev should link to p2
			if tt.part == 3 && tt.totalParts == 3 {
				if !strings.Contains(got, tt.baseName+"-p2.md") {
					t.Errorf(
						"part 3 of 3 should link prev to %s-p2.md, got:\n%s",
						tt.baseName, got,
					)
				}
			}
		})
	}
}

// --- JournalEntryPart tests ---

func TestFormatJournalEntryPart_SinglePart(t *testing.T) {
	t.Setenv("TZ", "UTC")

	s := &entity.Session{
		ID:             "abc12345-session-id",
		Slug:           "test-slug",
		Tool:           "claude-code",
		Project:        "myproject",
		StartTime:      time.Date(2026, 1, 15, 10, 30, 0, 0, time.UTC),
		EndTime:        time.Date(2026, 1, 15, 11, 0, 0, 0, time.UTC),
		Duration:       30 * time.Minute,
		TurnCount:      1,
		TotalTokens:    15000,
		TotalTokensIn:  10000,
		TotalTokensOut: 5000,
		Messages: []entity.Message{
			{
				Role: "user", Text: "Hello",
				Timestamp: time.Date(
					2026, 1, 15, 10, 30, 0, 0, time.UTC,
				),
			},
			{
				Role: "assistant", Text: "Hi there!",
				Timestamp: time.Date(
					2026, 1, 15, 10, 30, 5, 0, time.UTC,
				),
			},
		},
	}

	got := JournalEntryPart(
		s, s.Messages, 0, 1, 1,
		"2026-01-15-test-slug-abc12345", "",
	)

	// Verify YAML frontmatter
	if !strings.Contains(got, "---\ndate: \"2026-01-15\"") {
		t.Error("missing YAML frontmatter with date")
	}
	if !strings.Contains(got, "time: \"10:30:00\"") {
		t.Error("missing time in frontmatter")
	}
	if !strings.Contains(got, "project: myproject") {
		t.Error("missing project in frontmatter")
	}
	// Verify slug in heading
	if !strings.Contains(got, "# test-slug") {
		t.Error("missing slug in heading")
	}
	// Verify collapsible metadata table
	if !strings.Contains(got, "<details>") {
		t.Error("missing details block")
	}
	if !strings.Contains(got, "<td><strong>ID</strong></td>") {
		t.Error("missing ID in metadata table")
	}
	if !strings.Contains(got, "<td><strong>Date</strong></td>") {
		t.Error("missing Date in metadata table")
	}
	// Verify token stats in metadata table
	if !strings.Contains(got, "15.0K") {
		t.Error("missing total tokens")
	}
	if !strings.Contains(got, "<td><strong>Tokens</strong></td>") {
		t.Error("missing Tokens in metadata table")
	}
	// Verify conversation content
	if !strings.Contains(got, "Hello") {
		t.Error("missing user message text")
	}
	if !strings.Contains(got, "Hi there!") {
		t.Error("missing assistant message text")
	}
	// NO part navigation for single part
	if strings.Contains(got, "Previous") || strings.Contains(got, "Next") {
		t.Error("single part should have no navigation links")
	}
}

func TestFormatJournalEntryPart_MultiPart(t *testing.T) {
	t.Setenv("TZ", "UTC")

	s := &entity.Session{
		ID:             "multi-session-id-12345678",
		Slug:           "multi-part-session",
		Tool:           "claude-code",
		Project:        "proj",
		StartTime:      time.Date(2026, 2, 1, 9, 0, 0, 0, time.UTC),
		EndTime:        time.Date(2026, 2, 1, 10, 0, 0, 0, time.UTC),
		Duration:       60 * time.Minute,
		TurnCount:      3,
		TotalTokens:    5000,
		TotalTokensIn:  3000,
		TotalTokensOut: 2000,
		Messages: []entity.Message{
			{
				Role: "user", Text: "msg1",
				Timestamp: time.Date(
					2026, 2, 1, 9, 0, 0, 0, time.UTC,
				),
			},
			{
				Role: "assistant", Text: "resp1",
				Timestamp: time.Date(
					2026, 2, 1, 9, 1, 0, 0, time.UTC,
				),
			},
			{
				Role: "user", Text: "msg2",
				Timestamp: time.Date(
					2026, 2, 1, 9, 5, 0, 0, time.UTC,
				),
			},
		},
	}

	baseName := "2026-02-01-multi-part-session-multi-se"

	// Part 1 of 3: has metadata + nav
	part1 := JournalEntryPart(s, s.Messages[:2], 0, 1, 3, baseName, "")
	if !strings.Contains(part1, "<details>") {
		t.Error("part 1 should have details metadata")
	}
	if !strings.Contains(part1, "<td><strong>ID</strong></td>") {
		t.Error("part 1 should have ID in metadata table")
	}
	if !strings.Contains(part1, "**Part 1 of 3**") {
		t.Error("part 1 should have part indicator")
	}
	if !strings.Contains(part1, "Next") {
		t.Error("part 1 should have next link")
	}

	// Part 2 of 3: no metadata, has nav
	part2 := JournalEntryPart(s, s.Messages[2:], 2, 2, 3, baseName, "")
	if strings.Contains(part2, "<details>") {
		t.Error("part 2 should NOT have HTML details metadata")
	}
	if !strings.Contains(part2, "**Part 2 of 3**") {
		t.Error("part 2 should have part indicator")
	}
	if !strings.Contains(part2, "Previous") {
		t.Error("part 2 should have prev link")
	}
	if !strings.Contains(part2, "Next") {
		t.Error("part 2 should have next link")
	}
	// Part 2 should have "continued from part 1"
	if !strings.Contains(part2, "continued from part 1") {
		t.Error("part 2 should indicate continuation")
	}
}

func TestFormatJournalEntryPart_WithToolUse(t *testing.T) {
	t.Setenv("TZ", "UTC")

	s := &entity.Session{
		ID:        "tool-session-id-1234",
		Slug:      "tool-session",
		Tool:      "claude-code",
		Project:   "proj",
		StartTime: time.Date(2026, 3, 1, 8, 0, 0, 0, time.UTC),
		EndTime:   time.Date(2026, 3, 1, 8, 5, 0, 0, time.UTC),
		Duration:  5 * time.Minute,
		TurnCount: 1,
		Messages: []entity.Message{
			{
				Role:      "user",
				Text:      "Read a file",
				Timestamp: time.Date(2026, 3, 1, 8, 0, 0, 0, time.UTC),
			},
			{
				Role:      "assistant",
				Timestamp: time.Date(2026, 3, 1, 8, 0, 5, 0, time.UTC),
				ToolUses: []entity.ToolUse{
					{ID: "t1", Name: "Read", Input: `{"file_path":"/tmp/test.go"}`},
				},
			},
			{
				Role:      "user",
				Timestamp: time.Date(2026, 3, 1, 8, 0, 6, 0, time.UTC),
				ToolResults: []entity.ToolResult{
					{ToolUseID: "t1", Content: "package main\nfunc main() {}"},
				},
			},
			{
				Role:      "user",
				Timestamp: time.Date(2026, 3, 1, 8, 0, 7, 0, time.UTC),
				ToolResults: []entity.ToolResult{
					{ToolUseID: "t2", Content: "error occurred", IsError: true},
				},
			},
			{
				Role:      "user",
				Timestamp: time.Date(2026, 3, 1, 8, 0, 8, 0, time.UTC),
				ToolResults: []entity.ToolResult{
					{
						ToolUseID: "t3",
						Content:   strings.Repeat("line\n", 15), // >10 lines
					},
				},
			},
		},
	}

	got := JournalEntryPart(s, s.Messages, 0, 1, 1, "tool-session", "")

	// Verify formatted tool use
	if !strings.Contains(got, "Read: /tmp/test.go") {
		t.Error("missing formatted tool use")
	}
	// Verify tool result in code fence
	if !strings.Contains(got, "package main") {
		t.Error("missing tool result content")
	}
	// Verify error marker
	if !strings.Contains(got, "Error") {
		t.Error("missing error marker for IsError result")
	}
	// Verify collapsible details for long output uses <pre> (not code fences)
	if !strings.Contains(got, "<details>") {
		t.Error("long output (>10 lines) should use <details>")
	}
	if !strings.Contains(got, "</details>") {
		t.Error("long output should have closing </details>")
	}
	if !strings.Contains(got, "<pre>") {
		t.Error("collapsed output should use <pre> tag, not code fences")
	}
}

func TestFormatJournalFilename_WithSlugOverride(t *testing.T) {
	t.Setenv("TZ", "UTC")

	s := &entity.Session{
		ID:        "abc12345-full-session-uuid",
		Slug:      "random-claude-slug",
		StartTime: time.Date(2026, 1, 15, 10, 0, 0, 0, time.UTC),
	}

	// Without override: uses s.Slug.
	got := JournalFilename(s, "")
	if got != "2026-01-15-random-claude-slug-abc12345.md" {
		t.Errorf("without override = %q", got)
	}

	// With override: uses the override slug.
	got = JournalFilename(s, "fix-auth-bug")
	if got != "2026-01-15-fix-auth-bug-abc12345.md" {
		t.Errorf("with override = %q", got)
	}
}

func TestFormatJournalFilename_ShortIDIsPathSafe(t *testing.T) {
	t.Setenv("TZ", "UTC")

	tests := []struct {
		id   string
		want string
	}{
		{"fix:auth", "2026-01-15-s-fix-auth.md"},
		{"a/../../x-uuid", "2026-01-15-s-a-..-..-.md"},
	}
	for _, tt := range tests {
		s := &entity.Session{
			ID:        tt.id,
			StartTime: time.Date(2026, 1, 15, 10, 0, 0, 0, time.UTC),
		}
		if got := JournalFilename(s, "s"); got != tt.want {
			t.Errorf("JournalFilename(ID %q) = %q, want %q", tt.id, got, tt.want)
		}
	}
}

func TestFormatJournalFilenameWithID(t *testing.T) {
	t.Setenv("TZ", "UTC")

	s := &entity.Session{
		ID:        "abc12345-full-session-uuid",
		StartTime: time.Date(2026, 1, 15, 10, 0, 0, 0, time.UTC),
	}
	got := JournalFilenameWithID(s, "fix-auth-bug", s.ID)
	if got != "2026-01-15-fix-auth-bug-abc12345-full-session-uuid.md" {
		t.Errorf("full ID name = %q", got)
	}
	gotUnsafe := JournalFilenameWithID(s, "s", "a/../../x:uuid")
	if gotUnsafe != "2026-01-15-s-a-..-..-x-uuid.md" {
		t.Errorf("unsafe full ID name = %q", gotUnsafe)
	}
}

func TestFormatJournalFilename_FreeHandSameDay(t *testing.T) {
	t.Setenv("TZ", "UTC")

	s1 := &entity.Session{
		ID:        "20261206-100000-aaaaaa",
		Slug:      "fix-bug",
		Tool:      session.ToolFreeHand,
		StartTime: time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC),
	}
	s2 := &entity.Session{
		ID:        "20261206-110000-bbbbbb",
		Slug:      "fix-bug",
		Tool:      session.ToolFreeHand,
		StartTime: time.Date(2026, 12, 6, 11, 0, 0, 0, time.UTC),
	}

	got1 := JournalFilename(s1, "fix-bug")
	got2 := JournalFilename(s2, "fix-bug")
	if got1 != "2026-12-06-fix-bug-aaaaaa.md" {
		t.Errorf("s1 filename = %q, want 2026-12-06-fix-bug-aaaaaa.md", got1)
	}
	if got2 != "2026-12-06-fix-bug-bbbbbb.md" {
		t.Errorf("s2 filename = %q, want 2026-12-06-fix-bug-bbbbbb.md", got2)
	}
	if got1 == got2 {
		t.Errorf("same-day FreeHand sessions collided: %q", got1)
	}

	// Suffix longer than ShortIDLen is capped.
	longSuffix := &entity.Session{
		ID:        "20261206-120000-1234567890abcdef",
		Slug:      "fix-bug",
		Tool:      session.ToolFreeHand,
		StartTime: time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC),
	}
	if got := JournalFilename(longSuffix, ""); got != "2026-12-06-fix-bug-12345678.md" {
		t.Errorf("long suffix filename = %q", got)
	}

	// FreeHand ID without dash or with trailing dash falls back to prefix.
	noDash := &entity.Session{
		ID:        "nodash123456",
		Slug:      "fix-bug",
		Tool:      session.ToolFreeHand,
		StartTime: time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC),
	}
	if got := JournalFilename(noDash, ""); got != "2026-12-06-fix-bug-nodash12.md" {
		t.Errorf("no-dash filename = %q", got)
	}
	trailingDash := &entity.Session{
		ID:        "20261206-120000-",
		Slug:      "fix-bug",
		Tool:      session.ToolFreeHand,
		StartTime: time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC),
	}
	if got := JournalFilename(trailingDash, ""); got != "2026-12-06-fix-bug-20261206.md" {
		t.Errorf("trailing-dash filename = %q", got)
	}

	// Non-FreeHand UUID session IDs still use the leading prefix.
	cc := &entity.Session{
		ID:        "abc12345-6789-0000-1111-222233334444",
		Slug:      "fix-bug",
		Tool:      session.ToolClaudeCode,
		StartTime: time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC),
	}
	if got := JournalFilename(cc, ""); got != "2026-12-06-fix-bug-abc12345.md" {
		t.Errorf("claude-code filename = %q", got)
	}
}

func TestSessionMatchLines_FreeHandFullID(t *testing.T) {
	start := time.Date(2026, 12, 6, 10, 15, 0, 0, time.UTC)
	got := SessionMatchLines([]*entity.Session{
		{
			ID: "20261206-101500-a1b2c3", Slug: "fix-bug",
			Tool: session.ToolFreeHand, StartTime: start,
		},
		{
			ID: "abc12345-6789-0000-1111-222233334444", Slug: "cc",
			Tool: session.ToolClaudeCode, StartTime: start,
		},
	})
	want := []string{
		"fix-bug (20261206-101500-a1b2c3) - 2026-12-06 10:15",
		"cc (abc12345-6789-0000-1111-222233334444) - 2026-12-06 10:15",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("SessionMatchLines =\n%q\nwant\n%q", got, want)
	}
}

func TestFormatJournalEntryPart_SessionIDInFrontmatter(t *testing.T) {
	t.Setenv("TZ", "UTC")

	s := &entity.Session{
		ID:        "abc12345-full-session-uuid",
		Slug:      "test-slug",
		Tool:      "claude-code",
		Project:   "myproject",
		StartTime: time.Date(2026, 1, 15, 10, 30, 0, 0, time.UTC),
		EndTime:   time.Date(2026, 1, 15, 11, 0, 0, 0, time.UTC),
		Duration:  30 * time.Minute,
		TurnCount: 1,
		Messages: []entity.Message{
			{
				Role: "user", Text: "Hello",
				Timestamp: time.Date(
					2026, 1, 15, 10, 30, 0, 0, time.UTC,
				),
			},
		},
	}

	got := JournalEntryPart(
		s, s.Messages, 0, 1, 1, "base", "",
	)

	if !strings.Contains(got, `session_id: "abc12345-full-session-uuid"`) {
		t.Error("missing session_id in frontmatter")
	}
}

func TestFormatJournalEntryPart_TitleInFrontmatterAndHeading(t *testing.T) {
	t.Setenv("TZ", "UTC")

	s := &entity.Session{
		ID:        "abc12345-full-session-uuid",
		Slug:      "random-slug",
		Tool:      "claude-code",
		Project:   "myproject",
		StartTime: time.Date(2026, 1, 15, 10, 30, 0, 0, time.UTC),
		EndTime:   time.Date(2026, 1, 15, 11, 0, 0, 0, time.UTC),
		Duration:  30 * time.Minute,
		TurnCount: 1,
		Messages: []entity.Message{
			{
				Role: "user", Text: "Hello",
				Timestamp: time.Date(
					2026, 1, 15, 10, 30, 0, 0, time.UTC,
				),
			},
		},
	}

	got := JournalEntryPart(
		s, s.Messages, 0, 1, 1,
		"base", "Fix Authentication Bug",
	)

	// Title should appear in frontmatter.
	if !strings.Contains(got, `title: "Fix Authentication Bug"`) {
		t.Error("missing title in frontmatter")
	}
	// Title should be used in H1 heading.
	if !strings.Contains(got, "# Fix Authentication Bug") {
		t.Error("H1 heading should use title")
	}
	// Slug should NOT be in the heading when title is provided.
	if strings.Contains(got, "# random-slug") {
		t.Error("H1 heading should use title, not slug")
	}
}

func TestFormatJournalEntryPart_NoTitleUsesSlug(t *testing.T) {
	t.Setenv("TZ", "UTC")

	s := &entity.Session{
		ID:        "abc12345-full-session-uuid",
		Slug:      "gleaming-wobbling-sutherland",
		Tool:      "claude-code",
		Project:   "myproject",
		StartTime: time.Date(2026, 1, 15, 10, 30, 0, 0, time.UTC),
		EndTime:   time.Date(2026, 1, 15, 11, 0, 0, 0, time.UTC),
		Duration:  30 * time.Minute,
		TurnCount: 1,
		Messages: []entity.Message{
			{
				Role: "user", Text: "Hello",
				Timestamp: time.Date(
					2026, 1, 15, 10, 30, 0, 0, time.UTC,
				),
			},
		},
	}

	got := JournalEntryPart(
		s, s.Messages, 0, 1, 1, "base", "",
	)

	if !strings.Contains(got, "# gleaming-wobbling-sutherland") {
		t.Error("H1 heading should fall back to slug when no title")
	}
	// No title field in frontmatter when empty.
	if strings.Contains(got, "title:") {
		t.Error("should not have title field in frontmatter when empty")
	}
}

func TestFormatJournalEntryPart_PlanContent(t *testing.T) {
	t.Setenv("TZ", "UTC")

	s := &entity.Session{
		ID:        "plan-session",
		Slug:      "plan-test",
		Tool:      "claude-code",
		Project:   "myproject",
		StartTime: time.Date(2026, 1, 15, 10, 0, 0, 0, time.UTC),
		EndTime:   time.Date(2026, 1, 15, 10, 5, 0, 0, time.UTC),
		Duration:  5 * time.Minute,
		TurnCount: 1,
		Messages: []entity.Message{
			{
				Role:        "user",
				Text:        "Let's plan",
				PlanContent: "# My Plan\n\nStep 1: Do it",
				Timestamp: time.Date(
					2026, 1, 15, 10, 0, 0, 0, time.UTC),
			},
			{
				Role: "assistant",
				Text: "Sounds good",
				Timestamp: time.Date(
					2026, 1, 15, 10, 0, 5, 0, time.UTC),
			},
		},
	}

	got := JournalEntryPart(
		s, s.Messages, 0, 1, 1, "base", "")

	if !strings.Contains(got, "<details>") {
		t.Error("missing plan details block")
	}
	if !strings.Contains(got, "📋 Plan") {
		t.Error("missing plan summary icon")
	}
	if !strings.Contains(got, "# My Plan") {
		t.Error("missing plan content")
	}
}

func TestFormatJournalEntryPart_ApiError(t *testing.T) {
	t.Setenv("TZ", "UTC")

	s := &entity.Session{
		ID:        "err-session",
		Slug:      "err-test",
		Tool:      "claude-code",
		Project:   "myproject",
		StartTime: time.Date(2026, 1, 15, 10, 0, 0, 0, time.UTC),
		EndTime:   time.Date(2026, 1, 15, 10, 5, 0, 0, time.UTC),
		Duration:  5 * time.Minute,
		TurnCount: 1,
		Messages: []entity.Message{
			{
				Role: "user",
				Text: "Hello",
				Timestamp: time.Date(
					2026, 1, 15, 10, 0, 0, 0, time.UTC),
			},
			{
				Role:       "assistant",
				Text:       "rate limited response",
				IsApiError: true,
				Timestamp: time.Date(
					2026, 1, 15, 10, 0, 2, 0, time.UTC),
			},
			{
				Role: "assistant",
				Text: "Real response",
				Timestamp: time.Date(
					2026, 1, 15, 10, 0, 5, 0, time.UTC),
			},
		},
	}

	got := JournalEntryPart(
		s, s.Messages, 0, 1, 1, "base", "")

	if !strings.Contains(got, "API error response") {
		t.Error("missing collapsed API error")
	}
	// The actual error text should NOT appear.
	if strings.Contains(got, "rate limited response") {
		t.Error("API error text should be collapsed")
	}
	// The real response should still be there.
	if !strings.Contains(got, "Real response") {
		t.Error("missing real response after API error")
	}
}

func TestFormatJournalEntryPart_ToolUseResult(t *testing.T) {
	t.Setenv("TZ", "UTC")

	s := &entity.Session{
		ID:        "tool-err-session",
		Slug:      "tool-err-test",
		Tool:      "claude-code",
		Project:   "myproject",
		StartTime: time.Date(2026, 1, 15, 10, 0, 0, 0, time.UTC),
		EndTime:   time.Date(2026, 1, 15, 10, 5, 0, 0, time.UTC),
		Duration:  5 * time.Minute,
		TurnCount: 1,
		Messages: []entity.Message{
			{
				Role:          "user",
				Text:          "result",
				ToolUseResult: "Error: EISDIR: illegal operation",
				Timestamp: time.Date(
					2026, 1, 15, 10, 0, 0, 0, time.UTC),
			},
		},
	}

	got := JournalEntryPart(
		s, s.Messages, 0, 1, 1, "base", "")

	if !strings.Contains(got, "Tool error: Error: EISDIR") {
		t.Error("missing CC-level tool error rendering")
	}
}

func TestFormatJournalEntryPart_OriginPrefix(t *testing.T) {
	t.Setenv("TZ", "UTC")

	for _, tc := range []struct {
		origin string
		system bool
	}{
		{"task-notification", true},
		{"human", false},
		{"", false},
	} {
		t.Run("origin_"+tc.origin, func(t *testing.T) {
			s := &entity.Session{
				ID:        "origin-session",
				Slug:      "origin-test",
				Tool:      "claude-code",
				Project:   "myproject",
				StartTime: time.Date(2026, 1, 15, 10, 0, 0, 0, time.UTC),
				EndTime:   time.Date(2026, 1, 15, 10, 5, 0, 0, time.UTC),
				Duration:  5 * time.Minute,
				TurnCount: 1,
				Messages: []entity.Message{
					{
						Role:   "user",
						Text:   "message content",
						Origin: tc.origin,
						Timestamp: time.Date(
							2026, 1, 15, 10, 0, 0, 0, time.UTC),
					},
				},
			}

			got := JournalEntryPart(
				s, s.Messages, 0, 1, 1, "base", "")

			if strings.Contains(got, "[system]") != tc.system {
				t.Errorf("origin %q: [system] prefix = %v, want %v\n%s",
					tc.origin, !tc.system, tc.system, got)
			}
		})
	}
}

func TestFormatJournalEntryPart_Entrypoint(t *testing.T) {
	t.Setenv("TZ", "UTC")

	s := &entity.Session{
		ID:         "ep-session",
		Slug:       "ep-test",
		Tool:       "claude-code",
		Project:    "myproject",
		Entrypoint: "ide",
		StartTime:  time.Date(2026, 1, 15, 10, 0, 0, 0, time.UTC),
		EndTime:    time.Date(2026, 1, 15, 10, 5, 0, 0, time.UTC),
		Duration:   5 * time.Minute,
		TurnCount:  1,
		Messages: []entity.Message{
			{
				Role: "user",
				Text: "Hello",
				Timestamp: time.Date(
					2026, 1, 15, 10, 0, 0, 0, time.UTC),
			},
		},
	}

	got := JournalEntryPart(
		s, s.Messages, 0, 1, 1, "base", "")

	if !strings.Contains(got, "entrypoint: ide") {
		t.Error("missing entrypoint in frontmatter")
	}

	// CLI entrypoint should be omitted.
	s.Entrypoint = "cli"
	got = JournalEntryPart(
		s, s.Messages, 0, 1, 1, "base", "")

	if strings.Contains(got, "entrypoint:") {
		t.Error("cli entrypoint should be omitted")
	}
}

func TestFormatJournalEntryPart_ToolUsageSortedByName(t *testing.T) {
	ts := time.Date(2026, 3, 1, 8, 0, 0, 0, time.UTC)
	s := &entity.Session{
		ID: "tool-order-session-id", Slug: "tool-order",
		Tool: "claude-code", Project: "proj",
		StartTime: ts, EndTime: ts.Add(time.Minute),
		Duration: time.Minute, TurnCount: 1,
		Messages: []entity.Message{{
			Role: "assistant", Timestamp: ts,
			ToolUses: []entity.ToolUse{
				{ID: "t1", Name: "Write"}, {ID: "t2", Name: "Bash"},
				{ID: "t3", Name: "Read"}, {ID: "t4", Name: "Edit"},
				{ID: "t5", Name: "Grep"}, {ID: "t6", Name: "Bash"},
			},
		}},
	}
	want := "## Tool Usage\n\n- Bash: 2\n- Edit: 1\n- Grep: 1\n" +
		"- Read: 1\n- Write: 1\n\n"
	// Map iteration order is random per run; render repeatedly so an
	// unsorted range over the counts map cannot pass by chance.
	for range 20 {
		got := JournalEntryPart(s, s.Messages, 0, 1, 1, "b", "")
		if !strings.Contains(got, want) {
			t.Fatalf("tool usage not sorted by name:\n%s", got)
		}
	}
}

func TestSessionMatchLines_FullID(t *testing.T) {
	for _, id := range []string{"a1", "01a03001-0374-7603-8c61-787b22366b4f"} {
		lines := SessionMatchLines([]*entity.Session{{ID: id}})
		if len(lines) != 1 || !strings.Contains(lines[0], "("+id+")") {
			t.Errorf("SessionMatchLines(%q) = %q, want full ID", id, lines)
		}
	}
}
