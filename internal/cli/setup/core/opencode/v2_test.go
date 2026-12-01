//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package opencode

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/ActiveMemory/ctx/internal/assets/read/agent"
	asset "github.com/ActiveMemory/ctx/internal/config/asset"
	cfgHook "github.com/ActiveMemory/ctx/internal/config/hook"
)

// stubProbe replaces the `opencode --version` probe for one test.
func stubProbe(t *testing.T, out string, err error) {
	t.Helper()
	orig := probeVersion
	probeVersion = func() (string, error) { return out, err }
	t.Cleanup(func() { probeVersion = orig })
}

func TestParseMajor(t *testing.T) {
	cases := []struct {
		name  string
		out   string
		major int
		ok    bool
	}{
		{"opencode 1 bare semver", "1.18.18\n", 1, true},
		{"opencode 2 prefixed", "opencode v2.4.3\n", 2, true},
		{"prerelease suffix", "1.19.6-beta.2\n", 1, true},
		{"future major", "opencode v10.0.1", 10, true},
		{"pre-1.0", "0.15.3\n", 0, true},
		{"banner line before", "bun 1.3.5\nopencode v2.4.3\n", 2, true},
		{"notice with a version", "node v22.3.1 is old\n1.18.18\n", 1, true},
		{"address on the line", "192.168.1.10:4096 v2.4.3\n", 0, false},
		{"two-part version", "2.4\n", 0, false},
		{"no version", "opencode dev build\n", 0, false},
		{"empty", "", 0, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			major, ok := parseMajor(tc.out)
			if major != tc.major || ok != tc.ok {
				t.Fatalf("parseMajor(%q) = (%d, %v), want (%d, %v)",
					tc.out, major, ok, tc.major, tc.ok)
			}
		})
	}
}

func TestDeployMajor(t *testing.T) {
	for installed, want := range map[int]int{0: 1, 1: 1, 2: 2, 3: 2} {
		if got := deployMajor(installed); got != want {
			t.Errorf("deployMajor(%d) = %d, want %d", installed, got, want)
		}
	}
}

func TestResolveMajor(t *testing.T) {
	notFound := errors.New("not found")
	cases := []struct {
		name     string
		env      string
		probeOut string
		probeErr error
		want     resolution
		wantErr  bool
	}{
		{"detects opencode 2", "", "opencode v2.4.3", nil,
			resolution{2, 2, sourceDetected}, false},
		{"detects opencode 1", "", "1.18.18", nil,
			resolution{1, 1, sourceDetected}, false},
		{"future major deploys v2", "", "opencode v3.1.0", nil,
			resolution{2, 3, sourceDetected}, false},
		{"not on PATH", "", "", notFound,
			resolution{1, 0, sourceAssumed}, false},
		{"unparseable output", "", "dev build", nil,
			resolution{1, 0, sourceAssumed}, false},
		{"override wins over probe", "2", "1.18.18", nil,
			resolution{2, 0, sourceOverride}, false},
		{"override trims space", " 1 ", "opencode v2.4.3", nil,
			resolution{1, 0, sourceOverride}, false},
		{"empty override is unset", "  ", "opencode v2.4.3", nil,
			resolution{2, 2, sourceDetected}, false},
		{"unsupported override", "3", "opencode v2.4.3", nil,
			resolution{}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			setOpenCodeHome(t)
			t.Setenv(cfgHook.EnvOpenCodeMajor, tc.env)
			stubProbe(t, tc.probeOut, tc.probeErr)
			got, err := resolveMajor()
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tc.wantErr)
			}
			if tc.wantErr {
				if !strings.Contains(err.Error(), cfgHook.EnvOpenCodeMajor) {
					t.Fatalf("error %q does not name %s", err, cfgHook.EnvOpenCodeMajor)
				}
				return
			}
			if got != tc.want {
				t.Fatalf("resolveMajor() = %+v, want %+v", got, tc.want)
			}
		})
	}
}

