//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package dispose_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	"github.com/ActiveMemory/ctx/internal/cli/dream/core/dispose"
	cfgDir "github.com/ActiveMemory/ctx/internal/config/dir"
	cfgDream "github.com/ActiveMemory/ctx/internal/config/dream"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	engine "github.com/ActiveMemory/ctx/internal/dream"
	errDream "github.com/ActiveMemory/ctx/internal/err/dream"
	"github.com/ActiveMemory/ctx/internal/rc"
)

// setupEmptyProject builds a project root with .context, a git repo
// that gitignores dreams/ and ideas/, and an ideas/note.md source,
// then chdir's into the root without creating any run directory.
func setupEmptyProject(t *testing.T) (root, dreamsDir string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skipf("git not on PATH: %v", err)
	}
	root = t.TempDir()
	mustMkdir(t, filepath.Join(root, cfgDir.Context))
	gitInit(t, root)
	mustWrite(t, filepath.Join(root, cfgDir.Ideas, "note.md"), "idea\n")
	dreamsDir = filepath.Join(root, cfgDir.Dreams)

	t.Chdir(root)
	rc.Reset()
	t.Cleanup(rc.Reset)
	return root, dreamsDir
}

// writeRun writes proposals into dreams/<stamp>/proposals.json.
func writeRun(
	t *testing.T, dreamsDir, stamp string, proposals []engine.Proposal,
) {
	t.Helper()
	runDir := filepath.Join(dreamsDir, stamp)
	payload, marshalErr := json.Marshal(proposals)
	if marshalErr != nil {
		t.Fatalf("marshal proposals: %v", marshalErr)
	}
	mustWrite(
		t, filepath.Join(runDir, cfgDream.FileProposals), string(payload),
	)
}

// setupProject builds a project root with .context, a git repo that
// gitignores dreams/ and ideas/, an ideas/note.md source, and a dream
// run dir holding the given proposals. It chdir's into the root so the
// cwd-anchored resolver finds it.
func setupProject(
	t *testing.T, proposals []engine.Proposal,
) (root, dreamsDir string) {
	t.Helper()
	root, dreamsDir = setupEmptyProject(t)
	stamp := time.Now().UTC().Format(cfgDream.RunTimeLayout)
	writeRun(t, dreamsDir, stamp, proposals)
	return root, dreamsDir
}

// TestAcceptArchiveThroughCLI accepts an archive proposal end-to-end:
// the idea moves to ideas/done/ and the ledger records it.
func TestAcceptArchiveThroughCLI(t *testing.T) {
	root, dreamsDir := setupProject(t, []engine.Proposal{
		{
			ID:         "d-1",
			Targets:    []string{filepath.Join(cfgDir.Ideas, "note.md")},
			Status:     cfgDream.StatusImplemented,
			Action:     cfgDream.ActionArchive,
			Confidence: cfgDream.ConfidenceHigh,
		},
	})

	c := newCmd()
	if err := dispose.Accept(c, "d-1", ""); err != nil {
		t.Fatalf("Accept: %v", err)
	}
	if _, statErr := os.Stat(
		filepath.Join(root, cfgDir.Ideas, cfgDir.Done, "note.md"),
	); statErr != nil {
		t.Fatalf("idea should be archived: %v", statErr)
	}
	if !ledgerHas(t, dreamsDir, "d-1", cfgDream.DecisionAccepted) {
		t.Fatal("ledger missing accepted archive")
	}
}

// TestRejectThroughCLI records a rejection with no mutation.
func TestRejectThroughCLI(t *testing.T) {
	root, dreamsDir := setupProject(t, []engine.Proposal{
		{
			ID:         "d-2",
			Targets:    []string{filepath.Join(cfgDir.Ideas, "note.md")},
			Status:     cfgDream.StatusSidenote,
			Action:     cfgDream.ActionArchive,
			Confidence: cfgDream.ConfidenceLow,
		},
	})

	c := newCmd()
	if err := dispose.Reject(c, "d-2", "no"); err != nil {
		t.Fatalf("Reject: %v", err)
	}
	if _, statErr := os.Stat(
		filepath.Join(root, cfgDir.Ideas, "note.md"),
	); statErr != nil {
		t.Fatal("reject must not move the source")
	}
	if !ledgerHas(t, dreamsDir, "d-2", cfgDream.DecisionRejected) {
		t.Fatal("ledger missing rejection")
	}
}

