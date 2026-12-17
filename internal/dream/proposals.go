//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package dream

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"

	cfgDream "github.com/ActiveMemory/ctx/internal/config/dream"
	cfgFs "github.com/ActiveMemory/ctx/internal/config/fs"
	errDream "github.com/ActiveMemory/ctx/internal/err/dream"
	ctxIo "github.com/ActiveMemory/ctx/internal/io"
)

// RunDirs returns every published per-run directory under dreamsDir
// sorted in chronological ascending order (oldest to newest, since the
// run timestamp layout is lexically sortable). Non-run artifacts such
// as state.json, sessions-index.json, ledger.md, .lock, episodes/,
// failed/, and staging/ are skipped. A missing dreamsDir or one with
// no run subdirectories yields an empty slice and a nil error.
//
// Parameters:
//   - dreamsDir: absolute path to the dreams/ notebook directory
//
// Returns:
//   - []string: absolute paths to per-run directories, oldest to newest
//   - error: non-nil on a read failure other than not-exist
func RunDirs(dreamsDir string) ([]string, error) {
	entries, readErr := os.ReadDir(dreamsDir)
	if readErr != nil {
		if os.IsNotExist(readErr) {
			return []string{}, nil
		}
		return nil, errDream.ReadProposals(dreamsDir, readErr)
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() && runDirName(e.Name()) {
			names = append(names, e.Name())
		}
	}
	if len(names) == 0 {
		return []string{}, nil
	}
	sort.Strings(names)
	dirs := make([]string, len(names))
	for i, name := range names {
		dirs[i] = filepath.Join(dreamsDir, name)
	}
	return dirs, nil
}

// LatestRunDir returns the most recent per-run directory under
// dreamsDir (the lexically greatest timestamped name, since the run
// layout is sortable). A dreams/ directory with no run subdirectories
// yields an empty string and a nil error.
//
// Parameters:
//   - dreamsDir: absolute path to the dreams/ notebook directory
//
// Returns:
//   - string: absolute path to the latest run directory, or "" when
//     none exist
//   - error: non-nil on a read failure other than not-exist
func LatestRunDir(dreamsDir string) (string, error) {
	dirs, dirsErr := RunDirs(dreamsDir)
	if dirsErr != nil {
		return "", dirsErr
	}
	if len(dirs) == 0 {
		return "", nil
	}
	return dirs[len(dirs)-1], nil
}

// ReadProposals reads and decodes the proposals file the executor
// wrote into runDir. A missing file yields an empty slice (no
// proposals this run), not an error. Each proposal's Run is set to
// the base name of runDir.
//
// Parameters:
//   - runDir: absolute path to a per-run dreams/<ts>/ directory
//
// Returns:
//   - []Proposal: the proposals the executor emitted, in file order
//   - error: non-nil on a read or JSON decode failure
func ReadProposals(runDir string) ([]Proposal, error) {
	path := filepath.Join(runDir, cfgDream.FileProposals)
	data, readErr := ctxIo.SafeReadUserFile(path)
	if readErr != nil {
		if os.IsNotExist(readErr) {
			return []Proposal{}, nil
		}
		return nil, errDream.ReadProposals(path, readErr)
	}
	var proposals []Proposal
	if unmarshalErr := json.Unmarshal(data, &proposals); unmarshalErr != nil {
		return nil, errDream.ReadProposals(path, unmarshalErr)
	}
	for i := range proposals {
		proposals[i].Run = filepath.Base(runDir)
	}
	return proposals, nil
}

// FindProposal locates the proposal with the given id within runDir.
//
// Parameters:
//   - runDir: absolute path to a per-run dreams/<ts>/ directory
//   - id: the proposal ID to locate
//
// Returns:
//   - Proposal: the matching proposal
//   - error: ProposalNotFound when no proposal carries the id, or a
//     read failure
func FindProposal(runDir, id string) (Proposal, error) {
	proposals, readErr := ReadProposals(runDir)
	if readErr != nil {
		return Proposal{}, readErr
	}
	for _, p := range proposals {
		if p.ID == id {
			return p, nil
		}
	}
	return Proposal{}, errDream.ProposalNotFound(id, runDir)
}

