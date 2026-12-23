//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package publish

import (
	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/cli/connection/core/callctx"
	connectCfg "github.com/ActiveMemory/ctx/internal/cli/connection/core/config"
	cfgWarn "github.com/ActiveMemory/ctx/internal/config/warn"
	"github.com/ActiveMemory/ctx/internal/hub"
	logWarn "github.com/ActiveMemory/ctx/internal/log/warn"
	writeConnect "github.com/ActiveMemory/ctx/internal/write/connect"
)

// Run publishes local entries to the hub.
//
// Currently publishes entries passed as arguments.
// Future: read from local context files with --new flag.
//
// Parameters:
//   - cmd: cobra command for output
//   - entries: entries to publish
//
// Returns:
//   - error: non-nil if config load or publish fails
func Run(
	cmd *cobra.Command, entries []hub.PublishEntry,
) error {
	cfg, loadErr := connectCfg.Load()
	if loadErr != nil {
		return loadErr
	}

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

	_, pubErr := client.Publish(
		callctx.From(cmd), entries,
	)
	if pubErr != nil {
		return pubErr
	}

	writeConnect.Published(cmd, len(entries))
	return nil
}
