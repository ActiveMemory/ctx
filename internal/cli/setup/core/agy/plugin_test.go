//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package agy

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ActiveMemory/ctx/internal/agy"
	"github.com/ActiveMemory/ctx/internal/assets/read/agent"
	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	cfgAgy "github.com/ActiveMemory/ctx/internal/config/agy"
	cfgAsset "github.com/ActiveMemory/ctx/internal/config/asset"
	"github.com/ActiveMemory/ctx/internal/config/dir"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	cfgHook "github.com/ActiveMemory/ctx/internal/config/hook"
	cfgSetup "github.com/ActiveMemory/ctx/internal/config/setup"
)

func installedPluginDir() string {
	return filepath.Join(
		agy.ConfigDir(), cfgAgy.DirPlugins, cfgAgy.PluginName,
	)
}

func embeddedPlugin(t *testing.T) map[string][]byte {
	t.Helper()
	files, err := agent.AgyPluginFiles()
	if err != nil || len(files) == 0 {
		t.Fatalf("AgyPluginFiles: %d files, %v", len(files), err)
	}
	return files
}

func TestDeployPlugin_PreviewWritesNothing(t *testing.T) {
	withTempProjectDir(t)
	var out bytes.Buffer
	if err := DeployPlugin(testCmd(&out), false); err != nil {
		t.Fatalf("DeployPlugin: %v", err)
	}
	if _, err := os.Stat(installedPluginDir()); !os.IsNotExist(err) {
		t.Fatalf("preview created %s (stat err %v)", installedPluginDir(), err)
	}
	if !strings.Contains(out.String(), installedPluginDir()) {
		t.Errorf("preview does not name the target:\n%s", out.String())
	}
}

func TestDeployPlugin_WritesEmbeddedTreeAndIsIdempotent(t *testing.T) {
	withTempProjectDir(t)
	files := embeddedPlugin(t)
	wantHooks, guarded := hostHooks(t)
	var first bytes.Buffer
	if err := DeployPlugin(testCmd(&first), true); err != nil {
		t.Fatalf("first DeployPlugin: %v", err)
	}
	if warned := unguardedWarned(first.String()); warned == guarded {
		t.Errorf("guarded=%v, unguarded warning=%v:\n%s",
			guarded, warned, first.String())
	}
	for rel, want := range files {
		if rel == cfgAsset.FileHooksJSON {
			want = wantHooks
		}
		got := readFile(t, filepath.Join(installedPluginDir(), rel))
		if !bytes.Equal(got, want) {
			t.Errorf("%s differs from the embedded copy", rel)
		}
	}
	if !agy.PluginEnabled(agy.ConfigDir()) {
		t.Error("written plugin is not detected as installed and enabled")
	}

	var out bytes.Buffer
	if err := DeployPlugin(testCmd(&out), true); err != nil {
		t.Fatalf("second DeployPlugin: %v", err)
	}
	want := fmt.Sprintf(desc.Text(text.DescKeyWriteHookAgyPluginWritten),
		installedPluginDir(), 0, len(files), 0)
	if !strings.Contains(out.String(), want) {
		t.Errorf("second run: want %q in:\n%s", want, out.String())
	}
}

func TestDeployPlugin_PrunesStaleSkillsOnly(t *testing.T) {
	withTempProjectDir(t)
	skills := filepath.Join(installedPluginDir(), dir.Skills)
	staleSkill := filepath.Join(skills, "ctx-gone", cfgHook.FileSKILLMd)
	staleRef := filepath.Join(
		skills, "ctx-remember", "references", "gone.md",
	)
	sidecar := filepath.Join(installedPluginDir(), "sidecars", "keep.json")
	for _, p := range []string{staleSkill, staleRef, sidecar} {
		seedFile(t, p, []byte("x"))
	}

	if err := DeployPlugin(testCmd(&bytes.Buffer{}), true); err != nil {
		t.Fatalf("DeployPlugin: %v", err)
	}
	gone := []string{staleSkill, filepath.Dir(staleSkill), staleRef}
	for _, p := range gone {
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Errorf("%s not pruned (stat err %v)", p, err)
		}
	}
	if _, err := os.Stat(sidecar); err != nil {
		t.Errorf("file outside skills/ was removed: %v", err)
	}
}

func TestDeployPlugin_KeepsDisabledChoice(t *testing.T) {
	withTempProjectDir(t)
	cfg := filepath.Join(agy.ConfigDir(), cfgAgy.FileConfigJSON)
	choice := []byte(`{"plugins":{"ctx":{"enabled":false}}}`)
	seedFile(t, cfg, choice)

	var out bytes.Buffer
	if err := DeployPlugin(testCmd(&out), true); err != nil {
		t.Fatalf("DeployPlugin: %v", err)
	}
	if !bytes.Equal(readFile(t, cfg), choice) {
		t.Error("config.json was modified")
	}
	hint := desc.Text(text.DescKeyWriteHookAgyPluginNotEnabled)
	if !strings.Contains(out.String(), hint) {
		t.Errorf("no enable hint %q in:\n%s", hint, out.String())
	}
}

func TestDeployPlugin_WarnsWhenProjectRouteAlsoConfigured(t *testing.T) {
	withTempProjectDir(t)
	warning := desc.Text(text.DescKeyWriteHookAgyProjectAlso)

	var alone bytes.Buffer
	if err := DeployPlugin(testCmd(&alone), true); err != nil {
		t.Fatalf("DeployPlugin: %v", err)
	}
	if strings.Contains(alone.String(), warning) {
		t.Errorf("warning without a project route:\n%s", alone.String())
	}

	seedFile(t, cfgSetup.HooksPathAgy, []byte(`{"ctx":{}}`))
	var withProject bytes.Buffer
	if err := DeployPlugin(testCmd(&withProject), true); err != nil {
		t.Fatalf("DeployPlugin: %v", err)
	}
	if !strings.Contains(withProject.String(), warning) {
		t.Errorf("no coexistence warning:\n%s", withProject.String())
	}
}

func TestDeployPlugin_RefusesLinkOrFileAsPluginDir(t *testing.T) {
	cases := map[string]func(t *testing.T, target string){
		"file": func(t *testing.T, _ string) {
			seedFile(t, installedPluginDir(), []byte("x"))
		},
		"symlink": func(t *testing.T, target string) {
			if err := os.MkdirAll(
				filepath.Dir(installedPluginDir()), 0o755,
			); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(target, installedPluginDir()); err != nil {
				t.Skipf("symlink not permitted here: %v", err)
			}
		},
	}
	for name, setup := range cases {
		t.Run(name, func(t *testing.T) {
			withTempProjectDir(t)
			checkout := t.TempDir()
			setup(t, checkout)

			err := DeployPlugin(testCmd(&bytes.Buffer{}), true)
			if err == nil {
				t.Fatal("DeployPlugin wrote through a non-directory")
			}
			if entries, _ := os.ReadDir(checkout); len(entries) != 0 {
				t.Errorf("link target was written: %d entries",
					len(entries))
			}
		})
	}
}
