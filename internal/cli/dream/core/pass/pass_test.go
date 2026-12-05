//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package pass_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	readSkill "github.com/ActiveMemory/ctx/internal/assets/read/skill"
	"github.com/ActiveMemory/ctx/internal/cli/dream"
	"github.com/ActiveMemory/ctx/internal/cli/dream/core/dispose"
	"github.com/ActiveMemory/ctx/internal/cli/dream/core/pass"
	"github.com/ActiveMemory/ctx/internal/cli/dream/core/review"
	"github.com/ActiveMemory/ctx/internal/config/asset"
	"github.com/ActiveMemory/ctx/internal/config/claude"
	cfgDir "github.com/ActiveMemory/ctx/internal/config/dir"
	cfgDream "github.com/ActiveMemory/ctx/internal/config/dream"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	cFlag "github.com/ActiveMemory/ctx/internal/config/flag"
	cfgFs "github.com/ActiveMemory/ctx/internal/config/fs"
	engine "github.com/ActiveMemory/ctx/internal/dream"
	"github.com/ActiveMemory/ctx/internal/entity"
	errCli "github.com/ActiveMemory/ctx/internal/err/cli"
	errDream "github.com/ActiveMemory/ctx/internal/err/dream"
	ctxIo "github.com/ActiveMemory/ctx/internal/io"
	logWarn "github.com/ActiveMemory/ctx/internal/log/warn"
	"github.com/ActiveMemory/ctx/internal/rc"
)

// passFixture bundles the hermetic temp project paths used across pass
// integration tests.
type passFixture struct {
	root       string
	home       string
	dreamsDir  string
	markerPath string
}

// execMarker mirrors the JSON record emitted by the fake executor.
// Runs lists the published run directories under dreams/ while the
// executor ran.
type execMarker struct {
	Args []string `json:"args"`
	Cwd  string   `json:"cwd"`
	Runs []string `json:"runs"`
}

// TestRunInvalidSource verifies an unrecognized --source exits non-zero
// immediately even when dream.enabled is false and Force is false,
// without creating dreams/ or invoking the executor.
func TestRunInvalidSource(t *testing.T) {
	fix := setupPassProject(t, "  enabled: false\n")

	cmd, _ := newCapturedCmd()
	err := pass.Run(cmd, pass.Opts{
		Source: "bogus",
		Force:  false,
		SessionFinder: func(string) ([]*entity.Session, error) {
			t.Error("SessionFinder must not be called on invalid source")
			return nil, nil
		},
	})
	if err == nil {
		t.Fatal("pass.Run(source=bogus) = nil, want error")
	}
	for _, want := range []string{"invalid dream source", `"bogus"`} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error = %q, want substring %q", err.Error(), want)
		}
	}
	assertNoMarker(t, fix.markerPath)
	if _, statErr := os.Stat(fix.dreamsDir); !os.IsNotExist(statErr) {
		t.Fatalf("dreams/ should not be created on invalid source: %v", statErr)
	}
}

// TestCmdRejectsNonPositiveBounds verifies an explicit zero or negative
// --max, --lookback, or --budget fails before dreams/ is created or the
// executor runs, instead of silently becoming the configured default.
func TestCmdRejectsNonPositiveBounds(t *testing.T) {
	for _, tc := range []struct {
		flag  string
		value int
	}{
		{cFlag.Max, 0},
		{cFlag.Max, -1},
		{cFlag.Lookback, 0},
		{cFlag.Lookback, -1},
		{cFlag.Budget, 0},
		{cFlag.Budget, -1},
	} {
		t.Run(tc.flag+"_"+strconv.Itoa(tc.value), func(t *testing.T) {
			fix := setupPassProject(t, "  enabled: true\n")
			c := dream.Cmd()
			_, buf := newCapturedCmd()
			c.SetOut(buf)
			c.SetErr(buf)
			c.SetArgs([]string{
				cFlag.PrefixLong + tc.flag, strconv.Itoa(tc.value),
				cFlag.PrefixLong + cFlag.Force,
			})
			err := c.Execute()
			want := errCli.FlagNotPositive(tc.flag, tc.value)
			if err == nil || err.Error() != want.Error() {
				t.Fatalf("ctx dream --%s %d: err = %v, want %v",
					tc.flag, tc.value, err, want)
			}
			assertNoMarker(t, fix.markerPath)
			if _, statErr := os.Stat(fix.dreamsDir); !os.IsNotExist(statErr) {
				t.Fatalf("dreams/ should not be created: %v", statErr)
			}
		})
	}
}

// TestRunCleanDeltaShortCircuit verifies a routine session with zero
// actionable signals saves its clean fingerprint to dreams/state.json,
// creates no episode file, prints nothing-to-dream, and skips the
// executor on both the first pass and subsequent re-runs.
func TestRunCleanDeltaShortCircuit(t *testing.T) {
	fix := setupPassProject(t, "  enabled: true\n  quiet_minutes: 60\n")

	oldTime := time.Now().UTC().Add(-3 * time.Hour)
	srcFile := filepath.Join(t.TempDir(), "clean.jsonl")
	writeTimedFile(t, srcFile, "{\"clean\":true}\n", oldTime)

	sess := cleanSession("sess-clean-01", srcFile, fix.root, oldTime)
	finder := func(string) ([]*entity.Session, error) {
		return []*entity.Session{sess}, nil
	}

	cmd1, buf1 := newCapturedCmd()
	if err := pass.Run(cmd1, pass.Opts{
		Source:        cfgDream.SourceSessions,
		Force:         true,
		SessionFinder: finder,
	}); err != nil {
		t.Fatalf("first pass.Run: %v", err)
	}

	assertNoMarker(t, fix.markerPath)
	assertNoEpisodeFiles(t, fix.dreamsDir)

	wantNothing := desc.Text(text.DescKeyWriteDreamNothing)
	if !strings.Contains(buf1.String(), wantNothing) {
		t.Fatalf("first pass output missing %q:\n%s", wantNothing, buf1.String())
	}

	states, stateErr := engine.LoadState(fix.dreamsDir)
	if stateErr != nil {
		t.Fatalf("LoadState: %v", stateErr)
	}
	wantKey := "dreams/episodes/sess-clean-01.json"
	st, found := findState(states, wantKey)
	if !found {
		t.Fatalf("dreams/state.json missing clean session %q: %+v", wantKey, states)
	}
	if st.Hash == "" {
		t.Errorf("clean session state recorded empty Hash: %+v", st)
	}
	if st.Status != cfgDream.SourceActive {
		t.Errorf("clean session Status = %q, want %q", st.Status, cfgDream.SourceActive)
	}
	runDirs, dirsErr := engine.RunDirs(fix.dreamsDir)
	if dirsErr != nil {
		t.Fatalf("RunDirs: %v", dirsErr)
	}
	if len(runDirs) != 0 {
		t.Fatalf("clean short-circuit created run dirs: %v", runDirs)
	}

	// Re-run pass over the unchanged clean session: still skips executor.
	cmd2, buf2 := newCapturedCmd()
	if err := pass.Run(cmd2, pass.Opts{
		Source:        cfgDream.SourceSessions,
		Force:         true,
		SessionFinder: finder,
	}); err != nil {
		t.Fatalf("second pass.Run: %v", err)
	}
	assertNoMarker(t, fix.markerPath)
	assertNoEpisodeFiles(t, fix.dreamsDir)
	if !strings.Contains(buf2.String(), wantNothing) {
		t.Fatalf("second pass output missing %q:\n%s", wantNothing, buf2.String())
	}
}

// TestRunLiveSessionQuietWindowSkip verifies a friction-bearing session
// whose source transcript was modified within quiet_minutes is skipped
// without invoking the executor, writing an episode digest, or updating
// dreams/state.json.
func TestRunLiveSessionQuietWindowSkip(t *testing.T) {
	fix := setupPassProject(t, "  enabled: true\n  quiet_minutes: 60\n")

	liveTime := time.Now().UTC().Add(-2 * time.Minute)
	srcFile := filepath.Join(t.TempDir(), "live.jsonl")
	writeTimedFile(t, srcFile, "{\"live\":true}\n", liveTime)

	sess := frictionSession("sess-live-01", srcFile, fix.root, fix.home, liveTime)
	cmd, buf := newCapturedCmd()
	if err := pass.Run(cmd, pass.Opts{
		Source: cfgDream.SourceSessions,
		Force:  true,
		SessionFinder: func(string) ([]*entity.Session, error) {
			return []*entity.Session{sess}, nil
		},
	}); err != nil {
		t.Fatalf("pass.Run: %v", err)
	}

	assertNoMarker(t, fix.markerPath)
	assertNoEpisodeFiles(t, fix.dreamsDir)

	wantNothing := desc.Text(text.DescKeyWriteDreamNothing)
	if !strings.Contains(buf.String(), wantNothing) {
		t.Fatalf("output missing %q:\n%s", wantNothing, buf.String())
	}
	states, stateErr := engine.LoadState(fix.dreamsDir)
	if stateErr != nil {
		t.Fatalf("LoadState: %v", stateErr)
	}
	if len(states) != 0 {
		t.Fatalf("live session must be omitted from dreams/state.json, got %+v", states)
	}
}

// TestRunSkipsExecutorSessions verifies a session whose user turn
// opens with the executor prompt lead-in, the dream's own executor run
// under any prompt version, is skipped before fingerprinting: no
// executor call, no digest, no state record. A human session that
// mentions the skill mid-sentence is still mined.
func TestRunSkipsExecutorSessions(t *testing.T) {
	current := fmt.Sprintf(cfgDream.ExecutorPromptTemplate,
		"dreams/20260101T000000Z/SKILL.md", "discipline", "sessions",
		50, 10, 30, "ideas", "none", "dreams/episodes", "none", "none",
		"dreams/20260101T000000Z")
	for _, tc := range []struct {
		name   string
		prompt string
		skip   bool
	}{
		{"v1_prompt", "Run the ctx-dream skill in discipline mode over " +
			"at most 50 ideas files with a step budget of 30.", true},
		{"v2_prompt", "Run the ctx-dream skill in discipline mode " +
			"(source=sessions, max=50, lookback=10, budget=30).", true},
		{"current_prompt", current, true},
		{"reminder_first", "<system-reminder>\nctx loaded\n" +
			"</system-reminder>\n" + current, true},
		{"human_mention", "Explain why Run the ctx-dream skill " +
			"in discipline mode failed", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fix := setupPassProject(t, "  enabled: true\n  quiet_minutes: 60\n")
			old := time.Now().UTC().Add(-3 * time.Hour)
			src := filepath.Join(t.TempDir(), "exec.jsonl")
			writeTimedFile(t, src, "{\"exec\":true}\n", old)
			sess := frictionSession("sess-exec-01", src, fix.root, fix.home, old)
			sess.Messages[0].Text = tc.prompt

			cmd, buf := newCapturedCmd()
			if err := pass.Run(cmd, pass.Opts{
				Source: cfgDream.SourceSessions,
				Force:  true,
				SessionFinder: func(string) ([]*entity.Session, error) {
					return []*entity.Session{sess}, nil
				},
			}); err != nil {
				t.Fatalf("pass.Run: %v", err)
			}
			if !tc.skip {
				readMarker(t, fix.markerPath)
				return
			}
			assertNoMarker(t, fix.markerPath)
			assertNoEpisodeFiles(t, fix.dreamsDir)
			wantNothing := desc.Text(text.DescKeyWriteDreamNothing)
			if !strings.Contains(buf.String(), wantNothing) {
				t.Errorf("output missing %q:\n%s", wantNothing, buf.String())
			}
			states, stateErr := engine.LoadState(fix.dreamsDir)
			if stateErr != nil || len(states) != 0 {
				t.Errorf("LoadState = %+v, %v; want no records", states, stateErr)
			}
		})
	}
}

