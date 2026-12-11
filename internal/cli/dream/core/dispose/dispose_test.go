//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package dispose_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	"github.com/ActiveMemory/ctx/internal/cli/dream"
	"github.com/ActiveMemory/ctx/internal/cli/dream/core/dispose"
	cfgCtx "github.com/ActiveMemory/ctx/internal/config/ctx"
	cfgDir "github.com/ActiveMemory/ctx/internal/config/dir"
	cfgDream "github.com/ActiveMemory/ctx/internal/config/dream"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	cfgEntry "github.com/ActiveMemory/ctx/internal/config/entry"
	cFlag "github.com/ActiveMemory/ctx/internal/config/flag"
	cfgSan "github.com/ActiveMemory/ctx/internal/config/sanitize"
	cfgTrace "github.com/ActiveMemory/ctx/internal/config/trace"
	engine "github.com/ActiveMemory/ctx/internal/dream"
	errAdd "github.com/ActiveMemory/ctx/internal/err/add"
	errCli "github.com/ActiveMemory/ctx/internal/err/cli"
	errDream "github.com/ActiveMemory/ctx/internal/err/dream"
	logWarn "github.com/ActiveMemory/ctx/internal/log/warn"
	"github.com/ActiveMemory/ctx/internal/rc"
	"github.com/ActiveMemory/ctx/internal/trace"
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

// writeRun writes proposals into dreams/<stamp>/proposals.json and
// creates each target they name that does not exist yet, so the
// proposals stay live.
func writeRun(
	t *testing.T, dreamsDir, stamp string, proposals []engine.Proposal,
) {
	t.Helper()
	for _, p := range proposals {
		for _, target := range p.Targets {
			path := filepath.Join(filepath.Dir(dreamsDir), target)
			if _, statErr := os.Stat(path); os.IsNotExist(statErr) {
				mustWrite(t, path, "{}")
			}
		}
	}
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
			Evidence:   "test evidence",
			Confidence: cfgDream.ConfidenceHigh,
		},
	})

	c := newCmd()
	if err := dispose.Accept(c, "d-1", dispose.Options{}); err != nil {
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
			Evidence:   "test evidence",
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
			Evidence:   "test evidence",
			Confidence: cfgDream.ConfidenceMed,
		},
	})

	c := newCmd()
	if err := dispose.Amend(
		c, "d-3", cfgDream.ActionKeep, dispose.Options{},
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
	if err := dispose.Accept(c, "ghost", dispose.Options{}); err == nil {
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
			Evidence:   "test evidence",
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
				Evidence:   "test evidence",
				Confidence: cfgDream.ConfidenceHigh,
			},
		})
		writeRun(t, dreamsDir, run2, newerOnly)

		c := newCmd()
		if err := dispose.Accept(c, "old-acc", dispose.Options{}); err != nil {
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
				Evidence:   "test evidence",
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
				Evidence:   "test evidence",
				Confidence: cfgDream.ConfidenceMed,
			},
		})
		writeRun(t, dreamsDir, run2, newerOnly)

		c := newCmd()
		if err := dispose.Amend(
			c, "old-amd", cfgDream.ActionKeep, dispose.Options{Note: "defer"},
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
		err := dispose.Accept(c, "missing-id", dispose.Options{})
		if err == nil {
			t.Fatal("Accept with no runs must error")
		}
		want := errDream.ProposalNotFound("missing-id", dreamsDir).Error()
		if err.Error() != want {
			t.Fatalf("Accept error = %q, want %q", err.Error(), want)
		}
	})
}

// TestAcceptEpisodePromoteLearningFromOlderRun verifies a bare accept
// of a generative episode proposal from Run1 is refused with
// CompletionRequired: nothing is recorded, the proposal stays pending,
// and no file changes.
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

	epID := engine.ProposalPatternID("git-fetch-tls")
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
			Evidence:   "test evidence",
			Confidence: cfgDream.ConfidenceMed,
		},
	})

	err := dispose.Accept(newCmd(), epID, dispose.Options{Note: "record trap"})
	want := errDream.CompletionRequired(
		epID, cfgDream.ActionPromoteLearning,
	).Error()
	if err == nil || err.Error() != want {
		t.Fatalf("Accept(episode promote-learning) = %v, want %q", err, want)
	}
	assertLedgerCount(t, dreamsDir, epID, 0)
	assertPending(t, root, dreamsDir, epID)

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
		filepath.Join(root, cfgDir.Context, cfgCtx.Learning),
	); !os.IsNotExist(statErr) {
		t.Fatalf("bare accept must not write LEARNINGS.md: %v", statErr)
	}
}

