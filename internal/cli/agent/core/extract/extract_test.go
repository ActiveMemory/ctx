//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package extract

import (
	"slices"
	"strings"
	"testing"

	cfgCtx "github.com/ActiveMemory/ctx/internal/config/ctx"
	"github.com/ActiveMemory/ctx/internal/entity"
)

// constitution is a multi-line CONSTITUTION.md with checked,
// unchecked, wrapped and nested rules between non-rule text and
// HTML comments.
const constitution = `# Constitution

<!--
- [ ] A rule disabled in an HTML comment
  is not a rule
-->

These rules are INVIOLABLE.

- The requested outcome must be delivered end-to-end.

## Security Invariants

- [ ] Never commit secrets
  <!-- a comment inside a rule is not part of it -->
  or tokens
- [x] Never store user data in context files

## Quality Invariants

- [ ] Path construction uses stdlib: no string concatenation
  (security: prevents path traversal)
` + "- [ ] Sampling instead of reading \n" + `  is a **violation**
  - [ ] Nested rules count on their own
  - A sibling plain bullet is not part of the nested rule
  - [ ] A nested rule ends at a blank line
` + "  \n" + `    An indented paragraph after a blank line is not a rule.
- Plain bullets are not rules
  and neither is their continuation
- [ ] Last rule without a trailing newline`

// constitutionRules is what CheckboxItems returns for constitution.
var constitutionRules = []string{
	"Never commit secrets or tokens",
	"Never store user data in context files",
	"Path construction uses stdlib: no string concatenation " +
		"(security: prevents path traversal)",
	"Sampling instead of reading is a **violation**",
	"Nested rules count on their own",
	"A nested rule ends at a blank line",
	"Last rule without a trailing newline",
}

func TestCheckboxItems(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    []string
	}{
		{"LF", constitution, constitutionRules},
		{
			"CRLF",
			strings.ReplaceAll(constitution, "\n", "\r\n"),
			constitutionRules,
		},
		{"no rules", "# Constitution\n\n- not a rule\n", []string{}},
		{"empty", "", []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CheckboxItems(tt.content)
			if got == nil || !slices.Equal(got, tt.want) {
				t.Errorf("CheckboxItems() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestConstitutionRules(t *testing.T) {
	ctx := &entity.Context{Files: []entity.FileInfo{{
		Name:    cfgCtx.Constitution,
		Content: []byte(constitution),
	}}}
	if got := ConstitutionRules(ctx); !slices.Equal(got, constitutionRules) {
		t.Errorf("ConstitutionRules() = %#v, want %#v", got, constitutionRules)
	}
	if got := ConstitutionRules(&entity.Context{}); got != nil {
		t.Errorf("ConstitutionRules() without the file = %#v, want nil", got)
	}
}
