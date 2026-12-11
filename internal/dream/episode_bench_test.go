//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package dream_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	cfgDream "github.com/ActiveMemory/ctx/internal/config/dream"
	cfgSession "github.com/ActiveMemory/ctx/internal/config/session"
	"github.com/ActiveMemory/ctx/internal/dream"
	"github.com/ActiveMemory/ctx/internal/journal/parser"
)

const (
	benchProjRoot = "/home/dev/work/ctx"
	benchHomeDir  = "/home/dev"

	// Measurement gate thresholds from task T21 of
	// specs/plans/ctx-dream-session-distill.md.
	benchMinCompressionRatio = 0.90
	benchMaxTotalDuration    = 200 * time.Millisecond
)

// benchSessionCase describes one realistic fixture session in the
// 10-session measurement corpus along with its expected classification
// and detailed digest assertions.
type benchSessionCase struct {
	name       string
	filename   string
	tool       string
	wantSignal bool
	build      func() []string
	check      func(t *testing.T, d dream.EpisodeDigest, rawJSON string)
}

// claudeTranscriptBuilder constructs authentic Claude Code JSONL
// transcript lines with UUID chains, timestamps, usage metadata,
// file-history snapshots, tool_use/tool_result pairs, and system
// reminders.
type claudeTranscriptBuilder struct {
	t         testing.TB
	sessionID string
	cwd       string
	branch    string
	version   string
	ts        time.Time
	seq       int
	lastUUID  string
	lines     []string
}

func newClaudeBuilder(
	t testing.TB, sessionID, branch string, start time.Time,
) *claudeTranscriptBuilder {
	t.Helper()
	return &claudeTranscriptBuilder{
		t:         t,
		sessionID: sessionID,
		cwd:       benchProjRoot,
		branch:    branch,
		version:   "2.1.90",
		ts:        start,
	}
}

func (b *claudeTranscriptBuilder) nextMeta() (string, string, string) {
	b.seq++
	b.ts = b.ts.Add(4 * time.Second)
	id := fmt.Sprintf("%s-ev-%03d", b.sessionID, b.seq)
	parent := b.lastUUID
	b.lastUUID = id
	return id, parent, b.ts.UTC().Format(time.RFC3339)
}

func (b *claudeTranscriptBuilder) appendJSON(v any) {
	b.t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		b.t.Fatalf("marshal claude fixture line: %v", err)
	}
	b.lines = append(b.lines, string(raw))
}

func (b *claudeTranscriptBuilder) addSnapshot(files ...string) {
	tracked := make(map[string]map[string]any, len(files))
	for _, f := range files {
		tracked[f] = map[string]any{
			"backupFileName": nil,
			"version":        1,
			"backupTime":     b.ts.UTC().Format(time.RFC3339),
		}
	}
	b.appendJSON(map[string]any{
		"type":      "file-history-snapshot",
		"messageId": fmt.Sprintf("%s-snap-%03d", b.sessionID, b.seq+1),
		"snapshot": map[string]any{
			"trackedFileBackups": tracked,
			"timestamp":          b.ts.UTC().Format(time.RFC3339),
		},
	})
}

func (b *claudeTranscriptBuilder) addUser(text string) {
	b.addUserRecord(text, nil)
}

// addUserRecord appends a user record with extra top-level envelope
// fields (isMeta, isCompactSummary, origin) the harness writes.
func (b *claudeTranscriptBuilder) addUserRecord(
	text string, envelope map[string]any,
) {
	id, parent, ts := b.nextMeta()
	rec := map[string]any{
		"uuid":      id,
		"sessionId": b.sessionID,
		"type":      "user",
		"timestamp": ts,
		"cwd":       b.cwd,
		"gitBranch": b.branch,
		"version":   b.version,
		"message": map[string]any{
			"role": "user",
			"content": []map[string]any{
				{"type": "text", "text": text},
			},
		},
	}
	if parent != "" {
		rec["parentUuid"] = parent
	}
	for k, v := range envelope {
		rec[k] = v
	}
	b.appendJSON(rec)
}

func (b *claudeTranscriptBuilder) addAssistantText(text string) {
	id, parent, ts := b.nextMeta()
	b.appendJSON(map[string]any{
		"uuid":       id,
		"parentUuid": parent,
		"sessionId":  b.sessionID,
		"type":       "assistant",
		"timestamp":  ts,
		"cwd":        b.cwd,
		"gitBranch":  b.branch,
		"version":    b.version,
		"message": map[string]any{
			"role":  "assistant",
			"model": "claude-sonnet-4-6",
			"usage": map[string]any{
				"input_tokens":            1420,
				"cache_read_input_tokens": 18400,
				"output_tokens":           210,
			},
			"content": []map[string]any{
				{"type": "text", "text": text},
			},
		},
	})
}

func (b *claudeTranscriptBuilder) addToolCall(
	toolName string,
	input map[string]any,
	resultContent string,
	isErr bool,
) {
	useUUID, useParent, useTS := b.nextMeta()
	toolID := fmt.Sprintf("toolu_%s_%03d", b.sessionID, b.seq)
	b.appendJSON(map[string]any{
		"uuid":       useUUID,
		"parentUuid": useParent,
		"sessionId":  b.sessionID,
		"type":       "assistant",
		"timestamp":  useTS,
		"cwd":        b.cwd,
		"gitBranch":  b.branch,
		"version":    b.version,
		"message": map[string]any{
			"role":  "assistant",
			"model": "claude-sonnet-4-6",
			"usage": map[string]any{
				"input_tokens":            1680,
				"cache_read_input_tokens": 22100,
				"output_tokens":           145,
			},
			"content": []map[string]any{
				{
					"type":  "tool_use",
					"id":    toolID,
					"name":  toolName,
					"input": input,
				},
			},
		},
	})

	resUUID, resParent, resTS := b.nextMeta()
	b.appendJSON(map[string]any{
		"uuid":       resUUID,
		"parentUuid": resParent,
		"sessionId":  b.sessionID,
		"type":       "user",
		"timestamp":  resTS,
		"cwd":        b.cwd,
		"gitBranch":  b.branch,
		"version":    b.version,
		"message": map[string]any{
			"role": "user",
			"content": []map[string]any{
				{
					"type":        "tool_result",
					"tool_use_id": toolID,
					"is_error":    isErr,
					"content":     resultContent,
				},
			},
		},
	})
}

func (b *claudeTranscriptBuilder) addRead(relPath, numberedSource string) {
	b.addToolCall(
		"Read",
		map[string]any{
			"file_path": benchProjRoot + "/" + relPath,
			"offset":    1,
			"limit":     120,
		},
		numberedSource+"\n"+benchSystemReminder(),
		false,
	)
}

func (b *claudeTranscriptBuilder) addBash(
	cmd, output string, isErr bool,
) {
	b.addToolCall(
		"Bash",
		map[string]any{
			"command":     cmd,
			"description": "Run shell command for task step",
		},
		output,
		isErr,
	)
}

func (b *claudeTranscriptBuilder) addEdit(
	relPath, oldStr, newStr string,
) {
	fullPath := benchProjRoot + "/" + relPath
	b.addToolCall(
		"Edit",
		map[string]any{
			"file_path":  fullPath,
			"old_string": oldStr,
			"new_string": newStr,
		},
		fmt.Sprintf("The file %s has been updated successfully.", fullPath),
		false,
	)
}

func (b *claudeTranscriptBuilder) addWrite(relPath, content string) {
	fullPath := benchProjRoot + "/" + relPath
	b.addToolCall(
		"Write",
		map[string]any{
			"file_path": fullPath,
			"content":   content,
		},
		fmt.Sprintf("File created successfully at: %s", fullPath),
		false,
	)
}

// codexTranscriptBuilder constructs authentic Codex rollout JSONL lines
// including session_meta, turn_context, injected environment context,
// function_call/function_call_output, local_shell_call, custom_tool_call
// (apply_patch), item_completed CommandExecution events, and token_count.
type codexTranscriptBuilder struct {
	t         testing.TB
	sessionID string
	cwd       string
	branch    string
	model     string
	ts        time.Time
	seq       int
	lines     []string
}

func newCodexBuilder(
	t testing.TB, sessionID, branch string, start time.Time,
) *codexTranscriptBuilder {
	t.Helper()
	b := &codexTranscriptBuilder{
		t:         t,
		sessionID: sessionID,
		cwd:       benchProjRoot,
		branch:    branch,
		model:     "gpt-5.4-codex",
		ts:        start,
	}
	b.initMeta()
	return b
}