// TestAcceptPromoteLearningDraft completes an accepted promote-learning
// proposal from a JSON draft: the dry run prints the sanitized entry
// and changes nothing; the real run writes LEARNINGS.md with the
// project path and the token masked, then records the decision.
func TestAcceptPromoteLearningDraft(t *testing.T) {
	p := episodeProposal(cfgDream.ActionPromoteLearning)
	root, dreamsDir := setupPromoteProject(t, p)
	learnings := filepath.Join(root, cfgDir.Context, cfgCtx.Learning)
	draft := writeDraft(t, root, p.ID, learningDraft(root))
	wantText := []string{
		draftTitle,
		cfgDream.TokenProjectRoot + "/scripts",
		cfgDream.TokenRedacted,
	}

	c, buf := newCapturedCmd()
	if err := dispose.Accept(c, p.ID, dispose.Options{
		JSONFile: draft, DryRun: true,
	}); err != nil {
		t.Fatalf("Accept --dry-run: %v", err)
	}
	preview := fmt.Sprintf(
		desc.Text(text.DescKeyWriteDreamPreview), p.ID, cfgCtx.Learning,
	)
	assertHasAll(t, buf.String(), append(wantText, preview)...)
	assertFileBody(t, learnings, learningsSeed)
	assertLedgerCount(t, dreamsDir, p.ID, 0)
	if refs := pendingRefs(t, root); len(refs) != 0 {
		t.Fatalf("dry run recorded trace refs %v", refs)
	}

	c, buf = newCapturedCmd()
	if err := dispose.Accept(c, p.ID, dispose.Options{
		JSONFile: draft, Note: "confirmed",
	}); err != nil {
		t.Fatalf("Accept --json-file: %v", err)
	}
	got := readFile(t, learnings)
	assertHasAll(t, got, wantText...)
	for _, leak := range []string{root, draftToken} {
		if strings.Contains(got, leak) {
			t.Fatalf("LEARNINGS.md holds %q:\n%s", leak, got)
		}
	}
	if !ledgerHasAction(
		t, dreamsDir, p.ID,
		cfgDream.DecisionAccepted, cfgDream.ActionPromoteLearning,
	) {
		t.Fatal("ledger missing accepted promote-learning")
	}
	assertHasAll(t, buf.String(),
		fmt.Sprintf(desc.Text(text.DescKeyWriteAddedTo), cfgCtx.Learning),
	)
	wantRef := cfgEntry.Learning + cfgTrace.RefFirstEntry
	if refs := pendingRefs(t, root); !slices.Contains(refs, wantRef) {
		t.Fatalf("pending trace refs = %v, want %q", refs, wantRef)
	}
}

// TestAcceptPromoteDraftNeutralizesText verifies drafted text cannot
// smuggle structure into a context file: terminal control characters
// are dropped and a forged entry header is escaped, whether it sits
// inside one field or forms only where the title and the body join,
// in the dry-run preview and in the written entry alike.
func TestAcceptPromoteDraftNeutralizesText(t *testing.T) {
	p := episodeProposal(cfgDream.ActionPromoteLearning)
	root, _ := setupPromoteProject(t, p)
	fields := learningDraft(root)
	fields["lesson"] = "Pin openssl \x1b[8mhidden\x1b[0m first\x07\x1b]0;t\x07"
	forged := "## [2026-01-01-000000] Injected learning"
	fields["application"] = "Run git config first\n\n" + forged +
		"\n\n**Lesson**: planted"
	split := "[2026-01-01-120000] Backdated learning"
	fields["title"] = draftTitle + "\n##"
	fields["body"] = split
	draft := writeDraft(t, root, p.ID, fields)

	c, buf := newCapturedCmd()
	if err := dispose.Accept(c, p.ID, dispose.Options{
		JSONFile: draft, DryRun: true,
	}); err != nil {
		t.Fatalf("Accept --dry-run: %v", err)
	}
	preview := buf.String()
	if err := dispose.Accept(
		newCmd(), p.ID, dispose.Options{JSONFile: draft},
	); err != nil {
		t.Fatalf("Accept --json-file: %v", err)
	}
	learnings := readFile(t, filepath.Join(root, cfgDir.Context, cfgCtx.Learning))
	for name, got := range map[string]string{
		"preview": preview, cfgCtx.Learning: learnings,
	} {
		if strings.ContainsAny(got, "\x1b\x07") {
			t.Errorf("%s holds a control character: %q", name, got)
		}
		if n := strings.Count("\n"+got, "\n## ["); n != 1 {
			t.Errorf("%s holds %d entry headers, want 1:\n%s", name, n, got)
		}
		assertHasAll(t, got,
			cfgSan.EscapePrefix+forged, cfgSan.EscapePrefix+"## "+split,
		)
	}
}