// TestResolveMajor_KeepsExistingV2 covers a user already set up on
// OpenCode 2 who re-runs setup where OpenCode cannot be detected:
// falling back to OpenCode 1 would replace a working plugin with one
// OpenCode 2 refuses to load.
func TestResolveMajor_KeepsExistingV2(t *testing.T) {
	setOpenCodeHome(t)
	t.Setenv(cfgHook.EnvOpenCodeMajor, "")
	if err := ensureMCPConfig(testCmd(&bytes.Buffer{}), cfgHook.OpenCodeMajorV2); err != nil {
		t.Fatalf("seed v2 config: %v", err)
	}
	stubProbe(t, "", errors.New("not found"))

	got, err := resolveMajor()
	if err != nil {
		t.Fatalf("resolveMajor: %v", err)
	}
	want := resolution{cfgHook.OpenCodeMajorV2, 0, sourceKept}
	if got != want {
		t.Fatalf("resolveMajor() = %+v, want %+v", got, want)
	}

	// Detection still outranks the kept generation.
	stubProbe(t, "1.18.18", nil)
	got, err = resolveMajor()
	if err != nil {
		t.Fatalf("resolveMajor: %v", err)
	}
	if got.deploy != cfgHook.OpenCodeMajorV1 || got.source != sourceDetected {
		t.Fatalf("detected 1.x must win over a kept v2 entry, got %+v", got)
	}
}

// TestDeploy_ReportsHowTheVersionWasChosen pins the line setup prints
// for each way of choosing, so a fallback never reads as a detection.
func TestDeploy_ReportsHowTheVersionWasChosen(t *testing.T) {
	notFound := errors.New("not found")
	cases := []struct {
		name     string
		seedV2   bool
		probeOut string
		probeErr error
		want     string
		tree     string
	}{
		{"detected 2", false, "opencode v2.4.3", nil,
			"OpenCode 2.x detected: deploying the OpenCode 2 plugin",
			asset.DirIntegrationsOpenCodePluginV2},
		{"detected 3 deploys the newest plugin", false, "opencode v3.0.0", nil,
			"OpenCode 3.x detected: deploying the OpenCode 2 plugin",
			asset.DirIntegrationsOpenCodePluginV2},
		{"detected 1", false, "1.18.18", nil,
			"OpenCode 1.x detected: deploying the OpenCode 1 plugin",
			asset.DirIntegrationsOpenCodePlugin},
		{"not detected, nothing to keep", false, "", notFound,
			"not detected: assuming 1.x",
			asset.DirIntegrationsOpenCodePlugin},
		{"not detected, v2 setup exists", true, "", notFound,
			"not detected: keeping the existing OpenCode 2 setup",
			asset.DirIntegrationsOpenCodePluginV2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			withTempProjectDir(t)
			setOpenCodeHome(t)
			t.Setenv(cfgHook.EnvOpenCodeMajor, "")
			if tc.seedV2 {
				seed := testCmd(&bytes.Buffer{})
				if err := ensureMCPConfig(seed, cfgHook.OpenCodeMajorV2); err != nil {
					t.Fatalf("seed v2 config: %v", err)
				}
			}
			stubProbe(t, tc.probeOut, tc.probeErr)

			var buf bytes.Buffer
			if err := Deploy(testCmd(&buf)); err != nil {
				t.Fatalf("Deploy: %v", err)
			}
			if !strings.Contains(buf.String(), tc.want) {
				t.Fatalf("output missing %q:\n%s", tc.want, buf.String())
			}
			assertDeployedPlugin(t, tc.tree)
		})
	}
}

// TestEmbeddedPluginShapes pins each embedded plugin to the export
// shape its OpenCode major loads: a V1 plugin fails to load in
// OpenCode 2, so a mix-up here is a silent integration outage.
func TestEmbeddedPluginShapes(t *testing.T) {
	v1, v1Err := agent.OpenCodePlugin(asset.DirIntegrationsOpenCodePlugin)
	if v1Err != nil {
		t.Fatalf("read v1 plugin: %v", v1Err)
	}
	v2, v2Err := agent.OpenCodePlugin(asset.DirIntegrationsOpenCodePluginV2)
	if v2Err != nil {
		t.Fatalf("read v2 plugin: %v", v2Err)
	}
	v1Src := string(v1[cfgHook.FileIndexTs])
	v2Src := string(v2[cfgHook.FileIndexTs])
	if !strings.Contains(v1Src, `"@opencode-ai/plugin"`) {
		t.Error("v1 plugin must import @opencode-ai/plugin types")
	}
	for _, want := range []string{`"@opencode/plugin"`, `id: "ctx"`, "setup(ctx)"} {
		if !strings.Contains(v2Src, want) {
			t.Errorf("v2 plugin missing %s", want)
		}
	}
	if strings.Contains(v2Src, "@opencode-ai/plugin") {
		t.Error("v2 plugin must not import the v1 SDK")
	}
}

