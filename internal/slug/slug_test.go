//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package slug

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/ActiveMemory/ctx/internal/config/journal"
	"github.com/ActiveMemory/ctx/internal/entity"
)

func TestSlugifyTitle(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"empty string", "", ""},
		{"simple title", "Fix Authentication Bug", "fix-authentication-bug"},
		{
			"with punctuation",
			"Hello, World! How's it going?",
			"hello-world-how-s-it-going",
		},
		{"leading/trailing spaces", "  hello world  ", "hello-world"},
		{"unicode characters", "café résumé naïve", "caf-r-sum-na-ve"},
		{"unicode CJK", "修复认证错误", ""},
		{"single word", "refactor", "refactor"},
		{"numbers", "Add OAuth2 support for v3 API", "add-oauth2-support-for-v3-api"},
		{"consecutive special chars", "hello---world!!!test", "hello-world-test"},
		{"all punctuation", "!@#$%^&*()", ""},
		{
			"truncated FirstUserMsg suffix",
			"implement the feature...",
			"implement-the-feature",
		},
		{
			"very long title truncates on word boundary",
			"This is an extremely long title that" +
				" should be truncated on a word" +
				" boundary somewhere around" +
				" fifty characters",
			"this-is-an-extremely-long-title-that-should-be",
		},
		{
			"long title no good break point",
			strings.Repeat("a", 60),
			strings.Repeat("a", 50),
		},
		{"just hey", "hey", "hey"},
		{
			"mixed case",
			"Fix README.md Formatting Issues",
			"fix-readme-md-formatting-issues",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FromTitle(tt.input)
			if got != tt.want {
				t.Errorf("FromTitle(%q) = %q, want %q", tt.input, got, tt.want)
			}
			// Slug must not exceed max length.
			if len(got) > journal.TitleSlugMaxLen {
				t.Errorf(
					"FromTitle(%q) length %d exceeds max %d",
					tt.input, len(got),
					journal.TitleSlugMaxLen,
				)
			}
		})
	}
}

