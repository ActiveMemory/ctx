//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package agent

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	"github.com/ActiveMemory/ctx/internal/cli/initialize"
	cfgCtx "github.com/ActiveMemory/ctx/internal/config/ctx"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	cfgHandover "github.com/ActiveMemory/ctx/internal/config/handover"
	logWarn "github.com/ActiveMemory/ctx/internal/log/warn"
	"github.com/ActiveMemory/ctx/internal/testutil/testctx"
	writeHandover "github.com/ActiveMemory/ctx/internal/write/handover"
)

// TestAgentHandoverOptIn checks that the packet carries the newest
// handover only when --include-handover or agent_include_handover
// asks for it, and that the flag wins over the .ctxrc key.
func TestAgentHandoverOptIn(t *testing.T) {
	cases := []struct {
		name  string
		ctxrc string
		args  []string
		want  bool
	}{
		{"default", "", nil, false},
		{"flag", "", []string{"--include-handover"}, true},
		{"ctxrc", "agent_include_handover: true\n", nil, true},
		{
			"flag overrides ctxrc", "agent_include_handover: true\n",
			[]string{"--include-handover=false"}, false,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			out := runAgentWithHandover(t, c.ctxrc, c.args...)
			heading := desc.Text(text.DescKeyAgentSectionHandover)
			marked := strings.Contains(out, "HANDOVER-MARKER")
			if c.want && (!marked ||
				!strings.Contains(out, heading+"\nSource: ")) {
				t.Errorf("want the sourced handover in the packet\n%s", out)
			}
			if !c.want && (marked || strings.Contains(out, heading)) {
				t.Errorf("want no handover in the packet\n%s", out)
			}
		})
	}
}

// TestAgentHandoverOptInJSON checks the JSON packet's handover field.
func TestAgentHandoverOptInJSON(t *testing.T) {
	out := runAgentWithHandover(t, "",
		"--format", "json", "--include-handover")
	var pkt struct {
		Handover string `json:"handover"`
	}
	if err := json.Unmarshal([]byte(out), &pkt); err != nil {
		t.Fatalf("decode packet: %v\n%s", err, out)
	}
	if !strings.HasPrefix(pkt.Handover, "Source: .context/handovers/") ||
		!strings.Contains(pkt.Handover, "HANDOVER-MARKER") {
		t.Errorf("handover = %q; want the source line and the brief",
			pkt.Handover)
	}
}

// TestAgentHandoverBudgetSqueezed checks that ctx agent emits a
// warning when --include-handover is set and the handover cannot fit
// in the remaining token budget, for both Markdown and JSON output.
func TestAgentHandoverBudgetSqueezed(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{"markdown", []string{"--budget", "50", "--include-handover"}},
		{
			"json",
			[]string{"--format", "json", "--budget", "50", "--include-handover"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			out, warned := runAgentWithHandoverWarn(t, "", c.args...)
			if strings.Contains(out, "HANDOVER-MARKER") {
				t.Errorf("want squeezed handover omitted from packet\n%s", out)
			}
			if !strings.Contains(warned, "does not fit in token budget 50") {
				t.Errorf("want budget-squeezed warning, got %q", warned)
			}
		})
	}
}

// runAgentWithHandover writes ctxrc and one handover into a fresh
// project, runs ctx agent with args and returns its output.
func runAgentWithHandover(t *testing.T, ctxrc string, args ...string) string {
	t.Helper()
	out, _ := runAgentWithHandoverWarn(t, ctxrc, args...)
	return out
}

// runAgentWithHandoverWarn writes ctxrc and one handover into a fresh
// project, runs ctx agent with args and returns stdout and warnings.
func runAgentWithHandoverWarn(
	t *testing.T, ctxrc string, args ...string,
) (string, string) {
	t.Helper()
	tmp := t.TempDir()
	if ctxrc != "" {
		if err := os.WriteFile(
			filepath.Join(tmp, ".ctxrc"), []byte(ctxrc), 0o600,
		); err != nil {
			t.Fatalf("write .ctxrc: %v", err)
		}
	}
	ctxDir := testctx.Declare(t, tmp)
	if _, err := writeHandover.Write(
		filepath.Join(ctxDir, cfgHandover.Subdir),
		filepath.Join(tmp, "closeouts"), filepath.Join(tmp, "archive"),
		tmp, writeHandover.Entry{
			Title: "resume", Summary: "HANDOVER-MARKER", Next: "Run the gate.",
			CommitOverride: "abc1234", NoFold: true,
		},
	); err != nil {
		t.Fatalf("write handover: %v", err)
	}
	var warnBuf bytes.Buffer
	t.Cleanup(logWarn.SetSink(&warnBuf))

	var buf bytes.Buffer
	agentCmd := Cmd()
	agentCmd.SetOut(&buf)
	agentCmd.SetArgs(args)
	if err := agentCmd.Execute(); err != nil {
		t.Fatalf("ctx agent %v: %v", args, err)
	}
	return buf.String(), warnBuf.String()
}

