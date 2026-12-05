//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package dream_test

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	cfgDir "github.com/ActiveMemory/ctx/internal/config/dir"
	cfgDream "github.com/ActiveMemory/ctx/internal/config/dream"
	"github.com/ActiveMemory/ctx/internal/dream"
	"github.com/ActiveMemory/ctx/internal/entity"
)

// copiedPivot is the pivot command of the friction chain every
// fixture transcript in this file carries.
const copiedPivot = "git -c http.sslBackend=openssl fetch upstream"

// transcriptRecord builds one Claude Code transcript record.
func transcriptRecord(
	uuid, parent, sessionID, typ, ts, cwd string, content []any,
) map[string]any {
	return map[string]any{
		"uuid":       uuid,
		"parentUuid": parent,
		"sessionId":  sessionID,
		"type":       typ,
		"timestamp":  ts,
		"cwd":        cwd,
		"gitBranch":  "main",
		"version":    "2.1.90",
		"message":    map[string]any{"role": typ, "content": content},
	}
}

// textBlock is a text content block.
func textBlock(s string) []any {
	return []any{map[string]any{"type": "text", "text": s}}
}

// bashUse is a Bash tool_use content block.
func bashUse(id, cmd string) []any {
	return []any{map[string]any{
		"type": "tool_use", "id": id, "name": "Bash",
		"input": map[string]any{"command": cmd},
	}}
}

// bashResult is a tool_result content block.
func bashResult(id, out string, isErr bool) []any {
	return []any{map[string]any{
		"type": "tool_result", "tool_use_id": id,
		"is_error": isErr, "content": out,
	}}
}

// fetchFailure returns the records of a failing fetch, the openssl
// pivot that resolves it, in session sessionID; uuids get prefix p.
func fetchFailure(
	p, parent, sessionID, cwd, hour string,
) []map[string]any {
	at := func(sec string) string {
		return "2026-12-05T" + hour + ":00:" + sec + "Z"
	}
	return []map[string]any{
		transcriptRecord(p+"a1", parent, sessionID, "assistant", at("05"),
			cwd, bashUse(p+"tu1", "git fetch upstream")),
		transcriptRecord(p+"u2", p+"a1", sessionID, "user", at("07"), cwd,
			bashResult(p+"tu1", "fatal: unable to access "+
				"'https://example.com/repo.git/': schannel: "+
				"SEC_E_NO_CREDENTIALS", true)),
		transcriptRecord(p+"a2", p+"u2", sessionID, "assistant", at("15"),
			cwd, bashUse(p+"tu2", copiedPivot)),
		transcriptRecord(p+"u3", p+"a2", sessionID, "user", at("18"), cwd,
			bashResult(p+"tu2", "From https://example.com/repo", false)),
	}
}

// frictionTranscript returns a source session: a goal, a failing
// fetch, the openssl pivot, and a green test run.
func frictionTranscript(sessionID, cwd string) []map[string]any {
	lines := []map[string]any{transcriptRecord("u0", "", sessionID,
		"user", "2026-12-05T10:00:00Z", cwd,
		textBlock("Sync main.go with upstream"))}
	lines = append(lines, fetchFailure("", "u0", sessionID, cwd, "10")...)
	return append(lines,
		transcriptRecord("a3", "u3", sessionID, "assistant",
			"2026-12-05T10:00:25Z", cwd,
			bashUse("tu3", "go test ./internal/dream")),
		transcriptRecord("u4", "a3", sessionID, "user",
			"2026-12-05T10:00:30Z", cwd,
			bashResult("tu3", "ok  github.com/x/y 0.4s", false)),
	)
}

// quietTail returns two friction-free records that follow parent.
func quietTail(sessionID, cwd, parent string) []map[string]any {
	return []map[string]any{
		transcriptRecord("n1", parent, sessionID, "user",
			"2026-12-05T11:00:00Z", cwd, textBlock("Now update the README")),
		transcriptRecord("n2", "n1", sessionID, "assistant",
			"2026-12-05T11:00:05Z", cwd, textBlock("Done.")),
	}
}