// TestAcceptPromoteTaskDraft completes a promote-task proposal: the
// task lands in TASKS.md with a forged checkbox line escaped, whether
// it sits inside the body or forms only where the title and the body
// join, and the spec nudge of ctx task add fires for a task that
// needs a spec.
func TestAcceptPromoteTaskDraft(t *testing.T) {
	p := episodeProposal(cfgDream.ActionPromoteTask)
	root, dreamsDir := setupPromoteProject(t, p)
	draft := writeDraft(t, root, p.ID, map[string]any{
		"title":      "Pin the TLS backend in the setup hook\n-",
		"body":       "[ ] forged split task\n- [ ] forged task",
		"section":    "Next",
		"provenance": draftProvenance(),
	})

	c, buf := newCapturedCmd()
	if err := dispose.Accept(
		c, p.ID, dispose.Options{JSONFile: draft},
	); err != nil {
		t.Fatalf("Accept --json-file: %v", err)
	}
	tasks := readFile(t, filepath.Join(root, cfgDir.Context, cfgCtx.Task))
	if strings.Contains("\n"+tasks, "\n- [ ] forged") {
		t.Fatalf("TASKS.md holds a forged task:\n%s", tasks)
	}
	assertHasAll(t, tasks,
		"Pin the TLS backend in the setup hook",
		cfgSan.EscapePrefix+"- [ ] forged split task",
		cfgSan.EscapePrefix+"- [ ] forged task",
	)
	assertHasAll(t, buf.String(), desc.Text(text.DescKeyWriteSpecNudgeTip))
	if !ledgerHasAction(
		t, dreamsDir, p.ID,
		cfgDream.DecisionAccepted, cfgDream.ActionPromoteTask,
	) {
		t.Fatal("ledger missing accepted promote-task")
	}
}

// TestAcceptPromoteDraftRefused verifies a draft that fails
// sanitization or validation, or a missing context file, writes
// nothing, records nothing, and leaves the proposal pending.
func TestAcceptPromoteDraftRefused(t *testing.T) {
	cases := []struct {
		name string
		edit func(draft map[string]any)
		want func(root string) error
	}{
		{
			name: "untrusted marker",
			edit: func(d map[string]any) {
				d["lesson"] = "copied " + cfgDream.UntrustedCloseMarker
			},
			want: func(string) error {
				return errDream.DraftMarker(cfgDream.UntrustedCloseMarker)
			},
		},
		{
			name: "missing lesson",
			edit: func(d map[string]any) { delete(d, "lesson") },
			want: func(string) error { return errCli.FlagEmpty(cFlag.Lesson) },
		},
		{
			name: "placeholder application",
			edit: func(d map[string]any) { d["application"] = "TBD" },
			want: func(string) error {
				return errCli.FlagPlaceholder(cFlag.Application, "TBD")
			},
		},
		{
			name: "themes section",
			edit: func(d map[string]any) { d["section"] = "Themes" },
			want: func(string) error { return errDream.DraftThemes("Themes") },
		},
		{
			name: "missing context file",
			edit: func(map[string]any) {},
			want: func(root string) error {
				path := filepath.Join(root, cfgDir.Context, cfgCtx.Learning)
				if err := os.Remove(path); err != nil {
					t.Fatalf("remove %s: %v", path, err)
				}
				ctxDir, ctxErr := rc.ContextDir()
				if ctxErr != nil {
					t.Fatalf("ContextDir: %v", ctxErr)
				}
				return errAdd.FileNotFound(
					filepath.Join(ctxDir, cfgCtx.Learning),
				)
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := episodeProposal(cfgDream.ActionPromoteLearning)
			root, dreamsDir := setupPromoteProject(t, p)
			fields := learningDraft(root)
			tc.edit(fields)
			draft := writeDraft(t, root, p.ID, fields)
			want := tc.want(root).Error()

			err := dispose.Accept(
				newCmd(), p.ID, dispose.Options{JSONFile: draft},
			)
			if err == nil || err.Error() != want {
				t.Fatalf("Accept = %v, want %q", err, want)
			}
			assertLedgerCount(t, dreamsDir, p.ID, 0)
			assertPending(t, root, dreamsDir, p.ID)
			learnings := filepath.Join(root, cfgDir.Context, cfgCtx.Learning)
			if _, statErr := os.Stat(learnings); statErr == nil {
				assertFileBody(t, learnings, learningsSeed)
			}
		})
	}
}

// TestAcceptPromoteDraftUnknownKey verifies a draft with a misspelled
// key fails with the add command's JSON decode error.
func TestAcceptPromoteDraftUnknownKey(t *testing.T) {
	p := episodeProposal(cfgDream.ActionPromoteLearning)
	root, dreamsDir := setupPromoteProject(t, p)
	fields := learningDraft(root)
	fields["lessons"] = fields["lesson"]
	draft := writeDraft(t, root, p.ID, fields)

	err := dispose.Accept(newCmd(), p.ID, dispose.Options{JSONFile: draft})
	if err == nil ||
		!strings.Contains(err.Error(), draft) ||
		!strings.Contains(err.Error(), `"lessons"`) {
		t.Fatalf("Accept = %v, want a decode error naming lessons", err)
	}
	assertLedgerCount(t, dreamsDir, p.ID, 0)
}

