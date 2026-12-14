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
	"time"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/assets/read/claude"
	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	"github.com/ActiveMemory/ctx/internal/assets/read/lookup"
	coreSession "github.com/ActiveMemory/ctx/internal/cli/system/core/session"
	cfgAgy "github.com/ActiveMemory/ctx/internal/config/agy"
	cfgAsset "github.com/ActiveMemory/ctx/internal/config/asset"
	cfgCrypto "github.com/ActiveMemory/ctx/internal/config/crypto"
	cfgCtx "github.com/ActiveMemory/ctx/internal/config/ctx"
	"github.com/ActiveMemory/ctx/internal/config/dir"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	"github.com/ActiveMemory/ctx/internal/config/env"
	cFlag "github.com/ActiveMemory/ctx/internal/config/flag"
	"github.com/ActiveMemory/ctx/internal/config/hook"
	"github.com/ActiveMemory/ctx/internal/config/version"
	"github.com/ActiveMemory/ctx/internal/rc"
	writeSetup "github.com/ActiveMemory/ctx/internal/write/setup"
)

// keyAgeOld is a key age past the default 90-day rotation threshold.
const keyAgeOld = 100 * 24 * time.Hour

// keyAgeFresh is a key age within the default rotation threshold.
const keyAgeFresh = 10 * 24 * time.Hour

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

// setupWorkspace creates an initialized workspace, changes into it
// and points HOME and USERPROFILE at a fresh temp home. A positive
// keyAge writes the global encryption key (~/.ctx/.ctx.key) there,
// last modified keyAge ago. Returns the workspace.
func setupWorkspace(t *testing.T, keyAge time.Duration) string {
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

	home := t.TempDir()
	t.Setenv(env.Home, home)
	t.Setenv("USERPROFILE", home)
	if keyAge > 0 {
		keyDir := filepath.Join(home, dir.CtxData)
		if err := os.MkdirAll(keyDir, 0o700); err != nil {
			t.Fatal(err)
		}
		key := filepath.Join(keyDir, cfgCrypto.ContextKey)
		if err := os.WriteFile(key, []byte("key"), 0o600); err != nil {
			t.Fatal(err)
		}
		mtime := time.Now().Add(-keyAge)
		if err := os.Chtimes(key, mtime, mtime); err != nil {
			t.Fatal(err)
		}
	}

	t.Chdir(ws)
	rc.Reset()
	t.Cleanup(func() {
		rc.Reset()
		coreSession.SetAgyMode(false, "", "", "")
	})
	return ws
}

// hookStdin returns a file holding payload, positioned at its start.
func hookStdin(t *testing.T, payload string) *os.File {
	t.Helper()
	stdin, err := os.CreateTemp(t.TempDir(), "stdin-*.json")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = stdin.Close() })
	if _, err := stdin.WriteString(payload); err != nil {
		t.Fatal(err)
	}
	if _, err := stdin.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	return stdin
}

// runClaude runs the hook as a Claude Code hook of a binary at
// binaryVer in the current workspace and returns what it printed.
func runClaude(t *testing.T, binaryVer string) string {
	t.Helper()
	cmd := &cobra.Command{Version: binaryVer}
	var buf bytes.Buffer
	cmd.SetOut(&buf)
	stdin := hookStdin(t, `{"session_id":"sess-cv"}`)
	if err := Run(cmd, stdin); err != nil {
		t.Fatalf("Run: %v", err)
	}
	return buf.String()
}

