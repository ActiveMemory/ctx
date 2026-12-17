//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package plan

import (
	"path/filepath"
	"strings"

	"github.com/ActiveMemory/ctx/internal/cli/journal/core/index"
	"github.com/ActiveMemory/ctx/internal/cli/journal/core/lock"
	srcFmt "github.com/ActiveMemory/ctx/internal/cli/journal/core/source/format"
	"github.com/ActiveMemory/ctx/internal/cli/journal/core/validate"
	"github.com/ActiveMemory/ctx/internal/config/file"
	"github.com/ActiveMemory/ctx/internal/config/journal"
	"github.com/ActiveMemory/ctx/internal/config/session"
	"github.com/ActiveMemory/ctx/internal/entity"
	"github.com/ActiveMemory/ctx/internal/io"
	"github.com/ActiveMemory/ctx/internal/journal/state"
	"github.com/ActiveMemory/ctx/internal/slug"
)

// Import builds an ImportPlan without writing any files.
//
// Parameters:
//   - sessions: sessions to plan for.
//   - journalDir: absolute path to the journal output directory.
//   - sessionIndex: map of session ID to existing filename.
//   - jstate: journal processing state for lock checks.
//   - opts: import flag values.
//   - singleSession: true when importing a single session by ID.
//
// Returns:
//   - ImportPlan: the planned actions, counters, and pending renames.
func Import(
	sessions []*entity.Session,
	journalDir string,
	sessionIndex map[string]string,
	jstate *state.State,
	opts entity.ImportOpts,
	singleSession bool,
) entity.ImportPlan {
	var plan entity.ImportPlan

	// Entry names planned so far in this batch. Their files may not
	// exist yet, so a later session cannot see them on disk.
	planned := make(map[string]bool, len(sessions))

	// Entry names already taken: by an indexed entry, or by a session
	// planned earlier in this batch.
	claimed := make(map[string]bool, len(sessionIndex))
	for _, name := range sessionIndex {
		claimed[name] = true
	}

	for _, s := range sessions {
		// Collect non-empty messages.
		var nonEmptyMsgs []entity.Message
		for _, msg := range s.Messages {
			if !validate.EmptyMessage(msg) {
				nonEmptyMsgs = append(nonEmptyMsgs, msg)
			}
		}

		totalMsgs := len(nonEmptyMsgs)
		numParts := (totalMsgs +
			journal.MaxMessagesPerPart - 1) /
			journal.MaxMessagesPerPart
		if numParts < 1 {
			numParts = 1
		}

		// Determine title-based slug.
		var existingTitle string
		oldFile := index.LookupSessionFile(sessionIndex, s.ID)
		if oldFile != "" {
			oldPath := filepath.Join(journalDir, oldFile)
			data, readErr := io.SafeReadUserFile(
				filepath.Clean(oldPath),
			)
			if readErr == nil {
				existingTitle = index.ExtractFrontmatterField(
					string(data), session.FrontmatterTitle,
				)
			}
		}
		slg, title := slug.ForTitle(s, existingTitle)

		baseFilename := srcFmt.JournalFilename(s, slg)
		// Sessions with the same date, slug and short ID (parallel
		// `codex exec` runs: Codex IDs are time-ordered) would share
		// one entry, each write replacing the last. A session whose
		// short name another session holds takes its full ID, and
		// keeps it once the short name is free again (its holder was
		// renamed): moving back would rename an entry for no gain.
		own := index.LookupSessionFile(sessionIndex, s.ID)
		full := srcFmt.JournalFilenameWithID(s, slg, s.ID)
		if own == full || (claimed[baseFilename] && baseFilename != own) {
			baseFilename = full
		}
		claimed[baseFilename] = true
		baseName := strings.TrimSuffix(baseFilename, file.ExtMarkdown)

		// Two sessions can map to one name: names that differ only in
		// replaced characters give the same file. A session without an
		// entry is skipped when another session takes its name, planned
		// earlier in this batch or imported earlier: writing it would
		// replace that session's entry, and taking the entry for its
		// own would let its next growth replace the entry's body.
		if oldFile == "" && (planned[baseFilename] || heldByOtherSession(
			filepath.Join(journalDir, baseFilename), s.ID,
		)) {
			plan.Actions = append(plan.Actions, entity.FileAction{
				Session:    s,
				Filename:   baseFilename,
				Path:       filepath.Join(journalDir, baseFilename),
				Part:       1,
				TotalParts: numParts,
				Action:     entity.ActionSkip,
				Messages:   nonEmptyMsgs,
				Slug:       slg,
				Title:      title,
				BaseName:   baseName,
			})
			plan.SkipCount++
			continue
		}

		// Detect renames (dedup: old slug → new slug). Until Run applies
		// the rename, the existing entry and its state live under curBase,
		// so every part is judged by that file and written to the new name.
		// A rename onto a name another entry holds would replace that
		// entry (os.Rename overwrites), so the session then keeps its
		// entry under the old name.
		curBase := baseName
		if oldFile != "" && oldFile != baseFilename {
			curBase = strings.TrimSuffix(oldFile, file.ExtMarkdown)
			if planned[baseFilename] ||
				heldByOtherFile(journalDir, curBase, baseName, numParts) {
				baseName = curBase
			} else {
				plan.RenameOps = append(plan.RenameOps, entity.RenameOp{
					OldBase:  curBase,
					NewBase:  baseName,
					NumParts: numParts,
				})
			}
		}
		planned[baseName+file.ExtMarkdown] = true

		// Growth detection (session-level). The unit of memory is the
		// source transcript, not the output file: a session whose
		// recorded mtime/size still match is Unchanged (skip); one that
		// grew is re-rendered part by part, guarded so a hand-edited
		// body is never clobbered.
		mtime, size, statOK := sourceStat(s)
		rec, seen := jstate.SessionSource(s.ID)
		forceRegen := singleSession || opts.Regenerate ||
			opts.DiscardFrontmatter()
		// Growth is any divergence from the recorded source: a different
		// transcript file (a richer resume copy was picked), a newer
		// mtime, or a larger size. Comparing the file path too means a
		// switch to a larger resume transcript counts as growth even if
		// its mtime/size happen not to differ from the old record.
		switched := seen && statOK && rec.SourceFile != s.SourceFile
		grown := switched || (seen && statOK &&
			(rec.SourceMtime != mtime || rec.SourceSize != size))
		// The same transcript got smaller: the append-only premise is
		// broken and the re-render drops content the entry holds, so it
		// is a rewrite (RegenCount, confirmed interactively), not growth.
		// Trailing parts beyond the new part count are left untouched.
		rewritten := grown && !switched && size < rec.SourceSize

		// Plan each part.
		first := len(plan.Actions)
		for part := 1; part <= numParts; part++ {
			filename := partFilename(baseName, part)
			cur := partFilename(curBase, part)
			path := filepath.Join(journalDir, filename)
			curPath := filepath.Join(journalDir, cur)

			startIdx := (part - 1) * journal.MaxMessagesPerPart
			endIdx := startIdx + journal.MaxMessagesPerPart
			if endIdx > totalMsgs {
				endIdx = totalMsgs
			}

			_, statErr := io.SafeStat(curPath)
			fileExists := statErr == nil

			var action entity.ImportAction
			switch {
			case !fileExists:
				action = entity.ActionNew
				plan.NewCount++
			case jstate.Locked(cur):
				action = entity.ActionLocked
				plan.LockedCount++
			case lock.HasLocked(curPath):
				// Frontmatter says locked - promote to state so future
				// operations skip the file without reparsing.
				jstate.Mark(cur, session.FrontmatterLocked)
				action = entity.ActionLocked
				plan.LockedCount++
			case forceRegen:
				action = entity.ActionRegenerate
				plan.RegenCount++
			case grown:
				// The source grew. Re-render only if the existing body is
				// provably still ctx's last write; otherwise a human
				// edited it, so leave it untouched and warn. A grown
				// re-render is counted as GrownCount, not RegenCount, so it
				// does not trip the regenerate confirmation prompt: it is a
				// non-destructive splice that preserves frontmatter.
				switch {
				case bodyEdited(curPath, jstate.RenderHash(cur)):
					action = entity.ActionForeignEdit
					plan.SkipCount++
				case rewritten:
					action = entity.ActionRegenerate
					plan.RegenCount++
				default:
					action = entity.ActionRegenerate
					plan.GrownCount++
				}
			default:
				// Unchanged (recorded stats match), adopted (file exists
				// but the session predates source tracking), or an
				// unreadable source: leave the file as-is.
				//
				// Adoption: a file that exists for a session never tracked
				// under source tracking (a pre-v2 import) is taken as
				// ctx-owned. Record its body hash now so a later growth
				// sweep can re-render it, instead of reading the absent
				// hash as a hand edit and stranding the growth (a
				// still-live session imported across the v1→v2 upgrade).
				if !seen && jstate.RenderHash(cur) == "" {
					if h := adoptRenderHash(curPath); h != "" {
						jstate.SetRenderHash(cur, h)
					}
				}
				action = entity.ActionSkip
				plan.SkipCount++
			}

			plan.Actions = append(plan.Actions, entity.FileAction{
				Session:    s,
				Filename:   filename,
				Path:       path,
				Part:       part,
				TotalParts: numParts,
				StartIdx:   startIdx,
				EndIdx:     endIdx,
				Action:     action,
				Messages:   nonEmptyMsgs,
				Slug:       slg,
				Title:      title,
				BaseName:   baseName,
			})
		}

		// A switch to a shorter transcript (a Codex parent entry once
		// rendered from a sub-agent rollout that carried its ID) can
		// lower the part count; the re-render leaves the parts past it
		// unlinked.
		if switched &&
			plan.Actions[first].Action == entity.ActionRegenerate {
			// The parts are still under curBase: a planned rename moves
			// only the parts the new part count keeps.
			stale := staleParts(s, journalDir, curBase, numParts, jstate)
			plan.Actions = append(plan.Actions, stale...)
			plan.RemoveCount += len(stale)
		}

		// Stash the observed source stats in the plan, keyed by session.
		// execute commits them to journal state only AFTER the session's
		// writes succeed (see execute.Import): recording the stat at plan
		// time would advance it even when the write later fails, silently
		// forgetting the un-rendered growth. Adopted/unchanged sessions
		// have no write and are committed unconditionally by execute.
		if statOK {
			if plan.Sources == nil {
				plan.Sources = make(map[string]entity.SourceObservation)
			}
			plan.Sources[s.ID] = entity.SourceObservation{
				SourceFile: s.SourceFile,
				Mtime:      mtime,
				Size:       size,
			}
		}
	}

	return plan
}

