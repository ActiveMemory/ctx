//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package handover

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	cfgGitmeta "github.com/ActiveMemory/ctx/internal/config/gitmeta"
	cfgHandover "github.com/ActiveMemory/ctx/internal/config/handover"
	"github.com/ActiveMemory/ctx/internal/config/token"
	cfgWarn "github.com/ActiveMemory/ctx/internal/config/warn"
	"github.com/ActiveMemory/ctx/internal/gitmeta"
	logWarn "github.com/ActiveMemory/ctx/internal/log/warn"
	"github.com/ActiveMemory/ctx/internal/write/handover"
)

// Load returns the newest handover under ctxDir, headed by its
// source line, for the context packet.
//
// It returns an empty string when no handover exists. It warns on
// stderr and returns an empty string when the newest handover
// cannot be read (never an older one) or was written on another
// branch. When git HEAD cannot be resolved it warns and keeps the
// handover without the branch check.
//
// Parameters:
//   - ctxDir: Absolute path to the context directory
//
// Returns:
//   - string: Source line and handover body, or empty string
func Load(ctxDir string) string {
	f, ok, readErr := handover.LatestFile(
		filepath.Join(ctxDir, cfgHandover.Subdir),
	)
	if readErr != nil {
		logWarn.Warn(cfgWarn.HandoverSkipped, readErr)
		return ""
	}
	if !ok {
		return ""
	}
	root := filepath.Dir(ctxDir)
	head, headErr := gitmeta.ResolveHead(root)
	if headErr != nil {
		logWarn.Warn(cfgWarn.HandoverHeadUnresolved, headErr)
	}
	rel, relErr := filepath.Rel(root, f.Path)
	if relErr != nil {
		rel = f.Path
	}
	rel = filepath.ToSlash(rel)
	body, kept := Compose(f, head, rel)
	if !kept {
		logWarn.Warn(cfgWarn.HandoverOtherBranch,
			rel, f.Frontmatter.Branch, head.Branch)
	}
	return body
}

// Compose heads a handover body with its source line: the file,
// when and on which branch and commit it was written, and the
// current HEAD when it differs from that commit.
//
// A handover written on another branch is not composed. Branches
// are compared only when both are known and neither is detached.
// Commits are compared by prefix, so an abbreviated SHA on either
// side matches its full form.
//
// Parameters:
//   - f: Handover file to compose
//   - head: Current git HEAD; the zero value skips both checks
//   - rel: Project-relative path of f, with forward slashes
//
// Returns:
//   - string: Source line, a blank line and the trimmed body
//   - bool: False when f was written on another branch
func Compose(
	f handover.File, head gitmeta.HeadRef, rel string,
) (string, bool) {
	fm := f.Frontmatter
	if fm.Branch != "" && head.Branch != "" &&
		fm.Branch != head.Branch &&
		fm.Branch != cfgHandover.BranchDetached &&
		head.Branch != cfgGitmeta.BranchDetached {
		return "", false
	}
	commit := fm.SHA
	if fm.SHA != "" && head.SHA != "" &&
		!strings.HasPrefix(fm.SHA, head.SHA) &&
		!strings.HasPrefix(head.SHA, fm.SHA) {
		commit += fmt.Sprintf(
			desc.Text(text.DescKeyAgentHandoverHeadMoved), head.SHA,
		)
	}
	source := fmt.Sprintf(
		desc.Text(text.DescKeyAgentHandoverSource), rel,
		fm.GeneratedAt.UTC().Format(time.RFC3339), fm.Branch, commit,
	)
	return source + token.DoubleNewline + strings.TrimSpace(f.Body), true
}
