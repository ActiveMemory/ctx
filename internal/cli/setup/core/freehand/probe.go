//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package freehand

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unicode"
	"unicode/utf8"

	cfgCli "github.com/ActiveMemory/ctx/internal/config/cli"
	cfgEnv "github.com/ActiveMemory/ctx/internal/config/env"
	cfgFreeHand "github.com/ActiveMemory/ctx/internal/config/freehand"
	cfgGit "github.com/ActiveMemory/ctx/internal/config/git"
	cfgSanitize "github.com/ActiveMemory/ctx/internal/config/sanitize"
	"github.com/ActiveMemory/ctx/internal/config/token"
	errSetup "github.com/ActiveMemory/ctx/internal/err/setup"
	"github.com/ActiveMemory/ctx/internal/i18n"
	ctxIo "github.com/ActiveMemory/ctx/internal/io"
)

// readConfigMap loads `$FREEHAND_HOME/config.json` as a JSON object
// for read-only inspection. Absent, non-regular, empty, or invalid
// files return nil, false cleanly.
//
// Returns:
//   - map[string]any: decoded config object when valid
//   - bool: true when a valid JSON object was loaded
func readConfigMap() (map[string]any, bool) {
	target, pathErr := globalConfigPath()
	if pathErr != nil {
		return nil, false
	}
	exists, validateErr := validateManagedTarget(target)
	if validateErr != nil || !exists {
		return nil, false
	}
	data, readErr := ctxIo.SafeReadUserFile(target)
	if readErr != nil || len(bytes.TrimSpace(data)) == 0 {
		return nil, false
	}
	var raw any
	if parseErr := json.Unmarshal(data, &raw); parseErr != nil {
		return nil, false
	}
	cfg, ok := raw.(map[string]any)
	if !ok {
		return nil, false
	}
	return cfg, true
}

// postTurnConfigured reports whether `hooks.post_turn` in cfg
// contains at least one ctx-owned `system freehand-post-turn` entry.
//
// Parameters:
//   - cfg: decoded FreeHand config object
//
// Returns:
//   - bool: true when a ctx post_turn hook entry is present
func postTurnConfigured(cfg map[string]any) bool {
	hooks, ok := cfg[cfgFreeHand.KeyHooks].(map[string]any)
	if !ok {
		return false
	}
	entries, normErr := normalizePostTurn(hooks[cfgFreeHand.KeyPostTurn])
	if normErr != nil {
		return false
	}
	for _, entry := range entries {
		if hookEntryOwned(entry) {
			return true
		}
	}
	return false
}

// trustForProject returns FreeHand's recorded trust state for
// projectRoot from cfg's `projects` map. Checks normalized
// projectRoot, symlink-resolved forms, and enclosing git root.
//
// Parameters:
//   - cfg: decoded FreeHand config object
//   - projectRoot: working directory or repository path
//
// Returns:
//   - string: [cfgFreeHand.TrustTrusted], [cfgFreeHand.TrustUntrusted],
//     or "" when unset
func trustForProject(cfg map[string]any, projectRoot string) string {
	projects, ok := cfg[cfgFreeHand.KeyProjects].(map[string]any)
	if !ok || len(projects) == 0 {
		return ""
	}
	for _, cand := range trustCandidates(projectRoot) {
		if trust, found := lookupProjectTrust(projects, cand); found {
			return trust
		}
	}
	return ""
}

// trustCandidates builds the ordered list of unique path keys to
// probe against FreeHand's `projects` map.
//
// Parameters:
//   - projectRoot: working directory or repository path
//
// Returns:
//   - []string: normalized candidate paths
func trustCandidates(projectRoot string) []string {
	trimmed := strings.TrimSpace(projectRoot)
	if trimmed == "" {
		return nil
	}
	clean := filepath.Clean(trimmed)
	if abs, absErr := filepath.Abs(clean); absErr == nil {
		clean = abs
	}

	seen := make(map[string]bool)
	var candidates []string
	add := func(cand string) string {
		if cand == "" || seen[cand] {
			return ""
		}
		seen[cand] = true
		candidates = append(candidates, cand)
		resolved, evalErr := filepath.EvalSymlinks(cand)
		if evalErr != nil {
			return ""
		}
		resolvedClean := filepath.Clean(resolved)
		if !seen[resolvedClean] {
			seen[resolvedClean] = true
			candidates = append(candidates, resolvedClean)
		}
		return resolvedClean
	}

	resolvedClean := add(clean)
	if root := findGitRoot(clean); root != "" {
		add(root)
	}
	if resolvedClean != "" && resolvedClean != clean {
		if root := findGitRoot(resolvedClean); root != "" {
			add(root)
		}
	}
	return candidates
}