func TestCleanTitle(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"simple", "Fix Authentication Bug", "Fix Authentication Bug"},
		{
			"with newlines",
			"Implement plan:\n\n# Title\n\nDetails",
			"Implement plan: # Title Details",
		},
		{"with tabs", "Hello\tworld", "Hello world"},
		{"leading/trailing whitespace", "  hello  ", "hello"},
		{"truncation suffix", "some long text...", "some long text"},
		{"consecutive spaces", "hello    world", "hello world"},
		{"empty", "", ""},
		{
			"long title truncated on word boundary",
			"We are debugging the new journal" +
				" enrichment and creation flow and" +
				" the rendering still breaks" +
				" around line 37",
			"We are debugging the new journal enrichment and creation flow and the",
		},
		{
			"title at exactly 75 chars is not truncated",
			strings.Repeat("x ", 37) + "y",
			strings.Repeat("x ", 37) + "y",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CleanTitle(tt.input)
			if got != tt.want {
				t.Errorf("CleanTitle(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestPath(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"empty", "", ""},
		{"plain word", "cursor", "cursor"},
		{"two words become hyphen", "Cursor Hooks", "cursor-hooks"},
		{
			"vendor slash topic preserved",
			"cursor/hooks", "cursor/hooks",
		},
		{
			"vendor slash topic with spaces",
			"cursor / hooks", "cursor-/-hooks",
		},
		{
			"strips punctuation but keeps slash",
			"Cursor: Hooks!", "cursor-hooks",
		},
		{"trims leading slash", "/cursor/hooks", "cursor/hooks"},
		{"trims trailing slash", "cursor/hooks/", "cursor/hooks"},
		{
			"trims surrounding hyphens",
			"---cursor---", "cursor",
		},
		{"unicode falls out", "café", "caf"},
		{"all punctuation collapses to empty", "!!!", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Path(tt.input)
			if got != tt.want {
				t.Errorf("Path(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestTitleSlug_FallbackHierarchy(t *testing.T) {
	tests := []struct {
		name          string
		session       *entity.Session
		existingTitle string
		wantSlug      string
		wantTitle     string
	}{
		{
			name: "prefers existingTitle",
			session: &entity.Session{
				ID:           "abc12345-full-uuid",
				Slug:         "random-slug",
				FirstUserMsg: "implement auth",
			},
			existingTitle: "Fix Authentication Bug",
			wantSlug:      "fix-authentication-bug",
			wantTitle:     "Fix Authentication Bug",
		},
		{
			name: "falls back to FirstUserMsg",
			session: &entity.Session{
				ID:           "abc12345-full-uuid",
				Slug:         "random-slug",
				FirstUserMsg: "implement the new auth system",
			},
			existingTitle: "",
			wantSlug:      "implement-the-new-auth-system",
			wantTitle:     "implement the new auth system",
		},
		{
			name: "FirstUserMsg with newlines gets cleaned",
			session: &entity.Session{
				ID:           "abc12345-full-uuid",
				Slug:         "random-slug",
				FirstUserMsg: "Implement plan:\n\n# Title...",
			},
			existingTitle: "",
			wantSlug:      "implement-plan-title",
			wantTitle:     "Implement plan: # Title",
		},
		{
			name: "falls back to Slug",
			session: &entity.Session{
				ID:           "abc12345-full-uuid",
				Slug:         "gleaming-wobbling-sutherland",
				FirstUserMsg: "",
			},
			existingTitle: "",
			wantSlug:      "gleaming-wobbling-sutherland",
			wantTitle:     "",
		},
		{
			name: "falls back to short ID",
			session: &entity.Session{
				ID:           "abc12345-full-uuid",
				Slug:         "",
				FirstUserMsg: "",
			},
			existingTitle: "",
			wantSlug:      "abc12345",
			wantTitle:     "",
		},
		{
			name: "existingTitle all punctuation falls through",
			session: &entity.Session{
				ID:           "abc12345-full-uuid",
				Slug:         "fallback-slug",
				FirstUserMsg: "hello world",
			},
			existingTitle: "!@#$%",
			wantSlug:      "hello-world",
			wantTitle:     "hello world",
		},
		{
			name: "FirstUserMsg all punctuation falls to Slug",
			session: &entity.Session{
				ID:           "abc12345-full-uuid",
				Slug:         "fallback-slug",
				FirstUserMsg: "...",
			},
			existingTitle: "",
			wantSlug:      "fallback-slug",
			wantTitle:     "",
		},
		{
			name: "short ID when ID is short",
			session: &entity.Session{
				ID:           "abc",
				Slug:         "",
				FirstUserMsg: "",
			},
			existingTitle: "",
			wantSlug:      "abc",
			wantTitle:     "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotSlug, gotTitle := ForTitle(tt.session, tt.existingTitle)
			if gotSlug != tt.wantSlug {
				t.Errorf("ForTitle() slug = %q, want %q", gotSlug, tt.wantSlug)
			}
			if gotTitle != tt.wantTitle {
				t.Errorf("ForTitle() title = %q, want %q", gotTitle, tt.wantTitle)
			}
		})
	}
}

func TestForTitle_FallbackSlugIsPathSafe(t *testing.T) {
	tests := []struct {
		name string
		slug string
		want string
	}{
		{"safe title kept", "My Chat", "My Chat"},
		{"non-ASCII title kept", "認証エラーを修正", "認証エラーを修正"},
		{"trailing dot kept", "Fix bug.", "Fix bug."},
		{"slash and colon", "Fix /api/v1: crash", "Fix -api-v1- crash"},
		{"traversal", "../../escape", "..-..-escape"},
		{"windows reserved", `a\b*c?d"e<f>g|h`, "a-b-c-d-e-f-g-h"},
		{"control characters", "a\nb\tc\x00d\x7fe", "a-b-c-d-e"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &entity.Session{
				ID:           "c0ffee12-full-uuid",
				Slug:         tt.slug,
				FirstUserMsg: "認証エラー 🎉",
			}
			gotSlug, gotTitle := ForTitle(s, "")
			if gotSlug != tt.want {
				t.Errorf("ForTitle() slug = %q, want %q", gotSlug, tt.want)
			}
			if gotTitle != "" {
				t.Errorf("ForTitle() title = %q, want empty", gotTitle)
			}
		})
	}
}

func TestForTitle_ShortIDFallbackIsPathSafe(t *testing.T) {
	s := &entity.Session{ID: "fix:auth/x-uuid", FirstUserMsg: "認証エラー 🎉"}
	gotSlug, _ := ForTitle(s, "")
	if gotSlug != "fix-auth" {
		t.Errorf("ForTitle() slug = %q, want %q", gotSlug, "fix-auth")
	}
}

func TestForTitle_LongFallbackSlugCapped(t *testing.T) {
	maxLen := journal.TitleSlugMaxLen
	tests := []struct {
		name string
		slug string
		want string
	}{
		{
			name: "no hyphen cuts at rune cap",
			slug: strings.Repeat("a", 240),
			want: strings.Repeat("a", maxLen),
		},
		{
			name: "hyphen boundary preferred within cap",
			slug: "alpha-beta-gamma-delta-epsilon-zeta-eta-theta-iota-kappa",
			want: "alpha-beta-gamma-delta-epsilon-zeta-eta-theta",
		},
		{
			name: "trailing hyphens trimmed before cap",
			slug: strings.Repeat("b", 40) + "---" + strings.Repeat("c", 20),
			want: strings.Repeat("b", 40),
		},
		{
			name: "multibyte runes cut on rune boundary",
			slug: strings.Repeat("認", maxLen+15),
			want: strings.Repeat("認", maxLen),
		},
		{
			name: "all hyphens stays non-empty at cap",
			slug: strings.Repeat("-", maxLen+10),
			want: strings.Repeat("-", maxLen),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &entity.Session{
				ID:           "c0ffee12-full-uuid",
				Slug:         tt.slug,
				FirstUserMsg: "認証エラー 🎉",
			}
			gotSlug, gotTitle := ForTitle(s, "")
			if gotTitle != "" {
				t.Errorf("ForTitle() title = %q, want empty", gotTitle)
			}
			if !utf8.ValidString(gotSlug) {
				t.Errorf("ForTitle() slug is not valid UTF-8: %q", gotSlug)
			}
			if utf8.RuneCountInString(gotSlug) > maxLen {
				t.Errorf("ForTitle() slug rune count %d > %d",
					utf8.RuneCountInString(gotSlug), maxLen)
			}
			if gotSlug != tt.want {
				t.Errorf("ForTitle() slug = %q, want %q", gotSlug, tt.want)
			}
		})
	}
}
