//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package freehand

import (
	"bytes"
	"encoding/json"
	"slices"

	cfgFreeHand "github.com/ActiveMemory/ctx/internal/config/freehand"
	"github.com/ActiveMemory/ctx/internal/config/token"
	errSetup "github.com/ActiveMemory/ctx/internal/err/setup"
)

// splicePostTurn upserts the ctx entry into `hooks.post_turn` of doc
// and rewrites only that value: every other member, and each foreign
// post_turn entry, keeps its key order, numbers, and string escapes,
// and [indentConfig] lays the result out the way FreeHand writes it.
//
// Parameters:
//   - doc: validated config object without surrounding whitespace
//   - cfg: doc decoded, with `hooks` null, absent, or an object
//   - entries: `hooks.post_turn` normalized by [normalizePostTurn]
//   - command: formatted `ctx system freehand-post-turn` shell command
//
// Returns:
//   - []byte: the formatted document, or nil when the ctx entry is
//     already current
//   - error: non-nil when doc cannot be scanned or encoded
func splicePostTurn(
	doc []byte, cfg map[string]any, entries []any, command string,
) ([]byte, error) {
	hooksObj := []byte(cfgFreeHand.EmptyConfig)
	var postTurn any
	if hooks, isObj := cfg[cfgFreeHand.KeyHooks].(map[string]any); isObj {
		val, hooksErr := memberValue(doc, cfgFreeHand.KeyHooks)
		if hooksErr != nil {
			return nil, errSetup.ParseConfig(hooksErr)
		}
		hooksObj, postTurn = val, hooks[cfgFreeHand.KeyPostTurn]
	}
	raw, rawErr := memberValue(hooksObj, cfgFreeHand.KeyPostTurn)
	if rawErr != nil {
		return nil, errSetup.ParseConfig(rawErr)
	}
	elems, elemsErr := postTurnElems(postTurn, raw)
	if elemsErr != nil {
		return nil, errSetup.ParseConfig(elemsErr)
	}
	entry, entryErr := marshalConfig(newHookEntry(command))
	if entryErr != nil {
		return nil, entryErr
	}
	updated, changed := upsertPostTurn(entries, elems, command, entry)
	if !changed {
		return nil, nil
	}
	list, listErr := marshalConfig(updated)
	if listErr != nil {
		return nil, listErr
	}
	hooksObj, setErr := setMember(hooksObj, cfgFreeHand.KeyPostTurn, list)
	if setErr != nil {
		return nil, errSetup.ParseConfig(setErr)
	}
	spliced, spliceErr := setMember(doc, cfgFreeHand.KeyHooks, hooksObj)
	if spliceErr != nil {
		return nil, errSetup.ParseConfig(spliceErr)
	}
	out, indentErr := indentConfig(spliced)
	if indentErr != nil {
		return nil, errSetup.MarshalHookConfig(indentErr)
	}
	return out, nil
}

// findMember scans the JSON object obj for its last member named key.
// The last one wins, as in encoding/json and FreeHand's json.loads.
//
// Parameters:
//   - obj: a valid JSON object without surrounding whitespace
//   - key: member name to find
//
// Returns:
//   - int: offset of the member's value in obj, or -1 when absent
//   - int: offset just past the member's value
//   - int: number of members in obj
//   - error: non-nil when obj cannot be scanned
func findMember(obj []byte, key string) (int, int, int, error) {
	dec := json.NewDecoder(bytes.NewReader(obj))
	if _, openErr := dec.Token(); openErr != nil {
		return 0, 0, 0, openErr
	}
	start, end, count := -1, 0, 0
	for ; dec.More(); count++ {
		name, nameErr := dec.Token()
		if nameErr != nil {
			return 0, 0, 0, nameErr
		}
		var val json.RawMessage
		if valErr := dec.Decode(&val); valErr != nil {
			return 0, 0, 0, valErr
		}
		if name == key {
			end = int(dec.InputOffset())
			start = end - len(val)
		}
	}
	return start, end, count, nil
}

// memberValue returns the raw value of the last member named key in
// the JSON object obj.
//
// Parameters:
//   - obj: a valid JSON object without surrounding whitespace
//   - key: member name to find
//
// Returns:
//   - []byte: the member's value bytes, or nil when absent
//   - error: non-nil when obj cannot be scanned
func memberValue(obj []byte, key string) ([]byte, error) {
	start, end, _, findErr := findMember(obj, key)
	if findErr != nil || start < 0 {
		return nil, findErr
	}
	return obj[start:end], nil
}

// setMember sets member key of the JSON object obj to val: it
// replaces the last such member's value in place, or appends the
// member when obj has none. Every other byte of obj is kept, so the
// user's key order, number literals, and string escapes survive.
//
// Parameters:
//   - obj: a valid JSON object without surrounding whitespace
//   - key: member name to set
//   - val: encoded JSON value
//
// Returns:
//   - []byte: the updated object
//   - error: non-nil when obj cannot be scanned
func setMember(obj []byte, key string, val []byte) ([]byte, error) {
	start, end, count, findErr := findMember(obj, key)
	if findErr != nil {
		return nil, findErr
	}
	if start >= 0 {
		return slices.Concat(obj[:start], val, obj[end:]), nil
	}
	name, nameErr := marshalConfig(key)
	if nameErr != nil {
		return nil, nameErr
	}
	member := slices.Concat(name, []byte(token.Colon), val)
	if count > 0 {
		member = slices.Concat([]byte(token.Comma), member)
	}
	closing := len(obj) - 1
	return slices.Concat(obj[:closing], member, obj[closing:]), nil
}

// postTurnElems splits the raw `hooks.post_turn` value into the raw
// bytes of each entry, parallel to [normalizePostTurn]'s result.
//
// Parameters:
//   - decoded: decoded `hooks.post_turn` value
//   - raw: the same value's bytes (nil when absent)
//
// Returns:
//   - []json.RawMessage: raw entry bytes
//   - error: non-nil when an array value cannot be split
func postTurnElems(decoded any, raw []byte) ([]json.RawMessage, error) {
	switch decoded.(type) {
	case nil:
		return nil, nil
	case []any:
		var elems []json.RawMessage
		if splitErr := json.Unmarshal(raw, &elems); splitErr != nil {
			return nil, splitErr
		}
		return elems, nil
	default:
		return []json.RawMessage{raw}, nil
	}
}

// indentConfig lays doc out the way FreeHand writes config.json:
// [cfgFreeHand.ConfigIndent] per level, with a trailing LF. Key order,
// number literals, and string escapes are kept.
//
// Parameters:
//   - doc: valid JSON document
//
// Returns:
//   - []byte: formatted JSON bytes
//   - error: non-nil when doc is not valid JSON
func indentConfig(doc []byte) ([]byte, error) {
	var buf bytes.Buffer
	if indentErr := json.Indent(
		&buf, doc, "", cfgFreeHand.ConfigIndent,
	); indentErr != nil {
		return nil, indentErr
	}
	buf.WriteString(token.NewlineLF)
	return buf.Bytes(), nil
}