// TestAmendThroughCLI applies a different action and records amended.
func TestAmendThroughCLI(t *testing.T) {
	_, dreamsDir := setupProject(t, []engine.Proposal{
		{
			ID:         "d-3",
			Targets:    []string{filepath.Join(cfgDir.Ideas, "note.md")},
			Status:     cfgDream.StatusMeritorious,
			Action:     cfgDream.ActionArchive,
			Confidence: cfgDream.ConfidenceMed,
		},
	})

	c := newCmd()
	if err := dispose.Amend(
		c, "d-3", cfgDream.ActionKeep, "",
	); err != nil {
		t.Fatalf("Amend: %v", err)
	}
	if !ledgerHas(t, dreamsDir, "d-3", cfgDream.DecisionAmended) {
		t.Fatal("ledger missing amended decision")
	}
}

// TestAcceptMissingProposalErrors errors when the id is unknown.
func TestAcceptMissingProposalErrors(t *testing.T) {
	setupProject(t, []engine.Proposal{})
	c := newCmd()
	if err := dispose.Accept(c, "ghost", ""); err == nil {
		t.Fatal("Accept must error on a missing proposal id")
	}
}

// TestDisposeOlderRunProposals verifies accept, reject, and amend all
// locate a proposal that lives only in an older run when a newer run
// exists, and that an empty notebook returns ProposalNotFound.
func TestDisposeOlderRunProposals(t *testing.T) {
	run1 := time.Date(2026, 12, 5, 1, 0, 0, 0, time.UTC).
		Format(cfgDream.RunTimeLayout)
	run2 := time.Date(2026, 12, 5, 2, 0, 0, 0, time.UTC).
		Format(cfgDream.RunTimeLayout)
	newerOnly := []engine.Proposal{
		{
			ID:         "newer-only",
			Targets:    []string{filepath.Join(cfgDir.Ideas, "other.md")},
			Status:     cfgDream.StatusMeritorious,
			Action:     cfgDream.ActionKeep,
			Confidence: cfgDream.ConfidenceMed,
		},
	}

	t.Run("accept resolves proposal only in Run1", func(t *testing.T) {
		root, dreamsDir := setupEmptyProject(t)
		writeRun(t, dreamsDir, run1, []engine.Proposal{
			{
				ID:         "old-acc",
				Targets:    []string{filepath.Join(cfgDir.Ideas, "note.md")},
				Status:     cfgDream.StatusImplemented,
				Action:     cfgDream.ActionArchive,
				Confidence: cfgDream.ConfidenceHigh,
			},
		})
		writeRun(t, dreamsDir, run2, newerOnly)

		c := newCmd()
		if err := dispose.Accept(c, "old-acc", ""); err != nil {
			t.Fatalf("Accept(old-acc): %v", err)
		}
		if _, statErr := os.Stat(
			filepath.Join(root, cfgDir.Ideas, cfgDir.Done, "note.md"),
		); statErr != nil {
			t.Fatalf("idea from Run1 should be archived: %v", statErr)
		}
		if !ledgerHasAction(
			t, dreamsDir, "old-acc",
			cfgDream.DecisionAccepted, cfgDream.ActionArchive,
		) {
			t.Fatal("ledger missing accepted archive for old-acc")
		}
	})

	t.Run("reject resolves proposal only in Run1", func(t *testing.T) {
		root, dreamsDir := setupEmptyProject(t)
		writeRun(t, dreamsDir, run1, []engine.Proposal{
			{
				ID:         "old-rej",
				Targets:    []string{filepath.Join(cfgDir.Ideas, "note.md")},
				Status:     cfgDream.StatusSidenote,
				Action:     cfgDream.ActionArchive,
				Confidence: cfgDream.ConfidenceLow,
			},
		})
		writeRun(t, dreamsDir, run2, newerOnly)

		c := newCmd()
		if err := dispose.Reject(c, "old-rej", "keep it"); err != nil {
			t.Fatalf("Reject(old-rej): %v", err)
		}
		if _, statErr := os.Stat(
			filepath.Join(root, cfgDir.Ideas, "note.md"),
		); statErr != nil {
			t.Fatalf("reject must not move source: %v", statErr)
		}
		if !ledgerHas(t, dreamsDir, "old-rej", cfgDream.DecisionRejected) {
			t.Fatal("ledger missing rejection for old-rej")
		}
	})

	t.Run("amend resolves proposal only in Run1", func(t *testing.T) {
		root, dreamsDir := setupEmptyProject(t)
		writeRun(t, dreamsDir, run1, []engine.Proposal{
			{
				ID:         "old-amd",
				Targets:    []string{filepath.Join(cfgDir.Ideas, "note.md")},
				Status:     cfgDream.StatusMeritorious,
				Action:     cfgDream.ActionArchive,
				Confidence: cfgDream.ConfidenceMed,
			},
		})
		writeRun(t, dreamsDir, run2, newerOnly)

		c := newCmd()
		if err := dispose.Amend(
			c, "old-amd", cfgDream.ActionKeep, "defer",
		); err != nil {
			t.Fatalf("Amend(old-amd): %v", err)
		}
		if _, statErr := os.Stat(
			filepath.Join(root, cfgDir.Ideas, "note.md"),
		); statErr != nil {
			t.Fatalf("amend to keep must not move source: %v", statErr)
		}
		if !ledgerHasAction(
			t, dreamsDir, "old-amd",
			cfgDream.DecisionAmended, cfgDream.ActionKeep,
		) {
			t.Fatal("ledger missing amended keep for old-amd")
		}
	})

	t.Run("no runs returns ProposalNotFound", func(t *testing.T) {
		_, dreamsDir := setupEmptyProject(t)
		c := newCmd()
		err := dispose.Accept(c, "missing-id", "")
		if err == nil {
			t.Fatal("Accept with no runs must error")
		}
		want := errDream.ProposalNotFound("missing-id", dreamsDir).Error()
		if err.Error() != want {
			t.Fatalf("Accept error = %q, want %q", err.Error(), want)
		}
	})
}

