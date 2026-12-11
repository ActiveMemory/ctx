//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package agy

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/ActiveMemory/ctx/internal/assets/read/lookup"
	cfgAgy "github.com/ActiveMemory/ctx/internal/config/agy"
	cfgAsset "github.com/ActiveMemory/ctx/internal/config/asset"
	cfgCodex "github.com/ActiveMemory/ctx/internal/config/codex"
	cfgHook "github.com/ActiveMemory/ctx/internal/config/hook"
	cfgSetup "github.com/ActiveMemory/ctx/internal/config/setup"
	logWarn "github.com/ActiveMemory/ctx/internal/log/warn"
)

func TestMain(m *testing.M) {
	lookup.Init()
	os.Exit(m.Run())
}

func TestHome_EnvOverride(t *testing.T) {
	temp := t.TempDir()
	t.Setenv(cfgAgy.EnvHome, temp)
	if got := Home(); got != temp {
		t.Fatalf("Home() = %q, want %q", got, temp)
	}
}

func TestHome_Default(t *testing.T) {
	t.Setenv(cfgAgy.EnvHome, "")
	home := Home()
	if home == "" {
		t.Fatal("Home() returned empty string")
	}
	if !strings.HasSuffix(home, cfgAgy.DirGemini) {
		t.Fatalf("Home() = %q, want suffix %q", home, cfgAgy.DirGemini)
	}
}

func TestConfigDir_EnvOverride(t *testing.T) {
	temp := t.TempDir()
	t.Setenv(cfgAgy.EnvConfigDir, temp)
	if got := ConfigDir(); got != temp {
		t.Fatalf("ConfigDir() = %q, want %q", got, temp)
	}
}

func TestConfigDir_FromHome(t *testing.T) {
	temp := t.TempDir()
	t.Setenv(cfgAgy.EnvConfigDir, "")
	t.Setenv(cfgAgy.EnvHome, temp)
	want := filepath.Join(temp, cfgAgy.DirConfig)
	if got := ConfigDir(); got != want {
		t.Fatalf("ConfigDir() = %q, want %q", got, want)
	}
}

