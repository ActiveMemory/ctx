//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package extract

import (
	"os"
	"strings"
	"testing"

	"github.com/ActiveMemory/ctx/internal/assets/read/lookup"
	"github.com/ActiveMemory/ctx/internal/config/mcp/cfg"
)

func TestMain(m *testing.M) {
	lookup.Init()
	os.Exit(m.Run())
}

func TestEntryArgsValid(t *testing.T) {
	args := map[string]interface{}{
		"type":    "decision",
		"content": "Use Go",
	}
	typ, content, err := EntryArgs(args)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if typ != "decision" {
		t.Errorf("type = %q, want decision", typ)
	}
	if content != "Use Go" {
		t.Errorf("content = %q, want Use Go", content)
	}
}

func TestEntryArgsMissingType(t *testing.T) {
	args := map[string]interface{}{"content": "ok"}
	_, _, err := EntryArgs(args)
	if err == nil {
		t.Fatal("expected error for missing type")
	}
}

func TestEntryArgsMissingContent(t *testing.T) {
	args := map[string]interface{}{"type": "decision"}
	_, _, err := EntryArgs(args)
	if err == nil {
		t.Fatal("expected error for missing content")
	}
}

func TestEntryArgsTooLong(t *testing.T) {
	args := map[string]interface{}{
		"type":    "decision",
		"content": strings.Repeat("x", cfg.MaxContentLen+1),
	}
	_, _, err := EntryArgs(args)
	if err == nil {
		t.Fatal("expected error for content too long")
	}
}

func TestOptsAllFields(t *testing.T) {
	args := map[string]interface{}{
		"priority":    "high",
		"context":     "ctx",
		"rationale":   "because",
		"consequence": "result",
		"lesson":      "learned",
		"application": "apply",
	}
	opts := Opts(args)
	if opts.Priority != "high" {
		t.Errorf("priority = %q", opts.Priority)
	}
	if opts.Context != "ctx" {
		t.Errorf("context = %q", opts.Context)
	}
	if opts.Rationale != "because" {
		t.Errorf("rationale = %q", opts.Rationale)
	}
	if opts.Consequence != "result" {
		t.Errorf("consequence = %q", opts.Consequence)
	}
	if opts.Lesson != "learned" {
		t.Errorf("lesson = %q", opts.Lesson)
	}
	if opts.Application != "apply" {
		t.Errorf("application = %q", opts.Application)
	}
}

func TestOptsEmpty(t *testing.T) {
	opts := Opts(map[string]interface{}{})
	if opts.Priority != "" {
		t.Error("expected empty priority")
	}
}

func TestSanitizedOpts(t *testing.T) {
	args := map[string]interface{}{
		"context":   "safe text",
		"rationale": "good reason",
	}
	opts, err := SanitizedOpts("task", args)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if opts.Context != "safe text" {
		t.Errorf("context = %q", opts.Context)
	}
}

