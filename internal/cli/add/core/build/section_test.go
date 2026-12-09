//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package build

import (
	"strings"
	"testing"

	"github.com/ActiveMemory/ctx/internal/config/embed/cmd"
	"github.com/ActiveMemory/ctx/internal/config/entry"
	cFlag "github.com/ActiveMemory/ctx/internal/config/flag"
)

// TestSectionRequiredInHelp keeps the add help in step with what
// the CLI enforces: tasks (entry.Validate) and conventions
// (requireSection) refuse an add without --section, so every full
// example of those commands passes it, and the flag says it is
// required for them.
func TestSectionRequiredInHelp(t *testing.T) {
	section := cFlag.PrefixLong + cFlag.Section
	for noun, descKey := range map[string]string{
		entry.Task:       cmd.DescKeyTaskAdd,
		entry.Convention: cmd.DescKeyConventionAdd,
	} {
		c := Cmd(noun, descKey, noun)
		help := strings.ReplaceAll(c.Long+"\n"+c.Example, "\\\n", " ")
		invocation := "ctx " + noun + " add \""
		var seen int
		for _, line := range strings.Split(help, "\n") {
			line = strings.TrimSpace(line)
			if !strings.HasPrefix(line, invocation) {
				continue
			}
			seen++
			if !strings.Contains(line, section) {
				t.Errorf("%s help example lacks %s: %s",
					noun, section, line)
			}
		}
		if seen == 0 {
			t.Errorf("%s help has no full example", noun)
		}
		usage := c.Flags().Lookup(cFlag.Section).Usage
		if !strings.Contains(usage, "required for tasks and conventions") {
			t.Errorf("--section usage %q does not say it is required",
				usage)
		}
	}
}