// TestAgentCommand tests the agent command.
func TestAgentCommand(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "cli-agent-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	origDir, _ := os.Getwd()
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("failed to chdir: %v", err)
	}
	defer func() { _ = os.Chdir(origDir) }()

	testctx.Declare(t, tmpDir)

	// First init
	initCmd := initialize.Cmd()
	initCmd.SetArgs([]string{})
	if err := initCmd.Execute(); err != nil {
		t.Fatalf("init failed: %v", err)
	}

	// Run agent - just verify it runs without error
	agentCmd := Cmd()
	agentCmd.SetArgs([]string{})

	if err := agentCmd.Execute(); err != nil {
		t.Fatalf("agent command failed: %v", err)
	}
}

// TestAgentPacketConstitution checks that the packet carries every
// CONSTITUTION.md checkbox rule, wrapped rules in full.
func TestAgentPacketConstitution(t *testing.T) {
	ctxDir := testctx.Declare(t, t.TempDir())

	initCmd := initialize.Cmd()
	initCmd.SetArgs([]string{})
	if err := initCmd.Execute(); err != nil {
		t.Fatalf("init failed: %v", err)
	}

	constitution := "# Constitution\n\n" +
		"## Invariants\n\n" +
		"- [ ] First rule\n" +
		"- [ ] Second rule wraps\n" +
		"  onto a second line\n"
	path := filepath.Join(ctxDir, cfgCtx.Constitution)
	if err := os.WriteFile(path, []byte(constitution), 0o600); err != nil {
		t.Fatalf("write constitution: %v", err)
	}

	var out bytes.Buffer
	agentCmd := Cmd()
	agentCmd.SetOut(&out)
	agentCmd.SetArgs([]string{"--format", "json"})
	if err := agentCmd.Execute(); err != nil {
		t.Fatalf("agent command failed: %v", err)
	}

	var pkt struct{ Constitution []string }
	if err := json.Unmarshal(out.Bytes(), &pkt); err != nil {
		t.Fatalf("decode packet: %v\n%s", err, out.String())
	}
	want := []string{"First rule", "Second rule wraps onto a second line"}
	if !slices.Equal(pkt.Constitution, want) {
		t.Errorf("packet constitution = %#v, want %#v",
			pkt.Constitution, want)
	}

	var mdOut bytes.Buffer
	mdCmd := Cmd()
	mdCmd.SetOut(&mdOut)
	mdCmd.SetArgs([]string{})
	if err := mdCmd.Execute(); err != nil {
		t.Fatalf("agent markdown command failed: %v", err)
	}
	md := mdOut.String()
	for _, needle := range []string{
		"## Constitution (NEVER VIOLATE)",
		"- First rule",
		"- Second rule wraps onto a second line",
	} {
		if !strings.Contains(md, needle) {
			t.Errorf("markdown packet missing %q:\n%s", needle, md)
		}
	}
}

// TestAgentJSONOutput tests the agent command with JSON output.
func TestAgentJSONOutput(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "cli-agent-json-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	origDir, _ := os.Getwd()
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("failed to chdir: %v", err)
	}
	defer func() { _ = os.Chdir(origDir) }()

	testctx.Declare(t, tmpDir)

	// First init
	initCmd := initialize.Cmd()
	initCmd.SetArgs([]string{})
	if err := initCmd.Execute(); err != nil {
		t.Fatalf("init failed: %v", err)
	}

	// Test agent with JSON output
	agentCmd := Cmd()
	agentCmd.SetArgs([]string{"--format", "json"})
	if err := agentCmd.Execute(); err != nil {
		t.Fatalf("agent --format json failed: %v", err)
	}
}
