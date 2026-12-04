//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package health

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	"github.com/ActiveMemory/ctx/internal/cli/system/core/state"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	"github.com/ActiveMemory/ctx/internal/config/regex"
	cfgTime "github.com/ActiveMemory/ctx/internal/config/time"
)

// AutoPrune silently removes session-scoped state files older than the
// given number of days. Called from context-load-gate on session start.
// Returns the number of files removed. Errors are swallowed - auto-prune
// is best-effort and must never block session startup.
//
// Parameters:
//   - days: Prune files older than this many days
//
// Returns:
//   - int: Number of files pruned
func AutoPrune(days int) int {
	// Safety guard: a non-positive day count would put the cutoff at
	// or after now, matching (and deleting) every state file. Never
	// prune on a non-positive threshold — callers pass rc.AutoPruneDays,
	// which already coerces this, but AutoPrune must be safe alone.
	if days <= 0 {
		return 0
	}

	// Best-effort: this runs from contextloadgate as fire-and-forget
	// and must never block session startup. Any state.Dir failure
	// (including the ErrNoCtxHere bail signal) is swallowed
	// uniformly. ErrNoCtxHere is unreachable here because
	// contextloadgate already ran state.Initialized; the check
	// stays defensive in case a future caller invokes AutoPrune
	// outside the gate.
	dir, dirErr := state.Dir()
	if dirErr != nil {
		return 0
	}

	// Same best-effort rationale: a transient read failure should not
	// stall session startup. Stale files accumulate for one session
	// and get pruned on the next gate invocation.
	entries, readErr := os.ReadDir(dir)
	if readErr != nil {
		return 0
	}

	age := time.Duration(days) * cfgTime.HoursPerDay * time.Hour
	cutoff := time.Now().Add(-age)
	var pruned int

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		if !regex.SessionFileID.MatchString(entry.Name()) {
			continue
		}

		info, statErr := entry.Info()
		if statErr != nil {
			continue
		}

		if info.ModTime().After(cutoff) {
			continue
		}

		path := filepath.Join(dir, entry.Name())
		if rmErr := os.Remove(path); rmErr == nil {
			pruned++
		}
	}

	return pruned
}

// FormatAge formats a time.Time as a human-readable age string.
//
// Parameters:
//   - t: Time to format
//
// Returns:
//   - string: Age string (e.g. "5m", "3h", "2d")
func FormatAge(t time.Time) string {
	d := time.Since(t)
	if d < time.Hour {
		return fmt.Sprintf(
			desc.Text(text.DescKeyWriteFormatDurationMin),
			int(d.Minutes()),
		)
	}
	if d < cfgTime.HoursPerDay*time.Hour {
		return fmt.Sprintf(
			desc.Text(text.DescKeyWriteFormatDurationHour),
			int(d.Hours()),
		)
	}
	return fmt.Sprintf(
		desc.Text(text.DescKeyWriteFormatDurationDay),
		int(d.Hours()/cfgTime.HoursPerDay),
	)
}