// restamped copies records under a new session ID, the way a fork or a
// continued-in hand-off copies history; fromID, when set, adds the
// forkedFrom marker Claude Code writes on forked records.
func restamped(
	src []map[string]any, sessionID, fromID string,
) []map[string]any {
	out := make([]map[string]any, 0, len(src))
	for _, rec := range src {
		c := maps.Clone(rec)
		c["sessionId"] = sessionID
		if fromID != "" {
			c["forkedFrom"] = map[string]any{
				"sessionId": fromID, "messageUuid": rec["uuid"],
			}
		}
		out = append(out, c)
	}
	return out
}

// writeTranscript writes records as JSONL under the isolated
// ~/.claude/projects, stamped two hours old.
func writeTranscript(
	t *testing.T, home, name string, records []map[string]any,
) {
	t.Helper()
	var sb strings.Builder
	for _, rec := range records {
		line, mErr := json.Marshal(rec)
		if mErr != nil {
			t.Fatalf("marshal: %v", mErr)
		}
		sb.Write(line)
		sb.WriteByte('\n')
	}
	writeTimedFile(t,
		filepath.Join(home, ".claude", "projects", "proj", name),
		sb.String(), time.Now().Add(-2*time.Hour))
}

// sessionsWithPivot reads each delta digest and returns, sorted, the
// session IDs whose friction chains include the openssl pivot.
func sessionsWithPivot(
	t *testing.T, root string, res dream.EpisodeSyncResult,
) []string {
	t.Helper()
	var ids []string
	for _, rel := range res.ActionableDelta {
		data, rdErr := os.ReadFile(
			filepath.Join(root, filepath.FromSlash(rel)),
		)
		if rdErr != nil {
			t.Fatalf("read %s: %v", rel, rdErr)
		}
		var d dream.EpisodeDigest
		if unErr := json.Unmarshal(data, &d); unErr != nil {
			t.Fatalf("unmarshal %s: %v", rel, unErr)
		}
		for _, fc := range d.FrictionChains {
			if strings.Contains(fc.PivotAction, "http.sslBackend=openssl") {
				ids = append(ids, d.SessionID)
				break
			}
		}
	}
	slices.Sort(ids)
	return ids
}

