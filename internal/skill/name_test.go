//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package skill

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCheckName(t *testing.T) {
	for _, good := range []string{"react-patterns", "a", "a.b", "..a"} {
		if err := checkName(good); err != nil {
			t.Errorf("checkName(%q) = %v, want nil", good, err)
		}
	}
	for _, bad := range []string{
		"", ".", "..", "../..", "a/b", "../x", "/abs", "a/..", "a/",
	} {
		if err := checkName(bad); err == nil {
			t.Errorf("checkName(%q) accepted a non-folder name", bad)
		}
	}
}

// A traversing name must never reach the filesystem: removing ".."
// would delete the context directory that holds the skills.
func TestRemoveLoadInstallRejectTraversal(t *testing.T) {
	root := t.TempDir()
	skillsDir := filepath.Join(root, ".context", "skills")
	if err := os.MkdirAll(skillsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	keep := filepath.Join(root, ".context", "TASKS.md")
	if err := os.WriteFile(keep, []byte("# Tasks\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(root, "outside")
	if err := os.MkdirAll(outside, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(
		filepath.Join(outside, "SKILL.md"),
		[]byte("---\nname: ../../escaped\n---\n\nbody\n"), 0o644,
	); err != nil {
		t.Fatal(err)
	}

	for _, name := range []string{"..", ".", "../..", "../../outside"} {
		if err := Remove(skillsDir, name); err == nil {
			t.Errorf("Remove(%q) succeeded", name)
		}
		if _, err := Load(skillsDir, name); err == nil {
			t.Errorf("Load(%q) succeeded", name)
		}
	}
	for _, path := range []string{keep, skillsDir, outside} {
		if _, err := os.Stat(path); err != nil {
			t.Errorf("%s did not survive: %v", path, err)
		}
	}

	// A manifest names the destination folder; it must not escape.
	if _, err := Install(outside, skillsDir); err == nil {
		t.Error("Install accepted a manifest name that escapes")
	}
	if _, err := os.Stat(filepath.Join(root, "escaped")); err == nil {
		t.Error("Install wrote outside the skills directory")
	}
}

// A link under the skills directory can point anywhere. Load,
// remove, and install must not follow it out.
func TestSymlinkedSkillIsRefused(t *testing.T) {
	root := t.TempDir()
	skillsDir := filepath.Join(root, ".context", "skills")
	outside := filepath.Join(root, "outside")
	for _, dir := range []string{skillsDir, outside} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	manifest := "---\nname: linkout\n---\n\noutside body\n"
	outsideManifest := filepath.Join(outside, "SKILL.md")
	if err := os.WriteFile(outsideManifest, []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(
		outside, filepath.Join(skillsDir, "linkout"),
	); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}

	if _, err := Load(skillsDir, "linkout"); err == nil {
		t.Error("Load followed a symlinked skill directory")
	}
	if err := Remove(skillsDir, "linkout"); err == nil {
		t.Error("Remove followed a symlinked skill directory")
	}

	source := filepath.Join(root, "src")
	if err := os.MkdirAll(source, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(
		filepath.Join(source, "SKILL.md"),
		[]byte("---\nname: linkout\n---\n\nnew body\n"), 0o644,
	); err != nil {
		t.Fatal(err)
	}
	if _, err := Install(source, skillsDir); err == nil {
		t.Error("Install wrote through a symlinked destination")
	}
	data, err := os.ReadFile(outsideManifest)
	if err != nil || string(data) != manifest {
		t.Errorf("outside manifest changed: %q (err %v)", data, err)
	}
}

// A link inside the source is not part of the skill: its target
// must not be copied in.
func TestInstallSkipsSymlinksInSource(t *testing.T) {
	root := t.TempDir()
	skillsDir := filepath.Join(root, ".context", "skills")
	source := filepath.Join(root, "src")
	if err := os.MkdirAll(source, 0o755); err != nil {
		t.Fatal(err)
	}
	secret := filepath.Join(root, "secret.txt")
	if err := os.WriteFile(secret, []byte("s3cret"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(
		filepath.Join(source, "SKILL.md"),
		[]byte("---\nname: linky\n---\n\nbody\n"), 0o644,
	); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(secret, filepath.Join(source, "hosts.txt")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if _, err := Install(source, skillsDir); err != nil {
		t.Fatalf("Install: %v", err)
	}
	if _, err := os.Lstat(
		filepath.Join(skillsDir, "linky", "hosts.txt"),
	); err == nil {
		t.Error("a symlink's target was copied into the skill")
	}
	if _, err := os.Stat(
		filepath.Join(skillsDir, "linky", "SKILL.md"),
	); err != nil {
		t.Errorf("the manifest was not installed: %v", err)
	}
}

// Installing from a directory that contains the skills directory
// would copy the destination into itself.
func TestInstallRefusesSourceContainingSkillsDir(t *testing.T) {
	root := t.TempDir()
	skillsDir := filepath.Join(root, ".context", "skills")
	if err := os.MkdirAll(skillsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(
		filepath.Join(root, "SKILL.md"),
		[]byte("---\nname: rootskill\n---\n\nbody\n"), 0o644,
	); err != nil {
		t.Fatal(err)
	}
	if _, err := Install(root, skillsDir); err == nil {
		t.Error("Install accepted a source that contains the skills dir")
	}
	if _, err := os.Stat(filepath.Join(skillsDir, "rootskill")); err == nil {
		t.Error("a partial copy was left behind")
	}
}
