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
	"runtime"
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
		{"preview stamp", "0.0.0-beta-17404\n", 0, false},
		{"prefixed preview stamp", "opencode v0.0.0-dev-202611301200\n", 0, false},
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
			resolution{deploy: 2, installed: 2, source: sourceDetected}, false},
		{"detects opencode 1", "", "1.18.18", nil,
			resolution{deploy: 1, installed: 1, source: sourceDetected}, false},
		{"future major deploys v2", "", "opencode v3.1.0", nil,
			resolution{deploy: 2, installed: 3, source: sourceDetected}, false},
		{"not on PATH", "", "", notFound,
			resolution{deploy: 1, source: sourceAssumed, probeErr: notFound}, false},
		{"version printed before an error", "", "opencode v2.4.3\n", notFound,
			resolution{deploy: 2, installed: 2, source: sourceDetected}, false},
		{"preview build", "", "0.0.0-beta-17404", nil,
			resolution{deploy: 1, source: sourceAssumed}, false},
		{"unparseable output", "", "dev build", nil,
			resolution{deploy: 1, source: sourceAssumed}, false},
		{"override wins over probe", "2", "1.18.18", nil,
			resolution{deploy: 2, source: sourceOverride}, false},
		{"override trims space", " 1 ", "opencode v2.4.3", nil,
			resolution{deploy: 1, source: sourceOverride}, false},
		{"empty override is unset", "  ", "opencode v2.4.3", nil,
			resolution{deploy: 2, installed: 2, source: sourceDetected}, false},
		{"unsupported override", "3", "opencode v2.4.3", nil,
			resolution{}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			withTempProjectDir(t)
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
	withTempProjectDir(t)
	setOpenCodeHome(t)
	t.Setenv(cfgHook.EnvOpenCodeMajor, "")
	if err := deployPlugin(testCmd(&bytes.Buffer{}), cfgHook.OpenCodeMajorV2); err != nil {
		t.Fatalf("seed v2 plugin: %v", err)
	}
	notFound := errors.New("not found")
	stubProbe(t, "", notFound)

	got, err := resolveMajor()
	if err != nil {
		t.Fatalf("resolveMajor: %v", err)
	}
	want := resolution{deploy: cfgHook.OpenCodeMajorV2, source: sourceKept}
	withCause := want
	withCause.probeErr = notFound
	if got != withCause {
		t.Fatalf("resolveMajor() = %+v, want %+v", got, withCause)
	}

	// A preview build names no major, so the deployed plugin decides.
	stubProbe(t, "0.0.0-beta-17404", nil)
	got, err = resolveMajor()
	if err != nil {
		t.Fatalf("resolveMajor: %v", err)
	}
	if got != want {
		t.Fatalf("preview build: resolveMajor() = %+v, want %+v", got, want)
	}

	// Detection still outranks the kept generation.
	stubProbe(t, "1.18.18", nil)
	got, err = resolveMajor()
	if err != nil {
		t.Fatalf("resolveMajor: %v", err)
	}
	if got.deploy != cfgHook.OpenCodeMajorV1 || got.source != sourceDetected {
		t.Fatalf("detected 1.x must win over a kept v2 plugin, got %+v", got)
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
			"not detected: keeping the OpenCode 2 plugin already deployed",
			asset.DirIntegrationsOpenCodePluginV2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			withTempProjectDir(t)
			setOpenCodeHome(t)
			t.Setenv(cfgHook.EnvOpenCodeMajor, "")
			if tc.seedV2 {
				seed := testCmd(&bytes.Buffer{})
				if err := deployPlugin(seed, cfgHook.OpenCodeMajorV2); err != nil {
					t.Fatalf("seed v2 plugin: %v", err)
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
			// A fallback after a failed probe says why the probe
			// failed; a detection never prints that line.
			const probeLine = "opencode --version gave no version: not found"
			if got := strings.Contains(buf.String(), probeLine); got != (tc.probeErr != nil) {
				t.Fatalf("probe-failure line present = %v, want %v:\n%s",
					got, tc.probeErr != nil, buf.String())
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
	if strings.Contains(v1Src, cfgHook.OpenCodeV2PluginImport) {
		t.Error("v1 plugin must not import the v2 SDK")
	}
	for _, want := range []string{
		cfgHook.OpenCodeV2PluginImport, `id: "ctx"`, "setup(ctx)",
	} {
		if !strings.Contains(v2Src, want) {
			t.Errorf("v2 plugin missing %s", want)
		}
	}
	if strings.Contains(v2Src, "@opencode-ai/plugin") {
		t.Error("v2 plugin must not import the v1 SDK")
	}
}

// TestEmbeddedPluginBinary pins how the OpenCode 2 plugin finds ctx:
// by the absolute path of the ctx MCP entry, read through an MCP
// transform, and never by bare name. It pins the source text only;
// the lookup's behavior is verified live. A bare name resolves in the
// background service's stale PATH, and on Windows in the project
// root first (specs/opencode-v2-ctx-binary.md).
func TestEmbeddedPluginBinary(t *testing.T) {
	v2, v2Err := agent.OpenCodePlugin(asset.DirIntegrationsOpenCodePluginV2)
	if v2Err != nil {
		t.Fatalf("read v2 plugin: %v", v2Err)
	}
	src := string(v2[cfgHook.FileIndexTs])
	// Whitespace is dropped so the checks do not depend on how a
	// call is wrapped.
	dense := strings.Join(strings.Fields(src), "")
	for _, want := range []string{
		"ctx.mcp.transform(", // reads the ctx MCP entry
		"execFile(bin,",      // runs the looked-up path
		"isAbsolute(bin)",    // entry path must be absolute
		"isAbsolute(entry)",  // relative PATH entries are skipped
	} {
		if !strings.Contains(dense, want) {
			t.Errorf("v2 plugin missing %s", want)
		}
	}
	if strings.Contains(dense, `execFile("ctx"`) {
		t.Error("v2 plugin must not run ctx by bare name")
	}
}

// TestEmbeddedPluginBinary_V1 pins the same rule for the OpenCode 1
// plugin, which runs ctx through BunShell: every command starts with
// the path found on PATH, never with the bare name.
func TestEmbeddedPluginBinary_V1(t *testing.T) {
	v1, v1Err := agent.OpenCodePlugin(asset.DirIntegrationsOpenCodePlugin)
	if v1Err != nil {
		t.Fatalf("read v1 plugin: %v", v1Err)
	}
	src := string(v1[cfgHook.FileIndexTs])
	// Whitespace is dropped, as in TestEmbeddedPluginBinary, so the
	// checks do not depend on spacing inside a command.
	dense := strings.Join(strings.Fields(src), "")
	for _, want := range []string{
		"$`${bin}${args}`",           // runs the looked-up path
		"$`${bin}${args}</dev/null`", // hook calls, stdin closed
		"isAbsolute(entry)",          // relative PATH entries are skipped
	} {
		if !strings.Contains(dense, want) {
			t.Errorf("v1 plugin missing %s", want)
		}
	}
	if strings.Contains(dense, "$`ctx") {
		t.Error("v1 plugin must not run ctx by bare name")
	}
}

// TestEmbeddedPluginCompaction pins how each plugin keeps the ctx
// context pointer across compaction. OpenCode 1 can only re-add it
// on every compaction, and adds the agent packet next to it.
// OpenCode 2 stores it once as a session instruction entry, so a
// compaction hook there would spend a ctx call and prompt tokens on
// every compaction for nothing.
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
	// The session.created branch runs both calls too, so look only at
	// the source from the compaction hook on.
	_, v1Hook, found := strings.Cut(
		v1Src, `"experimental.session.compacting"`,
	)
	if !found {
		t.Error("v1 plugin must hook experimental.session.compacting")
	}
	for _, want := range []string{
		`callCtx(["system", "bootstrap"])`,
		`callCtx(["agent", "--budget", "4000"])`,
	} {
		if found && !strings.Contains(v1Hook, want) {
			t.Errorf("v1 compaction hook missing %s", want)
		}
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

// TestEmbeddedPluginShellExitCode pins that the v2 plugin gates
// post-commit through shellExitCode. Runtime behavior and precedence
// across OpenCode 2.2.x (output.exit), 2.3.0+ (output.exitCode), and
// metadata.exit are verified in
// tools/typecheck/opencode-v2/shell_exit_code.test.mjs (issue #216).
func TestEmbeddedPluginShellExitCode(t *testing.T) {
	v2, v2Err := agent.OpenCodePlugin(asset.DirIntegrationsOpenCodePluginV2)
	if v2Err != nil {
		t.Fatalf("read v2 plugin: %v", v2Err)
	}
	v2Src := string(v2[cfgHook.FileIndexTs])
	for _, want := range []string{
		"function shellExitCode(",
		"shellExitCode(event.result) === 0",
	} {
		if !strings.Contains(v2Src, want) {
			t.Errorf("v2 plugin missing %s", want)
		}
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

// TestEnsureMCPConfig_NeverCreatesNativeContainer pins the shape both
// OpenCode generations can read. OpenCode 1 before 1.18.24 rejects the
// whole config ("Configuration is invalid") when mcp.servers exists,
// and both generations share this file.
func TestEnsureMCPConfig_NeverCreatesNativeContainer(t *testing.T) {
	home := setOpenCodeHome(t)
	if err := ensureMCPConfig(testCmd(&bytes.Buffer{})); err != nil {
		t.Fatalf("ensureMCPConfig: %v", err)
	}
	mcp := readMCP(t, configPath(home))["mcp"].(map[string]interface{})
	ctx, _ := mcp["ctx"].(map[string]interface{})
	if ctx == nil || ctx["type"] != "local" || ctx["enabled"] != true {
		t.Fatalf("mcp.ctx = %v, want type local, enabled true", mcp["ctx"])
	}
	if _, has := mcp["servers"]; has {
		t.Fatalf("mcp.servers was created: %v", mcp)
	}
}

// TestEnsureMCPConfig_RemovesDuplicateNativeEntry covers a config that
// already has OpenCode 2's container with a ctx entry in it. mcp.ctx
// serves both generations, and a second ctx entry beside it makes
// OpenCode 2 report a conflict when the two differ and OpenCode
// 1.18.24+ log one on every load even when they agree. So the native
// ctx entry is removed and setup says so. The user's other servers,
// in either shape, are untouched.
func TestEnsureMCPConfig_RemovesDuplicateNativeEntry(t *testing.T) {
	home := setOpenCodeHome(t)
	seed := `{
  "theme": "dark",
  "mcp": {
    "legacy-user": {"type": "local", "command": ["x"], "enabled": true},
    "servers": {
      "ctx": {"type": "local", "command": ["/old/ctx"], "disabled": false},
      "github": {"type": "remote", "url": "https://example.invalid/mcp"}
    }
  }
}`
	if err := os.WriteFile(configPath(home), []byte(seed), 0o600); err != nil {
		t.Fatalf("seed: %v", err)
	}
	var first bytes.Buffer
	if err := ensureMCPConfig(testCmd(&first)); err != nil {
		t.Fatalf("ensureMCPConfig: %v", err)
	}
	if !strings.Contains(first.String(), "removed the duplicate mcp.servers.ctx") {
		t.Fatalf("removal was not reported:\n%s", first.String())
	}
	parsed := readMCP(t, configPath(home))
	mcp := parsed["mcp"].(map[string]interface{})
	legacy, _ := mcp["ctx"].(map[string]interface{})
	if legacy == nil || legacy["enabled"] != true {
		t.Fatalf("mcp.ctx was not written: %v", mcp["ctx"])
	}
	servers := v2Servers(t, parsed)
	if _, has := servers["ctx"]; has {
		t.Fatalf("native ctx entry was kept: %v", servers["ctx"])
	}
	wantGitHub := map[string]interface{}{
		"type": "remote", "url": "https://example.invalid/mcp",
	}
	if !reflect.DeepEqual(servers["github"], wantGitHub) {
		t.Fatalf("user's native server changed: %v", servers["github"])
	}
	wantLegacy := map[string]interface{}{
		"type": "local", "command": []interface{}{"x"}, "enabled": true,
	}
	if !reflect.DeepEqual(mcp["legacy-user"], wantLegacy) {
		t.Fatalf("user's legacy server changed: %v", mcp["legacy-user"])
	}
	if parsed["theme"] != "dark" {
		t.Fatal("unrelated top-level key was not preserved")
	}

	var second bytes.Buffer
	if err := ensureMCPConfig(testCmd(&second)); err != nil {
		t.Fatalf("second run: %v", err)
	}
	if !strings.Contains(second.String(), "skipped") {
		t.Fatalf("expected skipped output, got %q", second.String())
	}
}

// TestEnsureMCPConfig_RemovesEmptiedNativeContainer covers a container
// whose only entry was ctx's: left behind empty, mcp.servers would
// still make OpenCode 1 before 1.18.24 reject the config, so it goes
// with the entry. A current mcp.ctx beside it still counts as a
// change, because the file must be rewritten.
func TestEnsureMCPConfig_RemovesEmptiedNativeContainer(t *testing.T) {
	home := setOpenCodeHome(t)
	if err := ensureMCPConfig(testCmd(&bytes.Buffer{})); err != nil {
		t.Fatalf("seed run: %v", err)
	}
	parsed := readMCP(t, configPath(home))
	mcp := parsed["mcp"].(map[string]interface{})
	mcp["servers"] = map[string]interface{}{
		"ctx": map[string]interface{}{
			"type": "local", "command": []string{"/old/ctx"}, "disabled": false,
		},
	}
	seed, marshalErr := json.Marshal(parsed)
	if marshalErr != nil {
		t.Fatalf("marshal seed: %v", marshalErr)
	}
	if err := os.WriteFile(configPath(home), seed, 0o600); err != nil {
		t.Fatalf("seed: %v", err)
	}

	var buf bytes.Buffer
	if err := ensureMCPConfig(testCmd(&buf)); err != nil {
		t.Fatalf("ensureMCPConfig: %v", err)
	}
	if !strings.Contains(buf.String(), "removed the duplicate mcp.servers.ctx") {
		t.Fatalf("removal was not reported:\n%s", buf.String())
	}
	after := readMCP(t, configPath(home))["mcp"].(map[string]interface{})
	if _, has := after["servers"]; has {
		t.Fatalf("emptied mcp.servers was kept: %v", after)
	}
	if _, has := after["ctx"]; !has {
		t.Fatalf("mcp.ctx was lost: %v", after)
	}
}

// TestEnsureMCPConfig_LeavesServerNamedServers covers a legacy server
// the user named "servers": it carries a type, so it is a server, not
// OpenCode 2's container, and nothing is written into it.
func TestEnsureMCPConfig_LeavesServerNamedServers(t *testing.T) {
	home := setOpenCodeHome(t)
	seed := `{"mcp": {"servers": ` +
		`{"type": "local", "command": ["x"], "enabled": true, "ctx": 1}}}`
	if err := os.WriteFile(configPath(home), []byte(seed), 0o600); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if err := ensureMCPConfig(testCmd(&bytes.Buffer{})); err != nil {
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
	if _, has := mcp["ctx"]; !has {
		t.Fatal("mcp.ctx was not written")
	}
}

// TestEnsureMCPConfig_KeepsFileMode covers a config the user made
// private because it holds tokens: the rewrite must not widen it.
func TestEnsureMCPConfig_KeepsFileMode(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permission bits")
	}
	home := setOpenCodeHome(t)
	if err := os.WriteFile(configPath(home), []byte(`{}`), 0o600); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if err := ensureMCPConfig(testCmd(&bytes.Buffer{})); err != nil {
		t.Fatalf("ensureMCPConfig: %v", err)
	}
	info, err := os.Stat(configPath(home))
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Fatalf("config mode = %o, want 600", got)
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
	mcp, _ := readMCP(t, configPath(home))["mcp"].(map[string]interface{})
	if _, has := mcp["ctx"]; !has {
		t.Fatal("Deploy did not write the MCP entry")
	}
	if _, has := mcp["servers"]; has {
		t.Fatal("Deploy created mcp.servers, which older OpenCode 1 rejects")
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
