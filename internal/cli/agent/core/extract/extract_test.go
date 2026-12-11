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

// TestCheckboxItems_Continuation pins where a wrapped rule ends. A
// lazy continuation line (no deeper than the dash, not opening a new
// block) belongs to the rule, as CommonMark and GitHub render it:
// cutting it can reverse the rule's meaning.
func TestCheckboxItems_Continuation(t *testing.T) {
	const fence = "```"
	tests := []struct {
		name    string
		content string
		want    []string
	}{
		{
			"unindented lazy line",
			"- [ ] It is fine to force-push feature branches, but never\n" +
				"force-push main.\n",
			[]string{"It is fine to force-push feature branches, " +
				"but never force-push main."},
		},
		{
			"nested rule continued at its dash column",
			"- [ ] Parent\n  - [ ] Nested rule wraps\n  onto here\n",
			[]string{"Parent", "Nested rule wraps onto here"},
		},
		{
			"lazy line left of a nested dash",
			"  - [ ] Nested rule wraps\nonto column zero\n",
			[]string{"Nested rule wraps onto column zero"},
		},
		{
			"lazy lines until a blank line",
			"- [ ] One\ntwo\nthree\n\nfour\n",
			[]string{"One two three"},
		},
		{
			"emphasis is not a bullet",
			"- [ ] Never push\n**directly** to main\n*ever*\n",
			[]string{"Never push **directly** to main *ever*"},
		},
		{
			"only an item numbered 1 interrupts",
			"- [ ] The retry limit is\n3. Do not raise it.\n",
			[]string{"The retry limit is 3. Do not raise it."},
		},
		{"heading ends", "- [ ] Rule\n## Next\ntext\n", []string{"Rule"}},
		{"bare hashes end", "- [ ] Rule\n#\ntext\n", []string{"Rule"}},
		{
			"hashtag continues",
			"- [ ] Tag it\n#security always\n",
			[]string{"Tag it #security always"},
		},
		{"quote ends", "- [ ] Rule\n> quoted\n", []string{"Rule"}},
		{"dash bullet ends", "- [ ] Rule\n- bullet\n  more\n", []string{"Rule"}},
		{"star bullet ends", "- [ ] Rule\n* bullet\n", []string{"Rule"}},
		{"plus bullet ends", "- [ ] Rule\n+ bullet\n", []string{"Rule"}},
		{"ordered 1. ends", "- [ ] Rule\n1. step\n", []string{"Rule"}},
		{"ordered 1) ends", "- [ ] Rule\n1) step\n", []string{"Rule"}},
		{
			"backtick fence ends",
			"- [ ] Rule\n" + fence + "sh\necho\n" + fence + "\n",
			[]string{"Rule"},
		},
		{"tilde fence ends", "- [ ] Rule\n~~~\ncode\n~~~\n", []string{"Rule"}},
		{"thematic break ends", "- [ ] Rule\n---\ntext\n", []string{"Rule"}},
		{"spaced break ends", "- [ ] Rule\n* * *\ntext\n", []string{"Rule"}},
		{"HTML ends", "- [ ] Rule\n<div>\ntext\n</div>\n", []string{"Rule"}},
		{
			"comment line ends",
			"- [ ] Rule\n<!-- note -->\nSee the guide for details.\n",
			[]string{"Rule"},
		},
		{
			"comment block ends",
			"- [ ] Rule\n<!--\nnote\n-->\nSee the guide for details.\n",
			[]string{"Rule"},
		},
		{
			"comment at a nested rule's dash column ends",
			"- [ ] Parent\n  - [ ] Nested\n  <!-- note -->\n  text\n",
			[]string{"Parent", "Nested"},
		},
		{
			"deeper comment is skipped",
			"- [ ] Rule\n  <!--\n  note\n  -->\n  goes on\n",
			[]string{"Rule goes on"},
		},
		{
			// Known limit of the line scan: the block before a lazy
			// line is not tracked.
			"lazy line after a deeper comment is kept",
			"- [ ] Rule\n  <!-- note -->\nlazy\n",
			[]string{"Rule lazy"},
		},
		{
			"deeper block starts still continue",
			"- [ ] Rule\n  - detail\n  > note\n",
			[]string{"Rule - detail > note"},
		},
		{
			// Known limit of the line scan: fences are not tracked.
			"checkbox inside a fence is read as a rule",
			fence + "\n- [ ] Example\n" + fence + "\n",
			[]string{"Example"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CheckboxItems(tt.content)
			if !slices.Equal(got, tt.want) {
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
