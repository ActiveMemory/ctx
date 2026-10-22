//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package opencode

import (
	"bytes"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/assets/read/agent"
	"github.com/ActiveMemory/ctx/internal/config/asset"
	"github.com/ActiveMemory/ctx/internal/config/fs"
	cfgHook "github.com/ActiveMemory/ctx/internal/config/hook"
	errFs "github.com/ActiveMemory/ctx/internal/err/fs"
	errSetup "github.com/ActiveMemory/ctx/internal/err/setup"
	ctxIo "github.com/ActiveMemory/ctx/internal/io"
	"github.com/ActiveMemory/ctx/internal/validate"
	writeSetup "github.com/ActiveMemory/ctx/internal/write/setup"
)

// deployPlugin writes the embedded plugin to
// .opencode/plugins/ctx.ts. OpenCode auto-loads top-level files
// under .opencode/plugins/; subdirectories are not scanned, so a
// flat single-file deployment is required. If an installed ctx
// plugin differs from the embedded one, it is refreshed in place.
//
// The package.json that v0.8.x and earlier shipped alongside
// index.ts is no longer embedded: the plugin uses a type-only
// import of @opencode-ai/plugin (erased at compile time) and the
// host runtime provides the plugin context, so no runtime
// dependency tree is needed.
//
// OpenCode 2 cannot load the OpenCode 1 plugin shape, so major
// selects the embedded tree; both deploy to the same target path,
// which is also what lets an upgraded user's re-run of setup replace
// the OpenCode 1 plugin with the OpenCode 2 one in place.
//
// Parameters:
//   - cmd: Cobra command for output messages
//   - major: OpenCode major version to deploy for (from resolveMajor)
//
// Returns:
//   - error: Non-nil if directory creation or file write fails
func deployPlugin(cmd *cobra.Command, major int) error {
	pluginDir := filepath.Join(
		cfgHook.DirOpenCode,
		cfgHook.DirOpenCodePlugins,
	)
	target := filepath.Join(
		pluginDir, cfgHook.FileOpenCodePluginDeploy,
	)
	if _, validateErr := validate.ManagedTarget(target); validateErr != nil {
		return validateErr
	}

	files, readErr := agent.OpenCodePlugin(pluginTree(major))
	if readErr != nil {
		return readErr
	}
	content, ok := files[cfgHook.FileIndexTs]
	if !ok {
		return errSetup.MissingEmbeddedAsset(cfgHook.FileIndexTs)
	}

	if existing, statErr := ctxIo.SafeReadUserFile(target); statErr == nil {
		if bytes.Equal(existing, content) {
			writeSetup.InfoOpenCodeSkipped(cmd, target)
			return nil
		}
	} else if !os.IsNotExist(statErr) {
		return errFs.FileRead(target, statErr)
	}

	if mkErr := ctxIo.SafeMkdirAll(
		pluginDir, fs.PermExec,
	); mkErr != nil {
		return errFs.Mkdir(pluginDir, mkErr)
	}

	if wErr := ctxIo.SafeWriteFile(
		target, content, fs.PermFile,
	); wErr != nil {
		return errFs.FileWrite(target, wErr)
	}
	writeSetup.InfoOpenCodeCreated(cmd, target)

	return nil
}

// pluginTree returns the embedded plugin tree for an OpenCode major
// version.
//
// Parameters:
//   - major: cfgHook.OpenCodeMajorV1 or cfgHook.OpenCodeMajorV2
//
// Returns:
//   - string: Embedded asset directory holding that major's plugin
func pluginTree(major int) string {
	if major == cfgHook.OpenCodeMajorV2 {
		return asset.DirIntegrationsOpenCodePluginV2
	}
	return asset.DirIntegrationsOpenCodePlugin
}

// pluginV2Deployed reports whether the plugin an earlier setup run
// deployed in this project is the OpenCode 2 one. A plugin that is
// missing or unreadable is not evidence of one, so those errors read
// as false.
//
// Returns:
//   - bool: True when .opencode/plugins/ctx.ts imports the OpenCode 2
//     plugin SDK
func pluginV2Deployed() bool {
	target := filepath.Join(
		cfgHook.DirOpenCode,
		cfgHook.DirOpenCodePlugins,
		cfgHook.FileOpenCodePluginDeploy,
	)
	content, readErr := ctxIo.SafeReadUserFile(target)
	if readErr != nil {
		return false
	}
	return bytes.Contains(content, []byte(cfgHook.OpenCodeV2PluginImport))
}
