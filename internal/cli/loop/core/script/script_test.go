//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package script

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	"github.com/ActiveMemory/ctx/internal/assets/read/lookup"
	"github.com/ActiveMemory/ctx/internal/assets/tpl"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	cfgHandover "github.com/ActiveMemory/ctx/internal/config/handover"
	cfgLoop "github.com/ActiveMemory/ctx/internal/config/loop"
	"github.com/ActiveMemory/ctx/internal/config/token"
)

func TestMain(m *testing.M) {
	lookup.Init()
	os.Exit(m.Run())
}

// TestGenerateMatchesLegacy asserts the text/template-based Generate
// reproduces, byte-for-byte, the output of the pre-migration
// fmt.Sprintf composition. The golden fixtures were captured from the
// legacy code path (see git history) and cover both the iteration-cap
// on/off branch and each tool's command.
func TestGenerateMatchesLegacy(t *testing.T) {
	cases := []struct {
		name    string
		tool    string
		maxIter int
	}{
		{"claude-nomax", cfgLoop.DefaultTool, 0},
		{"claude-max", cfgLoop.DefaultTool, 5},
		{"aider-nomax", cfgLoop.ToolAider, 0},
		{"generic-max", cfgLoop.ToolGeneric, 5},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			want, readErr := os.ReadFile(
				filepath.Join("testdata", c.name+".golden"),
			)
			if readErr != nil {
				t.Fatal(readErr)
			}
			got, genErr := Generate(Opts{
				PromptFile:    "/tmp/prompt.md",
				Tool:          c.tool,
				MaxIterations: c.maxIter,
				CompletionMsg: "DONE",
			})
			if genErr != nil {
				t.Fatalf("Generate: %v", genErr)
			}
			if got != string(want) {
				t.Errorf(
					"drift:\n--- want ---\n%q\n--- got ---\n%q",
					string(want), got,
				)
			}
		})
	}
}

func TestGenerate_EoCCAndSACRegimes(t *testing.T) {
	eoccOut, err := Generate(Opts{
		PromptFile:    "/tmp/prompt.md",
		Tool:          cfgLoop.DefaultTool,
		Regime:        cfgLoop.RegimeEoCC,
		MaxIterations: 10,
		CompletionMsg: "SYSTEM_CONVERGED",
	})
	if err != nil {
		t.Fatalf("Generate EoCC: %v", err)
	}
	for _, wantSub := range []string{
		`echo "Regime: eocc"`,
		`STATE_PACKET=$(ctx agent --budget 4000 --include-handover || true)`,
		`# End-of-Conversation Compaction (EoCC) Contract`,
		`ctx handover write \"<title>\" --no-fold --summary`,
		`OUTPUT=$(claude --print "$ITER_PROMPT" 2>&1) || AI_STATUS=$?`,
		`if [ "$AI_STATUS" -ne 0 ]; then`,
	} {
		if !strings.Contains(eoccOut, wantSub) {
			t.Errorf("EoCC script missing %q:\n%s", wantSub, eoccOut)
		}
	}

	sacOut, err := Generate(Opts{
		PromptFile:    "/tmp/prompt.md",
		Tool:          cfgLoop.DefaultTool,
		Regime:        cfgLoop.RegimeSAC,
		MaxIterations: 25,
		CompletionMsg: "SYSTEM_CONVERGED",
	})
	if err != nil {
		t.Fatalf("Generate SAC: %v", err)
	}
	for _, wantSub := range []string{
		`echo "Regime: sac"`,
		`STATE_PACKET=$(ctx agent --budget 4000 --include-handover || true)`,
		`# Single-Action Compaction (SAC) Contract`,
		`Execute at most ONE environment action`,
		`ctx handover write \"<title>\" --no-fold --summary`,
		"OUTPUT=$(" + tpl.LoopCmdClaudeIterPrompt +
			" 2>&1) || AI_STATUS=$?",
		`if [ "$AI_STATUS" -ne 0 ]; then`,
	} {
		if !strings.Contains(sacOut, wantSub) {
			t.Errorf("SAC script missing %q:\n%s", wantSub, sacOut)
		}
	}
	// MaxTurns 0 means no cap: the SAC default of 4 is the
	// command's, applied only when --max-turns is omitted.
	if strings.Contains(sacOut, "--max-turns") {
		t.Errorf("SAC script with MaxTurns 0 caps turns:\n%s", sacOut)
	}

	// A positive MaxTurns becomes claude's --max-turns.
	sacOverride, err := Generate(Opts{
		PromptFile:    filepath.Join(t.TempDir(), "prompt.md"),
		Tool:          cfgLoop.DefaultTool,
		Regime:        cfgLoop.RegimeSAC,
		MaxTurns:      7,
		CompletionMsg: cfgLoop.DefaultCompletionSignal,
	})
	if err != nil {
		t.Fatalf("Generate SAC override: %v", err)
	}
	wantOverride := `claude --print --max-turns 7 "$ITER_PROMPT"`
	if !strings.Contains(sacOverride, wantOverride) {
		t.Errorf("SAC script ignores --max-turns 7:\n%s", sacOverride)
	}

	// Verify aider in SAC regime uses prompt envelope without unsupported --max-turns CLI flag.
	aiderSAC, err := Generate(Opts{
		PromptFile:    "/tmp/prompt.md",
		Tool:          cfgLoop.ToolAider,
		Regime:        cfgLoop.RegimeSAC,
		CompletionMsg: "SYSTEM_CONVERGED",
	})
	if err != nil {
		t.Fatalf("Generate aider SAC: %v", err)
	}
	if strings.Contains(aiderSAC, "--max-turns") {
		t.Errorf("aider SAC script should not contain --max-turns:\n%s", aiderSAC)
	}
	if !strings.Contains(aiderSAC, `# Single-Action Compaction (SAC) Contract`) {
		t.Errorf("aider SAC script missing SAC contract:\n%s", aiderSAC)
	}
	// The aider command is a list; it must be one brace group so the
	// trailing 2>&1 captures aider's stderr, not only rm's, and the
	// group must exit with aider's status, not rm's.
	wantAider := `OUTPUT=$({ ITER_PROMPT_FILE=$(mktemp) && ` +
		`printf '%s\n' "$ITER_PROMPT" > "$ITER_PROMPT_FILE" && ` +
		`aider --message-file "$ITER_PROMPT_FILE"; ` +
		`AIDER_STATUS=$?; rm -f "$ITER_PROMPT_FILE"; ` +
		`exit "$AIDER_STATUS"; } 2>&1) || AI_STATUS=$?`
	if !strings.Contains(aiderSAC, wantAider) {
		t.Errorf("aider SAC script missing %q:\n%s", wantAider, aiderSAC)
	}
}

