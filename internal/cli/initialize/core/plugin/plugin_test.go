//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package plugin

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/config/claude"
	"github.com/ActiveMemory/ctx/internal/config/dir"
)

// nullSettings maps a case name to a settings document in which a
// map the plugin enabling writes to is a literal JSON null.
var nullSettings = map[string]string{
	"null document":       "null\n",
	"null enabledPlugins": `{"enabledPlugins":null}`,
}

func testCmd() *cobra.Command {
	cmd := &cobra.Command{}
	cmd.SetOut(&bytes.Buffer{})
	return cmd
}

func seed(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("seed %s: %v", path, err)
	}
}

// pluginEnabledIn reports whether the settings file at path lists
// the ctx plugin as enabled.
func pluginEnabledIn(t *testing.T, path string) bool {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	var settings struct {
		EnabledPlugins map[string]bool `json:"enabledPlugins"`
	}
	if err := json.Unmarshal(data, &settings); err != nil {
		t.Fatalf("parse %s: %v\n%s", path, err, data)
	}
	return settings.EnabledPlugins[claude.PluginID]
}

// TestEnableGlobally_NullSettings covers a ~/.claude/settings.json
// that is a JSON null, or whose enabledPlugins is: the plugin is
// enabled instead of panicking on a nil map.
func TestEnableGlobally_NullSettings(t *testing.T) {
	for name, content := range nullSettings {
		t.Run(name, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			t.Setenv("USERPROFILE", home)
			claudeDir := filepath.Join(home, dir.Claude)
			seed(t, filepath.Join(claudeDir, claude.InstalledPlugins),
				`{"plugins":{"`+claude.PluginID+`":[]}}`)
			settingsPath := filepath.Join(claudeDir, claude.GlobalSettings)
			seed(t, settingsPath, content)

			if err := EnableGlobally(testCmd()); err != nil {
				t.Fatalf("EnableGlobally: %v", err)
			}
			if !pluginEnabledIn(t, settingsPath) {
				t.Fatal("plugin not enabled")
			}
		})
	}
}

// TestEnableLocally_NullSettings covers the same for the project's
// .claude/settings.local.json.
func TestEnableLocally_NullSettings(t *testing.T) {
	for name, content := range nullSettings {
		t.Run(name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			seed(t, claude.Settings, content)

			if err := EnableLocally(testCmd()); err != nil {
				t.Fatalf("EnableLocally: %v", err)
			}
			if !pluginEnabledIn(t, claude.Settings) {
				t.Fatal("plugin not enabled")
			}
		})
	}
}
