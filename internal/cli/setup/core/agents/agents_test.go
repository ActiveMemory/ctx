//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package agents

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/ActiveMemory/ctx/internal/assets/read/agent"
	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	"github.com/ActiveMemory/ctx/internal/assets/read/lookup"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	"github.com/ActiveMemory/ctx/internal/config/marker"
	"github.com/spf13/cobra"
)

func TestMain(m *testing.M) {
	lookup.Init()
	os.Exit(m.Run())
}

func testCmd(buf *bytes.Buffer) *cobra.Command {
	cmd := &cobra.Command{}
	cmd.SetOut(buf)
	return cmd
}

func withTempProjectDir(t *testing.T) string {
	t.Helper()

	tmp := t.TempDir()
	origDir, _ := os.Getwd()
	if err := os.Chdir(tmp); err != nil {
		t.Fatalf("chdir: %v", err)
	}
	t.Cleanup(func() { _ = os.Chdir(origDir) })
	return tmp
}

// ctxBlock returns the marked ctx block of the embedded template:
// the part ctx init inserts into an AGENTS.md that has no markers.
func ctxBlock(t *testing.T) string {
	t.Helper()

	template, err := agent.AgentsMd()
	if err != nil {
		t.Fatalf("read embedded AGENTS.md: %v", err)
	}
	tpl := string(template)
	start := strings.Index(tpl, marker.AgentsStart)
	end := strings.Index(tpl, marker.AgentsEnd)
	if start == -1 || end == -1 {
		t.Fatalf("embedded AGENTS.md lacks the ctx markers")
	}
	return tpl[start : end+len(marker.AgentsEnd)]
}

// backups returns the AGENTS.md backups in the working directory.
func backups(t *testing.T) []string {
	t.Helper()

	found, err := filepath.Glob("AGENTS.md.*.bak")
	if err != nil {
		t.Fatalf("glob backups: %v", err)
	}
	return found
}

func TestDeploy_CreatesFileWhenAbsent(t *testing.T) {
	withTempProjectDir(t)

	var buf bytes.Buffer
	if err := Deploy(testCmd(&buf)); err != nil {
		t.Fatalf("Deploy() error = %v", err)
	}

	data, err := os.ReadFile(filepath.Clean("AGENTS.md"))
	if err != nil {
		t.Fatalf("read AGENTS.md: %v", err)
	}
	if !strings.Contains(string(data), marker.AgentsStart) {
		t.Fatalf("AGENTS.md missing ctx marker: %q", string(data))
	}
	if !strings.Contains(buf.String(), "✓") {
		t.Fatalf("expected create output, got %q", buf.String())
	}
}

// TestDeploy_MergesExistingFileWithoutMarkers verifies that setup
// merges the way ctx init does: a backup, then only the marked ctx
// block after the H1, with the user's text kept below it.
func TestDeploy_MergesExistingFileWithoutMarkers(t *testing.T) {
	withTempProjectDir(t)

	const existing = `# Local Instructions

Do local things.`
	if err := os.WriteFile("AGENTS.md", []byte(existing), 0o644); err != nil {
		t.Fatalf("seed AGENTS.md: %v", err)
	}

	var buf bytes.Buffer
	if deployErr := Deploy(testCmd(&buf)); deployErr != nil {
		t.Fatalf("Deploy() error = %v", deployErr)
	}

	data, err := os.ReadFile(filepath.Clean("AGENTS.md"))
	if err != nil {
		t.Fatalf("read AGENTS.md: %v", err)
	}
	want := "# Local Instructions\n\n" + ctxBlock(t) + "\n\nDo local things."
	if string(data) != want {
		t.Fatalf("want the ctx block after the H1 and nothing else,\n"+
			"got  %q\nwant %q", string(data), want)
	}
	if found := backups(t); len(found) != 1 {
		t.Fatalf("want one AGENTS.md backup, got %v", found)
	}
	if !strings.Contains(buf.String(), "merged") {
		t.Fatalf("expected merge output, got %q", buf.String())
	}
}

