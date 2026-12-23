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
		"/", "//", "/.", "./a", "...", " ", ". ", "a.", "a ",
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

// "/" joined to the skills directory is the skills directory:
// removing it would delete every installed skill.
func TestRemoveRejectsSeparatorOnlyName(t *testing.T) {
	skillsDir := filepath.Join(t.TempDir(), ".context", "skills")
	for _, name := range []string{"a", "b"} {
		writeSkill(t, filepath.Join(skillsDir, name), name, "body")
	}
	for _, name := range []string{"/", "//", "/."} {
		if err := Remove(skillsDir, name); err == nil {
			t.Errorf("Remove(%q) succeeded", name)
		}
		if _, err := Load(skillsDir, name); err == nil {
			t.Errorf("Load(%q) succeeded", name)
		}
	}
	for _, name := range []string{"a", "b"} {
		if _, err := Load(skillsDir, name); err != nil {
			t.Errorf("skill %q did not survive: %v", name, err)
		}
	}
}

// A relative source, or a link to it, is the same directory as its
// absolute path. Installing the project root must be refused in
// every spelling, and must leave an installed skill alone.
func TestInstallRefusesProjectRootInAnySpelling(t *testing.T) {
	root := t.TempDir()
	skillsDir := filepath.Join(root, ".context", "skills")
	installed := filepath.Join(skillsDir, "a")
	writeSkill(t, installed, "a", "installed body")
	writeSkill(t, root, "a", "root body")
	link := filepath.Join(root, "rootlink")
	linked := os.Symlink(root, link) == nil
	t.Chdir(root)

	sources := []string{".", "./", root}
	if linked {
		sources = append(sources, "rootlink", link)
	}
	for _, source := range sources {
		if _, err := Install(source, skillsDir); err == nil {
			t.Errorf("Install(%q) accepted the project root", source)
		}
		assertSkillBody(t, installed, "a", "installed body")
		assertNoStage(t, skillsDir)
	}
	// The skills directory itself may also be given relative.
	if _, err := Install(".", filepath.Join(".context", "skills")); err == nil {
		t.Error("Install accepted a relative skills directory under the source")
	}
	assertSkillBody(t, installed, "a", "installed body")
}

// Installing a skill from its own installed directory used to
// truncate each file before reading it.
func TestInstallRefusesInstalledCopyAsSource(t *testing.T) {
	root := t.TempDir()
	skillsDir := filepath.Join(root, ".context", "skills")
	installed := filepath.Join(skillsDir, "a")
	writeSkill(t, installed, "a", "installed body")
	nested := filepath.Join(installed, "nested")
	writeSkill(t, nested, "a", "nested body")
	t.Chdir(root)

	for _, source := range []string{
		installed, filepath.Join(".context", "skills", "a"), nested,
	} {
		if _, err := Install(source, skillsDir); err == nil {
			t.Errorf("Install(%q) accepted the installed copy", source)
		}
		assertSkillBody(t, installed, "a", "installed body")
		assertSkillBody(t, nested, "a", "nested body")
	}

	// Another installed skill is a fine source for a new name.
	other := filepath.Join(skillsDir, "other")
	writeSkill(t, other, "copy", "other body")
	if _, err := Install(other, skillsDir); err != nil {
		t.Fatalf("Install from a sibling skill: %v", err)
	}
	assertSkillBody(t, filepath.Join(skillsDir, "copy"), "copy", "other body")
}

// A reinstall replaces the skill, and a failed one leaves the
// installed skill as it was.
func TestInstallReplacesOnlyWhenTheCopyCompletes(t *testing.T) {
	root := t.TempDir()
	skillsDir := filepath.Join(root, ".context", "skills")
	installed := filepath.Join(skillsDir, "a")
	writeSkill(t, installed, "a", "old body")
	stale := filepath.Join(installed, "stale.md")
	if err := os.WriteFile(stale, []byte("stale"), 0o644); err != nil {
		t.Fatal(err)
	}

	source := filepath.Join(root, "src")
	writeSkill(t, source, "a", "new body")
	locked := filepath.Join(source, "locked.md")
	if err := os.WriteFile(locked, []byte("x"), 0o000); err != nil {
		t.Fatal(err)
	}
	if _, err := os.ReadFile(locked); err == nil {
		t.Skip("file permissions are not enforced here")
	}
	if _, err := Install(source, skillsDir); err == nil {
		t.Fatal("Install succeeded with an unreadable source file")
	}
	assertSkillBody(t, installed, "a", "old body")
	if _, err := os.Stat(stale); err != nil {
		t.Errorf("a failed install changed the installed skill: %v", err)
	}
	assertNoStage(t, skillsDir)

	if err := os.Remove(locked); err != nil {
		t.Fatal(err)
	}
	if _, err := Install(source, skillsDir); err != nil {
		t.Fatalf("Install: %v", err)
	}
	assertSkillBody(t, installed, "a", "new body")
	if _, err := os.Stat(stale); err == nil {
		t.Error("a file of the replaced skill is still installed")
	}
	assertNoStage(t, skillsDir)
}