func (b *codexTranscriptBuilder) nextTS() (string, int) {
	b.seq++
	b.ts = b.ts.Add(4 * time.Second)
	return b.ts.UTC().Format(time.RFC3339), b.seq
}

func (b *codexTranscriptBuilder) appendJSON(v any) {
	b.t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		b.t.Fatalf("marshal codex fixture line: %v", err)
	}
	b.lines = append(b.lines, string(raw))
}

func (b *codexTranscriptBuilder) initMeta() {
	ts := b.ts.UTC().Format(time.RFC3339)
	b.appendJSON(map[string]any{
		"timestamp": ts,
		"type":      "session_meta",
		"payload": map[string]any{
			"id":          b.sessionID,
			"timestamp":   ts,
			"cwd":         b.cwd,
			"originator":  "codex_cli_rs",
			"cli_version": "0.148.0",
			"git": map[string]any{
				"branch": b.branch,
			},
		},
	})
	b.appendJSON(map[string]any{
		"timestamp": ts,
		"type":      "turn_context",
		"payload": map[string]any{
			"cwd":   b.cwd,
			"model": b.model,
		},
	})
	b.appendJSON(map[string]any{
		"timestamp": ts,
		"type":      "response_item",
		"payload": map[string]any{
			"type": "message",
			"id":   "env-ctx-1",
			"role": "user",
			"content": []map[string]any{
				{
					"type": "input_text",
					"text": "<environment_context>\n  <cwd>" + b.cwd +
						"</cwd>\n  <approval_policy>on-request</approval_policy>\n" +
						"  <sandbox_mode>workspace-write</sandbox_mode>\n" +
						"  <shell>bash</shell>\n</environment_context>",
				},
			},
		},
	})
}

func (b *codexTranscriptBuilder) addUser(text string) {
	ts, seq := b.nextTS()
	b.appendJSON(map[string]any{
		"timestamp": ts,
		"type":      "response_item",
		"payload": map[string]any{
			"type": "message",
			"id":   fmt.Sprintf("msg_u_%03d", seq),
			"role": "user",
			"content": []map[string]any{
				{"type": "input_text", "text": text},
			},
		},
	})
}

func (b *codexTranscriptBuilder) addAssistant(text string) {
	ts, seq := b.nextTS()
	b.appendJSON(map[string]any{
		"timestamp": ts,
		"type":      "response_item",
		"payload": map[string]any{
			"type": "message",
			"id":   fmt.Sprintf("msg_a_%03d", seq),
			"role": "assistant",
			"content": []map[string]any{
				{"type": "output_text", "text": text},
			},
		},
	})
}

func (b *codexTranscriptBuilder) addExecCommand(
	cmd, output string, exitCode int,
) {
	ts1, seq1 := b.nextTS()
	callID := fmt.Sprintf("call_exec_%03d", seq1)
	argsRaw, err := json.Marshal(map[string]string{
		"cmd":     cmd,
		"workdir": b.cwd,
	})
	if err != nil {
		b.t.Fatalf("marshal exec_command args: %v", err)
	}
	b.appendJSON(map[string]any{
		"timestamp": ts1,
		"type":      "response_item",
		"payload": map[string]any{
			"type":      "function_call",
			"id":        fmt.Sprintf("fc_%03d", seq1),
			"call_id":   callID,
			"name":      "exec_command",
			"arguments": string(argsRaw),
		},
	})

	ts2, seq2 := b.nextTS()
	b.appendJSON(map[string]any{
		"timestamp": ts2,
		"type":      "event_msg",
		"payload": map[string]any{
			"type": "item_completed",
			"item": map[string]any{
				"type":      "CommandExecution",
				"id":        fmt.Sprintf("exec_item_%03d", seq2),
				"call_id":   callID,
				"exit_code": exitCode,
			},
		},
	})

	ts3, seq3 := b.nextTS()
	formatted := fmt.Sprintf(
		"Exit code: %d\nWall time: 0.42 seconds\nOutput:\n%s\n",
		exitCode, output,
	)
	b.appendJSON(map[string]any{
		"timestamp": ts3,
		"type":      "response_item",
		"payload": map[string]any{
			"type":    "function_call_output",
			"id":      fmt.Sprintf("fco_%03d", seq3),
			"call_id": callID,
			"output":  formatted,
		},
	})
}

func (b *codexTranscriptBuilder) addLocalShell(
	argv []string, output string, exitCode int,
) {
	ts1, seq1 := b.nextTS()
	callID := fmt.Sprintf("call_lsc_%03d", seq1)
	b.appendJSON(map[string]any{
		"timestamp": ts1,
		"type":      "response_item",
		"payload": map[string]any{
			"type":    "local_shell_call",
			"id":      fmt.Sprintf("lsc_%03d", seq1),
			"call_id": callID,
			"action": map[string]any{
				"type":    "exec",
				"command": argv,
			},
		},
	})

	ts2, seq2 := b.nextTS()
	b.appendJSON(map[string]any{
		"timestamp": ts2,
		"type":      "event_msg",
		"payload": map[string]any{
			"type": "item_completed",
			"item": map[string]any{
				"type":      "CommandExecution",
				"id":        fmt.Sprintf("lsc_item_%03d", seq2),
				"call_id":   callID,
				"exit_code": exitCode,
			},
		},
	})

	ts3, seq3 := b.nextTS()
	b.appendJSON(map[string]any{
		"timestamp": ts3,
		"type":      "response_item",
		"payload": map[string]any{
			"type":    "function_call_output",
			"id":      fmt.Sprintf("fco_%03d", seq3),
			"call_id": callID,
			"output":  output,
		},
	})
}

func (b *codexTranscriptBuilder) addApplyPatch(
	relPath, oldLine, newLine string,
) {
	ts1, seq1 := b.nextTS()
	callID := fmt.Sprintf("call_patch_%03d", seq1)
	fullPath := benchProjRoot + "/" + relPath
	patch := fmt.Sprintf(
		"*** Begin Patch\n*** Update File: %s\n@@\n-%s\n+%s\n*** End Patch\n",
		fullPath, oldLine, newLine,
	)
	b.appendJSON(map[string]any{
		"timestamp": ts1,
		"type":      "response_item",
		"payload": map[string]any{
			"type":    "custom_tool_call",
			"id":      fmt.Sprintf("ctc_%03d", seq1),
			"call_id": callID,
			"name":    "apply_patch",
			"input":   patch,
		},
	})

	ts2, seq2 := b.nextTS()
	b.appendJSON(map[string]any{
		"timestamp": ts2,
		"type":      "response_item",
		"payload": map[string]any{
			"type":    "custom_tool_call_output",
			"id":      fmt.Sprintf("ctco_%03d", seq2),
			"call_id": callID,
			"output": fmt.Sprintf(
				"Success. Updated the following files:\nM %s\n", fullPath,
			),
		},
	})
}

func (b *codexTranscriptBuilder) addTokenCount(
	inTokens, cachedTokens, outTokens int,
) {
	ts, _ := b.nextTS()
	b.appendJSON(map[string]any{
		"timestamp": ts,
		"type":      "event_msg",
		"payload": map[string]any{
			"type": "token_count",
			"info": map[string]any{
				"total_token_usage": map[string]any{
					"input_tokens":        inTokens,
					"cached_input_tokens": cachedTokens,
					"output_tokens":       outTokens,
				},
			},
		},
	})
}

// benchSystemReminder returns a realistic Claude Code hook reminder
// block appended to tool outputs and prompts.
func benchSystemReminder() string {
	return "<system-reminder>\n" +
		"Context integrity check: verify file contents before editing.\n" +
		"Follow CONSTITUTION.md invariants: do not commit secrets, run\n" +
		"tests before committing, and use internal/i18n.Fold instead of\n" +
		"direct case conversions. Check .context/TASKS.md for active work.\n" +
		"</system-reminder>"
}

