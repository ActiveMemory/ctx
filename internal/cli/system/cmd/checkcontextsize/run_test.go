//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package checkcontextsize

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	coreSession "github.com/ActiveMemory/ctx/internal/cli/system/core/session"
	cfgCtx "github.com/ActiveMemory/ctx/internal/config/ctx"
	"github.com/ActiveMemory/ctx/internal/config/dir"
	cFlag "github.com/ActiveMemory/ctx/internal/config/flag"
	"github.com/ActiveMemory/ctx/internal/config/hook"
	"github.com/ActiveMemory/ctx/internal/rc"
	writeSetup "github.com/ActiveMemory/ctx/internal/write/setup"
)

// TestRun_AgyCallerAnchorsAndDrains runs the hook the way the
// Antigravity manifest does: --caller agy, started outside the
// project, with the workspace only in the payload. The hook must enter
// agy mode, move into the project, and deliver the nudge an earlier
// tool hook queued there.
func TestRun_AgyCallerAnchorsAndDrains(t *testing.T) {
	t.Cleanup(rc.Reset)
	t.Cleanup(func() { coreSession.SetAgyMode(false, "", "", "") })
	project := t.TempDir()
	ctxDir := filepath.Join(project, dir.Context)
	if mkErr := os.MkdirAll(ctxDir, 0o750); mkErr != nil {
		t.Fatalf("MkdirAll: %v", mkErr)
	}
	for _, f := range cfgCtx.FilesRequired {
		p := filepath.Join(ctxDir, f)
		if wErr := os.WriteFile(p, []byte("# "+f+"\n"), 0o600); wErr != nil {
			t.Fatalf("WriteFile(%s): %v", p, wErr)
		}
	}
	const sessionID = "sess-ccs"
	t.Chdir(project)
	rc.Reset()
	coreSession.SetAgyMode(true, sessionID, "", "")
	coreSession.QueuePendingAgy("queued nudge")
	coreSession.SetAgyMode(false, "", "", "")

	t.Chdir(t.TempDir())
	rc.Reset()
	ws, wsErr := json.Marshal(project)
	if wsErr != nil {
		t.Fatalf("Marshal: %v", wsErr)
	}
	stdin, createErr := os.CreateTemp(t.TempDir(), "stdin-*.json")
	if createErr != nil {
		t.Fatalf("CreateTemp: %v", createErr)
	}
	t.Cleanup(func() { _ = stdin.Close() })
	payload := `{"conversationId":"` + sessionID + `",` +
		`"hookEventName":"PreInvocation","cwd":` + string(ws) + `}`
	if _, wErr := stdin.WriteString(payload); wErr != nil {
		t.Fatalf("WriteString: %v", wErr)
	}
	if _, seekErr := stdin.Seek(0, 0); seekErr != nil {
		t.Fatalf("Seek: %v", seekErr)
	}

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
		InjectSteps []json.RawMessage `json:"injectSteps"`
	}
	out := strings.TrimSpace(buf.String())
	if jsonErr := json.Unmarshal([]byte(out), &resp); jsonErr != nil {
		t.Fatalf("output %q is not one JSON object: %v", out, jsonErr)
	}
	if len(resp.InjectSteps) != 1 ||
		!strings.Contains(string(resp.InjectSteps[0]), "queued nudge") {
		t.Errorf("output %s, want one step with the queued nudge", out)
	}
}