// TestEmbeddedPluginCompaction pins how each plugin keeps the ctx
// context pointer across compaction. OpenCode 1 can only re-add it
// on every compaction. OpenCode 2 stores it once as a session
// instruction entry, so a compaction hook there would spend a ctx
// call and prompt tokens on every compaction for nothing.
func TestEmbeddedPluginCompaction(t *testing.T) {
	v1, v1Err := agent.OpenCodePlugin(asset.DirIntegrationsOpenCodePlugin)
	if v1Err != nil {
		t.Fatalf("read v1 plugin: %v", v1Err)
	}
	v2, v2Err := agent.OpenCodePlugin(asset.DirIntegrationsOpenCodePluginV2)
	if v2Err != nil {
		t.Fatalf("read v2 plugin: %v", v2Err)
	}
	v1Src := string(v1[cfgHook.FileIndexTs])
	v2Src := string(v2[cfgHook.FileIndexTs])
	if !strings.Contains(v1Src, `"experimental.session.compacting"`) {
		t.Error("v1 plugin must hook experimental.session.compacting")
	}
	for _, want := range []string{
		"ctx.session.instructions.entry.put(",
		`ctx.session.hook("prompt"`,
	} {
		if !strings.Contains(v2Src, want) {
			t.Errorf("v2 plugin missing %s", want)
		}
	}
	if strings.Contains(v2Src, `hook("compaction"`) {
		t.Error("v2 plugin must not register a compaction hook")
	}
	// OpenCode 2's event stream is server-wide: a session.created
	// subscription would act on other projects' sessions.
	if strings.Contains(v2Src, "event.subscribe(") {
		t.Error("v2 plugin must not subscribe to the server-wide event stream")
	}
}

func TestDeployPlugin_V2(t *testing.T) {
	withTempProjectDir(t)
	if err := deployPlugin(testCmd(&bytes.Buffer{}), cfgHook.OpenCodeMajorV2); err != nil {
		t.Fatalf("deployPlugin: %v", err)
	}
	assertDeployedPlugin(t, asset.DirIntegrationsOpenCodePluginV2)
}

// TestDeployPlugin_UpgradeReplacesV1 covers a user who set ctx up on
// OpenCode 1, upgraded OpenCode, and re-ran setup.
func TestDeployPlugin_UpgradeReplacesV1(t *testing.T) {
	withTempProjectDir(t)
	if err := deployPlugin(testCmd(&bytes.Buffer{}), cfgHook.OpenCodeMajorV1); err != nil {
		t.Fatalf("deploy v1: %v", err)
	}
	var buf bytes.Buffer
	if err := deployPlugin(testCmd(&buf), cfgHook.OpenCodeMajorV2); err != nil {
		t.Fatalf("deploy v2: %v", err)
	}
	assertDeployedPlugin(t, asset.DirIntegrationsOpenCodePluginV2)
	if strings.Contains(buf.String(), "skipped") {
		t.Fatalf("upgrade was skipped: %q", buf.String())
	}
}

func assertDeployedPlugin(t *testing.T, tree string) {
	t.Helper()
	files, err := agent.OpenCodePlugin(tree)
	if err != nil {
		t.Fatalf("read embedded plugin: %v", err)
	}
	target := filepath.Join(".opencode", "plugins", "ctx.ts")
	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("read deployed plugin: %v", err)
	}
	if !bytes.Equal(got, files[cfgHook.FileIndexTs]) {
		t.Fatalf("deployed plugin does not match %s", tree)
	}
}