// TestAcceptPromoteLedgerFailureAfterWrite verifies a ledger append
// that fails after the entry is written: the error names the written
// file and the amend that closes the proposal, and that amend records
// the decision without adding the entry again.
func TestAcceptPromoteLedgerFailureAfterWrite(t *testing.T) {
	p := episodeProposal(cfgDream.ActionPromoteLearning)
	root, dreamsDir := setupPromoteProject(t, p)
	draft := writeDraft(t, root, p.ID, learningDraft(root))
	learnings := filepath.Join(root, cfgDir.Context, cfgCtx.Learning)
	// A dangling link reads as a missing ledger, but an append through
	// it fails: the directory of its target does not exist.
	ledger := filepath.Join(dreamsDir, cfgDream.FileLedger)
	missing := filepath.Join(t.TempDir(), "missing", cfgDream.FileLedger)
	if err := os.Symlink(missing, ledger); err != nil {
		t.Skipf("symlink unsupported: %v", err)
	}

	err := dispose.Accept(newCmd(), p.ID, dispose.Options{JSONFile: draft})
	const cause = "<cause>"
	want := strings.Split(errDream.LedgerAfterWrite(
		cfgCtx.Learning, p.ID, errors.New(cause),
	).Error(), cause)
	if err == nil || !strings.HasPrefix(err.Error(), want[0]) ||
		!strings.HasSuffix(err.Error(), want[1]) {
		t.Fatalf("Accept = %v, want it around %q", err, want)
	}
	if n := strings.Count(readFile(t, learnings), draftTitle); n != 1 {
		t.Fatalf("LEARNINGS.md holds the entry %d times, want 1", n)
	}

	if rmErr := os.Remove(ledger); rmErr != nil {
		t.Fatalf("remove ledger link: %v", rmErr)
	}
	if amendErr := dispose.Amend(
		newCmd(), p.ID, cfgDream.ActionKeep, dispose.Options{},
	); amendErr != nil {
		t.Fatalf("Amend --action keep: %v", amendErr)
	}
	if !ledgerHasAction(
		t, dreamsDir, p.ID, cfgDream.DecisionAmended, cfgDream.ActionKeep,
	) {
		t.Fatal("ledger missing amended keep")
	}
	if n := strings.Count(readFile(t, learnings), draftTitle); n != 1 {
		t.Fatalf("amend rewrote LEARNINGS.md: entry %d times, want 1", n)
	}
}

// TestAcceptPromoteDraftNeedsHome verifies a draft is refused when the
// home directory the path rewrite needs cannot be resolved: nothing is
// written or recorded, and the proposal stays pending.
func TestAcceptPromoteDraftNeedsHome(t *testing.T) {
	p := episodeProposal(cfgDream.ActionPromoteLearning)
	root, dreamsDir := setupPromoteProject(t, p)
	draft := writeDraft(t, root, p.ID, learningDraft(root))
	t.Setenv("HOME", "")
	t.Setenv("USERPROFILE", "")
	_, homeErr := os.UserHomeDir()
	if homeErr == nil {
		t.Skip("home directory resolves without HOME or USERPROFILE")
	}

	err := dispose.Accept(newCmd(), p.ID, dispose.Options{JSONFile: draft})
	want := errDream.DraftHome(homeErr).Error()
	if err == nil || err.Error() != want {
		t.Fatalf("Accept = %v, want %q", err, want)
	}
	assertFileBody(t,
		filepath.Join(root, cfgDir.Context, cfgCtx.Learning), learningsSeed,
	)
	assertLedgerCount(t, dreamsDir, p.ID, 0)
	assertPending(t, root, dreamsDir, p.ID)
}

// TestAmendToPromoteDecisionDraft amends a keep proposal to
// promote-decision with a draft: DECISIONS.md gains the entry and the
// ledger records the amendment.
func TestAmendToPromoteDecisionDraft(t *testing.T) {
	p := ideaProposal("keep-1", cfgDream.ActionKeep)
	root, dreamsDir := setupPromoteProject(t, p)
	draft := writeDraft(t, root, p.ID, map[string]any{
		"title":       "Keep dream runs on the local machine",
		"context":     "Dream runs read session traces",
		"rationale":   "Traces hold private transcript text",
		"consequence": "The dream notebook stays gitignored",
		"provenance":  draftProvenance(),
	})

	c, buf := newCapturedCmd()
	if err := dispose.Amend(
		c, p.ID, cfgDream.ActionPromoteDecision,
		dispose.Options{JSONFile: draft},
	); err != nil {
		t.Fatalf("Amend --json-file: %v", err)
	}
	assertHasAll(t,
		readFile(t, filepath.Join(root, cfgDir.Context, cfgCtx.Decision)),
		"Keep dream runs on the local machine",
		"Traces hold private transcript text",
	)
	if !ledgerHasAction(
		t, dreamsDir, p.ID,
		cfgDream.DecisionAmended, cfgDream.ActionPromoteDecision,
	) {
		t.Fatal("ledger missing amended promote-decision")
	}
	assertHasAll(t, buf.String(),
		fmt.Sprintf(desc.Text(text.DescKeyWriteAddedTo), cfgCtx.Decision),
	)
	wantRef := cfgEntry.Decision + cfgTrace.RefFirstEntry
	if refs := pendingRefs(t, root); !slices.Contains(refs, wantRef) {
		t.Fatalf("pending trace refs = %v, want %q", refs, wantRef)
	}
}

