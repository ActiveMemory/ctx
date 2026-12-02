//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package opencode

// majorSource records how setup chose the OpenCode major version.
type majorSource int

const (
	// sourceDetected: `opencode --version` on PATH answered.
	sourceDetected majorSource = iota
	// sourceOverride: cfgHook.EnvOpenCodeMajor named the version.
	sourceOverride
	// sourceKept: nothing answered, and the plugin already deployed
	// in this project is the OpenCode 2 one, so that generation is
	// kept.
	sourceKept
	// sourceAssumed: nothing answered; OpenCode 1 is assumed.
	sourceAssumed
)

// resolution is the outcome of choosing which OpenCode generation
// setup deploys for.
//
// Fields:
//   - deploy: cfgHook.OpenCodeMajorV1 or cfgHook.OpenCodeMajorV2
//   - installed: Major the binary reported; set only when source is
//     sourceDetected
//   - source: How the generation was chosen
//   - probeErr: Why `opencode --version` gave no version; set only
//     when source is sourceKept or sourceAssumed and the probe failed
type resolution struct {
	deploy    int
	installed int
	source    majorSource
	probeErr  error
}

// merge is what mergeServer changed in a decoded opencode.json.
//
// Fields:
//   - written: The legacy mcp.ctx entry was added or updated
//   - duplicateRemoved: A ctx entry in OpenCode 2's mcp.servers
//     container was removed
type merge struct {
	written          bool
	duplicateRemoved bool
}

// changed reports whether the config must be rewritten.
//
// Returns:
//   - bool: True when mergeServer altered the config
func (m merge) changed() bool {
	return m.written || m.duplicateRemoved
}
