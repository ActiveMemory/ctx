//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package freehand

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/assets/read/agent"
	cfgAsset "github.com/ActiveMemory/ctx/internal/config/asset"
	cfgEnv "github.com/ActiveMemory/ctx/internal/config/env"
	cfgFreeHand "github.com/ActiveMemory/ctx/internal/config/freehand"
	"github.com/ActiveMemory/ctx/internal/config/fs"
	cfgHook "github.com/ActiveMemory/ctx/internal/config/hook"
	cfgSetup "github.com/ActiveMemory/ctx/internal/config/setup"
	errInit "github.com/ActiveMemory/ctx/internal/err/initialize"
	errSetup "github.com/ActiveMemory/ctx/internal/err/setup"
	"github.com/ActiveMemory/ctx/internal/i18n"
)

func testCmd(buf *bytes.Buffer) *cobra.Command {
	cmd := &cobra.Command{}
	cmd.SetOut(buf)
	cmd.SetErr(buf)
	return cmd
}

// isolateFreeHandEnv points HOME and FREEHAND_HOME at fresh temp dirs
// and sets PATH to a directory holding only a fake ctx: launchCommand
// resolves it, and no freehand binary is found.
func isolateFreeHandEnv(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	fhHome := filepath.Join(t.TempDir(), "freehand-home")
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv(cfgFreeHand.EnvHome, fhHome)
	binDir := t.TempDir()
	seedFakeBinary(t, binDir, "ctx")
	t.Setenv("PATH", binDir)
	return fhHome
}

func withTempProject(t *testing.T) (string, string) {
	t.Helper()
	fhHome := isolateFreeHandEnv(t)
	proj := t.TempDir()
	origDir, wdErr := os.Getwd()
	if wdErr != nil {
		t.Fatalf("getwd: %v", wdErr)
	}
	if chErr := os.Chdir(proj); chErr != nil {
		t.Fatalf("chdir: %v", chErr)
	}
	t.Cleanup(func() {
		if err := os.Chdir(origDir); err != nil {
			t.Log(err)
		}
	})
	return proj, fhHome
}

func configFilePath(fhHome string) string {
	return filepath.Join(fhHome, cfgFreeHand.FileConfig)
}

func seedFile(t *testing.T, path string, data []byte, perm os.FileMode) {
	t.Helper()
	clean := filepath.Clean(path)
	if mkErr := os.MkdirAll(filepath.Dir(clean), 0o755); mkErr != nil {
		t.Fatalf("mkdir: %v", mkErr)
	}
	if wErr := os.WriteFile(clean, data, perm); wErr != nil {
		t.Fatalf("write %s: %v", path, wErr)
	}
}

func readFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return data
}

func readJSONObject(t *testing.T, path string) map[string]any {
	t.Helper()
	raw := readFile(t, path)
	var obj map[string]any
	if err := json.Unmarshal(raw, &obj); err != nil {
		t.Fatalf("unmarshal %s: %v\n%s", path, err, raw)
	}
	return obj
}

func seedFakeBinary(t *testing.T, dir, name string) string {
	t.Helper()
	if mkErr := os.MkdirAll(dir, 0o755); mkErr != nil {
		t.Fatalf("mkdir bin dir: %v", mkErr)
	}
	binName := name
	content := []byte("#!/bin/sh\nexit 0\n")
	if runtime.GOOS == "windows" {
		binName = name + ".exe"
		content = []byte("MZ")
	}
	full := filepath.Join(dir, binName)
	if wErr := os.WriteFile(full, content, 0o755); wErr != nil {
		t.Fatalf("write fake binary: %v", wErr)
	}
	return full
}

func skillFilePath(name string) string {
	return filepath.Join(cfgSetup.SkillsPathFreeHand, name, cfgHook.FileSKILLMd)
}

// --- MergePostTurnHook unit tests (8-case config matrix) ---

func TestMergePostTurnHook_MissingAndEmptyCreatesFreshConfig(t *testing.T) {
	const wantCmd = `"/usr/local/bin/ctx" system freehand-post-turn`

	for _, tc := range []struct {
		name string
		in   []byte
	}{
		{"nil", nil},
		{"empty", []byte{}},
		{"whitespace", []byte("  \n\t \n")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, outcome, err := MergePostTurnHook(tc.in, wantCmd)
			if err != nil {
				t.Fatalf("MergePostTurnHook: %v", err)
			}
			if outcome != OutcomeCreated {
				t.Fatalf("outcome = %v, want OutcomeCreated", outcome)
			}
			if !strings.HasSuffix(string(out), "\n") {
				t.Fatalf("expected trailing LF newline:\n%q", out)
			}

			var cfg map[string]any
			if jErr := json.Unmarshal(out, &cfg); jErr != nil {
				t.Fatalf("invalid JSON output: %v\n%s", jErr, out)
			}
			hooks, ok := cfg[cfgFreeHand.KeyHooks].(map[string]any)
			if !ok {
				t.Fatalf("missing hooks object: %#v", cfg)
			}
			entries, ok := hooks[cfgFreeHand.KeyPostTurn].([]any)
			if !ok || len(entries) != 1 {
				t.Fatalf("post_turn = %#v, want 1-element slice", hooks[cfgFreeHand.KeyPostTurn])
			}
			entry, ok := entries[0].(map[string]any)
			if !ok {
				t.Fatalf("entry = %#v, want object", entries[0])
			}
			if entry[cfgFreeHand.KeyCommand] != wantCmd {
				t.Errorf("command = %v, want %q", entry[cfgFreeHand.KeyCommand], wantCmd)
			}
			if entry[cfgFreeHand.KeyTimeoutS] != float64(cfgFreeHand.PostTurnTimeoutSec) {
				t.Errorf("timeout_s = %v, want %d", entry[cfgFreeHand.KeyTimeoutS], cfgFreeHand.PostTurnTimeoutSec)
			}
		})
	}
}

func TestMergePostTurnHook_PreservesConnectionsProjectsAndForeignHooks(t *testing.T) {
	const wantCmd = `"/usr/local/bin/ctx" system freehand-post-turn`
	seed := []byte(`{
  "connections": {"anthropic": {"model": "claude-sonnet"}},
  "projects": {"/work/repo": "trusted"},
  "hooks": {
    "on_session_start": ["~/welcome.sh"],
    "post_turn": [{"command": "~/notify.sh", "timeout_s": 10}]
  }
}
`)
	out, outcome, err := MergePostTurnHook(seed, wantCmd)
	if err != nil {
		t.Fatalf("MergePostTurnHook: %v", err)
	}
	if outcome != OutcomeMerged {
		t.Fatalf("outcome = %v, want OutcomeMerged", outcome)
	}

	var cfg map[string]any
	if jErr := json.Unmarshal(out, &cfg); jErr != nil {
		t.Fatalf("invalid JSON: %v", jErr)
	}
	conns, ok := cfg["connections"].(map[string]any)
	if !ok || conns["anthropic"] == nil {
		t.Fatalf("connections not preserved: %#v", cfg["connections"])
	}
	projects, ok := cfg[cfgFreeHand.KeyProjects].(map[string]any)
	if !ok || projects["/work/repo"] != "trusted" {
		t.Fatalf("projects not preserved: %#v", cfg[cfgFreeHand.KeyProjects])
	}
	hooks := cfg[cfgFreeHand.KeyHooks].(map[string]any)
	if start, ok := hooks["on_session_start"].([]any); !ok || len(start) != 1 || start[0] != "~/welcome.sh" {
		t.Fatalf("on_session_start not preserved: %#v", hooks["on_session_start"])
	}
	postTurn := hooks[cfgFreeHand.KeyPostTurn].([]any)
	if len(postTurn) != 2 {
		t.Fatalf("post_turn len = %d, want 2: %#v", len(postTurn), postTurn)
	}
	first := postTurn[0].(map[string]any)
	if first["command"] != "~/notify.sh" {
		t.Errorf("first entry = %#v, want foreign ~/notify.sh first", first)
	}
	second := postTurn[1].(map[string]any)
	if second["command"] != wantCmd || second["timeout_s"] != float64(5) {
		t.Errorf("second entry = %#v, want ctx hook", second)
	}
}

