//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package blocknonpathctx

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	"github.com/ActiveMemory/ctx/internal/cli/system/core/message"
	"github.com/ActiveMemory/ctx/internal/cli/system/core/nudge"
	coreSession "github.com/ActiveMemory/ctx/internal/cli/system/core/session"
	"github.com/ActiveMemory/ctx/internal/config/agy"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	"github.com/ActiveMemory/ctx/internal/config/hook"
	"github.com/ActiveMemory/ctx/internal/config/regex"
	"github.com/ActiveMemory/ctx/internal/config/token"
	"github.com/ActiveMemory/ctx/internal/entity"
	"github.com/ActiveMemory/ctx/internal/notify"
	writeSetup "github.com/ActiveMemory/ctx/internal/write/setup"
)

// Run executes the block-non-path-ctx hook logic.
//
// Reads a hook input from stdin, checks the command against patterns
// that invoke ctx via relative paths, go run, or absolute paths
// instead of the PATH-installed binary, and emits a block response
// if matched.
//
// Parameters:
//   - cmd: Cobra command for output
//   - stdin: standard input for hook JSON
//
// Returns:
//   - error: Always nil (hook errors are non-fatal)
func Run(cmd *cobra.Command, stdin *os.File) error {
	input := coreSession.ReadInput(stdin)
	if coreSession.Agy() {
		defer writeSetup.EmitAgyAllow(cmd)
	}
	command := input.ToolInput.Command

	if command == "" {
		return nil
	}

	var variant, fallback string

	if regex.CtxRelativeStart.MatchString(command) ||
		regex.CtxRelativeSep.MatchString(command) {
		variant = hook.VariantDotSlash
		fallback = desc.Text(text.DescKeyBlockDotSlash)
	}

	if regex.CtxGoRun.MatchString(command) {
		variant = hook.VariantGoRun
		fallback = desc.Text(text.DescKeyBlockGoRun)
	}

	if variant == "" && (regex.CtxAbsoluteStart.MatchString(command) ||
		regex.AbsoluteSep.MatchString(command)) {
		if !regex.CtxTestException.MatchString(command) {
			variant = hook.VariantAbsolutePath
			fallback = desc.Text(text.DescKeyBlockAbsolutePath)
		}
	}

	var reason string
	if variant != "" {
		reason = message.Load(hook.BlockNonPathCtx, variant, nil, fallback)
	}

	if reason != "" {
		fullReason := reason + token.NewlineLF + token.NewlineLF +
			desc.Text(text.DescKeyBlockConstitutionSuffix)
		if coreSession.Agy() {
			writeSetup.EmitAgyDecision(
				cmd, agy.DecisionDeny, fullReason,
			)
			blockRef := notify.NewTemplateRef(
				hook.BlockNonPathCtx, variant, nil,
			)
			return nudge.Relay(
				fmt.Sprintf(
					desc.Text(text.DescKeyRelayPrefixFormat),
					hook.BlockNonPathCtx,
					desc.Text(text.DescKeyBlockNonPathRelayMessage),
				),
				input.SessionID, blockRef,
			)
		}
		var resp any = entity.BlockResponse{
			Decision: hook.DecisionBlock,
			Reason:   fullReason,
		}
		// toolArgs marks a GitHub Copilot CLI tool event, which reads
		// its own keys.
		if len(input.ToolArgs) > 0 {
			resp = entity.PermissionResponse{
				Decision: hook.DecisionDeny, Reason: fullReason,
			}
		}
		data, marshalErr := json.Marshal(resp)
		if marshalErr != nil {
			return marshalErr
		}
		writeSetup.BlockResponse(cmd, string(data))
		blockRef := notify.NewTemplateRef(hook.BlockNonPathCtx, variant, nil)
		return nudge.Relay(fmt.Sprintf(desc.Text(text.DescKeyRelayPrefixFormat),
			hook.BlockNonPathCtx, desc.Text(text.DescKeyBlockNonPathRelayMessage)),
			input.SessionID, blockRef,
		)
	}

	return nil
}