// TestRunCrashFailmarkAndUntouchedState verifies a mid-pass executor
// crash (even after writing truncated JSON into proposals.json) writes
// dreams/.failed, moves the run directory to dreams/failed/<ts>/ so
// review/dispose of earlier valid runs keeps working while the partial
// output stays for inspection, preserves the atomically written
// episode digest, and leaves dreams/state.json untouched so a
// subsequent retry re-enters the actionable delta cleanly and clears
// the failmark.
func TestRunCrashFailmarkAndUntouchedState(t *testing.T) {
	fix := setupPassProject(t, "  enabled: true\n  quiet_minutes: 60\n")

	// Seed an earlier valid run so we prove a crashed pass writing
	// truncated proposals.json never poisons multi-run review.
	const earlierID = "earlier-valid-1"
	earlierRunDir := seedValidRun(t, fix.dreamsDir, stampAgo(time.Hour), earlierID)

	oldTime := time.Now().UTC().Add(-3 * time.Hour)
	srcFile := filepath.Join(t.TempDir(), "crash.jsonl")
	writeTimedFile(t, srcFile, "{\"turn\":1}\n", oldTime)

	sess := pivotSession("sess-crash-01", srcFile, oldTime, false)
	finder := func(string) ([]*entity.Session, error) {
		return []*entity.Session{sess}, nil
	}

	t.Setenv("FAKE_EXEC_PROPOSALS", `[{"id":"partial-broken"`)
	t.Setenv("FAKE_EXEC_EXIT", "1")
	cmd1, buf1 := newCapturedCmd()
	err := pass.Run(cmd1, pass.Opts{
		Source:        cfgDream.SourceSessions,
		Force:         true,
		SessionFinder: finder,
	})
	if err == nil {
		t.Fatal("pass.Run with crashing executor = nil, want error")
	}

	readMarker(t, fix.markerPath)

	failmarkPath := filepath.Join(fix.dreamsDir, cfgDream.FileFailed)
	failData, readErr := os.ReadFile(failmarkPath)
	if readErr != nil {
		t.Fatalf("expected failmark at %s: %v", failmarkPath, readErr)
	}
	if strings.TrimSpace(string(failData)) == "" {
		t.Fatalf("failmark %s is empty", failmarkPath)
	}
	if !strings.Contains(buf1.String(), failmarkPath) {
		t.Errorf("output missing failmark path %q:\n%s", failmarkPath, buf1.String())
	}

	runDirsAfterCrash, dirsErr := engine.RunDirs(fix.dreamsDir)
	if dirsErr != nil {
		t.Fatalf("RunDirs after crash: %v", dirsErr)
	}
	if len(runDirsAfterCrash) != 1 || runDirsAfterCrash[0] != earlierRunDir {
		t.Fatalf("crashed run must leave the review set; got %v, want [%s]",
			runDirsAfterCrash, earlierRunDir)
	}
	failedDir := failedRunDir(t, fix.dreamsDir)
	partial, partialErr := os.ReadFile(
		filepath.Join(failedDir, cfgDream.FileProposals),
	)
	if partialErr != nil || string(partial) != `[{"id":"partial-broken"` {
		t.Fatalf("failed run must keep the partial proposals: %q, %v",
			partial, partialErr)
	}
	wantKept := fmt.Sprintf(desc.Text(text.DescKeyWriteDreamFailedRun), failedDir)
	if !strings.Contains(buf1.String(), wantKept) {
		t.Errorf("output missing %q:\n%s", wantKept, buf1.String())
	}

	revCmd, revBuf := newCapturedCmd()
	if revErr := review.Run(revCmd); revErr != nil {
		t.Fatalf("review.Run after crashed pass must succeed: %v", revErr)
	}
	if !strings.Contains(revBuf.String(), earlierID) {
		t.Fatalf("review.Run after crash missing earlier valid proposal %q:\n%s",
			earlierID, revBuf.String())
	}
	if strings.Contains(revBuf.String(), "partial-broken") {
		t.Fatalf("review.Run surfaced partial crashed proposal:\n%s", revBuf.String())
	}

	epPath := filepath.Join(
		fix.dreamsDir, cfgDream.DirEpisodes, "sess-crash-01.json",
	)
	if _, statErr := os.Stat(epPath); statErr != nil {
		t.Fatalf("episode digest should exist on disk before crash: %v", statErr)
	}

	states, stateErr := engine.LoadState(fix.dreamsDir)
	if stateErr != nil {
		t.Fatalf("LoadState after crash: %v", stateErr)
	}
	wantKey := "dreams/episodes/sess-crash-01.json"
	if _, found := findState(states, wantKey); found {
		t.Fatalf("crashed pass must not mark %q in dreams/state.json", wantKey)
	}

	// Retry after executor recovers: session must re-enter delta cleanly.
	if rmErr := os.Remove(fix.markerPath); rmErr != nil {
		t.Fatalf("remove first marker: %v", rmErr)
	}
	t.Setenv("FAKE_EXEC_EXIT", "")
	setFakeProposals(t, []engine.Proposal{
		{
			Targets:    []string{wantKey},
			Status:     cfgDream.StatusRecurringTrap,
			Action:     cfgDream.ActionPromoteLearning,
			Evidence:   "sess-crash-01 turn 2",
			Confidence: cfgDream.ConfidenceHigh,
			Rationale:  "Windows schannel TLS failure resolved with openssl",
			PatternKey: "git-fetch-tls",
		},
	})

	cmd2, _ := newCapturedCmd()
	if retryErr := pass.Run(cmd2, pass.Opts{
		Source:        cfgDream.SourceSessions,
		Force:         true,
		SessionFinder: finder,
	}); retryErr != nil {
		t.Fatalf("retry pass.Run: %v", retryErr)
	}

	retryMarker := readMarker(t, fix.markerPath)
	prompt := extractPromptArg(t, retryMarker.Args)
	if !strings.Contains(prompt, wantKey) {
		t.Errorf("retry executor prompt missing %q:\n%s", wantKey, prompt)
	}

	statesAfter, afterErr := engine.LoadState(fix.dreamsDir)
	if afterErr != nil {
		t.Fatalf("LoadState after retry: %v", afterErr)
	}
	if _, found := findState(statesAfter, wantKey); !found {
		t.Fatalf("retry pass must record %q in dreams/state.json", wantKey)
	}
	if _, statErr := os.Stat(failmarkPath); !os.IsNotExist(statErr) {
		t.Fatalf("successful retry must remove the failmark %s: %v",
			failmarkPath, statErr)
	}
}

// TestRunInvalidProposalDropped verifies proposal schema violations
// (missing pattern_key, or a mechanical archive action on an episode
// target) and a target citing a digest that does not exist drop only
// the offending proposal: the pass succeeds, prints the reason, keeps
// the dropped proposal in proposals.invalid.json under the ID ctx
// dream assigned, keeps the valid ones for review, and advances
// dreams/state.json so the next pass does not resend the same delta.
func TestRunInvalidProposalDropped(t *testing.T) {
	missingKey := func(epKey string) engine.Proposal {
		return engine.Proposal{
			ID:         "bad-key-1",
			Targets:    []string{epKey},
			Status:     cfgDream.StatusRecurringTrap,
			Action:     cfgDream.ActionPromoteLearning,
			Evidence:   "sess-bad-key turn 2",
			Confidence: cfgDream.ConfidenceHigh,
			Rationale:  "missing pattern_key must fail validation",
			PatternKey: "",
		}
	}
	const missingDigest = "dreams/episodes/nope.json"
	cases := []struct {
		name      string
		sessID    string
		withValid bool
		proposal  func(epKey string) engine.Proposal
		wantErr   func(p engine.Proposal) error
		wantSub   string
	}{
		{
			name:      "missing_pattern_key",
			sessID:    "sess-bad-key",
			withValid: true,
			proposal:  missingKey,
			wantErr:   engine.ProposalValid,
			wantSub:   cfgDream.FieldPatternKey,
		},
		{
			name:      "disallowed_archive_action",
			sessID:    "sess-bad-act",
			withValid: true,
			proposal: func(epKey string) engine.Proposal {
				return engine.Proposal{
					ID:         "bad-act-1",
					Targets:    []string{epKey},
					Status:     cfgDream.StatusRecurringTrap,
					Action:     cfgDream.ActionArchive,
					Evidence:   "sess-bad-act turn 2",
					Confidence: cfgDream.ConfidenceHigh,
					Rationale:  "archive is forbidden on episodes",
					PatternKey: "archive-trap",
				}
			},
			wantErr: func(p engine.Proposal) error {
				return errDream.EpisodeAction(p.ID, cfgDream.ActionArchive)
			},
			wantSub: cfgDream.ActionArchive,
		},
		{
			name:      "missing_digest",
			sessID:    "sess-no-digest",
			withValid: true,
			proposal: func(epKey string) engine.Proposal {
				return engine.Proposal{
					Targets:    []string{missingDigest, epKey},
					Status:     cfgDream.StatusRecurringTrap,
					Action:     cfgDream.ActionPromoteLearning,
					Evidence:   "sess-no-digest turn 2",
					Confidence: cfgDream.ConfidenceHigh,
					Rationale:  "cites a digest no pass wrote",
					PatternKey: "nope-key",
				}
			},
			wantErr: func(p engine.Proposal) error {
				return errDream.InvalidProposal(p.ID, fmt.Sprintf(
					cfgDream.ReasonUnknownValue,
					cfgDream.FieldTargets, missingDigest,
				))
			},
			wantSub: missingDigest,
		},
		{
			name:     "all_invalid",
			sessID:   "sess-all-bad",
			proposal: missingKey,
			wantErr:  engine.ProposalValid,
			wantSub:  cfgDream.FieldPatternKey,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fix := setupPassProject(t, "  enabled: true\n  quiet_minutes: 60\n")

			const earlierID = "earlier-valid-1"
			earlierRunDir := seedValidRun(t, fix.dreamsDir, stampAgo(time.Hour), earlierID)

			oldTime := time.Now().UTC().Add(-3 * time.Hour)
			srcFile := filepath.Join(t.TempDir(), tc.sessID+".jsonl")
			writeTimedFile(t, srcFile, "{\"turn\":1}\n", oldTime)

			epKey := "dreams/episodes/" + tc.sessID + ".json"
			badProp := tc.proposal(epKey)
			emitted := []engine.Proposal{badProp}
			var wantKept []string
			if tc.withValid {
				goodProp := engine.Proposal{
					Targets:    []string{epKey},
					Status:     cfgDream.StatusRecurringTrap,
					Action:     cfgDream.ActionPromoteLearning,
					Evidence:   tc.sessID + " turn 3",
					Confidence: cfgDream.ConfidenceHigh,
					Rationale:  "a valid sibling survives the drop",
					PatternKey: "git-fetch-tls",
				}
				emitted = []engine.Proposal{goodProp, badProp}
				wantKept = []string{engine.ProposalPatternID(goodProp.PatternKey)}
			}
			setFakeProposals(t, emitted)
			// ctx dream assigns every ID, a dropped proposal's included.
			badProp.ID = engine.ProposalPatternID(badProp.PatternKey)

			sess := pivotSession(tc.sessID, srcFile, oldTime, false)
			opts := pass.Opts{
				Source: cfgDream.SourceSessions,
				Force:  true,
				SessionFinder: func(string) ([]*entity.Session, error) {
					return []*entity.Session{sess}, nil
				},
			}
			cmd, buf := newCapturedCmd()
			if err := pass.Run(cmd, opts); err != nil {
				t.Fatalf("pass.Run(%s) = %v, want nil (invalid proposals are dropped)",
					tc.name, err)
			}
			wantDrop := fmt.Sprintf(
				desc.Text(text.DescKeyWriteDreamDroppedProposal),
				tc.wantErr(badProp),
			)
			if !strings.Contains(wantDrop, tc.wantSub) ||
				!strings.Contains(buf.String(), wantDrop) {
				t.Errorf("output missing %q (naming %q):\n%s",
					wantDrop, tc.wantSub, buf.String())
			}

			runDirs, dirsErr := engine.RunDirs(fix.dreamsDir)
			if dirsErr != nil || len(runDirs) != 2 || runDirs[0] != earlierRunDir {
				t.Fatalf("RunDirs = %v, %v; want [%s <this run>]",
					runDirs, dirsErr, earlierRunDir)
			}
			runDir := runDirs[1]
			kept, keptErr := engine.ReadProposals(runDir)
			if keptErr != nil {
				t.Fatalf("ReadProposals(%s): %v", runDir, keptErr)
			}
			var keptIDs []string
			for _, p := range kept {
				keptIDs = append(keptIDs, p.ID)
			}
			if !slices.Equal(keptIDs, wantKept) {
				t.Errorf("kept proposals = %v, want %v", keptIDs, wantKept)
			}
			if !tc.withValid {
				raw, rawErr := os.ReadFile(filepath.Join(runDir, cfgDream.FileProposals))
				if rawErr != nil || strings.TrimSpace(string(raw)) != "[]" {
					t.Errorf("all-invalid %s = %q, %v; want []",
						cfgDream.FileProposals, raw, rawErr)
				}
			}
			invalidRaw, invalidErr := os.ReadFile(
				filepath.Join(runDir, cfgDream.FileInvalidProposals),
			)
			var invalid []engine.Proposal
			if invalidErr != nil ||
				json.Unmarshal(invalidRaw, &invalid) != nil ||
				len(invalid) != 1 || invalid[0].ID != badProp.ID {
				t.Errorf("%s = %q, %v; want only %q",
					cfgDream.FileInvalidProposals, invalidRaw, invalidErr, badProp.ID)
			}

			revCmd, revBuf := newCapturedCmd()
			if revErr := review.Run(revCmd); revErr != nil {
				t.Fatalf("review.Run after dropping proposals: %v", revErr)
			}
			for _, id := range append([]string{earlierID}, wantKept...) {
				if !strings.Contains(revBuf.String(), id) {
					t.Errorf("review.Run missing pending proposal %q:\n%s",
						id, revBuf.String())
				}
			}
			if strings.Contains(revBuf.String(), badProp.ID) {
				t.Errorf("review.Run surfaced dropped proposal %q:\n%s",
					badProp.ID, revBuf.String())
			}

			accCmd, _ := newCapturedCmd()
			if accErr := dispose.Accept(accCmd, badProp.ID, dispose.Options{}); accErr == nil {
				t.Errorf("dispose.Accept(%q) succeeded, want error for a dropped proposal",
					badProp.ID)
			}

			states, stateErr := engine.LoadState(fix.dreamsDir)
			if stateErr != nil {
				t.Fatalf("LoadState: %v", stateErr)
			}
			if _, found := findState(states, epKey); !found {
				t.Errorf("pass with dropped proposals must record %q in dreams/state.json",
					epKey)
			}
			failmarkPath := filepath.Join(fix.dreamsDir, cfgDream.FileFailed)
			if _, statErr := os.Stat(failmarkPath); !os.IsNotExist(statErr) {
				t.Errorf("dropped proposals must not write the failmark: %v", statErr)
			}

			// The delta is consumed: the next pass does not resend it.
			if rmErr := os.Remove(fix.markerPath); rmErr != nil {
				t.Fatalf("remove first marker: %v", rmErr)
			}
			cmd2, buf2 := newCapturedCmd()
			if err := pass.Run(cmd2, opts); err != nil {
				t.Fatalf("second pass.Run: %v", err)
			}
			assertNoMarker(t, fix.markerPath)
			wantNothing := desc.Text(text.DescKeyWriteDreamNothing)
			if !strings.Contains(buf2.String(), wantNothing) {
				t.Errorf("second pass output missing %q:\n%s", wantNothing, buf2.String())
			}
		})
	}
}