// TestDeploy_MergesIntoTitleOnlyFile verifies that a file holding
// only an H1 without a trailing newline gets the ctx block after the
// title instead of a panic or a second title.
func TestDeploy_MergesIntoTitleOnlyFile(t *testing.T) {
	withTempProjectDir(t)

	if err := os.WriteFile("AGENTS.md", []byte("# Title"), 0o644); err != nil {
		t.Fatalf("seed AGENTS.md: %v", err)
	}

	if err := Deploy(testCmd(&bytes.Buffer{})); err != nil {
		t.Fatalf("Deploy() error = %v", err)
	}

	data, err := os.ReadFile(filepath.Clean("AGENTS.md"))
	if err != nil {
		t.Fatalf("read AGENTS.md: %v", err)
	}
	want := "# Title\n\n" + ctxBlock(t) + "\n"
	if string(data) != want {
		t.Fatalf("got  %q\nwant %q", string(data), want)
	}
	if found := backups(t); len(found) != 1 {
		t.Fatalf("want one AGENTS.md backup, got %v", found)
	}
}

// TestDeploy_InitializedProjectBacksUpUnderContext verifies that in
// a project with a .context/ directory the backup of a hand-written
// AGENTS.md goes to the gitignored .context/.backup-init-*/ directory
// ctx init uses, as AGENTS.md.bak, and nothing lands next to the file.
func TestDeploy_InitializedProjectBacksUpUnderContext(t *testing.T) {
	withTempProjectDir(t)

	if err := os.Mkdir(".context", 0o750); err != nil {
		t.Fatalf("mkdir .context: %v", err)
	}
	const existing = "# Local Instructions\n\nDo local things.\n"
	if err := os.WriteFile("AGENTS.md", []byte(existing), 0o600); err != nil {
		t.Fatalf("seed AGENTS.md: %v", err)
	}

	if err := Deploy(testCmd(&bytes.Buffer{})); err != nil {
		t.Fatalf("Deploy() error = %v", err)
	}

	if found, _ := filepath.Glob("*.bak"); len(found) != 0 {
		t.Fatalf("backup written next to AGENTS.md: %v", found)
	}
	found, _ := filepath.Glob(
		filepath.Join(".context", ".backup-init-*", "AGENTS.md.bak"),
	)
	if len(found) != 1 {
		t.Fatalf("want one backup under .context/, got %v", found)
	}
	if data, _ := os.ReadFile(found[0]); string(data) != existing {
		t.Fatalf("backup = %q, want the original", data)
	}
}

// TestDeploy_LeavesOutdatedBlockAlone verifies that setup never
// refreshes an existing ctx block: an outdated one stays byte for
// byte, gets no backup, and the notice names ctx init --merge.
func TestDeploy_LeavesOutdatedBlockAlone(t *testing.T) {
	withTempProjectDir(t)

	existing := "# Team\n\n" + marker.AgentsStart +
		"\nold ctx text\n" + marker.AgentsEnd + "\n\nTeam rules.\n"
	if err := os.WriteFile("AGENTS.md", []byte(existing), 0o644); err != nil {
		t.Fatalf("seed AGENTS.md: %v", err)
	}

	var buf bytes.Buffer
	if err := Deploy(testCmd(&buf)); err != nil {
		t.Fatalf("Deploy() error = %v", err)
	}

	data, err := os.ReadFile(filepath.Clean("AGENTS.md"))
	if err != nil {
		t.Fatalf("read AGENTS.md: %v", err)
	}
	if string(data) != existing {
		t.Fatalf("AGENTS.md should be unchanged; got %q", string(data))
	}
	if found := backups(t); len(found) != 0 {
		t.Fatalf("want no backup, got %v", found)
	}
	outdated := fmt.Sprintf(
		desc.Text(text.DescKeyWriteInitCtxContentOutdated), "AGENTS.md",
	)
	if !strings.Contains(buf.String(), outdated) {
		t.Fatalf("missing %q in output:\n%s", outdated, buf.String())
	}
}

