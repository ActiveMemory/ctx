//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package checkcontextsize_test

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	"github.com/ActiveMemory/ctx/internal/cli/system/cmd/checkcontextsize"
	"github.com/ActiveMemory/ctx/internal/config/ctx"
	"github.com/ActiveMemory/ctx/internal/config/dir"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	"github.com/ActiveMemory/ctx/internal/config/file"
	"github.com/ActiveMemory/ctx/internal/config/fs"
	"github.com/ActiveMemory/ctx/internal/config/stats"
	"github.com/ActiveMemory/ctx/internal/config/wrap"
	"github.com/ActiveMemory/ctx/internal/testutil/testctx"
)

// testSessionID is the session ID of every hook input and state file.
const testSessionID = "11111111-2222-3333-4444-555555555555"

// eoccThreshold is the eocc_threshold_tokens of every test project.
// The transcript's model has a 200K window, so 60% is 120000 tokens.
const eoccThreshold = 30000

// firstRequest is the size of the session's first request in every
// transcript: under eoccThreshold, so the nudge is never skipped as
// unreachable.
const firstRequest = 5000

// hookEnv is an initialized project whose session transcript the
// hook finds through the JSONL path cache.
type hookEnv struct {
	stateDir string
	jsonl    string
}

// setupEnv creates an initialized project in a temp dir, sets
// eocc_threshold_tokens and points the session's JSONL path cache at
// a transcript in the same dir.
func setupEnv(t *testing.T) hookEnv {
	t.Helper()
	tempDir := t.TempDir()
	ctxDir := testctx.Declare(t, tempDir)
	stateDir := filepath.Join(ctxDir, dir.State)
	if err := os.MkdirAll(stateDir, fs.PermRestrictedDir); err != nil {
		t.Fatal(err)
	}
	for _, f := range ctx.FilesRequired {
		p := filepath.Join(ctxDir, f)
		if err := os.WriteFile(p, []byte("# "+f+"\n"), fs.PermSecret); err != nil {
			t.Fatal(err)
		}
	}
	rcBody := fmt.Sprintf("eocc_threshold_tokens: %d\n", eoccThreshold)
	rcPath := filepath.Join(tempDir, file.CtxRC)
	if err := os.WriteFile(rcPath, []byte(rcBody), fs.PermSecret); err != nil {
		t.Fatal(err)
	}
	jsonl := filepath.Join(tempDir, "session"+file.ExtJSONL)
	cache := filepath.Join(stateDir, stats.JsonlPathCachePrefix+testSessionID)
	if err := os.WriteFile(cache, []byte(jsonl), fs.PermSecret); err != nil {
		t.Fatal(err)
	}
	return hookEnv{stateDir: stateDir, jsonl: jsonl}
}

// setTokens rewrites the transcript: the first request, then a latest
// assistant reply whose input is tokens. The model, claude-haiku-4-5,
// has a 200K window.
func (e hookEnv) setTokens(t *testing.T, tokens int) {
	t.Helper()
	var b strings.Builder
	for _, n := range []int{firstRequest, tokens} {
		_, _ = fmt.Fprintf(&b, `{"type":"assistant","message":`+
			`{"role":"assistant","model":"claude-haiku-4-5",`+
			`"usage":{"input_tokens":%d}}}`+"\n", n)
	}
	if err := os.WriteFile(e.jsonl, []byte(b.String()), fs.PermSecret); err != nil {
		t.Fatal(err)
	}
}

// eoccGuard is the state file that marks the EoCC nudge as fired.
func (e hookEnv) eoccGuard() string {
	return filepath.Join(
		e.stateDir, stats.ContextSizeEoCCNudgedPrefix+testSessionID,
	)
}

// checkpointGuard is the state file that marks the 60% checkpoint as
// fired.
func (e hookEnv) checkpointGuard() string {
	return filepath.Join(
		e.stateDir, stats.ContextCheckpointNudgedPrefix+testSessionID,
	)
}

// setWrapUpMarker creates or removes the wrap-up suppression marker.
func (e hookEnv) setWrapUpMarker(t *testing.T, present bool) {
	t.Helper()
	marker := filepath.Join(e.stateDir, wrap.Marker)
	if !present {
		if err := os.Remove(marker); err != nil {
			t.Fatal(err)
		}
		return
	}
	if err := os.WriteFile(marker, nil, fs.PermSecret); err != nil {
		t.Fatal(err)
	}
}

// exists reports whether path exists.
func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// eoccTitle is the title of the EoCC box.
func eoccTitle() string {
	return desc.Text(text.DescKeyCheckContextSizeEoCCBoxTitle)
}

// checkpointTitle is the title of the 60% checkpoint box at prompt n.
func checkpointTitle(n int) string {
	return fmt.Sprintf(
		desc.Text(text.DescKeyCheckContextSizeCheckpointBoxTitle), n,
	)
}