func TestMergePostTurnHook_NormalizesStringAndObjectShapes(t *testing.T) {
	const wantCmd = `"/usr/local/bin/ctx" system freehand-post-turn`

	t.Run("bare foreign string", func(t *testing.T) {
		seed := []byte(`{"hooks":{"post_turn":"~/notify.sh"}}`)
		out, outcome, err := MergePostTurnHook(seed, wantCmd)
		if err != nil {
			t.Fatalf("MergePostTurnHook: %v", err)
		}
		if outcome != OutcomeMerged {
			t.Fatalf("outcome = %v, want OutcomeMerged", outcome)
		}
		var cfg map[string]any
		if jErr := json.Unmarshal(out, &cfg); jErr != nil {
			t.Fatal(jErr)
		}
		entries := cfg["hooks"].(map[string]any)["post_turn"].([]any)
		if len(entries) != 2 {
			t.Fatalf("len = %d, want 2: %#v", len(entries), entries)
		}
		if entries[0] != "~/notify.sh" {
			t.Errorf("entries[0] = %#v, want ~/notify.sh", entries[0])
		}
		if entries[1].(map[string]any)["command"] != wantCmd {
			t.Errorf("entries[1] = %#v, want ctx command", entries[1])
		}
	})

	t.Run("bare owned string upgraded to canonical object", func(t *testing.T) {
		seed := []byte(`{"hooks":{"post_turn":"ctx system freehand-post-turn"}}`)
		out, outcome, err := MergePostTurnHook(seed, wantCmd)
		if err != nil {
			t.Fatalf("MergePostTurnHook: %v", err)
		}
		if outcome != OutcomeMerged {
			t.Fatalf("outcome = %v, want OutcomeMerged", outcome)
		}
		var cfg map[string]any
		if jErr := json.Unmarshal(out, &cfg); jErr != nil {
			t.Fatal(jErr)
		}
		entries := cfg["hooks"].(map[string]any)["post_turn"].([]any)
		if len(entries) != 1 {
			t.Fatalf("len = %d, want 1: %#v", len(entries), entries)
		}
		entry := entries[0].(map[string]any)
		if entry["command"] != wantCmd || entry["timeout_s"] != float64(5) {
			t.Errorf("entry = %#v, want canonical ctx object", entry)
		}
	})

	t.Run("single foreign object", func(t *testing.T) {
		seed := []byte(`{"hooks":{"post_turn":{"command":"~/notify.sh","timeout_s":10}}}`)
		out, outcome, err := MergePostTurnHook(seed, wantCmd)
		if err != nil {
			t.Fatalf("MergePostTurnHook: %v", err)
		}
		if outcome != OutcomeMerged {
			t.Fatalf("outcome = %v, want OutcomeMerged", outcome)
		}
		var cfg map[string]any
		if jErr := json.Unmarshal(out, &cfg); jErr != nil {
			t.Fatal(jErr)
		}
		entries := cfg["hooks"].(map[string]any)["post_turn"].([]any)
		if len(entries) != 2 {
			t.Fatalf("len = %d, want 2: %#v", len(entries), entries)
		}
		if entries[0].(map[string]any)["command"] != "~/notify.sh" {
			t.Errorf("entries[0] = %#v, want foreign entry preserved first", entries[0])
		}
		if entries[1].(map[string]any)["command"] != wantCmd {
			t.Errorf("entries[1] = %#v, want ctx entry appended", entries[1])
		}
	})
}

func TestMergePostTurnHook_IdempotentSkipAndInPlaceRefresh(t *testing.T) {
	const oldCmd = `"/old/bin/ctx" system freehand-post-turn`
	const newCmd = `"/new/bin/ctx" system freehand-post-turn`

	initial, outcome, err := MergePostTurnHook(nil, oldCmd)
	if err != nil || outcome != OutcomeCreated {
		t.Fatalf("initial merge: outcome=%v err=%v", outcome, err)
	}

	// Second call with identical command skips without writing.
	out, outcome, err := MergePostTurnHook(initial, oldCmd)
	if err != nil {
		t.Fatalf("second merge: %v", err)
	}
	if outcome != OutcomeSkipped || out != nil {
		t.Fatalf("expected (nil, OutcomeSkipped), got (%q, %v)", out, outcome)
	}

	// Path change refreshes in place while preserving surrounding foreign hooks.
	seed := []byte(`{
  "hooks": {
    "post_turn": [
      "~/before.sh",
      {"command": "\"/old/bin/ctx\" system freehand-post-turn", "timeout_s": 5},
      "~/after.sh"
    ]
  }
}`)
	refreshed, outcome, err := MergePostTurnHook(seed, newCmd)
	if err != nil {
		t.Fatalf("refresh merge: %v", err)
	}
	if outcome != OutcomeMerged {
		t.Fatalf("outcome = %v, want OutcomeMerged", outcome)
	}
	var cfg map[string]any
	if jErr := json.Unmarshal(refreshed, &cfg); jErr != nil {
		t.Fatal(jErr)
	}
	entries := cfg["hooks"].(map[string]any)["post_turn"].([]any)
	if len(entries) != 3 {
		t.Fatalf("len = %d, want 3 (in-place refresh, no duplicate): %#v", len(entries), entries)
	}
	if entries[0] != "~/before.sh" || entries[2] != "~/after.sh" {
		t.Fatalf("foreign order not preserved: %#v", entries)
	}
	mid := entries[1].(map[string]any)
	if mid["command"] != newCmd || mid["timeout_s"] != float64(5) {
		t.Fatalf("mid entry = %#v, want refreshed ctx hook", mid)
	}

	// Timeout drift also triggers refresh.
	staleTimeout := []byte(`{"hooks":{"post_turn":[{"command":"\"/new/bin/ctx\" system freehand-post-turn","timeout_s":30}]}}`)
	fixed, outcome, err := MergePostTurnHook(staleTimeout, newCmd)
	if err != nil || outcome != OutcomeMerged {
		t.Fatalf("timeout refresh: outcome=%v err=%v", outcome, err)
	}
	if !strings.Contains(string(fixed), `"timeout_s": 5`) {
		t.Fatalf("timeout_s not reset to 5:\n%s", fixed)
	}

	// Single matching object shape skips idempotently.
	singleMatching := []byte(`{"hooks":{"post_turn":{"command":"\"/new/bin/ctx\" system freehand-post-turn","timeout_s":5}}}`)
	singleOut, singleOutcome, singleErr := MergePostTurnHook(singleMatching, newCmd)
	if singleErr != nil {
		t.Fatalf("single matching object: %v", singleErr)
	}
	if singleOutcome != OutcomeSkipped || singleOut != nil {
		t.Fatalf(
			"single matching object = (%q, %v), want (nil, OutcomeSkipped)",
			singleOut, singleOutcome,
		)
	}
}