// TestAcceptPromoteArtifact completes a promote proposal with the
// finished spec: a clean spec is recorded; a spec that still holds the
// absolute project root is refused and nothing is recorded.
func TestAcceptPromoteArtifact(t *testing.T) {
	spec := filepath.Join(cfgDir.Specs, "tls.md")

	t.Run("clean spec recorded", func(t *testing.T) {
		p := ideaProposal("spec-1", cfgDream.ActionPromote)
		root, dreamsDir := setupPromoteProject(t, p)
		mustWrite(t, filepath.Join(root, spec), "# TLS\n\nPin openssl.\n")

		if err := dispose.Accept(
			newCmd(), p.ID, dispose.Options{File: spec},
		); err != nil {
			t.Fatalf("Accept --file: %v", err)
		}
		if !ledgerHasAction(
			t, dreamsDir, p.ID,
			cfgDream.DecisionAccepted, cfgDream.ActionPromote,
		) {
			t.Fatal("ledger missing accepted promote")
		}
	})

	t.Run("spec with the project root refused", func(t *testing.T) {
		p := ideaProposal("spec-2", cfgDream.ActionPromote)
		root, dreamsDir := setupPromoteProject(t, p)
		mustWrite(t, filepath.Join(root, spec),
			"# TLS\n\nSee "+filepath.Join(root, "scripts")+".\n",
		)

		err := dispose.Accept(newCmd(), p.ID, dispose.Options{File: spec})
		want := errDream.ArtifactUnsanitized(spec).Error()
		if err == nil || err.Error() != want {
			t.Fatalf("Accept = %v, want %q", err, want)
		}
		assertLedgerCount(t, dreamsDir, p.ID, 0)
		assertPending(t, root, dreamsDir, p.ID)
	})
}

// TestDisposeCompletionFlagsMustFitAction verifies completion flags
// that do not fit the action are refused before anything runs: the
// idea is not archived and nothing is recorded.
func TestDisposeCompletionFlagsMustFitAction(t *testing.T) {
	cases := []struct {
		name   string
		action cfgDream.ProposalAction
		opts   dispose.Options
	}{
		{
			"json-file on archive", cfgDream.ActionArchive,
			dispose.Options{JSONFile: "draft.json"},
		},
		{
			"json-file on keep", cfgDream.ActionKeep,
			dispose.Options{JSONFile: "draft.json"},
		},
		{
			"file on archive", cfgDream.ActionArchive,
			dispose.Options{File: "specs/tls.md"},
		},
		{
			"json-file on promote", cfgDream.ActionPromote,
			dispose.Options{JSONFile: "draft.json"},
		},
		{
			"file on promote-learning", cfgDream.ActionPromoteLearning,
			dispose.Options{File: "specs/tls.md"},
		},
		{
			"dry-run alone", cfgDream.ActionPromoteLearning,
			dispose.Options{DryRun: true},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := ideaProposal("fit-1", tc.action)
			root, dreamsDir := setupPromoteProject(t, p)

			err := dispose.Accept(newCmd(), p.ID, tc.opts)
			want := errDream.DraftAction(p.ID, tc.action).Error()
			if err == nil || err.Error() != want {
				t.Fatalf("Accept = %v, want %q", err, want)
			}
			assertLedgerCount(t, dreamsDir, p.ID, 0)
			assertFileBody(
				t, filepath.Join(root, cfgDir.Ideas, "note.md"), "idea\n",
			)
		})
	}
}

