//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package journal_test

import (
	"bytes"
	"testing"

	"github.com/spf13/cobra"

	writeJournal "github.com/ActiveMemory/ctx/internal/write/journal"
)

// TestImportSummary_StaleParts: a dry run reports the stale part
// files the real run deletes.
func TestImportSummary_StaleParts(t *testing.T) {
	buf := &bytes.Buffer{}
	c := &cobra.Command{}
	c.SetOut(buf)

	writeJournal.ImportSummary(c, 0, 0, 1, 0, 0, 0, 2, true)

	want := "Would complete 1 grown, remove 2 stale part(s).\n"
	if got := buf.String(); got != want {
		t.Errorf("summary = %q, want %q", got, want)
	}
}
