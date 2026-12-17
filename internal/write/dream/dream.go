//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package dream

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	cfgDream "github.com/ActiveMemory/ctx/internal/config/dream"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	cfgToken "github.com/ActiveMemory/ctx/internal/config/token"
	engine "github.com/ActiveMemory/ctx/internal/dream"
	"github.com/ActiveMemory/ctx/internal/sanitize"
)

// Nothing prints the empty-delta message and is the no-work exit.
//
// Parameters:
//   - cmd: cobra command for output. Nil is a no-op.
func Nothing(cmd *cobra.Command) {
	if cmd == nil {
		return
	}
	cmd.Println(desc.Text(text.DescKeyWriteDreamNothing))
}

// Locked prints the lock-held message for the exit-0 path.
//
// Parameters:
//   - cmd: cobra command for output. Nil is a no-op.
func Locked(cmd *cobra.Command) {
	if cmd == nil {
		return
	}
	cmd.Println(desc.Text(text.DescKeyWriteDreamLocked))
}

// Digest prints the post-pass counts digest.
//
// Parameters:
//   - cmd: cobra command for output. Nil is a no-op.
//   - sources: number of sources processed this pass.
//   - proposals: number of valid proposals the executor wrote.
func Digest(cmd *cobra.Command, sources, proposals int) {
	if cmd == nil {
		return
	}
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteDreamDigest), sources, proposals,
	))
}

// Failmark prints the fail-loud failmark-written notice.
//
// Parameters:
//   - cmd: cobra command for output. Nil is a no-op.
//   - path: the failmark file path.
func Failmark(cmd *cobra.Command, path string) {
	if cmd == nil {
		return
	}
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteDreamFailmark), sanitize.Line(path, 0),
	))
}

// ReviewNone prints the no-pending-proposals review message.
//
// Parameters:
//   - cmd: cobra command for output. Nil is a no-op.
func ReviewNone(cmd *cobra.Command) {
	if cmd == nil {
		return
	}
	cmd.Println(desc.Text(text.DescKeyWriteDreamReviewNone))
}

// Review renders the pending proposals substance-forward: a header
// with the count, then each proposal's id/status/action/confidence,
// targets, the frozen digest copies an episode proposal cites,
// evidence, rationale, and optional draft hint.
//
// Single-line metadata fields (id, status, action, confidence,
// targets, and snapshot paths) are flattened through sanitize.Line so
// control characters and line breaks cannot forge review lines.
// Evidence, rationale, and draft hint are executor-written free text
// derived from untrusted sources, so each renders inside the
// untrusted envelope (engine.WrapUntrusted) for the reviewing agent,
// with terminal control characters stripped.
//
// Parameters:
//   - cmd: cobra command for output. Nil is a no-op.
//   - proposals: the pending proposals to render.
func Review(cmd *cobra.Command, proposals []engine.Proposal) {
	if cmd == nil {
		return
	}
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteDreamReviewHeader), len(proposals),
	))
	for _, p := range proposals {
		cmd.Println(fmt.Sprintf(
			desc.Text(text.DescKeyWriteDreamReviewID),
			sanitize.Line(p.ID, 0),
			sanitize.Line(p.Status, 0),
			sanitize.Line(p.Action, 0),
			sanitize.Line(p.Confidence, 0),
		))
		cmd.Println(fmt.Sprintf(
			desc.Text(text.DescKeyWriteDreamReviewTargets),
			sanitize.Line(strings.Join(p.Targets, cfgToken.CommaSpace), 0),
		))
		if snaps := engine.EvidenceSnapshots(p); len(snaps) > 0 {
			cmd.Println(fmt.Sprintf(
				desc.Text(text.DescKeyWriteDreamReviewSnapshot),
				sanitize.Line(strings.Join(snaps, cfgToken.CommaSpace), 0),
			))
		}
		cmd.Println(fmt.Sprintf(
			desc.Text(text.DescKeyWriteDreamReviewEvidence),
			engine.WrapUntrusted(sanitize.StripControl(p.Evidence)),
		))
		cmd.Println(fmt.Sprintf(
			desc.Text(text.DescKeyWriteDreamReviewRationale),
			engine.WrapUntrusted(sanitize.StripControl(p.Rationale)),
		))
		hint := engine.WrapUntrusted(sanitize.StripControl(p.DraftHint))
		if hint != "" {
			cmd.Println(fmt.Sprintf(
				desc.Text(text.DescKeyWriteDreamReviewDraftHint), hint,
			))
		}
	}
}

// Disposition prints the confirmation for a recorded decision: the
// action applied for an accept or an amend, or the rejection.
//
// Parameters:
//   - cmd: cobra command for output. Nil is a no-op.
//   - id: the proposal ID.
//   - decision: the recorded review decision.
//   - res: the apply result naming the action recorded.
func Disposition(
	cmd *cobra.Command, id string,
	decision cfgDream.Decision, res engine.ApplyResult,
) {
	if cmd == nil {
		return
	}
	cleanID := sanitize.Line(id, 0)
	cleanAction := sanitize.Line(res.Action, 0)
	switch decision {
	case cfgDream.DecisionRejected:
		cmd.Println(fmt.Sprintf(
			desc.Text(text.DescKeyWriteDreamRejected), cleanID,
		))
	case cfgDream.DecisionAmended:
		cmd.Println(fmt.Sprintf(
			desc.Text(text.DescKeyWriteDreamAmended), cleanID, cleanAction,
		))
	default:
		cmd.Println(fmt.Sprintf(
			desc.Text(text.DescKeyWriteDreamAccepted), cleanID, cleanAction,
		))
	}
}

// Preview prints the entry a draft would add, under a header naming
// the proposal and the context file. Nothing is written or recorded.
//
// Parameters:
//   - cmd: cobra command for output. Nil is a no-op.
//   - id: the proposal ID.
//   - file: the context file the entry would be added to.
//   - formatted: the entry block exactly as it would be appended.
func Preview(cmd *cobra.Command, id, file, formatted string) {
	if cmd == nil {
		return
	}
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteDreamPreview),
		sanitize.Line(id, 0), sanitize.Line(file, 0),
	))
	cmd.Print(formatted)
}

// DroppedProposal prints the notice for one invalid proposal the pass
// dropped from its run.
//
// Parameters:
//   - cmd: cobra command for output. Nil is a no-op.
//   - reason: the validation error naming the proposal and field.
func DroppedProposal(cmd *cobra.Command, reason error) {
	if cmd == nil {
		return
	}
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteDreamDroppedProposal),
		sanitize.Line(reason.Error(), 0),
	))
}

// FailedRun prints where a failed pass kept its run directory.
//
// Parameters:
//   - cmd: cobra command for output. Nil is a no-op.
//   - path: the run directory under dreams/failed/.
func FailedRun(cmd *cobra.Command, path string) {
	if cmd == nil {
		return
	}
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteDreamFailedRun), sanitize.Line(path, 0),
	))
}
