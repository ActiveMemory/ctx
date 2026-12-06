//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package setup

import (
	"errors"
	"fmt"

	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
)

// CreateDir wraps a failure to create a setup directory.
//
// Parameters:
//   - dir: the directory path
//   - cause: the underlying OS error
//
// Returns:
//   - error: "create <dir>: <cause>"
func CreateDir(dir string, cause error) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrSetupCreateDir), dir, cause,
	)
}

// MarshalConfig wraps a failure to marshal MCP configuration JSON.
//
// Parameters:
//   - cause: the underlying marshal error
//
// Returns:
//   - error: "marshal mcp config: <cause>"
func MarshalConfig(cause error) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrSetupMarshalConfig), cause,
	)
}

// WriteFile wraps a failure to write a setup file.
//
// Parameters:
//   - path: the file path
//   - cause: the underlying OS error
//
// Returns:
//   - error: "write <path>: <cause>"
func WriteFile(path string, cause error) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrSetupFileWrite), path, cause,
	)
}

// SyncSteering wraps a failure during steering sync in setup.
//
// Parameters:
//   - cause: the underlying sync error
//
// Returns:
//   - error: "sync steering: <cause>"
func SyncSteering(cause error) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrSetupSyncSteering), cause,
	)
}

// MissingEmbeddedAsset reports that an asset expected to be
// embedded in the binary is missing. This is typically a
// setup-time invariant violation rather than a user-facing
// failure.
//
// Parameters:
//   - name: the asset key that was looked up
//
// Returns:
//   - error: "embedded asset missing: <name>"
func MissingEmbeddedAsset(name string) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrSetupMissingEmbeddedAsset), name,
	)
}

// OpenCodeMajor returns an error for an OpenCode major-version
// override that names a version setup cannot deploy for.
//
// Parameters:
//   - env: the override environment variable name
//   - value: the rejected value
//
// Returns:
//   - error: "unsupported <env> value "<value>": want 1 or 2"
func OpenCodeMajor(env, value string) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrSetupOpenCodeMajor), env, value,
	)
}

// PluginFlagUnsupported returns an error for --plugin used with a
// tool that has no plugin route.
//
// Parameters:
//   - tool: the tool name given to setup
//
// Returns:
//   - error: "--plugin applies to agy only, not <tool>"
func PluginFlagUnsupported(tool string) error {
	return fmt.Errorf(desc.Text(text.DescKeyErrSetupPluginFlag), tool)
}

// PluginDir returns an error for a plugin directory that is a
// symlink, a junction or a file, which setup refuses to write
// through.
//
// Parameters:
//   - dir: the plugin directory path
//
// Returns:
//   - error: "<dir> is a link or not a plain directory; ..."
func PluginDir(dir string) error {
	return fmt.Errorf(desc.Text(text.DescKeyErrSetupPluginDir), dir)
}

// PluginPrune wraps a failure to remove a stale plugin file or an
// emptied plugin directory.
//
// Parameters:
//   - path: the file or directory that could not be removed
//   - cause: the underlying OS error
//
// Returns:
//   - error: "remove stale plugin path <path>: <cause>"
func PluginPrune(path string, cause error) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrSetupPluginPrune), path, cause,
	)
}

// ParseConfig wraps a failure to parse a tool configuration file.
//
// Parameters:
//   - cause: the underlying parse error
//
// Returns:
//   - error: "parse config: <cause>"
func ParseConfig(cause error) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrSetupParseConfig), cause,
	)
}

// ConfigNotObject returns an error when a tool configuration file's
// root JSON value is not an object.
//
// Returns:
//   - error: "config root must be a JSON object"
func ConfigNotObject() error {
	return errors.New(
		desc.Text(text.DescKeyErrSetupConfigNotObject),
	)
}

// HooksNotObject returns an error when a configuration file's hooks
// field is present and not a JSON object.
//
// Returns:
//   - error: "hooks field must be a JSON object"
func HooksNotObject() error {
	return errors.New(
		desc.Text(text.DescKeyErrSetupHooksNotObject),
	)
}

// MarshalHookConfig wraps a failure to marshal a hook configuration
// JSON document.
//
// Parameters:
//   - cause: the underlying marshal error
//
// Returns:
//   - error: "marshal hook config: <cause>"
func MarshalHookConfig(cause error) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrSetupMarshalHookConfig), cause,
	)
}

// PostTurnInvalid returns an error when a configuration file's
// hooks.post_turn value is not a string, object, or array.
//
// Returns:
//   - error: "hooks.post_turn must be a string, object, or array"
func PostTurnInvalid() error {
	return errors.New(
		desc.Text(text.DescKeyErrSetupPostTurnInvalid),
	)
}

// TargetSymlink returns an error when a file that ctx setup manages
// is a symlink. Setup never reads or writes through a link.
//
// Parameters:
//   - path: the symlinked target path
//
// Returns:
//   - error: "<path> is a symlink; ctx setup does not write through
//     symlinks"
func TargetSymlink(path string) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrSetupTargetSymlink), path,
	)
}

// TargetNotRegular returns an error when a path that ctx setup
// manages is a directory or another non-regular file.
//
// Parameters:
//   - path: the non-regular target path
//
// Returns:
//   - error: "<path> is not a regular file"
func TargetNotRegular(path string) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyErrSetupTargetNotRegular), path,
	)
}
