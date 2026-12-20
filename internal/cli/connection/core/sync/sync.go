//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package sync

import (
	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/cli/connection/core/callctx"
	connectCfg "github.com/ActiveMemory/ctx/internal/cli/connection/core/config"
	"github.com/ActiveMemory/ctx/internal/cli/connection/core/render"
	cfgWarn "github.com/ActiveMemory/ctx/internal/config/warn"
	"github.com/ActiveMemory/ctx/internal/hub"
	logWarn "github.com/ActiveMemory/ctx/internal/log/warn"
	writeConnect "github.com/ActiveMemory/ctx/internal/write/connect"
)

// Run syncs entries from the hub to .context/hub/.
//
// Loads connection config, pulls entries since last sync,
// renders them as markdown, and updates sync state.
//
// Parameters:
//   - cmd: cobra command for output
//
// Returns:
//   - error: non-nil if config, sync, or write fails
func Run(cmd *cobra.Command) error {
	cfg, loadErr := connectCfg.Load()
	if loadErr != nil {
		return loadErr
	}

	syncState, releaseLock, stateErr := loadState()
	if stateErr != nil {
		return stateErr
	}
	defer releaseLock()

	client, dialErr := hub.NewClient(
		cfg.HubAddr, cfg.Token,
	)
	if dialErr != nil {
		return dialErr
	}
	defer func() {
		if cerr := client.Close(); cerr != nil {
			logWarn.Warn(cfgWarn.CloseHubClient, cerr)
		}
	}()

	entries, syncErr := client.Sync(
		callctx.From(cmd),
		cfg.Types,
		syncState.LastSequence,
	)
	if syncErr != nil {
		return syncErr
	}

	if len(entries) == 0 {
		writeConnect.Synced(cmd, 0)
		return nil
	}

	if writeErr := render.WriteEntries(entries); writeErr != nil {
		return writeErr
	}

	syncState.LastSequence = entries[len(entries)-1].Sequence
	if saveErr := saveState(syncState); saveErr != nil {
		return saveErr
	}

	writeConnect.Synced(cmd, len(entries))
	return nil
}
