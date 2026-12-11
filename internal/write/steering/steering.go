//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package steering

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
)

// Created prints confirmation that a steering file was created.
//
// Parameters:
//   - cmd: Cobra command for output
//   - path: Path to the created file
func Created(cmd *cobra.Command, path string) {
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteSteeringCreated), path))
}

// AddModeHint prints a one-line hint explaining the
// default inclusion mode set by `ctx steering add`. Shown
// right after the Created line so the user immediately
// learns the vocabulary they just opted into.
//
// Parameters:
//   - cmd: Cobra command for output
func AddModeHint(cmd *cobra.Command) {
	cmd.Println(desc.Text(
		text.DescKeyWriteSteeringAddModeHint))
}

// Skipped prints that a steering file was skipped because it exists.
//
// Parameters:
//   - cmd: Cobra command for output
//   - path: Path to the existing file
func Skipped(cmd *cobra.Command, path string) {
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteSteeringSkipped), path))
}

// InitSummary prints the summary after steering init.
//
// Parameters:
//   - cmd: Cobra command for output
//   - created: Number of files created
//   - skipped: Number of files skipped
func InitSummary(cmd *cobra.Command, created, skipped int) {
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteSteeringInitSummary),
		created, skipped))
}

// NoFilesFound prints a message indicating no steering files exist.
//
// Parameters:
//   - cmd: Cobra command for output
func NoFilesFound(cmd *cobra.Command) {
	cmd.Println(desc.Text(text.DescKeyWriteSteeringNoFiles))
}

// FileEntry prints a single steering file entry with metadata.
//
// Parameters:
//   - cmd: Cobra command for output
//   - name: File name
//   - inclusion: Inclusion mode
//   - priority: Priority value
//   - tools: Comma-separated tool list or "all"
func FileEntry(
	cmd *cobra.Command, name, inclusion string,
	priority int, tools string,
) {
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteSteeringFileEntry),
		name, inclusion, priority, tools))
}

// FileCount prints the total steering file count.
//
// Parameters:
//   - cmd: Cobra command for output
//   - count: Number of steering files
func FileCount(cmd *cobra.Command, count int) {
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteSteeringFileCount), count))
}

// NoFilesMatch prints a message indicating no files match the prompt.
//
// Parameters:
//   - cmd: Cobra command for output
func NoFilesMatch(cmd *cobra.Command) {
	cmd.Println(desc.Text(text.DescKeyWriteSteeringNoMatch))
}

// PreviewHeader prints the header for steering preview output.
//
// Parameters:
//   - cmd: Cobra command for output
//   - prompt: The prompt being matched against
func PreviewHeader(cmd *cobra.Command, prompt string) {
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteSteeringPreviewHead),
		prompt))
	cmd.Println()
}

// PreviewEntry prints a single preview match entry.
//
// Parameters:
//   - cmd: Cobra command for output
//   - name: File name
//   - inclusion: Inclusion mode
//   - priority: Priority value
//   - tools: Comma-separated tool list or "all"
func PreviewEntry(
	cmd *cobra.Command, name, inclusion string,
	priority int, tools string,
) {
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteSteeringPreviewEntry),
		name, inclusion, priority, tools))
}

// PreviewCount prints the count of files that would be included.
//
// Parameters:
//   - cmd: Cobra command for output
//   - count: Number of matched files
func PreviewCount(cmd *cobra.Command, count int) {
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteSteeringPreviewCount),
		count))
}

// SyncWritten prints that a file was written during sync.
//
// Parameters:
//   - cmd: Cobra command for output
//   - name: Name of the written file
func SyncWritten(cmd *cobra.Command, name string) {
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteSteeringSyncWritten),
		name))
}

// SyncSkipped prints that a file was skipped during sync.
//
// Parameters:
//   - cmd: Cobra command for output
//   - name: Name of the skipped file
func SyncSkipped(cmd *cobra.Command, name string) {
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteSteeringSyncSkipped),
		name))
}

// SyncError prints a sync error.
//
// Parameters:
//   - cmd: Cobra command for output
//   - errMsg: The error message
func SyncError(cmd *cobra.Command, errMsg string) {
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteSteeringSyncError),
		errMsg))
}

// SyncDirect prints the polite-skip line for a tool that consumes
// steering via ctx agent (claude, codex) and needs no synced files.
//
// Parameters:
//   - cmd: The cobra command for output
//   - tool: The resolved tool identifier
func SyncDirect(cmd *cobra.Command, tool string) {
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteSteeringSyncDirect),
		tool))
}

// SyncOnDemand prints the polite-skip line for a tool that sees
// steering only when its agent runs ctx agent (freehand), so
// delivery is best-effort and there is nothing to sync.
//
// Parameters:
//   - cmd: The cobra command for output
//   - tool: The resolved tool identifier
func SyncOnDemand(cmd *cobra.Command, tool string) {
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteSteeringSyncOnDemand),
		tool))
}

// SyncSummary prints the sync summary with counts.
//
// Parameters:
//   - cmd: Cobra command for output
//   - written: Number of files written
//   - skipped: Number of files skipped
//   - errors: Number of errors
func SyncSummary(cmd *cobra.Command, written, skipped, errors int) {
	cmd.Println(fmt.Sprintf(
		desc.Text(text.DescKeyWriteSteeringSyncSummary),
		written, skipped, errors))
}
