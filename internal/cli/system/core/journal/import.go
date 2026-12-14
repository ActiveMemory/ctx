//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package journal

import (
	"os"

	cfgFlag "github.com/ActiveMemory/ctx/internal/config/flag"
	cfgJournal "github.com/ActiveMemory/ctx/internal/config/journal"
	execDaemon "github.com/ActiveMemory/ctx/internal/exec/daemon"
)

// StartImport launches `ctx journal import --all --yes` as a detached
// process in the current working directory and returns without
// waiting. It re-executes the running binary, so no PATH lookup is
// involved.
//
// Returns:
//   - error: executable lookup or process start failure
func StartImport() error {
	bin, exeErr := os.Executable()
	if exeErr != nil {
		return exeErr
	}
	_, startErr := execDaemon.Start(bin, []string{
		cfgJournal.ArgJournal, cfgJournal.ArgImport,
		cfgFlag.PrefixLong + cfgFlag.All,
		cfgFlag.PrefixLong + cfgFlag.Yes,
	})
	return startErr
}
