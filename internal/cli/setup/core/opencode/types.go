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
type resolution struct {
	deploy    int
	installed int
	source    majorSource
}
