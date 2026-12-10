//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package copilot

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	cfgHook "github.com/ActiveMemory/ctx/internal/config/hook"
	"github.com/ActiveMemory/ctx/internal/config/marker"
)

// testCmd returns a cobra.Command that captures output.
func testCmd(buf *bytes.Buffer) *cobra.Command {
	cmd := &cobra.Command{}
	cmd.SetOut(buf)
	return cmd
}

func TestEnsureVSCodeMCP_CreatesFile(t *testing.T) {
	tmp := t.TempDir()

	origDir, _ := os.Getwd()
	if err := os.Chdir(tmp); err != nil {
		t.Fatalf("chdir: %v", err)
	}
	defer func() { _ = os.Chdir(origDir) }()

	var buf bytes.Buffer
	cmd := testCmd(&buf)

	if err := ensureVSCodeMCP(cmd); err != nil {
		t.Fatalf("ensureVSCodeMCP() error = %v", err)
	}

	target := filepath.Join(".vscode", "mcp.json")
	data, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("failed to read mcp.json: %v", err)
	}

	var parsed map[string]interface{}
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("mcp.json is not valid JSON: %v", err)
	}

	servers, ok := parsed["servers"].(map[string]interface{})
	if !ok {
		t.Fatal("mcp.json missing 'servers' key")
	}

	ctxServer, ok := servers["ctx"].(map[string]interface{})
	if !ok {
		t.Fatal("mcp.json missing 'servers.ctx' key")
	}

	if ctxServer["command"] != "ctx" {
		t.Errorf("expected command 'ctx', got %q", ctxServer["command"])
	}

	args, ok := ctxServer["args"].([]interface{})
	if !ok || len(args) != 2 || args[0] != "mcp" || args[1] != "serve" {
		t.Errorf("expected args [mcp, serve], got %v", ctxServer["args"])
	}

	output := buf.String()
	if !bytes.Contains([]byte(output), []byte("\u2713")) {
		t.Errorf("expected success marker in output, got %q", output)
	}
}

func TestEnsureVSCodeMCP_SkipsExisting(t *testing.T) {
	tmp := t.TempDir()

	origDir, _ := os.Getwd()
	if err := os.Chdir(tmp); err != nil {
		t.Fatalf("chdir: %v", err)
	}
	defer func() { _ = os.Chdir(origDir) }()

	vsDir := ".vscode"
	target := filepath.Join(vsDir, "mcp.json")
	if err := os.MkdirAll(vsDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	existing := []byte(`{"servers":{"custom":{"command":"other"}}}`)
	if err := os.WriteFile(target, existing, 0o644); err != nil {
		t.Fatalf("write existing: %v", err)
	}

	var buf bytes.Buffer
	cmd := testCmd(&buf)

	if err := ensureVSCodeMCP(cmd); err != nil {
		t.Fatalf("ensureVSCodeMCP() error = %v", err)
	}

	// File should not be overwritten
	data, _ := os.ReadFile(target)
	if string(data) != string(existing) {
		t.Error("ensureVSCodeMCP overwrote existing file")
	}

	output := buf.String()
	if !bytes.Contains([]byte(output), []byte("skipped")) {
		t.Errorf("expected 'skipped' in output, got %q", output)
	}
}

func TestEnsureVSCodeMCP_CreatesVSCodeDir(t *testing.T) {
	tmp := t.TempDir()

	origDir, _ := os.Getwd()
	if err := os.Chdir(tmp); err != nil {
		t.Fatalf("chdir: %v", err)
	}
	defer func() { _ = os.Chdir(origDir) }()

	// Ensure .vscode/ does NOT exist beforehand
	vsDir := filepath.Join(tmp, ".vscode")
	if _, err := os.Stat(vsDir); err == nil {
		t.Fatal(".vscode should not exist yet")
	}

	var buf bytes.Buffer
	cmd := testCmd(&buf)

	if err := ensureVSCodeMCP(cmd); err != nil {
		t.Fatalf("ensureVSCodeMCP() error = %v", err)
	}

	// .vscode/ should now exist
	info, err := os.Stat(".vscode")
	if err != nil {
		t.Fatalf(".vscode dir was not created: %v", err)
	}
	if !info.IsDir() {
		t.Error(".vscode should be a directory")
	}
}

// TestDeployInstructions_DeploysAgentsMd verifies that Copilot setup
// also writes AGENTS.md, the file its ctx:copilot block points to,
// whether copilot-instructions.md is new, merged or left alone.
func TestDeployInstructions_DeploysAgentsMd(t *testing.T) {
	for name, existing := range map[string]string{
		"new instructions":      "",
		"foreign instructions":  "# Team notes\n",
		"instructions with ctx": marker.CopilotStart + "\nOld block\n",
	} {
		t.Run(name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			if existing != "" {
				if err := os.MkdirAll(cfgHook.DirGitHub, 0o750); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(
					cfgHook.DirGitHub, cfgHook.FileCopilotInstructions,
				), []byte(existing), 0o600); err != nil {
					t.Fatal(err)
				}
			}

			var buf bytes.Buffer
			if err := DeployInstructions(testCmd(&buf)); err != nil {
				t.Fatalf("DeployInstructions() error = %v", err)
			}

			agents, err := os.ReadFile(cfgHook.FileAgentsMd)
			if err != nil {
				t.Fatalf("AGENTS.md not written: %v\n%s", err, buf.String())
			}
			for _, m := range []string{marker.AgentsStart, marker.AgentsEnd} {
				if !strings.Contains(string(agents), m) {
					t.Errorf("AGENTS.md lacks %s:\n%s", m, agents)
				}
			}
		})
	}
}