// findGitRoot walks upward from startDir looking for a `.git` entry.
//
// Parameters:
//   - startDir: starting absolute directory path
//
// Returns:
//   - string: enclosing git root directory, or "" if none found
func findGitRoot(startDir string) string {
	cur := filepath.Clean(startDir)
	for {
		if _, statErr := os.Stat(
			filepath.Join(cur, cfgGit.DotDir),
		); statErr == nil {
			return cur
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return ""
		}
		cur = parent
	}
}

// lookupProjectTrust checks projects for target directly or via
// cleaned path equality (case-folded on Windows).
//
// Parameters:
//   - projects: decoded FreeHand `projects` map
//   - target: normalized candidate path
//
// Returns:
//   - string: validated trust constant when matched
//   - bool: true when a recognized trust value was found
func lookupProjectTrust(
	projects map[string]any, target string,
) (string, bool) {
	if raw, ok := projects[target]; ok {
		return validTrustValue(raw)
	}
	foldCase := runtime.GOOS == cfgEnv.OSWindows
	for key, raw := range projects {
		if projectPathsMatch(key, target, foldCase) {
			return validTrustValue(raw)
		}
	}
	return "", false
}

// projectPathsMatch reports whether a and b refer to the same cleaned
// project path, folding case when foldCase is true (Windows).
//
// Parameters:
//   - a: first filesystem path
//   - b: second filesystem path
//   - foldCase: true to compare paths case-insensitively
//
// Returns:
//   - bool: true when the cleaned paths match
func projectPathsMatch(a, b string, foldCase bool) bool {
	ca := filepath.Clean(a)
	cb := filepath.Clean(b)
	if ca == cb {
		return true
	}
	if foldCase {
		return i18n.Fold(ca) == i18n.Fold(cb)
	}
	return false
}

// validTrustValue narrows a raw JSON value to a recognized FreeHand
// project trust state.
//
// Parameters:
//   - raw: raw JSON value from `projects[key]`
//
// Returns:
//   - string: [cfgFreeHand.TrustTrusted] or [cfgFreeHand.TrustUntrusted]
//   - bool: true when raw is a recognized trust value
func validTrustValue(raw any) (string, bool) {
	val, ok := raw.(string)
	if !ok {
		return "", false
	}
	if val == cfgFreeHand.TrustTrusted ||
		val == cfgFreeHand.TrustUntrusted {
		return val, true
	}
	return "", false
}

// newHookEntry builds the canonical ctx `post_turn` hook entry map.
//
// Parameters:
//   - command: formatted shell command string
//
// Returns:
//   - map[string]any: hook object with `command` and `timeout_s`
func newHookEntry(command string) map[string]any {
	return map[string]any{
		cfgFreeHand.KeyCommand:  command,
		cfgFreeHand.KeyTimeoutS: cfgFreeHand.PostTurnTimeoutSec,
	}
}

// extractHooksMap extracts or initializes the top-level `hooks`
// object from cfg, returning [errSetup.HooksNotObject] when present
// with a non-object type.
//
// Parameters:
//   - cfg: decoded top-level config object
//
// Returns:
//   - map[string]any: hooks object, never nil on success
//   - error: non-nil when `hooks` is present and not a JSON object
func extractHooksMap(cfg map[string]any) (map[string]any, error) {
	raw, present := cfg[cfgFreeHand.KeyHooks]
	if !present || raw == nil {
		return make(map[string]any), nil
	}
	hooks, ok := raw.(map[string]any)
	if !ok {
		return nil, errSetup.HooksNotObject()
	}
	return hooks, nil
}

