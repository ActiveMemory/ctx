//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package catalog

import (
	"strings"
	"testing"

	"github.com/spf13/pflag"

	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	cFlag "github.com/ActiveMemory/ctx/internal/config/flag"
	"github.com/ActiveMemory/ctx/internal/config/mcp/schema"
	"github.com/ActiveMemory/ctx/internal/config/mcp/tool"
)

// schemaType maps a pflag value type to the JSON Schema type a
// bridged parameter must declare for it.
func schemaType(f *pflag.Flag) string {
	switch f.Value.Type() {
	case "bool":
		return schema.Boolean
	case "int", "int64", "uint", "duration":
		return schema.Integer
	default:
		return schema.String
	}
}

func TestToolsAreWellFormed(t *testing.T) {
	seen := map[string]bool{}
	for _, tl := range Tools() {
		if !strings.HasPrefix(tl.Name, "ctx_") {
			t.Errorf("tool name %q lacks the ctx_ prefix", tl.Name)
		}
		if seen[tl.Name] {
			t.Errorf("duplicate tool name %q", tl.Name)
		}
		seen[tl.Name] = true
		if desc.Text(tl.DescKey) == "" {
			t.Errorf("%s: description key %q has no text", tl.Name, tl.DescKey)
		}
		if tl.Cmd == nil {
			t.Errorf("%s: no command constructor", tl.Name)
			continue
		}
		args := map[string]bool{}
		for _, p := range tl.Params {
			if args[p.Name] {
				t.Errorf("%s: duplicate argument %q", tl.Name, p.Name)
			}
			args[p.Name] = true
			if desc.Text(p.DescKey) == "" {
				t.Errorf(
					"%s.%s: description key %q has no text",
					tl.Name, p.Name, p.DescKey,
				)
			}
			if p.Type == schema.Boolean && p.Flag == "" {
				t.Errorf("%s.%s: a boolean must be a flag", tl.Name, p.Name)
			}
			if p.Split && p.Flag != "" {
				t.Errorf("%s.%s: only a positional can split", tl.Name, p.Name)
			}
		}
	}
}

// Every flag a tool passes must exist on the command it runs, with
// a type that matches the declared JSON type. This is what turns
// a CLI flag rename into a test failure instead of a tool that
// fails at call time.
func TestToolFlagsExistOnTheirCommand(t *testing.T) {
	for _, tl := range Tools() {
		c := tl.Cmd()
		if c == nil {
			t.Errorf("%s: command constructor returned nil", tl.Name)
			continue
		}
		for _, p := range tl.Params {
			if p.Flag == "" {
				continue
			}
			f := c.Flags().Lookup(p.Flag)
			if f == nil {
				t.Errorf(
					"%s.%s: ctx %s has no --%s flag",
					tl.Name, p.Name, c.Name(), p.Flag,
				)
				continue
			}
			if want := schemaType(f); p.Type != want {
				t.Errorf(
					"%s.%s: --%s is a %s flag, declared as %s",
					tl.Name, p.Name, p.Flag, f.Value.Type(), p.Type,
				)
			}
		}
		for _, fixed := range tl.Fixed {
			name := strings.TrimPrefix(fixed, cFlag.PrefixLong)
			if i := strings.Index(name, "="); i >= 0 {
				name = name[:i]
			}
			if c.Flags().Lookup(name) == nil {
				t.Errorf(
					"%s: fixed argument %q is not a flag of ctx %s",
					tl.Name, fixed, c.Name(),
				)
			}
		}
	}
}

// A tool's positionals must satisfy its command's argument
// validator, both with every positional given and with only the
// required ones.
func TestToolPositionalsFitTheirCommand(t *testing.T) {
	for _, tl := range Tools() {
		c := tl.Cmd()
		if c == nil || c.Args == nil {
			continue
		}
		var all, required []string
		for _, p := range tl.Params {
			if p.Flag != "" {
				continue
			}
			all = append(all, "x")
			if p.Required {
				required = append(required, "x")
			}
		}
		if err := c.Args(c, all); err != nil {
			t.Errorf("%s: all positionals rejected: %v", tl.Name, err)
		}
		if err := c.Args(c, required); err != nil {
			t.Errorf(
				"%s: required positionals alone rejected: %v",
				tl.Name, err,
			)
		}
	}
}

func TestDetachedToolsNameTheirCommand(t *testing.T) {
	detached := 0
	for _, tl := range append(Tools(), JournalImportAll()) {
		if len(tl.Detached) == 0 {
			continue
		}
		detached++
		last := tl.Detached[len(tl.Detached)-1]
		if got := tl.Cmd().Name(); got != last {
			t.Errorf(
				"%s: detached path ends in %q, command is %q",
				tl.Name, last, got,
			)
		}
	}
	if detached != 2 {
		t.Errorf("detached tools = %d, want dream run and journal import", detached)
	}
}

func TestFind(t *testing.T) {
	if tl, ok := Find(tool.DreamReview); !ok || tl.Name != tool.DreamReview {
		t.Errorf("Find(%q) = %q, %v", tool.DreamReview, tl.Name, ok)
	}
	if _, ok := Find(tool.Status); ok {
		t.Errorf("Find reports hand-written tool %q as bridged", tool.Status)
	}
	if _, ok := Find("ctx_nope"); ok {
		t.Error("Find reports an unknown tool")
	}
}

// ctx_agent must never be silenced by the hook cooldown.
func TestAgentDisablesCooldown(t *testing.T) {
	tl, _ := Find(tool.Agent)
	if len(tl.Fixed) != 1 || tl.Fixed[0] != "--cooldown=0" {
		t.Errorf("ctx_agent fixed args = %q, want [--cooldown=0]", tl.Fixed)
	}
}

// The in-process journal import answers the confirmation prompt
// up front; the detached variant keeps that and adds the path.
func TestJournalImportVariants(t *testing.T) {
	inProcess, _ := Find(tool.JournalImport)
	if len(inProcess.Detached) != 0 {
		t.Errorf("listed ctx_journal_import is detached: %q", inProcess.Detached)
	}
	all := JournalImportAll()
	if all.Name != tool.JournalImport {
		t.Errorf("detached variant is named %q", all.Name)
	}
	for _, tl := range []struct {
		name  string
		fixed []string
	}{{"in-process", inProcess.Fixed}, {"detached", all.Fixed}} {
		if len(tl.fixed) != 1 || tl.fixed[0] != "--yes" {
			t.Errorf("%s fixed args = %q, want [--yes]", tl.name, tl.fixed)
		}
	}
}
