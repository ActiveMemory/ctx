//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package freehand

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"

	cfgFreeHand "github.com/ActiveMemory/ctx/internal/config/freehand"
	errSetup "github.com/ActiveMemory/ctx/internal/err/setup"
)

// MergePostTurnHook merges a ctx-owned `hooks.post_turn` entry into
// a FreeHand `config.json` document.
//
// Semantics:
//   - Empty or whitespace-only input produces a new object with
//     `hooks.post_turn` set to a single ctx entry ([OutcomeCreated]).
//   - Non-empty input must decode to a JSON object, and any existing
//     `hooks` field must be null or a JSON object. Malformed JSON,
//     JSON `null`, arrays, primitives, or non-object `hooks` values
//     return an error without modifying the document.
//   - Bare string or single-object `hooks.post_turn` values are
//     normalized to a JSON array, preserving foreign entries in order.
//   - If an existing ctx-owned entry already matches command and
//     [cfgFreeHand.PostTurnTimeoutSec], returns nil bytes with
//     [OutcomeSkipped]. Otherwise refreshes it in place or appends
//     a new entry ([OutcomeMerged]).
//
// Parameters:
//   - existing: current config.json bytes (may be nil or whitespace)
//   - command: formatted `ctx system freehand-post-turn` shell command
//
// Returns:
//   - []byte: formatted JSON bytes, or nil when skipped or on error.
//     Only the `hooks.post_turn` value is rewritten; every other
//     member keeps its key order, numbers, and string escapes, and
//     the document is laid out the way FreeHand writes it
//     ([cfgFreeHand.ConfigIndent], trailing LF)
//   - Outcome: Created, Merged, or Skipped
//   - error: non-nil when existing JSON is invalid or non-object
func MergePostTurnHook(
	existing []byte, command string,
) ([]byte, Outcome, error) {
	doc := bytes.TrimSpace(existing)
	outcome := OutcomeMerged
	if len(doc) == 0 {
		doc = []byte(cfgFreeHand.EmptyConfig)
		outcome = OutcomeCreated
	}

	dec := json.NewDecoder(bytes.NewReader(doc))
	dec.UseNumber()
	var raw any
	if parseErr := dec.Decode(&raw); parseErr != nil {
		return nil, OutcomeSkipped, errSetup.ParseConfig(parseErr)
	}
	var extra any
	if extraErr := dec.Decode(&extra); !errors.Is(extraErr, io.EOF) {
		if extraErr == nil {
			extraErr = io.ErrUnexpectedEOF
		}
		return nil, OutcomeSkipped, errSetup.ParseConfig(extraErr)
	}
	cfg, ok := raw.(map[string]any)
	if !ok {
		return nil, OutcomeSkipped, errSetup.ConfigNotObject()
	}

	hooks, hooksErr := extractHooksMap(cfg)
	if hooksErr != nil {
		return nil, OutcomeSkipped, hooksErr
	}

	entries, normErr := normalizePostTurn(hooks[cfgFreeHand.KeyPostTurn])
	if normErr != nil {
		return nil, OutcomeSkipped, normErr
	}

	out, spliceErr := splicePostTurn(doc, cfg, entries, command)
	if spliceErr != nil {
		return nil, OutcomeSkipped, spliceErr
	}
	if out == nil {
		return nil, OutcomeSkipped, nil
	}
	return out, outcome, nil
}