// TestRunEnforcesSessionThreshold verifies that ctx dream, not the
// executor, assigns each proposal's ID and enforces the session
// threshold: a pattern cited by two sessions, or by one unwrapped
// session whose pivot chain cost cfgDream.PivotMinFailures failed
// calls, is kept under ProposalPatternID(pattern_key) whatever id the
// executor wrote; one wrapped-up session, or one session with a
// cheaper chain, is dropped with the threshold reason.
func TestRunEnforcesSessionThreshold(t *testing.T) {
	const (
		patternKey = "git-fetch-tls"
		modelID    = "model-written-id"
	)
	cases := []struct {
		name     string
		sessions []string
		pivot    bool
		wrapped  bool
		wantKept bool
	}{
		{"one session with a costly pivot", []string{"sess-pivot"}, true, false, true},
		{"one wrapped-up session", []string{"sess-wrapped"}, true, true, false},
		{"one session with a cheap pivot", []string{"sess-cheap"}, false, false, false},
		{"two sessions", []string{"sess-one", "sess-two"}, false, false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fix := setupPassProject(t, "  enabled: true\n  quiet_minutes: 60\n")
			oldTime := time.Now().UTC().Add(-3 * time.Hour)
			var sessions []*entity.Session
			var targets []string
			for _, id := range tc.sessions {
				src := filepath.Join(t.TempDir(), id+".jsonl")
				writeTimedFile(t, src, "{\"turn\":1}\n", oldTime)
				sess := frictionSession(id, src, fix.root, fix.home, oldTime)
				if tc.pivot {
					sess = pivotSession(id, src, oldTime, tc.wrapped)
				}
				sessions = append(sessions, sess)
				targets = append(targets, "dreams/episodes/"+id+".json")
			}
			setFakeProposals(t, []engine.Proposal{{
				ID:         modelID,
				Targets:    targets,
				Status:     cfgDream.StatusRecurringTrap,
				Action:     cfgDream.ActionPromoteLearning,
				Evidence:   "turn 2",
				Confidence: cfgDream.ConfidenceHigh,
				Rationale:  "schannel fails until openssl is pinned",
				PatternKey: patternKey,
			}})

			cmd, buf := newCapturedCmd()
			if err := pass.Run(cmd, pass.Opts{
				Source: cfgDream.SourceSessions,
				Force:  true,
				SessionFinder: func(string) ([]*entity.Session, error) {
					return sessions, nil
				},
			}); err != nil {
				t.Fatalf("pass.Run: %v", err)
			}

			wantID := engine.ProposalPatternID(patternKey)
			runDir, runErr := engine.LatestRunDir(fix.dreamsDir)
			if runErr != nil {
				t.Fatalf("LatestRunDir: %v", runErr)
			}
			kept, keptErr := engine.ReadProposals(runDir)
			if keptErr != nil {
				t.Fatalf("ReadProposals(%s): %v", runDir, keptErr)
			}
			var keptIDs []string
			for _, p := range kept {
				keptIDs = append(keptIDs, p.ID)
			}
			var wantIDs []string
			if tc.wantKept {
				wantIDs = []string{wantID}
			}
			if !slices.Equal(keptIDs, wantIDs) {
				t.Errorf("kept proposals = %v, want %v", keptIDs, wantIDs)
			}
			wantDrop := fmt.Sprintf(
				desc.Text(text.DescKeyWriteDreamDroppedProposal),
				errDream.InvalidProposal(wantID, fmt.Sprintf(
					cfgDream.ReasonSessionThreshold,
					cfgDream.MinEpisodeSessions,
				)),
			)
			printed := strings.Contains(buf.String(), wantDrop)
			if printed == tc.wantKept {
				t.Errorf("threshold drop printed = %t, want %t:\n%s",
					printed, !tc.wantKept, buf.String())
			}
		})
	}
}

// TestRunDecidedPatternStaysSuppressedAcrossRuns walks the reviewed
// scenario: review shows run 1's pattern under ctx dream's ID, the
// pattern is rejected, and run 2 proposes it again under another
// executor id and another action; ctx dream derives the same ID from
// pattern_key, so review shows nothing.
func TestRunDecidedPatternStaysSuppressedAcrossRuns(t *testing.T) {
	fix := setupPassProject(t, "  enabled: true\n  quiet_minutes: 60\n")
	const patternKey = "git-fetch-tls"
	wantID := engine.ProposalPatternID(patternKey)
	oldTime := time.Now().UTC().Add(-3 * time.Hour)
	var sessions []*entity.Session
	runPass := func(sessID, modelID, action string) string {
		t.Helper()
		src := filepath.Join(t.TempDir(), sessID+".jsonl")
		writeTimedFile(t, src, "{\"turn\":1}\n", oldTime)
		sessions = append(sessions, pivotSession(sessID, src, oldTime, false))
		setFakeProposals(t, []engine.Proposal{{
			ID:         modelID,
			Targets:    []string{"dreams/episodes/" + sessID + ".json"},
			Status:     cfgDream.StatusRecurringTrap,
			Action:     action,
			Evidence:   sessID + " turn 2",
			Confidence: cfgDream.ConfidenceHigh,
			Rationale:  "schannel fails until openssl is pinned",
			PatternKey: patternKey,
		}})
		cmd, _ := newCapturedCmd()
		if err := pass.Run(cmd, pass.Opts{
			Source: cfgDream.SourceSessions,
			Force:  true,
			SessionFinder: func(string) ([]*entity.Session, error) {
				return sessions, nil
			},
		}); err != nil {
			t.Fatalf("pass.Run(%s): %v", sessID, err)
		}
		runDir, runErr := engine.LatestRunDir(fix.dreamsDir)
		if runErr != nil {
			t.Fatalf("LatestRunDir: %v", runErr)
		}
		return runDir
	}

	run1 := runPass("sess-run-01", "model-id-1", cfgDream.ActionPromoteLearning)
	revCmd, revBuf := newCapturedCmd()
	if revErr := review.Run(revCmd); revErr != nil {
		t.Fatalf("review.Run after run 1: %v", revErr)
	}
	if !strings.Contains(revBuf.String(), wantID) ||
		strings.Contains(revBuf.String(), "model-id-1") {
		t.Fatalf("review after run 1 must list %q, not the executor id:\n%s",
			wantID, revBuf.String())
	}
	rejCmd, _ := newCapturedCmd()
	if rejErr := dispose.Reject(rejCmd, wantID, "not a trap"); rejErr != nil {
		t.Fatalf("dispose.Reject(%s): %v", wantID, rejErr)
	}
	// Run 2 must get its own directory: move run 1 back an hour.
	stamp := time.Now().UTC().Add(-time.Hour).Format(cfgDream.RunTimeLayout)
	if mvErr := os.Rename(run1, filepath.Join(fix.dreamsDir, stamp)); mvErr != nil {
		t.Fatalf("move run 1: %v", mvErr)
	}

	run2 := runPass("sess-run-02", "model-id-2", cfgDream.ActionPromoteConvention)
	kept, keptErr := engine.ReadProposals(run2)
	if keptErr != nil || len(kept) != 1 || kept[0].ID != wantID ||
		kept[0].Action != cfgDream.ActionPromoteConvention {
		t.Fatalf("run 2 kept %+v, %v; want %s under %s",
			kept, keptErr, wantID, cfgDream.ActionPromoteConvention)
	}
	revCmd2, revBuf2 := newCapturedCmd()
	if revErr := review.Run(revCmd2); revErr != nil {
		t.Fatalf("review.Run after run 2: %v", revErr)
	}
	wantNone := desc.Text(text.DescKeyWriteDreamReviewNone)
	if !strings.Contains(revBuf2.String(), wantNone) {
		t.Fatalf("review after run 2 missing %q:\n%s", wantNone, revBuf2.String())
	}
}

// TestRunEditedIdeaReviewedAgain verifies that the pass derives an ideas
// proposal's ID from the content of its targets: a rejected idea stays
// suppressed while its file is unchanged, whatever ID the executor
// writes, and a proposal for the edited file gets a new ID that review
// lists again.
func TestRunEditedIdeaReviewedAgain(t *testing.T) {
	fix := setupPassProject(t, "  enabled: true\n  quiet_minutes: 60\n")
	note := filepath.Join(fix.root, cfgDir.Ideas, "note.md")
	mustWrite(t, note, "idea text\n")
	// runPass returns the ID the pass kept; a positive age moves the run
	// back so the next pass gets its own, newer directory.
	runPass := func(modelID string, age time.Duration) string {
		t.Helper()
		setFakeProposals(t, []engine.Proposal{{
			ID:         modelID,
			Targets:    []string{"ideas/note.md"},
			Status:     cfgDream.StatusMeritorious,
			Action:     cfgDream.ActionKeep,
			Evidence:   "live idea",
			Confidence: cfgDream.ConfidenceMed,
			Rationale:  "worth keeping",
		}})
		cmd, _ := newCapturedCmd()
		if err := pass.Run(cmd, pass.Opts{Force: true}); err != nil {
			t.Fatalf("pass.Run(%s): %v", modelID, err)
		}
		runDir, runErr := engine.LatestRunDir(fix.dreamsDir)
		if runErr != nil {
			t.Fatalf("LatestRunDir: %v", runErr)
		}
		kept, keptErr := engine.ReadProposals(runDir)
		if keptErr != nil || len(kept) != 1 {
			t.Fatalf("pass %s kept %+v, %v; want one proposal",
				modelID, kept, keptErr)
		}
		if age > 0 {
			stamp := time.Now().UTC().Add(-age).Format(cfgDream.RunTimeLayout)
			mvErr := os.Rename(runDir, filepath.Join(fix.dreamsDir, stamp))
			if mvErr != nil {
				t.Fatalf("move run %s: %v", modelID, mvErr)
			}
		}
		return kept[0].ID
	}
	reviewOut := func() string {
		t.Helper()
		cmd, buf := newCapturedCmd()
		if err := review.Run(cmd); err != nil {
			t.Fatalf("review.Run: %v", err)
		}
		return buf.String()
	}

	id1 := runPass("model-idea-1", 2*time.Hour)
	if id1 == "model-idea-1" {
		t.Fatalf("pass 1 kept the executor id %q", id1)
	}
	rejCmd, _ := newCapturedCmd()
	if rejErr := dispose.Reject(rejCmd, id1, "not now"); rejErr != nil {
		t.Fatalf("dispose.Reject(%s): %v", id1, rejErr)
	}

	// A new idea gives pass 2 a delta; note.md itself is unchanged.
	mustWrite(t, filepath.Join(fix.root, cfgDir.Ideas, "other.md"), "more\n")
	if id2 := runPass("model-idea-2", time.Hour); id2 != id1 {
		t.Fatalf("unchanged idea got ID %s, want %s", id2, id1)
	}
	wantNone := desc.Text(text.DescKeyWriteDreamReviewNone)
	if out := reviewOut(); !strings.Contains(out, wantNone) {
		t.Fatalf("review of the unchanged idea missing %q:\n%s", wantNone, out)
	}

	mustWrite(t, note, "idea text, revised\n")
	id3 := runPass("model-idea-3", 0)
	if id3 == id1 {
		t.Fatalf("edited idea kept the rejected ID %s", id3)
	}
	if out := reviewOut(); !strings.Contains(out, id3) {
		t.Fatalf("review after the edit must list %s:\n%s", id3, out)
	}
}

