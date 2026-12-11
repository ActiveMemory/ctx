//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package loop

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/ActiveMemory/ctx/internal/assets/read/lookup"
	"github.com/ActiveMemory/ctx/internal/assets/tpl"
	cfgLoop "github.com/ActiveMemory/ctx/internal/config/loop"
)

// TestLoopCommand tests the loop command.
func TestLoopCommand(t *testing.T) {
	lookup.Init()
	tmpDir, err := os.MkdirTemp("", "cli-loop-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	origDir, _ := os.Getwd()
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("failed to chdir: %v", err)
	}
	defer func() { _ = os.Chdir(origDir) }()

	// Create the default prompt file at .context/loop.md
	if err := os.MkdirAll(".context", 0750); err != nil {
		t.Fatalf("failed to create context dir: %v", err)
	}
	loopPath := ".context/loop.md"
	if err := os.WriteFile(loopPath, []byte("# Test Prompt\n"), 0600); err != nil {
		t.Fatalf("failed to create loop.md: %v", err)
	}

	// Test loop command
	loopCmd := Cmd()
	loopCmd.SetArgs([]string{"--tool", "generic"})
	if err := loopCmd.Execute(); err != nil {
		t.Fatalf("loop command failed: %v", err)
	}

	// Verify loop.sh was created
	if _, err := os.Stat("loop.sh"); os.IsNotExist(err) {
		t.Error("loop.sh was not created")
	}

	// Test invalid regime rejection
	invalidRegimeCmd := Cmd()
	invalidRegimeCmd.SetArgs([]string{"--regime", "bogus"})
	if err := invalidRegimeCmd.Execute(); err == nil || !strings.Contains(err.Error(), "invalid loop regime") {
		t.Fatalf("expected invalid loop regime error, got %v", err)
	}

	// Test negative --max-turns rejection
	negTurnsCmd := Cmd()
	negTurnsCmd.SetArgs([]string{
		"--regime", "sac", "--max-turns", "-1", "--output", "neg.sh",
	})
	if err := negTurnsCmd.Execute(); err == nil || !strings.Contains(err.Error(), "--max-turns must be non-negative") {
		t.Fatalf("expected negative max-turns error, got %v", err)
	}
	if _, statErr := os.Stat("neg.sh"); !os.IsNotExist(statErr) {
		t.Error("script written despite negative --max-turns")
	}

	// sac caps claude at the default when --max-turns is omitted;
	// an explicit --max-turns 0 turns the cap off in every regime.
	capped := fmt.Sprintf(
		tpl.LoopCmdClaudeIterPromptMaxTurns, cfgLoop.DefaultSACMaxTurns,
	)
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"--regime", "sac"}, capped},
		{[]string{"--regime", "sac", "--max-turns", "0"},
			tpl.LoopCmdClaudeIterPrompt},
		{[]string{"--regime", "eocc"}, tpl.LoopCmdClaudeIterPrompt},
		{[]string{"--regime", "eocc", "--max-turns", "0"},
			tpl.LoopCmdClaudeIterPrompt},
	} {
		turnsCmd := Cmd()
		turnsCmd.SetArgs(append(c.args, "--output", "turns.sh"))
		if err := turnsCmd.Execute(); err != nil {
			t.Fatalf("%v: %v", c.args, err)
		}
		data, readErr := os.ReadFile("turns.sh")
		if readErr != nil {
			t.Fatalf("%v: %v", c.args, readErr)
		}
		got := string(data)
		if !strings.Contains(got, "OUTPUT=$("+c.want+" 2>&1)") {
			t.Errorf("%v: script does not run %q:\n%s", c.args, c.want, got)
		}
		if c.want != capped && strings.Contains(got, "--max-turns") {
			t.Errorf("%v: script caps turns:\n%s", c.args, got)
		}
	}

	// --max-turns has no effect on tools without a turn cap: reject it
	// instead of generating a script that silently drops it.
	for _, tool := range []string{"aider", "generic"} {
		capCmd := Cmd()
		capCmd.SetArgs([]string{
			"--tool", tool, "--regime", "sac", "--max-turns", "3",
			"--output", tool + "-capped.sh",
		})
		err := capCmd.Execute()
		if err == nil || !strings.Contains(
			err.Error(), "--max-turns can only be used with --tool claude",
		) {
			t.Fatalf("%s: expected max-turns unsupported error, got %v",
				tool, err)
		}
		if _, statErr := os.Stat(tool + "-capped.sh"); !os.IsNotExist(statErr) {
			t.Errorf("%s: script written despite rejected --max-turns", tool)
		}
		zeroCmd := Cmd()
		zeroCmd.SetArgs([]string{
			"--tool", tool, "--regime", "sac", "--max-turns", "0",
			"--output", tool + "-sac.sh",
		})
		if err := zeroCmd.Execute(); err != nil {
			t.Fatalf("%s with --max-turns 0 failed: %v", tool, err)
		}
	}
}
