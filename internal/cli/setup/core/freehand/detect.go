//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package freehand

import (
	"os/exec"

	cfgFreeHand "github.com/ActiveMemory/ctx/internal/config/freehand"
)

// Detect probes the local FreeHand installation without modifying
// disk. Missing or unparseable configuration files degrade to unset
// signals; ConfigErr carries the error `ctx setup freehand --write`
// would stop on, from the same check [Deploy] runs.
//
// Parameters:
//   - projectRoot: working directory or repository path to look up
//     in FreeHand's `projects` trust map
//
// Returns:
//   - State: detected binary, hook, and project trust signals
func Detect(projectRoot string) State {
	_, lookErr := exec.LookPath(cfgFreeHand.BinaryName)
	_, planErr := planConfig()
	state := State{
		BinaryFound: lookErr == nil,
		ConfigErr:   planErr,
	}

	cfg, loaded := readConfigMap()
	if !loaded {
		return state
	}

	state.HookConfigured = postTurnConfigured(cfg)
	state.TrustState = trustForProject(cfg, projectRoot)
	return state
}