func TestInstalledPluginVersion(t *testing.T) {
	cases := []struct {
		name     string
		manifest string // "" means no plugin.json
		relative bool
		unset    bool
		want     string
	}{
		{name: "version", manifest: `{"name":"ctx","version":"0.9.0"}`, want: "0.9.0"},
		{name: "unset", unset: true},
		{name: "relative", manifest: `{"version":"0.9.0"}`, relative: true},
		{name: "no manifest"},
		{name: "malformed", manifest: `{"version":`},
		{name: "no version", manifest: `{"name":"ctx"}`},
		{name: "non-string version", manifest: `{"version":9}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			if tc.manifest != "" {
				p := filepath.Join(root, cfgAsset.FilePluginJSON)
				if err := os.WriteFile(p, []byte(tc.manifest), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			switch {
			case tc.unset:
				t.Setenv(cfgAgy.EnvPluginRoot, "")
			case tc.relative:
				t.Chdir(root)
				t.Setenv(cfgAgy.EnvPluginRoot, ".")
			default:
				t.Setenv(cfgAgy.EnvPluginRoot, root)
			}
			if got := InstalledPluginVersion(); got != tc.want {
				t.Fatalf("InstalledPluginVersion() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestPluginInstalledAndEnabled(t *testing.T) {
	cfgDir := t.TempDir()
	if PluginInstalled(cfgDir) {
		t.Fatal("PluginInstalled returned true for empty dir")
	}
	if PluginEnabled(cfgDir) {
		t.Fatal("PluginEnabled returned true for empty dir")
	}

	pluginFile := filepath.Join(
		cfgDir, cfgAgy.DirPlugins, cfgAgy.PluginName, cfgAsset.FilePluginJSON,
	)
	if err := os.MkdirAll(filepath.Dir(pluginFile), 0o755); err != nil {
		t.Fatal(err)
	}

	// Enabled plugin
	if err := os.WriteFile(pluginFile, []byte(`{"name":"ctx"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if !PluginInstalled(cfgDir) {
		t.Fatal("PluginInstalled returned false after writing plugin.json")
	}
	if !PluginEnabled(cfgDir) {
		t.Fatal("PluginEnabled returned false for enabled plugin.json")
	}

	// Explicitly disabled plugin
	if err := os.WriteFile(
		pluginFile, []byte(`{"name":"ctx","disabled":true}`), 0o644,
	); err != nil {
		t.Fatal(err)
	}
	if !PluginInstalled(cfgDir) {
		t.Fatal("PluginInstalled returned false for disabled plugin.json")
	}
	if PluginEnabled(cfgDir) {
		t.Fatal("PluginEnabled returned true for disabled plugin.json")
	}

	// Re-enable plugin.json, disable via config.json (agy plugin disable ctx)
	if err := os.WriteFile(pluginFile, []byte(`{"name":"ctx"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	cfgFile := filepath.Join(cfgDir, cfgAgy.FileConfigJSON)
	if err := os.WriteFile(
		cfgFile, []byte(`{"plugins":{"ctx":{"enabled":false}}}`), 0o644,
	); err != nil {
		t.Fatal(err)
	}
	if PluginEnabled(cfgDir) {
		t.Fatal("PluginEnabled returned true when config.json enabled=false")
	}
	if err := os.WriteFile(
		cfgFile, []byte(`{"plugins":{"ctx":{"enabled":true}}}`), 0o644,
	); err != nil {
		t.Fatal(err)
	}
	if !PluginEnabled(cfgDir) {
		t.Fatal("PluginEnabled returned false when config.json enabled=true")
	}
}

// TestPluginEnabled_UnreadableStateFailsClosed covers a plugin.json or
// config.json that cannot be read or parsed: the enabled state is then
// unknown, so detection warns, names the file, and reports the plugin
// as not enabled.
func TestPluginEnabled_UnreadableStateFailsClosed(t *testing.T) {
	cases := []struct {
		name      string
		plugin    string
		config    string
		configDir bool
		warnFile  string
	}{
		{
			name:     "config.json trailing comma",
			plugin:   `{"name":"ctx"}`,
			config:   `{"plugins":{"ctx":{"enabled":false,}}}`,
			warnFile: cfgAgy.FileConfigJSON,
		},
		{
			name:     "config.json comment",
			plugin:   `{"name":"ctx"}`,
			config:   "{\n// note\n\"plugins\":{\"ctx\":{\"enabled\":false}}}",
			warnFile: cfgAgy.FileConfigJSON,
		},
		{
			name:      "config.json unreadable",
			plugin:    `{"name":"ctx"}`,
			configDir: true,
			warnFile:  cfgAgy.FileConfigJSON,
		},
		{
			name:     "plugin.json unparsable",
			plugin:   `{"name":"ctx",}`,
			warnFile: cfgAsset.FilePluginJSON,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfgDir := t.TempDir()
			pluginFile := filepath.Join(
				cfgDir, cfgAgy.DirPlugins, cfgAgy.PluginName,
				cfgAsset.FilePluginJSON,
			)
			if err := os.MkdirAll(filepath.Dir(pluginFile), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(
				pluginFile, []byte(tc.plugin), 0o644,
			); err != nil {
				t.Fatal(err)
			}
			cfgFile := filepath.Join(cfgDir, cfgAgy.FileConfigJSON)
			switch {
			case tc.configDir:
				if err := os.Mkdir(cfgFile, 0o755); err != nil {
					t.Fatal(err)
				}
			case tc.config != "":
				if err := os.WriteFile(
					cfgFile, []byte(tc.config), 0o644,
				); err != nil {
					t.Fatal(err)
				}
			}
			var warned bytes.Buffer
			t.Cleanup(logWarn.SetSink(&warned))

			if PluginEnabled(cfgDir) {
				t.Fatal("PluginEnabled returned true for unreadable state")
			}
			if !strings.Contains(warned.String(), tc.warnFile) {
				t.Fatalf("warning %q does not name %s",
					warned.String(), tc.warnFile)
			}
		})
	}
}

func mockAgyOnPath(t *testing.T) {
	t.Helper()
	binDir := t.TempDir()
	binName := cfgAgy.Binary
	if runtime.GOOS == "windows" {
		binName += ".exe"
	}
	target := filepath.Join(binDir, binName)
	if err := os.WriteFile(target, []byte("mock"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func TestDetect_States(t *testing.T) {
	// Absent
	t.Setenv("PATH", t.TempDir())
	if got := Detect(); got != StateAbsent {
		t.Fatalf("Detect() = %v, want StateAbsent", got)
	}

	// Mock binary
	mockAgyOnPath(t)
	cfgDir := t.TempDir()
	t.Setenv(cfgAgy.EnvConfigDir, cfgDir)

	// PluginNotInstalled
	if got := Detect(); got != StatePluginNotInstalled {
		t.Fatalf("Detect() = %v, want StatePluginNotInstalled", got)
	}

	pluginFile := filepath.Join(
		cfgDir, cfgAgy.DirPlugins, cfgAgy.PluginName, cfgAsset.FilePluginJSON,
	)
	if err := os.MkdirAll(filepath.Dir(pluginFile), 0o755); err != nil {
		t.Fatal(err)
	}

	// PluginInstalledNotEnabled
	if err := os.WriteFile(
		pluginFile, []byte(`{"name":"ctx","disabled":true}`), 0o644,
	); err != nil {
		t.Fatal(err)
	}
	if got := Detect(); got != StatePluginInstalledNotEnabled {
		t.Fatalf("Detect() = %v, want StatePluginInstalledNotEnabled", got)
	}

	// PluginReady
	if err := os.WriteFile(
		pluginFile, []byte(`{"name":"ctx"}`), 0o644,
	); err != nil {
		t.Fatal(err)
	}
	if got := Detect(); got != StatePluginReady {
		t.Fatalf("Detect() = %v, want StatePluginReady", got)
	}
}

func TestState_String(t *testing.T) {
	states := []State{
		StateAbsent,
		StatePluginNotInstalled,
		StatePluginInstalledNotEnabled,
		StatePluginReady,
	}
	for _, s := range states {
		str := s.String()
		if str == "" {
			t.Errorf("State(%d).String() is empty", s)
		}
	}
}

func TestProjectConfigured(t *testing.T) {
	origDir, _ := os.Getwd()
	tmp := t.TempDir()
	if err := os.Chdir(tmp); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(origDir) })

	if ProjectConfigured() {
		t.Fatal("ProjectConfigured() = true in empty dir")
	}

	hooksPath := cfgSetup.HooksPathAgy
	if err := os.MkdirAll(filepath.Dir(hooksPath), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(hooksPath, []byte(`{"other":{}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if ProjectConfigured() {
		t.Fatal("ProjectConfigured() = true without ctx key")
	}

	if err := os.WriteFile(hooksPath, []byte(`{"ctx":{"SessionStart":[]}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if !ProjectConfigured() {
		t.Fatal("ProjectConfigured() = false with ctx key")
	}
}

func TestUnwired(t *testing.T) {
	origDir, _ := os.Getwd()
	tmp := t.TempDir()
	if err := os.Chdir(tmp); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(origDir) })

	// Not on PATH -> not unwired
	t.Setenv("PATH", t.TempDir())
	if Unwired() {
		t.Fatal("Unwired() = true when binary not on PATH")
	}

	// On PATH, no project hooks, no plugin -> unwired
	mockAgyOnPath(t)
	cfgDir := t.TempDir()
	t.Setenv(cfgAgy.EnvConfigDir, cfgDir)
	if !Unwired() {
		t.Fatal("Unwired() = false when binary on PATH and neither route configured")
	}

	// Plugin enabled -> not unwired
	pluginFile := filepath.Join(
		cfgDir, cfgAgy.DirPlugins, cfgAgy.PluginName, cfgAsset.FilePluginJSON,
	)
	if err := os.MkdirAll(filepath.Dir(pluginFile), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pluginFile, []byte(`{"name":"ctx"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if Unwired() {
		t.Fatal("Unwired() = true when plugin enabled")
	}

	// Plugin disabled, but project configured -> not unwired
	if err := os.WriteFile(
		pluginFile, []byte(`{"name":"ctx","disabled":true}`), 0o644,
	); err != nil {
		t.Fatal(err)
	}
	hooksPath := cfgSetup.HooksPathAgy
	if err := os.MkdirAll(filepath.Dir(hooksPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(hooksPath, []byte(`{"ctx":{}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if Unwired() {
		t.Fatal("Unwired() = true when project configured")
	}
}

func TestBothRoutes(t *testing.T) {
	t.Chdir(t.TempDir())
	cfgDir := t.TempDir()
	t.Setenv(cfgAgy.EnvConfigDir, cfgDir)
	pluginFile := filepath.Join(
		cfgDir, cfgAgy.DirPlugins, cfgAgy.PluginName, cfgAsset.FilePluginJSON,
	)
	write := func(path, body string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	if BothRoutes() {
		t.Fatal("BothRoutes() = true with neither route")
	}
	write(cfgSetup.HooksPathAgy, `{"ctx":{}}`)
	if BothRoutes() {
		t.Fatal("BothRoutes() = true with project hooks only")
	}
	write(pluginFile, `{"name":"ctx"}`)
	if !BothRoutes() {
		t.Fatal("BothRoutes() = false with plugin enabled and project hooks")
	}
	write(pluginFile, `{"name":"ctx","disabled":true}`)
	if BothRoutes() {
		t.Fatal("BothRoutes() = true with the plugin disabled")
	}
	write(pluginFile, `{"name":"ctx"}`)
	write(cfgSetup.HooksPathAgy, `{"mine":{}}`)
	if BothRoutes() {
		t.Fatal("BothRoutes() = true without a ctx group in project hooks")
	}
}

func TestMergeHooks(t *testing.T) {
	embedded := []byte(`{
  "ctx": {
    "SessionStart": [
      {
        "type": "command",
        "command": "ctx system context-load-gate"
      }
    ]
  }
}`)

	// Empty -> OutcomeCreated
	out, outcome, err := MergeHooks(nil, embedded)
	if err != nil {
		t.Fatalf("MergeHooks(nil): %v", err)
	}
	if outcome != OutcomeCreated {
		t.Fatalf("outcome = %v, want OutcomeCreated", outcome)
	}
	if !bytes.Equal(out, embedded) {
		t.Fatal("output does not equal embedded")
	}

	// Idempotent -> OutcomeSkipped
	out2, outcome2, err2 := MergeHooks(embedded, embedded)
	if err2 != nil {
		t.Fatalf("MergeHooks(embedded): %v", err2)
	}
	if outcome2 != OutcomeSkipped {
		t.Fatalf("outcome = %v, want OutcomeSkipped", outcome2)
	}
	if !bytes.Equal(out2, embedded) {
		t.Fatal("output does not equal input")
	}

	// Preserves foreign group & replaces stale ctx -> OutcomeMerged
	existing := []byte(`{
  "other-tool": {
    "SessionStart": []
  },
  "ctx": {
    "SessionStart": [
      {
        "type": "command",
        "command": "old-command"
      }
    ]
  }
}`)
	out3, outcome3, err3 := MergeHooks(existing, embedded)
	if err3 != nil {
		t.Fatalf("MergeHooks(existing): %v", err3)
	}
	if outcome3 != OutcomeMerged {
		t.Fatalf("outcome = %v, want OutcomeMerged", outcome3)
	}
	var parsed map[string]json.RawMessage
	if err := json.Unmarshal(out3, &parsed); err != nil {
		t.Fatal(err)
	}
	if _, hasOther := parsed["other-tool"]; !hasOther {
		t.Fatal("other-tool group was dropped")
	}
	if _, hasCtx := parsed["ctx"]; !hasCtx {
		t.Fatal("ctx group missing")
	}

	// Second run with out3 should skip
	out4, outcome4, err4 := MergeHooks(out3, embedded)
	if err4 != nil {
		t.Fatal(err4)
	}
	if outcome4 != OutcomeSkipped {
		t.Fatalf("outcome = %v, want OutcomeSkipped", outcome4)
	}
	if !bytes.Equal(out3, out4) {
		t.Fatal("re-merged output was rewritten")
	}

	// Empty object -> OutcomeCreated
	_, outcome5, err5 := MergeHooks([]byte(`{}`), embedded)
	if err5 != nil {
		t.Fatal(err5)
	}
	if outcome5 != OutcomeCreated {
		t.Fatalf("outcome = %v, want OutcomeCreated", outcome5)
	}

	// Invalid JSON -> error
	if _, _, err := MergeHooks([]byte(`{invalid`), embedded); err == nil {
		t.Fatal("expected error on invalid JSON")
	}
}

func TestEnsureMCPConfig(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "ctx")

	// Empty -> OutcomeCreated
	out, outcome, err := EnsureMCPConfig(nil, bin)
	if err != nil {
		t.Fatalf("EnsureMCPConfig(nil): %v", err)
	}
	if outcome != OutcomeCreated {
		t.Fatalf("outcome = %v, want OutcomeCreated", outcome)
	}
	var parsed map[string]map[string]map[string]any
	if err := json.Unmarshal(out, &parsed); err != nil {
		t.Fatal(err)
	}
	ctxServer, ok := parsed[cfgHook.KeyMCPServers]["ctx"]
	if !ok {
		t.Fatal("mcpServers.ctx missing in created config")
	}
	if ctxServer[cfgHook.KeyCommand] != bin {
		t.Errorf("command = %v, want %s", ctxServer[cfgHook.KeyCommand], bin)
	}

	// Second run with out -> OutcomeSkipped
	out2, outcome2, err2 := EnsureMCPConfig(out, bin)
	if err2 != nil {
		t.Fatal(err2)
	}
	if outcome2 != OutcomeSkipped {
		t.Fatalf("outcome = %v, want OutcomeSkipped", outcome2)
	}
	if !bytes.Equal(out, out2) {
		t.Fatal("second run rewritten")
	}

	// Merging into existing foreign server -> OutcomeMerged
	existing := []byte(`{
  "mcpServers": {
    "foreign": {
      "command": "foreign-cmd"
    }
  }
}`)
	out3, outcome3, err3 := EnsureMCPConfig(existing, bin)
	if err3 != nil {
		t.Fatal(err3)
	}
	if outcome3 != OutcomeMerged {
		t.Fatalf("outcome = %v, want OutcomeMerged", outcome3)
	}
	var parsed3 map[string]map[string]map[string]any
	if err := json.Unmarshal(out3, &parsed3); err != nil {
		t.Fatal(err)
	}
	if _, hasForeign := parsed3[cfgHook.KeyMCPServers]["foreign"]; !hasForeign {
		t.Fatal("foreign server dropped")
	}
	if _, hasCtx := parsed3[cfgHook.KeyMCPServers]["ctx"]; !hasCtx {
		t.Fatal("ctx server not added")
	}
}

// TestMergeHooks_NullDocument covers a hooks.json that holds a
// literal JSON null: it is merged like an empty object instead of
// panicking on a nil map.
func TestMergeHooks_NullDocument(t *testing.T) {
	embedded := []byte(`{"ctx":{"SessionStart":[]}}`)
	want, wantOutcome, wantErr := MergeHooks([]byte(`{}`), embedded)
	if wantErr != nil {
		t.Fatal(wantErr)
	}
	for _, in := range []string{"null", " null\n"} {
		got, outcome, err := MergeHooks([]byte(in), embedded)
		if err != nil {
			t.Fatalf("MergeHooks(%q): %v", in, err)
		}
		if outcome != wantOutcome || !bytes.Equal(got, want) {
			t.Fatalf("MergeHooks(%q) = %q, %v; want %q, %v",
				in, got, outcome, want, wantOutcome)
		}
	}
}

// TestEnsureMCPConfig_NullDocument covers an mcp_config.json that
// holds a literal JSON null: the ctx server is registered as in an
// empty object instead of panicking on a nil map.
func TestEnsureMCPConfig_NullDocument(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "ctx")
	want, wantOutcome, wantErr := EnsureMCPConfig([]byte(`{}`), bin)
	if wantErr != nil {
		t.Fatal(wantErr)
	}
	for _, in := range []string{"null", " null\n"} {
		got, outcome, err := EnsureMCPConfig([]byte(in), bin)
		if err != nil {
			t.Fatalf("EnsureMCPConfig(%q): %v", in, err)
		}
		if outcome != wantOutcome || !bytes.Equal(got, want) {
			t.Fatalf("EnsureMCPConfig(%q) = %q, %v; want %q, %v",
				in, got, outcome, want, wantOutcome)
		}
	}
}

// TestEnsureMCPConfig_RefreshesStaleEntry covers an existing ctx
// entry whose command or args differ from what setup writes: both
// are refreshed in place, the entry's other keys and other servers
// are kept, and a non-object entry is replaced.
func TestEnsureMCPConfig_RefreshesStaleEntry(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "ctx")
	cases := map[string]string{
		"bare command": `{"mcpServers":{"ctx":{"command":"ctx",` +
			`"args":["mcp","serve"],"env":{"CTX_TEST":"1"}},` +
			`"foreign":{"command":"foreign-cmd"}}}`,
		"stale args": `{"mcpServers":{"ctx":{"command":"ctx",` +
			`"args":["serve"],"env":{"CTX_TEST":"1"}},` +
			`"foreign":{"command":"foreign-cmd"}}}`,
		"null entry": `{"mcpServers":{"ctx":null,` +
			`"foreign":{"command":"foreign-cmd"}}}`,
		"string entry": `{"mcpServers":{"ctx":"ctx",` +
			`"foreign":{"command":"foreign-cmd"}}}`,
	}
	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			out, outcome, err := EnsureMCPConfig([]byte(in), bin)
			if err != nil {
				t.Fatal(err)
			}
			if outcome != OutcomeMerged {
				t.Fatalf("outcome = %v, want OutcomeMerged", outcome)
			}
			var parsed struct {
				MCPServers map[string]map[string]any `json:"mcpServers"`
			}
			if decodeErr := json.Unmarshal(out, &parsed); decodeErr != nil {
				t.Fatal(decodeErr)
			}
			entry := parsed.MCPServers["ctx"]
			if entry[cfgHook.KeyCommand] != bin {
				t.Errorf("command = %v, want %s",
					entry[cfgHook.KeyCommand], bin)
			}
			args, _ := json.Marshal(entry[cfgHook.KeyArgs])
			if string(args) != `["mcp","serve"]` {
				t.Errorf("args = %s, want [mcp serve]", args)
			}
			if _, hasForeign := parsed.MCPServers["foreign"]; !hasForeign {
				t.Error("foreign server dropped")
			}
			if strings.Contains(in, "CTX_TEST") && entry["env"] == nil {
				t.Error("user env on the ctx entry dropped")
			}
		})
	}
}

// TestEnsureMCPConfig_KeepsEquivalentFile covers a current entry in
// a file formatted differently from setup's output, with a user key
// on the entry: the file is left byte for byte.
func TestEnsureMCPConfig_KeepsEquivalentFile(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "ctx")
	created, _, err := EnsureMCPConfig(nil, bin)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]map[string]map[string]any
	if unmarshalErr := json.Unmarshal(created, &doc); unmarshalErr != nil {
		t.Fatal(unmarshalErr)
	}
	doc[cfgHook.KeyMCPServers]["ctx"]["disabledTools"] = []string{"ctx_add"}
	compact, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	out, outcome, err := EnsureMCPConfig(compact, bin)
	if err != nil {
		t.Fatal(err)
	}
	if outcome != OutcomeSkipped || !bytes.Equal(out, compact) {
		t.Fatalf("outcome = %v, rewritten = %v; want untouched skip",
			outcome, !bytes.Equal(out, compact))
	}
}

// TestEnsureMCPConfig_EmptyFile covers the zero-byte or whitespace-only
// mcp_config.json a fresh Antigravity install leaves: it is treated as
// absent.
func TestEnsureMCPConfig_EmptyFile(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "ctx")
	want, _, wantErr := EnsureMCPConfig(nil, bin)
	if wantErr != nil {
		t.Fatal(wantErr)
	}
	for _, in := range []string{"", " \n\t "} {
		out, outcome, err := EnsureMCPConfig([]byte(in), bin)
		if err != nil {
			t.Fatalf("EnsureMCPConfig(%q): %v", in, err)
		}
		if outcome != OutcomeCreated || !bytes.Equal(out, want) {
			t.Fatalf("EnsureMCPConfig(%q) = %q, %v; want the created config",
				in, out, outcome)
		}
	}
}

// TestEnsureMCPConfig_PreservesExistingKeys checks that registering
// ctx keeps every other top-level key and every other server intact.
func TestEnsureMCPConfig_PreservesExistingKeys(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "ctx")
	existing := []byte(`{
  "userSetting": {"nested": [1, true, null, "kept"]},
  "mcpServers": {
    "local": {
      "command": "local-cmd",
      "args": ["--flag"],
      "env": {"LOCAL_TOKEN": "value"},
      "disabled": true,
      "disabledTools": ["tool-a"]
    },
    "remote": {
      "serverUrl": "https://example.com/mcp?a=1&b=2",
      "headers": {"Authorization": "Bearer value"}
    }
  }
}`)
	out, outcome, err := EnsureMCPConfig(existing, bin)
	if err != nil {
		t.Fatalf("EnsureMCPConfig: %v", err)
	}
	if outcome != OutcomeMerged {
		t.Fatalf("outcome = %v, want OutcomeMerged", outcome)
	}
	var before, after map[string]any
	if err := json.Unmarshal(existing, &before); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(out, &after); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(after["userSetting"], before["userSetting"]) {
		t.Errorf("userSetting changed: %v", after["userSetting"])
	}
	beforeServers, _ := before[cfgHook.KeyMCPServers].(map[string]any)
	afterServers, _ := after[cfgHook.KeyMCPServers].(map[string]any)
	for _, name := range []string{"local", "remote"} {
		if !reflect.DeepEqual(afterServers[name], beforeServers[name]) {
			t.Errorf("server %s changed: %v", name, afterServers[name])
		}
	}
	if _, hasCtx := afterServers["ctx"]; !hasCtx {
		t.Fatal("ctx server not added")
	}
	if !bytes.Contains(out, []byte("a=1&b=2")) {
		t.Errorf("URL of a kept server was escaped:\n%s", out)
	}
}

// TestEnsureMCPConfig_RejectsMalformedJSON covers documents ctx cannot
// merge into, including an mcpServers that is not an object: the merge
// fails with nothing to write, so setup warns and leaves the file alone
// instead of replacing the user's servers.
func TestEnsureMCPConfig_RejectsMalformedJSON(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "ctx")
	for _, in := range []string{
		`{invalid`, `{"mcpServers":`, `[]`, `"text"`, `42`,
		`{"mcpServers":[{"name":"other","command":"other-cmd"}]}`,
		`{"mcpServers":"text"}`,
	} {
		out, outcome, err := EnsureMCPConfig([]byte(in), bin)
		if err == nil {
			t.Fatalf("EnsureMCPConfig(%s): expected an error", in)
		}
		if out != nil || outcome != OutcomeSkipped {
			t.Fatalf("EnsureMCPConfig(%s) = %q, %v; want nil, OutcomeSkipped",
				in, out, outcome)
		}
	}
}

func TestSkillManaged(t *testing.T) {
	managed := []byte("---\nname: ctx-remember\n---\nbody\n")
	if !SkillManaged(managed, "ctx-remember") {
		t.Fatal("SkillManaged returned false for managed skill")
	}
	if SkillManaged(managed, "ctx-agent") {
		t.Fatal("SkillManaged returned true for mismatched skill name")
	}
	foreign := []byte("---\nname: other-skill\n---\nbody\n")
	if SkillManaged(foreign, "ctx-remember") {
		t.Fatal("SkillManaged returned true for foreign skill")
	}
}

// TestGuardHooks checks that every command of a manifest, at any
// depth and however its key is spaced, gets the ctx-absent guard, and
// that nothing else changes: a "command" that is a value stays as it
// is.
func TestGuardHooks(t *testing.T) {
	manifest := `{
  "ctx": {
    "SessionStart": [
      {
        "type": "command",
        "command": "ctx system context-load-gate --caller agy"
      }
    ],
    "PreToolUse": [
      {
        "matcher": "run_command",
        "hooks": [
          {"type": "command", "command" : "ctx system qa-reminder --caller agy"}
        ]
      }
    ]
  }
}
`
	want := strings.ReplaceAll(
		manifest, `"ctx system`, `"`+cfgCodex.HookGuard+`ctx system`,
	)
	got := string(GuardHooks([]byte(manifest)))
	if got != want {
		t.Fatalf("GuardHooks:\n%s\nwant:\n%s", got, want)
	}
	if !json.Valid([]byte(got)) {
		t.Fatal("the guarded manifest is not valid JSON")
	}
	if n := strings.Count(got, cfgCodex.HookGuard); n != 2 {
		t.Fatalf("%d guarded commands, want 2:\n%s", n, got)
	}
}
