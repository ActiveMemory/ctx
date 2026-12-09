//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package version

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/agy"
	"github.com/ActiveMemory/ctx/internal/assets/read/claude"
	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	"github.com/ActiveMemory/ctx/internal/cli/system/core/message"
	"github.com/ActiveMemory/ctx/internal/cli/system/core/nudge"
	coreSession "github.com/ActiveMemory/ctx/internal/cli/system/core/session"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	"github.com/ActiveMemory/ctx/internal/config/hook"
	cfgTime "github.com/ActiveMemory/ctx/internal/config/time"
	"github.com/ActiveMemory/ctx/internal/config/token"
	"github.com/ActiveMemory/ctx/internal/config/version"
	"github.com/ActiveMemory/ctx/internal/notify"
	"github.com/ActiveMemory/ctx/internal/rc"
	writeSetup "github.com/ActiveMemory/ctx/internal/write/setup"
)

// ParseMajorMinor extracts major and minor version numbers from a semver
// string like "1.2.3". Returns ok=false for unparseable versions.
//
// Parameters:
//   - ver: version string in semver format
//
// Returns:
//   - major: major version number
//   - minor: minor version number
//   - ok: true if parsing succeeded
func ParseMajorMinor(ver string) (major, minor int, ok bool) {
	parts := strings.SplitN(ver, token.Dot, 3)
	if len(parts) < 2 {
		return 0, 0, false
	}
	m, majorErr := strconv.Atoi(parts[0])
	if majorErr != nil {
		return 0, 0, false
	}
	n, minorErr := strconv.Atoi(parts[1])
	if minorErr != nil {
		return 0, 0, false
	}
	return m, n, true
}

// CheckMismatch compares the binary version with the plugin version
// and prints a version mismatch nudge when their major.minor differ.
//
// The plugin version comes from the embedded plugin manifest; under
// Antigravity, from the installed plugin copy that fired the hook.
// Dev builds and unparsable versions are not compared. When the
// embedded manifest cannot be read, a warning is printed instead.
//
// Parameters:
//   - cmd: Cobra command for output; its root carries the binary
//     version
//   - sessionID: session identifier for the relay notification
//
// Returns:
//   - error: relay failure after a mismatch nudge; nil otherwise
func CheckMismatch(cmd *cobra.Command, sessionID string) error {
	binaryVer := cmd.Root().Version

	// Skip check for dev builds
	if binaryVer == version.DevBuild {
		return nil
	}

	variant := hook.VariantMismatch
	fallbackKey := text.DescKeyCheckVersionFallback
	var pluginVer string
	if coreSession.Agy() {
		// Antigravity runs an installed copy of the plugin: compare
		// against that copy, not the embedded manifest.
		pluginVer = agy.InstalledPluginVersion()
		variant = hook.VariantAgyMismatch
		fallbackKey = text.DescKeyCheckVersionAgyFallback
	} else {
		var pluginErr error
		pluginVer, pluginErr = claude.PluginVersion()
		if pluginErr != nil {
			msg := fmt.Sprintf(
				desc.Text(text.DescKeyCheckVersionPluginReadError), pluginErr,
			)
			writeSetup.Nudge(cmd, msg)
			return nil
		}
	}

	bMajor, bMinor, bOK := ParseMajorMinor(binaryVer)
	pMajor, pMinor, pOK := ParseMajorMinor(pluginVer)

	if !bOK || !pOK {
		return nil
	}

	if bMajor == pMajor && bMinor == pMinor {
		return nil
	}

	// Version mismatch - emit warning
	fallback := fmt.Sprintf(desc.Text(fallbackKey), binaryVer, pluginVer)
	content := message.Load(hook.CheckVersion, variant,
		map[string]any{
			version.VarBinary: binaryVer,
			version.VarPlugin: pluginVer,
		}, fallback)
	if content == "" {
		return nil
	}

	boxTitle := desc.Text(text.DescKeyCheckVersionBoxTitle)
	relayPrefix := desc.Text(text.DescKeyCheckVersionRelayPrefix)

	writeSetup.Nudge(cmd, message.NudgeBox(relayPrefix, boxTitle, content))

	ref := notify.NewTemplateRef(hook.CheckVersion, variant,
		map[string]any{
			version.VarBinary: binaryVer,
			version.VarPlugin: pluginVer,
		})
	versionMsg := fmt.Sprintf(desc.Text(text.DescKeyRelayPrefixFormat),
		hook.CheckVersion, fmt.Sprintf(
			desc.Text(text.DescKeyCheckVersionMismatchRelayFormat),
			binaryVer, pluginVer))
	return nudge.EmitAndRelay(versionMsg, sessionID, ref)
}

// CheckKeyAge builds a nudge when the encryption key is older than the
// configured rotation threshold.
//
// Parameters:
//   - sessionID: the current session identifier
//
// Returns:
//   - string: formatted nudge box (with leading newline), or empty string
//   - error: propagated from [nudge.EmitAndRelay] so callers can honour
//     the log-first principle: if the relay audit entry or webhook
//     fails, the nudge box should not be printed.
func CheckKeyAge(sessionID string) (string, error) {
	kp, kpErr := rc.KeyPath()
	if kpErr != nil {
		return "", kpErr
	}
	info, statErr := os.Stat(kp)
	if statErr != nil {
		return "", nil // no key: nothing to check
	}

	ageDays := int(time.Since(info.ModTime()).Hours() / cfgTime.HoursPerDay)
	threshold := rc.KeyRotationDays()

	if ageDays < threshold {
		return "", nil
	}

	keyFallback := fmt.Sprintf(
		desc.Text(text.DescKeyCheckVersionKeyFallback), ageDays,
	)
	keyContent := message.Load(hook.CheckVersion, hook.VariantKeyRotation,
		map[string]any{version.VarKeyAgeDays: ageDays}, keyFallback)
	if keyContent == "" {
		return "", nil
	}

	boxTitle := desc.Text(text.DescKeyCheckVersionKeyBoxTitle)
	relayPrefix := desc.Text(text.DescKeyCheckVersionKeyRelayPrefix)

	box := token.NewlineLF + message.NudgeBox(relayPrefix, boxTitle, keyContent)

	keyRef := notify.NewTemplateRef(hook.CheckVersion, hook.VariantKeyRotation,
		map[string]any{version.VarKeyAgeDays: ageDays})
	keyNotifyMsg := fmt.Sprintf(
		desc.Text(text.DescKeyRelayPrefixFormat),
		hook.CheckVersion,
		fmt.Sprintf(
			desc.Text(text.DescKeyCheckVersionKeyRelayFormat), ageDays,
		),
	)
	if err := nudge.EmitAndRelay(keyNotifyMsg, sessionID, keyRef); err != nil {
		return "", err
	}
	return box, nil
}
