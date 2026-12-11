//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package server

import (
	"strings"
	"testing"

	"github.com/ActiveMemory/ctx/internal/config/ctx"
)

// A space in a tag value would end the tag and add another one.
func TestToolAddRejectsSpacedProvenance(t *testing.T) {
	for _, tool := range []string{"ctx_add", "ctx_watch_update"} {
		for _, branch := range []string{"main #priority:high", "a b"} {
			t.Run(tool+"/"+branch, func(t *testing.T) {
				srv, contextDir := newTestServer(t)
				result := callTool(t, srv, tool, map[string]interface{}{
					"type": "task", "content": "Spaced branch",
					"section": "Misc", "session_id": "test1234",
					"branch": branch, "commit": "abc1234",
				})
				if !result.IsError {
					t.Fatalf("expected a whitespace error, got: %s",
						result.Content[0].Text)
				}
				if !strings.Contains(result.Content[0].Text, "branch") {
					t.Errorf("want the error to name branch, got: %s",
						result.Content[0].Text)
				}
				tasks := readContext(t, contextDir, ctx.Task)
				if strings.Contains(tasks, "Spaced branch") {
					t.Error("task written despite the rejected branch")
				}
			})
		}
	}
}

// Only a task line stores priority, branch, and commit, so an entry
// that ignores them succeeds whatever they hold.
func TestToolEntryIgnoresUnusedTagFields(t *testing.T) {
	srv, contextDir := newTestServer(t)
	result := callTool(t, srv, "ctx_watch_update", map[string]interface{}{
		"type": "complete", "content": "Build MCP server", "branch": "a b",
	})
	if result.IsError {
		t.Fatalf("unexpected tool error: %s", result.Content[0].Text)
	}
	tasks := readContext(t, contextDir, ctx.Task)
	if !strings.Contains(tasks, "- [x] Build MCP server") {
		t.Errorf("task not marked complete:\n%s", tasks)
	}
	result = callTool(t, srv, "ctx_add", map[string]interface{}{
		"type": "convention", "content": "Spaced tags ignored",
		"priority": "a b", "branch": "a b", "commit": "a b",
	})
	if result.IsError {
		t.Fatalf("unexpected tool error: %s", result.Content[0].Text)
	}
	conventions := readContext(t, contextDir, ctx.Convention)
	if !strings.Contains(conventions, "Spaced tags ignored") {
		t.Errorf("convention not written:\n%s", conventions)
	}
}

// A section is trimmed: a padded name lands under the existing
// heading instead of opening a second one.
func TestToolAddTrimsSection(t *testing.T) {
	srv, contextDir := newTestServer(t)
	for _, section := range []string{"Misc", "Misc ", " Misc\t"} {
		result := callTool(t, srv, "ctx_add", map[string]interface{}{
			"type": "task", "content": "Task in [" + section + "]",
			"section": section, "session_id": "test1234",
			"branch": "main", "commit": "abc1234",
		})
		if result.IsError {
			t.Fatalf("section %q: unexpected tool error: %s",
				section, result.Content[0].Text)
		}
	}
	tasks := readContext(t, contextDir, ctx.Task)
	if n := strings.Count(tasks, "### "); n != 1 {
		t.Errorf("want one section heading, got %d:\n%s", n, tasks)
	}
	if !strings.Contains(tasks, "### Misc\n") {
		t.Errorf("want the heading ### Misc, got:\n%s", tasks)
	}
}

// A blank section is an omitted one: a task fails as it does without
// one, and a convention lands in the section an omitted one picks,
// never under an empty heading.
func TestToolEntryBlankSection(t *testing.T) {
	for _, tool := range []string{"ctx_add", "ctx_watch_update"} {
		t.Run(tool, func(t *testing.T) {
			srv, contextDir := newTestServer(t)
			task := map[string]interface{}{
				"type": "task", "content": "Blank section",
				"session_id": "test1234", "branch": "main",
				"commit": "abc1234",
			}
			omitted := callTool(t, srv, tool, task)
			task["section"] = "   "
			blank := callTool(t, srv, tool, task)
			if !blank.IsError ||
				blank.Content[0].Text != omitted.Content[0].Text {
				t.Errorf("blank section: got %q, want the omitted-section"+
					" error %q", blank.Content[0].Text,
					omitted.Content[0].Text)
			}
			tasks := readContext(t, contextDir, ctx.Task)
			if strings.Contains(tasks, "Blank section") {
				t.Errorf("task written under a blank section:\n%s", tasks)
			}
			for _, section := range []string{"", "   "} {
				convention := map[string]interface{}{
					"type": "convention", "content": "Rule [" + section + "]",
				}
				if section != "" {
					convention["section"] = section
				}
				result := callTool(t, srv, tool, convention)
				if result.IsError {
					t.Fatalf("section %q: unexpected tool error: %s",
						section, result.Content[0].Text)
				}
			}
			conventions := readContext(t, contextDir, ctx.Convention)
			if n := strings.Count(conventions, "\n## "); n != 1 {
				t.Errorf("want one section heading, got %d:\n%s",
					n, conventions)
			}
		})
	}
}
