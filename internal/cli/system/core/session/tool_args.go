//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package session

import (
	"encoding/json"

	"github.com/ActiveMemory/ctx/internal/entity"
)

// toolArgsCommand returns the shell command in the toolArgs of a
// GitHub Copilot CLI tool event. GitHub types toolArgs unknown: it is
// read as an object, or as a string holding the JSON of one. Any other
// value gives "".
//
// Parameters:
//   - raw: The toolArgs value as sent
//
// Returns:
//   - string: The command, or "" when toolArgs carries none
func toolArgsCommand(raw json.RawMessage) string {
	var encoded string
	if json.Unmarshal(raw, &encoded) == nil {
		raw = []byte(encoded)
	}
	var args entity.ToolInput
	// Acceptable discard: toolArgs of a tool without a command, or of
	// a shape ctx does not know, leaves the command empty.
	_ = json.Unmarshal(raw, &args)
	return args.Command
}
