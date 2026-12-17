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

	"github.com/ActiveMemory/ctx/internal/cli/initialize"
	cfgCtx "github.com/ActiveMemory/ctx/internal/config/ctx"
	"github.com/ActiveMemory/ctx/internal/testutil/testctx"
)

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
