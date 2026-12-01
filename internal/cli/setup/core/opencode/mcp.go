//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package opencode

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/config/fs"
	cfgHook "github.com/ActiveMemory/ctx/internal/config/hook"
	mcpServer "github.com/ActiveMemory/ctx/internal/config/mcp/server"
	"github.com/ActiveMemory/ctx/internal/config/token"
	errFs "github.com/ActiveMemory/ctx/internal/err/fs"
	errSetup "github.com/ActiveMemory/ctx/internal/err/setup"
	ctxIo "github.com/ActiveMemory/ctx/internal/io"
	writeSetup "github.com/ActiveMemory/ctx/internal/write/setup"
)

// launchCommand returns the OpenCode `command` array for the ctx
// MCP server. The emitted argv is:
//
//	[/abs/path/to/ctx, mcp, serve]
//
// Under the cwd-anchored resolution model
// (spec: specs/cwd-anchored-context.md) ctx anchors to its
// working directory, so the OpenCode-chosen CWD is sufficient
// project context; no env-var wrapper or shell layer is needed.
// The binary path is resolved to an absolute path at setup time
// via exec.LookPath so OpenCode can spawn the MCP child regardless
// of the PATH inherited by non-interactive shells.
//
// Returns:
//   - []string: argv suitable for OpenCode's McpLocalConfig.command.
func launchCommand() []string {
	bin := mcpServer.Command
	if resolved, err := exec.LookPath(bin); err == nil {
		if abs, absErr := filepath.Abs(resolved); absErr == nil {
			bin = abs
		}
	} else if self, selfErr := os.Executable(); selfErr == nil {
		// ctx is not on PATH (setup invoked as ./ctx or via an
		// absolute path before installation). Writing the bare
		// name would make OpenCode's spawn fail ENOENT under its
		// non-interactive PATH, so fall back to the running
		// binary's own path.
		bin = self
	}
	return append([]string{bin}, mcpServer.Args()...)
}

// globalConfigPath returns the path to the OpenCode global config
// file (~/.config/opencode/opencode.json or $OPENCODE_HOME/opencode.json).
//
// Returns:
//   - string: absolute path to the OpenCode config file.
//   - error: non-nil when the user home directory cannot be resolved.
func globalConfigPath() (string, error) {
	ocHome := os.Getenv(cfgHook.EnvOpenCodeHome)
	if ocHome == "" {
		home, homeErr := os.UserHomeDir()
		if homeErr != nil {
			return "", homeErr
		}
		ocHome = filepath.Join(
			home, cfgHook.DirXDGConfig, cfgHook.DirOpenCodeHome,
		)
	}
	return filepath.Join(ocHome, cfgHook.FileOpenCodeJSON), nil
}

// ensureMCPConfig registers the ctx MCP server in the OpenCode
// global config file (~/.config/opencode/opencode.json).
//
// Merge-safe: reads existing config, adds or updates the ctx
// server, writes back, and preserves all unrelated config keys.
// Treats a missing or empty file as "no existing config" rather
// than an error.
//
// The server's shape depends on the OpenCode major version:
// OpenCode 1 keys servers directly under "mcp" with "enabled";
// OpenCode 2 nests them under "mcp.servers" with "disabled". See
// mergeServerV1 and mergeServerV2.
//
// Parameters:
//   - cmd: Cobra command for output messages
//   - major: OpenCode major version to write for (from resolveMajor)
//
// Returns:
//   - error: Non-nil if file read/write fails
func ensureMCPConfig(cmd *cobra.Command, major int) error {
	target, pathErr := globalConfigPath()
	if pathErr != nil {
		return pathErr
	}

	if _, validateErr := validateManagedTarget(target); validateErr != nil {
		return validateErr
	}

	existing, readErr := readConfig(target)
	if readErr != nil {
		return readErr
	}

	merge := mergeServerV1
	if major == cfgHook.OpenCodeMajorV2 {
		merge = mergeServerV2
	}
	changed, mergeErr := merge(existing)
	if mergeErr != nil {
		return mergeErr
	}
	if !changed {
		writeSetup.InfoOpenCodeSkipped(cmd, target)
		return nil
	}

	dir := filepath.Dir(target)
	if mkErr := ctxIo.SafeMkdirAll(dir, fs.PermExec); mkErr != nil {
		return errFs.Mkdir(dir, mkErr)
	}

	out, marshalErr := json.MarshalIndent(
		existing, "", token.Indent2,
	)
	if marshalErr != nil {
		return errSetup.MarshalConfig(marshalErr)
	}
	out = append(out, token.NewlineLF...)

	if writeFileErr := ctxIo.SafeWriteFileAtomic(
		target, out, fs.PermFile,
	); writeFileErr != nil {
		return errFs.FileWrite(target, writeFileErr)
	}
	writeSetup.InfoOpenCodeCreated(cmd, target)
	return nil
}

// readConfig decodes the OpenCode config at target. A missing or
// empty file decodes to an empty object.
//
// Parameters:
//   - target: Path to opencode.json
//
// Returns:
//   - map[string]interface{}: Decoded config, never nil on success
//   - error: Non-nil if the file cannot be read or is not JSON
func readConfig(target string) (map[string]interface{}, error) {
	config := make(map[string]interface{})
	data, readErr := ctxIo.SafeReadUserFile(target)
	if readErr != nil {
		if os.IsNotExist(readErr) {
			return config, nil
		}
		return nil, errFs.FileRead(target, readErr)
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return config, nil
	}
	if jErr := json.Unmarshal(data, &config); jErr != nil {
		return nil, errSetup.MarshalConfig(jErr)
	}
	if config == nil {
		// The file held a literal JSON null.
		config = make(map[string]interface{})
	}
	return config, nil
}

