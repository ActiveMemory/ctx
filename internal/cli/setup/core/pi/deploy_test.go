//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package pi

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/assets/read/agent"
	asset "github.com/ActiveMemory/ctx/internal/config/asset"
	"github.com/ActiveMemory/ctx/internal/config/marker"
)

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

func TestDeployExtension_RefreshesStaleExtension(t *testing.T) {
	withTempProjectDir(t)
	target := filepath.Join(".pi", "extensions", "ctx.ts")
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(target, []byte("stale extension"), 0o644); err != nil {
		t.Fatalf("seed extension: %v", err)
	}

	var buf bytes.Buffer
	if err := deployExtension(testCmd(&buf)); err != nil {
		t.Fatalf("deployExtension: %v", err)
	}

	files, err := agent.PiExtension()
	if err != nil {
		t.Fatalf("PiExtension: %v", err)
	}
	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("read extension: %v", err)
	}
	if !bytes.Equal(got, files["ctx.ts"]) {
		t.Fatalf("extension not refreshed")
	}
	if bytes.Contains(buf.Bytes(), []byte("skipped")) {
		t.Fatalf("expected refresh, got skipped output %q", buf.String())
	}
}

func TestDeploySkills_RefreshesStaleSkill(t *testing.T) {
	withTempProjectDir(t)
	target := filepath.Join(".pi", "skills", "ctx-agent", "SKILL.md")
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(target, []byte("stale skill"), 0o644); err != nil {
		t.Fatalf("seed skill: %v", err)
	}

	var buf bytes.Buffer
	if err := deploySkills(testCmd(&buf)); err != nil {
		t.Fatalf("deploySkills: %v", err)
	}

	skills, err := agent.PiSkills()
	if err != nil {
		t.Fatalf("PiSkills: %v", err)
	}
	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("read skill: %v", err)
	}
	if !bytes.Equal(got, skills["ctx-agent"]) {
		t.Fatalf("skill not refreshed")
	}
	if bytes.Contains(buf.Bytes(), []byte("skipped")) {
		t.Fatalf("expected refresh, got skipped output %q", buf.String())
	}
}

// TestEmbeddedExtensionBinary pins how the extension finds ctx: by
// the absolute path found on PATH, never by bare name. On Windows a
// bare name is looked up in the working directory first, which for
// these calls is the project root (specs/opencode-v2-ctx-binary.md).
// It pins the source text only.
func TestEmbeddedExtensionBinary(t *testing.T) {
	ext, err := agent.PiExtension()
	if err != nil {
		t.Fatalf("PiExtension: %v", err)
	}
	// Whitespace is dropped so the checks do not depend on how a
	// call is wrapped.
	dense := strings.Join(strings.Fields(string(ext["ctx.ts"])), "")
	for _, want := range []string{
		"execFile(bin,",     // runs the looked-up path
		"isAbsolute(entry)", // relative PATH entries are skipped
	} {
		if !strings.Contains(dense, want) {
			t.Errorf("extension missing %s", want)
		}
	}
	if strings.Contains(dense, `execFile("ctx"`) {
		t.Error("extension must not run ctx by bare name")
	}
}

func TestDeploy_FreshProject_CreatesAllFiles(t *testing.T) {
	withTempProjectDir(t)

	var buf bytes.Buffer
	if err := Deploy(testCmd(&buf)); err != nil {
		t.Fatalf("Deploy: %v", err)
	}

	ext, err := agent.PiExtension()
	if err != nil {
		t.Fatalf("PiExtension: %v", err)
	}
	got, err := os.ReadFile(
		filepath.Join(".pi", "extensions", "ctx.ts"))
	if err != nil {
		t.Fatalf("read extension: %v", err)
	}
	if !bytes.Equal(got, ext["ctx.ts"]) {
		t.Fatal("extension not byte-identical to embedded")
	}

	skills, err := agent.PiSkills()
	if err != nil {
		t.Fatalf("PiSkills: %v", err)
	}
	if len(skills) == 0 {
		t.Fatal("no embedded skills discovered")
	}
	for name, content := range skills {
		p := filepath.Join(".pi", "skills", name, "SKILL.md")
		got, readErr := os.ReadFile(p)
		if readErr != nil {
			t.Fatalf("skill %q not created: %v", name, readErr)
		}
		if !bytes.Equal(got, content) {
			t.Fatalf("skill %q not byte-identical to embedded", name)
		}
	}

	agents, err := os.ReadFile("AGENTS.md")
	if err != nil {
		t.Fatalf("AGENTS.md not created: %v", err)
	}
	if !bytes.Contains(agents, []byte(marker.AgentsStart)) {
		t.Fatal("AGENTS.md missing ctx marker block")
	}
}

