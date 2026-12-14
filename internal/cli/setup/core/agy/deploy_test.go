//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package agy

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/agy"
	"github.com/ActiveMemory/ctx/internal/assets/read/agent"
	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	coreCodex "github.com/ActiveMemory/ctx/internal/cli/setup/core/codex"
	cfgAgy "github.com/ActiveMemory/ctx/internal/config/agy"
	cfgAsset "github.com/ActiveMemory/ctx/internal/config/asset"
	cfgCodex "github.com/ActiveMemory/ctx/internal/config/codex"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	cfgHook "github.com/ActiveMemory/ctx/internal/config/hook"
	cfgSetup "github.com/ActiveMemory/ctx/internal/config/setup"
	logWarn "github.com/ActiveMemory/ctx/internal/log/warn"
)

func testCmd(buf *bytes.Buffer) *cobra.Command {
	cmd := &cobra.Command{}
	cmd.SetOut(buf)
	cmd.SetErr(buf)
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
	t.Setenv(cfgAgy.EnvHome, t.TempDir())
	t.Setenv(cfgAgy.EnvConfigDir, "")
	return tmp
}

func readFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return data
}

func seedFile(t *testing.T, path string, content []byte) {
	t.Helper()
	clean := filepath.Clean(path)
	if err := os.MkdirAll(filepath.Dir(clean), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(clean, content, 0o644); err != nil {
		t.Fatalf("seed %s: %v", path, err)
	}
}

func skillPath(name string) string {
	return filepath.Join(cfgSetup.SkillsPathAgy, name, cfgHook.FileSKILLMd)
}

func mcpConfigPath() string {
	return filepath.Join(agy.ConfigDir(), cfgAsset.FileMCPConfigJSON)
}

// fakeCtxOnPath puts a stand-in ctx binary first on PATH and returns
// the absolute path setup is expected to write.
func fakeCtxOnPath(t *testing.T) string {
	t.Helper()
	binDir := t.TempDir()
	name := "ctx"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	fake := filepath.Join(binDir, name)
	if err := os.WriteFile(fake, []byte("fake"), 0o755); err != nil {
		t.Fatalf("seed fake ctx: %v", err)
	}
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return fake
}

// hostHooks returns the hooks manifest setup deploys on this host and
// whether its commands carry the ctx-absent guard: everywhere but on
// Windows, where Antigravity runs hook commands through cmd /c.
func hostHooks(t *testing.T) ([]byte, bool) {
	t.Helper()
	embedded, err := agent.AgyHooksJSON()
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "windows" {
		return embedded, false
	}
	return agy.GuardHooks(embedded), true
}

// unguardedWarned reports whether setup output carries the warning
// about hooks written without the ctx-absent guard.
func unguardedWarned(out string) bool {
	return strings.Contains(
		out, desc.Text(text.DescKeyWriteHookAgyUnguarded),
	)
}

// TestGuardHooks_EmbeddedManifest checks the guard against the
// manifest setup ships: every hook command gets it, so none is left
// to fail on a host without ctx on PATH.
func TestGuardHooks_EmbeddedManifest(t *testing.T) {
	embedded, err := agent.AgyHooksJSON()
	if err != nil {
		t.Fatal(err)
	}
	want := strings.ReplaceAll(
		string(embedded), `"ctx system `,
		`"`+cfgCodex.HookGuard+`ctx system `,
	)
	if got := string(agy.GuardHooks(embedded)); got != want {
		t.Fatalf("GuardHooks(embedded):\n%s\nwant:\n%s", got, want)
	}
	commands := strings.Count(string(embedded), `"command":`)
	if n := strings.Count(want, cfgCodex.HookGuard); n == 0 || n != commands {
		t.Fatalf("%d guards for %d commands", n, commands)
	}
}

func TestDeploy_FreshProjectCreatesAllArtifacts(t *testing.T) {
	withTempProjectDir(t)
	wantBin := fakeCtxOnPath(t)

	var buf bytes.Buffer
	if err := Deploy(testCmd(&buf)); err != nil {
		t.Fatalf("Deploy: %v", err)
	}

	wantHooks, guarded := hostHooks(t)
	if !bytes.Equal(readFile(t, cfgSetup.HooksPathAgy), wantHooks) {
		t.Fatal("hooks.json is not the embedded manifest for this host")
	}
	if warned := unguardedWarned(buf.String()); warned == guarded {
		t.Errorf("guarded=%v, unguarded warning=%v:\n%s",
			guarded, warned, buf.String())
	}

	mcpData := readFile(t, mcpConfigPath())
	var mcpCfg struct {
		MCPServers map[string]struct {
			Command string   `json:"command"`
			Args    []string `json:"args"`
		} `json:"mcpServers"`
	}
	if unmarshalErr := json.Unmarshal(mcpData, &mcpCfg); unmarshalErr != nil {
		t.Fatalf("unmarshal mcp_config.json: %v", unmarshalErr)
	}
	server, ok := mcpCfg.MCPServers["ctx"]
	if !ok || server.Command != wantBin {
		t.Fatalf("mcp_config.json ctx command, want %s: %s", wantBin, mcpData)
	}

	if _, statErr := os.Stat(cfgHook.FileAgentsMd); statErr != nil {
		t.Fatal("AGENTS.md not created")
	}

	skills, err := agent.CodexSkills()
	if err != nil {
		t.Fatal(err)
	}
	if len(skills) == 0 {
		t.Fatal("no embedded Antigravity skills")
	}
	for name, content := range skills {
		if !bytes.Equal(readFile(t, skillPath(name)), content) {
			t.Fatalf("skill %s not deployed verbatim", name)
		}
	}

	out := buf.String()
	if !strings.Contains(out, "Antigravity will now:") {
		t.Fatalf("summary missing in output:\n%s", out)
	}
	// The unguarded warning was checked above; nothing else may warn.
	rest := strings.ReplaceAll(
		out, desc.Text(text.DescKeyWriteHookAgyUnguarded), "",
	)
	if strings.Contains(rest, "skipped") || strings.Contains(rest, "warning") {
		t.Fatalf("fresh deploy reported skips or warnings:\n%s", out)
	}
}

func TestDeploy_RefreshesStaleMCPEntry(t *testing.T) {
	withTempProjectDir(t)
	wantBin := fakeCtxOnPath(t)
	seedFile(t, mcpConfigPath(), []byte(`{"mcpServers":{"ctx":{`+
		`"command":"ctx","args":["mcp","serve"],"env":{"CTX_TEST":"1"}}}}`))

	var buf bytes.Buffer
	if err := Deploy(testCmd(&buf)); err != nil {
		t.Fatalf("Deploy: %v", err)
	}
	var cfg struct {
		MCPServers map[string]struct {
			Command string            `json:"command"`
			Env     map[string]string `json:"env"`
		} `json:"mcpServers"`
	}
	if err := json.Unmarshal(readFile(t, mcpConfigPath()), &cfg); err != nil {
		t.Fatal(err)
	}
	server := cfg.MCPServers["ctx"]
	if server.Command != wantBin {
		t.Fatalf("command = %q, want %q", server.Command, wantBin)
	}
	if server.Env["CTX_TEST"] != "1" {
		t.Fatal("user env on the ctx entry dropped")
	}
	if !strings.Contains(buf.String(), mcpConfigPath()+" (merged)") {
		t.Fatalf("expected merged line for mcp_config.json, got: %s",
			buf.String())
	}
}

// A config the user made private because it holds tokens: the rewrite
// must not widen it.
func TestEnsureMCPConfig_KeepsFileMode(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permission bits")
	}
	withTempProjectDir(t)
	seedFile(t, mcpConfigPath(),
		[]byte(`{"mcpServers":{"other":{"command":"x"}}}`))
	if err := os.Chmod(mcpConfigPath(), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := ensureMCPConfig(testCmd(&bytes.Buffer{})); err != nil {
		t.Fatalf("ensureMCPConfig: %v", err)
	}
	info, err := os.Stat(mcpConfigPath())
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Errorf("mcp_config.json mode = %o, want 0600", got)
	}
	if !bytes.Contains(readFile(t, mcpConfigPath()), []byte(`"ctx"`)) {
		t.Fatal("ctx server not added")
	}
}

