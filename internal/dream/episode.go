//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package dream

import (
	cfgDream "github.com/ActiveMemory/ctx/internal/config/dream"
	"github.com/ActiveMemory/ctx/internal/entity"
)

// BuildEpisodeDigest distills a parsed conversation session into a
// deterministic, sanitized EpisodeDigest suitable for dreams/episodes/
// storage and cross-session clustering.
//
// Parameters:
//   - sess: parsed conversation session (nil returns an empty digest
//     and false)
//   - opts: path redaction roots and optional .context/journal/ directory
//
// Returns:
//   - EpisodeDigest: populated, redacted digest of session metadata,
//     friction chains, high-churn files, user corrections, and green
//     verification commands
//   - bool: true when at least one actionable signal (friction chain,
//     high-churn file, or user correction) was extracted
func BuildEpisodeDigest(
	sess *entity.Session, opts EpisodeOpts,
) (EpisodeDigest, bool) {
	if sess == nil {
		return EpisodeDigest{}, false
	}

	events := correlateToolEvents(sess.Messages, opts)
	chains, churn, verifyCmds := analyzeToolEvents(events, opts)
	corrections := extractUserCorrections(sess.Messages, opts)

	digest := EpisodeDigest{
		SchemaVersion:        cfgDream.EpisodeSchemaVersion,
		SessionID:            sess.ID,
		Tool:                 sess.Tool,
		StartedAt:            sess.StartTime,
		DurationSec:          sessionDurationSec(sess),
		Branch:               sess.GitBranch,
		WrappedUp:            sessionWrappedUp(sess),
		FirstUserGoal:        extractFirstUserGoal(sess, opts),
		JournalEnrichment:    loadJournalEnrichment(sess.ID, opts),
		FrictionChains:       chains,
		HighChurnFiles:       churn,
		UserCorrections:      corrections,
		VerificationCommands: verifyCmds,
	}

	hasSignal := len(digest.FrictionChains) > 0 ||
		len(digest.HighChurnFiles) > 0 ||
		len(digest.UserCorrections) > 0
	return digest, hasSignal
}
