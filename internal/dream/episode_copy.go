//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package dream

import (
	"cmp"
	"slices"
	"strings"
	"time"

	"github.com/ActiveMemory/ctx/internal/entity"
)

// dropCopiedHistory removes from each session the messages an earlier
// session already holds, so history that a harness copies into a
// forked or continued session under a new session ID is digested
// once. Sessions are visited by StartTime, then message count (a copy
// of a whole transcript ties its source's StartTime but is longer),
// then ID. Messages are matched by Message.ID, which each registered
// parser fills with a value unique across sessions (line UUID, response
// item ID, request ID) or leaves empty. Messages without an ID, and
// those first held by a session with the same ID (a duplicate the scan
// later collapses by key), always stay. A session that loses messages
// is replaced by a shallow copy whose timing comes from what remains
// and whose first-prompt preview is cleared; ID and SourceFile are
// kept, so episode keys and file fingerprints do not change. The
// digest takes its goal from the remaining typed turns. Known limits:
// when a forked source outgrows its fork, the copied history can move
// to the fork on a later pass, so it counts once or, until the fork
// changes, not at all; a copy that changes after its source transcript
// was deleted is digested whole again and counts the copied history
// twice.
//
// Parameters:
//   - sessions: discovered project sessions; not modified
//
// Returns:
//   - []*entity.Session: sessions in input order without copied messages
func dropCopiedHistory(sessions []*entity.Session) []*entity.Session {
	order := make([]int, 0, len(sessions))
	for i, s := range sessions {
		if s != nil {
			order = append(order, i)
		}
	}
	slices.SortStableFunc(order, func(i, j int) int {
		a, b := sessions[i], sessions[j]
		if c := a.StartTime.Compare(b.StartTime); c != 0 {
			return c
		}
		if c := cmp.Compare(len(a.Messages), len(b.Messages)); c != 0 {
			return c
		}
		return strings.Compare(a.ID, b.ID)
	})

	claimed := make(map[string]string)
	out := slices.Clone(sessions)
	for _, i := range order {
		s := sessions[i]
		kept := make([]entity.Message, 0, len(s.Messages))
		for _, m := range s.Messages {
			if owner, held := claimed[m.ID]; m.ID == "" || !held ||
				owner == s.ID {
				kept = append(kept, m)
			}
		}
		for _, m := range kept {
			if m.ID != "" {
				claimed[m.ID] = s.ID
			}
		}
		if len(kept) == len(s.Messages) {
			continue
		}
		trimmed := *s
		trimmed.Messages = kept
		trimmed.FirstUserMsg = ""
		trimmed.StartTime, trimmed.EndTime = time.Time{}, time.Time{}
		for _, m := range kept {
			if m.Timestamp.IsZero() {
				continue
			}
			if trimmed.StartTime.IsZero() {
				trimmed.StartTime = m.Timestamp
			}
			trimmed.EndTime = m.Timestamp
		}
		trimmed.Duration = trimmed.EndTime.Sub(trimmed.StartTime)
		out[i] = &trimmed
	}
	return out
}
