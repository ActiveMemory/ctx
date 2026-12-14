//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package parser

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	cfgAgy "github.com/ActiveMemory/ctx/internal/config/agy"
)

// TestAgyTranscripts_SkipsSubagents checks that a conversation another
// one records under .system_generated/subagents/ is not listed, at any
// depth, while a conversation no other one records is listed.
func TestAgyTranscripts_SkipsSubagents(t *testing.T) {
	agyHome := t.TempDir()
	t.Setenv(cfgAgy.EnvHome, agyHome)
	cliDir := filepath.Join(agyHome, cfgAgy.DirAntigravityCLI)
	want := []string{
		writeAgyTranscript(t, cliDir, "conv-parent", agyHelloSteps),
		writeAgyTranscript(t, cliDir, "conv-solo", agyHelloSteps),
	}
	for _, link := range [][2]string{
		{"conv-parent", "conv-child"},
		{"conv-child", "conv-grandchild"},
	} {
		writeAgyTranscript(t, cliDir, link[1], agyHelloSteps)
		dir := filepath.Join(cliDir, cfgAgy.DirBrain, link[0],
			cfgAgy.DirSystemGenerated, cfgAgy.DirSubagents)
		if err := os.MkdirAll(dir, 0o750); err != nil {
			t.Fatalf("MkdirAll: %v", err)
		}
		record := filepath.Join(dir, link[1]+".json")
		if err := os.WriteFile(record, []byte("{}"), 0o600); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
	}

	if got := AgyTranscripts(); !slices.Equal(got, want) {
		t.Errorf("AgyTranscripts() = %v, want %v", got, want)
	}
}
