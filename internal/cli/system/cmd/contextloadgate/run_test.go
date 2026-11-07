//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package contextloadgate

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	"github.com/ActiveMemory/ctx/internal/assets/read/lookup"
	coreSession "github.com/ActiveMemory/ctx/internal/cli/system/core/session"
	cfgAgy "github.com/ActiveMemory/ctx/internal/config/agy"
	cfgAsset "github.com/ActiveMemory/ctx/internal/config/asset"
	"github.com/ActiveMemory/ctx/internal/config/ctx"
	"github.com/ActiveMemory/ctx/internal/config/dir"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	"github.com/ActiveMemory/ctx/internal/config/file"
	cFlag "github.com/ActiveMemory/ctx/internal/config/flag"
	"github.com/ActiveMemory/ctx/internal/config/hook"
	"github.com/ActiveMemory/ctx/internal/config/loadgate"
	cfgSetup "github.com/ActiveMemory/ctx/internal/config/setup"
	"github.com/ActiveMemory/ctx/internal/config/stats"
	"github.com/ActiveMemory/ctx/internal/rc"
	writeSetup "github.com/ActiveMemory/ctx/internal/write/setup"
)

func TestMain(m *testing.M) {
	lookup.Init()
	os.Exit(m.Run())
}

// writeProject makes project a ctx project and returns its .context
// directory.
func writeProject(t *testing.T, project string) string {
	t.Helper()
	ctxDir := filepath.Join(project, dir.Context)
	if mkErr := os.MkdirAll(ctxDir, 0o750); mkErr != nil {
		t.Fatalf("MkdirAll: %v", mkErr)
	}
	for _, f := range ctx.FilesRequired {
		writeFile(t, filepath.Join(ctxDir, f), "# "+f+"\n")
	}
	return ctxDir
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if mkErr := os.MkdirAll(filepath.Dir(path), 0o750); mkErr != nil {
		t.Fatalf("MkdirAll(%s): %v", path, mkErr)
	}
	if wErr := os.WriteFile(path, []byte(content), 0o600); wErr != nil {
		t.Fatalf("WriteFile(%s): %v", path, wErr)
	}
}

// runAgyGate runs the gate the way the Antigravity manifest does:
// --caller agy, started outside the project, with the workspace only
// in the payload. It returns the systemMessage of each injected step.
func runAgyGate(t *testing.T, project, sessionID string) []string {
	t.Helper()
	t.Cleanup(rc.Reset)
	t.Cleanup(func() { coreSession.SetAgyMode(false, "", "", "") })
	t.Chdir(t.TempDir())
	rc.Reset()
	ws, wsErr := json.Marshal(project)
	if wsErr != nil {
		t.Fatalf("Marshal: %v", wsErr)
	}
	stdinPath := filepath.Join(t.TempDir(), "stdin.json")
	writeFile(t, stdinPath, `{"conversationId":"`+sessionID+
		`","cwd":`+string(ws)+`,"hookEventName":"SessionStart"}`)
	stdin, openErr := os.Open(stdinPath)
	if openErr != nil {
		t.Fatalf("Open: %v", openErr)
	}
	t.Cleanup(func() { _ = stdin.Close() })

	cmd := &cobra.Command{}
	cmd.Flags().String(cFlag.Caller, hook.ToolAgy, "")
	var buf bytes.Buffer
	cmd.SetOut(&buf)
	if err := Run(cmd, stdin); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if !coreSession.Agy() {
		t.Fatal("--caller agy did not select the Antigravity protocol")
	}
	writeSetup.AgyRespond(cmd, nil)
	var resp struct {
		InjectSteps []struct {
			SystemMessage struct {
				SystemMessage string `json:"systemMessage"`
			} `json:"systemMessage"`
		} `json:"injectSteps"`
	}
	out := strings.TrimSpace(buf.String())
	if jsonErr := json.Unmarshal([]byte(out), &resp); jsonErr != nil {
		t.Fatalf("output %q is not one JSON object: %v", out, jsonErr)
	}
	steps := make([]string, 0, len(resp.InjectSteps))
	for _, s := range resp.InjectSteps {
		steps = append(steps, s.SystemMessage.SystemMessage)
	}
	return steps
}