func TestMergePostTurnHook_DeduplicatesMultipleOwnedEntries(t *testing.T) {
	const wantCmd = `"/new/bin/ctx" system freehand-post-turn`

	t.Run("replaces first owned and drops extra owned preserving foreign", func(t *testing.T) {
		seed := []byte(`{
  "hooks": {
    "post_turn": [
      "~/before.sh",
      "ctx system freehand-post-turn",
      "~/middle.sh",
      {"command": "\"/old/bin/ctx\" system freehand-post-turn", "timeout_s": 5},
      {"command": "\"/new/bin/ctx\" system freehand-post-turn", "timeout_s": 5},
      "~/after.sh"
    ]
  }
}`)
		out, outcome, err := MergePostTurnHook(seed, wantCmd)
		if err != nil {
			t.Fatalf("MergePostTurnHook: %v", err)
		}
		if outcome != OutcomeMerged {
			t.Fatalf("outcome = %v, want OutcomeMerged", outcome)
		}
		var cfg map[string]any
		if jErr := json.Unmarshal(out, &cfg); jErr != nil {
			t.Fatal(jErr)
		}
		entries := cfg[cfgFreeHand.KeyHooks].(map[string]any)[cfgFreeHand.KeyPostTurn].([]any)
		if len(entries) != 4 {
			t.Fatalf("len = %d, want 4: %#v", len(entries), entries)
		}
		if entries[0] != "~/before.sh" || entries[2] != "~/middle.sh" || entries[3] != "~/after.sh" {
			t.Fatalf("foreign entries/order not preserved: %#v", entries)
		}
		owned := entries[1].(map[string]any)
		if owned[cfgFreeHand.KeyCommand] != wantCmd ||
			owned[cfgFreeHand.KeyTimeoutS] != float64(cfgFreeHand.PostTurnTimeoutSec) {
			t.Fatalf("deduplicated entry = %#v, want canonical ctx hook", owned)
		}
	})

	t.Run("deduplicates even when first owned already matches", func(t *testing.T) {
		seed := []byte(`{
  "hooks": {
    "post_turn": [
      {"command": "\"/new/bin/ctx\" system freehand-post-turn", "timeout_s": 5},
      "ctx system freehand-post-turn"
    ]
  }
}`)
		out, outcome, err := MergePostTurnHook(seed, wantCmd)
		if err != nil {
			t.Fatalf("MergePostTurnHook: %v", err)
		}
		if outcome != OutcomeMerged {
			t.Fatalf("outcome = %v, want OutcomeMerged (must drop duplicate)", outcome)
		}
		var cfg map[string]any
		if jErr := json.Unmarshal(out, &cfg); jErr != nil {
			t.Fatal(jErr)
		}
		entries := cfg[cfgFreeHand.KeyHooks].(map[string]any)[cfgFreeHand.KeyPostTurn].([]any)
		if len(entries) != 1 {
			t.Fatalf("len = %d, want 1 after dedup: %#v", len(entries), entries)
		}
	})
}

func TestMergePostTurnHook_RejectsInvalidAndNonObjectInputs(t *testing.T) {
	const wantCmd = `"/usr/local/bin/ctx" system freehand-post-turn`

	cases := []struct {
		name string
		raw  string
	}{
		{"malformed JSON", `{not json`},
		{"json null", `null`},
		{"json array", `[1, 2, 3]`},
		{"json string", `"hello"`},
		{"json number", `42`},
		{"json bool", `true`},
		{"hooks array", `{"hooks": []}`},
		{"hooks string", `{"hooks": "invalid"}`},
		{"post_turn number", `{"hooks": {"post_turn": 123}}`},
		{"post_turn bool", `{"hooks": {"post_turn": true}}`},
		{"trailing garbage", `{} garbage`},
		{"trailing object", `{} {}`},
		{"trailing bracket", `{} ]`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out, _, err := MergePostTurnHook([]byte(tc.raw), wantCmd)
			if err == nil {
				t.Fatalf("expected error for %s, got nil (out=%q)", tc.name, out)
			}
			if out != nil {
				t.Fatalf("expected nil bytes on error, got %q", out)
			}
		})
	}
}

