//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package merge

import (
	"strings"
	"testing"

	"github.com/ActiveMemory/ctx/internal/config/marker"
	"github.com/ActiveMemory/ctx/internal/entity"
)

// TestSectionCurrent verifies that an existing ctx block counts as
// current only when it matches the template's block, whatever line
// endings either side uses (a Windows checkout with
// core.autocrlf=true embeds CRLF templates).
func TestSectionCurrent(t *testing.T) {
	block := marker.AgentsStart + "\nRead the context first.\n" +
		marker.AgentsEnd
	tpl := "# Project\n\n" + block + "\n"
	file := "# Mine\n\nOwn notes.\n\n" + block + "\n\n## Tail\n"

	cases := []struct {
		name, tpl, existing string
		want                bool
	}{
		{"LF template, LF file", tpl, file, true},
		{"LF template, CRLF file", tpl, crlf(file), true},
		{"CRLF template, LF file", crlf(tpl), file, true},
		{"CRLF template, CRLF file", crlf(tpl), crlf(file), true},
		{"stale block", tpl, strings.Replace(
			file, "Read the context first.", "Old text.", 1,
		), false},
		{"end marker missing", tpl, strings.Replace(
			file, marker.AgentsEnd, "", 1,
		), false},
		{"start marker missing", tpl, strings.Replace(
			file, marker.AgentsStart, "", 1,
		), false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := entity.MergeParams{
				Filename:        "AGENTS.md",
				MarkerStart:     marker.AgentsStart,
				MarkerEnd:       marker.AgentsEnd,
				TemplateContent: []byte(c.tpl),
			}
			if got := SectionCurrent(p, c.existing); got != c.want {
				t.Errorf("SectionCurrent() = %v, want %v", got, c.want)
			}
		})
	}
}
