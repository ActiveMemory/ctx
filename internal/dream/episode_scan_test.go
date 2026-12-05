//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package dream_test

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/ActiveMemory/ctx/internal/config/claude"
	cfgDir "github.com/ActiveMemory/ctx/internal/config/dir"
	cfgDream "github.com/ActiveMemory/ctx/internal/config/dream"
	cfgFs "github.com/ActiveMemory/ctx/internal/config/fs"
	"github.com/ActiveMemory/ctx/internal/dream"
	"github.com/ActiveMemory/ctx/internal/entity"
	errDream "github.com/ActiveMemory/ctx/internal/err/dream"
)

// isolateEpisodeEnv redirects every user-home and harness environment
// variable to a fresh temp directory so episode sync tests never touch
// host transcripts or home paths.
func isolateEpisodeEnv(t *testing.T) string {
	t.Helper()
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
	return home
}

// gitInitNoDreamsIgnore creates a git repo whose .gitignore omits
// dreams/ so the Leak guard refuses episode writes.
func gitInitNoDreamsIgnore(t *testing.T, root string) {
	t.Helper()
	run := func(args ...string) {
		cmd := exec.Command("git", args...) //nolint:gosec // test fixture
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("init")
	run("config", "user.email", "test@example.com")
	run("config", "user.name", "Test")
	run("config", "commit.gpgsign", "false")
	run("config", "tag.gpgsign", "false")
	gitignore := filepath.Join(root, ".gitignore")
	if wrErr := writeFixture(gitignore, "ideas/\n"); wrErr != nil {
		t.Fatalf("write .gitignore: %v", wrErr)
	}
	run("add", ".gitignore")
	run("commit", "-m", "init without dreams ignore")
}

// frictionSession builds an actionable session with a flag-change pivot
// chain, optionally backed by sourceFile.
func frictionSession(
	id, sourceFile, projectRoot, homeDir string,
	at time.Time,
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

// cleanSession builds a routine session containing only a boolean probe
// and a healthy one-step TDD loop (zero actionable friction signals).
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
			{Role: claude.RoleUser, Text: "Add helper and verify"},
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

// writeTimedFile creates a temp file with body and stamps its mtime.
func writeTimedFile(
	t *testing.T, path, body string, mtime time.Time,
) {
	t.Helper()
	if wrErr := writeFixture(path, body); wrErr != nil {
		t.Fatalf("write %s: %v", path, wrErr)
	}
	if chErr := os.Chtimes(path, mtime, mtime); chErr != nil {
		t.Fatalf("chtimes %s: %v", path, chErr)
	}
}

func TestScanAndSyncEpisodes(t *testing.T) {
	t.Run("quiet_window_live_session_skip", func(t *testing.T) {
		home := isolateEpisodeEnv(t)
		root, dreamsDir := fixtureRepo(t)
		transcriptDir := t.TempDir()

		now := time.Now().UTC()
		livePath := filepath.Join(transcriptDir, "live.jsonl")
		oldPath := filepath.Join(transcriptDir, "old.jsonl")
		writeTimedFile(t, livePath, `{"live":1}`+"\n", now.Add(-5*time.Minute))
		writeTimedFile(t, oldPath, `{"old":1}`+"\n", now.Add(-2*time.Hour))

		sessions := []*entity.Session{
			frictionSession("sess-live-file", livePath, root, home, now.Add(-5*time.Minute)),
			frictionSession("sess-old-file", oldPath, root, home, now.Add(-2*time.Hour)),
			frictionSession("sess-live-mem", "", root, home, now.Add(-5*time.Minute)),
			frictionSession("sess-old-mem", "", root, home, now.Add(-2*time.Hour)),
		}
		finder := func(string) ([]*entity.Session, error) {
			return sessions, nil
		}

		res, err := dream.ScanAndSyncEpisodes(
			root, dreamsDir, "", nil, 60*time.Minute, 50, 50, finder,
		)
		if err != nil {
			t.Fatalf("ScanAndSyncEpisodes: %v", err)
		}

		wantDelta := []string{
			"dreams/episodes/sess-old-file.json",
			"dreams/episodes/sess-old-mem.json",
		}
		if len(res.ActionableDelta) != len(wantDelta) {
			t.Fatalf(
				"ActionableDelta = %v, want %v",
				res.ActionableDelta, wantDelta,
			)
		}
		gotSet := make(map[string]bool, len(res.ActionableDelta))
		for _, p := range res.ActionableDelta {
			gotSet[p] = true
		}
		for _, want := range wantDelta {
			if !gotSet[want] {
				t.Errorf("missing expected delta %q in %v", want, res.ActionableDelta)
			}
		}
		if len(res.CleanStates) != 0 {
			t.Errorf("CleanStates = %+v, want empty", res.CleanStates)
		}
		if len(res.ProcessedStates) != 2 {
			t.Errorf("len(ProcessedStates) = %d, want 2", len(res.ProcessedStates))
		}
		for _, st := range res.ProcessedStates {
			if strings.Contains(st.Path, "live") {
				t.Errorf("live session leaked into ProcessedStates: %+v", st)
			}
		}

		epDir := filepath.Join(dreamsDir, cfgDream.DirEpisodes)
		for _, skipped := range []string{"sess-live-file.json", "sess-live-mem.json"} {
			if _, statErr := os.Stat(
				filepath.Join(epDir, skipped),
			); !os.IsNotExist(statErr) {
				t.Errorf("live session %s must not be written to disk", skipped)
			}
		}
	})

	t.Run("clean_session_state_tracking_without_empty_file", func(t *testing.T) {
		isolateEpisodeEnv(t)
		root, dreamsDir := fixtureRepo(t)
		transcriptDir := t.TempDir()

		oldTime := time.Now().UTC().Add(-3 * time.Hour)
		srcPath := filepath.Join(transcriptDir, "clean.jsonl")
		writeTimedFile(t, srcPath, `{"clean":true}`+"\n", oldTime)

		finder := func(string) ([]*entity.Session, error) {
			return []*entity.Session{
				cleanSession("sess-clean-01", srcPath, root, oldTime),
			}, nil
		}

		res1, err := dream.ScanAndSyncEpisodes(
			root, dreamsDir, "", nil, 60*time.Minute, 50, 50, finder,
		)
		if err != nil {
			t.Fatalf("first ScanAndSyncEpisodes: %v", err)
		}
		if len(res1.ActionableDelta) != 0 {
			t.Fatalf("ActionableDelta = %v, want empty", res1.ActionableDelta)
		}
		if len(res1.ProcessedStates) != 0 {
			t.Fatalf("ProcessedStates = %+v, want empty", res1.ProcessedStates)
		}
		if len(res1.CleanStates) != 1 {
			t.Fatalf("len(CleanStates) = %d, want 1", len(res1.CleanStates))
		}
		if res1.CleanStates[0].Path != "dreams/episodes/sess-clean-01.json" {
			t.Errorf("CleanStates[0].Path = %q", res1.CleanStates[0].Path)
		}
		if res1.CleanStates[0].Status != cfgDream.SourceActive {
			t.Errorf("CleanStates[0].Status = %q, want active", res1.CleanStates[0].Status)
		}
		epDir := filepath.Join(dreamsDir, cfgDream.DirEpisodes)
		if _, statErr := os.Stat(epDir); !os.IsNotExist(statErr) {
			entries, _ := os.ReadDir(epDir)
			t.Fatalf("expected 0 episode files for clean session, got %v", entries)
		}

		// Re-run with saved CleanStates as prior: skipped completely.
		res2, err := dream.ScanAndSyncEpisodes(
			root, dreamsDir, "", res1.CleanStates, 60*time.Minute, 50, 50, finder,
		)
		if err != nil {
			t.Fatalf("second ScanAndSyncEpisodes: %v", err)
		}
		if len(res2.CleanStates) != 0 ||
			len(res2.ActionableDelta) != 0 ||
			len(res2.ProcessedStates) != 0 {
			t.Fatalf("expected unchanged clean session to be skipped: %+v", res2)
		}
	})

	t.Run("actionable_digest_write_and_fingerprint_reentry", func(t *testing.T) {
		home := isolateEpisodeEnv(t)
		root, dreamsDir := fixtureRepo(t)
		transcriptDir := t.TempDir()

		t1 := time.Now().UTC().Add(-3 * time.Hour)
		srcPath := filepath.Join(transcriptDir, "act.jsonl")
		writeTimedFile(t, srcPath, `{"turn":1}`+"\n", t1)

		sess := frictionSession("sess-act-01", srcPath, root, home, t1)
		finder := func(string) ([]*entity.Session, error) {
			return []*entity.Session{sess}, nil
		}

		res1, err := dream.ScanAndSyncEpisodes(
			root, dreamsDir, "", nil, 60*time.Minute, 50, 50, finder,
		)
		if err != nil {
			t.Fatalf("first ScanAndSyncEpisodes: %v", err)
		}
		wantKey := "dreams/episodes/sess-act-01.json"
		if !reflect.DeepEqual(res1.ActionableDelta, []string{wantKey}) {
			t.Fatalf("ActionableDelta = %v, want [%s]", res1.ActionableDelta, wantKey)
		}
		if len(res1.ProcessedStates) != 1 || res1.ProcessedStates[0].Path != wantKey {
			t.Fatalf("ProcessedStates = %+v", res1.ProcessedStates)
		}
		if len(res1.LookbackPaths) != 0 {
			t.Fatalf("LookbackPaths should exclude delta items: %v", res1.LookbackPaths)
		}

		targetPath := filepath.Join(
			dreamsDir, cfgDream.DirEpisodes, "sess-act-01.json",
		)
		info, statErr := os.Stat(targetPath)
		if statErr != nil {
			t.Fatalf("stat written digest: %v", statErr)
		}
		if runtime.GOOS != "windows" && info.Mode().Perm() != cfgFs.PermSecret {
			t.Errorf(
				"digest perm = %o, want %o",
				info.Mode().Perm(), cfgFs.PermSecret,
			)
		}

		raw, readErr := os.ReadFile(targetPath)
		if readErr != nil {
			t.Fatalf("read digest: %v", readErr)
		}
		var digest dream.EpisodeDigest
		if unmarshalErr := json.Unmarshal(raw, &digest); unmarshalErr != nil {
			t.Fatalf("unmarshal digest: %v\nbody:\n%s", unmarshalErr, raw)
		}
		if digest.SchemaVersion != cfgDream.EpisodeSchemaVersion {
			t.Errorf("SchemaVersion = %d, want %d", digest.SchemaVersion, cfgDream.EpisodeSchemaVersion)
		}
		if digest.SessionID != "sess-act-01" {
			t.Errorf("SessionID = %q, want sess-act-01", digest.SessionID)
		}
		if len(digest.FrictionChains) != 1 {
			t.Errorf("len(FrictionChains) = %d, want 1", len(digest.FrictionChains))
		}
		if strings.Contains(string(raw), root) || strings.Contains(string(raw), home) {
			t.Errorf("digest leaked raw root or home path:\n%s", raw)
		}

		// Second pass with unchanged file: skipped from delta, returned in lookback.
		res2, err := dream.ScanAndSyncEpisodes(
			root, dreamsDir, "", res1.ProcessedStates, 60*time.Minute, 50, 50, finder,
		)
		if err != nil {
			t.Fatalf("second ScanAndSyncEpisodes: %v", err)
		}
		if len(res2.ActionableDelta) != 0 || len(res2.ProcessedStates) != 0 {
			t.Fatalf("unchanged session should be skipped: %+v", res2)
		}
		if !reflect.DeepEqual(res2.LookbackPaths, []string{wantKey}) {
			t.Fatalf("LookbackPaths = %v, want [%s]", res2.LookbackPaths, wantKey)
		}

		// Grow the source file with a newer mtime (still outside quiet window).
		t2 := time.Now().UTC().Add(-90 * time.Minute)
		writeTimedFile(
			t, srcPath, `{"turn":1}`+"\n"+`{"turn":2,"extra":"grown"}`+"\n", t2,
		)
		sess.Messages = append(sess.Messages, entity.Message{
			Role: claude.RoleUser,
			Text: "No, use t.TempDir() instead of hardcoded /tmp paths",
		})

		res3, err := dream.ScanAndSyncEpisodes(
			root, dreamsDir, "", res1.ProcessedStates, 60*time.Minute, 50, 50, finder,
		)
		if err != nil {
			t.Fatalf("third ScanAndSyncEpisodes: %v", err)
		}
		if !reflect.DeepEqual(res3.ActionableDelta, []string{wantKey}) {
			t.Fatalf("grown session should re-enter delta: %v", res3.ActionableDelta)
		}
		if len(res3.ProcessedStates) != 1 ||
			res3.ProcessedStates[0].Hash == res1.ProcessedStates[0].Hash {
			t.Fatalf("expected updated fingerprint after growth: %+v", res3.ProcessedStates)
		}
		if len(res3.LookbackPaths) != 0 {
			t.Fatalf("re-entered delta must not duplicate in lookback: %v", res3.LookbackPaths)
		}

		updatedRaw, readErr := os.ReadFile(targetPath)
		if readErr != nil {
			t.Fatalf("read updated digest: %v", readErr)
		}
		var updated dream.EpisodeDigest
		if unmarshalErr := json.Unmarshal(updatedRaw, &updated); unmarshalErr != nil {
			t.Fatalf("unmarshal updated digest: %v", unmarshalErr)
		}
		if len(updated.UserCorrections) != 1 {
			t.Fatalf("updated digest missing new correction: %+v", updated.UserCorrections)
		}
	})

	t.Run("structural_leak_guard_refusal", func(t *testing.T) {
		home := isolateEpisodeEnv(t)
		root := t.TempDir()
		gitInitNoDreamsIgnore(t, root)
		dreamsDir := filepath.Join(root, cfgDir.Dreams)

		oldTime := time.Now().UTC().Add(-2 * time.Hour)
		finder := func(string) ([]*entity.Session, error) {
			return []*entity.Session{
				frictionSession("sess-leak", "", root, home, oldTime),
			}, nil
		}

		_, err := dream.ScanAndSyncEpisodes(
			root, dreamsDir, "", nil, 60*time.Minute, 50, 50, finder,
		)
		if err == nil {
			t.Fatal("expected Leak guard refusal when dreams/ is not gitignored")
		}
		wantTarget := filepath.Join(
			dreamsDir, cfgDream.DirEpisodes, "sess-leak.json",
		)
		wantErr := errDream.GuardRefused(errDream.Leak(wantTarget).Error())
		if err.Error() != wantErr.Error() {
			t.Errorf("error = %q, want %q", err.Error(), wantErr.Error())
		}

		epDir := filepath.Join(dreamsDir, cfgDream.DirEpisodes)
		if _, statErr := os.Stat(epDir); !os.IsNotExist(statErr) {
			entries, _ := os.ReadDir(epDir)
			t.Fatalf("refused write must create zero files, found %v", entries)
		}
	})

	t.Run("max_delta_cap_and_lookback_cap", func(t *testing.T) {
		home := isolateEpisodeEnv(t)
		root, dreamsDir := fixtureRepo(t)
		epDir := filepath.Join(dreamsDir, cfgDream.DirEpisodes)

		now := time.Now().UTC()
		// Seed 5 historical digests with staggered mtimes (hist-5 newest).
		for i := 1; i <= 5; i++ {
			name := filepath.Join(epDir, "hist-"+string(rune('0'+i))+".json")
			mtime := now.Add(-time.Duration(10-i) * time.Hour)
			writeTimedFile(t, name, `{"session_id":"hist"}`+"\n", mtime)
		}
		// Non-JSON file and subdirectory must be ignored by lookback.
		writeTimedFile(
			t, filepath.Join(epDir, "ignore.txt"), "notes\n", now,
		)
		if mkErr := os.MkdirAll(filepath.Join(epDir, "nested"), 0o755); mkErr != nil {
			t.Fatalf("mkdir nested: %v", mkErr)
		}

		// 5 new friction sessions; new-5 is newest, new-1 is oldest.
		var sessions []*entity.Session
		for i := 1; i <= 5; i++ {
			id := "new-" + string(rune('0'+i))
			at := now.Add(-time.Duration(7-i) * time.Hour)
			sessions = append(sessions, frictionSession(id, "", root, home, at))
		}
		finder := func(string) ([]*entity.Session, error) {
			return sessions, nil
		}

		res, err := dream.ScanAndSyncEpisodes(
			root, dreamsDir, "", nil, 60*time.Minute, 2, 3, finder,
		)
		if err != nil {
			t.Fatalf("ScanAndSyncEpisodes: %v", err)
		}

		wantDelta := []string{
			"dreams/episodes/new-5.json",
			"dreams/episodes/new-4.json",
		}
		if !reflect.DeepEqual(res.ActionableDelta, wantDelta) {
			t.Fatalf("ActionableDelta = %v, want %v", res.ActionableDelta, wantDelta)
		}
		if len(res.ProcessedStates) != 2 {
			t.Fatalf("len(ProcessedStates) = %d, want 2", len(res.ProcessedStates))
		}

		wantLookback := []string{
			"dreams/episodes/hist-5.json",
			"dreams/episodes/hist-4.json",
			"dreams/episodes/hist-3.json",
		}
		if !reflect.DeepEqual(res.LookbackPaths, wantLookback) {
			t.Fatalf("LookbackPaths = %v, want %v", res.LookbackPaths, wantLookback)
		}
		for _, lb := range res.LookbackPaths {
			for _, d := range res.ActionableDelta {
				if lb == d {
					t.Errorf("LookbackPaths duplicated delta entry %q", lb)
				}
			}
		}

		// lookback <= 0 returns empty LookbackPaths.
		resNoLB, err := dream.ScanAndSyncEpisodes(
			root, dreamsDir, "", res.ProcessedStates, 60*time.Minute, 0, 0,
			func(string) ([]*entity.Session, error) { return nil, nil },
		)
		if err != nil {
			t.Fatalf("ScanAndSyncEpisodes lookback=0: %v", err)
		}
		if len(resNoLB.LookbackPaths) != 0 {
			t.Errorf("lookback=0 returned %v, want empty", resNoLB.LookbackPaths)
		}
	})

	t.Run("session_id_sanitization_and_unusable_entries", func(t *testing.T) {
		home := isolateEpisodeEnv(t)
		root, dreamsDir := fixtureRepo(t)
		oldTime := time.Now().UTC().Add(-2 * time.Hour)

		vanished := filepath.Join(t.TempDir(), "gone.jsonl")
		sessions := []*entity.Session{
			nil,
			frictionSession("", "", root, home, oldTime),
			frictionSession(".", "", root, home, oldTime),
			frictionSession("..", "", root, home, oldTime),
			frictionSession("./.", "", root, home, oldTime),
			frictionSession("vanished-sess", vanished, root, home, oldTime),
			frictionSession("../escape", "", root, home, oldTime),
			frictionSession(`..\..\win-escape`, "", root, home, oldTime.Add(-time.Minute)),
		}
		finder := func(string) ([]*entity.Session, error) {
			return sessions, nil
		}

		res, err := dream.ScanAndSyncEpisodes(
			root, dreamsDir, "", nil, 60*time.Minute, 50, 50, finder,
		)
		if err != nil {
			t.Fatalf("ScanAndSyncEpisodes: %v", err)
		}

		wantDelta := []string{
			"dreams/episodes/escape.json",
			"dreams/episodes/win-escape.json",
		}
		if !reflect.DeepEqual(res.ActionableDelta, wantDelta) {
			t.Fatalf("ActionableDelta = %v, want %v", res.ActionableDelta, wantDelta)
		}

		epDir := filepath.Join(dreamsDir, cfgDream.DirEpisodes)
		for _, safeName := range []string{"escape.json", "win-escape.json"} {
			if _, statErr := os.Stat(
				filepath.Join(epDir, safeName),
			); statErr != nil {
				t.Errorf("expected sanitized digest %s inside episodes/: %v", safeName, statErr)
			}
		}
		for _, escaped := range []string{
			filepath.Join(dreamsDir, "escape.json"),
			filepath.Join(root, "escape.json"),
			filepath.Join(dreamsDir, "win-escape.json"),
			filepath.Join(root, "win-escape.json"),
		} {
			if _, statErr := os.Stat(escaped); !os.IsNotExist(statErr) {
				t.Errorf("traversal write escaped to %s", escaped)
			}
		}
	})

	t.Run("finder_error_propagated", func(t *testing.T) {
		isolateEpisodeEnv(t)
		root, dreamsDir := fixtureRepo(t)
		boom := errors.New("boom discovery failed")

		_, err := dream.ScanAndSyncEpisodes(
			root, dreamsDir, "", nil, 60*time.Minute, 50, 50,
			func(string) ([]*entity.Session, error) {
				return nil, boom
			},
		)
		if err == nil {
			t.Fatal("expected error from failing SessionFinder")
		}
		if !strings.Contains(err.Error(), boom.Error()) {
			t.Errorf("error = %q, want wrapped %q", err.Error(), boom.Error())
		}
	})
}
