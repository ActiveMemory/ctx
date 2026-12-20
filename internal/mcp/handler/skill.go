//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package handler

import (
	coreSteering "github.com/ActiveMemory/ctx/internal/cli/agent/core/steering"
	"github.com/ActiveMemory/ctx/internal/entity"
)

// SkillGet returns the body of one installed skill, the same
// text `ctx agent --skill` adds to the packet.
//
// Parameters:
//   - d: runtime dependencies (unused, kept for signature uniformity)
//   - name: skill name, as listed by ctx_skill_list
//
// Returns:
//   - string: the skill body
//   - error: skill not found or load error
func SkillGet(_ *entity.MCPDeps, name string) (string, error) {
	return coreSteering.LoadSkill(name)
}
