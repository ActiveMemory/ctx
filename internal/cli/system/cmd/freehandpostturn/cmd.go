//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package freehandpostturn

import (
	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	embedCmd "github.com/ActiveMemory/ctx/internal/config/embed/cmd"
	embFlag "github.com/ActiveMemory/ctx/internal/config/embed/flag"
	cFlag "github.com/ActiveMemory/ctx/internal/config/flag"
	"github.com/ActiveMemory/ctx/internal/flagbind"
)

// Cmd returns the "ctx system freehand-post-turn" hidden subcommand.
//
// Returns:
//   - *cobra.Command: Configured freehand-post-turn subcommand
func Cmd() *cobra.Command {
	var sessionID string

	short, long := desc.Command(embedCmd.DescKeySystemFreeHandPostTurn)

	c := &cobra.Command{
		Use:     embedCmd.UseSystemFreeHandPostTurn,
		Short:   short,
		Long:    long,
		Example: desc.Example(embedCmd.DescKeySystemFreeHandPostTurn),
		Hidden:  true,
		RunE: func(c *cobra.Command, _ []string) error {
			return Run(c, sessionID)
		},
	}

	flagbind.StringFlag(c, &sessionID,
		cFlag.SessionID, embFlag.DescKeySystemFreeHandPostTurnSessionId,
	)

	return c
}
