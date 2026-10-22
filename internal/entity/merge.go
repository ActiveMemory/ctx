//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package entity

// MergeParams holds configuration for create-or-merge file operations.
//
// Fields:
//   - Filename: Target file name
//   - MarkerStart: Merge region start marker
//   - MarkerEnd: Merge region end marker
//   - TemplateContent: Embedded template bytes to merge
//   - Force: Replace an existing ctx block (after a backup) unless
//     it already matches the template
//   - AutoMerge: Merge without user confirmation
//   - NoPrompt: Without AutoMerge, skip a file that has no ctx
//     markers instead of asking (nobody can answer: a --caller run)
//   - ConfirmPrompt: Prompt text for interactive confirmation
//   - UpdateTextKey: Text key for the update message
//   - BackupDir: Directory that receives the backup of a file
//     before it is rewritten, as <file>.bak (ctx init's per-run
//     .context/.backup-init-<UTC-ISO>/); empty puts a timestamped
//     .bak next to the file (ctx setup before ctx init has created
//     .context/)
type MergeParams struct {
	Filename        string
	MarkerStart     string
	MarkerEnd       string
	TemplateContent []byte
	Force           bool
	AutoMerge       bool
	NoPrompt        bool
	ConfirmPrompt   string
	UpdateTextKey   string
	BackupDir       string
}
