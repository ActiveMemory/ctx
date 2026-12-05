//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package dream

import (
	"fmt"
	"path/filepath"
	"slices"

	cfgDir "github.com/ActiveMemory/ctx/internal/config/dir"
	cfgDream "github.com/ActiveMemory/ctx/internal/config/dream"
	cfgFs "github.com/ActiveMemory/ctx/internal/config/fs"
	errDream "github.com/ActiveMemory/ctx/internal/err/dream"
	ctxIo "github.com/ActiveMemory/ctx/internal/io"
)

// SnapshotEvidence freezes the episode digests a proposal cites into
// its run directory (dreams/<ts>/episodes/<file>.json), so the
// evidence the executor saw survives a later Phase A refresh of the
// live digest. Each copy passes both dream guards and is written
// atomically with owner-only permissions; copying the same digest for
// two proposals rewrites identical bytes.
//
// Parameters:
//   - projectRoot: absolute path to the project root
//   - runDir: absolute path to the run directory; a pass passes its
//     dreams/staging/<ts>/, which it publishes as dreams/<ts>/
//   - p: a proposal FinalizeProposals kept
//
// Returns:
//   - error: an InvalidProposal for an episode target that does not
//     name one digest, a read, guard, directory, or write failure
func SnapshotEvidence(projectRoot, runDir string, p Proposal) error {
	for _, t := range p.Targets {
		if !episodeTarget(t) {
			continue
		}
		file, ok := episodeFile(t)
		if !ok {
			return errDream.InvalidProposal(p.ID, fmt.Sprintf(
				cfgDream.ReasonUnknownValue, cfgDream.FieldTargets, t,
			))
		}
		src := filepath.Join(
			projectRoot, cfgDir.Dreams, cfgDream.DirEpisodes, file,
		)
		data, readErr := ctxIo.SafeReadUserFile(src)
		if readErr != nil {
			return errDream.ReadSource(src, readErr)
		}
		dir := filepath.Join(runDir, cfgDream.DirEpisodes)
		dst := filepath.Join(dir, file)
		if guardErr := guard(
			projectRoot, dst, cfgDream.ActionKeep,
		); guardErr != nil {
			return guardErr
		}
		if mkErr := ctxIo.SafeMkdirAll(
			dir, cfgFs.PermRestrictedDir,
		); mkErr != nil {
			return errDream.Mkdir(dir, mkErr)
		}
		if writeErr := ctxIo.SafeWriteFileAtomic(
			dst, data, cfgFs.PermSecret,
		); writeErr != nil {
			return errDream.WriteEpisode(dst, writeErr)
		}
	}
	return nil
}

// EvidenceSnapshots lists the frozen digest copies SnapshotEvidence
// wrote for a proposal, as slash-separated paths relative to the
// project root.
//
// Parameters:
//   - p: a proposal read from a run directory (Run set)
//
// Returns:
//   - []string: dreams/<run>/episodes/<file>.json for each distinct
//     digest p cites; nil when Run is empty or p cites none
func EvidenceSnapshots(p Proposal) []string {
	if p.Run == "" {
		return nil
	}
	var snaps []string
	for _, t := range p.Targets {
		file, ok := episodeFile(t)
		if !ok {
			continue
		}
		snap := snapshotPath(p.Run, file)
		if !slices.Contains(snaps, snap) {
			snaps = append(snaps, snap)
		}
	}
	return snaps
}
