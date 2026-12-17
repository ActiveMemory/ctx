//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package pass

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	readSkill "github.com/ActiveMemory/ctx/internal/assets/read/skill"
	dreamPaths "github.com/ActiveMemory/ctx/internal/cli/dream/core/paths"
	"github.com/ActiveMemory/ctx/internal/config/asset"
	cfgDream "github.com/ActiveMemory/ctx/internal/config/dream"
	cfgFs "github.com/ActiveMemory/ctx/internal/config/fs"
	cfgGit "github.com/ActiveMemory/ctx/internal/config/git"
	cfgTime "github.com/ActiveMemory/ctx/internal/config/time"
	cfgToken "github.com/ActiveMemory/ctx/internal/config/token"
	cfgWarn "github.com/ActiveMemory/ctx/internal/config/warn"
	engine "github.com/ActiveMemory/ctx/internal/dream"
	errDream "github.com/ActiveMemory/ctx/internal/err/dream"
	execDream "github.com/ActiveMemory/ctx/internal/exec/dream"
	execGit "github.com/ActiveMemory/ctx/internal/exec/git"
	ctxIo "github.com/ActiveMemory/ctx/internal/io"
	logWarn "github.com/ActiveMemory/ctx/internal/log/warn"
	"github.com/ActiveMemory/ctx/internal/rc"
	writeDream "github.com/ActiveMemory/ctx/internal/write/dream"
)

// minutesPerStep bounds the executor wall-clock budget per step so a
// runaway loop cannot hang a headless cron pass indefinitely.
const minutesPerStep = 2

// normalizeOpts fills unset or non-positive run options from the
// active .ctxrc dream configuration and package defaults. Zero means
// "unset" for direct callers; the dream command rejects non-positive
// flag values first (see CheckBounds), so this never hides user input.
//
// Parameters:
//   - opts: raw run options from CLI flags or direct callers
//
// Returns:
//   - Opts: options with empty/non-positive fields populated from rc
func normalizeOpts(opts Opts) Opts {
	if opts.Source == "" {
		opts.Source = rc.DreamSource()
	}
	if opts.Mode == "" {
		opts.Mode = rc.DreamMode()
	}
	if opts.Max <= 0 {
		opts.Max = rc.DreamMax()
	}
	if opts.Lookback <= 0 {
		opts.Lookback = rc.DreamLookback()
	}
	if opts.Budget <= 0 {
		opts.Budget = rc.DreamBudget()
	}
	return opts
}

// sourceIncludesIdeas reports whether src requests scanning ideas/.
//
// Parameters:
//   - src: validated dream source scope
//
// Returns:
//   - bool: true when src is SourceAll or SourceIdeas
func sourceIncludesIdeas(src cfgDream.Source) bool {
	return src == cfgDream.SourceAll || src == cfgDream.SourceIdeas
}

// sourceIncludesSessions reports whether src requests scanning project
// session traces into dreams/episodes/.
//
// Parameters:
//   - src: validated dream source scope
//
// Returns:
//   - bool: true when src is SourceAll or SourceSessions
func sourceIncludesSessions(src cfgDream.Source) bool {
	return src == cfgDream.SourceAll || src == cfgDream.SourceSessions
}

// dreamDue is the auto-trigger gate honored unless the run is forced.
// The dream must be opt-in enabled; when a cron cadence is configured,
// a fresh pass is deferred until the quiet window has elapsed since the
// latest run, so back-to-back auto passes do not thrash. A forced
// manual run bypasses this entirely.
//
// Parameters:
//   - dreamsDir: the dreams/ notebook directory
//
// Returns:
//   - bool: true when an auto pass is due to proceed
func dreamDue(dreamsDir string) bool {
	if !rc.DreamEnabled() {
		return false
	}
	if rc.DreamCadence() == "" {
		return true
	}
	last, lastErr := engine.LatestRunDir(dreamsDir)
	if lastErr != nil || last == "" {
		return true
	}
	stamp, parseErr := time.Parse(
		cfgDream.RunTimeLayout, filepath.Base(last),
	)
	if parseErr != nil {
		return true
	}
	quiet := time.Duration(rc.DreamQuietMinutes()) * time.Minute
	return time.Since(stamp) >= quiet
}

