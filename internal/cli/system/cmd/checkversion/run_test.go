//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package checkversion

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/assets/read/lookup"
	coreSession "github.com/ActiveMemory/ctx/internal/cli/system/core/session"
	cfgAgy "github.com/ActiveMemory/ctx/internal/config/agy"
	cfgAsset "github.com/ActiveMemory/ctx/internal/config/asset"
	cfgCtx "github.com/ActiveMemory/ctx/internal/config/ctx"
	"github.com/ActiveMemory/ctx/internal/config/dir"
	cFlag "github.com/ActiveMemory/ctx/internal/config/flag"
	"github.com/ActiveMemory/ctx/internal/config/hook"
	"github.com/ActiveMemory/ctx/internal/rc"
	writeSetup "github.com/ActiveMemory/ctx/internal/write/setup"
)

func TestMain(m *testing.M) {
	lookup.Init()
	os.Exit(m.Run())
}

// writePlugin creates an installed plugin folder whose plugin.json
// records ver, and returns the folder.
func writePlugin(t *testing.T, ver string) string {
	t.Helper()
	root := t.TempDir()
	manifest := `{"name":"ctx","version":"` + ver + `"}`
	p := filepath.Join(root, cfgAsset.FilePluginJSON)
	if err := os.WriteFile(p, []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}
	return root
}

// runAgy runs the hook as an Antigravity hook in a fresh initialized
// workspace, with PLUGIN_ROOT set to pluginRoot, and returns the
// injectSteps messages it printed (none when stdout stays empty).
func runAgy(t *testing.T, binaryVer, pluginRoot string) []string {
	t.Helper()
	ws := t.TempDir()
	ctxDir := filepath.Join(ws, dir.Context)
	if err := os.MkdirAll(ctxDir, 0o750); err != nil {
		t.Fatal(err)
	}
	for _, f := range cfgCtx.FilesRequired {
		p := filepath.Join(ctxDir, f)
		if err := os.WriteFile(p, []byte("# "+f+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv(cfgAgy.EnvPluginRoot, pluginRoot)
	t.Chdir(ws)
	rc.Reset()
	t.Cleanup(func() {
		rc.Reset()
		coreSession.SetAgyMode(false, "", "", "")
	})

	stdin, err := os.CreateTemp(t.TempDir(), "stdin-*.json")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = stdin.Close() }()
	payload := `{"conversationId":"sess-cv",` +
		`"hookEventName":"PreInvocation","workspacePaths":["` +
		filepath.ToSlash(ws) + `"]}`
	if _, err := stdin.WriteString(payload); err != nil {
		t.Fatal(err)
	}
	if _, err := stdin.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}

	cmd := &cobra.Command{Version: binaryVer}
	cmd.Flags().String(cFlag.Caller, hook.ToolAgy, "")
	var buf bytes.Buffer
	cmd.SetOut(&buf)
	if err := Run(cmd, stdin); err != nil {
		t.Fatalf("Run: %v", err)
	}
	writeSetup.AgyRespond(cmd, nil)

	out := strings.TrimSpace(buf.String())
	if out == "" {
		return nil
	}
	var resp struct {
		InjectSteps []struct {
			SystemMessage struct {
				SystemMessage string `json:"systemMessage"`
			} `json:"systemMessage"`
		} `json:"injectSteps"`
	}
	if err := json.Unmarshal([]byte(out), &resp); err != nil {
		t.Fatalf("stdout %q is not Antigravity hook JSON: %v", out, err)
	}
	msgs := make([]string, 0, len(resp.InjectSteps))
	for _, s := range resp.InjectSteps {
		msgs = append(msgs, s.SystemMessage.SystemMessage)
	}
	return msgs
}

func TestRun_AgyComparesInstalledPlugin(t *testing.T) {
	msgs := runAgy(t, "0.9.0", writePlugin(t, "0.7.4"))
	if len(msgs) == 0 {
		t.Fatal("no injectSteps for a 0.9.0 binary and a 0.7.4 plugin")
	}
	for _, want := range []string{
		"v0.9.0", "v0.7.4", "ctx setup agy --plugin --write",
	} {
		if !strings.Contains(msgs[0], want) {
			t.Errorf("message %q lacks %q", msgs[0], want)
		}
	}
}

func TestRun_AgySilentWhenVersionsMatch(t *testing.T) {
	if msgs := runAgy(t, "0.9.0", writePlugin(t, "0.9.3")); len(msgs) != 0 {
		t.Fatalf("unexpected injectSteps %q", msgs)
	}
}

func TestRun_AgySilentWithoutPluginRoot(t *testing.T) {
	if msgs := runAgy(t, "0.9.0", ""); len(msgs) != 0 {
		t.Fatalf("unexpected injectSteps %q", msgs)
	}
}
