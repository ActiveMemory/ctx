//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package budget

import (
	"time"

	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	"github.com/ActiveMemory/ctx/internal/cli/agent/core/extract"
	"github.com/ActiveMemory/ctx/internal/cli/agent/core/score"
	"github.com/ActiveMemory/ctx/internal/cli/agent/core/sort"
	cfgAgent "github.com/ActiveMemory/ctx/internal/config/agent"
	cfgCtx "github.com/ActiveMemory/ctx/internal/config/ctx"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	ctxToken "github.com/ActiveMemory/ctx/internal/context/token"
	"github.com/ActiveMemory/ctx/internal/entity"
	"github.com/ActiveMemory/ctx/internal/rc"
)

// AssemblePacket builds a context packet respecting the token budget.
//
// Allocation tiers:
//   - Tier 1 (always): constitution, read order, instruction
//   - Latest handover (15%, only when passed): see [FitHandover]
//   - Tier 2 (40%): active tasks
//   - Tier 3 (20%): conventions
//   - Tier 4+5 (remaining): decisions and learnings, scored by relevance
//   - Tier 6 (remaining after 4+5): steering files
//   - Tier 7 (remaining after 6): skill content (--skill flag)
//
// Parameters:
//   - ctx: Loaded context containing the files
//   - budget: Token budget to respect
//   - steeringBodies: Pre-filtered steering file bodies to include
//   - skillBody: Skill content to include (empty string if none)
//   - hubBodies: Shared hub entries to include (may be nil)
//   - handover: Optional newest handover headed by its source line
//
// Returns:
//   - *AssembledPacket: Assembled packet within budget
func AssemblePacket(
	ctx *entity.Context,
	budget int,
	steeringBodies []string,
	skillBody string,
	hubBodies []string,
	handover ...string,
) *AssembledPacket {
	now := time.Now()
	pkt := &AssembledPacket{
		Budget:      budget,
		Instruction: desc.Text(text.DescKeyAgentInstruction),
	}

	remaining := budget

	// Tier 1: Always included (constitution, read order, instruction)
	pkt.ReadOrder = sort.ReadOrder(ctx)
	pkt.Constitution = extract.ConstitutionRules(ctx)

	tier1Tokens := EstimateSliceTokens(pkt.ReadOrder) +
		EstimateSliceTokens(pkt.Constitution) +
		ctxToken.EstimateString(pkt.Instruction)
	remaining -= tier1Tokens

	if remaining <= 0 {
		pkt.TokensUsed = tier1Tokens
		return pkt
	}

	// Latest handover, when included (up to 15% of budget, clamped to
	// remaining, fitted section by section).
	var handoverTokens int
	if len(handover) > 0 && handover[0] != "" {
		handoverCap := min(
			int(float64(budget)*cfgAgent.HandoverBudgetPct), remaining,
		)
		pkt.Handover = FitHandover(handover[0], handoverCap)
		if pkt.Handover != "" {
			handoverTokens = ctxToken.EstimateString(pkt.Handover)
			remaining -= handoverTokens
			if remaining <= 0 {
				pkt.TokensUsed = budget - remaining
				return pkt
			}
		}
	}

	// Tier 2: Tasks (up to 40% of the original budget, but never more
	// than what is left — clamping to remaining keeps task + convention
	// percentages that sum past 1.0 from overrunning the budget).
	taskCap := min(int(float64(budget)*rc.TaskBudgetPct()), remaining)
	allTasks := extract.ActiveTasks(ctx)
	pkt.Tasks = FitItems(allTasks, taskCap)
	taskTokens := EstimateSliceTokens(pkt.Tasks)
	remaining -= taskTokens

	if remaining <= 0 {
		pkt.TokensUsed = budget - remaining
		return pkt
	}

	// Tier 3: Conventions (up to 20% of the original budget, clamped to
	// remaining for the same overrun-prevention reason as Tier 2).
	convCap := min(int(float64(budget)*rc.ConventionBudgetPct()), remaining)
	allConventions := ExtractAllConventions(ctx)
	pkt.Conventions = FitItems(allConventions, convCap)
	convTokens := EstimateSliceTokens(pkt.Conventions)
	remaining -= convTokens

	if remaining <= 0 {
		pkt.TokensUsed = budget - remaining
		return pkt
	}

	// Extract keywords from tasks for relevance scoring
	keywords := score.ExtractTaskKeywords(pkt.Tasks)

	// Tier 4+5: Decisions + Learnings (share remaining budget)
	decisionBlocks := ParseEntryBlocks(ctx, cfgCtx.Decision)
	learningBlocks := ParseEntryBlocks(ctx, cfgCtx.Learning)

	scoredDecisions := score.All(decisionBlocks, keywords, now)
	scoredLearnings := score.All(learningBlocks, keywords, now)

	// Split the remaining budget: proportional to content size, minimum 30% each
	decTokens, learnTokens := Split(
		remaining, scoredDecisions, scoredLearnings,
	)

	pkt.Decisions, pkt.Summaries = FillSection(scoredDecisions, decTokens)

	var learnSummaries []string
	pkt.Learnings, learnSummaries = FillSection(scoredLearnings, learnTokens)
	pkt.Summaries = append(pkt.Summaries, learnSummaries...)

	usedSoFar := tier1Tokens + handoverTokens + taskTokens + convTokens +
		EstimateSliceTokens(pkt.Decisions) +
		EstimateSliceTokens(pkt.Learnings) +
		EstimateSliceTokens(pkt.Summaries)
	remaining = budget - usedSoFar

	// Tier 6: Steering files (from remaining budget)
	if remaining > 0 && len(steeringBodies) > 0 {
		pkt.Steering = FitItems(steeringBodies, remaining)
		steeringTokens := EstimateSliceTokens(pkt.Steering)
		remaining -= steeringTokens
		usedSoFar += steeringTokens
	}

	// Tier 7: Skill content (from remaining budget)
	if remaining > 0 && skillBody != "" {
		skillTokens := ctxToken.EstimateString(skillBody)
		if skillTokens <= remaining {
			pkt.Skill = skillBody
			remaining -= skillTokens
			usedSoFar += skillTokens
		}
	}

	// Tier 8: ctx Hub entries (from remaining budget)
	if remaining > 0 && len(hubBodies) > 0 {
		pkt.Hub = FitItems(hubBodies, remaining)
		hubTokens := EstimateSliceTokens(pkt.Hub)
		usedSoFar += hubTokens
	}

	pkt.TokensUsed = usedSoFar

	return pkt
}