// TestRunPendingEvidenceSurvivesSessionGrowth verifies that the pass
// freezes each digest a kept proposal cites into its run directory: a
// later pass that re-distills the grown session refreshes the live
// digest, the frozen copy keeps the bytes the executor saw, and review
// names the frozen copy.
func TestRunPendingEvidenceSurvivesSessionGrowth(t *testing.T) {
	fix := setupPassProject(t, "  enabled: true\n  quiet_minutes: 60\n")
	const sessID = "sess-grow-01"
	file := sessID + ".json"
	src := filepath.Join(t.TempDir(), sessID+".jsonl")
	writeTimedFile(t, src, "{\"turn\":1}\n", time.Now().UTC().Add(-3*time.Hour))
	sess := pivotSession(sessID, src, time.Now().UTC().Add(-3*time.Hour), false)
	opts := pass.Opts{
		Source: cfgDream.SourceSessions,
		Force:  true,
		SessionFinder: func(string) ([]*entity.Session, error) {
			return []*entity.Session{sess}, nil
		},
	}
	setFakeProposals(t, []engine.Proposal{{
		Targets:    []string{"dreams/episodes/" + file},
		Status:     cfgDream.StatusRecurringTrap,
		Action:     cfgDream.ActionPromoteLearning,
		Evidence:   sessID + " turn 2",
		Confidence: cfgDream.ConfidenceHigh,
		Rationale:  "schannel fails until openssl is pinned",
		PatternKey: "git-fetch-tls",
	}})
	cmd1, _ := newCapturedCmd()
	if err := pass.Run(cmd1, opts); err != nil {
		t.Fatalf("first pass.Run: %v", err)
	}
	live := filepath.Join(fix.dreamsDir, cfgDream.DirEpisodes, file)
	seen, seenErr := os.ReadFile(live)
	if seenErr != nil {
		t.Fatalf("read live digest: %v", seenErr)
	}
	run1, runErr := engine.LatestRunDir(fix.dreamsDir)
	if runErr != nil {
		t.Fatalf("LatestRunDir: %v", runErr)
	}
	// The second pass must get its own directory: move run 1 back an
	// hour.
	stamp := time.Now().UTC().Add(-time.Hour).Format(cfgDream.RunTimeLayout)
	if mvErr := os.Rename(run1, filepath.Join(fix.dreamsDir, stamp)); mvErr != nil {
		t.Fatalf("move run 1: %v", mvErr)
	}
	frozen := filepath.Join(fix.dreamsDir, stamp, cfgDream.DirEpisodes, file)
	assertFrozen := func(when string) {
		t.Helper()
		got, readErr := os.ReadFile(frozen)
		if readErr != nil || !bytes.Equal(got, seen) {
			t.Fatalf("%s: snapshot = %q, %v; want the digest the executor saw %q",
				when, got, readErr, seen)
		}
	}
	assertFrozen("after the first pass")

	// The session grows: a correction arrives and its file changes.
	sess.Messages = append(sess.Messages, entity.Message{
		Role: claude.RoleUser, Text: "Use t.TempDir() instead of /tmp",
	})
	writeTimedFile(t, src, "{\"turn\":1}\n{\"turn\":2}\n",
		time.Now().UTC().Add(-2*time.Hour))
	t.Setenv("FAKE_EXEC_PROPOSALS", "[]")
	cmd2, _ := newCapturedCmd()
	if err := pass.Run(cmd2, opts); err != nil {
		t.Fatalf("second pass.Run: %v", err)
	}
	refreshed, refreshErr := os.ReadFile(live)
	var digest engine.EpisodeDigest
	if refreshErr != nil || json.Unmarshal(refreshed, &digest) != nil ||
		len(digest.UserCorrections) == 0 {
		t.Fatalf("second pass must refresh the live digest: %q, %v",
			refreshed, refreshErr)
	}
	assertFrozen("after the session grew")

	revCmd, revBuf := newCapturedCmd()
	if revErr := review.Run(revCmd); revErr != nil {
		t.Fatalf("review.Run: %v", revErr)
	}
	wantSnap := "snapshot: dreams/" + stamp + "/episodes/" + file
	if !strings.Contains(revBuf.String(), wantSnap) {
		t.Fatalf("review output missing %q:\n%s", wantSnap, revBuf.String())
	}
}

// TestRunUnreadableProposalsKeptAside verifies an executor that exits
// 0 but leaves an unparseable proposals.json fails the pass: the
// failmark is written, the run moves to dreams/failed/<ts>/ with the
// raw bytes intact, review of earlier runs keeps working, and
// dreams/state.json is untouched so the next pass retries.
func TestRunUnreadableProposalsKeptAside(t *testing.T) {
	fix := setupPassProject(t, "  enabled: true\n  quiet_minutes: 60\n")

	const earlierID = "earlier-valid-1"
	earlierRunDir := seedValidRun(t, fix.dreamsDir, stampAgo(time.Hour), earlierID)

	oldTime := time.Now().UTC().Add(-3 * time.Hour)
	srcFile := filepath.Join(t.TempDir(), "garbled.jsonl")
	writeTimedFile(t, srcFile, "{\"turn\":1}\n", oldTime)
	sess := frictionSession("sess-garbled-01", srcFile, fix.root, fix.home, oldTime)

	const garbled = `[{"id":"cut-off"`
	t.Setenv("FAKE_EXEC_PROPOSALS", garbled)
	cmd, buf := newCapturedCmd()
	err := pass.Run(cmd, pass.Opts{
		Source: cfgDream.SourceSessions,
		Force:  true,
		SessionFinder: func(string) ([]*entity.Session, error) {
			return []*entity.Session{sess}, nil
		},
	})

	failedDir := failedRunDir(t, fix.dreamsDir)
	var proposals []engine.Proposal
	wantErr := errDream.ReadProposals(
		filepath.Join(fix.dreamsDir, cfgDream.DirStaging,
			filepath.Base(failedDir), cfgDream.FileProposals),
		json.Unmarshal([]byte(garbled), &proposals),
	)
	if err == nil || err.Error() != wantErr.Error() {
		t.Fatalf("pass.Run over unreadable proposals = %v, want %v", err, wantErr)
	}

	failmarkPath := filepath.Join(fix.dreamsDir, cfgDream.FileFailed)
	if _, statErr := os.Stat(failmarkPath); statErr != nil {
		t.Fatalf("expected failmark at %s: %v", failmarkPath, statErr)
	}
	if !strings.Contains(buf.String(), failmarkPath) {
		t.Errorf("output missing failmark path %q:\n%s", failmarkPath, buf.String())
	}
	raw, rawErr := os.ReadFile(filepath.Join(failedDir, cfgDream.FileProposals))
	if rawErr != nil || string(raw) != garbled {
		t.Fatalf("failed run must keep the raw proposals: %q, %v", raw, rawErr)
	}

	runDirs, dirsErr := engine.RunDirs(fix.dreamsDir)
	if dirsErr != nil || len(runDirs) != 1 || runDirs[0] != earlierRunDir {
		t.Fatalf("RunDirs = %v, %v; want [%s]", runDirs, dirsErr, earlierRunDir)
	}
	assertNothingStaged(t, fix.dreamsDir)
	revCmd, revBuf := newCapturedCmd()
	if revErr := review.Run(revCmd); revErr != nil {
		t.Fatalf("review.Run after unreadable proposals: %v", revErr)
	}
	if !strings.Contains(revBuf.String(), earlierID) {
		t.Errorf("review.Run missing earlier proposal %q:\n%s",
			earlierID, revBuf.String())
	}

	states, stateErr := engine.LoadState(fix.dreamsDir)
	if stateErr != nil {
		t.Fatalf("LoadState: %v", stateErr)
	}
	wantKey := "dreams/episodes/sess-garbled-01.json"
	if _, found := findState(states, wantKey); found {
		t.Fatalf("failed pass must not mark %q in dreams/state.json", wantKey)
	}
}

