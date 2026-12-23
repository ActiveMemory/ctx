//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package handler

import (
	"strings"

	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	ctxIo "github.com/ActiveMemory/ctx/internal/io"
)

// writeList writes items as a bullet list, at most limit of them,
// followed by a line counting the ones left out.
//
// Parameters:
//   - sb: builder to write to
//   - items: the items, in display order
//   - limit: maximum items to write
func writeList(sb *strings.Builder, items []string, limit int) {
	shown := items
	if len(shown) > limit {
		shown = shown[:limit]
	}
	for _, item := range shown {
		ctxIo.SafeFprintf(
			sb, desc.Text(text.DescKeyMCPListItem), item,
		)
	}
	if omitted := len(items) - len(shown); omitted > 0 {
		ctxIo.SafeFprintf(
			sb, desc.Text(text.DescKeyMCPListOmitted), omitted,
		)
	}
}