func TestSanitizedOptsEmpty(t *testing.T) {
	opts, err := SanitizedOpts("task", map[string]interface{}{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if opts.Context != "" || opts.Rationale != "" {
		t.Errorf("expected empty opts, got %+v", opts)
	}
}

func TestSanitizedOptsContextTooLong(t *testing.T) {
	args := map[string]interface{}{
		"context": strings.Repeat("x", cfg.MaxOptsFieldLen+1),
	}
	_, err := SanitizedOpts("task", args)
	if err == nil {
		t.Fatal("expected InputTooLong error for context")
	}
	if !strings.Contains(err.Error(), "context") {
		t.Errorf("error should name field 'context', got %q", err.Error())
	}
}

func TestSanitizedOptsRationaleTooLong(t *testing.T) {
	args := map[string]interface{}{
		"rationale": strings.Repeat("y", cfg.MaxOptsFieldLen+1),
	}
	_, err := SanitizedOpts("task", args)
	if err == nil {
		t.Fatal("expected InputTooLong error for rationale")
	}
	if !strings.Contains(err.Error(), "rationale") {
		t.Errorf("error should name field 'rationale', got %q", err.Error())
	}
}

func TestSanitizedOptsConsequenceTooLong(t *testing.T) {
	args := map[string]interface{}{
		"consequence": strings.Repeat("z", cfg.MaxOptsFieldLen+1),
	}
	_, err := SanitizedOpts("task", args)
	if err == nil {
		t.Fatal("expected InputTooLong error for consequence")
	}
}

func TestSanitizedOptsLessonTooLong(t *testing.T) {
	args := map[string]interface{}{
		"lesson": strings.Repeat("a", cfg.MaxOptsFieldLen+1),
	}
	_, err := SanitizedOpts("task", args)
	if err == nil {
		t.Fatal("expected InputTooLong error for lesson")
	}
}

func TestSanitizedOptsApplicationTooLong(t *testing.T) {
	args := map[string]interface{}{
		"application": strings.Repeat("b", cfg.MaxOptsFieldLen+1),
	}
	_, err := SanitizedOpts("task", args)
	if err == nil {
		t.Fatal("expected InputTooLong error for application")
	}
}

func TestSanitizedOptsFlattensLineFields(t *testing.T) {
	// A line break in the section would forge a task line or a heading
	// in TASKS.md; the tag fields reject one instead
	// (TestSanitizedOptsTagFields). All four drop any other control
	// character and are length-capped.
	long := strings.Repeat("y", cfg.MaxOptsLineLen)
	tag := "x\x00" + long
	opts, err := SanitizedOpts("task", map[string]interface{}{
		"priority": tag,
		"section":  "x\n- [x] forged\r\n" + long,
		"branch":   tag,
		"commit":   tag,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for name, got := range map[string]string{
		"priority": opts.Priority,
		"section":  opts.Section,
		"branch":   opts.Branch,
		"commit":   opts.Commit,
	} {
		if strings.ContainsAny(got, "\x00\r\n") {
			t.Errorf("%s = %q, want a single line without controls",
				name, got)
		}
		if len(got) > cfg.MaxOptsLineLen {
			t.Errorf("%s length = %d, want <= %d",
				name, len(got), cfg.MaxOptsLineLen)
		}
	}
	if !strings.HasPrefix(opts.Section, "x- [x] forged") {
		t.Errorf("section = %q, want the text kept on one line",
			opts.Section)
	}
}

// Priority, branch, and commit are written as "#name:value" tags in a
// task line: surrounding whitespace is trimmed, and inner whitespace,
// which would end the tag and start another, is rejected, not joined:
// tabs, line breaks, and Unicode spaces included. A "#" without a
// space before it starts no tag (feat#12 is a valid branch name). The
// section is a heading, not a tag: trimmed, it keeps its inner spaces.
func TestSanitizedOptsTagFields(t *testing.T) {
	for _, name := range []string{"priority", "branch", "commit"} {
		opts, err := SanitizedOpts("task", map[string]interface{}{
			name: " feat#12\n",
		})
		if err != nil {
			t.Fatalf("%s: unexpected error: %v", name, err)
		}
		got := map[string]string{
			"priority": opts.Priority,
			"branch":   opts.Branch,
			"commit":   opts.Commit,
		}[name]
		if got != "feat#12" {
			t.Errorf("%s = %q, want %q", name, got, "feat#12")
		}
		for _, spaced := range []string{
			"main #priority:high", "main\u00a0#priority:high",
			"main\t#priority:high", "a\nb",
		} {
			_, err = SanitizedOpts("task",
				map[string]interface{}{name: spaced})
			if err == nil || !strings.Contains(err.Error(), name) {
				t.Errorf("%s = %q: want a whitespace error naming it, got %v",
					name, spaced, err)
			}
		}
	}
	for section, want := range map[string]string{
		"Phase 1": "Phase 1", " Misc \t": "Misc", "   ": "",
	} {
		opts, err := SanitizedOpts("task",
			map[string]interface{}{"section": section})
		if err != nil || opts.Section != want {
			t.Errorf("section %q = %q (%v), want %q",
				section, opts.Section, err, want)
		}
	}
}

// Only a task line stores priority, branch, and commit, so for any
// other entry, a theme declaration included, whitespace in them fails
// nothing.
func TestSanitizedOptsUnusedTagFields(t *testing.T) {
	for _, c := range []struct{ entryType, section string }{
		{"decision", ""}, {"learning", ""}, {"convention", ""},
		{"complete", ""}, {"task", "Themes"},
	} {
		opts, err := SanitizedOpts(c.entryType, map[string]interface{}{
			"section": c.section, "priority": " a b ",
			"branch": "a b", "commit": "a\tb",
		})
		if err != nil {
			t.Errorf("%s/%q: unexpected error: %v",
				c.entryType, c.section, err)
		}
		if opts.Priority != "a b" || opts.Commit != "ab" {
			t.Errorf("%s/%q: priority %q, commit %q, want trimmed"+
				" and flattened", c.entryType, c.section,
				opts.Priority, opts.Commit)
		}
	}
}

func TestSanitizedOptsAtBoundary(t *testing.T) {
	// Exactly MaxOptsFieldLen bytes — must be accepted.
	args := map[string]interface{}{
		"rationale": strings.Repeat("ok", cfg.MaxOptsFieldLen/2),
	}
	_, err := SanitizedOpts("task", args)
	if err != nil {
		t.Errorf("boundary value rejected: %v", err)
	}
}
