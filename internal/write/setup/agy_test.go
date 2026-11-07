//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package setup

import (
	"bytes"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/agy"
	cfgAgy "github.com/ActiveMemory/ctx/internal/config/agy"
	"github.com/ActiveMemory/ctx/internal/config/hook"
)

// TestAgyRespond checks the single Antigravity responder: hooks only
// record steps or a deny, and AgyRespond writes at most one JSON
// object at exit, chosen by the payload's hookEventName. Steps it
// cannot inject are returned for the pending queue.
func TestAgyRespond(t *testing.T) {
	t.Cleanup(func() { agy.SetActive(false) })
	const (
		injectAB = `{"injectSteps":[` +
			`{"systemMessage":{"systemMessage":"a"}},` +
			`{"systemMessage":{"systemMessage":"b"}}]}`
		deny = `{"decision":"deny","reason":"blocked"}`
	)
	boom := errors.New("boom")

	tests := []struct {
		name      string
		event     string
		record    func(cmd *cobra.Command)
		runErr    error
		wantOut   string
		wantSteps []string
	}{
		{
			name:  "inject event injects",
			event: cfgAgy.EventPreInvocation,
			record: func(cmd *cobra.Command) {
				Nudge(cmd, "a")
				Context(cmd, hook.EventPreToolUse, "b")
			},
			wantOut: injectAB,
		},
		{
			name:   "inject event with nothing is silent",
			event:  cfgAgy.EventSessionStart,
			record: func(*cobra.Command) {},
		},
		{
			name:  "tool event queues",
			event: cfgAgy.EventPostToolUse,
			record: func(cmd *cobra.Command) {
				Context(cmd, hook.EventPostToolUse, "a")
			},
			wantSteps: []string{"a"},
		},
		{
			name:   "PreToolUse without a deny is silent",
			event:  cfgAgy.EventPreToolUse,
			record: func(*cobra.Command) {},
		},
		{
			name:  "missing event queues",
			event: "",
			record: func(cmd *cobra.Command) {
				NudgeBlock(cmd, "a")
			},
			wantSteps: []string{"a"},
		},
		{
			name:  "run error queues",
			event: cfgAgy.EventPostInvocation,
			record: func(cmd *cobra.Command) {
				Nudge(cmd, "a")
			},
			runErr:    boom,
			wantSteps: []string{"a"},
		},
		{
			name:  "deny wins over steps",
			event: cfgAgy.EventPreToolUse,
			record: func(cmd *cobra.Command) {
				Context(cmd, hook.EventPreToolUse, "a")
				Block(cmd, "blocked")
			},
			wantOut:   deny,
			wantSteps: []string{"a"},
		},
		{
			name:  "deny survives a run error",
			event: cfgAgy.EventPreToolUse,
			record: func(cmd *cobra.Command) {
				Block(cmd, "blocked")
			},
			runErr:  boom,
			wantOut: deny,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			agy.SetActive(true)
			agy.SetEvent(tt.event)
			var buf bytes.Buffer
			cmd := &cobra.Command{}
			cmd.SetOut(&buf)

			tt.record(cmd)
			if buf.Len() != 0 {
				t.Fatalf("written before exit: %q", buf.String())
			}
			steps := AgyRespond(cmd, tt.runErr)

			out := buf.String()
			if strings.Count(out, "\n") > 1 {
				t.Errorf("more than one line: %q", out)
			}
			if got := strings.TrimSpace(out); got != tt.wantOut {
				t.Errorf("stdout = %q, want %q", got, tt.wantOut)
			}
			if !reflect.DeepEqual(steps, tt.wantSteps) {
				t.Errorf("returned steps = %q, want %q", steps, tt.wantSteps)
			}
			if left := agy.DrainSteps(); left != nil {
				t.Errorf("steps left after exit: %q", left)
			}
		})
	}
}

// TestHookWritersClaudeMode checks that outside Antigravity mode the
// writers print Claude hook JSON at once and AgyRespond does nothing.
func TestHookWritersClaudeMode(t *testing.T) {
	agy.SetActive(false)
	var buf bytes.Buffer
	cmd := &cobra.Command{}
	cmd.SetOut(&buf)

	Context(cmd, hook.EventPostToolUse, "drift")
	Block(cmd, "no")
	if steps := AgyRespond(cmd, errors.New("boom")); steps != nil {
		t.Errorf("AgyRespond returned %q outside agy mode", steps)
	}

	want := `{"hookSpecificOutput":{"hookEventName":"PostToolUse",` +
		`"additionalContext":"drift"}}` + "\n" +
		`{"decision":"block","reason":"no"}` + "\n"
	if got := buf.String(); got != want {
		t.Errorf("stdout = %q, want %q", got, want)
	}
}