// TestDreamCmdBindsCompletionFlags drives ctx dream accept and amend
// through cobra: accept --json-file --dry-run prints the preview and
// records nothing, and amend --action promote --file records the spec.
func TestDreamCmdBindsCompletionFlags(t *testing.T) {
	t.Run("accept json-file dry-run", func(t *testing.T) {
		p := episodeProposal(cfgDream.ActionPromoteLearning)
		root, dreamsDir := setupPromoteProject(t, p)
		draft := writeDraft(t, root, p.ID, learningDraft(root))

		out, err := runDream(
			"accept", p.ID,
			cFlag.PrefixLong+cFlag.JSONFile, draft,
			cFlag.PrefixLong+cFlag.DryRun,
		)
		if err != nil {
			t.Fatalf("ctx dream accept --json-file --dry-run: %v", err)
		}
		assertHasAll(t, out, fmt.Sprintf(
			desc.Text(text.DescKeyWriteDreamPreview), p.ID, cfgCtx.Learning,
		))
		assertLedgerCount(t, dreamsDir, p.ID, 0)
	})

	t.Run("amend action file", func(t *testing.T) {
		p := ideaProposal("spec-3", cfgDream.ActionKeep)
		root, dreamsDir := setupPromoteProject(t, p)
		spec := filepath.Join(cfgDir.Specs, "tls.md")
		mustWrite(t, filepath.Join(root, spec), "# TLS\n\nPin openssl.\n")

		if _, err := runDream(
			"amend", p.ID,
			cFlag.PrefixLong+cFlag.Action, cfgDream.ActionPromote,
			cFlag.PrefixLong+cFlag.File, spec,
		); err != nil {
			t.Fatalf("ctx dream amend --action promote --file: %v", err)
		}
		if !ledgerHasAction(
			t, dreamsDir, p.ID,
			cfgDream.DecisionAmended, cfgDream.ActionPromote,
		) {
			t.Fatal("ledger missing amended promote")
		}
	})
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

	epID := engine.ProposalPatternID("crlf-drift")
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
			Evidence:   "test evidence",
			Confidence: cfgDream.ConfidenceMed,
		},
	})

	c := newCmd()
	err := dispose.Amend(c, epID, cfgDream.ActionArchive, dispose.Options{})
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
			Evidence:   "test evidence",
			Confidence: cfgDream.ConfidenceLow,
		},
	})
	writeRun(t, dreamsDir, run2, []engine.Proposal{
		{
			ID:         "shared-1",
			Targets:    []string{filepath.Join(cfgDir.Ideas, "note.md")},
			Status:     cfgDream.StatusImplemented,
			Action:     cfgDream.ActionArchive,
			Evidence:   "test evidence",
			Confidence: cfgDream.ConfidenceHigh,
		},
	})

	c := newCmd()
	if err := dispose.Accept(c, "shared-1", dispose.Options{}); err != nil {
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

// TestDisposeRefusesDecidedID verifies a proposal ID the ledger already
// records is refused with AlreadyDecided and records nothing: on a
// second accept, a reject or an amend, after its run is gone, and for a
// later run's copy of a decided pattern. An undecided proposal in the
// same run still resolves, and an ideas proposal is refused only by its
// own ID.
func TestDisposeRefusesDecidedID(t *testing.T) {
	run1 := time.Date(2026, 12, 5, 1, 0, 0, 0, time.UTC).
		Format(cfgDream.RunTimeLayout)
	run2 := time.Date(2026, 12, 5, 2, 0, 0, 0, time.UTC).
		Format(cfgDream.RunTimeLayout)
	note := filepath.Join(cfgDir.Ideas, "note.md")
	idea := func(id, target string) engine.Proposal {
		return engine.Proposal{
			ID:         id,
			Targets:    []string{target},
			Status:     cfgDream.StatusMeritorious,
			Action:     cfgDream.ActionKeep,
			Evidence:   "still relevant",
			Confidence: cfgDream.ConfidenceMed,
		}
	}

	t.Run("decided id refused, sibling resolves", func(t *testing.T) {
		_, dreamsDir := setupEmptyProject(t)
		writeRun(t, dreamsDir, run1, []engine.Proposal{
			idea("dec-1", note),
			idea("und-1", filepath.Join(cfgDir.Ideas, "other.md")),
		})
		if err := dispose.Accept(newCmd(), "dec-1", dispose.Options{}); err != nil {
			t.Fatalf("Accept(dec-1): %v", err)
		}
		assertAlreadyDecided(t, "dec-1",
			dispose.Accept(newCmd(), "dec-1", dispose.Options{}),
			dispose.Reject(newCmd(), "dec-1", ""),
			dispose.Amend(
				newCmd(), "dec-1", cfgDream.ActionArchive, dispose.Options{},
			),
		)
		if err := dispose.Accept(newCmd(), "und-1", dispose.Options{}); err != nil {
			t.Fatalf("Accept(und-1) beside a decided proposal: %v", err)
		}
		assertLedgerCount(t, dreamsDir, "dec-1", 1)
	})

	t.Run("decided id refused after its run is gone", func(t *testing.T) {
		_, dreamsDir := setupEmptyProject(t)
		writeRun(t, dreamsDir, run1, []engine.Proposal{idea("gone-1", note)})
		if err := dispose.Accept(newCmd(), "gone-1", dispose.Options{}); err != nil {
			t.Fatalf("Accept(gone-1): %v", err)
		}
		if err := os.RemoveAll(filepath.Join(dreamsDir, run1)); err != nil {
			t.Fatalf("remove run: %v", err)
		}
		assertAlreadyDecided(t, "gone-1",
			dispose.Reject(newCmd(), "gone-1", ""),
		)
	})

	t.Run("later copy of a decided pattern refused", func(t *testing.T) {
		_, dreamsDir := setupEmptyProject(t)
		epID := engine.ProposalPatternID("crlf-drift")
		episode := func(sessions ...string) engine.Proposal {
			targets := make([]string, len(sessions))
			for i, s := range sessions {
				targets[i] = "dreams/episodes/" + s + ".json"
			}
			return engine.Proposal{
				ID:         epID,
				Targets:    targets,
				Status:     cfgDream.StatusRecurringTrap,
				Action:     cfgDream.ActionPromoteConvention,
				Evidence:   "LF drift in each session",
				Confidence: cfgDream.ConfidenceHigh,
				PatternKey: "crlf-drift",
			}
		}
		writeRun(t, dreamsDir, run1, []engine.Proposal{episode("s1", "s2")})
		if err := dispose.Amend(
			newCmd(), epID, cfgDream.ActionKeep, dispose.Options{},
		); err != nil {
			t.Fatalf("Amend(first copy): %v", err)
		}
		writeRun(t, dreamsDir, run2, []engine.Proposal{
			episode("s1", "s2", "s3"),
		})
		assertAlreadyDecided(t, epID,
			dispose.Accept(newCmd(), epID, dispose.Options{}),
		)
		assertLedgerCount(t, dreamsDir, epID, 1)
	})

	t.Run("ideas proposal decided only by its own id", func(t *testing.T) {
		_, dreamsDir := setupEmptyProject(t)
		writeRun(t, dreamsDir, run1, []engine.Proposal{idea("idea-v1", note)})
		if err := dispose.Reject(newCmd(), "idea-v1", "not yet"); err != nil {
			t.Fatalf("Reject(idea-v1): %v", err)
		}
		writeRun(t, dreamsDir, run2, []engine.Proposal{idea("idea-v2", note)})
		if err := dispose.Accept(newCmd(), "idea-v2", dispose.Options{}); err != nil {
			t.Fatalf("Accept(idea-v2) on the same target: %v", err)
		}
		if !ledgerHas(t, dreamsDir, "idea-v2", cfgDream.DecisionAccepted) {
			t.Fatal("ledger missing accepted idea-v2")
		}
	})
}

// TestAcceptBesideUnreadableRun accepts a proposal from an older run
// while a newer run's proposals.json is corrupt, and warns with that
// run's path. Not parallel: the warning sink is process-global.
func TestAcceptBesideUnreadableRun(t *testing.T) {
	_, dreamsDir := setupEmptyProject(t)
	run1 := time.Date(2026, 12, 5, 1, 0, 0, 0, time.UTC).
		Format(cfgDream.RunTimeLayout)
	run2 := time.Date(2026, 12, 5, 2, 0, 0, 0, time.UTC).
		Format(cfgDream.RunTimeLayout)
	writeRun(t, dreamsDir, run1, []engine.Proposal{{
		ID:         "ok-1",
		Targets:    []string{filepath.Join(cfgDir.Ideas, "note.md")},
		Status:     cfgDream.StatusMeritorious,
		Action:     cfgDream.ActionKeep,
		Evidence:   "still relevant",
		Confidence: cfgDream.ConfidenceMed,
	}})
	corrupt := filepath.Join(dreamsDir, run2)
	mustWrite(t, filepath.Join(corrupt, cfgDream.FileProposals), "{not json")
	var warned bytes.Buffer
	defer logWarn.SetSink(&warned)()

	if err := dispose.Accept(newCmd(), "ok-1", dispose.Options{}); err != nil {
		t.Fatalf("Accept beside a corrupt run: %v", err)
	}
	if !ledgerHas(t, dreamsDir, "ok-1", cfgDream.DecisionAccepted) {
		t.Fatal("ledger missing accepted ok-1")
	}
	if !strings.Contains(warned.String(), corrupt) {
		t.Fatalf("warning %q does not name %s", warned.String(), corrupt)
	}
}

// --- helpers ---

const (
	learningsSeed = "# Learnings\n"
	decisionsSeed = "# Decisions\n"
	draftTitle    = "Pin the git TLS backend on Windows"
	draftToken    = "ghp_abcdefghijklmnop1234"
)

// setupPromoteProject builds a project whose newest run holds p, seeds
// the context files of an initialized project (CONSTITUTION.md,
// TASKS.md, DECISIONS.md, LEARNINGS.md), and points the home directory
// at an empty temp dir.
func setupPromoteProject(
	t *testing.T, p engine.Proposal,
) (root, dreamsDir string) {
	t.Helper()
	root, dreamsDir = setupProject(t, []engine.Proposal{p})
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	ctxDir := filepath.Join(root, cfgDir.Context)
	mustWrite(t, filepath.Join(ctxDir, cfgCtx.Constitution), "# Constitution\n")
	mustWrite(t, filepath.Join(ctxDir, cfgCtx.Task), "# Tasks\n")
	mustWrite(t, filepath.Join(ctxDir, cfgCtx.Learning), learningsSeed)
	mustWrite(t, filepath.Join(ctxDir, cfgCtx.Decision), decisionsSeed)
	return root, dreamsDir
}

// pendingRefs returns the trace refs pending for the next commit in
// the project at root.
func pendingRefs(t *testing.T, root string) []string {
	t.Helper()
	entries, readErr := trace.ReadPending(
		filepath.Join(root, cfgDir.Context, cfgDir.State),
	)
	if readErr != nil {
		t.Fatalf("read pending trace refs: %v", readErr)
	}
	refs := make([]string, 0, len(entries))
	for _, e := range entries {
		refs = append(refs, e.Ref)
	}
	return refs
}

// episodeProposal returns a recurring-trap proposal over two episode
// digests that recommends action.
func episodeProposal(action cfgDream.ProposalAction) engine.Proposal {
	key := "git-fetch-tls"
	return engine.Proposal{
		ID: engine.ProposalPatternID(key),
		Targets: []string{
			"dreams/episodes/s1.json", "dreams/episodes/s2.json",
		},
		Status:     cfgDream.StatusRecurringTrap,
		Action:     action,
		Evidence:   "s1 turn 6, s2 turn 4",
		Confidence: cfgDream.ConfidenceHigh,
		PatternKey: key,
	}
}

// ideaProposal returns a proposal on ideas/note.md that recommends
// action.
func ideaProposal(id string, action cfgDream.ProposalAction) engine.Proposal {
	return engine.Proposal{
		ID:         id,
		Targets:    []string{filepath.Join(cfgDir.Ideas, "note.md")},
		Status:     cfgDream.StatusMeritorious,
		Action:     action,
		Evidence:   "still relevant",
		Confidence: cfgDream.ConfidenceMed,
	}
}

// learningDraft returns learning draft fields whose context holds the
// absolute project root and whose lesson holds a GitHub token.
func learningDraft(root string) map[string]any {
	return map[string]any{
		"title": draftTitle,
		"context": "git fetch under " + filepath.Join(root, "scripts") +
			" failed with schannel",
		"lesson":      "Pin http.sslBackend=openssl, not " + draftToken,
		"application": "Run git config http.sslBackend openssl first",
		"provenance":  draftProvenance(),
	}
}

// draftProvenance returns the provenance envelope a draft carries.
func draftProvenance() map[string]string {
	return map[string]string{
		"session_id": "s1", "branch": "main", "commit": "abc1234",
	}
}

// writeDraft writes fields as a JSON draft under dreams/drafts/ and
// returns its path relative to the project root, the cwd.
func writeDraft(
	t *testing.T, root, id string, fields map[string]any,
) string {
	t.Helper()
	data, marshalErr := json.Marshal(fields)
	if marshalErr != nil {
		t.Fatalf("marshal draft: %v", marshalErr)
	}
	rel := filepath.Join(cfgDir.Dreams, cfgDream.DirDrafts, id+".json")
	mustWrite(t, filepath.Join(root, rel), string(data))
	return rel
}

// assertPending fails unless the proposal with id is still pending.
func assertPending(t *testing.T, root, dreamsDir, id string) {
	t.Helper()
	ledger, readErr := engine.ReadLedger(dreamsDir)
	if readErr != nil {
		t.Fatalf("read ledger: %v", readErr)
	}
	pending, pendErr := engine.PendingAcrossRuns(root, dreamsDir, ledger)
	if pendErr != nil {
		t.Fatalf("PendingAcrossRuns: %v", pendErr)
	}
	for _, p := range pending {
		if p.ID == id {
			return
		}
	}
	t.Fatalf("proposal %s is no longer pending: %+v", id, pending)
}

// assertHasAll fails unless got holds every want.
func assertHasAll(t *testing.T, got string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(got, w) {
			t.Fatalf("missing %q in:\n%s", w, got)
		}
	}
}

