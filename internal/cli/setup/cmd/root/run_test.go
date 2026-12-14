//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package root

import (
	"slices"
	"strings"
	"testing"

	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	"github.com/ActiveMemory/ctx/internal/config/embed/cmd"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
)

// TestSupportedToolListsMatch keeps the tool list in `ctx setup --help`
// (commands.yaml setup.long) and the list printed for an unknown tool
// (hooks.yaml hook.supported-tools) in sync.
func TestSupportedToolListsMatch(t *testing.T) {
	_, long := desc.Command(cmd.DescKeySetup)
	help := toolNames(long)
	unknown := toolNames(desc.Text(text.DescKeyHookSupportedTools))
	if len(help) == 0 || !slices.Equal(help, unknown) {
		t.Errorf("setup --help lists %v; unknown-tool list has %v",
			help, unknown)
	}
}

// toolNames returns the sorted names of the "name - description"
// lines in a supported-tools list.
func toolNames(s string) []string {
	var names []string
	for _, line := range strings.Split(s, "\n") {
		if f := strings.Fields(line); len(f) > 1 && f[1] == "-" {
			names = append(names, f[0])
		}
	}
	slices.Sort(names)
	return names
}
