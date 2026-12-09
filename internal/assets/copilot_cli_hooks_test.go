//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package assets

import (
	"encoding/json"
	"regexp"
	"testing"

	"github.com/ActiveMemory/ctx/internal/config/asset"
)

// TestCopilotCLIHooks_ShellMatcher pins the tools the shell hooks of
// the Copilot CLI hooks file run for. Copilot CLI names its shell
// tool bash on Unix and powershell on Windows and matches a matcher
// against the whole name, so "bash" alone leaves block-non-path-ctx
// out on Windows.
func TestCopilotCLIHooks_ShellMatcher(t *testing.T) {
	data, readErr := FS.ReadFile(asset.PathCopilotCLIHooksJSON)
	if readErr != nil {
		t.Fatalf("read hooks file: %v", readErr)
	}
	var file struct {
		Hooks map[string][]struct {
			Matcher string `json:"matcher"`
			Command string `json:"command"`
		} `json:"hooks"`
	}
	if jsonErr := json.Unmarshal(data, &file); jsonErr != nil {
		t.Fatalf("parse hooks file: %v", jsonErr)
	}
	seen := map[string]bool{
		"ctx system block-non-path-ctx": false,
		"ctx system qa-reminder":        false,
		"ctx system post-commit":        false,
	}
	for _, entries := range file.Hooks {
		for _, entry := range entries {
			if _, shell := seen[entry.Command]; !shell {
				continue
			}
			seen[entry.Command] = true
			whole := regexp.MustCompile("^(?:" + entry.Matcher + ")$")
			for _, tool := range []string{"bash", "powershell"} {
				if !whole.MatchString(tool) {
					t.Errorf("%s: matcher %q skips the %s tool",
						entry.Command, entry.Matcher, tool)
				}
			}
		}
	}
	for command, found := range seen {
		if !found {
			t.Errorf("no hook entry runs %s", command)
		}
	}
}