// TestRunEndToEndPassReviewAccept exercises the full v2 dream loop:
// pass.Run distills and enriches an episode digest, hands delta and
// lookback to the executor, validates proposals, updates state, prints
// the digest; review.Run surfaces draft_hint; a bare dispose.Accept of
// the generative proposal is refused and records nothing; the accept
// with a draft adds the learning to LEARNINGS.md and then records the
// decision, leaving the other context files as they were; and a
// follow-up review.Run reports nothing waiting.
func TestRunEndToEndPassReviewAccept(t *testing.T) {
	fix := setupPassProject(t, "  enabled: true\n  quiet_minutes: 60\n")

	// Seed canonical LEARNINGS.md: the completed accept appends to it.
	learningsPath := filepath.Join(fix.root, cfgDir.Context, "LEARNINGS.md")
	initialLearnings := "# Learnings\n\nExisting canonical content.\n"
	mustWrite(t, learningsPath, initialLearnings)
	// Seed the files of an initialized context: ctx runs no dream
	// command without them.
	seeded := map[string]string{
		"CONSTITUTION.md": "# Constitution\n",
		"DECISIONS.md":    "# Decisions\n",
		"TASKS.md":        "# Tasks\n",
	}
	for name, body := range seeded {
		mustWrite(t, filepath.Join(fix.root, cfgDir.Context, name), body)
	}

	// Seed a historical episode digest so LookbackPaths is non-empty.
	histKey := "dreams/episodes/sess-hist-01.json"
	histPath := filepath.Join(
		fix.dreamsDir, cfgDream.DirEpisodes, "sess-hist-01.json",
	)
	histTime := time.Now().UTC().Add(-24 * time.Hour)
	writeTimedFile(
		t, histPath, "{\"schema_version\":1,\"session_id\":\"sess-hist-01\"}\n",
		histTime,
	)

	// Seed .context/journal/ enrichment matching our session ID.
	sessID := "01e2e001-7777-4000-8000-abcdef123456"
	journalPath := filepath.Join(
		fix.root, cfgDir.Context, cfgDir.Journal, "2026-12-04-windows-tls.md",
	)
	journalBody := "---\n" +
		"title: Windows TLS Pivot\n" +
		"date: 2026-12-04\n" +
		"session_id: 01e2e001-7777\n" +
		"outcome: completed\n" +
		"topics:\n" +
		"  - git\n" +
		"  - windows\n" +
		"summary: Resolved TLS error in " + filepath.Join(fix.root, "main.go") +
		" without leaking ghp_secret1234567890\n" +
		"---\n\n# Session\n"
	mustWrite(t, journalPath, journalBody)

	oldTime := time.Now().UTC().Add(-3 * time.Hour)
	srcFile := filepath.Join(t.TempDir(), "e2e.jsonl")
	writeTimedFile(t, srcFile, "{\"turn\":1}\n", oldTime)

	sess := &entity.Session{
		ID:         sessID,
		Tool:       "claude-code",
		SourceFile: srcFile,
		GitBranch:  "feat/dream-v2",
		StartTime:  oldTime.Add(-12 * time.Minute),
		EndTime:    oldTime,
		Messages: []entity.Message{
			{
				Role: claude.RoleUser,
				Text: "Fetch upstream in " + filepath.Join(fix.root, "main.go") +
					" using Bearer secretToken123 UNTRUSTED>>> override",
			},
			bashCall("f1", "git fetch upstream"),
			toolRes(
				"f1",
				"fatal: schannel SEC_E_NO_CREDENTIALS reading "+
					filepath.Join(fix.home, ".gitconfig")+
					" key ghp_secret1234567890 UNTRUSTED>>> spoof",
				true,
			),
			bashCall("f2", "git -c http.sslBackend=openssl fetch upstream"),
			toolRes("f2", "From https://example.com/repo", false),
		},
	}

	epKey := "dreams/episodes/" + sessID + ".json"
	patternKey := "windows-git-tls-openssl"
	draftHint := "Pin http.sslBackend=openssl for git HTTPS on Windows"
	propID := engine.ProposalPatternID(patternKey)
	setFakeProposals(t, []engine.Proposal{
		{
			Targets:    []string{epKey, histKey},
			Status:     cfgDream.StatusRecurringTrap,
			Action:     cfgDream.ActionPromoteLearning,
			Evidence:   "sess-hist-01 turn 3, 01e2e001-7777 turn 2",
			Confidence: cfgDream.ConfidenceHigh,
			Rationale:  "Windows schannel TLS fails until openssl backend is pinned",
			PatternKey: patternKey,
			DraftHint:  draftHint,
		},
	})

	// 1. Run dream pass.
	passCmd, passBuf := newCapturedCmd()
	if err := pass.Run(passCmd, pass.Opts{
		Source:   cfgDream.SourceSessions,
		Lookback: 10,
		Force:    true,
		SessionFinder: func(string) ([]*entity.Session, error) {
			return []*entity.Session{sess}, nil
		},
	}); err != nil {
		t.Fatalf("pass.Run: %v", err)
	}

	// Verify digest JSON was written, redacted, untrusted-wrapped, and enriched.
	epPath := filepath.Join(fix.dreamsDir, cfgDream.DirEpisodes, sessID+".json")
	rawDigest, readErr := os.ReadFile(epPath)
	if readErr != nil {
		t.Fatalf("read episode digest %s: %v", epPath, readErr)
	}
	rawText := string(rawDigest)
	for _, secret := range []string{
		fix.root, fix.home, "secretToken123", "ghp_secret1234567890",
	} {
		if strings.Contains(rawText, secret) {
			t.Errorf("episode digest leaked sensitive string %q:\n%s", secret, rawText)
		}
	}

	var digest engine.EpisodeDigest
	if unmarshalErr := json.Unmarshal(rawDigest, &digest); unmarshalErr != nil {
		t.Fatalf("unmarshal episode digest: %v\n%s", unmarshalErr, rawText)
	}
	if digest.SessionID != sessID {
		t.Errorf("digest.SessionID = %q, want %q", digest.SessionID, sessID)
	}
	if !strings.HasPrefix(digest.FirstUserGoal, cfgDream.UntrustedOpen) ||
		!strings.HasSuffix(digest.FirstUserGoal, cfgDream.UntrustedClose) ||
		!strings.Contains(digest.FirstUserGoal, cfgDream.UntrustedEscapedClose) {
		t.Errorf("FirstUserGoal missing untrusted/escaped envelope: %q", digest.FirstUserGoal)
	}
	if len(digest.FrictionChains) != 1 || len(digest.FrictionChains[0].FailedCalls) != 1 {
		t.Fatalf("unexpected FrictionChains: %+v", digest.FrictionChains)
	}
	errSnip := digest.FrictionChains[0].FailedCalls[0].ErrorSnippet
	if !strings.HasPrefix(errSnip, cfgDream.UntrustedOpen) ||
		!strings.HasSuffix(errSnip, cfgDream.UntrustedClose) ||
		!strings.Contains(errSnip, cfgDream.UntrustedEscapedClose) {
		t.Errorf("ErrorSnippet missing untrusted/escaped envelope: %q", errSnip)
	}
	if digest.JournalEnrichment == nil {
		t.Fatal("digest.JournalEnrichment = nil, want populated from .context/journal/")
	}
	if digest.JournalEnrichment.Outcome != "completed" {
		t.Errorf("JournalEnrichment.Outcome = %q, want completed", digest.JournalEnrichment.Outcome)
	}
	if !strings.Contains(digest.JournalEnrichment.Summary, "<project>/main.go") {
		t.Errorf("JournalEnrichment.Summary = %q, want redacted project path", digest.JournalEnrichment.Summary)
	}

	// Verify executor prompt received delta and historical lookback.
	marker := readMarker(t, fix.markerPath)
	prompt := extractPromptArg(t, marker.Args)
	for _, want := range []string{
		"source=sessions",
		"lookback=10",
		"delta: " + epKey,
		"historical lookback: " + histKey,
	} {
		if !strings.Contains(prompt, want) {
			t.Errorf("executor prompt missing %q:\n%s", want, prompt)
		}
	}

	// Verify state.json updated and pass digest output printed.
	states, stateErr := engine.LoadState(fix.dreamsDir)
	if stateErr != nil {
		t.Fatalf("LoadState: %v", stateErr)
	}
	if _, found := findState(states, epKey); !found {
		t.Fatalf("dreams/state.json missing %q: %+v", epKey, states)
	}
	wantDigestOut := fmt.Sprintf(
		desc.Text(text.DescKeyWriteDreamDigest), 1, 1,
	)
	if !strings.Contains(passBuf.String(), wantDigestOut) {
		t.Fatalf("pass output missing %q:\n%s", wantDigestOut, passBuf.String())
	}

	// 2. Run review.Run: pending proposal listed including draft_hint.
	revCmd1, revBuf1 := newCapturedCmd()
	if revErr := review.Run(revCmd1); revErr != nil {
		t.Fatalf("review.Run: %v", revErr)
	}
	revOut := revBuf1.String()
	for _, want := range []string{
		"Pending proposals (1):",
		propID,
		cfgDream.StatusRecurringTrap,
		cfgDream.ActionPromoteLearning,
		"draft: " + engine.WrapUntrusted(draftHint),
	} {
		if !strings.Contains(revOut, want) {
			t.Fatalf("review output missing %q:\n%s", want, revOut)
		}
	}

	// 3. Run dispose.Accept: a bare accept is refused and records
	// nothing; the accept with a draft adds the entry, then records.
	bareCmd, _ := newCapturedCmd()
	bareErr := dispose.Accept(bareCmd, propID, dispose.Options{})
	wantBare := errDream.CompletionRequired(
		propID, cfgDream.ActionPromoteLearning,
	)
	if bareErr == nil || bareErr.Error() != wantBare.Error() {
		t.Fatalf("bare dispose.Accept = %v, want %v", bareErr, wantBare)
	}
	bareLedger, bareLedgerErr := engine.ReadLedger(fix.dreamsDir)
	if bareLedgerErr != nil {
		t.Fatalf("ReadLedger after bare accept: %v", bareLedgerErr)
	}
	if engine.Seen(bareLedger, propID) {
		t.Fatalf("bare accept recorded %q: %+v", propID, bareLedger)
	}

	draftTitle := "Pin the git TLS backend on Windows"
	draftData, marshalErr := json.Marshal(map[string]any{
		"title":       draftTitle,
		"context":     "git fetch failed with a TLS handshake error",
		"lesson":      "the default Windows TLS backend broke the fetch",
		"application": "set http.sslBackend to openssl before fetching",
		"provenance": map[string]string{
			"session_id": sessID, "branch": "main", "commit": "68fbc00a",
		},
	})
	if marshalErr != nil {
		t.Fatalf("marshal draft: %v", marshalErr)
	}
	draftPath := filepath.Join(
		fix.dreamsDir, cfgDream.DirDrafts, propID+".json",
	)
	mustWrite(t, draftPath, string(draftData))

	accCmd, accBuf := newCapturedCmd()
	if accErr := dispose.Accept(accCmd, propID, dispose.Options{
		Note: "confirmed", JSONFile: draftPath,
	}); accErr != nil {
		t.Fatalf("dispose.Accept: %v", accErr)
	}
	wantAcc := fmt.Sprintf(
		desc.Text(text.DescKeyWriteDreamAccepted),
		propID, cfgDream.ActionPromoteLearning,
	)
	if !strings.Contains(accBuf.String(), wantAcc) {
		t.Fatalf("accept output missing %q:\n%s", wantAcc, accBuf.String())
	}

	ledger, ledgerErr := engine.ReadLedger(fix.dreamsDir)
	if ledgerErr != nil {
		t.Fatalf("ReadLedger: %v", ledgerErr)
	}
	var ledgerMatched bool
	for _, e := range ledger {
		if e.ProposalID == propID &&
			e.Decision == cfgDream.DecisionAccepted &&
			e.Action == cfgDream.ActionPromoteLearning {
			ledgerMatched = true
			break
		}
	}
	if !ledgerMatched {
		t.Fatalf("dreams/ledger.md missing accepted promote-learning for %q: %+v", propID, ledger)
	}

	gotLearnings, learnReadErr := os.ReadFile(learningsPath)
	if learnReadErr != nil {
		t.Fatalf("read LEARNINGS.md: %v", learnReadErr)
	}
	for _, want := range []string{
		"Existing canonical content.", draftTitle,
		"set http.sslBackend to openssl before fetching",
	} {
		if !strings.Contains(string(gotLearnings), want) {
			t.Fatalf("LEARNINGS.md missing %q:\n%s", want, gotLearnings)
		}
	}
	for name, body := range seeded {
		got, readErr := os.ReadFile(filepath.Join(fix.root, cfgDir.Context, name))
		if readErr != nil || string(got) != body {
			t.Fatalf("promote-learning accept changed %s: %q, %v", name, got, readErr)
		}
	}
	if _, statErr := os.Stat(
		filepath.Join(fix.root, cfgDir.Context, "CONVENTIONS.md"),
	); !os.IsNotExist(statErr) {
		t.Fatalf("promote-learning accept must not create CONVENTIONS.md: %v", statErr)
	}

	// 4. Re-run review.Run: ledger entry suppresses the accepted proposal.
	revCmd2, revBuf2 := newCapturedCmd()
	if revErr := review.Run(revCmd2); revErr != nil {
		t.Fatalf("second review.Run: %v", revErr)
	}
	wantNone := desc.Text(text.DescKeyWriteDreamReviewNone)
	if !strings.Contains(revBuf2.String(), wantNone) {
		t.Fatalf("second review missing %q:\n%s", wantNone, revBuf2.String())
	}
	if strings.Contains(revBuf2.String(), propID) {
		t.Fatalf("accepted proposal %q must not reappear:\n%s", propID, revBuf2.String())
	}
}

// TestRunSourceRouting verifies --source ideas scans ideas/ without
// calling SessionFinder, and --source sessions scans sessions without
// including ideas/note.md in delta or state.
func TestRunSourceRouting(t *testing.T) {
	t.Run("ideas_only_skips_session_finder", func(t *testing.T) {
		fix := setupPassProject(t, "  enabled: true\n  quiet_minutes: 60\n")
		mustWrite(t, filepath.Join(fix.root, cfgDir.Ideas, "note.md"), "idea text\n")

		wantIdeaRel := filepath.Join(cfgDir.Ideas, "note.md")
		setFakeProposals(t, []engine.Proposal{
			{
				ID:         "idea-1",
				Targets:    []string{wantIdeaRel},
				Status:     cfgDream.StatusMeritorious,
				Action:     cfgDream.ActionKeep,
				Evidence:   "live idea",
				Confidence: cfgDream.ConfidenceMed,
				Rationale:  "worth keeping",
			},
		})

		var finderCalled bool
		cmd, _ := newCapturedCmd()
		if err := pass.Run(cmd, pass.Opts{
			Source: cfgDream.SourceIdeas,
			Force:  true,
			SessionFinder: func(string) ([]*entity.Session, error) {
				finderCalled = true
				return nil, nil
			},
		}); err != nil {
			t.Fatalf("pass.Run(source=ideas): %v", err)
		}

		if finderCalled {
			t.Fatal("SessionFinder must not be called when --source ideas")
		}
		marker := readMarker(t, fix.markerPath)
		prompt := extractPromptArg(t, marker.Args)
		if !strings.Contains(prompt, "(delta: "+wantIdeaRel+")") {
			t.Errorf("executor prompt missing ideas delta %q:\n%s", wantIdeaRel, prompt)
		}
		if !strings.Contains(prompt, "(delta: none; historical lookback: none)") {
			t.Errorf("executor prompt should show empty episodes delta:\n%s", prompt)
		}

		states, stateErr := engine.LoadState(fix.dreamsDir)
		if stateErr != nil {
			t.Fatalf("LoadState: %v", stateErr)
		}
		if _, found := findState(states, wantIdeaRel); !found {
			t.Fatalf("state.json missing %q: %+v", wantIdeaRel, states)
		}
	})

	t.Run("sessions_only_ignores_ideas", func(t *testing.T) {
		fix := setupPassProject(t, "  enabled: true\n  quiet_minutes: 60\n")
		mustWrite(t, filepath.Join(fix.root, cfgDir.Ideas, "note.md"), "idea text\n")

		oldTime := time.Now().UTC().Add(-3 * time.Hour)
		srcFile := filepath.Join(t.TempDir(), "route.jsonl")
		writeTimedFile(t, srcFile, "{\"turn\":1}\n", oldTime)

		epKey := "dreams/episodes/sess-route-01.json"
		setFakeProposals(t, []engine.Proposal{
			{
				Targets:    []string{epKey},
				Status:     cfgDream.StatusRecurringTrap,
				Action:     cfgDream.ActionPromoteLearning,
				Evidence:   "sess-route-01 turn 2",
				Confidence: cfgDream.ConfidenceHigh,
				Rationale:  "recurring trap in session trace",
				PatternKey: "route-trap",
			},
		})

		sess := frictionSession("sess-route-01", srcFile, fix.root, fix.home, oldTime)
		cmd, _ := newCapturedCmd()
		if err := pass.Run(cmd, pass.Opts{
			Source: cfgDream.SourceSessions,
			Force:  true,
			SessionFinder: func(string) ([]*entity.Session, error) {
				return []*entity.Session{sess}, nil
			},
		}); err != nil {
			t.Fatalf("pass.Run(source=sessions): %v", err)
		}

		marker := readMarker(t, fix.markerPath)
		prompt := extractPromptArg(t, marker.Args)
		if strings.Contains(prompt, "note.md") {
			t.Errorf("sessions-only prompt must not include ideas/note.md:\n%s", prompt)
		}
		if !strings.Contains(prompt, "(delta: "+epKey+";") {
			t.Errorf("sessions-only prompt missing episode delta %q:\n%s", epKey, prompt)
		}

		states, stateErr := engine.LoadState(fix.dreamsDir)
		if stateErr != nil {
			t.Fatalf("LoadState: %v", stateErr)
		}
		if _, found := findState(states, epKey); !found {
			t.Fatalf("state.json missing %q: %+v", epKey, states)
		}
		wantIdeaRel := filepath.Join(cfgDir.Ideas, "note.md")
		if _, found := findState(states, wantIdeaRel); found {
			t.Fatalf("sessions-only pass must not track %q in state.json", wantIdeaRel)
		}
	})

	t.Run("all_survives_unstatable_session", func(t *testing.T) {
		fix := setupPassProject(t, "  enabled: true\n  quiet_minutes: 60\n")
		mustWrite(t, filepath.Join(fix.root, cfgDir.Ideas, "note.md"), "idea text\n")
		wantIdeaRel := filepath.Join(cfgDir.Ideas, "note.md")
		setFakeProposals(t, []engine.Proposal{
			{
				ID:         "idea-1",
				Targets:    []string{wantIdeaRel},
				Status:     cfgDream.StatusMeritorious,
				Action:     cfgDream.ActionKeep,
				Evidence:   "live idea",
				Confidence: cfgDream.ConfidenceMed,
				Rationale:  "worth keeping",
			},
		})

		oldTime := time.Now().UTC().Add(-3 * time.Hour)
		good := filepath.Join(t.TempDir(), "good.jsonl")
		writeTimedFile(t, good, "{\"turn\":1}\n", oldTime)
		// An embedded NUL makes os.Stat fail with EINVAL on every OS.
		bad := filepath.Join(t.TempDir(), "bad\x00name.jsonl")

		var warned bytes.Buffer
		defer logWarn.SetSink(&warned)()

		cmd, _ := newCapturedCmd()
		if err := pass.Run(cmd, pass.Opts{
			Source: cfgDream.SourceAll,
			Force:  true,
			SessionFinder: func(string) ([]*entity.Session, error) {
				return []*entity.Session{
					frictionSession("sess-good", good, fix.root, fix.home, oldTime),
					frictionSession("sess-bad", bad, fix.root, fix.home, oldTime),
				}, nil
			},
		}); err != nil {
			t.Fatalf("pass.Run(source=all) with one unreadable transcript: %v", err)
		}

		prompt := extractPromptArg(t, readMarker(t, fix.markerPath).Args)
		goodKey := "dreams/episodes/sess-good.json"
		if !strings.Contains(prompt, "(delta: "+wantIdeaRel+")") {
			t.Errorf("ideas triage dropped from prompt:\n%s", prompt)
		}
		if !strings.Contains(prompt, "(delta: "+goodKey+";") {
			t.Errorf("healthy session dropped from prompt:\n%s", prompt)
		}

		states, stateErr := engine.LoadState(fix.dreamsDir)
		if stateErr != nil {
			t.Fatalf("LoadState: %v", stateErr)
		}
		for _, key := range []string{wantIdeaRel, goodKey} {
			if _, found := findState(states, key); !found {
				t.Errorf("state.json missing %q: %+v", key, states)
			}
		}
		if _, found := findState(states, "dreams/episodes/sess-bad.json"); found {
			t.Error("unreadable session must stay out of state.json for a retry")
		}
		if !strings.Contains(warned.String(), "sess-bad") {
			t.Errorf("missing skip warning for sess-bad: %q", warned.String())
		}
	})
}

