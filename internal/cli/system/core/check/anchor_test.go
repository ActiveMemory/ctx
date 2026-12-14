//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package check

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	cfgCodex "github.com/ActiveMemory/ctx/internal/config/codex"
	cfgHttp "github.com/ActiveMemory/ctx/internal/config/http"
	"github.com/ActiveMemory/ctx/internal/entity"
	logWarn "github.com/ActiveMemory/ctx/internal/log/warn"
	"github.com/ActiveMemory/ctx/internal/rc"
)

// TestAgyAnchor checks where an Antigravity hook ends up for each
// start directory and payload: a .agents hook stays with the project
// holding it, other hooks take the first payload path with .context.
func TestAgyAnchor(t *testing.T) {
	proj := t.TempDir()
	writeInitializedProject(t, proj)
	other := t.TempDir()
	writeInitializedProject(t, other)
	plain := t.TempDir()
	agents := filepath.Join(proj, cfgCodex.DirAgents)
	sub := filepath.Join(proj, "sub")
	plainAgents := filepath.Join(plain, cfgCodex.DirAgents)
	for _, d := range []string{agents, sub, plainAgents} {
		if mkErr := os.MkdirAll(d, 0o750); mkErr != nil {
			t.Fatalf("MkdirAll(%s): %v", d, mkErr)
		}
	}
	// file:///C:/... on Windows, file:///tmp/... elsewhere.
	uri := cfgHttp.PrefixFile + "/" +
		strings.TrimPrefix(filepath.ToSlash(proj), "/")
	missing := filepath.Join(plain, "missing")

	tests := []struct {
		name  string
		spawn string
		input entity.HookInput
		want  string
		warn  bool
	}{
		{"plain cwd", plain, entity.HookInput{CWD: proj}, proj, false},
		{"file URI root", plain,
			entity.HookInput{WorkspacePaths: []string{uri}}, proj, false},
		{"file URI cwd", plain, entity.HookInput{CWD: uri}, proj, false},
		{"ctx project second root", plain,
			entity.HookInput{WorkspacePaths: []string{plain, proj}}, proj, false},
		{".agents parent", agents, entity.HookInput{}, proj, false},
		{".agents parent before payload", agents, entity.HookInput{
			CWD: other, WorkspacePaths: []string{other, proj},
		}, proj, false},
		{".agents parent, workspace at subdir", agents, entity.HookInput{
			CWD: sub, WorkspacePaths: []string{sub},
		}, proj, false},
		{".agents parent without .context", plainAgents,
			entity.HookInput{CWD: proj}, plainAgents, false},
		{"already in ctx project", other,
			entity.HookInput{CWD: proj}, other, false},
		{"relative path ignored", plain,
			entity.HookInput{CWD: "sub"}, plain, false},
		{"missing root", plain,
			entity.HookInput{WorkspacePaths: []string{missing}}, plain, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(tt.spawn)
			t.Cleanup(rc.Reset)
			var buf bytes.Buffer
			t.Cleanup(logWarn.SetSink(&buf))

			anchor(tt.input)

			here, hereErr := os.Stat(".")
			want, wantErr := os.Stat(tt.want)
			if hereErr != nil || wantErr != nil {
				t.Fatalf("Stat: %v, %v", hereErr, wantErr)
			}
			if !os.SameFile(here, want) {
				t.Errorf("cwd is not %s", tt.want)
			}
			if (buf.Len() > 0) != tt.warn {
				t.Errorf("warn output %q, want output %v",
					buf.String(), tt.warn)
			}
		})
	}
}
