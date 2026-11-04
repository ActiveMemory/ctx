//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package handover

import (
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	cfgHandover "github.com/ActiveMemory/ctx/internal/config/handover"
	"github.com/ActiveMemory/ctx/internal/config/token"
	"github.com/ActiveMemory/ctx/internal/entity"
	errHandover "github.com/ActiveMemory/ctx/internal/err/handover"
	"github.com/ActiveMemory/ctx/internal/parse"
)

// composeMarkdown builds the handover's full file content:
// frontmatter YAML block plus body.
//
// Parameters:
//   - fm: frontmatter.
//   - body: rendered body markdown.
//
// Returns:
//   - string: full file content with frontmatter delimiters.
//   - error: non-nil on YAML marshal failure.
func composeMarkdown(fm Frontmatter, body string) (string, error) {
	var sb strings.Builder
	sb.WriteString(token.Separator)
	sb.WriteString(token.NewlineLF)
	enc, yamlErr := yaml.Marshal(fm)
	if yamlErr != nil {
		return "", errHandover.MarshalFrontmatter(yamlErr)
	}
	sb.Write(enc)
	sb.WriteString(token.Separator)
	sb.WriteString(token.DoubleNewline)
	sb.WriteString(strings.TrimRight(body, token.NewlineLF))
	sb.WriteString(token.NewlineLF)
	return sb.String(), nil
}

// renderBody composes the handover's markdown body sections.
// The facts, verification and dead-ends sections are omitted
// when the writer left them empty. Each field goes through
// fieldText, so no code fence runs into the next section.
//
// Parameters:
//   - entry: caller-supplied content fields.
//   - folded: closeouts folded into this handover.
//
// Returns:
//   - string: rendered markdown body.
func renderBody(entry Entry, folded []entity.CloseoutFile) string {
	var sb strings.Builder
	sb.WriteString(cfgHandover.SectionSummary)
	sb.WriteString(token.DoubleNewline)
	sb.WriteString(fieldText(entry.Summary))
	sb.WriteString(token.DoubleNewline)
	for _, sec := range [][2]string{
		{cfgHandover.SectionFacts, entry.Facts},
		{cfgHandover.SectionVerified, entry.Verified},
		{cfgHandover.SectionDeadEnds, entry.DeadEnds},
	} {
		if v := fieldText(sec[1]); v != "" {
			sb.WriteString(sec[0])
			sb.WriteString(token.DoubleNewline)
			sb.WriteString(v)
			sb.WriteString(token.DoubleNewline)
		}
	}
	sb.WriteString(cfgHandover.SectionNext)
	sb.WriteString(token.DoubleNewline)
	sb.WriteString(fieldText(entry.Next))
	sb.WriteString(token.NewlineLF)

	if h := fieldText(entry.Highlights); h != "" {
		sb.WriteString(token.NewlineLF)
		sb.WriteString(cfgHandover.SectionHighlights)
		sb.WriteString(token.DoubleNewline)
		sb.WriteString(h)
		sb.WriteString(token.NewlineLF)
	}
	if q := fieldText(entry.OpenQuestions); q != "" {
		sb.WriteString(token.NewlineLF)
		sb.WriteString(cfgHandover.SectionOpenQuestions)
		sb.WriteString(token.DoubleNewline)
		sb.WriteString(q)
		sb.WriteString(token.NewlineLF)
	}

	if len(folded) > 0 {
		sb.WriteString(token.NewlineLF)
		sb.WriteString(cfgHandover.SectionFoldedCloseouts)
		sb.WriteString(token.DoubleNewline)
		for _, f := range folded {
			sb.WriteString(cfgHandover.FoldEntryPrefix)
			sb.WriteString(filepath.Base(f.Path))
			sb.WriteString(cfgHandover.FoldEntryModePrefix)
			sb.WriteString(f.Frontmatter.Mode)
			if f.Frontmatter.PassMode != "" {
				sb.WriteString(cfgHandover.FoldEntryModeAttrPrefix)
				sb.WriteString(f.Frontmatter.PassMode)
			}
			sb.WriteString(cfgHandover.FoldEntryGeneratedAtPrefix)
			sb.WriteString(f.Frontmatter.GeneratedAt.Format(time.RFC3339))
			sb.WriteString(token.NewlineLF)
		}
	}

	return sb.String()
}

// fieldText trims a field value and closes any code fence it leaves
// open (read as parse.FenceAfter reads it), so a pasted log the
// writer never closed ends before the next section heading.
//
// Parameters:
//   - v: Field value as the caller passed it.
//
// Returns:
//   - string: Trimmed value, plus a closing line for an open fence.
func fieldText(v string) string {
	v = strings.TrimSpace(v)
	open := ""
	for _, line := range strings.Split(
		strings.ReplaceAll(v, token.NewlineCRLF, token.NewlineLF),
		token.NewlineLF,
	) {
		open = parse.FenceAfter(open, line)
	}
	if open == "" {
		return v
	}
	return v + token.NewlineLF + open
}