// selectSources routes source scanning according to opts.Source,
// computing the ideas/ delta and/or syncing deterministic session
// episode digests against prior saved state.
//
// opts.Max bounds the combined delta of the pass: ideas/ files take
// the budget first and sessions get the remainder. When ideas/ use the
// whole budget, the session scan is skipped; the remaining sources
// wait for the next pass.
//
// Parameters:
//   - loc: resolved dream working locations
//   - prior: previously saved SourceState records from dreams/state.json
//   - opts: normalized run parameters
//
// Returns:
//   - sourceSelection: ideas/ and session-episode deltas plus state
//     snapshots for persistence
//   - error: a scan or episode-sync failure
func selectSources(
	loc dreamPaths.Resolved,
	prior []engine.SourceState,
	opts Opts,
) (sourceSelection, error) {
	var sel sourceSelection

	if sourceIncludesIdeas(opts.Source) {
		ideasCurrent, ideasErr := engine.ScanIdeas(loc.Root, loc.Ideas)
		if ideasErr != nil {
			return sourceSelection{}, ideasErr
		}
		ideasDelta := engine.DeltaSelect(prior, ideasCurrent)
		if opts.Max > 0 && len(ideasDelta) > opts.Max {
			ideasDelta = ideasDelta[:opts.Max]
		}
		sel.ideasCurrent = ideasCurrent
		sel.ideasDelta = ideasDelta
	}

	if sourceIncludesSessions(opts.Source) {
		sessionMax := opts.Max
		if opts.Max > 0 {
			sessionMax -= len(sel.ideasDelta)
			if sessionMax <= 0 {
				return sel, nil
			}
		}
		quiet := time.Duration(rc.DreamQuietMinutes()) * time.Minute
		epSync, syncErr := engine.ScanAndSyncEpisodes(
			loc.Root, loc.Dreams, loc.Journal, prior,
			quiet, sessionMax, opts.Lookback, opts.SessionFinder,
		)
		if syncErr != nil {
			return sourceSelection{}, syncErr
		}
		sel.episodes = epSync
	}

	return sel, nil
}

// persistState merges processed ideas/ records together with clean and
// processed episode records over prior state and saves
// dreams/state.json.
//
// Parameters:
//   - dreamsDir: the dreams/ notebook directory
//   - prior: previously saved SourceState records
//   - sel: ideas and episode selections handled in this pass
//
// Returns:
//   - error: non-nil on state persistence failure
func persistState(
	dreamsDir string, prior []engine.SourceState, sel sourceSelection,
) error {
	ideaUpdates := buildIdeaStates(
		prior, sel.ideasCurrent, sel.ideasDelta,
	)
	return mergeAndSaveStates(
		dreamsDir, prior,
		ideaUpdates,
		sel.episodes.CleanStates,
		sel.episodes.ProcessedStates,
	)
}

// buildIdeaStates constructs updated SourceState records for processed
// ideas/ paths, preserving existing lifecycle fields from prior when a
// path has been seen before.
//
// Parameters:
//   - prior: previously saved SourceState records
//   - current: scanned ideas/ relative path to content hash map
//   - processed: ideas/ relative paths processed in this pass
//
// Returns:
//   - []engine.SourceState: updated SourceState records for processed
func buildIdeaStates(
	prior []engine.SourceState,
	current map[string]string,
	processed []string,
) []engine.SourceState {
	if len(processed) == 0 {
		return nil
	}
	priorByPath := make(map[string]engine.SourceState, len(prior))
	for _, s := range prior {
		priorByPath[s.Path] = s
	}
	now := time.Now().UTC()
	updates := make([]engine.SourceState, 0, len(processed))
	for _, p := range processed {
		rec := priorByPath[p]
		rec.Path = p
		rec.Hash = current[p]
		rec.LastModified = now
		rec.LastSurfaced = now
		if rec.Status == "" {
			rec.Status = cfgDream.SourceActive
		}
		updates = append(updates, rec)
	}
	return updates
}

// mergeAndSaveStates overlays one or more slices of updated SourceState
// records onto prior by Path, sorts deterministically by Path, and
// persists the result to dreams/state.json.
//
// Parameters:
//   - dreamsDir: the dreams/ notebook directory
//   - prior: previously saved SourceState records
//   - groups: updated SourceState slices applied in order over prior
//
// Returns:
//   - error: non-nil on SaveState failure
func mergeAndSaveStates(
	dreamsDir string,
	prior []engine.SourceState,
	groups ...[]engine.SourceState,
) error {
	byPath := make(map[string]engine.SourceState, len(prior))
	for _, s := range prior {
		byPath[s.Path] = s
	}
	for _, group := range groups {
		for _, rec := range group {
			if existing, ok := byPath[rec.Path]; ok {
				if rec.SummaryRef == "" {
					rec.SummaryRef = existing.SummaryRef
				}
				if rec.Merit == 0 {
					rec.Merit = existing.Merit
				}
				if len(rec.History) == 0 {
					rec.History = existing.History
				}
			}
			byPath[rec.Path] = rec
		}
	}
	merged := make([]engine.SourceState, 0, len(byPath))
	for _, s := range byPath {
		merged = append(merged, s)
	}
	sort.Slice(merged, func(i, j int) bool {
		return merged[i].Path < merged[j].Path
	})
	return engine.SaveState(dreamsDir, merged)
}

