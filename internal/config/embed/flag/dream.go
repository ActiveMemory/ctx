//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package flag

// DescKeys for dream command flags.
const (
	// DescKeyDreamMode is the description key for the dream --mode flag.
	DescKeyDreamMode = "dream.mode"
	// DescKeyDreamSource is the description key for the dream --source
	// flag.
	DescKeyDreamSource = "dream.source"
	// DescKeyDreamLookback is the description key for the dream
	// --lookback flag.
	DescKeyDreamLookback = "dream.lookback"
	// DescKeyDreamMax is the description key for the dream --max flag.
	DescKeyDreamMax = "dream.max"
	// DescKeyDreamBudget is the description key for the dream --budget
	// flag.
	DescKeyDreamBudget = "dream.budget"
	// DescKeyDreamAction is the description key for the dream amend
	// --action flag.
	DescKeyDreamAction = "dream.action"
	// DescKeyDreamNote is the description key for the dream disposition
	// --note flag.
	DescKeyDreamNote = "dream.note"
	// DescKeyDreamForce is the description key for the dream --force
	// flag that bypasses the opt-in/cadence trigger gate.
	DescKeyDreamForce = "dream.force"
	// DescKeyDreamJSONFile is the description key for the dream accept
	// and amend --json-file flag that completes an entry-backed
	// promote-* action from a draft.
	DescKeyDreamJSONFile = "dream.json-file"
	// DescKeyDreamFile is the description key for the dream accept and
	// amend --file flag that completes a promote, promote-skill, or
	// merge action from a finished artifact.
	DescKeyDreamFile = "dream.file"
	// DescKeyDreamDryRun is the description key for the dream accept
	// and amend --dry-run flag that previews the entry a draft adds.
	DescKeyDreamDryRun = "dream.dry-run"
)