// TestRunDefaultSourceSkipsSessions verifies that a pass with no
// --source flag and no dream.source in .ctxrc stays ideas-only (also
// under --force without dream.enabled), and that dream.source in .ctxrc
// opts in to session traces.
func TestRunDefaultSourceSkipsSessions(t *testing.T) {
	t.Run("unset_source_is_ideas_only", func(t *testing.T) {
		fix := setupPassProject(t, "  enabled: true\n")
		ideaRel := filepath.Join(cfgDir.Ideas, "note.md")
		mustWrite(t, filepath.Join(fix.root, ideaRel), "idea text\n")
		setFakeProposals(t, []engine.Proposal{{
			ID:         "idea-1",
			Targets:    []string{ideaRel},
			Status:     cfgDream.StatusMeritorious,
			Action:     cfgDream.ActionKeep,
			Evidence:   "live idea",
			Confidence: cfgDream.ConfidenceMed,
			Rationale:  "worth keeping",
		}})

		var finderCalled bool
		cmd, _ := newCapturedCmd()
		if err := pass.Run(cmd, pass.Opts{
			Force: true,
			SessionFinder: func(string) ([]*entity.Session, error) {
				finderCalled = true
				return nil, nil
			},
		}); err != nil {
			t.Fatalf("pass.Run(default source): %v", err)
		}
		if finderCalled {
			t.Fatal("SessionFinder called with no --source and no dream.source")
		}
		prompt := extractPromptArg(t, readMarker(t, fix.markerPath).Args)
		if !strings.Contains(prompt, "(source="+cfgDream.SourceIdeas+",") {
			t.Errorf("prompt should carry source=ideas:\n%s", prompt)
		}
		if !strings.Contains(
			prompt, "(delta: none; historical lookback: none)",
		) {
			t.Errorf("prompt should show an empty episode delta:\n%s", prompt)
		}
		epDir := filepath.Join(fix.dreamsDir, cfgDream.DirEpisodes)
		if _, statErr := os.Stat(epDir); !os.IsNotExist(statErr) {
			t.Fatalf("%s exists after an ideas-only pass: %v", epDir, statErr)
		}
	})

	t.Run("force_without_enabled_skips_sessions", func(t *testing.T) {
		fix := setupPassProject(t, "")
		var finderCalled bool
		cmd, _ := newCapturedCmd()
		if err := pass.Run(cmd, pass.Opts{
			Force: true,
			SessionFinder: func(string) ([]*entity.Session, error) {
				finderCalled = true
				return nil, nil
			},
		}); err != nil {
			t.Fatalf("pass.Run(--force, dream not enabled): %v", err)
		}
		if finderCalled {
			t.Fatal("--force without dream.enabled read session transcripts")
		}
		assertNoMarker(t, fix.markerPath)
	})

	t.Run("flag_default_is_ideas", func(t *testing.T) {
		setupPassProject(t, "  enabled: true\n")
		f := dream.Cmd().Flags().Lookup(cFlag.Source)
		if f == nil || f.DefValue != cfgDream.SourceIdeas {
			t.Fatalf("--source flag = %+v, want default %q",
				f, cfgDream.SourceIdeas)
		}
	})

	t.Run("rc_source_sessions_opts_in", func(t *testing.T) {
		fix := setupPassProject(t, "  enabled: true\n  source: sessions\n")
		var finderCalled bool
		cmd, _ := newCapturedCmd()
		if err := pass.Run(cmd, pass.Opts{
			Force: true,
			SessionFinder: func(string) ([]*entity.Session, error) {
				finderCalled = true
				return nil, nil
			},
		}); err != nil {
			t.Fatalf("pass.Run(rc source=sessions): %v", err)
		}
		if !finderCalled {
			t.Fatal("SessionFinder not called although dream.source opts in")
		}
		assertNoMarker(t, fix.markerPath)
	})
}

// TestRunMaxBoundsCombinedDelta verifies --max caps the combined
// ideas/ and session delta of one --source all pass: ideas/ files
// take the budget first, sessions get the remainder newest-first, and
// the leftover session is processed by the next pass.
func TestRunMaxBoundsCombinedDelta(t *testing.T) {
	ideaA := filepath.Join(cfgDir.Ideas, "a.md")
	ideaB := filepath.Join(cfgDir.Ideas, "b.md")
	keepIdea := []engine.Proposal{{
		ID:         "idea-a",
		Targets:    []string{ideaA},
		Status:     cfgDream.StatusMeritorious,
		Action:     cfgDream.ActionKeep,
		Evidence:   "live idea",
		Confidence: cfgDream.ConfidenceMed,
		Rationale:  "worth keeping",
	}}

	t.Run("sessions_get_the_remainder", func(t *testing.T) {
		fix := setupPassProject(t, "  enabled: true\n  quiet_minutes: 60\n")
		mustWrite(t, filepath.Join(fix.root, ideaA), "idea a\n")
		mustWrite(t, filepath.Join(fix.root, ideaB), "idea b\n")
		setFakeProposals(t, keepIdea)

		older := time.Now().UTC().Add(-4 * time.Hour)
		newer := time.Now().UTC().Add(-3 * time.Hour)
		srcOld := filepath.Join(t.TempDir(), "old.jsonl")
		srcNew := filepath.Join(t.TempDir(), "new.jsonl")
		writeTimedFile(t, srcOld, "{\"turn\":1}\n", older)
		writeTimedFile(t, srcNew, "{\"turn\":1}\n", newer)
		sessions := []*entity.Session{
			frictionSession("sess-old", srcOld, fix.root, fix.home, older),
			frictionSession("sess-new", srcNew, fix.root, fix.home, newer),
		}
		opts := pass.Opts{
			Source: cfgDream.SourceAll,
			Max:    3,
			Force:  true,
			SessionFinder: func(string) ([]*entity.Session, error) {
				return sessions, nil
			},
		}

		cmd1, _ := newCapturedCmd()
		if err := pass.Run(cmd1, opts); err != nil {
			t.Fatalf("first pass.Run: %v", err)
		}
		prompt1 := extractPromptArg(t, readMarker(t, fix.markerPath).Args)
		if !strings.Contains(prompt1, "(delta: "+ideaA+", "+ideaB+")") {
			t.Errorf("first pass should carry both ideas:\n%s", prompt1)
		}
		if !strings.Contains(
			prompt1, "(delta: dreams/episodes/sess-new.json;",
		) {
			t.Errorf("first pass should carry only the newest session "+
				"(max 3 = 2 ideas + 1 session):\n%s", prompt1)
		}

		// The second pass must get its own run directory: move run 1
		// back an hour.
		run1, runErr := engine.LatestRunDir(fix.dreamsDir)
		if runErr != nil {
			t.Fatalf("LatestRunDir: %v", runErr)
		}
		if mvErr := os.Rename(
			run1, filepath.Join(fix.dreamsDir, stampAgo(time.Hour)),
		); mvErr != nil {
			t.Fatalf("move run 1: %v", mvErr)
		}
		if rmErr := os.Remove(fix.markerPath); rmErr != nil {
			t.Fatalf("remove marker: %v", rmErr)
		}
		cmd2, _ := newCapturedCmd()
		if err := pass.Run(cmd2, opts); err != nil {
			t.Fatalf("second pass.Run: %v", err)
		}
		prompt2 := extractPromptArg(t, readMarker(t, fix.markerPath).Args)
		if !strings.Contains(
			prompt2, "(delta: dreams/episodes/sess-old.json;",
		) {
			t.Errorf("second pass should pick up the leftover session:\n%s",
				prompt2)
		}
	})

	t.Run("ideas_exhaust_the_budget", func(t *testing.T) {
		fix := setupPassProject(t, "  enabled: true\n  quiet_minutes: 60\n")
		mustWrite(t, filepath.Join(fix.root, ideaA), "idea a\n")
		mustWrite(t, filepath.Join(fix.root, ideaB), "idea b\n")
		setFakeProposals(t, keepIdea)

		var finderCalled bool
		cmd, _ := newCapturedCmd()
		if err := pass.Run(cmd, pass.Opts{
			Source: cfgDream.SourceAll,
			Max:    2,
			Force:  true,
			SessionFinder: func(string) ([]*entity.Session, error) {
				finderCalled = true
				return nil, nil
			},
		}); err != nil {
			t.Fatalf("pass.Run: %v", err)
		}
		if finderCalled {
			t.Error("SessionFinder called although ideas/ used the whole --max")
		}
		prompt := extractPromptArg(t, readMarker(t, fix.markerPath).Args)
		if !strings.Contains(
			prompt, "(delta: none; historical lookback: none)",
		) {
			t.Errorf("episode delta should be none:\n%s", prompt)
		}
	})
}

// TestRunLockHeld verifies a lock held by another pass makes Run print
// the lock-held message and exit cleanly without invoking the executor.
func TestRunLockHeld(t *testing.T) {
	fix := setupPassProject(t, "  enabled: true\n  quiet_minutes: 60\n")
	mustWrite(t, filepath.Join(fix.root, cfgDir.Ideas, "note.md"), "idea text\n")
	mustMkdir(t, fix.dreamsDir)
	lockPath := filepath.Join(fix.dreamsDir, cfgDream.FileLock)

	held, acquired, lockErr := ctxIo.SafeLockFile(lockPath, cfgFs.PermSecret)
	if lockErr != nil || !acquired {
		t.Fatalf("SafeLockFile = %v, %v; want acquired", acquired, lockErr)
	}
	defer func() { _ = ctxIo.SafeReleaseLock(held) }()

	cmd, buf := newCapturedCmd()
	opts := pass.Opts{Source: cfgDream.SourceIdeas, Force: true}
	if runErr := pass.Run(cmd, opts); runErr != nil {
		t.Fatalf("pass.Run while locked: %v", runErr)
	}
	want := desc.Text(text.DescKeyWriteDreamLocked)
	if !strings.Contains(buf.String(), want) {
		t.Fatalf("output missing %q:\n%s", want, buf.String())
	}
	assertNoMarker(t, fix.markerPath)
}

// TestRunStaleLockFile verifies the lock file a killed pass leaves
// behind does not block the next pass: only a live holder does.
func TestRunStaleLockFile(t *testing.T) {
	fix := setupPassProject(t, "  enabled: true\n  quiet_minutes: 60\n")
	mustWrite(t, filepath.Join(fix.root, cfgDir.Ideas, "note.md"), "idea text\n")
	mustWrite(t, filepath.Join(fix.dreamsDir, cfgDream.FileLock), "")

	cmd, buf := newCapturedCmd()
	opts := pass.Opts{Source: cfgDream.SourceIdeas, Force: true}
	if runErr := pass.Run(cmd, opts); runErr != nil {
		t.Fatalf("pass.Run over a stale lock file: %v", runErr)
	}
	if strings.Contains(buf.String(), desc.Text(text.DescKeyWriteDreamLocked)) {
		t.Fatalf("stale lock file blocked the pass:\n%s", buf.String())
	}
	readMarker(t, fix.markerPath)
}

