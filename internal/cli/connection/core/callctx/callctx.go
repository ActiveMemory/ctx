//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package callctx

import (
	"context"

	"github.com/spf13/cobra"
)

// From returns the context a hub call made on behalf of cmd runs
// under: the command's own context, so whoever executes the
// command can bound or cancel the call, or a background context
// when the command was not executed through cobra and has none.
//
// Parameters:
//   - cmd: the command making the hub call
//
// Returns:
//   - context.Context: never nil
func From(cmd *cobra.Command) context.Context {
	if ctx := cmd.Context(); ctx != nil {
		return ctx
	}
	return context.Background()
}