// normalizePostTurn converts FreeHand's accepted `hooks.post_turn`
// shapes (nil, bare string, single object, or array) into a slice.
//
// Parameters:
//   - raw: decoded `hooks.post_turn` JSON value
//
// Returns:
//   - []any: normalized hook entry slice
//   - error: non-nil when raw is an unsupported JSON type
func normalizePostTurn(raw any) ([]any, error) {
	if raw == nil {
		return nil, nil
	}
	switch v := raw.(type) {
	case string:
		return []any{v}, nil
	case map[string]any:
		return []any{v}, nil
	case []any:
		return v, nil
	default:
		return nil, errSetup.PostTurnInvalid()
	}
}

// upsertPostTurn updates an existing ctx-owned entry in place or
// appends replacement while preserving all foreign entries in order.
//
// Parameters:
//   - entries: normalized `post_turn` entries
//   - raws: the raw bytes of each entry, parallel to entries
//   - command: desired formatted shell command
//   - replacement: encoded canonical hook entry to insert or refresh
//     with
//
// Returns:
//   - []json.RawMessage: resulting raw hook entries; foreign entries
//     keep their original bytes
//   - bool: true when entries changed and config.json should be written
func upsertPostTurn(
	entries []any, raws []json.RawMessage,
	command string, replacement json.RawMessage,
) ([]json.RawMessage, bool) {
	ownedIdx := -1
	extraOwned := false
	for i, entry := range entries {
		if !hookEntryOwned(entry) {
			continue
		}
		if ownedIdx < 0 {
			ownedIdx = i
		} else {
			extraOwned = true
		}
	}

	if ownedIdx < 0 {
		return append(raws, replacement), true
	}

	if !extraOwned && hookEntryMatches(entries[ownedIdx], command) {
		return raws, false
	}

	result := make([]json.RawMessage, 0, len(entries))
	for i, entry := range entries {
		if i == ownedIdx {
			result = append(result, replacement)
			continue
		}
		if hookEntryOwned(entry) {
			continue
		}
		result = append(result, raws[i])
	}
	return result, true
}

// hookEntryOwned reports whether a decoded `post_turn` hook entry
// (bare command string or object with `command`) is owned by ctx.
//
// Parameters:
//   - entry: decoded hook entry value
//
// Returns:
//   - bool: true when the entry invokes `ctx system freehand-post-turn`
func hookEntryOwned(entry any) bool {
	switch v := entry.(type) {
	case string:
		return commandOwned(v)
	case map[string]any:
		cmdStr, ok := v[cfgFreeHand.KeyCommand].(string)
		if !ok {
			return false
		}
		return commandOwned(cmdStr)
	default:
		return false
	}
}

// hookEntryMatches reports whether entry is a canonical object whose
// `command` equals wantCmd and `timeout_s` equals
// [cfgFreeHand.PostTurnTimeoutSec].
//
// Parameters:
//   - entry: decoded hook entry value
//   - wantCmd: expected command string
//
// Returns:
//   - bool: true when no update is needed
func hookEntryMatches(entry any, wantCmd string) bool {
	obj, ok := entry.(map[string]any)
	if !ok {
		return false
	}
	cmdStr, cmdOK := obj[cfgFreeHand.KeyCommand].(string)
	if !cmdOK || cmdStr != wantCmd {
		return false
	}
	return timeoutMatches(obj[cfgFreeHand.KeyTimeoutS])
}

// timeoutMatches reports whether a decoded JSON number matches
// [cfgFreeHand.PostTurnTimeoutSec].
//
// Parameters:
//   - raw: decoded `timeout_s` field value
//
// Returns:
//   - bool: true when raw equals [cfgFreeHand.PostTurnTimeoutSec]
func timeoutMatches(raw any) bool {
	switch v := raw.(type) {
	case json.Number:
		if n, intErr := v.Int64(); intErr == nil {
			return n == int64(cfgFreeHand.PostTurnTimeoutSec)
		}
		if f, floatErr := v.Float64(); floatErr == nil {
			return f == float64(cfgFreeHand.PostTurnTimeoutSec)
		}
		return false
	case float64:
		return v == float64(cfgFreeHand.PostTurnTimeoutSec)
	case int:
		return v == cfgFreeHand.PostTurnTimeoutSec
	case int64:
		return v == int64(cfgFreeHand.PostTurnTimeoutSec)
	default:
		return false
	}
}