// invoke resolves and runs the configured executor for one bounded
// pass. It stages the embedded ctx-dream skill in runDir for the
// executor to follow, and runs the executor from the project root with
// only Read, Grep, Glob, and Write, in dontAsk mode, with writes
// pre-approved only under runDir and no MCP servers. Around the run it
// snapshots the git work tree outside runDir, so any other repository
// change fails the pass even when the executor ignores the flags.
// Every error is fail-loud; the caller writes the failmark.
//
// Parameters:
//   - cmd: cobra command for the executor's stdout/stderr wiring
//   - loc: resolved dream working locations
//   - runDir: the staging directory (dreams/staging/<ts>/) the
//     executor writes proposals into; Run publishes it after validation
//   - opts: normalized run parameters
//   - sel: ideas and episode selections for this pass
//
// Returns:
//   - error: ExecutorNotFound, StageSkill, TreeSnapshot, ExecutorRun,
//     ExecutorChangedRepo, or ExecutorNoProposals on failure; nil on a
//     clean pass
func invoke(
	cmd *cobra.Command, loc dreamPaths.Resolved,
	runDir string, opts Opts, sel sourceSelection,
) error {
	bin := cfgDream.ExecutorDefaultBin
	if override := rc.DreamExecutor(); override != "" {
		bin = override
	}
	resolved, lookErr := execDream.LookPath(bin)
	if lookErr != nil {
		return errDream.ExecutorNotFound(bin, lookErr)
	}
	relDir, relErr := filepath.Rel(loc.Root, runDir)
	if relErr != nil {
		return errDream.RelPath(relErr)
	}
	rel := filepath.ToSlash(relDir)
	skillPath := filepath.Join(runDir, asset.FileSKILLMd)
	skillData, readErr := readSkill.Content(cfgDream.SkillName)
	if readErr != nil {
		return errDream.StageSkill(skillPath, readErr)
	}
	if writeErr := ctxIo.SafeWriteFile(
		skillPath, skillData, cfgFs.PermSecret,
	); writeErr != nil {
		return errDream.StageSkill(skillPath, writeErr)
	}

	budget := opts.Budget
	prompt := buildPrompt(skillPath, loc, runDir, opts, sel, budget)
	timeout := time.Duration(budget*minutesPerStep) * time.Minute
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	args := []string{
		cfgDream.ExecutorPromptFlag, prompt,
		cfgDream.ExecutorMaxTurnsFlag, strconv.Itoa(budget),
	}
	if model := rc.DreamModel(); model != "" {
		args = append(args, cfgDream.ExecutorModelFlag, model)
	}
	args = append(args,
		cfgDream.ExecutorToolsFlag, cfgDream.ExecutorTools,
		cfgDream.ExecutorPermissionModeFlag, cfgDream.ExecutorPermissionMode,
		cfgDream.ExecutorAllowedToolsFlag,
		fmt.Sprintf(cfgDream.ExecutorWriteRule, rel),
		cfgDream.ExecutorStrictMCPFlag,
	)
	c := execDream.CommandContext(ctx, resolved, args...)
	c.Dir = loc.Root
	if cmd != nil {
		c.Stdout = cmd.OutOrStdout()
		c.Stderr = cmd.ErrOrStderr()
	}

	before, beforeErr := snapshotTree(loc.Root, rel)
	if beforeErr != nil {
		return errDream.TreeSnapshot(beforeErr)
	}
	var runFail error
	if runErr := c.Run(); runErr != nil {
		runFail = errDream.ExecutorRun(bin, runErr)
	}
	after, afterErr := snapshotTree(loc.Root, rel)
	if afterErr != nil {
		return errors.Join(errDream.TreeSnapshot(afterErr), runFail)
	}
	if changed := treeChanges(before, after); len(changed) > 0 {
		return errors.Join(errDream.ExecutorChangedRepo(
			bin, strings.Join(changed, cfgToken.CommaSpace),
		), runFail)
	}
	if runFail != nil {
		return runFail
	}
	if _, statErr := ctxIo.SafeStat(
		filepath.Join(runDir, cfgDream.FileProposals),
	); statErr != nil {
		return errDream.ExecutorNoProposals(
			bin, cfgDream.FileProposals, statErr,
		)
	}
	return nil
}