// TestAcceptEpisodePromoteLearningFromOlderRun verifies accepting a
// generative episode proposal from Run1 prints the generative routing
// message, appends accepted intent to the ledger, and mutates no files.
func TestAcceptEpisodePromoteLearningFromOlderRun(t *testing.T) {
	root, dreamsDir := setupEmptyProject(t)
	run1 := time.Date(2026, 12, 5, 1, 0, 0, 0, time.UTC).
		Format(cfgDream.RunTimeLayout)
	run2 := time.Date(2026, 12, 5, 2, 0, 0, 0, time.UTC).
		Format(cfgDream.RunTimeLayout)

	ep1Rel := "dreams/episodes/s1.json"
	ep2Rel := "dreams/episodes/s2.json"
	ep1Path := filepath.Join(root, cfgDir.Dreams, cfgDream.DirEpisodes, "s1.json")
	ep2Path := filepath.Join(root, cfgDir.Dreams, cfgDream.DirEpisodes, "s2.json")
	ep1Body := `{"session_id":"s1"}`
	ep2Body := `{"session_id":"s2"}`
	mustWrite(t, ep1Path, ep1Body)
	mustWrite(t, ep2Path, ep2Body)

	epID := engine.ProposalPatternID(
		"git-fetch-tls", cfgDream.ActionPromoteLearning,
	)
	writeRun(t, dreamsDir, run1, []engine.Proposal{
		{
			ID:         epID,
			Targets:    []string{ep1Rel, ep2Rel},
			Status:     cfgDream.StatusRecurringTrap,
			Action:     cfgDream.ActionPromoteLearning,
			Evidence:   "s1 turn 6, s2 turn 4",
			Confidence: cfgDream.ConfidenceHigh,
			Rationale:  "Windows schannel TLS requires openssl backend",
			PatternKey: "git-fetch-tls",
			DraftHint:  "Pin git http.sslBackend=openssl on Windows",
		},
	})
	writeRun(t, dreamsDir, run2, []engine.Proposal{
		{
			ID:         "idea-run2",
			Targets:    []string{filepath.Join(cfgDir.Ideas, "note.md")},
			Status:     cfgDream.StatusMeritorious,
			Action:     cfgDream.ActionKeep,
			Confidence: cfgDream.ConfidenceMed,
		},
	})

	c, buf := newCapturedCmd()
	if err := dispose.Accept(c, epID, "record trap"); err != nil {
		t.Fatalf("Accept(episode promote-learning): %v", err)
	}

	wantOut := fmt.Sprintf(
		desc.Text(text.DescKeyWriteDreamGenerative),
		epID, cfgDream.ActionPromoteLearning,
	)
	if !strings.Contains(buf.String(), wantOut) {
		t.Fatalf(
			"output missing generative routing %q:\n%s",
			wantOut, buf.String(),
		)
	}
	if !ledgerHasAction(
		t, dreamsDir, epID,
		cfgDream.DecisionAccepted, cfgDream.ActionPromoteLearning,
	) {
		t.Fatal("ledger missing accepted promote-learning entry")
	}

	for path, wantBody := range map[string]string{
		ep1Path: ep1Body,
		ep2Path: ep2Body,
		filepath.Join(root, cfgDir.Ideas, "note.md"): "idea\n",
	} {
		got, readErr := os.ReadFile(path)
		if readErr != nil {
			t.Fatalf("read %s: %v", path, readErr)
		}
		if string(got) != wantBody {
			t.Fatalf("%s mutated: got %q, want %q", path, string(got), wantBody)
		}
	}
	if _, statErr := os.Stat(
		filepath.Join(root, cfgDir.Context, "LEARNINGS.md"),
	); !os.IsNotExist(statErr) {
		t.Fatalf("generative accept must not write LEARNINGS.md: %v", statErr)
	}
}

