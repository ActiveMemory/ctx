//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package dream_test

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	cfgDream "github.com/ActiveMemory/ctx/internal/config/dream"
	"github.com/ActiveMemory/ctx/internal/dream"
)

// TestEvidenceSnapshots verifies that only a target naming exactly
// dreams/episodes/<file>.json, in any spelling, maps to a frozen copy
// in the proposal's run, once per digest, and that a proposal not read
// from a run lists none.
func TestEvidenceSnapshots(t *testing.T) {
	const run = "20261205T010000Z"
	snapA := "dreams/" + run + "/episodes/a.json"
	snapB := "dreams/" + run + "/episodes/B.JSON"
	cases := []struct {
		name    string
		run     string
		targets []string
		want    []string
	}{
		{"canonical", run, []string{"dreams/episodes/a.json"}, []string{snapA}},
		{"backslashes", run, []string{`dreams\episodes\a.json`}, []string{snapA}},
		{"dot prefix", run, []string{"./dreams/episodes/a.json"}, []string{snapA}},
		{"upper-case extension", run, []string{"dreams/episodes/B.JSON"}, []string{snapB}},
		{
			"one digest cited twice", run,
			[]string{"dreams/episodes/a.json", `dreams\episodes\a.json`},
			[]string{snapA},
		},
		{"climbs out", run, []string{"dreams/episodes/../../x.json"}, nil},
		{"climbs out with backslashes", run, []string{`dreams\episodes\..\..\x.json`}, nil},
		{"subfolder", run, []string{"dreams/episodes/sub/a.json"}, nil},
		{"absolute", run, []string{"/repo/dreams/episodes/a.json"}, nil},
		{"drive letter", run, []string{"C:/repo/dreams/episodes/a.json"}, nil},
		{"not a digest", run, []string{"dreams/episodes/a.md"}, nil},
		{"ideas target", run, []string{"ideas/note.md"}, nil},
		{"not read from a run", "", []string{"dreams/episodes/a.json"}, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := dream.EvidenceSnapshots(
				dream.Proposal{Run: tc.run, Targets: tc.targets},
			)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("EvidenceSnapshots(%q) = %q, want %q",
					tc.targets, got, tc.want)
			}
		})
	}
}

// TestSnapshotEvidence verifies that SnapshotEvidence copies each cited
// digest byte for byte into the run's episodes/ folder, leaves the live
// digest alone, rewrites the same copy for a second proposal citing the
// same digest, ignores ideas targets, and fails when a cited digest is
// missing.
func TestSnapshotEvidence(t *testing.T) {
	root, dreamsDir := fixtureRepo(t)
	const body = `{"session_id":"s1","wrapped_up":false}` + "\n"
	live := writeEpisodeFixture(t, root, "s1.json", body)
	writeEpisodeFixture(t, root, "s2.json", `{"session_id":"s2"}`)
	runDir := filepath.Join(dreamsDir, "20261205T010000Z")
	first := dream.Proposal{
		ID:      dream.ProposalPatternID("git-fetch-tls"),
		Targets: []string{`dreams\episodes\s1.json`, "dreams/episodes/s2.json"},
	}
	second := dream.Proposal{
		ID:      dream.ProposalPatternID("go-work-sum"),
		Targets: []string{"dreams/episodes/s1.json", "ideas/note.md"},
	}
	for _, p := range []dream.Proposal{first, second} {
		if snapErr := dream.SnapshotEvidence(root, runDir, p); snapErr != nil {
			t.Fatalf("SnapshotEvidence(%s): %v", p.ID, snapErr)
		}
	}

	frozen, readErr := os.ReadFile(
		filepath.Join(runDir, cfgDream.DirEpisodes, "s1.json"),
	)
	if readErr != nil {
		t.Fatalf("read snapshot: %v", readErr)
	}
	if string(frozen) != body {
		t.Fatalf("snapshot = %q, want %q", frozen, body)
	}
	entries, dirErr := os.ReadDir(filepath.Join(runDir, cfgDream.DirEpisodes))
	if dirErr != nil {
		t.Fatalf("read snapshot dir: %v", dirErr)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	if !reflect.DeepEqual(names, []string{"s1.json", "s2.json"}) {
		t.Fatalf("snapshot dir holds %q, want s1.json and s2.json", names)
	}
	stillLive, liveErr := os.ReadFile(live)
	if liveErr != nil {
		t.Fatalf("read live digest: %v", liveErr)
	}
	if string(stillLive) != body {
		t.Fatalf("live digest changed to %q", stillLive)
	}

	missing := dream.Proposal{
		ID:      dream.ProposalPatternID("vanished"),
		Targets: []string{"dreams/episodes/gone.json"},
	}
	if snapErr := dream.SnapshotEvidence(
		root, runDir, missing,
	); snapErr == nil {
		t.Fatal("SnapshotEvidence accepted a missing digest")
	}
}
