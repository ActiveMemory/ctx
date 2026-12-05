//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package dream

import (
	"testing"

	"github.com/ActiveMemory/ctx/internal/config/claude"
	"github.com/ActiveMemory/ctx/internal/entity"
)

func TestEpisodeFilter(t *testing.T) {
	t.Run("shell_and_edit_tools", func(t *testing.T) {
		for _, name := range []string{
			"Bash", "exec", "exec_command", "SHELL", "local_shell_call",
			"run_command", "terminal", "shell_command",
		} {
			if !shellTool(name) {
				t.Errorf("shellTool(%q) = false, want true", name)
			}
			if editTool(name) {
				t.Errorf("editTool(%q) = true, want false", name)
			}
		}
		for _, name := range []string{
			"Edit", "Write", "MultiEdit", "NotebookEdit", "apply_patch",
			"str_replace", "str_replace_editor", "edit_file", "write_file",
			"patch",
		} {
			if !editTool(name) {
				t.Errorf("editTool(%q) = false, want true", name)
			}
			if shellTool(name) {
				t.Errorf("shellTool(%q) = true, want false", name)
			}
		}
	})

	t.Run("boolean_probe", func(t *testing.T) {
		cases := []struct {
			name    string
			tool    string
			cmd     string
			errText string
			want    bool
		}{
			{
				name: "rg_no_match",
				tool: "Bash",
				cmd:  "rg pattern internal/",
				want: true,
			},
			{
				name: "codex_exec_rg_probe",
				tool: "exec",
				cmd:  "rg foo",
				want: true,
			},
			{
				name: "grep_no_match",
				tool: "Bash",
				cmd:  "grep -rn needle .",
				want: true,
			},
			{
				name: "git_grep",
				tool: "Bash",
				cmd:  "git grep foo",
				want: true,
			},
			{
				name: "git_check_ignore",
				tool: "Bash",
				cmd:  "git check-ignore dreams/episodes/s1.json",
				want: true,
			},
			{
				name: "git_diff_quiet",
				tool: "Bash",
				cmd:  "git diff --quiet",
				want: true,
			},
			{
				name: "git_diff_exit_code_with_global_flag",
				tool: "Bash",
				cmd:  "git -C /repo diff --exit-code HEAD",
				want: true,
			},
			{
				name: "test_f",
				tool: "Bash",
				cmd:  "test -f go.mod",
				want: true,
			},
			{
				name: "bracket_dir_check",
				tool: "Bash",
				cmd:  "[ -d .context ]",
				want: true,
			},
			{
				name: "double_bracket_check",
				tool: "Bash",
				cmd:  "[[ -e README.md ]]",
				want: true,
			},
			{
				name: "which_lookup",
				tool: "Bash",
				cmd:  "which golangci-lint",
				want: true,
			},
			{
				name: "command_v",
				tool: "Bash",
				cmd:  "command -v rg",
				want: true,
			},
			{
				name: "env_prefixed_rg",
				tool: "Bash",
				cmd:  "FOO=1 rg bar internal/",
				want: true,
			},
			{
				name: "powershell_test_path",
				tool: "run_command",
				cmd:  "Test-Path D:\\proj\\go.mod",
				want: true,
			},
			{
				name: "read_only_grep_tool",
				tool: "Grep",
				cmd:  "needle",
				want: true,
			},
			{
				name: "quoted_operator_inside_rg",
				tool: "Bash",
				cmd:  `rg "foo && bar" internal/`,
				want: true,
			},
			{
				name:    "rg_bad_flag_fatal_error",
				tool:    "Bash",
				cmd:     "rg --bad-flag foo",
				errText: "error: unexpected argument '--bad-flag' found",
				want:    false,
			},
			{
				name:    "missing_binary_fatal_error",
				tool:    "Bash",
				cmd:     "rg foo",
				errText: "bash: rg: command not found",
				want:    false,
			},
			{
				name:    "go_test_failure",
				tool:    "Bash",
				cmd:     "go test ./...",
				errText: "FAIL github.com/ActiveMemory/ctx/internal/dream",
				want:    false,
			},
			{
				name:    "git_push_failure",
				tool:    "Bash",
				cmd:     "git push origin main",
				errText: "rejected non-fast-forward",
				want:    false,
			},
			{
				name:    "compound_probe_and_test",
				tool:    "Bash",
				cmd:     "rg foo && go test ./...",
				errText: "FAIL",
				want:    false,
			},
			{
				name:    "edit_tool_not_probe",
				tool:    "Edit",
				cmd:     "internal/dream/types.go",
				errText: "old_string not found",
				want:    false,
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				got := booleanProbe(tc.tool, tc.cmd, tc.errText)
				if got != tc.want {
					t.Errorf(
						"booleanProbe(%q, %q, %q) = %v, want %v",
						tc.tool, tc.cmd, tc.errText, got, tc.want,
					)
				}
			})
		}
	})

	t.Run("healthy_one_step_tdd", func(t *testing.T) {
		cases := []struct {
			name     string
			fails    int
			edits    int
			resolved bool
			pivoted  bool
			want     bool
		}{
			{"clean_tdd_loop", 1, 1, true, false, true},
			{"two_failures", 2, 1, true, false, false},
			{"pivoted_resolution", 1, 1, true, true, false},
			{"unresolved", 1, 1, false, false, false},
			{"two_edits", 1, 2, true, false, false},
			{"zero_edits", 1, 0, true, false, false},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				got := healthyOneStepTDD(
					tc.fails, tc.edits, tc.resolved, tc.pivoted,
				)
				if got != tc.want {
					t.Errorf(
						"healthyOneStepTDD(%d, %d, %v, %v) = %v, want %v",
						tc.fails, tc.edits, tc.resolved, tc.pivoted, got, tc.want,
					)
				}
			})
		}
	})

	t.Run("session_wrapped_up", func(t *testing.T) {
		cases := []struct {
			name string
			sess *entity.Session
			want bool
		}{
			{
				name: "nil_session",
				sess: nil,
				want: false,
			},
			{
				name: "user_slash_command",
				sess: &entity.Session{
					Messages: []entity.Message{
						{Role: claude.RoleUser, Text: "/ctx-wrap-up"},
					},
				},
				want: true,
			},
			{
				name: "claude_command_name_tag",
				sess: &entity.Session{
					Messages: []entity.Message{
						{
							Role: claude.RoleUser,
							Text: "<command-name>/ctx-wrap-up</command-name>",
						},
					},
				},
				want: true,
			},
			{
				name: "skill_tool_call",
				sess: &entity.Session{
					Messages: []entity.Message{
						{
							Role: claude.RoleAssistant,
							ToolUses: []entity.ToolUse{{
								Name:  "Skill",
								Input: `{"skill": "ctx-wrap-up"}`,
							}},
						},
					},
				},
				want: true,
			},
			{
				name: "shell_handover_write_json",
				sess: &entity.Session{
					Messages: []entity.Message{
						{
							Role: claude.RoleAssistant,
							ToolUses: []entity.ToolUse{{
								Name:  "Bash",
								Input: `{"command": "ctx handover write --summary 'done' --next 'ship'"}`,
							}},
						},
					},
				},
				want: true,
			},
			{
				name: "shell_handover_write_argv",
				sess: &entity.Session{
					Messages: []entity.Message{
						{
							Role: claude.RoleAssistant,
							ToolUses: []entity.ToolUse{{
								Name:  "local_shell_call",
								Input: `{"command": ["bash", "-lc", "ctx handover write --summary x --next y"]}`,
							}},
						},
					},
				},
				want: true,
			},
			{
				name: "casual_prose_not_wrap_up",
				sess: &entity.Session{
					Messages: []entity.Message{
						{Role: claude.RoleUser, Text: "let's wrap up later after tests pass"},
						{
							Role: claude.RoleAssistant,
							ToolUses: []entity.ToolUse{{
								Name:  "Bash",
								Input: `{"command": "rg 'ctx handover write' internal/"}`,
							}},
						},
					},
				},
				want: false,
			},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				if got := sessionWrappedUp(tc.sess); got != tc.want {
					t.Errorf("sessionWrappedUp = %v, want %v", got, tc.want)
				}
			})
		}
	})

	t.Run("verification_command", func(t *testing.T) {
		cases := []struct {
			name    string
			tool    string
			cmd     string
			isError bool
			wantCmd string
			wantOK  bool
		}{
			{
				name:    "green_go_test",
				tool:    "Bash",
				cmd:     "go test ./internal/dream",
				wantCmd: "go test ./internal/dream",
				wantOK:  true,
			},
			{
				name:    "codex_exec_go_test",
				tool:    "exec",
				cmd:     "go test ./...",
				wantCmd: "go test ./...",
				wantOK:  true,
			},
			{
				name:    "posix_env_go_test",
				tool:    "Bash",
				cmd:     "CGO_ENABLED=0 go test ./...",
				wantCmd: "go test ./...",
				wantOK:  true,
			},
			{
				name:    "powershell_env_go_build",
				tool:    "run_command",
				cmd:     `$env:CGO_ENABLED = "0"; go build ./...`,
				wantCmd: "go build ./...",
				wantOK:  true,
			},
			{
				name:    "golangci_lint",
				tool:    "Bash",
				cmd:     "golangci-lint run",
				wantCmd: "golangci-lint run",
				wantOK:  true,
			},
			{
				name:    "pytest",
				tool:    "exec_command",
				cmd:     "pytest -q tests/",
				wantCmd: "pytest -q tests/",
				wantOK:  true,
			},
			{
				name:    "npm_test",
				tool:    "Bash",
				cmd:     "npm test",
				wantCmd: "npm test",
				wantOK:  true,
			},
			{
				name:    "cargo_test",
				tool:    "Bash",
				cmd:     "cargo test --workspace",
				wantCmd: "cargo test --workspace",
				wantOK:  true,
			},
			{
				name:    "ctx_drift",
				tool:    "Bash",
				cmd:     "ctx drift",
				wantCmd: "ctx drift",
				wantOK:  true,
			},
			{
				name:    "red_go_test_rejected",
				tool:    "Bash",
				cmd:     "go test ./...",
				isError: true,
				wantCmd: "",
				wantOK:  false,
			},
			{
				name:    "git_status_not_verification",
				tool:    "Bash",
				cmd:     "git status",
				wantCmd: "",
				wantOK:  false,
			},
			{
				name:    "edit_tool_not_verification",
				tool:    "Edit",
				cmd:     "go test ./...",
				wantCmd: "",
				wantOK:  false,
			},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				gotCmd, gotOK := verificationCommand(
					tc.tool, tc.cmd, tc.isError,
				)
				if gotOK != tc.wantOK || gotCmd != tc.wantCmd {
					t.Errorf(
						"verificationCommand(%q, %q, %v) = (%q, %v), want (%q, %v)",
						tc.tool, tc.cmd, tc.isError,
						gotCmd, gotOK, tc.wantCmd, tc.wantOK,
					)
				}
			})
		}
	})
}
