//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package agy

import (
	"bytes"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/agy"
	"github.com/ActiveMemory/ctx/internal/assets/read/agent"
	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	cfgAgy "github.com/ActiveMemory/ctx/internal/config/agy"
	cfgAsset "github.com/ActiveMemory/ctx/internal/config/asset"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
	"github.com/ActiveMemory/ctx/internal/config/fs"
	errFs "github.com/ActiveMemory/ctx/internal/err/fs"
	errInit "github.com/ActiveMemory/ctx/internal/err/initialize"
	errSetup "github.com/ActiveMemory/ctx/internal/err/setup"
	ctxIo "github.com/ActiveMemory/ctx/internal/io"
	"github.com/ActiveMemory/ctx/internal/validate"
	writeSetup "github.com/ActiveMemory/ctx/internal/write/setup"
)

// DeployPlugin installs the Antigravity plugin embedded in the binary
// into <ConfigDir>/plugins/ctx/, the directory `agy plugin install`
// copies a checkout into. Without write it only previews the target.
//
// Unchanged files are skipped, and files under skills/ that the
// binary no longer ships are removed. config.json, which keeps the
// user's enable choice, is never touched. The commands of hooks.json
// carry the ctx-absent guard except on Windows (see [guarded]), where
// DeployPlugin warns instead.
//
// Parameters:
//   - cmd: Cobra command for output messages
//   - write: install the plugin; false previews the target only
//
// Returns:
//   - error: Non-nil if the plugin directory is a link or a file, or
//     a read, write, or removal fails
func DeployPlugin(cmd *cobra.Command, write bool) error {
	configDir := agy.ConfigDir()
	if configDir == "" {
		_, homeErr := os.UserHomeDir()
		return errInit.HomeDir(homeErr)
	}
	files, readErr := agent.AgyPluginFiles()
	if readErr != nil {
		return readErr
	}
	if guarded() {
		files[cfgAsset.FileHooksJSON] = agy.GuardHooks(
			files[cfgAsset.FileHooksJSON],
		)
	}
	pluginDir := filepath.Join(
		configDir, cfgAgy.DirPlugins, cfgAgy.PluginName,
	)
	if !write {
		writeSetup.InfoAgyPluginPreview(cmd, pluginDir, len(files))
		return nil
	}

	info, lstatErr := os.Lstat(pluginDir)
	if lstatErr == nil && info.Mode().Type() != os.ModeDir {
		return errSetup.PluginDir(pluginDir)
	}
	if lstatErr != nil && !os.IsNotExist(lstatErr) {
		return errFs.StatPath(pluginDir, lstatErr)
	}

	written := 0
	for rel, content := range files {
		target := filepath.Join(pluginDir, rel)
		exists, validateErr := validate.ManagedTarget(target)
		if validateErr != nil {
			return validateErr
		}
		if exists {
			current, curErr := ctxIo.SafeReadUserFile(target)
			if curErr != nil {
				return errFs.FileRead(target, curErr)
			}
			if bytes.Equal(current, content) {
				continue
			}
		}
		parent := filepath.Dir(target)
		if mkErr := ctxIo.SafeMkdirAll(parent, fs.PermExec); mkErr != nil {
			return errFs.Mkdir(parent, mkErr)
		}
		if wErr := ctxIo.SafeWriteFile(
			target, content, fs.PermFile,
		); wErr != nil {
			return errFs.FileWrite(target, wErr)
		}
		written++
	}

	removed, pruneErr := pruneSkills(pluginDir, files)
	if pruneErr != nil {
		return pruneErr
	}
	writeSetup.InfoAgyPluginWritten(
		cmd, pluginDir, written, len(files)-written, removed,
	)
	if !guarded() {
		writeSetup.InfoAgyUnguarded(cmd)
	}
	if !agy.PluginEnabled(configDir) {
		writeSetup.InfoAgyState(
			cmd, desc.Text(text.DescKeyWriteHookAgyPluginNotEnabled),
		)
		return nil
	}
	if agy.ProjectConfigured() {
		writeSetup.InfoAgyProjectAlso(cmd)
	}
	return nil
}