// TestDefaultSACMaxTurnsFitsContract guards the SAC turn budget: Claude
// Code counts the final text-only reply as a turn, so the cap must cover
// the action, the ctx handover write, and that reply.
func TestDefaultSACMaxTurnsFitsContract(t *testing.T) {
	const actionWriteReply = 3
	if cfgLoop.DefaultSACMaxTurns < actionWriteReply {
		t.Errorf(
			"DefaultSACMaxTurns = %d; SAC needs at least %d turns",
			cfgLoop.DefaultSACMaxTurns, actionWriteReply,
		)
	}
}

// TestGenerate_PromptNamesPacketHeadings verifies that the eocc and
// sac contracts name the headings the packet really has: its Latest
// Handover section and the handover's Next session section nested
// one level under it.
func TestGenerate_PromptNamesPacketHeadings(t *testing.T) {
	prompt := filepath.Join(t.TempDir(), "prompt.md")
	wants := []string{
		desc.Text(text.DescKeyAgentSectionHandover),
		token.PrefixHeading + cfgHandover.SectionNext,
	}
	for _, regime := range []string{cfgLoop.RegimeEoCC, cfgLoop.RegimeSAC} {
		out, err := Generate(Opts{
			PromptFile:    prompt,
			Tool:          cfgLoop.DefaultTool,
			Regime:        regime,
			CompletionMsg: cfgLoop.DefaultCompletionSignal,
		})
		if err != nil {
			t.Fatalf("Generate %s: %v", regime, err)
		}
		for _, want := range wants {
			if !strings.Contains(out, `\"`+want+`\"`) {
				t.Errorf("%s contract does not name %q:\n%s",
					regime, want, out)
			}
		}
	}
}