// FindProposalAcrossRuns locates the proposal with the given id among
// the live proposals of every run under dreamsDir: the newest copy of
// an id, skipping unreadable runs and invalid proposals, and never a
// proposal a newer run superseded or whose target is gone.
//
// Parameters:
//   - projectRoot: absolute path to the project root
//   - dreamsDir: absolute path to the dreams/ notebook directory
//   - id: the proposal ID to locate
//
// Returns:
//   - Proposal: the live proposal carrying id
//   - error: ProposalNotFound when no live proposal carries the id, or
//     a failure to list dreamsDir
func FindProposalAcrossRuns(
	projectRoot, dreamsDir, id string,
) (Proposal, error) {
	live, liveErr := liveProposals(projectRoot, dreamsDir)
	if liveErr != nil {
		return Proposal{}, liveErr
	}
	for _, p := range live {
		if p.ID == id {
			return p, nil
		}
	}
	return Proposal{}, errDream.ProposalNotFound(id, dreamsDir)
}

// PendingProposals filters proposals to those not yet recorded in the
// ledger (dedup-against-seen): a proposal whose ID already has a
// disposition is dropped.
//
// Parameters:
//   - proposals: the proposals from a run
//   - ledger: the recorded dispositions (from ReadLedger)
//
// Returns:
//   - []Proposal: proposals with no ledger entry, in input order
func PendingProposals(
	proposals []Proposal, ledger []LedgerEntry,
) []Proposal {
	var pending []Proposal
	for _, p := range proposals {
		if !Seen(ledger, p.ID) {
			pending = append(pending, p)
		}
	}
	return pending
}

// PendingAcrossRuns collects the undecided proposals across every run
// under dreamsDir. Runs are read oldest first; an unreadable run or an
// invalid proposal is skipped with a warning; the newest copy of an id
// keeps the first-seen position; a proposal is hidden once a newer run
// proposes on the same ideas target or episode pattern_key, or once
// one of its targets is gone; and every proposal already recorded in
// ledger is excluded.
//
// Parameters:
//   - projectRoot: absolute path to the project root
//   - dreamsDir: absolute path to the dreams/ notebook directory
//   - ledger: the recorded dispositions (from ReadLedger)
//
// Returns:
//   - []Proposal: undecided proposals merged across runs (empty slice
//     when none remain)
//   - error: non-nil when dreamsDir cannot be listed
func PendingAcrossRuns(
	projectRoot, dreamsDir string, ledger []LedgerEntry,
) ([]Proposal, error) {
	live, liveErr := liveProposals(projectRoot, dreamsDir)
	if liveErr != nil {
		return nil, liveErr
	}
	pending := []Proposal{}
	for _, p := range live {
		if !Seen(ledger, p.ID) {
			pending = append(pending, p)
		}
	}
	return pending, nil
}

// WriteProposals writes proposals to path as indented JSON, replacing
// the file atomically. The pass rewrites a run's proposals.json with
// the valid subset and keeps the dropped ones in
// proposals.invalid.json; an empty slice writes [].
//
// Parameters:
//   - path: absolute path of the proposals file to write
//   - proposals: the proposals to write
//
// Returns:
//   - error: non-nil on an encode or write failure
func WriteProposals(path string, proposals []Proposal) error {
	data, marshalErr := json.MarshalIndent(proposals, "", cfgDream.JSONIndent)
	if marshalErr != nil {
		return errDream.WriteProposals(path, marshalErr)
	}
	if writeErr := ctxIo.SafeWriteFileAtomic(
		path, data, cfgFs.PermSecret,
	); writeErr != nil {
		return errDream.WriteProposals(path, writeErr)
	}
	return nil
}