func TestMergePostTurnHook_PostTurnInvalidReturnsDedicatedError(t *testing.T) {
	const wantCmd = `'/usr/local/bin/ctx' system freehand-post-turn`
	wantMsg := errSetup.PostTurnInvalid().Error()

	for _, tc := range []struct {
		name string
		raw  string
	}{
		{"number", `{"hooks": {"post_turn": 5}}`},
		{"bool", `{"hooks": {"post_turn": true}}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, _, err := MergePostTurnHook([]byte(tc.raw), wantCmd)
			if err == nil {
				t.Fatalf("expected error, got nil (out=%q)", out)
			}
			if err.Error() != wantMsg {
				t.Errorf("err = %q, want %q", err.Error(), wantMsg)
			}
		})
	}

	// Non-object hooks field must still return HooksNotObject, not PostTurnInvalid.
	_, _, hooksErr := MergePostTurnHook([]byte(`{"hooks": []}`), wantCmd)
	if hooksErr == nil || hooksErr.Error() != errSetup.HooksNotObject().Error() {
		t.Errorf("hooks=[] err = %v, want %q", hooksErr, errSetup.HooksNotObject().Error())
	}
}

func TestMergePostTurnHook_PreservesShellOperatorsAndLargeIntegers(t *testing.T) {
	const wantCmd = `'/usr/local/bin/ctx' system freehand-post-turn`
	const foreignHook = `echo a && echo b > /tmp/out < /tmp/in`
	const largeInt = `9007199254740993`

	seed := []byte(`{
  "account_id": ` + largeInt + `,
  "hooks": {
    "post_turn": [
      {"command": "` + foreignHook + `", "timeout_s": 10}
    ]
  }
}
`)
	out, outcome, err := MergePostTurnHook(seed, wantCmd)
	if err != nil {
		t.Fatalf("MergePostTurnHook: %v", err)
	}
	if outcome != OutcomeMerged {
		t.Fatalf("outcome = %v, want OutcomeMerged", outcome)
	}

	text := string(out)
	if !strings.Contains(text, foreignHook) {
		t.Errorf("foreign hook shell operators were altered:\n%s", text)
	}
	for _, escaped := range []string{`\u0026`, `\u003e`, `\u003c`} {
		if strings.Contains(text, escaped) {
			t.Errorf("output contains HTML-escaped %s:\n%s", escaped, text)
		}
	}
	if !strings.Contains(text, `"account_id": `+largeInt) {
		t.Errorf("large integer %s lost precision:\n%s", largeInt, text)
	}

	// Re-running merge must match json.Number timeout_s and skip idempotently.
	secondOut, secondOutcome, secondErr := MergePostTurnHook(out, wantCmd)
	if secondErr != nil {
		t.Fatalf("second MergePostTurnHook: %v", secondErr)
	}
	if secondOutcome != OutcomeSkipped || secondOut != nil {
		t.Fatalf(
			"second merge = (%q, %v), want (nil, OutcomeSkipped)",
			secondOut, secondOutcome,
		)
	}
}

func TestCommandOwned_Precision(t *testing.T) {
	owned := []string{
		`ctx system freehand-post-turn`,
		`ctx.exe system freehand-post-turn`,
		`CTX.EXE system freehand-post-turn`,
		`/usr/local/bin/ctx system freehand-post-turn`,
		`"/usr/local/bin/ctx" system freehand-post-turn`,
		`'/usr/local/bin/ctx' system freehand-post-turn`,
		`"/Users/me/my tools/ctx" system freehand-post-turn`,
		`C:\tools\ctx.exe system freehand-post-turn`,
		`"C:\Program Files\ctx\ctx.exe" system freehand-post-turn`,
		`"C:\Program Files\ctx\CTX.EXE" system freehand-post-turn`,
		`  "/usr/local/bin/ctx"   system   freehand-post-turn  `,
	}
	for _, cmd := range owned {
		if !commandOwned(cmd) {
			t.Errorf("commandOwned(%q) = false, want true", cmd)
		}
	}

	foreign := []string{
		``,
		`~/notify.sh`,
		`echo ctx system freehand-post-turn`,
		`~/notify.sh --arg "ctx system freehand-post-turn"`,
		`python3 -c 'print("ctx system freehand-post-turn")'`,
		`ctx status`,
		`ctx system bootstrap`,
		`ctx system post-turn`,
		`ctx system freehand-post-turn-x`,
		`my-ctx system freehand-post-turn`,
		`ctx-wrapper system freehand-post-turn`,
		`ctx.sh system freehand-post-turn`,
		`"/usr/local/bin/ctx" system freehand-post-turn && ~/notify.sh`,
		`"/usr/local/bin/ctx"extra system freehand-post-turn`,
		`"/usr/local/bin/ctx system freehand-post-turn`,
	}
	for _, cmd := range foreign {
		if commandOwned(cmd) {
			t.Errorf("commandOwned(%q) = true, want false", cmd)
		}
	}
}

func TestExecutableMatchesCtx_ExtensionAllowlist(t *testing.T) {
	accepted := []string{
		`ctx`,
		`CTX`,
		`/usr/local/bin/ctx`,
		`ctx.exe`,
		`CTX.EXE`,
		`C:\tools\ctx.exe`,
		`ctx.cmd`,
		`C:\tools\CTX.CMD`,
		`ctx.bat`,
		`ctx.com`,
	}
	for _, exe := range accepted {
		if !executableMatchesCtx(exe) {
			t.Errorf("executableMatchesCtx(%q) = false, want true", exe)
		}
	}

	rejected := []string{
		``,
		`ctx.py`,
		`/usr/local/bin/ctx.py`,
		`ctx.ps1`,
		`C:\tools\ctx.ps1`,
		`ctx.sh`,
		`ctx.js`,
		`ctx.bak`,
		`ctx.`,
		`my-ctx.exe`,
		`.exe`,
		`ctx.exe.bak`,
	}
	for _, exe := range rejected {
		if executableMatchesCtx(exe) {
			t.Errorf("executableMatchesCtx(%q) = true, want false", exe)
		}
	}
}

func TestQuoteExecutable_SpacesAndWindowsPath(t *testing.T) {
	gotWin := quoteExecutableForOS(`C:\Program Files\ctx\ctx.exe`, cfgEnv.OSWindows)
	wantWin := `"C:\Program Files\ctx\ctx.exe"`
	if gotWin != wantWin {
		t.Fatalf("quoteExecutableForOS(win) = %q, want %q", gotWin, wantWin)
	}
	if !commandOwned(gotWin + " system freehand-post-turn") {
		t.Fatalf("quoted Windows path not recognized as owned: %q", gotWin)
	}

	posixCases := []struct {
		name string
		bin  string
		want string
	}{
		{
			name: "spaces",
			bin:  `/Users/me/my tools/ctx`,
			want: `'/Users/me/my tools/ctx'`,
		},
		{
			name: "dollar env var",
			bin:  `/opt/$HOME/bin/ctx`,
			want: `'/opt/$HOME/bin/ctx'`,
		},
		{
			name: "backticks and backslash",
			bin:  "/opt/`id`/a\\b/ctx",
			want: "'/opt/`id`/a\\b/ctx'",
		},
		{
			name: "embedded apostrophe",
			bin:  `/Users/o'malley/bin/ctx`,
			want: `'/Users/o'\''malley/bin/ctx'`,
		},
		{
			name: "consecutive apostrophes",
			bin:  `/Users/a''b/bin/ctx`,
			want: `'/Users/a'\'''\''b/bin/ctx'`,
		},
	}
	for _, tc := range posixCases {
		t.Run("posix/"+tc.name, func(t *testing.T) {
			got := quoteExecutableForOS(tc.bin, "linux")
			if got != tc.want {
				t.Fatalf("quoteExecutableForOS(%q, linux) = %q, want %q", tc.bin, got, tc.want)
			}
			fullCmd := got + " system freehand-post-turn"
			if !commandOwned(fullCmd) {
				t.Errorf("commandOwned(%q) = false, want true", fullCmd)
			}
			if !hookEntryOwned(map[string]any{cfgFreeHand.KeyCommand: fullCmd}) {
				t.Errorf("hookEntryOwned(%q) = false, want true", fullCmd)
			}
		})
	}

	binDir := filepath.Join(t.TempDir(), "my tools")
	seedFakeBinary(t, binDir, "ctx")
	t.Setenv("PATH", binDir)

	cmd, cmdErr := launchCommand()
	if cmdErr != nil {
		t.Fatalf("launchCommand: %v", cmdErr)
	}
	wantPrefix := cfgFreeHand.SingleQuote
	if runtime.GOOS == cfgEnv.OSWindows {
		wantPrefix = `"`
	}
	if !strings.HasPrefix(cmd, wantPrefix) {
		t.Fatalf("launchCommand with spaces must start with %q, got %q", wantPrefix, cmd)
	}
	if !strings.Contains(cmd, "my tools") {
		t.Fatalf("launchCommand did not resolve fake ctx in spaced dir: %q", cmd)
	}
	if !commandOwned(cmd) {
		t.Fatalf("launchCommand output %q not recognized as ctx-owned", cmd)
	}
}

// TestLaunchCommand_RefusesWhenCtxNotOnPath verifies that the hook
// command is built only from a ctx found on PATH: without one,
// launchCommand returns the `ctx init` error instead of recording the
// path of whatever binary is running.
func TestLaunchCommand_RefusesWhenCtxNotOnPath(t *testing.T) {
	t.Setenv("PATH", t.TempDir())

	cmd, cmdErr := launchCommand()
	if cmdErr == nil {
		t.Fatalf("launchCommand = %q, want an error", cmd)
	}
	if want := errInit.CtxNotInPath().Error(); cmdErr.Error() != want {
		t.Fatalf("launchCommand error = %q, want %q", cmdErr, want)
	}
	if cmd != "" {
		t.Fatalf("launchCommand returned %q with its error", cmd)
	}
}

// --- ensureConfig filesystem tests ---

func TestEnsureConfig_CreatesFileWith0600AndPreservesExistingPerms(t *testing.T) {
	fhHome := isolateFreeHandEnv(t)

	var buf bytes.Buffer
	if err := ensureConfig(testCmd(&buf)); err != nil {
		t.Fatalf("ensureConfig create: %v", err)
	}

	cfgPath := configFilePath(fhHome)
	info, statErr := os.Stat(cfgPath)
	if statErr != nil {
		t.Fatalf("config.json not created: %v", statErr)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != fs.PermSecret {
		t.Fatalf("new config.json perm = %o, want %o", info.Mode().Perm(), fs.PermSecret)
	}

	// Re-create with a non-0600 mode and existing keys; merge must preserve
	// the file's permission bits rather than forcing 0600.
	if rmErr := os.Remove(cfgPath); rmErr != nil {
		t.Fatalf("remove: %v", rmErr)
	}
	seedFile(t, cfgPath, []byte(`{"connections":{"openai":{"model":"gpt"}}}`), 0o644)
	beforeInfo, beforeErr := os.Stat(cfgPath)
	if beforeErr != nil {
		t.Fatal(beforeErr)
	}
	wantPerm := beforeInfo.Mode().Perm()

	buf.Reset()
	if err := ensureConfig(testCmd(&buf)); err != nil {
		t.Fatalf("ensureConfig merge: %v", err)
	}
	if !strings.Contains(buf.String(), "(merged)") {
		t.Errorf("expected merged notice, got:\n%s", buf.String())
	}
	info, statErr = os.Stat(cfgPath)
	if statErr != nil {
		t.Fatal(statErr)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != wantPerm {
		t.Fatalf("merged config.json perm = %o, want preserved %o", info.Mode().Perm(), wantPerm)
	}
	parsed := readJSONObject(t, cfgPath)
	if parsed["connections"] == nil {
		t.Fatal("connections lost during merge")
	}
}

func TestEnsureConfig_CreatesMissingHomeOwnerOnly(t *testing.T) {
	if runtime.GOOS == cfgEnv.OSWindows {
		t.Skip("POSIX permission bits are not enforced on Windows")
	}
	fhHome := isolateFreeHandEnv(t)

	if err := ensureConfig(testCmd(&bytes.Buffer{})); err != nil {
		t.Fatalf("ensureConfig: %v", err)
	}
	info, statErr := os.Stat(fhHome)
	if statErr != nil {
		t.Fatalf("FreeHand home not created: %v", statErr)
	}
	if got := info.Mode().Perm(); got != fs.PermKeyDir {
		t.Fatalf("new FreeHand home perm = %o, want %o", got, fs.PermKeyDir)
	}
}

func TestEnsureConfig_RefusesSymlinkAndDirectory(t *testing.T) {
	t.Run("directory target", func(t *testing.T) {
		fhHome := isolateFreeHandEnv(t)
		cfgPath := configFilePath(fhHome)
		if mkErr := os.MkdirAll(cfgPath, 0o755); mkErr != nil {
			t.Fatal(mkErr)
		}
		err := ensureConfig(testCmd(&bytes.Buffer{}))
		if want := errSetup.TargetNotRegular(cfgPath); err == nil ||
			err.Error() != want.Error() {
			t.Fatalf("ensureConfig error = %v, want %v", err, want)
		}
	})

	t.Run("symlink target", func(t *testing.T) {
		fhHome := isolateFreeHandEnv(t)
		cfgPath := configFilePath(fhHome)
		if mkErr := os.MkdirAll(filepath.Dir(cfgPath), 0o755); mkErr != nil {
			t.Fatal(mkErr)
		}
		outside := filepath.Join(t.TempDir(), "outside.json")
		seedFile(t, outside, []byte(`{}`), 0o600)
		if symErr := os.Symlink(outside, cfgPath); symErr != nil {
			t.Skipf("symlinks unavailable in this environment: %v", symErr)
		}
		err := ensureConfig(testCmd(&bytes.Buffer{}))
		if want := errSetup.TargetSymlink(cfgPath); err == nil ||
			err.Error() != want.Error() {
			t.Fatalf("ensureConfig error = %v, want %v", err, want)
		}
		if string(readFile(t, outside)) != `{}` {
			t.Fatal("symlink target modified")
		}
	})
}

// --- Full Deploy, AGENTS.md, and skills tests ---

func TestDeploy_FreshProjectAndIdempotentSecondRun(t *testing.T) {
	// isolateFreeHandEnv leaves `freehand` off PATH: deploy must still
	// succeed.
	_, fhHome := withTempProject(t)

	var buf bytes.Buffer
	if err := Deploy(testCmd(&buf)); err != nil {
		t.Fatalf("first Deploy: %v", err)
	}

	if _, statErr := os.Stat(cfgSetup.SkillsPathCodex); !os.IsNotExist(statErr) {
		t.Fatalf("Deploy created %s: %v", cfgSetup.SkillsPathCodex, statErr)
	}

	cfgPath := configFilePath(fhHome)
	cfgBytes := readFile(t, cfgPath)
	parsed := readJSONObject(t, cfgPath)
	if !postTurnConfigured(parsed) {
		t.Fatalf("config.json missing ctx post_turn hook:\n%s", cfgBytes)
	}
	if !strings.Contains(string(cfgBytes), ` system freehand-post-turn"`) {
		t.Fatalf("hook does not run ctx system freehand-post-turn:\n%s",
			cfgBytes)
	}

	agentsBytes := readFile(t, cfgHook.FileAgentsMd)
	if !strings.Contains(string(agentsBytes), "<!-- ctx:agents -->") {
		t.Fatalf("AGENTS.md missing ctx:agents marker")
	}

	skills, err := agent.CodexSkills()
	if err != nil || len(skills) == 0 {
		t.Fatalf("CodexSkills: len=%d err=%v", len(skills), err)
	}
	for name, want := range skills {
		if !bytes.Equal(readFile(t, skillFilePath(name)), want) {
			t.Fatalf("skill %s not deployed verbatim", name)
		}
	}

	refs, refErr := agent.SkillReferences(cfgAsset.DirCodexSkills)
	if refErr != nil {
		t.Fatalf("SkillReferences: %v", refErr)
	}
	for name, files := range refs {
		for refName, want := range files {
			refPath := filepath.Join(
				cfgSetup.SkillsPathFreeHand, name, cfgAsset.DirReferences, refName,
			)
			if !bytes.Equal(readFile(t, refPath), want) {
				t.Fatalf("reference %s not deployed verbatim", refPath)
			}
		}
	}

	out := buf.String()
	if !strings.Contains(out, "approve folder trust") {
		t.Fatalf("summary lacks folder-trust reminder:\n%s", out)
	}

	// Second run must be completely idempotent.
	buf.Reset()
	if err := Deploy(testCmd(&buf)); err != nil {
		t.Fatalf("second Deploy: %v", err)
	}
	if !bytes.Equal(cfgBytes, readFile(t, cfgPath)) {
		t.Fatal("config.json rewritten on second run")
	}
	if !bytes.Equal(agentsBytes, readFile(t, cfgHook.FileAgentsMd)) {
		t.Fatal("AGENTS.md rewritten on second run")
	}
	secondOut := buf.String()
	for _, target := range []string{cfgPath, skillFilePath("ctx-agent")} {
		if !strings.Contains(secondOut, target+" (up to date, skipped)") {
			t.Errorf("expected skip notice for %s:\n%s", target, secondOut)
		}
	}
}

func TestDeploy_InvalidConfigFailsAfterAgentsAndSkills(t *testing.T) {
	cases := []struct {
		name string
		raw  []byte // nil seeds a directory at config.json
	}{
		{"malformed JSON", []byte("{not valid json\n")},
		{"array root", []byte("[1,2]\n")},
		{"hooks not an object", []byte(`{"hooks":"x"}`)},
		{"post_turn not a hook", []byte(`{"hooks":{"post_turn":5}}`)},
		{"directory target", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, fhHome := withTempProject(t)
			cfgPath := configFilePath(fhHome)
			if tc.raw == nil {
				if mkErr := os.MkdirAll(cfgPath, 0o755); mkErr != nil {
					t.Fatal(mkErr)
				}
			} else {
				seedFile(t, cfgPath, tc.raw, 0o600)
			}

			var buf bytes.Buffer
			cmd := testCmd(&buf)
			deployErr := Deploy(cmd)
			if deployErr == nil ||
				!strings.Contains(deployErr.Error(), cfgPath) {
				t.Fatalf("Deploy error = %v, want one naming %s",
					deployErr, cfgPath)
			}
			if !cmd.SilenceUsage {
				t.Error("usage dump not silenced for a config failure")
			}
			if tc.raw != nil && !bytes.Equal(readFile(t, cfgPath), tc.raw) {
				t.Fatal("invalid config.json was modified")
			}
			if out := buf.String(); strings.Contains(out, "approve folder trust") {
				t.Fatalf("summary printed after failed config step:\n%s", out)
			}
			if _, statErr := os.Stat(cfgHook.FileAgentsMd); statErr != nil {
				t.Fatal("AGENTS.md not deployed after config failure")
			}
			if _, statErr := os.Stat(skillFilePath("ctx-agent")); statErr != nil {
				t.Fatal("skills not deployed after config failure")
			}
		})
	}
}

// TestDeploy_RefusesConfigWhenCtxNotOnPath verifies that without ctx on
// PATH, Deploy creates neither the FreeHand home nor config.json, still
// deploys AGENTS.md and the skills, and fails with the PATH error.
func TestDeploy_RefusesConfigWhenCtxNotOnPath(t *testing.T) {
	_, fhHome := withTempProject(t)
	t.Setenv("PATH", t.TempDir())

	var buf bytes.Buffer
	cmd := testCmd(&buf)
	deployErr := Deploy(cmd)
	cfgPath := configFilePath(fhHome)
	if deployErr == nil ||
		!strings.Contains(deployErr.Error(), cfgPath) ||
		!strings.Contains(deployErr.Error(), errInit.CtxNotInPath().Error()) {
		t.Fatalf("Deploy error = %v, want the PATH error naming %s",
			deployErr, cfgPath)
	}
	if !cmd.SilenceUsage {
		t.Error("usage dump not silenced for a config failure")
	}
	if _, statErr := os.Stat(fhHome); !os.IsNotExist(statErr) {
		t.Fatalf("FreeHand home created without ctx on PATH: %v", statErr)
	}
	if out := buf.String(); strings.Contains(out, "approve folder trust") {
		t.Fatalf("summary printed after failed config step:\n%s", out)
	}
	if _, statErr := os.Stat(cfgHook.FileAgentsMd); statErr != nil {
		t.Fatal("AGENTS.md not deployed without ctx on PATH")
	}
	if _, statErr := os.Stat(skillFilePath("ctx-agent")); statErr != nil {
		t.Fatal("skills not deployed without ctx on PATH")
	}
}

func TestDeploy_AgentsStubMarkerMerge(t *testing.T) {
	withTempProject(t)
	stub := "# Agent Instructions\n\nRead and follow CLAUDE.md.\n"
	seedFile(t, cfgHook.FileAgentsMd, []byte(stub), 0o644)

	var buf bytes.Buffer
	if err := Deploy(testCmd(&buf)); err != nil {
		t.Fatalf("Deploy: %v", err)
	}

	got := string(readFile(t, cfgHook.FileAgentsMd))
	if !strings.Contains(got, "Read and follow CLAUDE.md.") {
		t.Fatal("existing AGENTS.md stub text was lost")
	}
	if !strings.Contains(got, "<!-- ctx:agents -->") {
		t.Fatal("AGENTS.md missing merged ctx:agents marker")
	}
}

func TestDeploy_LeavesAgentsSkillsUntouched(t *testing.T) {
	withTempProject(t)
	// .agents/skills/ belongs to the Codex setup (project route). A
	// ctx-managed copy there must survive FreeHand setup byte-for-byte.
	codexTarget := filepath.Join(
		cfgSetup.SkillsPathCodex, "ctx-agent", cfgHook.FileSKILLMd,
	)
	codexBody := []byte("---\nname: ctx-agent\n---\ncodex copy\n")
	seedFile(t, codexTarget, codexBody, 0o644)

	var buf bytes.Buffer
	if err := Deploy(testCmd(&buf)); err != nil {
		t.Fatalf("Deploy: %v", err)
	}

	if !bytes.Equal(readFile(t, codexTarget), codexBody) {
		t.Fatalf("Deploy rewrote %s", codexTarget)
	}
	entries, readErr := os.ReadDir(cfgSetup.SkillsPathCodex)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if len(entries) != 1 {
		t.Fatalf("Deploy added %d entries under %s",
			len(entries)-1, cfgSetup.SkillsPathCodex)
	}
	skills, err := agent.CodexSkills()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(readFile(t, skillFilePath("ctx-agent")), skills["ctx-agent"]) {
		t.Fatal("ctx-agent not deployed to the FreeHand skills directory")
	}
}

func TestDeploySkills_RefreshStaleAndPreserveForeign(t *testing.T) {
	withTempProject(t)

	staleTarget := skillFilePath("ctx-agent")
	seedFile(t, staleTarget, []byte("---\nname: ctx-agent\n---\nstale\n"), 0o644)

	foreignTarget := skillFilePath("ctx-remember")
	foreignBody := []byte("---\nname: my-custom-skill\n---\ncustom\n")
	seedFile(t, foreignTarget, foreignBody, 0o644)

	var buf bytes.Buffer
	if err := deploySkills(testCmd(&buf)); err != nil {
		t.Fatalf("deploySkills: %v", err)
	}

	skills, err := agent.CodexSkills()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(readFile(t, staleTarget), skills["ctx-agent"]) {
		t.Fatal("stale managed skill was not refreshed")
	}
	if !bytes.Equal(readFile(t, foreignTarget), foreignBody) {
		t.Fatal("foreign skill was overwritten")
	}
	if !strings.Contains(buf.String(), foreignTarget+" (not ctx-managed, skipped)") {
		t.Fatalf("expected rejection notice for foreign skill:\n%s", buf.String())
	}
}

func TestDeploySkills_RejectsNonRegularAndSymlinkTargets(t *testing.T) {
	t.Run("directory target", func(t *testing.T) {
		withTempProject(t)
		target := skillFilePath("ctx-agent")
		if mkErr := os.MkdirAll(target, 0o755); mkErr != nil {
			t.Fatal(mkErr)
		}
		err := deploySkills(testCmd(&bytes.Buffer{}))
		if want := errSetup.TargetNotRegular(target); err == nil ||
			err.Error() != want.Error() {
			t.Fatalf("deploySkills error = %v, want %v", err, want)
		}
	})

	t.Run("symlink target", func(t *testing.T) {
		withTempProject(t)
		target := skillFilePath("ctx-agent")
		if mkErr := os.MkdirAll(filepath.Dir(target), 0o755); mkErr != nil {
			t.Fatal(mkErr)
		}
		outside := filepath.Join(t.TempDir(), "outside.md")
		seedFile(t, outside, []byte("secret"), 0o644)
		if symErr := os.Symlink(outside, target); symErr != nil {
			t.Skipf("symlinks unavailable in this environment: %v", symErr)
		}
		err := deploySkills(testCmd(&bytes.Buffer{}))
		if want := errSetup.TargetSymlink(target); err == nil ||
			err.Error() != want.Error() {
			t.Fatalf("deploySkills error = %v, want %v", err, want)
		}
		if string(readFile(t, outside)) != "secret" {
			t.Fatal("symlink target modified")
		}
	})
}

// --- Detect tests ---

func TestDetect_StatesAndTrustLookup(t *testing.T) {
	t.Run("absent binary and missing config", func(t *testing.T) {
		isolateFreeHandEnv(t)

		got := Detect(t.TempDir())
		if got.BinaryFound || got.HookConfigured || got.TrustState != "" ||
			got.ConfigErr != nil {
			t.Fatalf("unexpected state for clean env: %+v", got)
		}
	})

	t.Run("ctx not on PATH reports ConfigErr", func(t *testing.T) {
		isolateFreeHandEnv(t)
		t.Setenv("PATH", t.TempDir())

		got := Detect(t.TempDir())
		want := errInit.CtxNotInPath().Error()
		if got.ConfigErr == nil ||
			!strings.Contains(got.ConfigErr.Error(), want) {
			t.Fatalf("ConfigErr = %v, want one containing %q",
				got.ConfigErr, want)
		}
	})

	t.Run("binary found, hook configured, trusted repo from subdir", func(t *testing.T) {
		fhHome := isolateFreeHandEnv(t)
		binDir := t.TempDir()
		seedFakeBinary(t, binDir, cfgFreeHand.BinaryName)
		seedFakeBinary(t, binDir, "ctx")
		t.Setenv("PATH", binDir)

		repoRoot := t.TempDir()
		if mkErr := os.MkdirAll(filepath.Join(repoRoot, ".git"), 0o755); mkErr != nil {
			t.Fatal(mkErr)
		}
		subDir := filepath.Join(repoRoot, "pkg", "nested")
		if mkErr := os.MkdirAll(subDir, 0o755); mkErr != nil {
			t.Fatal(mkErr)
		}

		cfg := map[string]any{
			cfgFreeHand.KeyHooks: map[string]any{
				cfgFreeHand.KeyPostTurn: []any{
					map[string]any{
						cfgFreeHand.KeyCommand:  `"/usr/local/bin/ctx" system freehand-post-turn`,
						cfgFreeHand.KeyTimeoutS: cfgFreeHand.PostTurnTimeoutSec,
					},
				},
			},
			cfgFreeHand.KeyProjects: map[string]any{
				repoRoot: cfgFreeHand.TrustTrusted,
			},
		}
		raw, err := json.Marshal(cfg)
		if err != nil {
			t.Fatal(err)
		}
		seedFile(t, configFilePath(fhHome), raw, 0o600)

		got := Detect(subDir)
		if !got.BinaryFound {
			t.Error("BinaryFound = false, want true")
		}
		if !got.HookConfigured {
			t.Error("HookConfigured = false, want true")
		}
		if got.TrustState != cfgFreeHand.TrustTrusted {
			t.Errorf("TrustState = %q, want %q", got.TrustState, cfgFreeHand.TrustTrusted)
		}
		if got.ConfigErr != nil {
			t.Errorf("ConfigErr = %v, want nil", got.ConfigErr)
		}
	})

	t.Run("untrusted and unset projects and hook shapes", func(t *testing.T) {
		fhHome := isolateFreeHandEnv(t)

		untrustedRepo := t.TempDir()
		unsetRepo := t.TempDir()
		cfg := map[string]any{
			cfgFreeHand.KeyHooks: map[string]any{
				cfgFreeHand.KeyPostTurn: `ctx system freehand-post-turn`,
			},
			cfgFreeHand.KeyProjects: map[string]any{
				untrustedRepo: cfgFreeHand.TrustUntrusted,
			},
		}
		raw, err := json.Marshal(cfg)
		if err != nil {
			t.Fatal(err)
		}
		seedFile(t, configFilePath(fhHome), raw, 0o600)

		gotUntrusted := Detect(untrustedRepo)
		if !gotUntrusted.HookConfigured {
			t.Error("HookConfigured = false for bare string hook, want true")
		}
		if gotUntrusted.TrustState != cfgFreeHand.TrustUntrusted {
			t.Errorf("TrustState = %q, want %q", gotUntrusted.TrustState, cfgFreeHand.TrustUntrusted)
		}

		gotUnset := Detect(unsetRepo)
		if gotUnset.TrustState != "" {
			t.Errorf("TrustState = %q, want empty", gotUnset.TrustState)
		}
	})

	t.Run("tolerates malformed config", func(t *testing.T) {
		fhHome := isolateFreeHandEnv(t)
		cfgPath := configFilePath(fhHome)
		seedFile(t, cfgPath, []byte("{corrupt"), 0o600)

		got := Detect(t.TempDir())
		if got.HookConfigured || got.TrustState != "" {
			t.Fatalf("expected unset signals on corrupt config, got %+v", got)
		}
		if got.ConfigErr == nil ||
			!strings.Contains(got.ConfigErr.Error(), cfgPath) {
			t.Fatalf("ConfigErr = %v, want one naming %s", got.ConfigErr, cfgPath)
		}
	})

	t.Run("invalid hooks report ConfigErr and keep trust", func(t *testing.T) {
		fhHome := isolateFreeHandEnv(t)
		repo := t.TempDir()
		raw, marshalErr := json.Marshal(map[string]any{
			cfgFreeHand.KeyHooks: "x",
			cfgFreeHand.KeyProjects: map[string]any{
				repo: cfgFreeHand.TrustTrusted,
			},
		})
		if marshalErr != nil {
			t.Fatal(marshalErr)
		}
		seedFile(t, configFilePath(fhHome), raw, 0o600)

		got := Detect(repo)
		if got.ConfigErr == nil {
			t.Fatal("ConfigErr = nil, want the --write refusal")
		}
		if got.HookConfigured || got.TrustState != cfgFreeHand.TrustTrusted {
			t.Fatalf("unexpected state: %+v", got)
		}
	})

	t.Run("falls back to HOME/.freehand when FREEHAND_HOME unset", func(t *testing.T) {
		home := t.TempDir()
		t.Setenv("HOME", home)
		t.Setenv("USERPROFILE", home)
		t.Setenv(cfgFreeHand.EnvHome, "")
		t.Setenv("PATH", t.TempDir())

		cfgPath := filepath.Join(home, cfgFreeHand.DirHome, cfgFreeHand.FileConfig)
		seedFile(
			t, cfgPath,
			[]byte(`{"hooks":{"post_turn":{"command":"ctx system freehand-post-turn"}}}`),
			0o600,
		)

		got := Detect(t.TempDir())
		if !got.HookConfigured {
			t.Fatal("HookConfigured = false when reading ~/.freehand/config.json")
		}
	})

	t.Run("case-folded Windows path matches trust", func(t *testing.T) {
		if runtime.GOOS != cfgEnv.OSWindows {
			t.Skip("Windows drive-letter case folding applies only on Windows")
		}
		fhHome := isolateFreeHandEnv(t)

		repoRoot := t.TempDir()
		if mkErr := os.MkdirAll(filepath.Join(repoRoot, ".git"), 0o755); mkErr != nil {
			t.Fatal(mkErr)
		}
		subDir := filepath.Join(repoRoot, "pkg", "sub")
		if mkErr := os.MkdirAll(subDir, 0o755); mkErr != nil {
			t.Fatal(mkErr)
		}

		// Flip drive/path casing to differ from repoRoot.
		flipped := i18n.Fold(repoRoot)
		if flipped == repoRoot && len(repoRoot) > 0 &&
			repoRoot[0] >= 'a' && repoRoot[0] <= 'z' {
			flipped = string(repoRoot[0]-('a'-'A')) + repoRoot[1:]
		}
		if flipped == repoRoot {
			t.Fatalf("could not construct alternate-case path from %q", repoRoot)
		}

		cfg := map[string]any{
			cfgFreeHand.KeyProjects: map[string]any{
				flipped: cfgFreeHand.TrustTrusted,
			},
		}
		raw, err := json.Marshal(cfg)
		if err != nil {
			t.Fatal(err)
		}
		seedFile(t, configFilePath(fhHome), raw, 0o600)

		got := Detect(subDir)
		if got.TrustState != cfgFreeHand.TrustTrusted {
			t.Errorf(
				"TrustState = %q, want %q for Windows case-folded key %q vs %q",
				got.TrustState, cfgFreeHand.TrustTrusted, flipped, repoRoot,
			)
		}
	})

	t.Run("symlinked subdirectory resolves real git root trust", func(t *testing.T) {
		fhHome := isolateFreeHandEnv(t)

		realRepo := t.TempDir()
		if mkErr := os.MkdirAll(filepath.Join(realRepo, ".git"), 0o755); mkErr != nil {
			t.Fatal(mkErr)
		}
		// The temp dir can sit behind a symlink (/var -> /private/var on
		// macOS); Detect, like FreeHand, keys trust by the resolved root.
		resolvedRepo, evalErr := filepath.EvalSymlinks(realRepo)
		if evalErr != nil {
			t.Fatal(evalErr)
		}
		realSub := filepath.Join(realRepo, "pkg", "sub")
		if mkErr := os.MkdirAll(realSub, 0o755); mkErr != nil {
			t.Fatal(mkErr)
		}

		linkParent := t.TempDir()
		linkSub := filepath.Join(linkParent, "linked-sub")
		if symErr := os.Symlink(realSub, linkSub); symErr != nil {
			t.Skipf("symlinks unavailable in this environment: %v", symErr)
		}

		cfg := map[string]any{
			cfgFreeHand.KeyProjects: map[string]any{
				resolvedRepo: cfgFreeHand.TrustTrusted,
			},
		}
		raw, err := json.Marshal(cfg)
		if err != nil {
			t.Fatal(err)
		}
		seedFile(t, configFilePath(fhHome), raw, 0o600)

		got := Detect(linkSub)
		if got.TrustState != cfgFreeHand.TrustTrusted {
			t.Errorf(
				"TrustState = %q, want %q for symlinked subdir %q -> %q",
				got.TrustState, cfgFreeHand.TrustTrusted, linkSub, realSub,
			)
		}
	})
}

func TestProjectPathsMatch_CaseFolding(t *testing.T) {
	if !projectPathsMatch(`c:\Work\Repo`, `C:\Work\Repo`, true) {
		t.Error("expected Windows case-folded match for drive-letter difference")
	}
	if !projectPathsMatch(`c:\work\repo`, `C:\Work\Repo`, true) {
		t.Error("expected Windows case-folded match for path casing difference")
	}
	if projectPathsMatch(`C:\Work\Other`, `C:\Work\Repo`, true) {
		t.Error("unexpected match for distinct Windows paths")
	}
	if projectPathsMatch(`/Work/Repo`, `/work/repo`, false) {
		t.Error("unexpected case-insensitive match when foldCase=false")
	}
	if !projectPathsMatch(`/Work/Repo/`, `/Work/Repo`, false) {
		t.Error("expected cleaned exact match when foldCase=false")
	}
}

// TestMergePostTurnHook_KeepsKeyOrderAndFreeHandLayout verifies that a
// merge rewrites only `hooks.post_turn`: every other member keeps its
// order, numbers, and string escapes, and the file is laid out the way
// FreeHand's own writer saves it (json.dumps with indent=1, trailing
// LF).
func TestMergePostTurnHook_KeepsKeyOrderAndFreeHandLayout(t *testing.T) {
	const wantCmd = `'/usr/local/bin/ctx' system freehand-post-turn`
	const entry = `   {
    "command": "'/usr/local/bin/ctx' system freehand-post-turn",
    "timeout_s": 5
   }`
	const postTurn = `  "post_turn": [
` + entry + `
  ]`
	const hooksOnly = `{
 "hooks": {
` + postTurn + `
 }
}
`

	for _, tc := range []struct {
		name, in, want string
		outcome        Outcome
	}{
		{"freehand-written file", `{
 "provider": "openai-responses",
 "compaction": {
  "enabled": true,
  "threshold_tokens": 100000
 },
 "hooks": {
  "pre_bash": [
   {
    "command": "~/.freehand/hooks/check.sh",
    "timeout_s": 10
   }
  ]
 },
 "projects": {
  "/work/repo": "trusted"
 }
}
`, `{
 "provider": "openai-responses",
 "compaction": {
  "enabled": true,
  "threshold_tokens": 100000
 },
 "hooks": {
  "pre_bash": [
   {
    "command": "~/.freehand/hooks/check.sh",
    "timeout_s": 10
   }
  ],
` + postTurn + `
 },
 "projects": {
  "/work/repo": "trusted"
 }
}
`, OutcomeMerged},
		{"empty file", "", hooksOnly, OutcomeCreated},
		{"empty object", `{ }`, hooksOnly, OutcomeMerged},
		{"hooks absent", `{"z":1,"a":{"y":2,"b":[]}}`, `{
 "z": 1,
 "a": {
  "y": 2,
  "b": []
 },
 "hooks": {
` + postTurn + `
 }
}
`, OutcomeMerged},
		{"hooks null", `{"z":1,"hooks":null,"a":2}`, `{
 "z": 1,
 "hooks": {
` + postTurn + `
 },
 "a": 2
}
`, OutcomeMerged},
		{"post_turn null", `{"hooks":{"post_turn":null,"x":1}}`, `{
 "hooks": {
` + postTurn + `,
  "x": 1
 }
}
`, OutcomeMerged},
		{"bare string kept verbatim", `{"hooks":{"post_turn":"a && b > c"}}`, `{
 "hooks": {
  "post_turn": [
   "a && b > c",
` + entry + `
  ]
 }
}
`, OutcomeMerged},
		{"stale ctx entry refreshed in place", `{"hooks":{"post_turn":[{"timeout_s":3,"command":"n\u00e9 \/ a&b.sh","x":1e3},"/old/ctx system freehand-post-turn",{"command":"z.sh"}]}}`, `{
 "hooks": {
  "post_turn": [
   {
    "timeout_s": 3,
    "command": "n\u00e9 \/ a&b.sh",
    "x": 1e3
   },
` + entry + `,
   {
    "command": "z.sh"
   }
  ]
 }
}
`, OutcomeMerged},
		{"duplicate hooks: last one wins", `{"hooks":{"a":1},"hooks":{"b":2}}`, `{
 "hooks": {
  "a": 1
 },
 "hooks": {
  "b": 2,
` + postTurn + `
 }
}
`, OutcomeMerged},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, outcome, err := MergePostTurnHook([]byte(tc.in), wantCmd)
			if err != nil {
				t.Fatalf("MergePostTurnHook: %v", err)
			}
			if outcome != tc.outcome {
				t.Errorf("outcome = %v, want %v", outcome, tc.outcome)
			}
			if string(out) != tc.want {
				t.Errorf("output:\n%s\nwant:\n%s", out, tc.want)
			}
			again, againOutcome, againErr := MergePostTurnHook(out, wantCmd)
			if againErr != nil || againOutcome != OutcomeSkipped || again != nil {
				t.Errorf(
					"second merge = (%q, %v, %v), want (nil, OutcomeSkipped, nil)",
					again, againOutcome, againErr,
				)
			}
		})
	}
}