// TestRun_AgyCallerAnchorsAndInjects checks that the gate enters agy
// mode, moves into the project, injects its context as one
// Antigravity step, and marks the session loaded.
func TestRun_AgyCallerAnchorsAndInjects(t *testing.T) {
	project := t.TempDir()
	ctxDir := writeProject(t, project)
	const sessionID = "sess-gate"

	steps := runAgyGate(t, project, sessionID)
	if len(steps) != 1 || !strings.Contains(steps[0], ctx.Constitution) {
		t.Errorf("steps %q, want one step holding %s",
			steps, ctx.Constitution)
	}
	marker := filepath.Join(ctxDir, dir.State,
		loadgate.PrefixCtxLoaded+sessionID)
	if _, statErr := os.Stat(marker); statErr != nil {
		t.Errorf("session marker not written in the project: %v", statErr)
	}
}

// TestRun_AgyPacketCarriesSteeringAndIsCounted checks the `ctx agent`
// packet the gate prepends in Antigravity mode: it carries
// `inclusion: always` steering, like `ctx agent`, its budget stays at
// the default whatever token_budget says, and its tokens count toward
// the injection_token_warn total and breakdown.
func TestRun_AgyPacketCarriesSteeringAndIsCounted(t *testing.T) {
	project := t.TempDir()
	ctxDir := writeProject(t, project)
	const marker = "steering-probe-marker"
	const userBudget = "123456"
	writeFile(t, filepath.Join(ctxDir, dir.Steering, "probe.md"),
		"---\nname: probe\ninclusion: always\n---\n"+marker+"\n")
	writeFile(t, filepath.Join(project, file.CtxRC),
		"injection_token_warn: 1\ntoken_budget: "+userBudget+"\n")

	steps := runAgyGate(t, project, "sess-gate-packet")
	if len(steps) != 1 || !strings.Contains(steps[0], marker) {
		t.Fatalf("always-steering body missing from the packet: %q",
			steps)
	}
	if strings.Contains(steps[0], userBudget) ||
		!strings.Contains(steps[0], strconv.Itoa(rc.DefaultTokenBudget)) {
		t.Errorf("packet budget is not pinned to %d: %q",
			rc.DefaultTokenBudget, steps[0])
	}
	flag, readErr := os.ReadFile(filepath.Join(
		ctxDir, dir.State, stats.ContextSizeInjectionOversizeFlag,
	))
	if readErr != nil {
		t.Fatalf("oversize flag not written: %v", readErr)
	}
	if !strings.Contains(string(flag), loadgate.AgentPacketEntry) {
		t.Errorf("oversize breakdown does not count the packet:\n%s", flag)
	}
}

// TestRun_AgyWarnsWhenBothRoutesActive checks that the gate adds a
// warning step when the enabled ctx plugin and the project-local
// hooks both run every ctx hook, and stays quiet with the plugin
// alone.
func TestRun_AgyWarnsWhenBothRoutesActive(t *testing.T) {
	cfgDir := t.TempDir()
	t.Setenv(cfgAgy.EnvConfigDir, cfgDir)
	writeFile(t, filepath.Join(cfgDir, cfgAgy.DirPlugins,
		cfgAgy.PluginName, cfgAsset.FilePluginJSON), `{"name":"ctx"}`)
	warning := desc.Text(text.DescKeyHookAgyBothRoutes)

	tests := []struct {
		name string
		warn bool
	}{
		{"plugin only", false},
		{"plugin and project hooks", true},
	}
	for i, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			project := t.TempDir()
			writeProject(t, project)
			want := 1
			if tt.warn {
				want = 2
				writeFile(t, filepath.Join(project, cfgSetup.HooksPathAgy),
					`{"ctx":{}}`)
			}
			steps := runAgyGate(t, project, "sess-routes-"+strconv.Itoa(i))
			if len(steps) != want || (tt.warn && steps[1] != warning) {
				t.Errorf("steps %q, want %d (warning %v)", steps, want, tt.warn)
			}
		})
	}
}
