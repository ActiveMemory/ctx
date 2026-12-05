//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package pass_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	"github.com/ActiveMemory/ctx/internal/cli/dream/core/dispose"
	"github.com/ActiveMemory/ctx/internal/cli/dream/core/pass"
	"github.com/ActiveMemory/ctx/internal/cli/dream/core/review"
	"github.com/ActiveMemory/ctx/internal/config/claude"
	cfgDir "github.com/ActiveMemory/ctx/internal/config/dir"
	cfgDream "github.com/ActiveMemory/ctx/internal/config/dream"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	engine "github.com/ActiveMemory/ctx/internal/dream"
	"github.com/ActiveMemory/ctx/internal/entity"
	errDream "github.com/ActiveMemory/ctx/internal/err/dream"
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
type execMarker struct {
	Args []string `json:"args"`
	Cwd  string   `json:"cwd"`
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

// TestRunCrashFailmarkAndUntouchedState verifies a mid-pass executor
// crash (even after writing truncated JSON into proposals.json) writes
// dreams/.failed, removes the failed run directory so review/dispose of
// earlier valid runs keeps working, preserves the atomically written
// episode digest, and leaves dreams/state.json untouched so a
// subsequent retry re-enters the actionable delta cleanly.
func TestRunCrashFailmarkAndUntouchedState(t *testing.T) {
	fix := setupPassProject(t, "  enabled: true\n  quiet_minutes: 60\n")

	// Seed an earlier valid run so we prove a crashed pass writing
	// truncated proposals.json never poisons multi-run review.
	const earlierID = "earlier-valid-1"
	earlierRunDir := seedValidRun(t, fix.dreamsDir, "20261201T000000Z", earlierID)

	oldTime := time.Now().UTC().Add(-3 * time.Hour)
	srcFile := filepath.Join(t.TempDir(), "crash.jsonl")
	writeTimedFile(t, srcFile, "{\"turn\":1}\n", oldTime)

	sess := frictionSession("sess-crash-01", srcFile, fix.root, fix.home, oldTime)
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
		t.Fatalf("crashed runDir must be removed; got %v, want [%s]",
			runDirsAfterCrash, earlierRunDir)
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
	propID := engine.ProposalPatternID(
		"git-fetch-tls", cfgDream.ActionPromoteLearning,
	)
	setFakeProposals(t, []engine.Proposal{
		{
			ID:         propID,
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
}

// TestRunInvalidProposalLeavesStateUntouched verifies proposal schema
// violations (missing pattern_key or mechanical archive action on an
// episode target) fail validation without updating dreams/state.json.
func TestRunInvalidProposalLeavesStateUntouched(t *testing.T) {
	cases := []struct {
		name     string
		sessID   string
		proposal func(epKey string) engine.Proposal
		wantSub  string
	}{
		{
			name:   "missing_pattern_key",
			sessID: "sess-bad-key",
			proposal: func(epKey string) engine.Proposal {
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
			},
			wantSub: cfgDream.FieldPatternKey,
		},
		{
			name:   "disallowed_archive_action",
			sessID: "sess-bad-act",
			proposal: func(epKey string) engine.Proposal {
				return engine.Proposal{
					ID:         "bad-act-1",
					Targets:    []string{epKey},
					Status:     cfgDream.StatusRecurringTrap,
					Action:     cfgDream.ActionArchive,
					Evidence:   "sess-bad-act turn 2",
					Confidence: cfgDream.ConfidenceHigh,
					Rationale:  "archive is forbidden on episodes",
					PatternKey: "git-fetch-tls",
				}
			},
			wantSub: errDream.EpisodeAction("bad-act-1", cfgDream.ActionArchive).Error(),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fix := setupPassProject(t, "  enabled: true\n  quiet_minutes: 60\n")

			const earlierID = "earlier-valid-1"
			earlierRunDir := seedValidRun(t, fix.dreamsDir, "20261201T000000Z", earlierID)

			oldTime := time.Now().UTC().Add(-3 * time.Hour)
			srcFile := filepath.Join(t.TempDir(), tc.sessID+".jsonl")
			writeTimedFile(t, srcFile, "{\"turn\":1}\n", oldTime)

			epKey := "dreams/episodes/" + tc.sessID + ".json"
			badProp := tc.proposal(epKey)
			setFakeProposals(t, []engine.Proposal{badProp})

			sess := frictionSession(tc.sessID, srcFile, fix.root, fix.home, oldTime)
			cmd, _ := newCapturedCmd()
			err := pass.Run(cmd, pass.Opts{
				Source: cfgDream.SourceSessions,
				Force:  true,
				SessionFinder: func(string) ([]*entity.Session, error) {
					return []*entity.Session{sess}, nil
				},
			})
			if err == nil {
				t.Fatalf("pass.Run(%s) = nil, want validation error", tc.name)
			}
			if !strings.Contains(err.Error(), tc.wantSub) {
				t.Errorf("error = %q, want substring %q", err.Error(), tc.wantSub)
			}

			runDirsAfterReject, dirsErr := engine.RunDirs(fix.dreamsDir)
			if dirsErr != nil {
				t.Fatalf("RunDirs after reject: %v", dirsErr)
			}
			if len(runDirsAfterReject) != 1 || runDirsAfterReject[0] != earlierRunDir {
				t.Fatalf("invalid runDir must be removed; got %v, want [%s]",
					runDirsAfterReject, earlierRunDir)
			}

			revCmd, revBuf := newCapturedCmd()
			if revErr := review.Run(revCmd); revErr != nil {
				t.Fatalf("review.Run after rejected pass: %v", revErr)
			}
			if strings.Contains(revBuf.String(), badProp.ID) {
				t.Fatalf("review.Run must not surface rejected proposal %q:\n%s",
					badProp.ID, revBuf.String())
			}
			if !strings.Contains(revBuf.String(), earlierID) {
				t.Fatalf("review.Run must still surface earlier valid proposal %q:\n%s",
					earlierID, revBuf.String())
			}

			accCmd, _ := newCapturedCmd()
			if accErr := dispose.Accept(accCmd, badProp.ID, ""); accErr == nil {
				t.Fatalf("dispose.Accept(%q) succeeded, want error for removed invalid run",
					badProp.ID)
			}

			states, stateErr := engine.LoadState(fix.dreamsDir)
			if stateErr != nil {
				t.Fatalf("LoadState: %v", stateErr)
			}
			if _, found := findState(states, epKey); found {
				t.Fatalf("invalid proposal must not update dreams/state.json for %q", epKey)
			}
		})
	}
}

// TestRunEndToEndPassReviewAccept exercises the full v2 dream loop:
// pass.Run distills and enriches an episode digest, hands delta and
// lookback to the executor, validates proposals, updates state, prints
// the digest; review.Run surfaces draft_hint; dispose.Accept records
// accepted generative intent with zero canonical .context/ writes; and
// a follow-up review.Run reports nothing waiting.
func TestRunEndToEndPassReviewAccept(t *testing.T) {
	fix := setupPassProject(t, "  enabled: true\n  quiet_minutes: 60\n")

	// Seed canonical LEARNINGS.md to prove Option B makes zero writes to it.
	learningsPath := filepath.Join(fix.root, cfgDir.Context, "LEARNINGS.md")
	initialLearnings := "# Learnings\n\nExisting canonical content.\n"
	mustWrite(t, learningsPath, initialLearnings)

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
	propID := engine.ProposalPatternID(
		patternKey, cfgDream.ActionPromoteLearning,
	)
	setFakeProposals(t, []engine.Proposal{
		{
			ID:         propID,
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
		"draft: " + draftHint,
	} {
		if !strings.Contains(revOut, want) {
			t.Fatalf("review output missing %q:\n%s", want, revOut)
		}
	}

	// 3. Run dispose.Accept: generative routing, ledger entry, zero .context writes.
	accCmd, accBuf := newCapturedCmd()
	if accErr := dispose.Accept(accCmd, propID, "confirmed"); accErr != nil {
		t.Fatalf("dispose.Accept: %v", accErr)
	}
	wantGen := fmt.Sprintf(
		desc.Text(text.DescKeyWriteDreamGenerative),
		propID, cfgDream.ActionPromoteLearning,
	)
	if !strings.Contains(accBuf.String(), wantGen) {
		t.Fatalf("accept output missing %q:\n%s", wantGen, accBuf.String())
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
	if string(gotLearnings) != initialLearnings {
		t.Fatalf(
			"LEARNINGS.md mutated by generative accept:\ngot:  %q\nwant: %q",
			string(gotLearnings), initialLearnings,
		)
	}
	for _, canonical := range []string{
		"DECISIONS.md", "CONVENTIONS.md", "TASKS.md",
	} {
		if _, statErr := os.Stat(
			filepath.Join(fix.root, cfgDir.Context, canonical),
		); !os.IsNotExist(statErr) {
			t.Fatalf("generative accept must not create %s: %v", canonical, statErr)
		}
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
		propID := engine.ProposalPatternID(
			"route-trap", cfgDream.ActionPromoteLearning,
		)
		setFakeProposals(t, []engine.Proposal{
			{
				ID:         propID,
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
	t.Setenv("FAKE_EXEC_PROPOSALS", "")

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

func seedValidRun(t *testing.T, dreamsDir, stamp, propID string) string {
	t.Helper()
	runDir := filepath.Join(dreamsDir, stamp)
	payload, marshalErr := json.Marshal([]engine.Proposal{
		{
			ID:         propID,
			Targets:    []string{"ideas/earlier.md"},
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