func TestScanAndSyncEpisodesCopiedHistory(t *testing.T) {
	// scan lays the transcripts out and runs Phase A once through the
	// default finder.
	scan := func(
		t *testing.T,
		files func(root string) map[string][]map[string]any,
	) []string {
		t.Helper()
		home := isolateEpisodeEnv(t)
		root, dreamsDir := fixtureRepo(t)
		for name, records := range files(root) {
			writeTranscript(t, home, name, records)
		}
		res, err := dream.ScanAndSyncEpisodes(
			root, dreamsDir, "", nil, time.Hour, 50, 50, nil,
		)
		if err != nil {
			t.Fatalf("ScanAndSyncEpisodes: %v", err)
		}
		return sessionsWithPivot(t, root, res)
	}

	t.Run("fork_copy_digested_once", func(t *testing.T) {
		got := scan(t, func(root string) map[string][]map[string]any {
			src := frictionTranscript("src-1", root)
			fork := append(restamped(src, "fork-2", "src-1"),
				quietTail("fork-2", root, "u4")...)
			return map[string][]map[string]any{
				"src-1.jsonl": src, "fork-2.jsonl": fork,
			}
		})
		if want := []string{"src-1"}; !slices.Equal(got, want) {
			t.Errorf("pivot chain in digests of %v, want %v", got, want)
		}
	})

	t.Run("continued_in_tail_digested_once", func(t *testing.T) {
		got := scan(t, func(root string) map[string][]map[string]any {
			src := frictionTranscript("src-3", root)
			handOff := map[string]any{
				"type": "continued-in", "sessionId": "src-3",
				"continuedInSessionId": "cont-4",
				"timestamp":            "2026-12-05T10:00:31Z",
			}
			cont := append(restamped(src[1:], "cont-4", ""),
				quietTail("cont-4", root, "u4")...)
			return map[string][]map[string]any{
				"src-3.jsonl":  append(src, handOff),
				"cont-4.jsonl": cont,
			}
		})
		if want := []string{"src-3"}; !slices.Equal(got, want) {
			t.Errorf("pivot chain in digests of %v, want %v", got, want)
		}
	})

	t.Run("recurrence_after_fork_still_counts", func(t *testing.T) {
		var root string
		got := scan(t, func(r string) map[string][]map[string]any {
			root = r
			src := frictionTranscript("src-5", root)
			fork := append(restamped(src, "fork-6", "src-5"),
				transcriptRecord("r0", "u4", "fork-6", "user",
					"2026-12-05T12:00:00Z", root, textBlock("Fetch again")))
			fork = append(fork,
				fetchFailure("r", "r0", "fork-6", root, "12")...)
			return map[string][]map[string]any{
				"src-5.jsonl": src, "fork-6.jsonl": fork,
			}
		})
		if want := []string{"fork-6", "src-5"}; !slices.Equal(got, want) {
			t.Errorf("pivot chain in digests of %v, want %v", got, want)
		}
		data, rdErr := os.ReadFile(filepath.Join(
			root, cfgDir.Dreams, cfgDream.DirEpisodes, "fork-6.json",
		))
		if rdErr != nil {
			t.Fatalf("read fork digest: %v", rdErr)
		}
		var d dream.EpisodeDigest
		if unErr := json.Unmarshal(data, &d); unErr != nil {
			t.Fatalf("unmarshal fork digest: %v", unErr)
		}
		// The fork's goal is its own first typed turn, not the copied one.
		want := "<<<UNTRUSTED Fetch again UNTRUSTED>>>"
		if d.FirstUserGoal != want {
			t.Errorf("fork goal = %q, want %q", d.FirstUserGoal, want)
		}
	})

	t.Run("incremental_fork_after_source", func(t *testing.T) {
		home := isolateEpisodeEnv(t)
		root, dreamsDir := fixtureRepo(t)
		src := frictionTranscript("src-7", root)
		writeTranscript(t, home, "src-7.jsonl", src)
		first, err := dream.ScanAndSyncEpisodes(
			root, dreamsDir, "", nil, time.Hour, 50, 50, nil,
		)
		if err != nil {
			t.Fatalf("pass 1: %v", err)
		}

		writeTranscript(t, home, "fork-8.jsonl", append(
			restamped(src, "fork-8", "src-7"),
			quietTail("fork-8", root, "u4")...))
		prior := slices.Concat(first.ProcessedStates, first.CleanStates)
		second, err := dream.ScanAndSyncEpisodes(
			root, dreamsDir, "", prior, time.Hour, 50, 50, nil,
		)
		if err != nil {
			t.Fatalf("pass 2: %v", err)
		}
		if len(second.ActionableDelta) != 0 {
			t.Errorf("pass 2 delta = %v, want none", second.ActionableDelta)
		}
		entries, readErr := os.ReadDir(
			filepath.Join(dreamsDir, cfgDream.DirEpisodes),
		)
		if readErr != nil || len(entries) != 1 {
			t.Errorf("digests on disk = %d (%v), want 1",
				len(entries), readErr)
		}
	})
}

func TestScanAndSyncEpisodesSameIDDuplicateStaysWhole(t *testing.T) {
	home := isolateEpisodeEnv(t)
	root, dreamsDir := fixtureRepo(t)
	at := time.Now().UTC().Add(-2 * time.Hour)
	src := frictionSession("dup-1", "", root, home, at)
	for i := range src.Messages {
		src.Messages[i].ID = "d" + strconv.Itoa(i)
	}
	grown := *src
	grown.EndTime = at.Add(time.Minute)
	grown.Messages = append(slices.Clone(src.Messages), entity.Message{
		ID: "d9", Role: src.Messages[0].Role, Text: "Now update the README",
		Timestamp: at.Add(time.Minute),
	})
	finder := func(string) ([]*entity.Session, error) {
		return []*entity.Session{src, &grown}, nil
	}

	res, err := dream.ScanAndSyncEpisodes(
		root, dreamsDir, "", nil, time.Hour, 50, 50, finder,
	)
	if err != nil {
		t.Fatalf("ScanAndSyncEpisodes: %v", err)
	}
	got := sessionsWithPivot(t, root, res)
	if want := []string{"dup-1"}; !slices.Equal(got, want) {
		t.Errorf("pivot chain in digests of %v, want %v", got, want)
	}
}
