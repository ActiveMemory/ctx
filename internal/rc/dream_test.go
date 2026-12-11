//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package rc

import (
	"testing"

	cfgDream "github.com/ActiveMemory/ctx/internal/config/dream"
)

// isolateHome redirects HOME and USERPROFILE to a fresh temporary
// directory so .ctxrc resolution stays hermetic on Unix and Windows.
func isolateHome(t *testing.T) {
	t.Helper()
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)
	t.Setenv("USERPROFILE", tmp)
}

// TestDreamDefaults verifies the dream accessors fall back to the
// config/dream defaults when the dream section is absent.
func TestDreamDefaults(t *testing.T) {
	isolateHome(t)
	declareContext(t, "")

	if DreamEnabled() {
		t.Error("DreamEnabled() = true, want false (opt-in default)")
	}
	if got := DreamMode(); got != cfgDream.ModeDiscipline {
		t.Errorf("DreamMode() = %q, want %q", got, cfgDream.ModeDiscipline)
	}
	if got := DreamSource(); got != cfgDream.SourceIdeas {
		t.Errorf("DreamSource() = %q, want %q", got, cfgDream.SourceIdeas)
	}
	if got := DreamLookback(); got != cfgDream.DefaultLookback {
		t.Errorf(
			"DreamLookback() = %d, want %d",
			got, cfgDream.DefaultLookback,
		)
	}
	if got := DreamMax(); got != cfgDream.DefaultMax {
		t.Errorf("DreamMax() = %d, want %d", got, cfgDream.DefaultMax)
	}
	if got := DreamBudget(); got != cfgDream.DefaultBudget {
		t.Errorf("DreamBudget() = %d, want %d", got, cfgDream.DefaultBudget)
	}
	if got := DreamQuietMinutes(); got != cfgDream.DefaultQuietMinutes {
		t.Errorf(
			"DreamQuietMinutes() = %d, want %d",
			got, cfgDream.DefaultQuietMinutes,
		)
	}
	if got := DreamRetentionDays(); got != cfgDream.DefaultRetentionDays {
		t.Errorf(
			"DreamRetentionDays() = %d, want %d",
			got, cfgDream.DefaultRetentionDays,
		)
	}
	if got := DreamCadence(); got != "" {
		t.Errorf("DreamCadence() = %q, want empty", got)
	}
	if got := DreamModel(); got != "" {
		t.Errorf("DreamModel() = %q, want empty", got)
	}
	if got := DreamExecutor(); got != "" {
		t.Errorf("DreamExecutor() = %q, want empty", got)
	}
}

// TestDreamConfigured verifies the dream accessors read explicit
// .ctxrc values, including the creative mode, source, and lookback.
func TestDreamConfigured(t *testing.T) {
	isolateHome(t)
	declareContext(t, `dream:
  enabled: true
  mode: creative
  source: sessions
  lookback: 25
  max: 12
  cadence: "30 2 * * *"
  quiet_minutes: 90
  retention_days: 7
  model: opus
  budget: 7
  executor: "my-runner --headless"
`)

	if !DreamEnabled() {
		t.Error("DreamEnabled() = false, want true")
	}
	if got := DreamMode(); got != cfgDream.ModeCreative {
		t.Errorf("DreamMode() = %q, want %q", got, cfgDream.ModeCreative)
	}
	if got := DreamSource(); got != cfgDream.SourceSessions {
		t.Errorf("DreamSource() = %q, want %q", got, cfgDream.SourceSessions)
	}
	if got := DreamLookback(); got != 25 {
		t.Errorf("DreamLookback() = %d, want 25", got)
	}
	if got := DreamMax(); got != 12 {
		t.Errorf("DreamMax() = %d, want 12", got)
	}
	if got := DreamCadence(); got != "30 2 * * *" {
		t.Errorf("DreamCadence() = %q, want cron string", got)
	}
	if got := DreamQuietMinutes(); got != 90 {
		t.Errorf("DreamQuietMinutes() = %d, want 90", got)
	}
	if got := DreamRetentionDays(); got != 7 {
		t.Errorf("DreamRetentionDays() = %d, want 7", got)
	}
	if got := DreamModel(); got != "opus" {
		t.Errorf("DreamModel() = %q, want opus", got)
	}
	if got := DreamBudget(); got != 7 {
		t.Errorf("DreamBudget() = %d, want 7", got)
	}
	if got := DreamExecutor(); got != "my-runner --headless" {
		t.Errorf("DreamExecutor() = %q, want runner string", got)
	}
}

// TestDreamSourceDefaultsToIdeas pins the opt-in contract: with no
// dream section, or a dream section without source (an upgraded v1
// config), the pass scope is ideas-only; sessions and all are read
// only when named.
func TestDreamSourceDefaultsToIdeas(t *testing.T) {
	for _, tc := range []struct {
		cfg  string
		want string
	}{
		{"", cfgDream.SourceIdeas},
		{"dream:\n  enabled: true\n", cfgDream.SourceIdeas},
		{"dream:\n  source: sessions\n", cfgDream.SourceSessions},
		{"dream:\n  source: all\n", cfgDream.SourceAll},
	} {
		isolateHome(t)
		declareContext(t, tc.cfg)
		if got := DreamSource(); got != tc.want {
			t.Errorf("DreamSource() for %q = %q, want %q", tc.cfg, got, tc.want)
		}
	}
}

// TestDreamLookbackNonPositiveFallsBack verifies zero and negative
// dream.lookback values fall back to cfgDream.DefaultLookback (50).
func TestDreamLookbackNonPositiveFallsBack(t *testing.T) {
	for _, cfg := range []string{
		"dream:\n  lookback: 0\n",
		"dream:\n  lookback: -5\n",
	} {
		isolateHome(t)
		declareContext(t, cfg)
		if got := DreamLookback(); got != cfgDream.DefaultLookback {
			t.Errorf(
				"DreamLookback() for %q = %d, want %d",
				cfg, got, cfgDream.DefaultLookback,
			)
		}
	}
}

// TestDreamRetentionDaysNonPositiveFallsBack verifies zero and
// negative dream.retention_days values fall back to
// cfgDream.DefaultRetentionDays (30), so a pass always prunes.
func TestDreamRetentionDaysNonPositiveFallsBack(t *testing.T) {
	for _, cfg := range []string{
		"dream:\n  retention_days: 0\n",
		"dream:\n  retention_days: -5\n",
	} {
		isolateHome(t)
		declareContext(t, cfg)
		if got := DreamRetentionDays(); got != cfgDream.DefaultRetentionDays {
			t.Errorf(
				"DreamRetentionDays() for %q = %d, want %d",
				cfg, got, cfgDream.DefaultRetentionDays,
			)
		}
	}
}
