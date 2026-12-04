//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package opencode

import (
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	cfgHook "github.com/ActiveMemory/ctx/internal/config/hook"
	"github.com/ActiveMemory/ctx/internal/config/regex"
	errSetup "github.com/ActiveMemory/ctx/internal/err/setup"
	execOpenCode "github.com/ActiveMemory/ctx/internal/exec/opencode"
	writeSetup "github.com/ActiveMemory/ctx/internal/write/setup"
)

// probeVersion runs `opencode --version` and returns its output. A
// package variable so tests can stub the probe without an OpenCode
// install on PATH.
var probeVersion = func() (string, error) {
	return execOpenCode.Version(
		cfgHook.OpenCodeVersionProbeTimeout * time.Second,
	)
}

// parseMajor extracts the major version from `opencode --version`
// output.
//
// Parameters:
//   - out: Raw version output
//
// A preview-channel stamp ("0.0.0-beta-17404") names no major: both
// OpenCode generations publish previews under it, so it reads as not
// detected and the fallbacks in resolveMajor decide.
//
// Returns:
//   - int: Major version
//   - bool: False when no version number, or only a preview stamp, is
//     present
func parseMajor(out string) (int, bool) {
	if regex.OpenCodePreviewVersion.MatchString(out) {
		return 0, false
	}
	match := regex.OpenCodeVersion.FindStringSubmatch(out)
	if match == nil {
		return 0, false
	}
	major, convErr := strconv.Atoi(match[1])
	if convErr != nil {
		return 0, false
	}
	return major, true
}

// deployMajor maps an installed OpenCode major version to the plugin
// generation setup deploys. A future major gets the newest known
// plugin rather than the oldest: it is likelier to share OpenCode 2's
// API than OpenCode 1's.
//
// Parameters:
//   - major: Installed OpenCode major version
//
// Returns:
//   - int: cfgHook.OpenCodeMajorV1 or cfgHook.OpenCodeMajorV2
func deployMajor(major int) int {
	if major >= cfgHook.OpenCodeMajorV2 {
		return cfgHook.OpenCodeMajorV2
	}
	return cfgHook.OpenCodeMajorV1
}

// resolveMajor decides which OpenCode generation to deploy for, in
// this order: an explicit cfgHook.EnvOpenCodeMajor override; the
// version the OpenCode binary on PATH reports; the generation of the
// plugin an earlier setup run deployed in this project, so a run that
// cannot detect OpenCode does not downgrade a working OpenCode 2
// setup;
// and last OpenCode 1, the generation ctx shipped before version
// detection existed.
//
// Returns:
//   - resolution: Generation to deploy for and how it was chosen
//   - error: Non-nil when the override names an unsupported version
func resolveMajor() (resolution, error) {
	// An empty override reads as unset, per the shell convention.
	raw := os.Getenv(cfgHook.EnvOpenCodeMajor)
	if trimmed := strings.TrimSpace(raw); trimmed != "" {
		switch trimmed {
		case strconv.Itoa(cfgHook.OpenCodeMajorV1):
			return resolution{
				deploy: cfgHook.OpenCodeMajorV1, source: sourceOverride,
			}, nil
		case strconv.Itoa(cfgHook.OpenCodeMajorV2):
			return resolution{
				deploy: cfgHook.OpenCodeMajorV2, source: sourceOverride,
			}, nil
		default:
			return resolution{},
				errSetup.OpenCodeMajor(cfgHook.EnvOpenCodeMajor, raw)
		}
	}
	// The output is parsed whether or not the probe reports an
	// error, because a launcher can print the version and still exit
	// non-zero or outlive the timeout. An error with no version in
	// the output is "not detected": the fallbacks below cover it and
	// reportMajor prints the error, so the user sees why.
	out, probeErr := probeVersion()
	if installed, ok := parseMajor(out); ok {
		return resolution{
			deploy:    deployMajor(installed),
			installed: installed,
			source:    sourceDetected,
		}, nil
	}
	if pluginV2Deployed() {
		return resolution{
			deploy:   cfgHook.OpenCodeMajorV2,
			source:   sourceKept,
			probeErr: probeErr,
		}, nil
	}
	return resolution{
		deploy:   cfgHook.OpenCodeMajorV1,
		source:   sourceAssumed,
		probeErr: probeErr,
	}, nil
}

// reportMajor tells the user which OpenCode generation setup is
// deploying for and how it was chosen, so a fallback never looks
// like a detection. When the version probe failed and a fallback
// decided, the probe's error is printed first.
//
// Parameters:
//   - cmd: Cobra command for output messages
//   - chosen: What resolveMajor decided
func reportMajor(cmd *cobra.Command, chosen resolution) {
	env := cfgHook.EnvOpenCodeMajor
	if chosen.probeErr != nil {
		writeSetup.InfoOpenCodeProbeFailed(cmd, chosen.probeErr)
	}
	switch chosen.source {
	case sourceOverride:
		writeSetup.InfoOpenCodeVersionOverride(cmd, chosen.deploy, env)
	case sourceKept:
		writeSetup.InfoOpenCodeVersionKept(cmd, chosen.deploy, env)
	case sourceAssumed:
		writeSetup.InfoOpenCodeVersionAssumed(cmd, env)
	default:
		writeSetup.InfoOpenCodeVersion(cmd, chosen.installed, chosen.deploy)
	}
}