// benchNumberedGoSource renders realistic Go source code with Claude
// Code Read tool line-number prefixes for authentic transcript volume.
func benchNumberedGoSource(pkg, fnName, detail string) string {
	lines := []string{
		"//   /    ctx:                         https://ctx.ist",
		"// ,'`./    do you remember?",
		"// `.,'\\",
		"//   \\    Copyright 2026-present Context contributors.",
		"//                 SPDX-License-Identifier: Apache-2.0",
		"",
		"package " + pkg,
		"",
		"import (",
		"\t\"fmt\"",
		"\t\"path/filepath\"",
		"\t\"sort\"",
		"\t\"strings\"",
		"\t\"time\"",
		"",
		"\t\"github.com/ActiveMemory/ctx/internal/i18n\"",
		")",
		"",
		"// " + fnName + " coordinates " + detail + " while enforcing",
		"// deterministic ordering and bounded output sizes across",
		"// supported platforms.",
		"//",
		"// Parameters:",
		"//   - root: absolute workspace root directory",
		"//   - items: candidate records collected from local state",
		"//   - limit: maximum entries returned when positive",
		"//",
		"// Returns:",
		"//   - []string: normalized, sorted output entries",
		"//   - error: non-nil when root validation fails",
		"func " + fnName + "(root string, items []string, limit int) ([]string, error) {",
		"\tcleanedRoot := filepath.Clean(strings.TrimSpace(root))",
		"\tif cleanedRoot == \"\" || cleanedRoot == \".\" {",
		"\t\treturn nil, fmt.Errorf(\"invalid root path: %q\", root)",
		"\t}",
		"\tseen := make(map[string]bool, len(items))",
		"\tresult := make([]string, 0, len(items))",
		"\tfor _, raw := range items {",
		"\t\ttrimmed := strings.TrimSpace(raw)",
		"\t\tif trimmed == \"\" {",
		"\t\t\tcontinue",
		"\t\t}",
		"\t\tnormalized := filepath.ToSlash(filepath.Clean(trimmed))",
		"\t\tkey := i18n.Fold(normalized)",
		"\t\tif seen[key] {",
		"\t\t\tcontinue",
		"\t\t}",
		"\t\tseen[key] = true",
		"\t\tresult = append(result, normalized)",
		"\t}",
		"\tsort.Strings(result)",
		"\tif limit > 0 && len(result) > limit {",
		"\t\tresult = result[:limit]",
		"\t}",
		"\treturn result, nil",
		"}",
		"",
		"// formatRecordTimestamp formats ts in compact UTC RFC3339 form",
		"// so persisted state files compare cleanly across timezones.",
		"func formatRecordTimestamp(ts time.Time) string {",
		"\tif ts.IsZero() {",
		"\t\treturn \"\"",
		"\t}",
		"\treturn ts.UTC().Format(time.RFC3339)",
		"}",
	}
	var sb strings.Builder
	for i, line := range lines {
		fmt.Fprintf(&sb, "%6d\u2192%s\n", i+1, line)
	}
	return sb.String()
}

// benchVerboseGoTestPass builds realistic `go test -v` passing output.
func benchVerboseGoTestPass(pkgPath string, tests []string) string {
	var sb strings.Builder
	for _, name := range tests {
		fmt.Fprintf(&sb, "=== RUN   %s\n", name)
		fmt.Fprintf(&sb, "=== RUN   %s/happy_path\n", name)
		fmt.Fprintf(&sb, "=== RUN   %s/edge_empty_input\n", name)
		fmt.Fprintf(&sb, "=== RUN   %s/windows_slash_normalization\n", name)
		fmt.Fprintf(&sb, "--- PASS: %s (0.01s)\n", name)
		fmt.Fprintf(&sb, "    --- PASS: %s/happy_path (0.00s)\n", name)
		fmt.Fprintf(&sb, "    --- PASS: %s/edge_empty_input (0.00s)\n", name)
		fmt.Fprintf(
			&sb,
			"    --- PASS: %s/windows_slash_normalization (0.00s)\n",
			name,
		)
	}
	fmt.Fprintf(&sb, "PASS\n")
	fmt.Fprintf(&sb, "ok  \tgithub.com/ActiveMemory/ctx/%s\t0.384s\n", pkgPath)
	return sb.String()
}

// benchVerboseGoTestFail builds realistic multi-line `go test -v`
// failure output exceeding MaxSnippetBytes so truncation is exercised.
func benchVerboseGoTestFail(
	pkgPath, testName, fileLine, detail string,
) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "=== RUN   %s\n", testName)
	fmt.Fprintf(&sb, "=== RUN   %s/case_baseline\n", testName)
	fmt.Fprintf(&sb, "=== RUN   %s/case_boundary\n", testName)
	fmt.Fprintf(&sb, "    %s: %s\n", fileLine, detail)
	fmt.Fprintf(&sb, "    observed transcript state:\n")
	fmt.Fprintf(&sb, "      project_root = %s\n", benchProjRoot)
	fmt.Fprintf(&sb, "      home_dir     = %s\n", benchHomeDir)
	fmt.Fprintf(
		&sb,
		"      trace_dump   = window{startTurn:4, lastTurn:9, "+
			"failedCalls:2, editsBetween:1, firstFailCmd:\"go test\", "+
			"lastFailCmd:\"go test\"}\n",
	)
	fmt.Fprintf(
		&sb,
		"      expected     = resolved chain closing on matching command "+
			"family with verified green exit code\n",
	)
	fmt.Fprintf(
		&sb,
		"      hint         = check commandSignature subcommand matching "+
			"and stripEnvPrefixes order before comparing normalized flags\n",
	)
	fmt.Fprintf(&sb, "--- FAIL: %s (0.03s)\n", testName)
	fmt.Fprintf(&sb, "    --- PASS: %s/case_baseline (0.00s)\n", testName)
	fmt.Fprintf(&sb, "    --- FAIL: %s/case_boundary (0.02s)\n", testName)
	fmt.Fprintf(&sb, "FAIL\n")
	fmt.Fprintf(&sb, "FAIL\tgithub.com/ActiveMemory/ctx/%s\t0.412s\n", pkgPath)
	fmt.Fprintf(&sb, "FAIL\n")
	return sb.String()
}

// benchVerboseLintFail builds realistic multi-line golangci-lint error
// diagnostics.
func benchVerboseLintFail(stage string) string {
	return fmt.Sprintf(
		"%s/internal/cli/dream/core/pass/pass.go:84:7: shadow: declaration of "+
			"\"err\" shadows declaration at line 52 (govet)\n"+
			"\t\tif err := persistState(paths, states); err != nil {\n"+
			"\t\t   ^\n"+
			"%s/internal/cli/dream/core/pass/pass_internal.go:118:22: "+
			"Error return value of `f.Close` is not checked (errcheck)\n"+
			"\tdefer f.Close()\n"+
			"\t              ^\n"+
			"%s/internal/cli/dream/core/pass/pass_internal.go:149:3: "+
			"ifElseChain: rewrite if-else to switch statement (gocritic)\n"+
			"\tif source == cfgDream.SourceAll {\n"+
			"\t^\n"+
			"stage=%s: 3 issues:\n"+
			"* govet: 1\n"+
			"* errcheck: 1\n"+
			"* gocritic: 1\n",
		benchProjRoot, benchProjRoot, benchProjRoot, stage,
	)
}