// nativeServers returns OpenCode 2's mcp.servers container, or nil
// when the config has none. A legacy server that happens to be named
// "servers" is not the container: a server carries a string "type",
// the container does not.
//
// Parameters:
//   - config: Decoded opencode.json
//
// Returns:
//   - map[string]interface{}: The container, or nil
func nativeServers(config map[string]interface{}) map[string]interface{} {
	mcp, _ := config[cfgHook.KeyMCP].(map[string]interface{})
	servers, _ := mcp[cfgHook.KeyOpenCodeServers].(map[string]interface{})
	if _, isServer := servers[cfgHook.KeyType].(string); isServer {
		return nil
	}
	return servers
}

// nativeServerPresent reports whether the global config already
// holds ctx's OpenCode 2 entry, the mark an earlier OpenCode 2 setup
// run leaves behind. A config that cannot be located or read is not
// evidence of one, so those errors read as false.
//
// Returns:
//   - bool: True when mcp.servers.<name> exists
func nativeServerPresent() bool {
	target, pathErr := globalConfigPath()
	if pathErr != nil {
		return false
	}
	config, readErr := readConfig(target)
	if readErr != nil {
		return false
	}
	_, has := nativeServers(config)[mcpServer.Name]
	return has
}

// mergeServerV1 sets the ctx server in OpenCode 1's shape:
// mcp.<name> with "enabled": true.
//
// It also removes ctx's own OpenCode 2 entry, mcp.servers.<name>,
// which an OpenCode 2 setup run wrote, and the mcp.servers container
// when that leaves it empty. OpenCode 1 reads every key under mcp as
// a server, so a leftover container would be taken for one. Other
// entries in the container belong to the user and are left alone.
//
// Parameters:
//   - config: Decoded opencode.json, updated in place
//
// Returns:
//   - bool: False when the entry was already current and no
//     OpenCode 2 entry remained
//   - error: Non-nil if an entry cannot be marshaled for comparison
func mergeServerV1(config map[string]interface{}) (bool, error) {
	mcp, _ := config[cfgHook.KeyMCP].(map[string]interface{})
	if mcp == nil {
		mcp = make(map[string]interface{})
	}
	want := map[string]interface{}{
		cfgHook.KeyType:    cfgHook.MCPServerType,
		cfgHook.KeyCommand: launchCommand(),
		cfgHook.KeyEnabled: true,
	}
	native := nativeServers(config)
	_, hasNative := native[mcpServer.Name]
	same, cmpErr := sameJSON(mcp[mcpServer.Name], want)
	if cmpErr != nil {
		return false, cmpErr
	}
	if same && !hasNative {
		return false, nil
	}
	if hasNative {
		delete(native, mcpServer.Name)
		if len(native) == 0 {
			delete(mcp, cfgHook.KeyOpenCodeServers)
		}
	}
	mcp[mcpServer.Name] = want
	config[cfgHook.KeyMCP] = mcp
	return true, nil
}

// mergeServerV2 sets the ctx server in OpenCode 2's shape:
// mcp.servers.<name> with "disabled": false.
//
// It also removes ctx's own legacy mcp.<name> entry, which a pre-2
// setup run wrote. OpenCode 2 still reads that legacy shape, but
// when a legacy and a native entry share a name and differ (a stale
// binary path is enough), it records a config conflict.
//
// Parameters:
//   - config: Decoded opencode.json, updated in place
//
// Returns:
//   - bool: False when the entry was already current and no legacy
//     entry remained
//   - error: Non-nil if an entry cannot be marshaled for comparison
func mergeServerV2(config map[string]interface{}) (bool, error) {
	mcp, _ := config[cfgHook.KeyMCP].(map[string]interface{})
	if mcp == nil {
		mcp = make(map[string]interface{})
	}
	servers, _ := mcp[cfgHook.KeyOpenCodeServers].(map[string]interface{})
	if servers == nil {
		servers = make(map[string]interface{})
	}
	want := map[string]interface{}{
		cfgHook.KeyType:     cfgHook.MCPServerType,
		cfgHook.KeyCommand:  launchCommand(),
		cfgHook.KeyDisabled: false,
	}
	_, hasLegacy := mcp[mcpServer.Name]
	same, cmpErr := sameJSON(servers[mcpServer.Name], want)
	if cmpErr != nil {
		return false, cmpErr
	}
	if same && !hasLegacy {
		return false, nil
	}
	delete(mcp, mcpServer.Name)
	servers[mcpServer.Name] = want
	mcp[cfgHook.KeyOpenCodeServers] = servers
	config[cfgHook.KeyMCP] = mcp
	return true, nil
}

// sameJSON reports whether two decoded JSON values encode
// identically. Encoding normalizes the []interface{} a decoder
// produces against the []string setup builds.
//
// Parameters:
//   - current: Existing value; nil when absent
//   - want: Value setup would write
//
// Returns:
//   - bool: True when both encode to the same bytes
//   - error: Non-nil if either value cannot be marshaled
func sameJSON(current, want interface{}) (bool, error) {
	if current == nil {
		return false, nil
	}
	a, aErr := json.Marshal(current)
	if aErr != nil {
		return false, errSetup.MarshalConfig(aErr)
	}
	b, bErr := json.Marshal(want)
	if bErr != nil {
		return false, errSetup.MarshalConfig(bErr)
	}
	return bytes.Equal(a, b), nil
}