func TestEnsureMCPConfig_NewFileIsPrivate(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permission bits")
	}
	withTempProjectDir(t)

	if err := ensureMCPConfig(testCmd(&bytes.Buffer{})); err != nil {
		t.Fatalf("ensureMCPConfig: %v", err)
	}
	info, err := os.Stat(mcpConfigPath())
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Errorf("new mcp_config.json mode = %o, want 0600", got)
	}
}

func TestDeploy_SecondRunIsIdempotent(t *testing.T) {
	withTempProjectDir(t)

	if err := Deploy(testCmd(&bytes.Buffer{})); err != nil {
		t.Fatalf("first Deploy: %v", err)
	}
	hooks := readFile(t, cfgSetup.HooksPathAgy)
	mcp := readFile(t, mcpConfigPath())
	agents := readFile(t, cfgHook.FileAgentsMd)
	skill := readFile(t, skillPath("ctx-agent"))

	var buf bytes.Buffer
	if err := Deploy(testCmd(&buf)); err != nil {
		t.Fatalf("second Deploy: %v", err)
	}
	if !bytes.Equal(hooks, readFile(t, cfgSetup.HooksPathAgy)) {
		t.Fatal("hooks.json rewritten on second run")
	}
	if !bytes.Equal(mcp, readFile(t, mcpConfigPath())) {
		t.Fatal("mcp_config.json rewritten on second run")
	}
	if !bytes.Equal(agents, readFile(t, cfgHook.FileAgentsMd)) {
		t.Fatal("AGENTS.md rewritten on second run")
	}
	if !bytes.Equal(skill, readFile(t, skillPath("ctx-agent"))) {
		t.Fatal("skill rewritten on second run")
	}

	out := buf.String()
	for _, path := range []string{
		cfgSetup.HooksPathAgy, mcpConfigPath(), skillPath("ctx-agent"),
	} {
		if !strings.Contains(out, path+" (up to date, skipped)") {
			t.Fatalf("expected skip line for %s:\n%s", path, out)
		}
	}
}

