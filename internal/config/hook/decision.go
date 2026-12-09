//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package hook

// Hook decision constants: JSON values returned by PreToolUse hooks.
const (
	// DecisionBlock is the decision value that prevents tool execution.
	DecisionBlock = "block"
	// DecisionDeny is the permissionDecision value that prevents tool
	// execution in GitHub Copilot CLI's preToolUse.
	DecisionDeny = "deny"
)