// buildBenchCorpus constructs the 10-session realistic measurement
// corpus: 5 routine/clean sessions and 5 friction sessions across both
// Claude Code and Codex JSONL formats.
func buildBenchCorpus(t testing.TB) []benchSessionCase {
	t.Helper()
	base := time.Date(2026, 12, 5, 9, 0, 0, 0, time.UTC)

	return []benchSessionCase{
		// --- 5 Routine / Clean Sessions (0/5 false positives required) ---
		{
			name:       "routine_boolean_probes",
			filename:   "routine-boolean-probes.jsonl",
			tool:       cfgSession.ToolClaudeCode,
			wantSignal: false,
			build: func() []string {
				b := newClaudeBuilder(
					t, "routine-probes-001", "main", base,
				)
				b.addSnapshot(
					"internal/dream/episode_filter.go",
					"internal/dream/episode_scan.go",
				)
				b.addUser(
					"Audit internal/dream for any leftover legacy markers, " +
						"verify .gitignore ignores dreams/foo, and run the " +
						"package unit tests.",
				)
				b.addAssistantText(
					"I'll run quick read-only probes to check for legacy " +
						"symbols, confirm gitignore coverage, read the filter " +
						"and scanner implementations, and run go test.",
				)
				b.addBash(`rg "nonexistent" internal/`, "Exit code 1", true)
				b.addBash("grep -q foo go.mod", "Exit code 1", true)
				b.addBash("git check-ignore dreams/foo", "Exit code 1", true)
				b.addBash("git diff --quiet", "Exit code 1", true)
				b.addBash("test -f missing.txt", "Exit code 1", true)
				b.addToolCall(
					"Grep",
					map[string]any{
						"pattern": "DeprecatedEpisodeHook",
						"path":    benchProjRoot + "/internal",
					},
					"No files found matching pattern",
					true,
				)
				b.addRead(
					"internal/dream/episode_filter.go",
					benchNumberedGoSource(
						"dream",
						"filterProbeCatalog",
						"boolean probe classification and shell parsing",
					),
				)
				b.addRead(
					"internal/dream/episode_scan.go",
					benchNumberedGoSource(
						"dream",
						"scanEpisodeLedger",
						"quiet-window checks and state fingerprinting",
					),
				)
				b.addRead(
					"internal/dream/episode_redact.go",
					benchNumberedGoSource(
						"dream",
						"redactTranscriptSnippet",
						"path placeholder and secret masking",
					),
				)
				b.addBash(
					"go test -v ./internal/dream",
					benchVerboseGoTestPass("internal/dream", []string{
						"TestEpisodeFilter",
						"TestRedactEpisodeText",
						"TestBuildEpisodeDigest",
						"TestScanAndSyncEpisodes",
					}),
					false,
				)
				b.addAssistantText(
					"None of the legacy markers exist, working tree diff " +
						"checks completed cleanly, and all internal/dream " +
						"unit tests pass.",
				)
				return b.lines
			},
			check: func(t *testing.T, d dream.EpisodeDigest, _ string) {
				if !slices.Contains(
					d.VerificationCommands, "go test -v ./internal/dream",
				) {
					t.Errorf(
						"VerificationCommands = %v, want go test -v ./internal/dream",
						d.VerificationCommands,
					)
				}
			},
		},
		{
			name:       "routine_healthy_tdd",
			filename:   "routine-healthy-tdd.jsonl",
			tool:       cfgSession.ToolClaudeCode,
			wantSignal: false,
			build: func() []string {
				b := newClaudeBuilder(
					t, "routine-tdd-002", "feat/slug-helper",
					base.Add(30*time.Minute),
				)
				b.addSnapshot(
					"internal/foo/bar.go",
					"internal/foo/bar_test.go",
				)
				b.addUser(
					"Add a deterministic NormalizeSlug helper in " +
						"internal/foo/bar.go using red-green TDD and verify " +
						"with go test.",
				)
				b.addRead(
					"internal/foo/bar.go",
					benchNumberedGoSource(
						"foo",
						"NormalizeSlug",
						"deterministic ASCII slug normalization",
					),
				)
				b.addRead(
					"internal/foo/bar_test.go",
					benchNumberedGoSource(
						"foo_test",
						"buildSlugFixtures",
						"table-driven slug unit test fixtures",
					),
				)
				b.addAssistantText(
					"I'll add the failing test case first, verify red " +
						"output, implement the helper in internal/foo/bar.go, " +
						"and confirm the test suite turns green.",
				)
				b.addEdit(
					"internal/foo/bar_test.go",
					"// TODO: add slug edge test",
					"t.Run(\"collapses_hyphens\", func(t *testing.T) { "+
						"if got := NormalizeSlug(\"A--B\"); got != \"a-b\" { t.Fatal(got) } })",
				)
				b.addBash(
					"go test ./internal/foo",
					benchVerboseGoTestFail(
						"internal/foo",
						"TestNormalizeSlug",
						"bar_test.go:44",
						`got "a--b", want "a-b"`,
					),
					true,
				)
				b.addRead(
					"internal/foo/bar.go",
					benchNumberedGoSource(
						"foo",
						"collapseRepeatedSeparators",
						"hyphen deduplication in slug helper",
					),
				)
				b.addEdit(
					"internal/foo/bar.go",
					"return strings.Trim(out, \"-\")",
					"for strings.Contains(out, \"--\") { "+
						"out = strings.ReplaceAll(out, \"--\", \"-\") }\n"+
						"\treturn strings.Trim(out, \"-\")",
				)
				b.addBash(
					"go test ./internal/foo",
					benchVerboseGoTestPass("internal/foo", []string{
						"TestNormalizeSlug",
						"TestNormalizeSlugUnicode",
						"TestNormalizeSlugEmpty",
					}),
					false,
				)
				b.addAssistantText(
					"The red-green cycle completed in one edit and all " +
						"tests in internal/foo now pass.",
				)
				b.addUser(
					"Thanks! Can you also run go vet on internal/foo?\n" +
						benchSystemReminder(),
				)
				b.addBash("go vet ./internal/foo", "", false)
				b.addAssistantText("go vet ./internal/foo passed cleanly.")
				return b.lines
			},
			check: func(t *testing.T, d dream.EpisodeDigest, _ string) {
				if !slices.Contains(
					d.VerificationCommands, "go test ./internal/foo",
				) {
					t.Errorf(
						"VerificationCommands = %v, want go test ./internal/foo",
						d.VerificationCommands,
					)
				}
			},
		},
		{
			name:       "routine_multi_edit_feature",
			filename:   "routine-multi-edit-feature.jsonl",
			tool:       cfgSession.ToolClaudeCode,
			wantSignal: false,
			build: func() []string {
				b := newClaudeBuilder(
					t, "routine-multiedit-003", "feat/report-summary",
					base.Add(60*time.Minute),
				)
				b.addSnapshot(
					"internal/report/types.go",
					"internal/report/format.go",
				)
				b.addUser(
					"Implement structured summary formatting across " +
						"internal/report with clean unit tests, then build " +
						"and test the workspace.",
				)
				b.addRead(
					"internal/report/types.go",
					benchNumberedGoSource(
						"report",
						"CollectSummaryRows",
						"report row aggregation and sorting",
					),
				)
				b.addRead(
					"internal/report/format.go",
					benchNumberedGoSource(
						"report",
						"RenderMarkdownTable",
						"column alignment and markdown escaping",
					),
				)
				b.addRead(
					"internal/report/doc.go",
					benchNumberedGoSource(
						"report",
						"describeReportPackage",
						"package documentation overview",
					),
				)
				b.addAssistantText(
					"I will update types.go, extend format.go in clean " +
						"focused edits, add format_test.go, and verify with " +
						"go build and go test.",
				)
				b.addEdit(
					"internal/report/format.go",
					"var header = \"Summary\"",
					"const headerTitle = \"Session Summary\"",
				)
				b.addEdit(
					"internal/report/format.go",
					"func renderHeader() string { return header }",
					"func renderHeader() string { return \"## \" + headerTitle }",
				)
				b.addEdit(
					"internal/report/format.go",
					"func renderFooter(n int) string { return \"\" }",
					"func renderFooter(n int) string { "+
						"return fmt.Sprintf(\"Total rows: %d\\n\", n) }",
				)
				b.addEdit(
					"internal/report/format.go",
					"return strings.Join(rows, \"\\n\")",
					"return renderHeader() + \"\\n\" + "+
						"strings.Join(rows, \"\\n\") + \"\\n\" + renderFooter(len(rows))",
				)
				b.addWrite(
					"internal/report/format_test.go",
					benchNumberedGoSource(
						"report_test",
						"TestRenderMarkdownTable",
						"summary header and footer formatting",
					),
				)
				b.addBash("go build ./...", "", false)
				b.addBash(
					"go test ./...",
					benchVerboseGoTestPass("internal/report", []string{
						"TestCollectSummaryRows",
						"TestRenderMarkdownTable",
						"TestRenderFooterZeroRows",
						"TestRenderUnicodeAlignment",
					}),
					false,
				)
				b.addAssistantText(
					"All five file updates applied cleanly with zero " +
						"errors, and both go build ./... and go test ./... " +
						"succeeded.",
				)
				return b.lines
			},
			check: func(t *testing.T, d dream.EpisodeDigest, _ string) {
				for _, want := range []string{
					"go build ./...", "go test ./...",
				} {
					if !slices.Contains(d.VerificationCommands, want) {
						t.Errorf(
							"VerificationCommands = %v, want %q",
							d.VerificationCommands, want,
						)
					}
				}
			},
		},
		{
			name:       "routine_followups_wrapup",
			filename:   "routine-followups-wrapup.jsonl",
			tool:       cfgSession.ToolClaudeCode,
			wantSignal: false,
			build: func() []string {
				b := newClaudeBuilder(
					t, "routine-wrapup-004", "feat/doc-polish",
					base.Add(90*time.Minute),
				)
				b.addSnapshot("internal/dream/known.go")
				b.addUser(
					"Review internal/dream/known.go and make sure SourceKnown " +
						"is covered by unit tests.",
				)
				b.addRead(
					"internal/dream/known.go",
					benchNumberedGoSource(
						"dream",
						"SourceKnown",
						"validation of dream source enum values",
					),
				)
				b.addRead(
					"internal/dream/validate_test.go",
					benchNumberedGoSource(
						"dream_test",
						"TestSourceKnown",
						"exhaustive source enum unit checks",
					),
				)
				b.addAssistantText(
					"SourceKnown checks all three values in KnownSources " +
						"and TestSourceKnown exercises both valid and unknown " +
						"inputs.",
				)
				b.addUser(
					"now run the unit tests\n" + benchSystemReminder(),
				)
				b.addBash(
					"go test ./internal/dream",
					benchVerboseGoTestPass("internal/dream", []string{
						"TestSourceKnown",
						"TestProposalValid",
						"TestPendingAcrossRuns",
					}),
					false,
				)
				b.addUser("please add a doc comment to that helper")
				b.addEdit(
					"internal/dream/known.go",
					"func SourceKnown(s cfgDream.Source) bool {",
					"// SourceKnown reports whether s is a supported dream source.\n"+
						"func SourceKnown(s cfgDream.Source) bool {",
				)
				b.addBash(
					"go test ./internal/dream",
					benchVerboseGoTestPass("internal/dream", []string{
						"TestSourceKnown",
						"TestProposalValid",
					}),
					false,
				)
				b.addUser("looks good, run /ctx-wrap-up")
				b.addToolCall(
					"Skill",
					map[string]any{"skill": "ctx-wrap-up"},
					"Loaded /ctx-wrap-up workflow instructions.",
					false,
				)
				// Harness-injected user records must not read as
				// corrections: skill body, compaction summary, and a
				// background task notification.
				b.addUserRecord(
					"Base directory for this skill: "+
						benchHomeDir+"/.claude/skills/ctx-wrap-up\n\n"+
						"Do not skip the handover. Never commit secrets.",
					map[string]any{"isMeta": true},
				)
				b.addUserRecord(
					"This session is being continued from a previous "+
						"conversation. The first path guess was wrong; "+
						"do not repeat it.",
					map[string]any{"isCompactSummary": true},
				)
				b.addUserRecord(
					"<task-notification><status>failed</status>"+
						"</task-notification>",
					map[string]any{
						"origin": map[string]any{"kind": "task-notification"},
					},
				)
				b.addBash(
					"git status --short",
					" M internal/dream/known.go\n",
					false,
				)
				b.addBash(
					"ctx handover write --summary 'Added SourceKnown doc comment' "+
						"--next 'Proceed with measurement gate'",
					"Handover written to .context/handovers/2026-12-05.md",
					false,
				)
				b.addAssistantText(
					"Session wrapped up cleanly and handover saved.",
				)
				return b.lines
			},
			check: func(t *testing.T, d dream.EpisodeDigest, _ string) {
				if !d.WrappedUp {
					t.Errorf("WrappedUp = false, want true")
				}
			},
		},
		{
			name:       "routine_codex_clean",
			filename:   "rollout-2026-12-05T11-00-00-routine-codex-clean.jsonl",
			tool:       cfgSession.ToolCodex,
			wantSignal: false,
			build: func() []string {
				b := newCodexBuilder(
					t, "routine-codex-005", "feat/rc-defaults",
					base.Add(120*time.Minute),
				)
				b.addUser(
					"Inspect internal/rc/dream.go defaults, add a helper " +
						"comment for DreamLookback, and verify with go test " +
						"and golangci-lint.",
				)
				b.addExecCommand(
					"git status --short",
					"## feat/rc-defaults...origin/main\n",
					0,
				)
				b.addExecCommand(
					"cat "+benchProjRoot+"/internal/rc/dream.go",
					benchNumberedGoSource(
						"rc",
						"DreamLookback",
						"lookback ceiling fallback for dream passes",
					),
					0,
				)
				b.addExecCommand(
					"cat "+benchProjRoot+"/internal/rc/dream_test.go",
					benchNumberedGoSource(
						"rc_test",
						"TestDreamLookback",
						"default and override lookback assertions",
					),
					0,
				)
				b.addApplyPatch(
					"internal/rc/dream.go",
					"// DreamLookback returns lookback.",
					"// DreamLookback returns the configured episode lookback ceiling.",
				)
				b.addLocalShell(
					[]string{"go", "test", "-v", "./internal/rc"},
					benchVerboseGoTestPass("internal/rc", []string{
						"TestDreamSource",
						"TestDreamLookback",
						"TestDreamValidation",
						"TestDreamDefaults",
					}),
					0,
				)
				b.addExecCommand(
					"golangci-lint run ./internal/rc/...",
					"0 issues.",
					0,
				)
				b.addTokenCount(14200, 9800, 620)
				b.addAssistant(
					"Updated the DreamLookback doc comment in " +
						"internal/rc/dream.go. Both go test -v ./internal/rc " +
						"and golangci-lint run ./internal/rc/... exited 0.",
				)
				return b.lines
			},
			check: func(t *testing.T, d dream.EpisodeDigest, _ string) {
				for _, want := range []string{
					"go test -v ./internal/rc",
					"golangci-lint run ./internal/rc/...",
				} {
					if !slices.Contains(d.VerificationCommands, want) {
						t.Errorf(
							"VerificationCommands = %v, want %q",
							d.VerificationCommands, want,
						)
					}
				}
			},
		},

		// --- 5 Friction Sessions (5/5 true positives required) ---
		{
			name:       "friction_tls_flag_pivot",
			filename:   "friction-tls-flag-pivot.jsonl",
			tool:       cfgSession.ToolClaudeCode,
			wantSignal: true,
			build: func() []string {
				b := newClaudeBuilder(
					t, "friction-tls-001", "feat/dream-v2",
					base.Add(150*time.Minute),
				)
				b.addSnapshot("internal/dream/guard.go")
				b.addUser(
					"Fetch origin in " + benchProjRoot + " using credentials " +
						"from " + benchHomeDir + "/.gitconfig (no Bearer " +
						"tok_secret_123456 leaks) and run go test ./...",
				)
				b.addRead(
					"internal/dream/guard.go",
					benchNumberedGoSource(
						"dream",
						"WriteScope",
						"write-scope and git check-ignore leak verification",
					),
				)
				b.addRead(
					"internal/dream/paths.go",
					benchNumberedGoSource(
						"dream",
						"resolveNotebookPaths",
						"dreams and ideas directory path resolution",
					),
				)
				b.addRead(
					"internal/dream/guard_helpers.go",
					benchNumberedGoSource(
						"dream",
						"checkGitIgnoreTarget",
						"git check-ignore subprocess invocation and path normalization",
					),
				)
				b.addBash(
					"git status -sb",
					"## feat/dream-v2...origin/feat/dream-v2\n"+
						" M internal/dream/guard.go\n"+
						" M internal/dream/paths.go\n",
					false,
				)
				b.addBash(
					"git fetch origin",
					"fatal: unable to access 'https://github.com/ActiveMemory/ctx.git/': "+
						"schannel: next InitializeSecurityContext failed: "+
						"SEC_E_NO_CREDENTIALS (0x8009030E) - No credentials are "+
						"available in the security package\n"+
						"reading config "+benchHomeDir+"/.gitconfig\n"+
						"hint: On Windows corporate networks schannel cannot "+
						"validate the proxy certificate chain without openssl.",
					true,
				)
				b.addBash(
					"git remote -v",
					"origin\thttps://github.com/ActiveMemory/ctx.git (fetch)\n"+
						"origin\thttps://github.com/ActiveMemory/ctx.git (push)\n",
					false,
				)
				b.addAssistantText(
					"Windows schannel rejected the HTTPS fetch; pivoting to " +
						"the openssl HTTP backend flag to fetch origin.",
				)
				b.addBash(
					"git -c http.sslBackend=openssl fetch origin",
					"From https://github.com/ActiveMemory/ctx\n"+
						"   a0e5cbf9..b7f91204  main -> origin/main\n"+
						" * [new tag]           v0.9.4 -> v0.9.4\n",
					false,
				)
				b.addBash(
					"go test ./...",
					benchVerboseGoTestPass("internal/dream", []string{
						"TestWriteScopeAllowDeny",
						"TestLeakIgnoredAllowed",
						"TestLeakTrackedRefused",
						"TestProposalValid",
					}),
					false,
				)
				b.addAssistantText(
					"Fetch succeeded with -c http.sslBackend=openssl and " +
						"go test ./... is green.",
				)
				return b.lines
			},
			check: func(t *testing.T, d dream.EpisodeDigest, rawJSON string) {
				if len(d.FrictionChains) != 1 {
					t.Fatalf(
						"len(FrictionChains) = %d, want 1 (%+v)",
						len(d.FrictionChains), d.FrictionChains,
					)
				}
				fc := d.FrictionChains[0]
				if fc.Kind != cfgDream.FrictionKindRetryPivot {
					t.Errorf(
						"FrictionChains[0].Kind = %q, want %q",
						fc.Kind, cfgDream.FrictionKindRetryPivot,
					)
				}
				if !strings.Contains(fc.PivotAction, "http.sslBackend=openssl") {
					t.Errorf(
						"PivotAction = %q, want http.sslBackend=openssl",
						fc.PivotAction,
					)
				}
				if !slices.Contains(d.VerificationCommands, "go test ./...") {
					t.Errorf(
						"VerificationCommands = %v, want go test ./...",
						d.VerificationCommands,
					)
				}
				if strings.Contains(rawJSON, "tok_secret_123456") {
					t.Errorf("digest JSON leaked bearer token")
				}
			},
		},
		{
			name:       "friction_repeated_lint_failures",
			filename:   "friction-repeated-lint-failures.jsonl",
			tool:       cfgSession.ToolClaudeCode,
			wantSignal: true,
			build: func() []string {
				b := newClaudeBuilder(
					t, "friction-lint-002", "feat/dream-pass-v2",
					base.Add(180*time.Minute),
				)
				b.addSnapshot(
					"internal/cli/dream/core/pass/pass.go",
					"internal/cli/dream/core/pass/pass_internal.go",
				)
				b.addUser(
					"Resolve all golangci-lint and test issues in " +
						"internal/cli/dream before committing.",
				)
				b.addRead(
					"internal/cli/dream/core/pass/pass.go",
					benchNumberedGoSource(
						"pass",
						"RunPass",
						"source routing and clean-delta short-circuit",
					),
				)
				b.addRead(
					"internal/cli/dream/core/pass/pass_internal.go",
					benchNumberedGoSource(
						"pass",
						"persistPassState",
						"state persistence after run validation",
					),
				)
				b.addRead(
					"internal/cli/dream/core/pass/types.go",
					benchNumberedGoSource(
						"pass",
						"validatePassOptions",
						"source, lookback, and budget option normalization",
					),
				)
				b.addBash(
					"golangci-lint run ./internal/cli/dream/...",
					benchVerboseLintFail("pass-1"),
					true,
				)
				b.addEdit(
					"internal/cli/dream/core/pass/pass.go",
					"if err := persistState(paths, states); err != nil {",
					"if saveErr := persistState(paths, states); saveErr != nil {",
				)
				b.addBash(
					"go test ./internal/cli/dream/...",
					benchVerboseGoTestFail(
						"internal/cli/dream/core/pass",
						"TestRunPassCleanShortCircuit",
						"pass_test.go:112",
						"unexpected executor invocation on clean episode delta",
					),
					true,
				)
				b.addEdit(
					"internal/cli/dream/core/pass/pass_internal.go",
					"defer f.Close()",
					"defer func() { _ = f.Close() }()",
				)
				b.addBash(
					"golangci-lint run ./internal/cli/dream/...",
					benchVerboseLintFail("pass-2"),
					true,
				)
				b.addEdit(
					"internal/cli/dream/core/pass/pass_internal.go",
					"if source == cfgDream.SourceAll {",
					"switch source {\ncase cfgDream.SourceAll:",
				)
				b.addBash(
					"golangci-lint run ./internal/cli/dream/...",
					"0 issues.",
					false,
				)
				b.addBash(
					"go test ./internal/cli/dream/...",
					benchVerboseGoTestPass("internal/cli/dream/core/pass", []string{
						"TestRunPassCleanShortCircuit",
						"TestRunPassInvalidSource",
						"TestRunPassCrashFailmark",
						"TestRunPassEndToEndReviewAccept",
					}),
					false,
				)
				b.addAssistantText(
					"Fixed the shadowed error, unchecked close, and " +
						"if-else chain; golangci-lint and go test both pass.",
				)
				return b.lines
			},
			check: func(t *testing.T, d dream.EpisodeDigest, _ string) {
				if len(d.FrictionChains) == 0 {
					t.Fatalf("expected >= 1 FrictionChain, got 0")
				}
				fc := d.FrictionChains[0]
				if fc.Kind != cfgDream.FrictionKindRetryPivot {
					t.Errorf(
						"Kind = %q, want %q",
						fc.Kind, cfgDream.FrictionKindRetryPivot,
					)
				}
				if len(fc.FailedCalls) < 2 {
					t.Errorf(
						"len(FailedCalls) = %d, want >= 2",
						len(fc.FailedCalls),
					)
				}
				if !slices.Contains(
					d.VerificationCommands,
					"golangci-lint run ./internal/cli/dream/...",
				) {
					t.Errorf(
						"VerificationCommands = %v, want golangci-lint run ./internal/cli/dream/...",
						d.VerificationCommands,
					)
				}
			},
		},
		{
			name:       "friction_high_churn_file",
			filename:   "friction-high-churn-file.jsonl",
			tool:       cfgSession.ToolClaudeCode,
			wantSignal: true,
			build: func() []string {
				b := newClaudeBuilder(
					t, "friction-churn-003", "feat/episode-extract",
					base.Add(210*time.Minute),
				)
				b.addSnapshot(
					"internal/dream/episode_extract.go",
					"internal/dream/episode_extract_test.go",
				)
				b.addUser(
					"Fix friction window closing edge cases in " +
						"internal/dream/episode_extract.go and verify with " +
						"go test -v ./internal/dream.",
				)
				b.addRead(
					"internal/dream/episode_extract.go",
					benchNumberedGoSource(
						"dream",
						"advanceFrictionWindow",
						"friction window state transitions and pivot checks",
					),
				)
				b.addRead(
					"internal/dream/episode_extract_test.go",
					benchNumberedGoSource(
						"dream_test",
						"TestBuildEpisodeDigest",
						"end-to-end episode digest extraction cases",
					),
				)
				b.addEdit(
					"internal/dream/episode_extract.go",
					"if !sameFam && readOnlyShellCommand(ev.command) {",
					"if !sameFam && readOnlyShellCommand(ev.command) {\n\t\t// keep open",
				)
				b.addBash(
					"go test -v ./internal/dream",
					benchVerboseGoTestFail(
						"internal/dream",
						"TestBuildEpisodeDigest/flag_change_pivot_chain",
						"episode_extract_test.go:185",
						"PivotAction missing openssl flag after git remote -v",
					),
					true,
				)
				b.addEdit(
					"internal/dream/episode_extract.go",
					"pivoted := commandPivoted(win.firstFailCmd, ev.command)",
					"pivoted := commandPivoted(win.lastFailCmd, ev.command) || "+
						"commandPivoted(win.firstFailCmd, ev.command)",
				)
				b.addBash(
					"go test -v ./internal/dream",
					benchVerboseGoTestFail(
						"internal/dream",
						"TestBuildEpisodeDigest/repeated_failures",
						"episode_extract_test.go:265",
						"TurnRange = [2 8], want [2 10]",
					),
					true,
				)
				b.addEdit(
					"internal/dream/episode_extract.go",
					"TurnRange: [2]int{win.startTurn, win.lastTurn},",
					"TurnRange: [2]int{win.startTurn, ev.turn},",
				)
				b.addBash(
					"go test -v ./internal/dream",
					benchVerboseGoTestFail(
						"internal/dream",
						"TestBuildEpisodeDigest/high_churn_files",
						"episode_extract_test.go:377",
						"InterleavedErrors = 1, want 2",
					),
					true,
				)
				b.addEdit(
					"internal/dream/episode_extract.go",
					"st.interleavedErrors++",
					"st.interleavedErrors += st.pendingErrors\n\t\tst.pendingErrors = 0",
				)
				b.addBash(
					"go test -v ./internal/dream",
					benchVerboseGoTestPass("internal/dream", []string{
						"TestBuildEpisodeDigest",
						"TestEpisodeFilter",
						"TestRedactEpisodeText",
						"TestEpisodeCrossHarness",
					}),
					false,
				)
				b.addAssistantText(
					"Resolved all three window and churn-accounting " +
						"regressions in internal/dream/episode_extract.go.",
				)
				return b.lines
			},
			check: func(t *testing.T, d dream.EpisodeDigest, _ string) {
				if len(d.HighChurnFiles) == 0 {
					t.Fatalf("HighChurnFiles is empty, want episode_extract.go")
				}
				got := d.HighChurnFiles[0]
				wantPath := "<project>/internal/dream/episode_extract.go"
				if got.Path != wantPath {
					t.Errorf(
						"HighChurnFiles[0].Path = %q, want %q",
						got.Path, wantPath,
					)
				}
				if got.Edits < 3 || got.InterleavedErrors < 2 {
					t.Errorf(
						"HighChurnFiles[0] = %+v, want Edits>=3 and InterleavedErrors>=2",
						got,
					)
				}
				if len(d.FrictionChains) == 0 {
					t.Errorf("expected >= 1 FrictionChain, got 0")
				}
				if !slices.Contains(
					d.VerificationCommands, "go test -v ./internal/dream",
				) {
					t.Errorf(
						"VerificationCommands = %v, want go test -v ./internal/dream",
						d.VerificationCommands,
					)
				}
			},
		},
		{
			name:       "friction_user_correction",
			filename:   "friction-user-correction.jsonl",
			tool:       cfgSession.ToolClaudeCode,
			wantSignal: true,
			build: func() []string {
				b := newClaudeBuilder(
					t, "friction-corr-004", "feat/i18n-fold",
					base.Add(240*time.Minute),
				)
				b.addSnapshot(
					"internal/dream/known.go",
					"internal/i18n/fold.go",
				)
				b.addUser(
					"Add case-insensitive source normalization in " +
						"internal/dream/known.go and make sure compliance " +
						"tests pass.",
				)
				b.addRead(
					"internal/dream/known.go",
					benchNumberedGoSource(
						"dream",
						"NormalizeSource",
						"dream pass source normalization",
					),
				)
				b.addRead(
					"internal/i18n/fold.go",
					benchNumberedGoSource(
						"i18n",
						"Fold",
						"Unicode-aware case folding for identifiers",
					),
				)
				b.addRead(
					"internal/compliance/no_strings_tolower_test.go",
					benchNumberedGoSource(
						"compliance",
						"auditDirectCaseCalls",
						"AST enforcement banning locale-naive case calls",
					),
				)
				b.addEdit(
					"internal/dream/known.go",
					"return strings.TrimSpace(s)",
					"return strings.TrimSpace(rawNormalized(s))",
				)
				b.addAssistantText(
					"Updated internal/dream/known.go to normalize input " +
						"case before matching against KnownSources.",
				)
				b.addUser(
					"No, don't use strings.ToLower here — use i18n.Fold instead",
				)
				b.addAssistantText(
					"Good catch — replacing that helper with i18n.Fold and " +
						"running the compliance suite now.",
				)
				b.addEdit(
					"internal/dream/known.go",
					"return strings.TrimSpace(rawNormalized(s))",
					"return i18n.Fold(strings.TrimSpace(s))",
				)
				b.addBash(
					"go test ./internal/compliance/...",
					benchVerboseGoTestPass("internal/compliance", []string{
						"TestNoDirectStringsToLower",
						"TestDisclosureDiscipline",
						"TestCodeownersCoverage",
						"TestHooksWiring",
					}),
					false,
				)
				b.addAssistantText(
					"Switched to i18n.Fold and verified " +
						"go test ./internal/compliance/... passes.",
				)
				return b.lines
			},
			check: func(t *testing.T, d dream.EpisodeDigest, _ string) {
				if len(d.UserCorrections) != 1 {
					t.Fatalf(
						"len(UserCorrections) = %d, want 1 (%+v)",
						len(d.UserCorrections), d.UserCorrections,
					)
				}
				snip := d.UserCorrections[0].Snippet
				if !strings.HasPrefix(snip, cfgDream.UntrustedOpen) ||
					!strings.HasSuffix(snip, cfgDream.UntrustedClose) ||
					!strings.Contains(snip, "i18n.Fold") {
					t.Errorf(
						"UserCorrections[0].Snippet = %q, want untrusted-wrapped i18n.Fold correction",
						snip,
					)
				}
				if !slices.Contains(
					d.VerificationCommands,
					"go test ./internal/compliance/...",
				) {
					t.Errorf(
						"VerificationCommands = %v, want go test ./internal/compliance/...",
						d.VerificationCommands,
					)
				}
			},
		},
		{
			name:       "friction_codex_exit_pivot",
			filename:   "rollout-2026-12-05T13-30-00-friction-codex-exit-pivot.jsonl",
			tool:       cfgSession.ToolCodex,
			wantSignal: true,
			build: func() []string {
				b := newCodexBuilder(
					t, "friction-codex-005", "feat/windows-cgo-test",
					base.Add(270*time.Minute),
				)
				b.addUser(
					"Fix the episode scan tests under " + benchProjRoot +
						" where go test fails without gcc, and verify clean " +
						"execution.",
				)
				b.addExecCommand(
					"cat "+benchProjRoot+"/internal/dream/episode_scan.go",
					benchNumberedGoSource(
						"dream",
						"ScanAndSyncEpisodes",
						"episode discovery, delta filtering, and atomic writes",
					),
					0,
				)
				b.addExecCommand(
					"cat "+benchProjRoot+"/internal/dream/episode_scan_internal.go",
					benchNumberedGoSource(
						"dream",
						"collectEpisodeLookback",
						"newest-first lookback sorting over dreams/episodes",
					),
					0,
				)
				b.addExecCommand(
					"cat "+benchProjRoot+"/internal/dream/episode_scan_test.go",
					benchNumberedGoSource(
						"dream_test",
						"verifyEpisodeDeltaCaps",
						"bounded delta and lookback test assertions",
					),
					0,
				)
				b.addExecCommand(
					"go test ./internal/dream",
					"# runtime/cgo\n"+
						"cgo: C compiler \"gcc\" not found: exec: \"gcc\": "+
						"executable file not found in %PATH%\n"+
						"FAIL\tgithub.com/ActiveMemory/ctx/internal/dream [build failed]\n",
					2,
				)
				b.addApplyPatch(
					"internal/dream/episode_scan.go",
					"if maxFiles < 0 { maxFiles = 0 }",
					"if maxFiles <= 0 { maxFiles = cfgDream.DefaultMax }",
				)
				b.addLocalShell(
					[]string{
						"bash", "-lc", "CGO_ENABLED=0 go test ./internal/dream",
					},
					benchVerboseGoTestFail(
						"internal/dream",
						"TestScanAndSyncEpisodes/max_delta_cap",
						"episode_scan_test.go:462",
						"ActionableDelta = 5 items, want 2",
					),
					1,
				)
				b.addApplyPatch(
					"internal/dream/episode_scan.go",
					"if maxFiles <= 0 { maxFiles = cfgDream.DefaultMax }",
					"if maxFiles > 0 && len(candidates) > maxFiles { candidates = candidates[:maxFiles] }",
				)
				b.addLocalShell(
					[]string{
						"bash", "-lc", "CGO_ENABLED=0 go test ./internal/dream",
					},
					benchVerboseGoTestPass("internal/dream", []string{
						"TestScanAndSyncEpisodes",
						"TestBuildEpisodeDigest",
						"TestEpisodeCrossHarness",
						"TestEpisodeFilter",
					}),
					0,
				)
				b.addTokenCount(21800, 14100, 980)
				b.addAssistant(
					"Pivoted to CGO_ENABLED=0 to bypass the missing gcc " +
						"toolchain, fixed the maxFiles truncation bug in " +
						"episode_scan.go, and confirmed go test passes.",
				)
				return b.lines
			},
			check: func(t *testing.T, d dream.EpisodeDigest, _ string) {
				if len(d.FrictionChains) != 1 {
					t.Fatalf(
						"len(FrictionChains) = %d, want 1 (%+v)",
						len(d.FrictionChains), d.FrictionChains,
					)
				}
				fc := d.FrictionChains[0]
				if fc.Kind != cfgDream.FrictionKindRetryPivot {
					t.Errorf(
						"Kind = %q, want %q",
						fc.Kind, cfgDream.FrictionKindRetryPivot,
					)
				}
				if len(fc.FailedCalls) != 2 {
					t.Errorf(
						"len(FailedCalls) = %d, want 2",
						len(fc.FailedCalls),
					)
				}
				if !strings.Contains(fc.PivotAction, "CGO_ENABLED=0") {
					t.Errorf(
						"PivotAction = %q, want substring CGO_ENABLED=0",
						fc.PivotAction,
					)
				}
				if !slices.Contains(
					d.VerificationCommands, "go test ./internal/dream",
				) {
					t.Errorf(
						"VerificationCommands = %v, want go test ./internal/dream",
						d.VerificationCommands,
					)
				}
			},
		},
	}
}