// TestAmendEpisodeArchiveFromOlderRunFails refuses mechanical archive
// on an episode target from Run1 with EpisodeAction and leaves both
// ledger and files untouched.
func TestAmendEpisodeArchiveFromOlderRunFails(t *testing.T) {
	root, dreamsDir := setupEmptyProject(t)
	run1 := time.Date(2026, 12, 5, 1, 0, 0, 0, time.UTC).
		Format(cfgDream.RunTimeLayout)
	run2 := time.Date(2026, 12, 5, 2, 0, 0, 0, time.UTC).
		Format(cfgDream.RunTimeLayout)

	epPath := filepath.Join(root, cfgDir.Dreams, cfgDream.DirEpisodes, "s1.json")
	epBody := `{"session_id":"s1"}`
	mustWrite(t, epPath, epBody)

	epID := engine.ProposalPatternID(
		"crlf-drift", cfgDream.ActionPromoteConvention,
	)
	writeRun(t, dreamsDir, run1, []engine.Proposal{
		{
			ID:         epID,
			Targets:    []string{"dreams/episodes/s1.json"},
			Status:     cfgDream.StatusRecurringTrap,
			Action:     cfgDream.ActionPromoteConvention,
			Evidence:   "s1 turn 3",
			Confidence: cfgDream.ConfidenceHigh,
			Rationale:  "keep LF endings",
			PatternKey: "crlf-drift",
		},
	})
	writeRun(t, dreamsDir, run2, []engine.Proposal{
		{
			ID:         "idea-run2",
			Targets:    []string{filepath.Join(cfgDir.Ideas, "note.md")},
			Status:     cfgDream.StatusMeritorious,
			Action:     cfgDream.ActionKeep,
			Confidence: cfgDream.ConfidenceMed,
		},
	})

	c := newCmd()
	err := dispose.Amend(c, epID, cfgDream.ActionArchive, "")
	if err == nil {
		t.Fatal("Amend archive on episode target must fail")
	}
	wantErr := errDream.EpisodeAction(epID, cfgDream.ActionArchive).Error()
	if err.Error() != wantErr {
		t.Fatalf("Amend error = %q, want %q", err.Error(), wantErr)
	}

	entries, readErr := engine.ReadLedger(dreamsDir)
	if readErr != nil {
		t.Fatalf("ReadLedger: %v", readErr)
	}
	if len(entries) != 0 {
		t.Fatalf("failed amend must not touch ledger, got %+v", entries)
	}
	gotBody, bodyErr := os.ReadFile(epPath)
	if bodyErr != nil {
		t.Fatalf("episode file should remain intact: %v", bodyErr)
	}
	if string(gotBody) != epBody {
		t.Fatalf("episode file mutated: got %q, want %q", string(gotBody), epBody)
	}
	if _, statErr := os.Stat(
		filepath.Join(root, cfgDir.Ideas, cfgDir.Done, "s1.json"),
	); !os.IsNotExist(statErr) {
		t.Fatalf("episode file must not be archived into ideas/done/: %v", statErr)
	}
}