func v2Servers(t *testing.T, parsed map[string]interface{}) map[string]interface{} {
	t.Helper()
	mcp, _ := parsed["mcp"].(map[string]interface{})
	servers, _ := mcp["servers"].(map[string]interface{})
	if servers == nil {
		t.Fatalf("no mcp.servers in %v", parsed)
	}
	return servers
}

func TestEnsureMCPConfig_V2WritesNativeShape(t *testing.T) {
	home := setOpenCodeHome(t)
	if err := ensureMCPConfig(testCmd(&bytes.Buffer{}), cfgHook.OpenCodeMajorV2); err != nil {
		t.Fatalf("ensureMCPConfig: %v", err)
	}
	parsed := readMCP(t, configPath(home))
	ctx, _ := v2Servers(t, parsed)["ctx"].(map[string]interface{})
	if ctx == nil {
		t.Fatalf("no mcp.servers.ctx in %v", parsed)
	}
	if ctx["type"] != "local" || ctx["disabled"] != false {
		t.Fatalf("ctx server = %v, want type local, disabled false", ctx)
	}
	if _, has := ctx["enabled"]; has {
		t.Fatal("v2 server must use disabled, not enabled")
	}
}

// TestEnsureMCPConfig_V2MigratesLegacyEntry covers the upgrade path:
// ctx's own OpenCode 1 entry is replaced by the native one, while
// the user's unrelated servers, legacy or native, are untouched.
func TestEnsureMCPConfig_V2MigratesLegacyEntry(t *testing.T) {
	home := setOpenCodeHome(t)
	seed := `{
  "theme": "dark",
  "mcp": {
    "ctx": {"type": "local", "command": ["/old/ctx", "mcp", "serve"], "enabled": true},
    "legacy-user": {"type": "local", "command": ["x"], "enabled": true},
    "servers": {"github": {"type": "remote", "url": "https://example.invalid/mcp"}}
  }
}`
	if err := os.WriteFile(configPath(home), []byte(seed), 0o600); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if err := ensureMCPConfig(testCmd(&bytes.Buffer{}), cfgHook.OpenCodeMajorV2); err != nil {
		t.Fatalf("ensureMCPConfig: %v", err)
	}
	parsed := readMCP(t, configPath(home))
	mcp := parsed["mcp"].(map[string]interface{})
	if _, has := mcp["ctx"]; has {
		t.Fatal("legacy mcp.ctx entry was not removed")
	}
	wantLegacy := map[string]interface{}{
		"type": "local", "command": []interface{}{"x"}, "enabled": true,
	}
	if !reflect.DeepEqual(mcp["legacy-user"], wantLegacy) {
		t.Fatalf("user's legacy server changed: %v", mcp["legacy-user"])
	}
	servers := v2Servers(t, parsed)
	wantGitHub := map[string]interface{}{
		"type": "remote", "url": "https://example.invalid/mcp",
	}
	if !reflect.DeepEqual(servers["github"], wantGitHub) {
		t.Fatalf("user's native server changed: %v", servers["github"])
	}
	if _, has := servers["ctx"]; !has {
		t.Fatal("mcp.servers.ctx was not written")
	}
	if parsed["theme"] != "dark" {
		t.Fatal("unrelated top-level key was not preserved")
	}
}

func TestEnsureMCPConfig_V2Idempotent(t *testing.T) {
	home := setOpenCodeHome(t)
	if err := ensureMCPConfig(testCmd(&bytes.Buffer{}), cfgHook.OpenCodeMajorV2); err != nil {
		t.Fatalf("first run: %v", err)
	}
	first, firstErr := os.ReadFile(configPath(home))
	if firstErr != nil {
		t.Fatalf("read after first run: %v", firstErr)
	}
	var buf bytes.Buffer
	if err := ensureMCPConfig(testCmd(&buf), cfgHook.OpenCodeMajorV2); err != nil {
		t.Fatalf("second run: %v", err)
	}
	second, secondErr := os.ReadFile(configPath(home))
	if secondErr != nil {
		t.Fatalf("read after second run: %v", secondErr)
	}
	if !bytes.Equal(first, second) {
		t.Fatal("second run rewrote an already-current config")
	}
	if !strings.Contains(buf.String(), "skipped") {
		t.Fatalf("expected skipped output, got %q", buf.String())
	}
}

