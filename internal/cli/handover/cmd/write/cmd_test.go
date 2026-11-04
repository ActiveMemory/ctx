//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package write_test

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ActiveMemory/ctx/internal/cli/handover/cmd/write"
	cfgHandover "github.com/ActiveMemory/ctx/internal/config/handover"
	"github.com/ActiveMemory/ctx/internal/testutil/testctx"
)

// runInProject runs `ctx handover write` with args in a fresh
// project that has a bare .context/ directory. The handover
// carries --commit, so no git repository is needed.
//
// Returns stdout, stderr, the handovers directory and the
// command error.
func runInProject(
	t *testing.T, args ...string,
) (string, string, string, error) {
	t.Helper()
	ctxDir := testctx.Declare(t, t.TempDir())
	if err := os.MkdirAll(ctxDir, 0o750); err != nil {
		t.Fatalf("mkdir .context: %v", err)
	}
	var stdout, stderr bytes.Buffer
	c := write.Cmd()
	c.SetOut(&stdout)
	c.SetErr(&stderr)
	c.SetArgs(args)
	err := c.Execute()
	handoversDir := filepath.Join(ctxDir, cfgHandover.Subdir)
	return stdout.String(), stderr.String(), handoversDir, err
}

// onlyHandover returns the content of the single handover file
// in dir, failing the test when there is not exactly one.
func onlyHandover(t *testing.T, dir string) string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read handovers dir: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("want exactly one handover; got %d", len(entries))
	}
	raw, err := os.ReadFile(filepath.Join(dir, entries[0].Name()))
	if err != nil {
		t.Fatalf("read handover: %v", err)
	}
	return string(raw)
}

var briefSections = []string{
	"## Summary",
	"## Established facts",
	"## Applied changes and verification",
	"## Dead ends",
	"## Next session",
}

func TestCmd_RequiresSummaryAndNext(t *testing.T) {
	c := write.Cmd()
	c.SetOut(io.Discard)
	c.SetErr(io.Discard)
	c.SetArgs([]string{"Test Title"})
	err := c.Execute()
	if err == nil {
		t.Fatal("expected missing required flag error, got nil")
	}
	for _, name := range []string{"summary", "next"} {
		if !strings.Contains(err.Error(), `"`+name+`"`) {
			t.Errorf("expected error to name %q, got: %v", name, err)
		}
	}
	for _, name := range []string{"facts", "verified", "dead-ends"} {
		if strings.Contains(err.Error(), name) {
			t.Errorf("--%s must be optional, got: %v", name, err)
		}
	}
}

// A caller written before the execution brief (only --summary and
// --next) still gets its handover, plus one warning naming the
// missing flags.
func TestCmd_LegacyFormWritesWithWarning(t *testing.T) {
	stdout, stderr, dir, err := runInProject(t,
		"t",
		"--summary", "did X",
		"--next", "do Y",
		"--commit", "abc1234",
		"--no-fold",
	)
	if err != nil {
		t.Fatalf("legacy form: %v", err)
	}
	if !strings.Contains(stdout, "wrote ") {
		t.Errorf("stdout lacks the wrote line: %q", stdout)
	}
	if !strings.Contains(stderr, "--facts, --verified, --dead-ends") {
		t.Errorf("stderr must name the missing flags in order: %q", stderr)
	}
	if strings.Count(stderr, "warning:") != 1 {
		t.Errorf("want one warning line; got %q", stderr)
	}
	content := onlyHandover(t, dir)
	for _, sec := range []string{"## Summary", "## Next session"} {
		if !strings.Contains(content, sec) {
			t.Errorf("section %q missing:\n%s", sec, content)
		}
	}
	for _, sec := range briefSections[1:4] {
		if strings.Contains(content, sec) {
			t.Errorf("empty section %q must be omitted:\n%s", sec, content)
		}
	}
}

func TestCmd_FullBriefWritesAllSections(t *testing.T) {
	_, stderr, dir, err := runInProject(t,
		"t",
		"--summary", "did X",
		"--facts", "fact A",
		"--verified", "go test passed",
		"--dead-ends", "none",
		"--next", "do Y",
		"--commit", "abc1234",
		"--no-fold",
	)
	if err != nil {
		t.Fatalf("full brief: %v", err)
	}
	if strings.Contains(stderr, "written without") {
		t.Errorf("full brief must not warn: %q", stderr)
	}
	content := onlyHandover(t, dir)
	last := -1
	for _, sec := range briefSections {
		idx := strings.Index(content, sec)
		if idx <= last {
			t.Fatalf("section %q missing or out of order:\n%s", sec, content)
		}
		last = idx
	}
	if !strings.Contains(content, "## Dead ends\n\nnone\n") {
		t.Errorf("an honest none must be written verbatim:\n%s", content)
	}
}

func TestCmd_PartialBriefWarnsForMissingOnly(t *testing.T) {
	_, stderr, dir, err := runInProject(t,
		"t",
		"--summary", "did X",
		"--facts", "fact A",
		"--next", "do Y",
		"--commit", "abc1234",
		"--no-fold",
	)
	if err != nil {
		t.Fatalf("partial brief: %v", err)
	}
	if !strings.Contains(stderr, "without --verified, --dead-ends;") {
		t.Errorf("stderr must name only the missing flags: %q", stderr)
	}
	if strings.Contains(stderr, "--facts") {
		t.Errorf("stderr names a flag that was given: %q", stderr)
	}
	content := onlyHandover(t, dir)
	if !strings.Contains(content, "## Established facts\n\nfact A\n") {
		t.Errorf("facts section missing:\n%s", content)
	}
	for _, sec := range briefSections[2:4] {
		if strings.Contains(content, sec) {
			t.Errorf("empty section %q must be omitted:\n%s", sec, content)
		}
	}
}

func TestRun_RejectsPlaceholderValues(t *testing.T) {
	cases := []struct {
		name      string
		summary   string
		next      string
		wantField string
	}{
		{
			name:      "summary TBD",
			summary:   "TBD",
			next:      "do next",
			wantField: "summary",
		},
		{
			name:      "next see chat",
			summary:   "summary text",
			next:      "see chat",
			wantField: "next",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := write.Cmd()
			err := write.Run(
				c, "Title",
				tc.summary, "fact", "checks", "none", tc.next,
				"", "", "", true,
			)
			if err == nil {
				t.Fatalf("expected placeholder rejection for %s, got nil", tc.wantField)
			}
			if !strings.Contains(err.Error(), "--"+tc.wantField) {
				t.Errorf("expected error to name --%s, got: %v", tc.wantField, err)
			}
		})
	}

	// The execution-brief fields are written verbatim: what goes
	// into them is the writer's call, not the CLI's.
	t.Run("facts TBD accepted", func(t *testing.T) {
		_, _, dir, err := runInProject(t,
			"t",
			"--summary", "did X",
			"--facts", "TBD",
			"--next", "do Y",
			"--commit", "abc1234",
			"--no-fold",
		)
		if err != nil {
			t.Fatalf("--facts TBD: %v", err)
		}
		content := onlyHandover(t, dir)
		if !strings.Contains(content, "## Established facts\n\nTBD\n") {
			t.Errorf("facts not written verbatim:\n%s", content)
		}
	})
}
