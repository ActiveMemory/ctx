//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package text

// DescKeys for agent context.
const (
	// DescKeyAgentInstruction is the text key for agent instruction messages.
	DescKeyAgentInstruction = "agent.instruction"
	// DescKeyAgentPacketTitle is the text key for agent packet title messages.
	DescKeyAgentPacketTitle = "agent.packet-title"
	// DescKeyAgentPacketMeta is the text key for agent packet meta messages.
	DescKeyAgentPacketMeta = "agent.packet-meta"
	// DescKeyAgentSectionReadOrder is the text key for agent section read order
	// messages.
	DescKeyAgentSectionReadOrder = "agent.section-read-order"
	// DescKeyAgentSectionConstitution is the text key for agent section
	// constitution messages.
	DescKeyAgentSectionConstitution = "agent.section-constitution"
	// DescKeyAgentSectionHandover is the text key for agent section
	// handover messages.
	DescKeyAgentSectionHandover = "agent.section-handover"
	// DescKeyAgentHandoverTruncated is the text key for the truncation
	// notice appended when a handover exceeds its budget cap.
	DescKeyAgentHandoverTruncated = "agent.handover-truncated"
	// DescKeyAgentHandoverSource is the text key for the source line
	// (file, generation time, branch, commit) that heads the handover.
	DescKeyAgentHandoverSource = "agent.handover-source"
	// DescKeyAgentHandoverHeadMoved is the text key for the source-line
	// note that HEAD has moved past the handover's commit.
	DescKeyAgentHandoverHeadMoved = "agent.handover-head-moved"
	// DescKeyAgentSectionTasks is the text key for agent section tasks messages.
	DescKeyAgentSectionTasks = "agent.section-tasks"
	// DescKeyAgentSectionConventions is the text key for agent section
	// conventions messages.
	DescKeyAgentSectionConventions = "agent.section-conventions"
	// DescKeyAgentSectionDecisions is the text key for agent section decisions
	// messages.
	DescKeyAgentSectionDecisions = "agent.section-decisions"
	// DescKeyAgentSectionLearnings is the text key for agent section learnings
	// messages.
	DescKeyAgentSectionLearnings = "agent.section-learnings"
	// DescKeyAgentSectionSummaries is the text key for agent section summaries
	// messages.
	DescKeyAgentSectionSummaries = "agent.section-summaries"

	// DescKeyAgentSectionSteering is the text key for agent section steering
	// messages.
	DescKeyAgentSectionSteering = "agent.section-steering"
	// DescKeyAgentSectionSkill is the text key for agent section skill messages.
	DescKeyAgentSectionSkill = "agent.section-skill"

	// DescKeyWriteAgentBulletItem is the text key for write agent bullet item
	// messages.
	DescKeyWriteAgentBulletItem = "write.agent-bullet-item"
	// DescKeyWriteAgentNumberedItem is the text key for write agent numbered item
	// messages.
	DescKeyWriteAgentNumberedItem = "write.agent-numbered-item"
)