func TestDeploy_PreservesForeignHookGroup(t *testing.T) {
	withTempProjectDir(t)

	foreign := []byte(`{
  "other-tool": {
    "SessionStart": []
  }
}`)
	seedFile(t, cfgSetup.HooksPathAgy, foreign)

	var buf bytes.Buffer
	if err := Deploy(testCmd(&buf)); err != nil {
		t.Fatalf("Deploy: %v", err)
	}

	var parsed map[string]json.RawMessage
	if err := json.Unmarshal(readFile(t, cfgSetup.HooksPathAgy), &parsed); err != nil {
		t.Fatal(err)
	}
	if _, ok := parsed["other-tool"]; !ok {
		t.Fatal("other-tool hook group was deleted")
	}
	if _, ok := parsed["ctx"]; !ok {
		t.Fatal("ctx hook group was not added")
	}
	if !strings.Contains(buf.String(), "(merged)") {
		t.Fatalf("expected merged notice:\n%s", buf.String())
	}
}

func TestDeploy_InvalidJSONLeftUntouched(t *testing.T) {
	withTempProjectDir(t)
	broken := []byte("{not json")
	seedFile(t, cfgSetup.HooksPathAgy, broken)
	seedFile(t, mcpConfigPath(), broken)

	var buf bytes.Buffer
	if err := Deploy(testCmd(&buf)); err != nil {
		t.Fatalf("Deploy must warn, not fail: %v", err)
	}
	for _, path := range []string{cfgSetup.HooksPathAgy, mcpConfigPath()} {
		if !bytes.Equal(readFile(t, path), broken) {
			t.Fatalf("invalid %s was modified", path)
		}
		if !strings.Contains(buf.String(), "! "+path+": ") {
			t.Fatalf("expected a warning naming %s:\n%s", path, buf.String())
		}
	}
	if _, statErr := os.Stat(cfgHook.FileAgentsMd); statErr != nil {
		t.Fatal("AGENTS.md not deployed after the warnings")
	}
}