// runAgy runs the hook as an Antigravity hook in workspace ws, with
// PLUGIN_ROOT set to pluginRoot, and returns the injectSteps messages
// it printed (none when stdout stays empty).
func runAgy(t *testing.T, ws, binaryVer, pluginRoot string) []string {
	t.Helper()
	t.Setenv(cfgAgy.EnvPluginRoot, pluginRoot)
	payload := `{"conversationId":"sess-cv",` +
		`"hookEventName":"PreInvocation","workspacePaths":["` +
		filepath.ToSlash(ws) + `"]}`
	stdin := hookStdin(t, payload)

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

// embeddedVersion returns the version of the embedded plugin.json,
// which the hook compares with outside Antigravity mode.
func embeddedVersion(t *testing.T) string {
	t.Helper()
	ver, err := claude.PluginVersion()
	if err != nil {
		t.Fatal(err)
	}
	return ver
}

func TestRun_AgyComparesInstalledPlugin(t *testing.T) {
	ws := setupWorkspace(t, 0)
	msgs := runAgy(t, ws, "0.9.0", writePlugin(t, "0.7.4"))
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
	ws := setupWorkspace(t, 0)
	msgs := runAgy(t, ws, "0.9.0", writePlugin(t, "0.9.3"))
	if len(msgs) != 0 {
		t.Fatalf("unexpected injectSteps %q", msgs)
	}
}

func TestRun_AgySilentWithoutPluginRoot(t *testing.T) {
	ws := setupWorkspace(t, 0)
	if msgs := runAgy(t, ws, "0.9.0", ""); len(msgs) != 0 {
		t.Fatalf("unexpected injectSteps %q", msgs)
	}
}

func TestRun_KeyAgeNudgeWithMatchingVersions(t *testing.T) {
	setupWorkspace(t, keyAgeOld)
	out := runClaude(t, embeddedVersion(t))
	keyTitle := desc.Text(text.DescKeyCheckVersionKeyBoxTitle)
	if !strings.Contains(out, keyTitle) {
		t.Fatalf("no key rotation nudge for a 100-day-old key: %q", out)
	}
	versionTitle := desc.Text(text.DescKeyCheckVersionBoxTitle)
	if strings.Contains(out, versionTitle) {
		t.Errorf("version nudge for matching versions: %q", out)
	}
	// ctx has no rotate command; the reminder once named one.
	if strings.Contains(out, "rotate-key") {
		t.Errorf("key rotation nudge names a missing command: %q", out)
	}
}

func TestRun_KeyAgeNudgeThrottled(t *testing.T) {
	setupWorkspace(t, keyAgeOld)
	ver := embeddedVersion(t)
	keyTitle := desc.Text(text.DescKeyCheckVersionKeyBoxTitle)
	if out := runClaude(t, ver); !strings.Contains(out, keyTitle) {
		t.Fatalf("first run of the day: no key rotation nudge: %q", out)
	}
	if out := runClaude(t, ver); out != "" {
		t.Fatalf("second run of the day printed %q", out)
	}
}

func TestRun_SilentWithFreshKey(t *testing.T) {
	setupWorkspace(t, keyAgeFresh)
	if out := runClaude(t, embeddedVersion(t)); out != "" {
		t.Fatalf("unexpected output for a 10-day-old key: %q", out)
	}
}

func TestRun_KeyAgeNudgeWhateverVersionResult(t *testing.T) {
	claudeRun := func(binaryVer string) func(*testing.T, string) string {
		return func(t *testing.T, _ string) string {
			return runClaude(t, binaryVer)
		}
	}
	agyRun := func(binaryVer, pluginVer string) func(*testing.T, string) string {
		return func(t *testing.T, ws string) string {
			root := ""
			if pluginVer != "" {
				root = writePlugin(t, pluginVer)
			}
			return strings.Join(runAgy(t, ws, binaryVer, root), "\n")
		}
	}
	tests := []struct {
		name     string
		run      func(*testing.T, string) string
		mismatch bool
	}{
		{"claude mismatch", claudeRun("999.0.0"), true},
		{"claude dev build", claudeRun(version.DevBuild), false},
		{"claude unparsable binary version", claudeRun("unknown"), false},
		{"agy mismatch", agyRun("0.9.0", "0.7.4"), true},
		{"agy match", agyRun("0.9.0", "0.9.3"), false},
		{"agy without plugin root", agyRun("0.9.0", ""), false},
	}
	keyTitle := desc.Text(text.DescKeyCheckVersionKeyBoxTitle)
	versionTitle := desc.Text(text.DescKeyCheckVersionBoxTitle)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ws := setupWorkspace(t, keyAgeOld)
			out := tt.run(t, ws)
			keyAt := strings.Index(out, keyTitle)
			if keyAt < 0 {
				t.Fatalf("no key rotation nudge: %q", out)
			}
			versionAt := strings.Index(out, versionTitle)
			if tt.mismatch != (versionAt >= 0) {
				t.Fatalf("version nudge shown = %v, want %v: %q",
					versionAt >= 0, tt.mismatch, out)
			}
			if tt.mismatch && versionAt > keyAt {
				t.Errorf("key nudge printed before the version nudge: %q", out)
			}
		})
	}
}