// snapshotTree records HEAD and the porcelain status and content hash
// of every changed, staged, or untracked file in the git work tree
// outside the run directory. Two snapshots differ when anything there
// changed in between, including a second edit to an already-dirty
// file. Gitignored paths are not listed, so changes to them are not
// seen.
//
// Parameters:
//   - root: the project root, inside the git work tree
//   - rel: the run directory relative to root, with forward slashes
//
// Returns:
//   - treeState: HEAD and the listed files
//   - error: a git failure, such as root outside a work tree
func snapshotTree(root, rel string) (treeState, error) {
	head, headErr := execGit.HeadOID(root)
	if headErr != nil {
		return treeState{}, headErr
	}
	top, topErr := execGit.Run(
		cfgGit.FlagChangeDir, root,
		cfgGit.RevParse, cfgGit.FlagShowToplevel,
	)
	if topErr != nil {
		return treeState{}, topErr
	}
	out, statusErr := execGit.Run(
		cfgGit.FlagNoOptionalLocks, cfgGit.FlagChangeDir, root,
		cfgGit.Status, cfgGit.FlagPorcelainV1, cfgGit.FlagNullTerminated,
		cfgGit.FlagUntrackedAll, cfgGit.FlagNoRenames,
		cfgGit.FlagPathSep, cfgGit.PathspecTop,
		fmt.Sprintf(cfgGit.PathspecExclude, rel),
	)
	if statusErr != nil {
		return treeState{}, statusErr
	}
	topDir := strings.TrimSpace(string(top))
	files := make(map[string]string)
	for _, rec := range strings.Split(
		string(out), cfgGit.StatusRecordSep,
	) {
		if len(rec) <= cfgGit.StatusPathStart {
			continue
		}
		p := rec[cfgGit.StatusPathStart:]
		// A read error (a deleted file, a directory) stands in for
		// the hash; it is the same in both snapshots unless the path
		// changed.
		data, fileErr := ctxIo.SafeReadUserFile(
			filepath.Join(topDir, filepath.FromSlash(p)),
		)
		sum := engine.Hash(data)
		if fileErr != nil {
			sum = fileErr.Error()
		}
		files[p] = rec[:cfgGit.StatusPathStart] + sum
	}
	return treeState{head: head, files: files}, nil
}

// treeChanges lists what differs between two work tree snapshots:
// HEAD when the commit moved, then every path that appeared,
// disappeared, or changed status or content, sorted.
//
// Parameters:
//   - before: the snapshot taken before the executor ran
//   - after: the snapshot taken after it exited
//
// Returns:
//   - []string: the changed paths; empty when nothing changed
func treeChanges(before, after treeState) []string {
	var changed []string
	for p, sum := range before.files {
		if after.files[p] != sum {
			changed = append(changed, p)
		}
	}
	for p := range after.files {
		if _, seen := before.files[p]; !seen {
			changed = append(changed, p)
		}
	}
	sort.Strings(changed)
	if before.head != after.head {
		changed = append([]string{cfgGit.RefHead}, changed...)
	}
	return changed
}

// buildPrompt formats the headless executor prompt with the staged
// skill instructions, the v2 pass parameters, source delta lists,
// historical episode lookback list, and sole allowed output directory.
//
// Parameters:
//   - skillPath: the SKILL.md staged in runDir for the executor
//   - loc: resolved dream working locations
//   - runDir: the staging directory the executor writes proposals into
//   - opts: normalized run parameters
//   - sel: ideas and episode selections for this pass
//   - budget: resolved positive step/turn ceiling
//
// Returns:
//   - string: formatted executor prompt
func buildPrompt(
	skillPath string, loc dreamPaths.Resolved, runDir string,
	opts Opts, sel sourceSelection, budget int,
) string {
	return fmt.Sprintf(
		cfgDream.ExecutorPromptTemplate, skillPath,
		opts.Mode, opts.Source, opts.Max, opts.Lookback, budget,
		loc.Ideas, formatList(sel.ideasDelta),
		loc.Episodes,
		formatList(sel.episodes.ActionableDelta),
		formatList(sel.episodes.LookbackPaths),
		runDir,
	)
}

// formatList joins non-empty path lists with a comma-space separator,
// returning cfgDream.PromptListNone when items is empty.
//
// Parameters:
//   - items: project-relative paths to render
//
// Returns:
//   - string: comma-space joined paths, or "none" when empty
func formatList(items []string) string {
	if len(items) == 0 {
		return cfgDream.PromptListNone
	}
	return strings.Join(items, cfgToken.CommaSpace)
}

