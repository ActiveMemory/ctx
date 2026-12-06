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
	errDream "github.com/ActiveMemory/ctx/internal/err/dream"
	ctxIo "github.com/ActiveMemory/ctx/internal/io"
)

// RunDirs returns every per-run directory under dreamsDir sorted in
// chronological ascending order (oldest to newest, since the run
// timestamp layout is lexically sortable). Non-run artifacts such as
// state.json, ledger.md, .lock, and episodes/ are skipped. A missing
// dreamsDir or one with no run subdirectories yields an empty slice
// and a nil error.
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
// proposals this run), not an error.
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

// FindProposalAcrossRuns locates the proposal with the given id across
// all per-run directories under dreamsDir, searching from newest run to
// oldest run so the most recent version wins when an id appears in
// multiple runs.
//
// Parameters:
//   - dreamsDir: absolute path to the dreams/ notebook directory
//   - id: the proposal ID to locate
//
// Returns:
//   - Proposal: the newest matching proposal across runs
//   - error: ProposalNotFound when no run exists or no proposal carries
//     the id, or a read failure
func FindProposalAcrossRuns(dreamsDir, id string) (Proposal, error) {
	dirs, dirsErr := RunDirs(dreamsDir)
	if dirsErr != nil {
		return Proposal{}, dirsErr
	}
	for i := len(dirs) - 1; i >= 0; i-- {
		proposals, readErr := ReadProposals(dirs[i])
		if readErr != nil {
			return Proposal{}, readErr
		}
		for _, p := range proposals {
			if p.ID == id {
				return p, nil
			}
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

// PendingAcrossRuns collects undecided proposals across every per-run
// directory under dreamsDir in chronological order. When the same
// Proposal.ID appears in multiple runs, the newest run overwrites the
// earlier entry in place while preserving deterministic first-seen
// ordering, and every proposal already recorded in ledger is excluded.
//
// Parameters:
//   - dreamsDir: absolute path to the dreams/ notebook directory
//   - ledger: the recorded dispositions (from ReadLedger)
//
// Returns:
//   - []Proposal: undecided proposals merged across runs (empty slice
//     when none remain)
//   - error: non-nil on a directory or proposals read failure
func PendingAcrossRuns(
	dreamsDir string, ledger []LedgerEntry,
) ([]Proposal, error) {
	dirs, dirsErr := RunDirs(dreamsDir)
	if dirsErr != nil {
		return nil, dirsErr
	}
	pending := []Proposal{}
	indexByID := make(map[string]int)
	for _, dir := range dirs {
		proposals, readErr := ReadProposals(dir)
		if readErr != nil {
			return nil, readErr
		}
		for _, p := range proposals {
			if Seen(ledger, p.ID) {
				continue
			}
			if idx, exists := indexByID[p.ID]; exists {
				pending[idx] = p
				continue
			}
			indexByID[p.ID] = len(pending)
			pending = append(pending, p)
		}
	}
	return pending, nil
}