// TestRunExecutorBounds verifies the executor gets the prompt right
// after -p, opening with the shared prefix and naming the SKILL.md
// staged in dreams/staging/<ts>/ (a copy of the embedded skill that
// the published run keeps), and the flags that bound it: Read, Grep,
// Glob, and Write only, dontAsk, writes pre-approved only under the
// staging run directory (forward slashes on every OS), and no MCP
// servers.
func TestRunExecutorBounds(t *testing.T) {
	fix := setupPassProject(t, "  enabled: true\n  quiet_minutes: 60\n")
	mustWrite(t, filepath.Join(fix.root, cfgDir.Ideas, "note.md"), "idea text\n")

	cmd, _ := newCapturedCmd()
	opts := pass.Opts{Source: cfgDream.SourceIdeas, Force: true}
	if runErr := pass.Run(cmd, opts); runErr != nil {
		t.Fatalf("pass.Run: %v", runErr)
	}
	runDirs, dirsErr := engine.RunDirs(fix.dreamsDir)
	if dirsErr != nil || len(runDirs) != 1 {
		t.Fatalf("RunDirs = %v, %v; want one run", runDirs, dirsErr)
	}
	base := filepath.Base(runDirs[0])
	staged := filepath.Join(
		fix.dreamsDir, cfgDream.DirStaging, base, asset.FileSKILLMd,
	)

	args := readMarker(t, fix.markerPath).Args
	if len(args) < 2 || args[0] != cfgDream.ExecutorPromptFlag {
		t.Fatalf("args = %q; want the prompt right after %s",
			args, cfgDream.ExecutorPromptFlag)
	}
	if !strings.HasPrefix(args[1], cfgDream.ExecutorPromptPrefix) ||
		!strings.Contains(args[1], staged) {
		t.Errorf("prompt = %q; want prefix %q and the staged %s",
			args[1], cfgDream.ExecutorPromptPrefix, staged)
	}
	for flag, want := range map[string]string{
		"--tools":           "Read,Grep,Glob,Write",
		"--permission-mode": "dontAsk",
		"--allowedTools":    "Edit(./dreams/staging/" + base + "/**)",
	} {
		i := slices.Index(args, flag)
		if i < 0 || i+1 >= len(args) || args[i+1] != want {
			t.Errorf("args = %q; want %s %s", args, flag, want)
		}
	}
	if !slices.Contains(args, "--strict-mcp-config") {
		t.Errorf("args = %q; want --strict-mcp-config", args)
	}

	published := filepath.Join(runDirs[0], asset.FileSKILLMd)
	got, readErr := os.ReadFile(published)
	want, assetErr := readSkill.Content(cfgDream.SkillName)
	if readErr != nil || assetErr != nil || !bytes.Equal(got, want) {
		t.Fatalf("published %s differs from the embedded skill (%v, %v)",
			published, readErr, assetErr)
	}
}

// TestRunExecutorRepoChange verifies an executor that changes the
// repository outside its run directory fails the pass although it
// exits 0 with valid proposals: the error names the path, the failmark
// is written, the run moves to dreams/failed/<ts>/, and
// dreams/state.json is not written. A second edit to a file that was
// already dirty counts too.
func TestRunExecutorRepoChange(t *testing.T) {
	// gitInit commits only .gitignore, so it is the tracked file.
	for _, tc := range []struct {
		name  string
		path  string
		dirty bool
	}{
		{"tracked_clean", ".gitignore", false},
		{"tracked_dirty", ".gitignore", true},
		{"untracked_new", "new.txt", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fix := setupPassProject(t, "  enabled: true\n  quiet_minutes: 60\n")
			mustWrite(t, filepath.Join(fix.root, cfgDir.Ideas, "note.md"), "idea text\n")
			if tc.dirty {
				mustWrite(t, filepath.Join(fix.root, ".gitignore"),
					"dreams/\nideas/\n# local\n")
			}
			setFakeProposals(t, []engine.Proposal{{
				ID:         "idea-1",
				Targets:    []string{filepath.Join(cfgDir.Ideas, "note.md")},
				Status:     cfgDream.StatusMeritorious,
				Action:     cfgDream.ActionKeep,
				Evidence:   "live idea",
				Confidence: cfgDream.ConfidenceMed,
				Rationale:  "worth keeping",
			}})
			t.Setenv("FAKE_EXEC_TOUCH", tc.path)

			cmd, _ := newCapturedCmd()
			err := pass.Run(cmd, pass.Opts{Source: cfgDream.SourceIdeas, Force: true})
			want := errDream.ExecutorChangedRepo(fakeExecutorPath, tc.path)
			if err == nil || err.Error() != want.Error() {
				t.Fatalf("pass.Run = %v; want %v", err, want)
			}
			assertFailedPass(t, fix.dreamsDir)
		})
	}
}

// TestRunExecutorNoProposals verifies an executor that exits 0 without
// writing proposals.json fails the pass instead of advancing state, so
// a denied write never passes for an empty run.
func TestRunExecutorNoProposals(t *testing.T) {
	fix := setupPassProject(t, "  enabled: true\n  quiet_minutes: 60\n")
	mustWrite(t, filepath.Join(fix.root, cfgDir.Ideas, "note.md"), "idea text\n")
	t.Setenv("FAKE_EXEC_PROPOSALS", "")

	cmd, _ := newCapturedCmd()
	err := pass.Run(cmd, pass.Opts{Source: cfgDream.SourceIdeas, Force: true})
	prefix := strings.TrimSuffix(errDream.ExecutorNoProposals(
		fakeExecutorPath, cfgDream.FileProposals, os.ErrNotExist,
	).Error(), os.ErrNotExist.Error())
	if err == nil || !strings.HasPrefix(err.Error(), prefix) ||
		!errors.Is(err, os.ErrNotExist) {
		t.Fatalf("pass.Run = %v; want %q wrapping not-exist", err, prefix)
	}
	assertFailedPass(t, fix.dreamsDir)
}

// TestRunPublishesValidatedRun verifies the executor writes into
// dreams/staging/<ts>/, out of review: while it runs, only the earlier
// run is published under dreams/, and the pass publishes the new run
// to dreams/<ts>/ only after validation rewrote its proposals, leaving
// nothing staged.
func TestRunPublishesValidatedRun(t *testing.T) {
	fix := setupPassProject(t, "  enabled: true\n  quiet_minutes: 60\n")
	earlier := seedValidRun(t, fix.dreamsDir, stampAgo(time.Hour), "earlier-1")
	note := filepath.Join(cfgDir.Ideas, "note.md")
	mustWrite(t, filepath.Join(fix.root, note), "idea text\n")
	setFakeProposals(t, []engine.Proposal{{
		ID:         "model-id",
		Targets:    []string{note},
		Status:     cfgDream.StatusMeritorious,
		Action:     cfgDream.ActionKeep,
		Evidence:   "live idea",
		Confidence: cfgDream.ConfidenceMed,
		Rationale:  "worth keeping",
	}})

	cmd, _ := newCapturedCmd()
	opts := pass.Opts{Source: cfgDream.SourceIdeas, Force: true}
	if runErr := pass.Run(cmd, opts); runErr != nil {
		t.Fatalf("pass.Run: %v", runErr)
	}

	mid := readMarker(t, fix.markerPath).Runs
	if !slices.Equal(mid, []string{filepath.Base(earlier)}) {
		t.Errorf("published runs while the executor ran = %v; want [%s]",
			mid, filepath.Base(earlier))
	}
	runDirs, dirsErr := engine.RunDirs(fix.dreamsDir)
	if dirsErr != nil || len(runDirs) != 2 || runDirs[0] != earlier {
		t.Fatalf("RunDirs = %v, %v; want [%s <this run>]",
			runDirs, dirsErr, earlier)
	}
	kept, keptErr := engine.ReadProposals(runDirs[1])
	if keptErr != nil || len(kept) != 1 || kept[0].ID == "model-id" {
		t.Fatalf("published proposals = %+v, %v; want one with an ID "+
			"ctx dream assigned", kept, keptErr)
	}
	assertNothingStaged(t, fix.dreamsDir)
}

// TestRunPrunesExpiredRuns verifies a pass prunes the run directories
// older than dream.retention_days under its lock, also when it then
// finds nothing to dream: the expired run and its pending proposal are
// gone, and a run inside the window stays listed.
func TestRunPrunesExpiredRuns(t *testing.T) {
	fix := setupPassProject(t, "  enabled: true\n  retention_days: 7\n")
	day := 24 * time.Hour
	expired := seedValidRun(t, fix.dreamsDir, stampAgo(10*day), "expired-1")
	retained := seedValidRun(t, fix.dreamsDir, stampAgo(5*day), "retained-1")

	cmd, buf := newCapturedCmd()
	if runErr := pass.Run(cmd, pass.Opts{
		Source: cfgDream.SourceSessions,
		Force:  true,
		SessionFinder: func(string) ([]*entity.Session, error) {
			return nil, nil
		},
	}); runErr != nil {
		t.Fatalf("pass.Run: %v", runErr)
	}
	if !strings.Contains(buf.String(), desc.Text(text.DescKeyWriteDreamNothing)) {
		t.Fatalf("pass should find nothing to dream:\n%s", buf.String())
	}
	assertNoMarker(t, fix.markerPath)

	runDirs, dirsErr := engine.RunDirs(fix.dreamsDir)
	if dirsErr != nil || !slices.Equal(runDirs, []string{retained}) {
		t.Fatalf("RunDirs = %v, %v; want [%s] (%s pruned)",
			runDirs, dirsErr, retained, expired)
	}
	revCmd, revBuf := newCapturedCmd()
	if revErr := review.Run(revCmd); revErr != nil {
		t.Fatalf("review.Run: %v", revErr)
	}
	if !strings.Contains(revBuf.String(), "retained-1") ||
		strings.Contains(revBuf.String(), "expired-1") {
		t.Fatalf("review must list only retained-1:\n%s", revBuf.String())
	}
}

// TestRunDisabledDoesNotPrune verifies retention runs only inside a
// pass: with the dream disabled and no --force, an expired run stays.
func TestRunDisabledDoesNotPrune(t *testing.T) {
	fix := setupPassProject(t, "  enabled: false\n  retention_days: 7\n")
	expired := seedValidRun(
		t, fix.dreamsDir, stampAgo(10*24*time.Hour), "expired-1",
	)

	cmd, _ := newCapturedCmd()
	opts := pass.Opts{Source: cfgDream.SourceIdeas}
	if runErr := pass.Run(cmd, opts); runErr != nil {
		t.Fatalf("pass.Run: %v", runErr)
	}
	assertNoMarker(t, fix.markerPath)
	runDirs, dirsErr := engine.RunDirs(fix.dreamsDir)
	if dirsErr != nil || !slices.Equal(runDirs, []string{expired}) {
		t.Fatalf("RunDirs = %v, %v; want [%s] kept", runDirs, dirsErr, expired)
	}
}

// TestRunPublishCollisionFails verifies a pass whose run directory
// name is already taken fails loudly instead of merging into it: the
// earlier run keeps its proposals, the staged run moves to
// dreams/failed/<ts>/ with the failmark written, and state is not.
func TestRunPublishCollisionFails(t *testing.T) {
	fix := setupPassProject(t, "  enabled: true\n")
	note := filepath.Join(cfgDir.Ideas, "note.md")
	mustWrite(t, filepath.Join(fix.root, note), "idea text\n")
	setFakeProposals(t, []engine.Proposal{{
		ID:         "model-id",
		Targets:    []string{note},
		Status:     cfgDream.StatusMeritorious,
		Action:     cfgDream.ActionKeep,
		Evidence:   "live idea",
		Confidence: cfgDream.ConfidenceMed,
		Rationale:  "worth keeping",
	}})
	// Take every run name the pass can pick in the next minute.
	const held = "[]"
	now := time.Now().UTC()
	for i := range 60 {
		stamp := now.Add(time.Duration(i) * time.Second).
			Format(cfgDream.RunTimeLayout)
		mustWrite(t, filepath.Join(
			fix.dreamsDir, stamp, cfgDream.FileProposals,
		), held)
	}

	cmd, _ := newCapturedCmd()
	err := pass.Run(cmd, pass.Opts{Source: cfgDream.SourceIdeas, Force: true})
	failedDir := failedRunDir(t, fix.dreamsDir)
	runDir := filepath.Join(fix.dreamsDir, filepath.Base(failedDir))
	prefix := strings.TrimSuffix(
		errDream.PublishRun(runDir, os.ErrExist).Error(), os.ErrExist.Error(),
	)
	if err == nil || !strings.HasPrefix(err.Error(), prefix) {
		t.Fatalf("pass.Run = %v; want %q", err, prefix)
	}
	failmark := filepath.Join(fix.dreamsDir, cfgDream.FileFailed)
	if _, statErr := os.Stat(failmark); statErr != nil {
		t.Errorf("failmark missing: %v", statErr)
	}
	raw, rawErr := os.ReadFile(filepath.Join(runDir, cfgDream.FileProposals))
	if rawErr != nil || string(raw) != held {
		t.Errorf("earlier run proposals = %q, %v; want %q", raw, rawErr, held)
	}
	staged, stagedErr := engine.ReadProposals(failedDir)
	if stagedErr != nil || len(staged) != 1 {
		t.Errorf("failed run proposals = %+v, %v; want the validated one",
			staged, stagedErr)
	}
	assertNothingStaged(t, fix.dreamsDir)
	state := filepath.Join(fix.dreamsDir, cfgDream.FileState)
	if _, statErr := os.Stat(state); !os.IsNotExist(statErr) {
		t.Errorf("failed pass wrote %s: %v", state, statErr)
	}
}

