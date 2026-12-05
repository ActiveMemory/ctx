//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package pass

import (
	"context"
	"fmt"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	dreamPaths "github.com/ActiveMemory/ctx/internal/cli/dream/core/paths"
	cfgDream "github.com/ActiveMemory/ctx/internal/config/dream"
	cfgFs "github.com/ActiveMemory/ctx/internal/config/fs"
	cfgTime "github.com/ActiveMemory/ctx/internal/config/time"
	cfgToken "github.com/ActiveMemory/ctx/internal/config/token"
	engine "github.com/ActiveMemory/ctx/internal/dream"
	errDream "github.com/ActiveMemory/ctx/internal/err/dream"
	execDream "github.com/ActiveMemory/ctx/internal/exec/dream"
	ctxIo "github.com/ActiveMemory/ctx/internal/io"
	"github.com/ActiveMemory/ctx/internal/rc"
	writeDream "github.com/ActiveMemory/ctx/internal/write/dream"
)

// minutesPerStep bounds the executor wall-clock budget per step so a
// runaway loop cannot hang a headless cron pass indefinitely.
const minutesPerStep = 2

// normalizeOpts fills unset or non-positive run options from the
// active .ctxrc dream configuration and package defaults.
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
// computing the bounded ideas/ delta and/or syncing deterministic
// session episode digests against prior saved state.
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
		quiet := time.Duration(rc.DreamQuietMinutes()) * time.Minute
		epSync, syncErr := engine.ScanAndSyncEpisodes(
			loc.Root, loc.Dreams, loc.Journal, prior,
			quiet, opts.Max, opts.Lookback, opts.SessionFinder,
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
// pass. A missing executor binary is a fail-loud error; the caller
// writes the failmark. The executor reads ideas/ and/or episode digests
// and writes proposals only into runDir.
//
// Parameters:
//   - cmd: cobra command for the executor's stdout/stderr wiring
//   - loc: resolved dream working locations
//   - runDir: per-run directory the executor writes proposals into
//   - opts: normalized run parameters
//   - sel: ideas and episode selections for this pass
//
// Returns:
//   - error: ExecutorNotFound or ExecutorRun on failure; nil on a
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

	budget := opts.Budget
	if budget <= 0 {
		budget = cfgDream.DefaultBudget
	}
	prompt := buildPrompt(loc, runDir, opts, sel, budget)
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
	c := execDream.CommandContext(ctx, resolved, args...)
	c.Dir = loc.Root
	if cmd != nil {
		c.Stdout = cmd.OutOrStdout()
		c.Stderr = cmd.ErrOrStderr()
	}
	if runErr := c.Run(); runErr != nil {
		return errDream.ExecutorRun(bin, runErr)
	}
	return nil
}

// buildPrompt formats the headless executor prompt with the v2 pass
// parameters, source delta lists, historical episode lookback list,
// and sole allowed output directory.
//
// Parameters:
//   - loc: resolved dream working locations
//   - runDir: per-run directory the executor writes proposals into
//   - opts: normalized run parameters
//   - sel: ideas and episode selections for this pass
//   - budget: resolved positive step/turn ceiling
//
// Returns:
//   - string: formatted executor prompt
func buildPrompt(
	loc dreamPaths.Resolved, runDir string,
	opts Opts, sel sourceSelection, budget int,
) string {
	return fmt.Sprintf(
		cfgDream.ExecutorPromptTemplate,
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
// validates each against the proposal schema, returning the count of
// valid proposals.
//
// Parameters:
//   - runDir: the per-run directory the executor wrote into
//
// Returns:
//   - int: number of schema-valid proposals
//   - error: a read failure or the first invalid-proposal error
func validateRun(runDir string) (int, error) {
	proposals, readErr := engine.ReadProposals(runDir)
	if readErr != nil {
		return 0, readErr
	}
	for _, p := range proposals {
		if validErr := engine.ProposalValid(p); validErr != nil {
			return 0, validErr
		}
	}
	return len(proposals), nil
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
	); writeErr == nil {
		writeDream.Failmark(cmd, path)
	}
}
