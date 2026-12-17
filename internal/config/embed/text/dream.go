//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package text

// DescKeys for ctx-dream user-facing write output.
const (
	// DescKeyWriteDreamNothing is the text key for the empty-delta
	// "nothing to dream" message.
	DescKeyWriteDreamNothing = "write.dream-nothing"
	// DescKeyWriteDreamLocked is the text key for the lock-held
	// exit-0 message.
	DescKeyWriteDreamLocked = "write.dream-locked"
	// DescKeyWriteDreamDigest is the text key for the post-pass
	// counts digest.
	DescKeyWriteDreamDigest = "write.dream-digest"
	// DescKeyWriteDreamFailmark is the text key for the fail-loud
	// failmark-written message.
	DescKeyWriteDreamFailmark = "write.dream-failmark"
	// DescKeyWriteDreamDroppedProposal is the text key for the notice
	// that one invalid proposal was dropped from a run.
	DescKeyWriteDreamDroppedProposal = "write.dream-dropped-proposal"
	// DescKeyWriteDreamFailedRun is the text key for the notice naming
	// where a failed pass kept its run directory.
	DescKeyWriteDreamFailedRun = "write.dream-failed-run"
	// DescKeyWriteDreamReviewNone is the text key for the no-pending
	// review message.
	DescKeyWriteDreamReviewNone = "write.dream-review-none"
	// DescKeyWriteDreamReviewHeader is the text key for the pending
	// review header with count.
	DescKeyWriteDreamReviewHeader = "write.dream-review-header"
	// DescKeyWriteDreamReviewID is the text key for a proposal's
	// id/status/action/confidence line.
	DescKeyWriteDreamReviewID = "write.dream-review-id"
	// DescKeyWriteDreamReviewTargets is the text key for a proposal's
	// targets line.
	DescKeyWriteDreamReviewTargets = "write.dream-review-targets"
	// DescKeyWriteDreamReviewSnapshot is the text key for the line
	// naming the frozen digest copies an episode proposal cites.
	DescKeyWriteDreamReviewSnapshot = "write.dream-review-snapshot"
	// DescKeyWriteDreamReviewEvidence is the text key for a
	// proposal's evidence line.
	DescKeyWriteDreamReviewEvidence = "write.dream-review-evidence"
	// DescKeyWriteDreamReviewRationale is the text key for a
	// proposal's rationale line.
	DescKeyWriteDreamReviewRationale = "write.dream-review-rationale"
	// DescKeyWriteDreamReviewDraftHint is the text key for a
	// proposal's optional draft-hint line.
	DescKeyWriteDreamReviewDraftHint = "write.dream-review-draft-hint"
	// DescKeyWriteDreamAccepted is the text key for the accepted
	// mechanical disposition confirmation.
	DescKeyWriteDreamAccepted = "write.dream-accepted"
	// DescKeyWriteDreamRejected is the text key for the rejected
	// confirmation.
	DescKeyWriteDreamRejected = "write.dream-rejected"
	// DescKeyWriteDreamAmended is the text key for the amended
	// disposition confirmation.
	DescKeyWriteDreamAmended = "write.dream-amended"
	// DescKeyWriteDreamPreview is the text key for the header of a
	// dry-run preview of the entry a draft would add.
	DescKeyWriteDreamPreview = "write.dream-preview"
)
