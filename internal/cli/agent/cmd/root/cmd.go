//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package root

import (
	"time"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	coreHandover "github.com/ActiveMemory/ctx/internal/cli/agent/core/handover"
	coreHub "github.com/ActiveMemory/ctx/internal/cli/agent/core/hub"
	coreSteering "github.com/ActiveMemory/ctx/internal/cli/agent/core/steering"
	"github.com/ActiveMemory/ctx/internal/config/embed/cmd"
	"github.com/ActiveMemory/ctx/internal/config/embed/flag"
	cFlag "github.com/ActiveMemory/ctx/internal/config/flag"
	"github.com/ActiveMemory/ctx/internal/config/fmt"
	"github.com/ActiveMemory/ctx/internal/flagbind"
	"github.com/ActiveMemory/ctx/internal/rc"
)

// Cmd returns the "ctx agent" command for generating AI-ready context packets.
//
// The command reads context files from .context/ and outputs a concise packet
// optimized for AI consumption, including constitution rules, active tasks,
// conventions, recent decisions, steering files, and optional skill content.
//
// Flags:
//   - --budget: Token budget for the context packet (default 8000)
//   - --format: Output format, "md" for Markdown or "json" (default "md")
//   - --cooldown: Suppress repeated output within this duration (default 10m)
//   - --session: Session identifier for cooldown tombstone isolation
//   - --skill: Include named skill content in context packet
//   - --include-handover: Include the newest handover (default from
//     .ctxrc agent_include_handover)
//
// Returns:
//   - *cobra.Command: Configured agent command with flags registered
func Cmd() *cobra.Command {
	var (
		budget          int
		format          string
		cooldown        time.Duration
		session         string
		skillName       string
		includeShare    bool
		includeHandover bool
	)

	short, long := desc.Command(cmd.DescKeyAgent)

	c := &cobra.Command{
		Use:     cmd.UseAgent,
		Short:   short,
		Long:    long,
		Example: desc.Example(cmd.DescKeyAgent),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctxDir, ctxErr := rc.RequireContextDir()
			if ctxErr != nil {
				cmd.SilenceUsage = true
				return ctxErr
			}
			if !cmd.Flags().Changed(cFlag.Budget) {
				budget = rc.TokenBudget()
			}

			// Tier 6: Load applicable steering files.
			steeringBodies := coreSteering.LoadBodies()

			// Tier 7: Load skill content if --skill is provided.
			var skillBody string
			if skillName != "" {
				sk, loadErr := coreSteering.LoadSkill(skillName)
				if loadErr != nil {
					return loadErr
				}
				skillBody = sk
			}

			// Tier 8: Load ctx Hub entries using the already-resolved
			// ctxDir from the top-level RequireContextDir gate.
			var sharedBodies []string
			if includeShare {
				var hubErr error
				sharedBodies, hubErr = coreHub.LoadBodies(ctxDir)
				if hubErr != nil {
					return hubErr
				}
			}

			// Latest handover, only when asked for.
			if !cmd.Flags().Changed(cFlag.IncludeHandover) {
				includeHandover = rc.AgentIncludeHandover()
			}
			var handoverBody string
			if includeHandover {
				handoverBody = coreHandover.Load(ctxDir)
			}

			return Run(
				cmd, budget, format, cooldown, session,
				steeringBodies, skillBody, sharedBodies, handoverBody,
			)
		},
	}

	flagbind.IntFlag(
		c, &budget,
		cFlag.Budget, rc.DefaultTokenBudget,
		flag.DescKeyAgentBudget,
	)
	flagbind.StringFlagDefault(
		c, &format,
		cFlag.Format, fmt.FormatMarkdown,
		flag.DescKeyAgentFormat,
	)
	flagbind.DurationFlag(
		c, &cooldown,
		cFlag.Cooldown, time.Duration(rc.AgentCooldownMinutes())*time.Minute,
		flag.DescKeyAgentCooldown,
	)
	flagbind.StringFlag(
		c, &session,
		cFlag.Session, flag.DescKeyAgentSession,
	)
	flagbind.StringFlag(
		c, &skillName,
		cFlag.Skill, flag.DescKeyAgentSkill,
	)
	flagbind.BoolFlag(
		c, &includeShare,
		cFlag.IncludeHub,
		flag.DescKeyAgentIncludeHub,
	)
	flagbind.BoolFlag(
		c, &includeHandover,
		cFlag.IncludeHandover,
		flag.DescKeyAgentIncludeHandover,
	)

	return c
}