// runHook feeds a UserPromptSubmit envelope for testSessionID to Run
// and returns what the hook wrote to stdout.
func runHook(t *testing.T) string {
	t.Helper()
	r, w, pipeErr := os.Pipe()
	if pipeErr != nil {
		t.Fatal(pipeErr)
	}
	go func() {
		defer func() { _ = w.Close() }()
		_, _ = io.WriteString(
			w, `{"session_id":"`+testSessionID+`","prompt":"hi"}`,
		)
	}()
	t.Cleanup(func() { _ = r.Close() })

	var out bytes.Buffer
	cmd := &cobra.Command{}
	cmd.SetOut(&out)
	cmd.SetErr(io.Discard)
	if runErr := checkcontextsize.Run(cmd, r); runErr != nil {
		t.Fatalf("Run: %v", runErr)
	}
	return out.String()
}

// TestRun_EoCCAndCheckpointSameTurn verifies that when the EoCC
// threshold and the 60% checkpoint are reached on the same turn, only
// the EoCC box is shown and it consumes the checkpoint guard.
func TestRun_EoCCAndCheckpointSameTurn(t *testing.T) {
	e := setupEnv(t)
	e.setTokens(t, 130000) // 65% of 200K

	out := runHook(t)
	if !strings.Contains(out, eoccTitle()) {
		t.Errorf("want the EoCC box, got %q", out)
	}
	if strings.Contains(out, checkpointTitle(1)) {
		t.Errorf("want no checkpoint box beside the EoCC box, got %q", out)
	}
	if !exists(e.checkpointGuard()) {
		t.Error("EoCC on a checkpoint turn should consume the checkpoint guard")
	}
}

// TestRun_CheckpointFiresAfterEoCC verifies that an EoCC nudge below
// 60% leaves the checkpoint armed, so it fires once usage reaches 60%.
func TestRun_CheckpointFiresAfterEoCC(t *testing.T) {
	e := setupEnv(t)
	e.setTokens(t, 32000) // 16% of 200K

	if out := runHook(t); !strings.Contains(out, eoccTitle()) {
		t.Fatalf("turn 1: want the EoCC box, got %q", out)
	}
	if exists(e.checkpointGuard()) {
		t.Error("turn 1: EoCC below 60% must leave the checkpoint guard alone")
	}

	e.setTokens(t, 130000)
	if out := runHook(t); !strings.Contains(out, checkpointTitle(2)) {
		t.Errorf("turn 2: want the checkpoint box, got %q", out)
	}
}

// TestRun_EoCCRearmsAfterUsageDrops verifies that a reading back under
// the threshold (compaction keeps the session ID) re-arms the nudge
// for the next climb.
func TestRun_EoCCRearmsAfterUsageDrops(t *testing.T) {
	e := setupEnv(t)
	e.setTokens(t, 35000)
	if out := runHook(t); !strings.Contains(out, eoccTitle()) {
		t.Fatalf("turn 1: want the EoCC box, got %q", out)
	}

	e.setTokens(t, 10000)
	if out := runHook(t); out != "" {
		t.Errorf("turn 2: want no output under the threshold, got %q", out)
	}
	if exists(e.eoccGuard()) {
		t.Error("turn 2: a reading under the threshold should clear the guard")
	}

	e.setTokens(t, 36000)
	if out := runHook(t); !strings.Contains(out, eoccTitle()) {
		t.Errorf("turn 3: want the EoCC box again, got %q", out)
	}
}

// TestRun_WrapUpSuppressesEoCC verifies that a recent wrap-up
// suppresses the EoCC nudge without marking it as fired.
func TestRun_WrapUpSuppressesEoCC(t *testing.T) {
	e := setupEnv(t)
	e.setWrapUpMarker(t, true)
	e.setTokens(t, 35000)

	if out := runHook(t); out != "" {
		t.Errorf("want no output during wrap-up, got %q", out)
	}
	if exists(e.eoccGuard()) {
		t.Error("a suppressed nudge must not set the EoCC guard")
	}
}

// TestRun_EoCCRearmsDuringWrapUp verifies that a reading back under
// the threshold inside the wrap-up window still re-arms the nudge.
func TestRun_EoCCRearmsDuringWrapUp(t *testing.T) {
	e := setupEnv(t)
	e.setTokens(t, 35000)
	if out := runHook(t); !strings.Contains(out, eoccTitle()) {
		t.Fatalf("turn 1: want the EoCC box, got %q", out)
	}

	e.setWrapUpMarker(t, true)
	e.setTokens(t, 8000)
	runHook(t)
	e.setWrapUpMarker(t, false)

	e.setTokens(t, 40000)
	if out := runHook(t); !strings.Contains(out, eoccTitle()) {
		t.Errorf("turn 3: want the EoCC box again, got %q", out)
	}
}

// TestRun_ZeroReadingDoesNotRearmEoCC verifies that a reading of 0
// (no transcript) keeps the EoCC guard.
func TestRun_ZeroReadingDoesNotRearmEoCC(t *testing.T) {
	e := setupEnv(t)
	e.setTokens(t, 35000)
	runHook(t)
	if !exists(e.eoccGuard()) {
		t.Fatal("turn 1: the EoCC nudge should set its guard")
	}

	if err := os.Remove(e.jsonl); err != nil {
		t.Fatal(err)
	}
	runHook(t)
	if !exists(e.eoccGuard()) {
		t.Error("a reading of 0 must not clear the EoCC guard")
	}
}