// writeSkill creates dir with a SKILL.md naming the skill.
func writeSkill(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	manifest := "---\nname: " + name + "\n---\n\n" + body + "\n"
	if err := os.WriteFile(
		filepath.Join(dir, "SKILL.md"), []byte(manifest), 0o644,
	); err != nil {
		t.Fatal(err)
	}
}

// assertSkillBody fails unless dir holds the manifest writeSkill
// wrote for name and body.
func assertSkillBody(t *testing.T, dir, name, body string) {
	t.Helper()
	want := "---\nname: " + name + "\n---\n\n" + body + "\n"
	data, err := os.ReadFile(filepath.Join(dir, "SKILL.md"))
	if err != nil || string(data) != want {
		t.Errorf("%s: manifest = %q (err %v), want %q", dir, data, err, want)
	}
}

// assertNoStage fails when an install left a staging or retired
// directory behind.
func assertNoStage(t *testing.T, skillsDir string) {
	t.Helper()
	entries, err := os.ReadDir(skillsDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.Name()[0] == '.' {
			t.Errorf("install left %s behind", entry.Name())
		}
	}
}

// The manifest is read through a link but a link is never copied,
// so a source whose SKILL.md is a link yields a copy that is not a
// skill. It must not take an installed skill's place.
func TestInstallRefusesLinkedManifest(t *testing.T) {
	root := t.TempDir()
	skillsDir := filepath.Join(root, ".context", "skills")
	installed := filepath.Join(skillsDir, "a")
	writeSkill(t, installed, "a", "installed body")
	writeSkill(t, filepath.Join(root, "real"), "a", "linked body")
	source := filepath.Join(root, "src")
	if err := os.MkdirAll(source, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(
		filepath.Join(root, "real", "SKILL.md"),
		filepath.Join(source, "SKILL.md"),
	); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if _, err := Install(source, skillsDir); err == nil {
		t.Error("Install accepted a source whose manifest is a link")
	}
	assertSkillBody(t, installed, "a", "installed body")
	assertNoStage(t, skillsDir)
}

// On a filesystem that ignores case, a source spelled in another
// case is still the installed skill or the project root.
func TestInstallGuardsIgnoreCaseWhereTheFilesystemDoes(t *testing.T) {
	root := filepath.Join(t.TempDir(), "proj")
	skillsDir := filepath.Join(root, ".context", "skills")
	installed := filepath.Join(skillsDir, "a")
	writeSkill(t, installed, "a", "installed body")
	nested := filepath.Join(installed, "nested")
	writeSkill(t, nested, "a", "nested body")
	writeSkill(t, root, "a", "root body")
	upper := filepath.Join(filepath.Dir(root), "PROJ")
	if _, err := os.Stat(upper); err != nil {
		t.Skip("the filesystem is case-sensitive")
	}
	for _, source := range []string{
		upper, filepath.Join(skillsDir, "A", "nested"),
		filepath.Join(upper, ".context", "skills", "a"),
	} {
		if _, err := Install(source, skillsDir); err == nil {
			t.Errorf("Install(%q) was accepted", source)
		}
		assertSkillBody(t, installed, "a", "installed body")
		assertSkillBody(t, nested, "a", "nested body")
		assertNoStage(t, skillsDir)
	}
}

// What an interrupted install leaves under the skills directory
// must not stop the skills from being listed.
func TestLoadAllSkipsInstallLeftovers(t *testing.T) {
	skillsDir := filepath.Join(t.TempDir(), "skills")
	writeSkill(t, filepath.Join(skillsDir, "a"), "a", "body")
	for _, leftover := range []string{".install-CRASHED", ".install-X.old"} {
		if err := os.MkdirAll(
			filepath.Join(skillsDir, leftover), 0o755,
		); err != nil {
			t.Fatal(err)
		}
	}
	skills, err := LoadAll(skillsDir)
	if err != nil {
		t.Fatalf("LoadAll: %v", err)
	}
	if len(skills) != 1 || skills[0].Name != "a" {
		t.Errorf("LoadAll = %v, want only skill a", skills)
	}
}

// A file where the skill's directory belongs is not written over.
func TestInstallRefusesFileAtDestination(t *testing.T) {
	root := t.TempDir()
	skillsDir := filepath.Join(root, "skills")
	if err := os.MkdirAll(skillsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(skillsDir, "a")
	if err := os.WriteFile(dest, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(root, "src")
	writeSkill(t, source, "a", "body")
	if _, err := Install(source, skillsDir); err == nil {
		t.Error("Install replaced a file with a skill")
	}
	if data, err := os.ReadFile(dest); err != nil || string(data) != "keep" {
		t.Errorf("the file changed: %q (err %v)", data, err)
	}
}