// validateRun reads the proposals the executor wrote into runDir and
// finalizes them with engine.FinalizeProposals: ctx dream assigns
// every ID, merges proposals that share one, and drops each proposal
// that fails the schema, cites a missing episode digest, or falls
// below the session threshold. A dropped proposal's reason is printed
// and it is kept in proposals.invalid.json beside the run, so one
// model mistake neither discards the valid proposals nor blocks the
// pass. The episode digests each kept proposal cites are frozen into
// the run directory, then proposals.json is rewritten with the kept
// proposals.
//
// Parameters:
//   - cmd: cobra command for the dropped-proposal notices
//   - projectRoot: absolute path to the project root
//   - dreamsDir: the dreams/ notebook directory
//   - runDir: the staging directory the executor wrote into
//   - ideasCurrent: content hash of each current ideas/ file
//
// Returns:
//   - int: number of proposals kept
//   - error: a read failure, a failure to freeze a cited digest, or a
//     failure to rewrite the proposal files
func validateRun(
	cmd *cobra.Command,
	projectRoot, dreamsDir, runDir string,
	ideasCurrent map[string]string,
) (int, error) {
	proposals, readErr := engine.ReadProposals(runDir)
	if readErr != nil {
		return 0, readErr
	}
	var dropped []engine.Proposal
	kept := engine.FinalizeProposals(
		dreamsDir, ideasCurrent, proposals,
		func(p engine.Proposal, reason error) {
			writeDream.DroppedProposal(cmd, reason)
			dropped = append(dropped, p)
		},
	)
	for _, p := range kept {
		if snapErr := engine.SnapshotEvidence(
			projectRoot, runDir, p,
		); snapErr != nil {
			return 0, snapErr
		}
	}
	if len(dropped) > 0 {
		if writeErr := engine.WriteProposals(
			filepath.Join(runDir, cfgDream.FileInvalidProposals), dropped,
		); writeErr != nil {
			return 0, writeErr
		}
	}
	if writeErr := engine.WriteProposals(
		filepath.Join(runDir, cfgDream.FileProposals), kept,
	); writeErr != nil {
		return 0, writeErr
	}
	return len(kept), nil
}

// failRun handles a run-level failure: it writes the failmark and
// moves the staging directory to dreams/failed/<ts>/, where review
// never lists it but its output stays for inspection. State is left
// alone, so the next pass retries the same delta. A failed move only
// warns.
//
// Parameters:
//   - cmd: cobra command for output
//   - dreamsDir: the dreams/ notebook directory
//   - runDir: the staging directory of the failed pass
func failRun(cmd *cobra.Command, dreamsDir, runDir string) {
	writeFailmark(cmd, dreamsDir)
	parent := filepath.Join(dreamsDir, cfgDream.DirFailedRuns)
	if mkErr := ctxIo.SafeMkdirAll(
		parent, cfgFs.PermRestrictedDir,
	); mkErr != nil {
		logWarn.Warn(cfgWarn.Mkdir, parent, mkErr)
		return
	}
	failedDir := filepath.Join(parent, filepath.Base(runDir))
	if mvErr := ctxIo.SafeRename(runDir, failedDir); mvErr != nil {
		logWarn.Warn(cfgWarn.Rename, runDir, mvErr)
		return
	}
	writeDream.FailedRun(cmd, failedDir)
}

// writeFailmark records the fail-loud failmark under dreams/ and
// reports it, so a missing/failed executor never silently no-ops.
//
// Parameters:
//   - cmd: cobra command for output
//   - dreamsDir: the dreams/ notebook directory
func writeFailmark(cmd *cobra.Command, dreamsDir string) {
	path := filepath.Join(dreamsDir, cfgDream.FileFailed)
	stamp := time.Now().UTC().Format(cfgTime.RFC3339Compact) +
		cfgToken.NewlineLF
	if writeErr := ctxIo.SafeWriteFile(
		path, []byte(stamp), cfgFs.PermSecret,
	); writeErr != nil {
		logWarn.Warn(cfgWarn.Write, path, writeErr)
		return
	}
	writeDream.Failmark(cmd, path)
}

// clearFailmark removes the failmark after a successful pass, so
// dreams/.failed only ever means that the last pass failed.
//
// Parameters:
//   - dreamsDir: the dreams/ notebook directory
func clearFailmark(dreamsDir string) {
	path := filepath.Join(dreamsDir, cfgDream.FileFailed)
	if rmErr := os.Remove(path); rmErr != nil && !os.IsNotExist(rmErr) {
		logWarn.Warn(cfgWarn.Remove, path, rmErr)
	}
}
