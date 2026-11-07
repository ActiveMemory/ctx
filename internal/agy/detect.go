//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package agy

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"

	cfgAgy "github.com/ActiveMemory/ctx/internal/config/agy"
	cfgAsset "github.com/ActiveMemory/ctx/internal/config/asset"
	cfgSetup "github.com/ActiveMemory/ctx/internal/config/setup"
	cfgWarn "github.com/ActiveMemory/ctx/internal/config/warn"
	ctxIo "github.com/ActiveMemory/ctx/internal/io"
	logWarn "github.com/ActiveMemory/ctx/internal/log/warn"
)

// Detect returns the combined state of the Antigravity CLI and the ctx
// Antigravity plugin.
//
// Returns:
//   - State: current install and enablement state
func Detect() State {
	if _, lookErr := exec.LookPath(cfgAgy.Binary); lookErr != nil {
		return StateAbsent
	}
	configDir := ConfigDir()
	if !PluginInstalled(configDir) {
		return StatePluginNotInstalled
	}
	if !PluginEnabled(configDir) {
		return StatePluginInstalledNotEnabled
	}
	return StatePluginReady
}

// Unwired reports whether Antigravity is installed on PATH but neither
// project-local hooks nor the ctx plugin are configured.
//
// Returns:
//   - bool: true when `ctx setup agy --write` is still needed
func Unwired() bool {
	if _, lookErr := exec.LookPath(cfgAgy.Binary); lookErr != nil {
		return false
	}
	if ProjectConfigured() {
		return false
	}
	return !PluginEnabled(ConfigDir())
}

// BothRoutes reports whether the ctx plugin is enabled and the
// project-local `.agents/hooks.json` also has a `"ctx"` group. Both
// routes run the same commands, so Antigravity runs every ctx hook
// twice.
//
// Returns:
//   - bool: true when the plugin and the project-local hooks are active
func BothRoutes() bool {
	return ProjectConfigured() && PluginEnabled(ConfigDir())
}

// ProjectConfigured reports whether the project-local Antigravity
// integration is deployed: `.agents/hooks.json` exists and contains
// a top-level `"ctx"` key.
//
// Returns:
//   - bool: true when `.agents/hooks.json` has a `"ctx"` key
func ProjectConfigured() bool {
	data, readErr := ctxIo.SafeReadUserFile(cfgSetup.HooksPathAgy)
	if readErr != nil {
		return false
	}
	var manifest map[string]json.RawMessage
	if parseErr := json.Unmarshal(data, &manifest); parseErr != nil {
		return false
	}
	_, hasCtx := manifest[cfgAgy.KeyCtx]
	return hasCtx
}

// PluginInstalled reports whether the ctx plugin manifest exists
// under `<configDir>/plugins/ctx/plugin.json`.
//
// Parameters:
//   - configDir: Antigravity configuration directory
//
// Returns:
//   - bool: true when plugin.json exists
func PluginInstalled(configDir string) bool {
	if configDir == "" {
		return false
	}
	manifest := filepath.Join(
		configDir, cfgAgy.DirPlugins, cfgAgy.PluginName,
		cfgAsset.FilePluginJSON,
	)
	_, statErr := os.Stat(manifest)
	return statErr == nil
}

// PluginEnabled reports whether the ctx plugin is installed and enabled:
// plugin.json does not set `"disabled": true` and
// `<configDir>/config.json` does not set `plugins.ctx.enabled` to false.
// A missing config.json leaves the plugin enabled. When either file
// cannot be read or parsed, the state is unknown: PluginEnabled warns
// on stderr and fails closed (returns false), so `ctx setup agy --write`
// deploys the project-local hooks rather than leaving the user with
// hooks from neither route.
//
// Parameters:
//   - configDir: Antigravity configuration directory
//
// Returns:
//   - bool: true when plugin.json is present and neither file disables it
func PluginEnabled(configDir string) bool {
	if !PluginInstalled(configDir) {
		return false
	}
	manifest := filepath.Join(
		configDir, cfgAgy.DirPlugins, cfgAgy.PluginName,
		cfgAsset.FilePluginJSON,
	)
	data, readErr := ctxIo.SafeReadUserFile(manifest)
	if readErr != nil {
		logWarn.Warn(cfgWarn.AgyPluginState, manifest, readErr)
		return false
	}
	var fields map[string]any
	if parseErr := json.Unmarshal(data, &fields); parseErr != nil {
		logWarn.Warn(cfgWarn.AgyPluginState, manifest, parseErr)
		return false
	}
	if disabledVal, hasDisabled := fields[cfgAgy.KeyDisabled]; hasDisabled {
		if d, ok := disabledVal.(bool); ok && d {
			return false
		}
	}
	cfgPath := filepath.Join(configDir, cfgAgy.FileConfigJSON)
	cfgData, cfgErr := ctxIo.SafeReadUserFile(cfgPath)
	if errors.Is(cfgErr, os.ErrNotExist) {
		return true
	}
	if cfgErr != nil {
		logWarn.Warn(cfgWarn.AgyPluginState, cfgPath, cfgErr)
		return false
	}
	var root map[string]any
	if parseErr := json.Unmarshal(cfgData, &root); parseErr != nil {
		logWarn.Warn(cfgWarn.AgyPluginState, cfgPath, parseErr)
		return false
	}
	if plugins, ok := root[cfgAgy.KeyPlugins].(map[string]any); ok {
		if entry, ok := plugins[cfgAgy.PluginName].(map[string]any); ok {
			if enabled, ok := entry[cfgAgy.KeyEnabled].(bool); ok && !enabled {
				return false
			}
		}
	}
	return true
}

// InstalledPluginVersion returns the version in the plugin.json of the
// installed plugin copy whose hook is running.
//
// Antigravity points PLUGIN_ROOT at that copy. The result is empty
// when PLUGIN_ROOT is unset or relative (the hook came from a
// project-local .agents/hooks.json, which carries no version, or from
// an agy release that predates the variable), or when the manifest
// cannot be read or has no string version.
//
// Returns:
//   - string: installed plugin version, or "" when unknown
func InstalledPluginVersion() string {
	root := os.Getenv(cfgAgy.EnvPluginRoot)
	if !filepath.IsAbs(root) {
		return ""
	}
	data, readErr := ctxIo.SafeReadUserFile(
		filepath.Join(root, cfgAsset.FilePluginJSON),
	)
	if readErr != nil {
		return ""
	}
	var fields map[string]any
	if parseErr := json.Unmarshal(data, &fields); parseErr != nil {
		return ""
	}
	ver, _ := fields[cfgAsset.JSONKeyVersion].(string)
	return ver
}
