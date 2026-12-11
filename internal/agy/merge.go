//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package agy

import (
	"bytes"
	"encoding/json"

	cfgAgy "github.com/ActiveMemory/ctx/internal/config/agy"
	cfgCodex "github.com/ActiveMemory/ctx/internal/config/codex"
	cfgHook "github.com/ActiveMemory/ctx/internal/config/hook"
	mcpServer "github.com/ActiveMemory/ctx/internal/config/mcp/server"
	"github.com/ActiveMemory/ctx/internal/config/regex"
	"github.com/ActiveMemory/ctx/internal/config/token"
	errParser "github.com/ActiveMemory/ctx/internal/err/parser"
	errSetup "github.com/ActiveMemory/ctx/internal/err/setup"
)

// MergeHooks combines an existing hooks.json with the embedded ctx
// Antigravity hooks manifest.
//
// Parameters:
//   - existing: current hooks.json content (may be empty or a
//     JSON null)
//   - embedded: embedded ctx hooks manifest
//
// Returns:
//   - []byte: content to write
//   - Outcome: Created, Merged, or Skipped
//   - error: non-nil if parsing or encoding fails
func MergeHooks(existing, embedded []byte) ([]byte, Outcome, error) {
	if len(bytes.TrimSpace(existing)) == 0 {
		return embedded, OutcomeCreated, nil
	}

	var current map[string]json.RawMessage
	if parseErr := json.Unmarshal(existing, &current); parseErr != nil {
		return nil, OutcomeSkipped, errParser.Unmarshal(parseErr)
	}
	if current == nil {
		// The file held a literal JSON null.
		current = make(map[string]json.RawMessage)
	}

	var shipped map[string]json.RawMessage
	if parseErr := json.Unmarshal(embedded, &shipped); parseErr != nil {
		return nil, OutcomeSkipped, errParser.Unmarshal(parseErr)
	}

	shippedCtx, ok := shipped[cfgAgy.KeyCtx]
	if !ok {
		return nil, OutcomeSkipped, errSetup.MissingEmbeddedAsset(
			cfgAgy.KeyCtx,
		)
	}

	if existingCtx, hasCtx := current[cfgAgy.KeyCtx]; hasCtx {
		same, sameErr := equivalent(existingCtx, shippedCtx)
		if sameErr == nil && same {
			return existing, OutcomeSkipped, nil
		}
	}

	outcome := OutcomeMerged
	if len(current) == 0 {
		outcome = OutcomeCreated
	}

	current[cfgAgy.KeyCtx] = shippedCtx

	out, encodeErr := encodeJSON(current, token.Indent2)
	if encodeErr != nil {
		return nil, OutcomeSkipped, encodeErr
	}
	return out, outcome, nil
}

// GuardHooks returns a hooks manifest whose every command starts with
// the ctx-absent guard ([cfgCodex.HookGuard]), so a host without ctx
// on PATH runs no hook instead of failing every one. Key order and
// layout are kept.
//
// The guard is POSIX shell: it is for the hosts where Antigravity
// runs hook commands through `sh -c`, not for Windows (`cmd /c`).
//
// Parameters:
//   - manifest: hooks manifest JSON
//
// Returns:
//   - []byte: the manifest with every command guarded
func GuardHooks(manifest []byte) []byte {
	return regex.HookCommandKey.ReplaceAllFunc(
		manifest, func(key []byte) []byte {
			return []byte(string(key) + cfgCodex.HookGuard)
		},
	)
}

// EnsureMCPConfig registers the ctx MCP server in the Antigravity
// mcp_config.json document and keeps its launch command current.
//
// Setup owns the entry's command and args: an entry whose binary or
// arguments differ is refreshed in place, and every other key on it
// (env, disabledTools) is kept. An entry that is not an object is
// replaced. Other servers are left alone.
//
// Parameters:
//   - existing: current mcp_config.json content (may be empty or
//     a JSON null)
//   - command: ctx binary to launch, ideally an absolute path
//
// Returns:
//   - []byte: content to write
//   - Outcome: Created, Merged, or Skipped
//   - error: non-nil if the document or its mcpServers is not a JSON
//     object, or encoding fails
func EnsureMCPConfig(
	existing []byte, command string,
) ([]byte, Outcome, error) {
	if len(bytes.TrimSpace(existing)) == 0 {
		fresh := map[string]any{
			cfgHook.KeyMCPServers: map[string]any{
				mcpServer.Name: map[string]any{
					cfgHook.KeyCommand: command,
					cfgHook.KeyArgs:    mcpServer.Args(),
				},
			},
		}
		out, encodeErr := encodeJSON(fresh, token.Indent2)
		if encodeErr != nil {
			return nil, OutcomeSkipped, encodeErr
		}
		return out, OutcomeCreated, nil
	}

	var root map[string]any
	if parseErr := json.Unmarshal(existing, &root); parseErr != nil {
		return nil, OutcomeSkipped, errParser.Unmarshal(parseErr)
	}
	if root == nil {
		// The file held a literal JSON null.
		root = make(map[string]any)
	}

	var doc mcpConfig
	if parseErr := json.Unmarshal(existing, &doc); parseErr != nil {
		return nil, OutcomeSkipped, errParser.Unmarshal(parseErr)
	}
	servers := doc.MCPServers
	if servers == nil {
		servers = make(map[string]any)
	}

	entry, _ := servers[mcpServer.Name].(map[string]any)
	if entry == nil {
		entry = make(map[string]any)
	}
	entry[cfgHook.KeyCommand] = command
	entry[cfgHook.KeyArgs] = mcpServer.Args()
	servers[mcpServer.Name] = entry
	root[cfgHook.KeyMCPServers] = servers

	out, encodeErr := encodeJSON(root, token.Indent2)
	if encodeErr != nil {
		return nil, OutcomeSkipped, encodeErr
	}
	if same, sameErr := equivalent(existing, out); sameErr == nil && same {
		return existing, OutcomeSkipped, nil
	}
	return out, OutcomeMerged, nil
}
