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
	"github.com/ActiveMemory/ctx/internal/validate"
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
// global config, merging with whatever the file already holds.
//
// Both OpenCode generations read the same file, so the entry is
// written in the one shape both accept (see mergeServer). An existing
// file keeps its permissions: the config can hold tokens, and a user
// who made it private must find it private after the rewrite.
//
// Parameters:
//   - cmd: Cobra command for output messages
//
// Returns:
//   - error: Non-nil if file read/write fails
func ensureMCPConfig(cmd *cobra.Command) error {
	target, pathErr := globalConfigPath()
	if pathErr != nil {
		return pathErr
	}

	if _, validateErr := validate.ManagedTarget(target); validateErr != nil {
		return validateErr
	}

	existing, readErr := readConfig(target)
	if readErr != nil {
		return readErr
	}

	done, mergeErr := mergeServer(existing)
	if mergeErr != nil {
		return mergeErr
	}
	if !done.changed() {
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

	perm := os.FileMode(fs.PermFile)
	if info, statErr := os.Stat(target); statErr == nil {
		perm = info.Mode().Perm()
	}
	if writeFileErr := ctxIo.SafeWriteFileAtomic(
		target, out, perm,
	); writeFileErr != nil {
		return errFs.FileWrite(target, writeFileErr)
	}
	writeSetup.InfoOpenCodeCreated(cmd, target)
	if done.duplicateRemoved {
		writeSetup.InfoOpenCodeDuplicateRemoved(cmd)
	}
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

// mergeServer brings the ctx entry of a decoded opencode.json up to
// date. ctx writes one shape, the legacy mcp.ctx entry, for both
// OpenCode generations: OpenCode 2 reads it through its legacy
// normalizer, both generations read this one file, and OpenCode 1
// before 1.18.24 rejects the whole config when it finds OpenCode 2's
// mcp.servers container, so setup never creates that container.
//
// When the user's config already has the container and a ctx entry
// in it, that entry is removed: mcp.ctx already serves both
// generations, and a second entry beside it is at best a duplicate.
// OpenCode 2 flags the pair when the two differ and lets the native
// one win, and OpenCode 1.18.24 and later log a conflict on every
// config load even when they agree. A container left empty by the
// removal is removed too, so it cannot trip an older OpenCode 1.
// Every other entry is left alone.
//
// Parameters:
//   - config: Decoded opencode.json, updated in place
//
// Returns:
//   - merge: What changed
//   - error: Non-nil if an entry cannot be marshaled for comparison
func mergeServer(config map[string]interface{}) (merge, error) {
	mcp, _ := config[cfgHook.KeyMCP].(map[string]interface{})
	if mcp == nil {
		mcp = make(map[string]interface{})
	}
	var done merge

	want := map[string]interface{}{
		cfgHook.KeyType:    cfgHook.MCPServerType,
		cfgHook.KeyCommand: launchCommand(),
		cfgHook.KeyEnabled: true,
	}
	same, cmpErr := sameJSON(mcp[mcpServer.Name], want)
	if cmpErr != nil {
		return merge{}, cmpErr
	}
	if !same {
		mcp[mcpServer.Name] = want
		done.written = true
	}

	native := nativeServers(config)
	if _, has := native[mcpServer.Name]; has {
		delete(native, mcpServer.Name)
		if len(native) == 0 {
			delete(mcp, cfgHook.KeyOpenCodeServers)
		}
		done.duplicateRemoved = true
	}

	if done.changed() {
		config[cfgHook.KeyMCP] = mcp
	}
	return done, nil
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
