//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package claude

import (
	"testing"

	readClaude "github.com/ActiveMemory/ctx/internal/assets/read/claude"
	"github.com/ActiveMemory/ctx/internal/config/marker"
)

func TestImports(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    bool
	}{
		{"own line", "# Notes\n\n@AGENTS.md\n", true},
		{"leading spaces", "  @AGENTS.md\n", true},
		{"CRLF", "# Notes\r\n\r\n@AGENTS.md\r\n", true},
		{"dot slash", "@./AGENTS.md\n", true},
		{"no trailing newline", "# Notes\n@AGENTS.md", true},
		{"inline import", "See @AGENTS.md for the rules.\n", true},
		{"after a code span", "Run `ctx init`, then @AGENTS.md\n", true},
		{"after a fenced block", "```\n@x.md\n```\n@AGENTS.md\n", true},
		{"other file", "@docs/AGENTS.md\n", false},
		{"no import", "# Notes\n\nAGENTS.md\n", false},
		{"inside a word", "mail@AGENTS.md\n", false},
		{"fenced block", "```text\n@AGENTS.md\n```\n", false},
		{"CRLF fenced block", "```\r\n@AGENTS.md\r\n```\r\n", false},
		{"tilde fence", "~~~\n@AGENTS.md\n~~~\n", false},
		{"unclosed fence", "```\n@AGENTS.md\n", false},
		{"code span", "Write `@AGENTS.md` to import it.\n", false},
		{"double backtick span", "``@AGENTS.md``\n", false},
		{"HTML comment", "<!-- @AGENTS.md -->\n", false},
		{"inline HTML comment", "See <!-- @AGENTS.md --> notes.\n", false},
		{"multi-line HTML comment", "<!--\nold:\n@AGENTS.md\n-->\n", false},
		{"CRLF multi-line HTML comment",
			"<!--\r\n@AGENTS.md\r\n-->\r\n", false},
		{"unclosed HTML comment", "<!-- notes\n@AGENTS.md\n", false},
		{"comment closing before it", "<!--\nnotes\n-->\n@AGENTS.md\n", true},
		{"after a comment on the line", "<!-- a --> @AGENTS.md\n", true},
		{"after a comment closing on the line",
			"<!--\nnotes --> @AGENTS.md\n", true},
		{"between two comments", "<!-- a --> @AGENTS.md <!-- b -->\n", true},
		{"comment opener in a code span", "`<!--` and @AGENTS.md\n", true},
		{"comment opener in a fenced block",
			"```\n<!--\n```\n@AGENTS.md\n", true},
		{"fence inside a comment", "<!--\n```\n-->\n@AGENTS.md\n", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Imports(tt.content, "AGENTS.md"); got != tt.want {
				t.Errorf("Imports(%q) = %v, want %v", tt.content, got, tt.want)
			}
		})
	}
}

// TestImportsShippedBridge verifies that the bridge ctx init writes,
// whose import follows a multi-line HTML comment, counts as an
// import.
func TestImportsShippedBridge(t *testing.T) {
	bridge, readErr := readClaude.Md()
	if readErr != nil {
		t.Fatal(readErr)
	}
	if !Imports(string(bridge), "AGENTS.md") {
		t.Errorf("the CLAUDE.md template does not import AGENTS.md:\n%s",
			bridge)
	}
}

func TestAgentsMarked(t *testing.T) {
	block := marker.AgentsStart + "\nctx\n" + marker.AgentsEnd + "\n"
	tests := []struct {
		name    string
		content string
		want    bool
	}{
		{"both markers", "# Rules\n\n" + block, true},
		{"CRLF", "# Rules\r\n\r\n" + marker.AgentsStart + "\r\nctx\r\n" +
			marker.AgentsEnd + "\r\n", true},
		{"start only", marker.AgentsStart + "\nctx\n", false},
		{"no markers", "# Rules\n", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := AgentsMarked(tt.content); got != tt.want {
				t.Errorf("AgentsMarked(%q) = %v, want %v", tt.content, got, tt.want)
			}
		})
	}
}