func TestDeploySkills_DeploysReferences(t *testing.T) {
	withTempProjectDir(t)

	var buf bytes.Buffer
	if err := deploySkills(testCmd(&buf)); err != nil {
		t.Fatalf("deploySkills: %v", err)
	}

	refs, err := agent.SkillReferences(asset.DirIntegrationsPiSkill)
	if err != nil {
		t.Fatalf("SkillReferences: %v", err)
	}
	if len(refs) == 0 {
		t.Fatal("no embedded reference files — embed glob regressed")
	}
	for name, files := range refs {
		for refName, want := range files {
			target := filepath.Join(
				".pi", "skills", name, "references", refName,
			)
			got, readErr := os.ReadFile(target)
			if readErr != nil {
				t.Errorf("%s: not deployed: %v", target, readErr)
				continue
			}
			if !bytes.Equal(got, want) {
				t.Errorf("%s: deployed content differs from embedded", target)
			}
		}
	}
}

func TestDeploySkills_RefreshesStaleReferenceWhenSkillUnchanged(t *testing.T) {
	withTempProjectDir(t)

	skills, err := agent.PiSkills()
	if err != nil {
		t.Fatalf("PiSkills: %v", err)
	}
	refs, refsErr := agent.SkillReferences(asset.DirIntegrationsPiSkill)
	if refsErr != nil {
		t.Fatalf("SkillReferences: %v", refsErr)
	}
	const skill = "ctx-humanize"
	if refs[skill] == nil {
		t.Fatalf("%s has no embedded references — pick another fixture", skill)
	}

	// Seed the skill's SKILL.md with current content (deploy will skip
	// it) and one stale reference: the skip path must still refresh
	// references, or a re-run after a reference-only upstream change
	// would leave deployed skills citing stale files.
	skillDir := filepath.Join(".pi", "skills", skill)
	refDir := filepath.Join(skillDir, "references")
	if mkErr := os.MkdirAll(refDir, 0o755); mkErr != nil {
		t.Fatalf("mkdir: %v", mkErr)
	}
	target := filepath.Join(skillDir, "SKILL.md")
	if seedErr := os.WriteFile(target, skills[skill], 0o644); seedErr != nil {
		t.Fatalf("seed skill: %v", seedErr)
	}
	var refName string
	for n := range refs[skill] {
		refName = n
		break
	}
	refTarget := filepath.Join(refDir, refName)
	if seedRefErr := os.WriteFile(
		refTarget, []byte("stale reference"), 0o644,
	); seedRefErr != nil {
		t.Fatalf("seed reference: %v", seedRefErr)
	}

	var buf bytes.Buffer
	if deployErr := deploySkills(testCmd(&buf)); deployErr != nil {
		t.Fatalf("deploySkills: %v", deployErr)
	}

	got, readErr := os.ReadFile(refTarget)
	if readErr != nil {
		t.Fatalf("read reference: %v", readErr)
	}
	if !bytes.Equal(got, refs[skill][refName]) {
		t.Fatalf("reference not refreshed on the skill-skipped path")
	}
}

func TestDeploySkills_DeterministicOrdering(t *testing.T) {
	withTempProjectDir(t)

	skills, err := agent.PiSkills()
	if err != nil {
		t.Fatalf("PiSkills: %v", err)
	}
	names := make([]string, 0, len(skills))
	for name := range skills {
		names = append(names, name)
	}
	sort.Strings(names)

	var buf bytes.Buffer
	if err := deploySkills(testCmd(&buf)); err != nil {
		t.Fatalf("deploySkills: %v", err)
	}

	// Per-skill output lines are emitted in deploy order, so their
	// sequence must be lexicographic. Match the SKILL.md line
	// specifically: a skill's reference files are deployed right
	// after it and share its directory prefix.
	var got []string
	for _, line := range strings.Split(buf.String(), "\n") {
		trimmed := strings.TrimSpace(line)
		for _, name := range names {
			if strings.Contains(trimmed,
				filepath.Join(".pi", "skills", name, "SKILL.md")) {
				got = append(got, name)
				break
			}
		}
	}
	if len(got) != len(names) {
		t.Fatalf("expected %d skill lines, got %d: %q",
			len(names), len(got), buf.String())
	}
	for i, name := range got {
		if name != names[i] {
			t.Fatalf("skill %d out of order: %q vs %q",
				i, name, names[i])
		}
	}
}

func TestDeployExtension_RejectsSymlinkTarget(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink behavior varies on Windows in this environment")
	}
	withTempProjectDir(t)
	target := filepath.Join(".pi", "extensions", "ctx.ts")
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	realFile := filepath.Join(t.TempDir(), "outside.ts")
	if err := os.WriteFile(realFile, []byte("secret"), 0o644); err != nil {
		t.Fatalf("seed real file: %v", err)
	}
	if err := os.Symlink(realFile, target); err != nil {
		t.Fatalf("symlink: %v", err)
	}

	if err := deployExtension(testCmd(&bytes.Buffer{})); err == nil {
		t.Fatal("expected symlink rejection, got nil")
	}
}

func TestDeploySkills_RejectsNonRegularTarget(t *testing.T) {
	withTempProjectDir(t)
	target := filepath.Join(".pi", "skills", "ctx-agent", "SKILL.md")
	if err := os.MkdirAll(target, 0o755); err != nil {
		t.Fatalf("mkdir target dir: %v", err)
	}

	if err := deploySkills(testCmd(&bytes.Buffer{})); err == nil {
		t.Fatal("expected non-regular target rejection, got nil")
	}
}