// Rename applies a planned rename: it moves the entry's files and the
// state of every part whose file moved (or was absent on disk) to the
// new name. Moving the files rewrites the links between the parts that
// actually moved, so each such part whose body was still ctx's last
// write gets the render hash of its rewritten body; a hand-edited part
// keeps its old hash and stays protected from growth re-renders, and a
// part whose file move failed keeps its state under the old name.
//
// Parameters:
//   - journalDir: absolute path to the journal directory.
//   - op: the rename to apply.
//   - jstate: journal processing state to update.
func Rename(journalDir string, op entity.RenameOp, jstate *state.State) {
	numParts := op.NumParts
	if numParts < 1 {
		numParts = 1
	}
	owned := make([]bool, numParts+1)
	for p := 1; p <= numParts; p++ {
		old := partFilename(op.OldBase, p)
		owned[p] = !bodyEdited(
			filepath.Join(journalDir, old), jstate.RenderHash(old),
		)
	}
	moved := index.RenameJournalFiles(
		journalDir, op.OldBase, op.NewBase, numParts,
	)
	for p := 1; p <= numParts; p++ {
		if !moved[p-1] {
			continue
		}
		name := partFilename(op.NewBase, p)
		jstate.Rename(partFilename(op.OldBase, p), name)
		if !owned[p] {
			continue
		}
		if h := adoptRenderHash(filepath.Join(journalDir, name)); h != "" {
			jstate.SetRenderHash(name, h)
		}
	}
}