// TestDeploy_SecondRunLeavesFileAlone verifies that a run over a
// current ctx block changes nothing, says so, and prints the
// AGENTS.md summary only on the run that created the file.
func TestDeploy_SecondRunLeavesFileAlone(t *testing.T) {
	withTempProjectDir(t)

	summary := desc.Text(text.DescKeyWriteHookAgentsSummary)
	var first bytes.Buffer
	if err := Deploy(testCmd(&first)); err != nil {
		t.Fatalf("first Deploy() error = %v", err)
	}
	if !strings.Contains(first.String(), summary) {
		t.Fatalf("first run lacks the summary:\n%s", first.String())
	}
	before, err := os.ReadFile(filepath.Clean("AGENTS.md"))
	if err != nil {
		t.Fatalf("read AGENTS.md: %v", err)
	}

	var second bytes.Buffer
	if deployErr := Deploy(testCmd(&second)); deployErr != nil {
		t.Fatalf("second Deploy() error = %v", deployErr)
	}
	after, err := os.ReadFile(filepath.Clean("AGENTS.md"))
	if err != nil {
		t.Fatalf("read AGENTS.md: %v", err)
	}
	if !bytes.Equal(before, after) {
		t.Fatal("AGENTS.md rewritten on second run")
	}
	exists := fmt.Sprintf(
		desc.Text(text.DescKeyWriteInitCtxContentExists), "AGENTS.md",
	)
	if !strings.Contains(second.String(), exists) {
		t.Fatalf("missing %q in output:\n%s", exists, second.String())
	}
	if strings.Contains(second.String(), summary) {
		t.Fatalf("second run repeats the summary:\n%s", second.String())
	}
}

// TestDeploy_UnreadableFileKept verifies that an AGENTS.md that
// cannot be read is reported and left unchanged, not overwritten.
func TestDeploy_UnreadableFileKept(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("permission semantics differ on windows")
	}
	if os.Geteuid() == 0 {
		t.Skip("root bypasses permission checks")
	}
	withTempProjectDir(t)

	const original = "# Team rules\n\nhand-written\n"
	if err := os.WriteFile("AGENTS.md", []byte(original), 0o600); err != nil {
		t.Fatalf("seed AGENTS.md: %v", err)
	}
	// Write-only: the read fails, a write would succeed.
	if err := os.Chmod("AGENTS.md", 0o200); err != nil {
		t.Fatalf("chmod AGENTS.md: %v", err)
	}

	deployErr := Deploy(testCmd(&bytes.Buffer{}))
	if chmodErr := os.Chmod("AGENTS.md", 0o600); chmodErr != nil {
		t.Fatalf("restore AGENTS.md mode: %v", chmodErr)
	}
	if deployErr == nil {
		t.Fatal("expected a read error, got nil")
	}
	data, err := os.ReadFile(filepath.Clean("AGENTS.md"))
	if err != nil {
		t.Fatalf("read AGENTS.md: %v", err)
	}
	if string(data) != original {
		t.Fatalf("AGENTS.md changed; got %q", string(data))
	}
	if found := backups(t); len(found) != 0 {
		t.Fatalf("want no backup, got %v", found)
	}
}

func TestDeploy_SkipsExistingFileWithMarkers(t *testing.T) {
	withTempProjectDir(t)

	existing := marker.AgentsStart + `
custom ctx-managed section
`
	if err := os.WriteFile("AGENTS.md", []byte(existing), 0o644); err != nil {
		t.Fatalf("seed AGENTS.md: %v", err)
	}

	var buf bytes.Buffer
	if deployErr := Deploy(testCmd(&buf)); deployErr != nil {
		t.Fatalf("Deploy() error = %v", deployErr)
	}

	data, err := os.ReadFile(filepath.Clean("AGENTS.md"))
	if err != nil {
		t.Fatalf("read AGENTS.md: %v", err)
	}
	if string(data) != existing {
		t.Fatalf("AGENTS.md should be unchanged; got %q", string(data))
	}
	if !strings.Contains(buf.String(), "skipped") {
		t.Fatalf("expected skip output, got %q", buf.String())
	}
}

func TestDeploy_RejectsSymlinkTarget(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink behavior varies on Windows in this environment")
	}

	tmp := withTempProjectDir(t)
	realFile := filepath.Join(t.TempDir(), "outside.md")
	if err := os.WriteFile(realFile, []byte("secret"), 0o644); err != nil {
		t.Fatalf("seed real file: %v", err)
	}
	if err := os.Symlink(realFile, filepath.Join(tmp, "AGENTS.md")); err != nil {
		t.Fatalf("create symlink: %v", err)
	}

	err := Deploy(testCmd(&bytes.Buffer{}))
	if err == nil {
		t.Fatal("expected symlink rejection, got nil")
	}
}

func TestDeploy_RejectsNonRegularTarget(t *testing.T) {
	tmp := withTempProjectDir(t)
	if err := os.Mkdir(filepath.Join(tmp, "AGENTS.md"), 0o755); err != nil {
		t.Fatalf("mkdir AGENTS.md: %v", err)
	}

	err := Deploy(testCmd(&bytes.Buffer{}))
	if err == nil {
		t.Fatal("expected non-regular file rejection, got nil")
	}
}