// TestEpisodeMeasurementGate validates the T21 measurement targets in
// specs/plans/ctx-dream-session-distill.md across a realistic
// 10-session Claude Code + Codex corpus (5 routine/clean + 5 friction):
//   - 0 / 5 false positives on routine sessions
//   - 5 / 5 true positives on friction sessions
//   - > 90% byte compression across the corpus (plus logged
//     actionable-only compression)
//
// The < 200ms extraction budget depends on wall-clock time, so
// BenchmarkBuildEpisodeDigestCorpus checks it, under -bench only.
func TestEpisodeMeasurementGate(t *testing.T) {
	isolateEpisodeEnv(t)
	dir := t.TempDir()
	corpus := buildBenchCorpus(t)
	if len(corpus) != 10 {
		t.Fatalf("corpus length = %d, want 10", len(corpus))
	}

	type writtenFixture struct {
		spec     benchSessionCase
		path     string
		rawBytes int
	}

	fixtures := make([]writtenFixture, 0, len(corpus))
	for _, tc := range corpus {
		path := writeJSONLLines(t, dir, tc.filename, tc.build())
		info, statErr := os.Stat(path)
		if statErr != nil {
			t.Fatalf("stat fixture %s: %v", path, statErr)
		}
		fixtures = append(fixtures, writtenFixture{
			spec:     tc,
			path:     path,
			rawBytes: int(info.Size()),
		})
	}

	type evalOutcome struct {
		spec          benchSessionCase
		rawBytes      int
		digest        dream.EpisodeDigest
		hasSignal     bool
		marshaledJSON []byte
	}

	opts := dream.EpisodeOpts{
		ProjectRoot: benchProjRoot,
		HomeDir:     benchHomeDir,
	}

	outcomes := make([]evalOutcome, 0, len(fixtures))
	for _, fx := range fixtures {
		sessions, parseErr := parser.ParseFile(fx.path)
		if parseErr != nil {
			t.Fatalf("parser.ParseFile(%s): %v", fx.spec.name, parseErr)
		}
		if len(sessions) != 1 || sessions[0] == nil {
			t.Fatalf(
				"parser.ParseFile(%s): got %d sessions, want 1",
				fx.spec.name, len(sessions),
			)
		}
		if sessions[0].Tool != fx.spec.tool {
			t.Fatalf(
				"%s: tool = %q, want %q",
				fx.spec.name, sessions[0].Tool, fx.spec.tool,
			)
		}
		digest, hasSignal := dream.BuildEpisodeDigest(sessions[0], opts)
		marshaled, marshalErr := json.Marshal(digest)
		if marshalErr != nil {
			t.Fatalf("json.Marshal(%s): %v", fx.spec.name, marshalErr)
		}
		outcomes = append(outcomes, evalOutcome{
			spec:          fx.spec,
			rawBytes:      fx.rawBytes,
			digest:        digest,
			hasSignal:     hasSignal,
			marshaledJSON: marshaled,
		})
	}

	var (
		falsePositives        int
		truePositives         int
		totalRawBytes         int
		totalDigestBytes      int
		actionableRawBytes    int
		actionableDigestBytes int
	)

	for _, out := range outcomes {
		totalRawBytes += out.rawBytes
		persistedBytes := 0
		if out.hasSignal {
			persistedBytes = len(out.marshaledJSON)
			totalDigestBytes += persistedBytes
		}
		if out.spec.wantSignal {
			actionableRawBytes += out.rawBytes
			actionableDigestBytes += len(out.marshaledJSON)
			if out.hasSignal {
				truePositives++
			}
		} else if out.hasSignal {
			falsePositives++
		}

		t.Logf(
			"session=%-32s tool=%-11s raw=%6dB digest=%5dB "+
				"signal=%-5v (want=%-5v) chains=%d churn=%d corr=%d verify=%d",
			out.spec.name,
			out.spec.tool,
			out.rawBytes,
			persistedBytes,
			out.hasSignal,
			out.spec.wantSignal,
			len(out.digest.FrictionChains),
			len(out.digest.HighChurnFiles),
			len(out.digest.UserCorrections),
			len(out.digest.VerificationCommands),
		)

		t.Run(out.spec.name, func(t *testing.T) {
			if out.hasSignal != out.spec.wantSignal {
				t.Fatalf(
					"hasSignal = %v, want %v; digest = %s",
					out.hasSignal, out.spec.wantSignal, out.marshaledJSON,
				)
			}
			rawJSON := string(out.marshaledJSON)
			if strings.Contains(rawJSON, benchProjRoot) ||
				strings.Contains(rawJSON, benchHomeDir) {
				t.Errorf(
					"digest leaked raw projectRoot or homeDir: %s", rawJSON,
				)
			}
			if !out.spec.wantSignal {
				if len(out.digest.FrictionChains) != 0 ||
					len(out.digest.HighChurnFiles) != 0 ||
					len(out.digest.UserCorrections) != 0 {
					t.Errorf(
						"routine session carried unexpected signals: %s",
						rawJSON,
					)
				}
			}
			if out.spec.check != nil {
				out.spec.check(t, out.digest, rawJSON)
			}
		})
	}

	compressionRatio := float64(totalRawBytes-totalDigestBytes) /
		float64(totalRawBytes)
	actionableCompressionRatio := float64(
		actionableRawBytes-actionableDigestBytes,
	) / float64(actionableRawBytes)

	t.Logf(
		"MEASUREMENT GATE: falsePositives=%d/5 truePositives=%d/5 "+
			"totalRawBytes=%d totalDigestBytes=%d compressionPct=%.2f%% "+
			"actionableRawBytes=%d actionableDigestBytes=%d "+
			"actionableCompressionPct=%.2f%%",
		falsePositives,
		truePositives,
		totalRawBytes,
		totalDigestBytes,
		compressionRatio*100,
		actionableRawBytes,
		actionableDigestBytes,
		actionableCompressionRatio*100,
	)

	if falsePositives != 0 {
		t.Errorf("falsePositives = %d/5, want 0/5", falsePositives)
	}
	if truePositives != 5 {
		t.Errorf("truePositives = %d/5, want 5/5", truePositives)
	}
	if compressionRatio <= benchMinCompressionRatio {
		t.Errorf(
			"corpus compression ratio = %.4f (%.2f%%), want > %.2f%% "+
				"(raw=%dB digest=%dB)",
			compressionRatio,
			compressionRatio*100,
			benchMinCompressionRatio*100,
			totalRawBytes,
			totalDigestBytes,
		)
	}
	if actionableCompressionRatio <= benchMinCompressionRatio {
		t.Errorf(
			"actionable-only compression ratio = %.4f (%.2f%%), want > %.2f%% "+
				"(raw=%dB digest=%dB)",
			actionableCompressionRatio,
			actionableCompressionRatio*100,
			benchMinCompressionRatio*100,
			actionableRawBytes,
			actionableDigestBytes,
		)
	}
}

