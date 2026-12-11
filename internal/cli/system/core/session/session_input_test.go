//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package session

import "testing"

// TestReadInput_ToolCommand pins where the shell command of a tool
// hook comes from. Claude Code sends tool_input.command; GitHub
// Copilot CLI's camelCase preToolUse and postToolUse events send
// toolArgs, which GitHub types unknown: an object, or a string that
// holds the JSON of one. Anything else leaves the command empty.
func TestReadInput_ToolCommand(t *testing.T) {
	const camel = `{"sessionId":"cop-1","timestamp":1,"cwd":".",` +
		`"toolName":"bash","toolArgs":`
	cases := []struct {
		name  string
		stdin string
		want  string
	}{
		{
			"claude code tool_input",
			`{"session_id":"abc","tool_input":{"command":"./ctx status"}}`,
			"./ctx status",
		},
		{
			"copilot cli toolArgs as a JSON string",
			camel + `"{\"command\":\"./ctx status\",\"description\":\"d\"}"}`,
			"./ctx status",
		},
		{
			"copilot cli toolArgs as an object",
			camel + `{"command":"go run ./cmd/ctx status"}}`,
			"go run ./cmd/ctx status",
		},
		{
			"tool_input wins over toolArgs",
			`{"tool_input":{"command":"first"},` +
				`"toolArgs":{"command":"second"}}`,
			"first",
		},
		{"toolArgs without a command", camel + `{"path":"a.go"}}`, ""},
		{"toolArgs string that is not JSON", camel + `"ls -la"}`, ""},
		{"toolArgs of another type", camel + `[1,2]}`, ""},
		{"toolArgs null", camel + `null}`, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ReadInput(stdinWith(t, tc.stdin), "").ToolInput.Command
			if got != tc.want {
				t.Fatalf("command = %q, want %q", got, tc.want)
			}
		})
	}
}