// assertFileBody fails unless the file at path holds exactly want.
func assertFileBody(t *testing.T, path, want string) {
	t.Helper()
	if got := readFile(t, path); got != want {
		t.Fatalf("%s = %q, want %q", path, got, want)
	}
}

// readFile returns the content of path.
func readFile(t *testing.T, path string) string {
	t.Helper()
	data, readErr := os.ReadFile(path)
	if readErr != nil {
		t.Fatalf("read %s: %v", path, readErr)
	}
	return string(data)
}

// assertAlreadyDecided fails unless every err is AlreadyDecided for id.
func assertAlreadyDecided(t *testing.T, id string, errs ...error) {
	t.Helper()
	want := errDream.AlreadyDecided(id).Error()
	for i, err := range errs {
		if err == nil || err.Error() != want {
			t.Errorf("call %d: error = %v, want %q", i, err, want)
		}
	}
}

// assertLedgerCount fails unless the ledger holds n entries for id.
func assertLedgerCount(t *testing.T, dreamsDir, id string, n int) {
	t.Helper()
	entries, readErr := engine.ReadLedger(dreamsDir)
	if readErr != nil {
		t.Fatalf("read ledger: %v", readErr)
	}
	got := 0
	for _, e := range entries {
		if e.ProposalID == id {
			got++
		}
	}
	if got != n {
		t.Fatalf("ledger holds %d entries for %s, want %d", got, id, n)
	}
}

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

// runDream executes ctx dream with args and returns its output.
func runDream(args ...string) (string, error) {
	c := dream.Cmd()
	buf := &bytes.Buffer{}
	c.SetOut(buf)
	c.SetErr(buf)
	c.SetArgs(args)
	err := c.Execute()
	return buf.String(), err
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