// TestEnsureMCPConfig_V2RefreshesStaleEntry covers a moved ctx binary:
// the native entry is rewritten, not skipped.
func TestEnsureMCPConfig_V2RefreshesStaleEntry(t *testing.T) {
	home := setOpenCodeHome(t)
	seed := `{"mcp": {"servers": {"ctx": ` +
		`{"type": "local", "command": ["/old/ctx"], "disabled": false}}}}`
	if err := os.WriteFile(configPath(home), []byte(seed), 0o600); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if err := ensureMCPConfig(testCmd(&bytes.Buffer{}), cfgHook.OpenCodeMajorV2); err != nil {
		t.Fatalf("ensureMCPConfig: %v", err)
	}
	ctx, _ := v2Servers(t, readMCP(t, configPath(home)))["ctx"].(map[string]interface{})
	command, _ := ctx["command"].([]interface{})
	if len(command) == 0 || command[0] == "/old/ctx" {
		t.Fatalf("stale command was not refreshed: %v", ctx["command"])
	}
}

// TestEnsureMCPConfig_V2RemovesLegacyBesideCurrent covers a config
// whose native entry is already current but which still carries
// ctx's legacy entry: the pair is what OpenCode 2 flags as a
// conflict, so the run must not report "skipped".
func TestEnsureMCPConfig_V2RemovesLegacyBesideCurrent(t *testing.T) {
	home := setOpenCodeHome(t)
	if err := ensureMCPConfig(testCmd(&bytes.Buffer{}), cfgHook.OpenCodeMajorV2); err != nil {
		t.Fatalf("first run: %v", err)
	}
	parsed := readMCP(t, configPath(home))
	parsed["mcp"].(map[string]interface{})["ctx"] = map[string]interface{}{
		"type": "local", "command": []string{"/old/ctx"}, "enabled": true,
	}
	writeConfig(t, configPath(home), parsed)

	var buf bytes.Buffer
	if err := ensureMCPConfig(testCmd(&buf), cfgHook.OpenCodeMajorV2); err != nil {
		t.Fatalf("second run: %v", err)
	}
	mcp := readMCP(t, configPath(home))["mcp"].(map[string]interface{})
	if _, has := mcp["ctx"]; has {
		t.Fatal("legacy mcp.ctx entry was not removed")
	}
	if strings.Contains(buf.String(), "skipped") {
		t.Fatalf("cleanup run reported skipped: %q", buf.String())
	}
}

// TestEnsureMCPConfig_V1RemovesNativeEntry covers going back to
// OpenCode 1: ctx's native entry goes, the empty container goes with
// it (OpenCode 1 would read it as a server named "servers"), and a
// second run is a no-op.
func TestEnsureMCPConfig_V1RemovesNativeEntry(t *testing.T) {
	home := setOpenCodeHome(t)
	if err := ensureMCPConfig(testCmd(&bytes.Buffer{}), cfgHook.OpenCodeMajorV2); err != nil {
		t.Fatalf("v2 run: %v", err)
	}
	if err := ensureMCPConfig(testCmd(&bytes.Buffer{}), cfgHook.OpenCodeMajorV1); err != nil {
		t.Fatalf("v1 run: %v", err)
	}
	mcp := readMCP(t, configPath(home))["mcp"].(map[string]interface{})
	if _, has := mcp["servers"]; has {
		t.Fatalf("empty mcp.servers container was left behind: %v", mcp)
	}
	ctx, _ := mcp["ctx"].(map[string]interface{})
	if ctx == nil || ctx["enabled"] != true {
		t.Fatalf("legacy mcp.ctx entry was not written: %v", mcp)
	}

	var buf bytes.Buffer
	if err := ensureMCPConfig(testCmd(&buf), cfgHook.OpenCodeMajorV1); err != nil {
		t.Fatalf("second v1 run: %v", err)
	}
	if !strings.Contains(buf.String(), "skipped") {
		t.Fatalf("expected skipped output, got %q", buf.String())
	}
}

