//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package freehand

// State summarizes the read-only FreeHand environment signals
// reported by `ctx setup freehand`.
//
// Fields:
//   - BinaryFound: true when `freehand` was located on PATH
//   - HookConfigured: true when config.json contains a ctx-owned
//     post_turn hook entry
//   - TrustState: FreeHand projects trust level ("trusted",
//     "untrusted", or "" when unset)
//   - ConfigErr: why `ctx setup freehand --write` cannot update
//     config.json, or nil when it can
type State struct {
	BinaryFound    bool
	HookConfigured bool
	TrustState     string
	ConfigErr      error
}

// Outcome reports what [MergePostTurnHook] decided for a
// FreeHand configuration document.
type Outcome int

const (
	// OutcomeCreated means there was no existing content and a
	// new configuration document was generated.
	OutcomeCreated Outcome = iota
	// OutcomeMerged means existing content was combined with or
	// refreshed for the ctx post_turn hook entry.
	OutcomeMerged
	// OutcomeSkipped means an identical ctx post_turn hook entry
	// already exists and nothing should be written.
	OutcomeSkipped
)

// configPlan is FreeHand's `config.json` with the ctx `post_turn`
// hook merged in memory; nothing has been written yet.
//
// Fields:
//   - target: absolute path to config.json
//   - exists: true when config.json is already a regular file
//   - merged: bytes to write (nil when the outcome is
//     [OutcomeSkipped])
//   - outcome: what [MergePostTurnHook] decided
type configPlan struct {
	target  string
	exists  bool
	merged  []byte
	outcome Outcome
}