// TestDisposeDuplicateIDNewestRunWins verifies that when Run1 and Run2
// share a proposal ID, disposition applies Run2's newer proposal.
func TestDisposeDuplicateIDNewestRunWins(t *testing.T) {
	root, dreamsDir := setupEmptyProject(t)
	run1 := time.Date(2026, 12, 5, 1, 0, 0, 0, time.UTC).
		Format(cfgDream.RunTimeLayout)
	run2 := time.Date(2026, 12, 5, 2, 0, 0, 0, time.UTC).
		Format(cfgDream.RunTimeLayout)

	writeRun(t, dreamsDir, run1, []engine.Proposal{
		{
			ID:         "shared-1",
			Targets:    []string{filepath.Join(cfgDir.Ideas, "note.md")},
			Status:     cfgDream.StatusMeritorious,
			Action:     cfgDream.ActionKeep,
			Confidence: cfgDream.ConfidenceLow,
		},
	})
	writeRun(t, dreamsDir, run2, []engine.Proposal{
		{
			ID:         "shared-1",
			Targets:    []string{filepath.Join(cfgDir.Ideas, "note.md")},
			Status:     cfgDream.StatusImplemented,
			Action:     cfgDream.ActionArchive,
			Confidence: cfgDream.ConfidenceHigh,
		},
	})

	c := newCmd()
	if err := dispose.Accept(c, "shared-1", ""); err != nil {
		t.Fatalf("Accept(shared-1): %v", err)
	}
	if _, statErr := os.Stat(
		filepath.Join(root, cfgDir.Ideas, cfgDir.Done, "note.md"),
	); statErr != nil {
		t.Fatalf("Run2 archive action should have run: %v", statErr)
	}
	if !ledgerHasAction(
		t, dreamsDir, "shared-1",
		cfgDream.DecisionAccepted, cfgDream.ActionArchive,
	) {
		t.Fatal("ledger should record Run2 action (archive), not Run1 (keep)")
	}
}

// --- helpers ---

func newCapturedCmd() (*cobra.Command, *bytes.Buffer) {
	buf := &bytes.Buffer{}
	c := &cobra.Command{}
	c.SetOut(buf)
	c.SetErr(buf)
	return c, buf
}

func newCmd() *cobra.Command {
	c, _ := newCapturedCmd()
	return c
}

func ledgerHas(
	t *testing.T, dreamsDir, id string, decision cfgDream.Decision,
) bool {
	t.Helper()
	entries, readErr := engine.ReadLedger(dreamsDir)
	if readErr != nil {
		t.Fatalf("read ledger: %v", readErr)
	}
	for _, e := range entries {
		if e.ProposalID == id && e.Decision == decision {
			return true
		}
	}
	return false
}

func ledgerHasAction(
	t *testing.T, dreamsDir, id string,
	decision cfgDream.Decision, action cfgDream.ProposalAction,
) bool {
	t.Helper()
	entries, readErr := engine.ReadLedger(dreamsDir)
	if readErr != nil {
		t.Fatalf("read ledger: %v", readErr)
	}
	for _, e := range entries {
		if e.ProposalID == id &&
			e.Decision == decision && e.Action == action {
			return true
		}
	}
	return false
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
	// Never reach for the GPG agent from a test (pinentry hijacks the
	// terminal and hangs the run); local config wins over global.
	run("config", "commit.gpgsign", "false")
	run("config", "tag.gpgsign", "false")
	mustWrite(t, filepath.Join(root, ".gitignore"), "dreams/\nideas/\n")
	run("add", ".gitignore")
	run("commit", "-q", "-m", "init")
}
