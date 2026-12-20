//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package compliance

import (
	"sort"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/bootstrap"
	"github.com/ActiveMemory/ctx/internal/config/mcp/parity"
	defTool "github.com/ActiveMemory/ctx/internal/mcp/server/def/tool"
)

// cliPaths returns the path of every visible, runnable command in
// the real ctx command tree, without the leading "ctx ".
func cliPaths(t *testing.T) map[string]bool {
	t.Helper()
	root := bootstrap.Initialize(bootstrap.RootCmd())
	paths := map[string]bool{}
	var walk func(c *cobra.Command)
	walk = func(c *cobra.Command) {
		if c.Hidden {
			return
		}
		if c != root && c.Runnable() {
			paths[strings.TrimPrefix(
				c.CommandPath(), root.Name()+" ",
			)] = true
		}
		for _, sub := range c.Commands() {
			walk(sub)
		}
	}
	walk(root)
	return paths
}

// TestMCPCoversEveryCLICommand is the drift check that keeps the
// MCP tool set from falling behind the CLI again: every visible,
// runnable CLI command is either covered by an MCP tool or
// excluded with a reason, in internal/config/mcp/parity.
//
// When this fails for a new command, decide which it is. Do not
// add an exclusion to make the test pass: if none of the parity
// Reason constants honestly applies, the command needs an MCP
// tool (usually one declaration in internal/mcp/bridge/catalog).
//
// See specs/mcp-cli-parity.md.
func TestMCPCoversEveryCLICommand(t *testing.T) {
	paths := cliPaths(t)

	var missing []string
	for path := range paths {
		_, covered := parity.Covered[path]
		_, excluded := parity.Excluded[path]
		switch {
		case covered && excluded:
			t.Errorf(
				"%q is both covered and excluded in parity", path,
			)
		case !covered && !excluded:
			missing = append(missing, path)
		}
	}
	sort.Strings(missing)
	for _, path := range missing {
		t.Errorf(
			"ctx %s has no MCP tool and no exclusion: add it to "+
				"parity.Covered or parity.Excluded", path,
		)
	}
}

// TestMCPParityHasNoStaleEntries fails when the parity ledger
// names a CLI command that no longer exists, so a renamed or
// removed command cannot leave a dead line behind.
func TestMCPParityHasNoStaleEntries(t *testing.T) {
	paths := cliPaths(t)
	for path := range parity.Covered {
		if !paths[path] {
			t.Errorf("parity.Covered names unknown command %q", path)
		}
	}
	for path := range parity.Excluded {
		if !paths[path] {
			t.Errorf("parity.Excluded names unknown command %q", path)
		}
	}
}

// TestMCPParityAccountsForEveryTool fails when an MCP tool is in
// neither parity.Covered nor parity.MCPOnly, or when the ledger
// names a tool the server does not define.
func TestMCPParityAccountsForEveryTool(t *testing.T) {
	defined := map[string]bool{}
	for _, def := range defTool.Defs() {
		defined[def.Name] = true
	}

	accounted := map[string]bool{}
	for path, tools := range parity.Covered {
		if len(tools) == 0 {
			t.Errorf("parity.Covered[%q] lists no tool", path)
		}
		for _, name := range tools {
			accounted[name] = true
			if !defined[name] {
				t.Errorf(
					"parity.Covered[%q] names undefined tool %q",
					path, name,
				)
			}
		}
	}
	for _, name := range parity.MCPOnly {
		if accounted[name] {
			t.Errorf(
				"%q is in parity.MCPOnly but also covers a command",
				name,
			)
		}
		accounted[name] = true
		if !defined[name] {
			t.Errorf("parity.MCPOnly names undefined tool %q", name)
		}
	}
	for name := range defined {
		if !accounted[name] {
			t.Errorf(
				"MCP tool %q is in neither parity.Covered nor "+
					"parity.MCPOnly", name,
			)
		}
	}
}