func TestDeploySkills_RefreshesStaleManagedSkill(t *testing.T) {
	withTempProjectDir(t)
	target := skillPath("ctx-agent")
	seedFile(t, target, []byte("---\nname: ctx-agent\n---\nstale body\n"))

	var buf bytes.Buffer
	if err := deploySkills(testCmd(&buf)); err != nil {
		t.Fatalf("deploySkills: %v", err)
	}
	skills, _ := agent.CodexSkills()
	if !bytes.Equal(readFile(t, target), skills["ctx-agent"]) {
		t.Fatal("stale managed skill not refreshed")
	}
	if strings.Contains(buf.String(), target+" (up to date") {
		t.Fatalf("expected refresh, got skip:\n%s", buf.String())
	}
}

func TestDeploySkills_RejectsForeignSkill(t *testing.T) {
	withTempProjectDir(t)
	target := skillPath("ctx-agent")
	foreign := []byte("---\nname: foreign-skill\n---\nbody\n")
	seedFile(t, target, foreign)

	var buf bytes.Buffer
	if err := deploySkills(testCmd(&buf)); err != nil {
		t.Fatalf("deploySkills: %v", err)
	}
	if !bytes.Equal(readFile(t, target), foreign) {
		t.Fatal("foreign skill overwritten")
	}
	if !strings.Contains(buf.String(), target+" (not ctx-managed, skipped)") {
		t.Fatalf("expected rejection notice:\n%s", buf.String())
	}
	if _, statErr := os.Stat(skillPath("ctx-remember")); statErr != nil {
		t.Fatal("sibling skill not deployed after rejection")
	}
}

