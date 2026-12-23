//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package gate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/assets/read/lookup"
	"github.com/ActiveMemory/ctx/internal/config/cli"
	"github.com/ActiveMemory/ctx/internal/config/ctx"
	"github.com/ActiveMemory/ctx/internal/rc"
)

func TestMain(m *testing.M) {
	lookup.Init()
	os.Exit(m.Run())
}

func runnable() *cobra.Command {
	return &cobra.Command{
		Use:  "work",
		RunE: func(*cobra.Command, []string) error { return nil },
	}
}

// project makes the working directory a temp dir and returns it.
func project(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	t.Chdir(root)
	rc.Reset()
	t.Cleanup(rc.Reset)
	return root
}

func initContext(t *testing.T, root string) {
	t.Helper()
	dir := filepath.Join(root, ".context")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range ctx.FilesRequired {
		if err := os.WriteFile(
			filepath.Join(dir, name), []byte("# x\n"), 0o644,
		); err != nil {
			t.Fatal(err)
		}
	}
}

func TestCheckExemptCommands(t *testing.T) {
	project(t) // no .context/, no .git/

	hidden := runnable()
	hidden.Hidden = true

	annotated := runnable()
	annotated.Annotations = map[string]string{
		cli.AnnotationSkipInit: cli.AnnotationTrue,
	}

	completion := &cobra.Command{Use: cli.CmdCompletion}
	shell := runnable()
	completion.AddCommand(shell)

	group := &cobra.Command{Use: "group"}

	for name, c := range map[string]*cobra.Command{
		"hidden": hidden, "annotated": annotated,
		"completion child": shell, "grouping": group,
	} {
		if err := Check(c); err != nil {
			t.Errorf("%s command was gated: %v", name, err)
		}
	}
	if !hidden.SilenceUsage {
		t.Error("a hidden command must have its usage silenced")
	}
}

func TestCheckRequiresContextInitAndGit(t *testing.T) {
	root := project(t)

	c := runnable()
	if err := Check(c); err == nil {
		t.Fatal("passed without a context directory")
	}
	if !c.SilenceUsage {
		t.Error("an actionable gate error must silence usage")
	}

	if err := os.MkdirAll(filepath.Join(root, ".context"), 0o755); err != nil {
		t.Fatal(err)
	}
	rc.Reset()
	if err := Check(runnable()); err == nil {
		t.Fatal("passed with an uninitialized context directory")
	}

	initContext(t, root)
	rc.Reset()
	err := Check(runnable())
	if err == nil {
		t.Fatal("passed without a git tree")
	}
	if !strings.Contains(err.Error(), "git") {
		t.Errorf("error does not mention git: %v", err)
	}

	if err := os.MkdirAll(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := Check(runnable()); err != nil {
		t.Errorf("gated an initialized project in a git tree: %v", err)
	}
}