// TestGenerate_StatefulRegimesEndOnSignalLine verifies that eocc and sac
// scripts end the loop only on a line holding the completion signal by
// itself, so an agent that mentions the signal in prose (for example
// while restating the contract) does not stop the loop early.
func TestGenerate_StatefulRegimesEndOnSignalLine(t *testing.T) {
	const (
		lineCheck = "grep -qx \"[[:space:]]*[*_\\`]*${SIGNAL_PATTERN}" +
			"[*_\\`]*[[:space:]]*\""
		anyCheck = `grep -q "$COMPLETION_SIGNAL"`
		contract = `end your response with $COMPLETION_SIGNAL alone on its own line`
	)
	prompt := filepath.Join(t.TempDir(), "prompt.md")
	for _, regime := range []string{cfgLoop.RegimeEoCC, cfgLoop.RegimeSAC} {
		out, err := Generate(Opts{
			PromptFile:    prompt,
			Tool:          cfgLoop.DefaultTool,
			Regime:        regime,
			CompletionMsg: cfgLoop.DefaultCompletionSignal,
		})
		if err != nil {
			t.Fatalf("Generate %s: %v", regime, err)
		}
		if !strings.Contains(out, lineCheck) ||
			!strings.Contains(out, contract) {
			t.Errorf("%s: missing own-line signal check or contract:\n%s",
				regime, out)
		}
		if strings.Contains(out, anyCheck) {
			t.Errorf("%s: signal still matched anywhere in output:\n%s",
				regime, out)
		}
	}
}

// TestGenerate_SignalLineMatchesLiterally runs the generated eocc
// signal check under bash for a signal that holds regex
// metacharacters and for the default signal. It must stop on a line
// that holds the signal alone or wrapped only in the Markdown markers
// *, _ and backtick right against it and in whitespace around them,
// and on no other line, such as the list item "* SIG". Each grep
// flavor on PATH runs it: grep itself (GNU on Linux, BSD on macOS)
// and, when installed, ugrep in its grep (BRE) mode.
func TestGenerate_SignalLineMatchesLiterally(t *testing.T) {
	bash, lookErr := exec.LookPath("bash")
	if lookErr != nil {
		t.Skip("bash not found")
	}
	flavors := map[string]string{"grep": ""}
	if _, ugErr := exec.LookPath("ugrep"); ugErr == nil {
		flavors["ugrep -G"] = `grep() { ugrep -G "$@"; }`
	}
	// SIG stands for the signal.
	cases := map[string]bool{
		"SIG":               true,
		"**SIG**":           true,
		"__SIG__":           true,
		"*SIG*":             true,
		"`SIG`":             true,
		"**`SIG`**":         true,
		" \tSIG \t":         true,
		"SIG\r":             true,
		"notes\nSIG\nmore":  true,
		"D":                 false,
		"DONE":              false,
		"see the SIG line":  false,
		"- [ ] SIG":         false,
		"- [x] SIG":         false,
		"<!-- SIG -->":      false,
		"- SIG":             false,
		"* SIG":             false,
		"_ SIG":             false,
		"* **SIG**":         false,
		"# SIG":             false,
		"> SIG":             false,
		"SIG.":              false,
		"~~SIG~~":           false,
		"(SIG)":             false,
		"notes SIG\n- SIG":  false,
		"`SIG` is not done": false,
	}
	for _, signal := range []string{
		"[DONE]", cfgLoop.DefaultCompletionSignal,
	} {
		out, genErr := Generate(Opts{
			PromptFile:    filepath.Join(t.TempDir(), "prompt.md"),
			Tool:          cfgLoop.DefaultTool,
			Regime:        cfgLoop.RegimeEoCC,
			CompletionMsg: signal,
		})
		if genErr != nil {
			t.Fatalf("Generate: %v", genErr)
		}
		// Keep the generated lines that set the signal and run the
		// check.
		var check []string
		for _, line := range strings.Split(out, "\n") {
			switch {
			case strings.HasPrefix(line, "COMPLETION_SIGNAL="),
				strings.HasPrefix(line, "SIGNAL_PATTERN="):
				check = append(check, line)
			case strings.Contains(line, `echo "$OUTPUT" | grep`):
				check = append(check, line, "echo stop; fi")
			}
		}
		for flavor, prelude := range flavors {
			script := prelude + "\n" + strings.Join(check, "\n")
			for form, wantStop := range cases {
				line := strings.ReplaceAll(form, "SIG", signal)
				// The check goes in on stdin: a -c argument would lose
				// its backslashes to Windows command-line parsing.
				cmd := exec.Command(bash) //nolint:gosec // bash from PATH
				cmd.Stdin = strings.NewReader(script)
				cmd.Env = append(os.Environ(), "OUTPUT="+line)
				got, runErr := cmd.Output()
				if runErr != nil {
					t.Fatalf("%s: bash: %v", flavor, runErr)
				}
				stop := strings.TrimSpace(string(got)) == "stop"
				if stop != wantStop {
					t.Errorf("%s, output %q: stop = %v, want %v",
						flavor, line, stop, wantStop)
				}
			}
		}
	}
}