// commandOwned reports whether raw invokes the ctx binary with the
// exact `system freehand-post-turn` subcommand arguments. Foreign commands
// that merely mention `ctx` in their arguments return false.
//
// Parameters:
//   - raw: shell command string from a hook entry
//
// Returns:
//   - bool: true when the command invokes `ctx system freehand-post-turn`
func commandOwned(raw string) bool {
	exe, rest := splitCommand(raw)
	if !executableMatchesCtx(exe) {
		return false
	}
	fields := strings.Fields(rest)
	return len(fields) == 2 &&
		fields[0] == cfgFreeHand.CmdSystem &&
		fields[1] == cfgFreeHand.CmdFreeHandPostTurn
}

// splitCommand splits a shell command string into its leading
// executable token (unquoting matched single or double quotes) and
// the remaining argument text.
//
// Parameters:
//   - raw: raw shell command string
//
// Returns:
//   - string: unquoted executable token
//   - string: trimmed remainder after the executable token
func splitCommand(raw string) (string, string) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", ""
	}
	if strings.HasPrefix(trimmed, token.DoubleQuote) {
		return splitQuoted(trimmed, token.DoubleQuote[0])
	}
	if strings.HasPrefix(trimmed, cfgFreeHand.SingleQuote) {
		return splitQuoted(trimmed, cfgFreeHand.SingleQuote[0])
	}
	idx := strings.IndexFunc(trimmed, unicode.IsSpace)
	if idx < 0 {
		return trimmed, ""
	}
	return trimmed[:idx], strings.TrimSpace(trimmed[idx+1:])
}

// splitQuoted extracts a leading quoted token from raw and returns
// the unquoted token plus the trimmed remainder.
//
// Parameters:
//   - raw: command string beginning with quote
//   - quote: ASCII quote byte (`"` or `'`)
//
// Returns:
//   - string: unquoted executable token, or "" if malformed
//   - string: trimmed remainder after the closing quote
func splitQuoted(raw string, quote byte) (string, string) {
	var buf strings.Builder
	doubleQuote := token.DoubleQuote[0]
	singleQuote := cfgFreeHand.SingleQuote[0]
	backslash := cfgSanitize.Backslash[0]
	for i := 1; i < len(raw); i++ {
		ch := raw[i]
		if quote == doubleQuote && ch == backslash &&
			i+1 < len(raw) && raw[i+1] == quote {
			buf.WriteByte(quote)
			i++
			continue
		}
		if quote == singleQuote && ch == singleQuote &&
			strings.HasPrefix(raw[i:], cfgFreeHand.SingleQuoteEscape) {
			buf.WriteByte(singleQuote)
			i += len(cfgFreeHand.SingleQuoteEscape) - 1
			continue
		}
		if ch == quote {
			rest := raw[i+1:]
			if rest != "" {
				firstRune, _ := utf8.DecodeRuneInString(rest)
				if !unicode.IsSpace(firstRune) {
					return "", ""
				}
			}
			return buf.String(), strings.TrimSpace(rest)
		}
		buf.WriteByte(ch)
	}
	return "", ""
}

// executableMatchesCtx reports whether exe refers to the `ctx`
// binary (bare, POSIX path, or Windows path with an executable
// extension).
//
// Parameters:
//   - exe: unquoted executable token
//
// Returns:
//   - bool: true when exe's basename identifies ctx
func executableMatchesCtx(exe string) bool {
	if exe == "" {
		return false
	}
	base := exe
	if idx := strings.LastIndexAny(
		base, token.Slash+cfgSanitize.Backslash,
	); idx >= 0 {
		base = base[idx+1:]
	}
	folded := i18n.Fold(base)
	if folded == cfgCli.Binary {
		return true
	}
	ext := filepath.Ext(folded)
	switch ext {
	case cfgFreeHand.ExtExe, cfgFreeHand.ExtCmd,
		cfgFreeHand.ExtBat, cfgFreeHand.ExtCom:
		return strings.TrimSuffix(folded, ext) == cfgCli.Binary
	default:
		return false
	}
}