func TestDeploySkills_RejectsSymlinkTarget(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink behavior varies on Windows in this environment")
	}
	withTempProjectDir(t)
	target := skillPath("ctx-agent")
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		t.Fatal(err)
	}
	realFile := filepath.Join(t.TempDir(), "outside.md")
	if err := os.WriteFile(realFile, []byte("secret"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(realFile, target); err != nil {
		t.Fatal(err)
	}
	if err := deploySkills(testCmd(&bytes.Buffer{})); err == nil {
		t.Fatal("expected symlink rejection, got nil")
	}
}

func TestDeploy_PluginEnabledShortCircuitsToAgentsMd(t *testing.T) {
	withTempProjectDir(t)
	pluginFile := filepath.Join(
		agy.ConfigDir(), cfgAgy.DirPlugins, cfgAgy.PluginName, cfgAsset.FilePluginJSON,
	)
	seedFile(t, pluginFile, []byte(`{"name":"ctx"}`))

	var buf bytes.Buffer
	if err := Deploy(testCmd(&buf)); err != nil {
		t.Fatalf("Deploy: %v", err)
	}
	if _, statErr := os.Stat(cfgHook.FileAgentsMd); statErr != nil {
		t.Fatal("AGENTS.md not deployed in plugin mode")
	}
	for _, path := range []string{
		cfgSetup.HooksPathAgy, mcpConfigPath(), cfgSetup.SkillsPathAgy,
	} {
		if _, statErr := os.Stat(path); statErr == nil {
			t.Fatalf("%s deployed although plugin is enabled", path)
		}
	}
	if !strings.Contains(buf.String(), "plugin is enabled") {
		t.Fatalf("expected plugin-active notice:\n%s", buf.String())
	}
}

func TestDeploy_PluginDisabledDeploysEverything(t *testing.T) {
	withTempProjectDir(t)
	pluginFile := filepath.Join(
		agy.ConfigDir(), cfgAgy.DirPlugins, cfgAgy.PluginName, cfgAsset.FilePluginJSON,
	)
	seedFile(t, pluginFile, []byte(`{"name":"ctx","disabled":true}`))

	if err := Deploy(testCmd(&bytes.Buffer{})); err != nil {
		t.Fatalf("Deploy: %v", err)
	}
	if _, statErr := os.Stat(cfgSetup.HooksPathAgy); statErr != nil {
		t.Fatal("hooks.json not deployed although plugin is disabled")
	}
}

// An Antigravity config.json that does not parse hides whether the
// plugin is enabled: setup must deploy the project-local hooks and
// warn, not assume the plugin covers them.
func TestDeploy_UnparsableConfigJSONDeploysEverything(t *testing.T) {
	withTempProjectDir(t)
	pluginFile := filepath.Join(
		agy.ConfigDir(), cfgAgy.DirPlugins, cfgAgy.PluginName,
		cfgAsset.FilePluginJSON,
	)
	seedFile(t, pluginFile, []byte(`{"name":"ctx"}`))
	seedFile(
		t, filepath.Join(agy.ConfigDir(), cfgAgy.FileConfigJSON),
		[]byte(`{"plugins":{"ctx":{"enabled":false,}}}`),
	)
	var warned bytes.Buffer
	t.Cleanup(logWarn.SetSink(&warned))

	var buf bytes.Buffer
	if err := Deploy(testCmd(&buf)); err != nil {
		t.Fatalf("Deploy: %v", err)
	}
	if _, statErr := os.Stat(cfgSetup.HooksPathAgy); statErr != nil {
		t.Fatal("hooks.json not deployed although config.json is unparsable")
	}
	if strings.Contains(buf.String(), "plugin is enabled") {
		t.Fatalf("plugin-active notice for unknown plugin state:\n%s",
			buf.String())
	}
	if !strings.Contains(warned.String(), cfgAgy.FileConfigJSON) {
		t.Fatalf("expected a config.json warning, got %q", warned.String())
	}
}

// embeddedSkillTree maps each embedded Codex skill file, as a path
// below the skills root, to its bytes.
func embeddedSkillTree(t *testing.T) map[string][]byte {
	t.Helper()
	skills, err := agent.CodexSkills()
	if err != nil {
		t.Fatal(err)
	}
	refs, err := agent.SkillReferences(cfgAsset.DirCodexSkills)
	if err != nil {
		t.Fatal(err)
	}
	tree := make(map[string][]byte)
	for name, content := range skills {
		tree[filepath.Join(name, cfgHook.FileSKILLMd)] = content
		for ref, refContent := range refs[name] {
			tree[filepath.Join(name, cfgAsset.DirReferences, ref)] = refContent
		}
	}
	return tree
}

// deployedSkillTree maps every file under the project's skills
// directory, as a path below it, to its bytes.
func deployedSkillTree(t *testing.T) map[string][]byte {
	t.Helper()
	root := filepath.Clean(cfgSetup.SkillsPathAgy)
	tree := make(map[string][]byte)
	walkErr := filepath.WalkDir(
		root, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			rel, relErr := filepath.Rel(root, p)
			if relErr != nil {
				return relErr
			}
			tree[rel] = readFile(t, p)
			return nil
		},
	)
	if walkErr != nil {
		t.Fatal(walkErr)
	}
	return tree
}

// TestDeploy_AlongsideCodex runs setup agy, setup codex, then setup
// agy again in one project. Both tools deploy into .agents/skills,
// so after every run the directory must hold exactly the embedded
// skill tree (no rewritten bodies, no orphaned references), and
// AGENTS.md must hold one ctx block.
func TestDeploy_AlongsideCodex(t *testing.T) {
	withTempProjectDir(t)
	t.Setenv(cfgCodex.EnvHome, t.TempDir())
	want := embeddedSkillTree(t)

	for i, deploy := range []func(*cobra.Command) error{
		Deploy, coreCodex.Deploy, Deploy,
	} {
		if err := deploy(testCmd(&bytes.Buffer{})); err != nil {
			t.Fatalf("run %d: %v", i, err)
		}
		got := deployedSkillTree(t)
		for rel, content := range want {
			if !bytes.Equal(got[rel], content) {
				t.Errorf("run %d: %s differs from the embedded tree", i, rel)
			}
		}
		for rel := range got {
			if _, ok := want[rel]; !ok {
				t.Errorf("run %d: %s is left over, not embedded", i, rel)
			}
		}
	}

	agentsMd, err := agent.AgentsMd()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(readFile(t, cfgHook.FileAgentsMd), agentsMd) {
		t.Fatal("AGENTS.md is not the single embedded ctx block")
	}
}