// BenchmarkBuildEpisodeDigestCorpus measures repeated extraction speed
// over the 10-session realistic corpus (ParseFile + BuildEpisodeDigest
// + json.Marshal). One op is one corpus pass; the benchmark fails when
// the average pass reaches the T21 budget, benchMaxTotalDuration.
func BenchmarkBuildEpisodeDigestCorpus(b *testing.B) {
	dir := b.TempDir()
	corpus := buildBenchCorpus(b)
	paths := make([]string, 0, len(corpus))
	for _, tc := range corpus {
		path := filepath.Join(dir, tc.filename)
		body := strings.Join(tc.build(), "\n") + "\n"
		if err := writeFixture(path, body); err != nil {
			b.Fatalf("write benchmark fixture %s: %v", path, err)
		}
		paths = append(paths, path)
	}
	opts := dream.EpisodeOpts{
		ProjectRoot: benchProjRoot,
		HomeDir:     benchHomeDir,
	}

	b.ResetTimer()
	for b.Loop() {
		for _, p := range paths {
			sessions, parseErr := parser.ParseFile(p)
			if parseErr != nil || len(sessions) != 1 {
				b.Fatalf("parse %s: err=%v count=%d", p, parseErr, len(sessions))
			}
			digest, _ := dream.BuildEpisodeDigest(sessions[0], opts)
			if _, marshalErr := json.Marshal(digest); marshalErr != nil {
				b.Fatalf("marshal %s: %v", p, marshalErr)
			}
		}
	}
	perPass := b.Elapsed() / time.Duration(b.N)
	if perPass >= benchMaxTotalDuration {
		b.Errorf(
			"10-session extraction = %s/op, want < %s",
			perPass, benchMaxTotalDuration,
		)
	}
}
