//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package project

import (
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	"github.com/ActiveMemory/ctx/internal/cli/initialize/core/backup"
	"github.com/ActiveMemory/ctx/internal/cli/initialize/core/merge"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	"github.com/ActiveMemory/ctx/internal/config/fs"
	cfgProject "github.com/ActiveMemory/ctx/internal/config/project"
	"github.com/ActiveMemory/ctx/internal/config/token"
	errFs "github.com/ActiveMemory/ctx/internal/err/fs"
	ctxIo "github.com/ActiveMemory/ctx/internal/io"
	"github.com/ActiveMemory/ctx/internal/validate"
	"github.com/ActiveMemory/ctx/internal/write/initialize"
)

// WriteGettingStarted saves an anatomy preamble (what `.context/`
// is and how the project-root contract works), next-steps, and
// workflow-tips text to GETTING_STARTED.md in the project root.
// The file is the human's durable primer after running `ctx init`:
// the preamble names the contract so future readers know which
// directory rule is load-bearing. Like AGENTS.md and CLAUDE.md, a
// symlink or another non-regular file is refused before it is read
// (validate.ManagedTarget), so nothing is written through a link.
// An identical file (line endings aside) is left alone; a differing
// one is first copied to the run's backup directory, so `ctx init
// --merge` refreshes the primer without losing edits, and is
// rewritten with the line ending most of its lines use.
// Best-effort: a failure is reported as a non-fatal warning, since
// the next-steps were already printed to stdout.
//
// Parameters:
//   - cmd:       Cobra command for status output.
//   - backupDir: The run's backup directory (see backup.Dir).
func WriteGettingStarted(cmd *cobra.Command, backupDir string) {
	content := desc.Text(text.DescKeyWriteInitAnatomyPreamble) +
		token.NewlineLF +
		desc.Text(text.DescKeyWriteInitNextStepsBlock) +
		token.NewlineLF +
		desc.Text(text.DescKeyWriteInitWorkflowTips) +
		token.NewlineLF
	if _, targetErr := validate.ManagedTarget(
		cfgProject.GettingStarted,
	); targetErr != nil {
		initialize.InfoWarnNonFatal(cmd, cfgProject.GettingStarted, targetErr)
		return
	}
	existing, readErr := ctxIo.SafeReadUserFile(cfgProject.GettingStarted)
	if readErr != nil && !os.IsNotExist(readErr) {
		initialize.InfoWarnNonFatal(cmd, cfgProject.GettingStarted, readErr)
		return
	}
	if readErr == nil {
		lf := strings.NewReplacer(token.NewlineCRLF, token.NewlineLF)
		if lf.Replace(string(existing)) == lf.Replace(content) {
			initialize.InfoExistsSkipped(cmd, cfgProject.GettingStarted)
			return
		}
		if bkErr := backup.File(
			cmd, backupDir, cfgProject.GettingStarted, existing,
		); bkErr != nil {
			initialize.InfoWarnNonFatal(cmd, cfgProject.GettingStarted, bkErr)
			return
		}
		content = merge.ToLineEnding(
			content, merge.LineEnding(string(existing)),
		)
	}
	if writeErr := ctxIo.SafeWriteFile(
		cfgProject.GettingStarted, []byte(content), fs.PermFile,
	); writeErr != nil {
		initialize.InfoWarnNonFatal(cmd, cfgProject.GettingStarted,
			errFs.FileWrite(cfgProject.GettingStarted, writeErr))
		return
	}
	initialize.InfoGettingStartedSaved(cmd, cfgProject.GettingStarted)
}
