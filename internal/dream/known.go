//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package dream

import (
	"path"
	"strings"

	cfgDir "github.com/ActiveMemory/ctx/internal/config/dir"
	cfgDream "github.com/ActiveMemory/ctx/internal/config/dream"
	cfgSan "github.com/ActiveMemory/ctx/internal/config/sanitize"
	cfgToken "github.com/ActiveMemory/ctx/internal/config/token"
	"github.com/ActiveMemory/ctx/internal/i18n"
	"github.com/ActiveMemory/ctx/internal/sanitize"
)

// statusKnown reports whether s is a recognized ProposalStatus.
//
// Parameters:
//   - s: the status value to check
//
// Returns:
//   - bool: true when s is one of cfgDream.KnownStatuses
func statusKnown(s cfgDream.ProposalStatus) bool {
	for _, known := range cfgDream.KnownStatuses {
		if s == known {
			return true
		}
	}
	return false
}

// actionKnown reports whether a is a recognized ProposalAction.
//
// Parameters:
//   - a: the action value to check
//
// Returns:
//   - bool: true when a is one of cfgDream.KnownActions
func actionKnown(a cfgDream.ProposalAction) bool {
	for _, known := range cfgDream.KnownActions {
		if a == known {
			return true
		}
	}
	return false
}

// confidenceKnown reports whether c is a recognized Confidence level.
//
// Parameters:
//   - c: the confidence value to check
//
// Returns:
//   - bool: true when c is one of cfgDream.KnownConfidences
func confidenceKnown(c cfgDream.Confidence) bool {
	for _, known := range cfgDream.KnownConfidences {
		if c == known {
			return true
		}
	}
	return false
}

// episodeTarget reports whether target resolves under dreams/episodes/,
// matching both relative paths and absolute/rooted paths containing a
// dreams/episodes segment. Both forward slashes and Windows backslashes
// are normalized before cleaning so Windows-style paths are recognized
// identically on every OS.
//
// Parameters:
//   - target: the proposal target path to inspect
//
// Returns:
//   - bool: true when target lies under dreams/episodes/
func episodeTarget(target string) bool {
	norm := normalizeTarget(target)
	epRoot := strings.Join(
		[]string{cfgDir.Dreams, cfgDream.DirEpisodes}, cfgToken.Slash,
	)
	epPrefix := epRoot + cfgToken.Slash
	return norm == epRoot ||
		strings.HasPrefix(norm, epPrefix) ||
		strings.Contains(norm, cfgToken.Slash+epPrefix) ||
		strings.HasSuffix(norm, cfgToken.Slash+epRoot)
}

// validTargetSyntax reports whether target is free of control/newline
// characters (via sanitize.Line) and avoids mixed slash/backslash
// separators or backslash-with-traversal sequences that could be
// interpreted differently across operating systems.
//
// Parameters:
//   - target: the proposal target path to inspect
//
// Returns:
//   - bool: true when target has safe, single-line path syntax
func validTargetSyntax(target string) bool {
	if sanitize.Line(target, 0) != target {
		return false
	}
	if strings.Contains(target, cfgSan.Backslash) &&
		(strings.Contains(target, cfgSan.DotDot) ||
			strings.Contains(target, cfgToken.Slash)) {
		return false
	}
	return true
}

// ideasTarget reports whether target, once cleaned, names an active
// path under ideas/ (excluding ideas/done and everything beneath it)
// relative to the project root. Control characters, mixed/traversal
// backslash paths, absolute paths, and paths that leave ideas/ through
// ".." are rejected.
//
// Parameters:
//   - target: the proposal target path to inspect
//
// Returns:
//   - bool: true when target lies under ideas/ outside ideas/done/
func ideasTarget(target string) bool {
	if !validTargetSyntax(target) {
		return false
	}
	norm := normalizeTarget(target)
	if !strings.HasPrefix(norm, cfgDir.Ideas+cfgToken.Slash) {
		return false
	}
	doneRoot := path.Join(cfgDir.Ideas, cfgDir.Done)
	return norm != doneRoot &&
		!strings.HasPrefix(norm, doneRoot+cfgToken.Slash)
}

// normalizeTarget turns a proposal target into its canonical
// slash-separated form: backslashes become slashes before path.Clean,
// so a Windows-style target is judged the same on every OS.
//
// Parameters:
//   - target: the proposal target path to normalize
//
// Returns:
//   - string: the cleaned, slash-separated target
func normalizeTarget(target string) string {
	return path.Clean(
		strings.ReplaceAll(target, cfgSan.Backslash, cfgToken.Slash),
	)
}

// episodeFile returns the digest file name a target cites when the
// target is exactly dreams/episodes/<file>.json relative to the
// project root. Absolute paths, subfolders, and paths that climb out
// with .. are refused.
//
// Parameters:
//   - target: the proposal target path to inspect
//
// Returns:
//   - string: the digest file name
//   - bool: true when target names one digest under dreams/episodes/
func episodeFile(target string) (string, bool) {
	if !validTargetSyntax(target) {
		return "", false
	}
	dir, file := path.Split(normalizeTarget(target))
	want := path.Join(cfgDir.Dreams, cfgDream.DirEpisodes) +
		cfgToken.Slash
	if dir != want ||
		!strings.HasSuffix(i18n.Fold(file), cfgDream.ExtJSON) {
		return "", false
	}
	return file, true
}

// targetsEpisode reports whether any entry in targets resolves under
// dreams/episodes/.
//
// Parameters:
//   - targets: the proposal target paths to inspect
//
// Returns:
//   - bool: true when at least one target lies under dreams/episodes/
func targetsEpisode(targets []string) bool {
	for _, t := range targets {
		if episodeTarget(t) {
			return true
		}
	}
	return false
}

// targetsEpisodeUnderRoot reports whether any entry in targets resolves
// under dreams/episodes/, either syntactically or after resolving
// relative to projectRoot.
//
// Parameters:
//   - projectRoot: absolute path to the project root (optional)
//   - targets: the proposal target paths to inspect
//
// Returns:
//   - bool: true when at least one target lies under dreams/episodes/
func targetsEpisodeUnderRoot(
	projectRoot string, targets []string,
) bool {
	for _, t := range targets {
		if episodeTarget(t) {
			return true
		}
		if projectRoot == "" {
			continue
		}
		if rel, err := relUnderRoot(
			projectRoot, t,
		); err == nil && episodeTarget(rel) {
			return true
		}
	}
	return false
}

// episodeDisallowedAction reports whether a is a mechanical ideas-only
// action that may never be applied to a dreams/episodes/ target.
//
// Parameters:
//   - a: the action value to check
//
// Returns:
//   - bool: true for archive or mark-blog
func episodeDisallowedAction(a cfgDream.ProposalAction) bool {
	return a == cfgDream.ActionArchive || a == cfgDream.ActionMarkBlog
}

// generativeAction reports whether a is a generative disposition: one
// whose content is written from the full source, so dispatch neither
// writes nor records it and the caller completes it from a draft or a
// finished artifact.
//
// Parameters:
//   - a: the action value to check
//
// Returns:
//   - bool: true for promote, merge, and all promote-* actions
func generativeAction(a cfgDream.ProposalAction) bool {
	switch a {
	case cfgDream.ActionPromote,
		cfgDream.ActionMerge,
		cfgDream.ActionPromoteLearning,
		cfgDream.ActionPromoteConvention,
		cfgDream.ActionPromoteDecision,
		cfgDream.ActionPromoteSkill,
		cfgDream.ActionPromoteTask:
		return true
	default:
		return false
	}
}
