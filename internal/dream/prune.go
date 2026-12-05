//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package dream

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	cfgDream "github.com/ActiveMemory/ctx/internal/config/dream"
	cfgWarn "github.com/ActiveMemory/ctx/internal/config/warn"
	errFs "github.com/ActiveMemory/ctx/internal/err/fs"
	"github.com/ActiveMemory/ctx/internal/i18n"
	logWarn "github.com/ActiveMemory/ctx/internal/log/warn"
)

// Prune removes what the dream notebook keeps only for a retention
// window: the run directories under dreams/, dreams/failed/ and
// dreams/staging/ whose timestamp name is older than days before now
// (run names are UTC and sort chronologically), and the episode
// digests under dreams/episodes/ and the completion drafts under
// dreams/drafts/ last modified before that cutoff.
// An undecided proposal expires with its run; no ledger entry is
// written. Prune never reads proposals and touches nothing else: the
// ledger, the state, the lock, the failmark, backups and every other
// entry stay. A missing directory is skipped, and a failed removal is
// warned and skipped. A non-positive days removes nothing.
//
// Parameters:
//   - dreamsDir: absolute path to the dreams/ notebook directory
//   - days: the retention window in days
//   - now: the current time
//
// Returns:
//   - error: non-nil when one of the directories cannot be listed
func Prune(dreamsDir string, days int, now time.Time) error {
	if days <= 0 {
		return nil
	}
	cutoff := now.UTC().AddDate(0, 0, -days)
	stamp := cutoff.Format(cfgDream.RunTimeLayout)
	for _, dir := range []string{
		dreamsDir,
		filepath.Join(dreamsDir, cfgDream.DirFailedRuns),
		filepath.Join(dreamsDir, cfgDream.DirStaging),
	} {
		entries, readErr := os.ReadDir(dir)
		if pathMissing(readErr) {
			continue
		}
		if readErr != nil {
			return errFs.ReadDirectory(dir, readErr)
		}
		for _, e := range entries {
			if !e.IsDir() || !runDirName(e.Name()) || e.Name() >= stamp {
				continue
			}
			path := filepath.Join(dir, e.Name())
			if rmErr := os.RemoveAll(path); rmErr != nil {
				logWarn.Warn(cfgWarn.DreamPruneFile, path, rmErr)
			}
		}
	}
	for _, sub := range []string{cfgDream.DirEpisodes, cfgDream.DirDrafts} {
		dir := filepath.Join(dreamsDir, sub)
		entries, readErr := os.ReadDir(dir)
		if pathMissing(readErr) {
			continue
		}
		if readErr != nil {
			return errFs.ReadDirectory(dir, readErr)
		}
		for _, e := range entries {
			if e.IsDir() ||
				!strings.HasSuffix(i18n.Fold(e.Name()), cfgDream.ExtJSON) {
				continue
			}
			info, infoErr := e.Info()
			if infoErr != nil || !info.ModTime().Before(cutoff) {
				continue
			}
			path := filepath.Join(dir, e.Name())
			if rmErr := os.Remove(path); rmErr != nil {
				logWarn.Warn(cfgWarn.DreamPruneFile, path, rmErr)
			}
		}
	}
	return nil
}