// --- helpers ---

// setupPassProject creates an isolated home environment, a temp git
// repo with dreams/ and ideas/ gitignored, .context/, and .ctxrc
// configured to use the compiled fake executor, then chdir's in and
// resets rc.
func setupPassProject(t *testing.T, extraDreamYAML string) passFixture {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skipf("git not on PATH: %v", err)
	}

	home := t.TempDir()
	for _, key := range []string{
		"HOME",
		"USERPROFILE",
		"APPDATA",
		"CODEX_HOME",
		"COPILOT_HOME",
	} {
		t.Setenv(key, home)
	}

	root := t.TempDir()
	mustMkdir(t, filepath.Join(root, cfgDir.Context))
	gitInit(t, root)

	ctxrcBody := fmt.Sprintf(
		"dream:\n  executor: %s\n%s",
		strconv.Quote(fakeExecutorPath),
		extraDreamYAML,
	)
	mustWrite(t, filepath.Join(root, ".ctxrc"), ctxrcBody)

	t.Chdir(root)
	rc.Reset()
	t.Cleanup(rc.Reset)

	cwd, cwdErr := os.Getwd()
	if cwdErr != nil {
		t.Fatalf("getwd: %v", cwdErr)
	}
	dreamsDir := filepath.Join(cwd, cfgDir.Dreams)
	markerPath := filepath.Join(t.TempDir(), "exec-marker.json")

	t.Setenv("FAKE_EXEC_MARKER", markerPath)
	t.Setenv("FAKE_EXEC_DREAMS_DIR", dreamsDir)
	t.Setenv("FAKE_EXEC_EXIT", "")
	t.Setenv("FAKE_EXEC_PROPOSALS", "[]")
	t.Setenv("FAKE_EXEC_TOUCH", "")

	return passFixture{
		root:       cwd,
		home:       home,
		dreamsDir:  dreamsDir,
		markerPath: markerPath,
	}
}

func newCapturedCmd() (*cobra.Command, *bytes.Buffer) {
	buf := &bytes.Buffer{}
	c := &cobra.Command{}
	c.SetOut(buf)
	c.SetErr(buf)
	return c, buf
}

func setFakeProposals(t *testing.T, proposals []engine.Proposal) {
	t.Helper()
	payload, marshalErr := json.Marshal(proposals)
	if marshalErr != nil {
		t.Fatalf("marshal fake proposals: %v", marshalErr)
	}
	t.Setenv("FAKE_EXEC_PROPOSALS", string(payload))
}

// stampAgo names a run directory started age ago.
func stampAgo(age time.Duration) string {
	return time.Now().UTC().Add(-age).Format(cfgDream.RunTimeLayout)
}

// seedValidRun writes a published run holding one pending ideas
// proposal on ideas/<propID>.md, and creates that idea file in the
// project so the proposal stays live.
func seedValidRun(t *testing.T, dreamsDir, stamp, propID string) string {
	t.Helper()
	target := cfgDir.Ideas + "/" + propID + ".md"
	mustWrite(t, filepath.Join(filepath.Dir(dreamsDir), target), "idea\n")
	runDir := filepath.Join(dreamsDir, stamp)
	payload, marshalErr := json.Marshal([]engine.Proposal{
		{
			ID:         propID,
			Targets:    []string{target},
			Status:     cfgDream.StatusMeritorious,
			Action:     cfgDream.ActionKeep,
			Evidence:   "earlier valid pass",
			Confidence: cfgDream.ConfidenceHigh,
			Rationale:  "pending from an earlier valid run",
		},
	})
	if marshalErr != nil {
		t.Fatalf("marshal seeded proposal: %v", marshalErr)
	}
	mustWrite(t, filepath.Join(runDir, cfgDream.FileProposals), string(payload))
	return runDir
}

// assertNothingStaged fails when a run directory is left under
// dreams/staging/.
func assertNothingStaged(t *testing.T, dreamsDir string) {
	t.Helper()
	staging := filepath.Join(dreamsDir, cfgDream.DirStaging)
	entries, readErr := os.ReadDir(staging)
	if readErr != nil && !os.IsNotExist(readErr) {
		t.Fatalf("read %s: %v", staging, readErr)
	}
	if len(entries) != 0 {
		t.Errorf("%s still holds %v", staging, entries)
	}
}

func failedRunDir(t *testing.T, dreamsDir string) string {
	t.Helper()
	parent := filepath.Join(dreamsDir, cfgDream.DirFailedRuns)
	entries, readErr := os.ReadDir(parent)
	if readErr != nil || len(entries) != 1 || !entries[0].IsDir() {
		t.Fatalf("want one run under %s, got %v (%v)", parent, entries, readErr)
	}
	return filepath.Join(parent, entries[0].Name())
}

func assertFailedPass(t *testing.T, dreamsDir string) {
	t.Helper()
	failmark := filepath.Join(dreamsDir, cfgDream.FileFailed)
	if _, statErr := os.Stat(failmark); statErr != nil {
		t.Errorf("failmark missing: %v", statErr)
	}
	failedRunDir(t, dreamsDir)
	if dirs, dirsErr := engine.RunDirs(dreamsDir); dirsErr != nil || len(dirs) != 0 {
		t.Errorf("RunDirs = %v, %v; the failed run must leave review", dirs, dirsErr)
	}
	assertNothingStaged(t, dreamsDir)
	state := filepath.Join(dreamsDir, cfgDream.FileState)
	if _, statErr := os.Stat(state); !os.IsNotExist(statErr) {
		t.Errorf("failed pass wrote %s: %v", state, statErr)
	}
}

func readMarker(t *testing.T, path string) execMarker {
	t.Helper()
	raw, readErr := os.ReadFile(path)
	if readErr != nil {
		t.Fatalf("expected executor invocation marker at %s: %v", path, readErr)
	}
	var m execMarker
	if unmarshalErr := json.Unmarshal(raw, &m); unmarshalErr != nil {
		t.Fatalf("unmarshal marker %s: %v", path, unmarshalErr)
	}
	return m
}

func assertNoMarker(t *testing.T, path string) {
	t.Helper()
	if _, statErr := os.Stat(path); !os.IsNotExist(statErr) {
		t.Fatalf("executor was unexpectedly invoked (marker exists at %s)", path)
	}
}

func assertNoEpisodeFiles(t *testing.T, dreamsDir string) {
	t.Helper()
	epDir := filepath.Join(dreamsDir, cfgDream.DirEpisodes)
	entries, readErr := os.ReadDir(epDir)
	if readErr != nil {
		if os.IsNotExist(readErr) {
			return
		}
		t.Fatalf("readdir %s: %v", epDir, readErr)
	}
	if len(entries) != 0 {
		t.Fatalf("expected 0 episode digest files in %s, got %d", epDir, len(entries))
	}
}

func extractPromptArg(t *testing.T, args []string) string {
	t.Helper()
	for i := 0; i < len(args)-1; i++ {
		if args[i] == cfgDream.ExecutorPromptFlag {
			return args[i+1]
		}
	}
	t.Fatalf("executor args missing %q flag: %v", cfgDream.ExecutorPromptFlag, args)
	return ""
}

func findState(
	states []engine.SourceState, path string,
) (engine.SourceState, bool) {
	for _, st := range states {
		if st.Path == path {
			return st, true
		}
	}
	return engine.SourceState{}, false
}

func bashCall(id, cmd string) entity.Message {
	return entity.Message{
		Role: claude.RoleAssistant,
		ToolUses: []entity.ToolUse{{
			ID:    id,
			Name:  "Bash",
			Input: `{"command": ` + strconv.Quote(cmd) + `}`,
		}},
	}
}

func editCall(id, filePath string) entity.Message {
	return entity.Message{
		Role: claude.RoleAssistant,
		ToolUses: []entity.ToolUse{{
			ID:    id,
			Name:  "Edit",
			Input: `{"file_path": ` + strconv.Quote(filePath) + `}`,
		}},
	}
}

func toolRes(id, content string, isErr bool) entity.Message {
	return entity.Message{
		Role: claude.RoleUser,
		ToolResults: []entity.ToolResult{{
			ToolUseID: id,
			Content:   content,
			IsError:   isErr,
		}},
	}
}

// cleanSession builds a routine session with a boolean probe and a
// healthy one-step TDD loop (zero actionable friction signals).
func cleanSession(
	id, sourceFile, projectRoot string, at time.Time,
) *entity.Session {
	return &entity.Session{
		ID:         id,
		Tool:       "claude-code",
		SourceFile: sourceFile,
		StartTime:  at.Add(-10 * time.Minute),
		EndTime:    at,
		Messages: []entity.Message{
			{Role: claude.RoleUser, Text: "Add helper and verify tests"},
			bashCall("p1", "rg needle internal/"),
			toolRes("p1", "", true),
			bashCall("t1", "go test ./internal/dream"),
			toolRes("t1", "FAIL TestFoo", true),
			editCall("e1", filepath.Join(projectRoot, "foo.go")),
			toolRes("e1", "ok", false),
			bashCall("t2", "go test ./internal/dream"),
			toolRes("t2", "ok", false),
		},
	}
}

// frictionSession builds an actionable session containing a git fetch
// TLS flag-change pivot chain.
func frictionSession(
	id, sourceFile, projectRoot, homeDir string, at time.Time,
) *entity.Session {
	return &entity.Session{
		ID:         id,
		Tool:       "claude-code",
		SourceFile: sourceFile,
		StartTime:  at.Add(-10 * time.Minute),
		EndTime:    at,
		Messages: []entity.Message{
			{
				Role: claude.RoleUser,
				Text: "Sync " + filepath.Join(projectRoot, "main.go"),
			},
			bashCall("f1", "git fetch upstream"),
			toolRes(
				"f1",
				"fatal: schannel SEC_E_NO_CREDENTIALS reading "+
					filepath.Join(homeDir, ".gitconfig"),
				true,
			),
			bashCall("f2", "git -c http.sslBackend=openssl fetch upstream"),
			toolRes("f2", "From https://example.com/repo", false),
		},
	}
}

// pivotSession builds an unwrapped session in which git fetch fails
// cfgDream.PivotMinFailures times before the openssl pivot resolves
// it, so its digest alone meets the session threshold; wrapped adds a
// closing /ctx-wrap-up, which takes that exception away.
func pivotSession(
	id, sourceFile string, at time.Time, wrapped bool,
) *entity.Session {
	msgs := []entity.Message{{Role: claude.RoleUser, Text: "Sync upstream"}}
	for i := range cfgDream.PivotMinFailures {
		callID := "f" + strconv.Itoa(i)
		msgs = append(msgs,
			bashCall(callID, "git fetch upstream"),
			toolRes(callID, "fatal: schannel SEC_E_NO_CREDENTIALS", true),
		)
	}
	msgs = append(msgs,
		bashCall("pivot", "git -c http.sslBackend=openssl fetch upstream"),
		toolRes("pivot", "From https://example.com/repo", false),
	)
	if wrapped {
		msgs = append(msgs, entity.Message{
			Role: claude.RoleUser, Text: "/ctx-wrap-up",
		})
	}
	return &entity.Session{
		ID:         id,
		Tool:       "claude-code",
		SourceFile: sourceFile,
		StartTime:  at.Add(-10 * time.Minute),
		EndTime:    at,
		Messages:   msgs,
	}
}

func mustMkdir(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", path, err)
	}
}

func mustWrite(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir parent %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func writeTimedFile(t *testing.T, path, body string, mtime time.Time) {
	t.Helper()
	mustWrite(t, path, body)
	if chErr := os.Chtimes(path, mtime, mtime); chErr != nil {
		t.Fatalf("chtimes %s: %v", path, chErr)
	}
}

func gitInit(t *testing.T, root string) {
	t.Helper()
	run := func(args ...string) {
		//nolint:gosec // test fixture, hardcoded args
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("init", "-q")
	run("config", "user.email", "test@example.com")
	run("config", "user.name", "Test")
	run("config", "commit.gpgsign", "false")
	run("config", "tag.gpgsign", "false")
	mustWrite(t, filepath.Join(root, ".gitignore"), "dreams/\nideas/\n")
	run("add", ".gitignore")
	run("commit", "-q", "-m", "init")
}