// TestEnsureMCPConfig_V1KeepsOtherNativeServers covers the same
// downgrade when the user has native servers of their own: only
// ctx's entry is removed.
func TestEnsureMCPConfig_V1KeepsOtherNativeServers(t *testing.T) {
	home := setOpenCodeHome(t)
	seed := `{"mcp": {"servers": {
  "ctx": {"type": "local", "command": ["/old/ctx"], "disabled": false},
  "github": {"type": "remote", "url": "https://example.invalid/mcp"}
}}}`
	if err := os.WriteFile(configPath(home), []byte(seed), 0o600); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if err := ensureMCPConfig(testCmd(&bytes.Buffer{}), cfgHook.OpenCodeMajorV1); err != nil {
		t.Fatalf("ensureMCPConfig: %v", err)
	}
	servers := v2Servers(t, readMCP(t, configPath(home)))
	if _, has := servers["ctx"]; has {
		t.Fatal("native mcp.servers.ctx entry was not removed")
	}
	wantGitHub := map[string]interface{}{
		"type": "remote", "url": "https://example.invalid/mcp",
	}
	if !reflect.DeepEqual(servers["github"], wantGitHub) {
		t.Fatalf("user's native server changed: %v", servers["github"])
	}
}

// TestEnsureMCPConfig_V1LeavesServerNamedServers covers a legacy
// server the user named "servers": it carries a type, so it is a
// server, not OpenCode 2's container, and stays untouched.
func TestEnsureMCPConfig_V1LeavesServerNamedServers(t *testing.T) {
	home := setOpenCodeHome(t)
	seed := `{"mcp": {"servers": ` +
		`{"type": "local", "command": ["x"], "enabled": true, "ctx": 1}}}`
	if err := os.WriteFile(configPath(home), []byte(seed), 0o600); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if err := ensureMCPConfig(testCmd(&bytes.Buffer{}), cfgHook.OpenCodeMajorV1); err != nil {
		t.Fatalf("ensureMCPConfig: %v", err)
	}
	mcp := readMCP(t, configPath(home))["mcp"].(map[string]interface{})
	want := map[string]interface{}{
		"type": "local", "command": []interface{}{"x"},
		"enabled": true, "ctx": float64(1),
	}
	if !reflect.DeepEqual(mcp["servers"], want) {
		t.Fatalf("legacy server named servers changed: %v", mcp["servers"])
	}
}

func writeConfig(t *testing.T, path string, config map[string]interface{}) {
	t.Helper()
	data, err := json.Marshal(config)
	if err != nil {
		t.Fatalf("marshal config: %v", err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
}

// TestDeploy_V2Override drives Deploy end to end with the override,
// so it stays hermetic whether or not OpenCode is installed.
func TestDeploy_V2Override(t *testing.T) {
	withTempProjectDir(t)
	home := setOpenCodeHome(t)
	t.Setenv(cfgHook.EnvOpenCodeMajor, "2")
	stubProbe(t, "1.18.18", nil)

	var buf bytes.Buffer
	if err := Deploy(testCmd(&buf)); err != nil {
		t.Fatalf("Deploy: %v", err)
	}
	if !strings.Contains(buf.String(), cfgHook.EnvOpenCodeMajor) {
		t.Fatalf("output does not report the override: %q", buf.String())
	}
	assertDeployedPlugin(t, asset.DirIntegrationsOpenCodePluginV2)
	if _, has := v2Servers(t, readMCP(t, configPath(home)))["ctx"]; !has {
		t.Fatal("Deploy did not write the v2 MCP entry")
	}
}

func TestDeploy_RejectsUnsupportedOverride(t *testing.T) {
	withTempProjectDir(t)
	setOpenCodeHome(t)
	t.Setenv(cfgHook.EnvOpenCodeMajor, "9")
	if err := Deploy(testCmd(&bytes.Buffer{})); err == nil {
		t.Fatal("expected an error for an unsupported override")
	}
	if _, err := os.Stat(filepath.Join(".opencode", "plugins", "ctx.ts")); err == nil {
		t.Fatal("a rejected override must not deploy anything")
	}
}
