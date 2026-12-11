//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package text

// DescKeys for setup operations errors.
const (
	// DescKeyErrSetupCreateDir is the text key for err setup create dir messages.
	DescKeyErrSetupCreateDir = "err.setup.create-dir"
	// DescKeyErrSetupMarshalConfig is the text key for err setup marshal config
	// messages.
	DescKeyErrSetupMarshalConfig = "err.setup.marshal-config"
	// DescKeyErrSetupFileWrite is the text key for err setup file write messages.
	DescKeyErrSetupFileWrite = "err.setup.write-file"
	// DescKeyErrSetupSyncSteering is the text key for err setup sync steering
	// messages.
	DescKeyErrSetupSyncSteering = "err.setup.sync-steering"
	// DescKeyErrSetupMissingEmbeddedAsset is the text key for the
	// "embedded asset missing" setup error.
	DescKeyErrSetupMissingEmbeddedAsset = "err.setup.missing-embedded-asset"
	// DescKeyErrSetupOpenCodeMajor is the text key for an unsupported
	// OpenCode major-version override.
	DescKeyErrSetupOpenCodeMajor = "err.setup.opencode-major"
	// DescKeyErrSetupPluginFlag is the text key for --plugin used
	// with a tool other than agy.
	DescKeyErrSetupPluginFlag = "err.setup.plugin-flag"
	// DescKeyErrSetupPluginDir is the text key for a plugin
	// directory that is a link or not a plain directory.
	DescKeyErrSetupPluginDir = "err.setup.plugin-dir"
	// DescKeyErrSetupPluginPrune is the text key for a failure to
	// remove a stale plugin file or directory.
	DescKeyErrSetupPluginPrune = "err.setup.plugin-prune"
)
