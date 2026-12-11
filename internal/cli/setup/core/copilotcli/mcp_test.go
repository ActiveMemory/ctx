//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package copilotcli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/spf13/cobra"

	cfgHook "github.com/ActiveMemory/ctx/internal/config/hook"
	mcpServer "github.com/ActiveMemory/ctx/internal/config/mcp/server"
)

// seedMCPConfig points COPILOT_HOME at a temp dir and writes
// mcp-config.json there with the given content and mode.
func seedMCPConfig(
	t *testing.T, content string, perm os.FileMode,
) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv(cfgHook.EnvCopilotHome, home)
	target := filepath.Join(home, cfgHook.FileMCPConfigJSON)
	if err := os.WriteFile(target, []byte(content), perm); err != nil {
		t.Fatalf("seed: %v", err)
	}
	return target
}

// runEnsureMCPConfig runs ensureMCPConfig with discarded output.
func runEnsureMCPConfig(t *testing.T) {
	t.Helper()
	cmd := &cobra.Command{}
	cmd.SetOut(&bytes.Buffer{})
	if err := ensureMCPConfig(cmd); err != nil {
		t.Fatalf("ensureMCPConfig: %v", err)
	}
}

// TestEnsureMCPConfig_NullDocument covers an mcp-config.json that
// holds a literal JSON null: the ctx server is registered as in an
// empty object instead of panicking on a nil map.
func TestEnsureMCPConfig_NullDocument(t *testing.T) {
	target := seedMCPConfig(t, "null\n", 0o644)
	runEnsureMCPConfig(t)

	data, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	var got struct {
		MCPServers map[string]json.RawMessage `json:"mcpServers"`
	}
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("parse: %v\n%s", err, data)
	}
	if _, ok := got.MCPServers[mcpServer.Name]; !ok {
		t.Fatalf("ctx server not registered:\n%s", data)
	}
}

// TestEnsureMCPConfig_KeepsFileMode covers a config the user made
// private because it holds tokens: the rewrite must not widen it.
func TestEnsureMCPConfig_KeepsFileMode(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permission bits")
	}
	target := seedMCPConfig(t,
		`{"mcpServers":{"other":{"command":"x"}}}`, 0o600)
	runEnsureMCPConfig(t)

	info, err := os.Stat(target)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Fatalf("mcp-config.json mode = %o, want 600", got)
	}
}
