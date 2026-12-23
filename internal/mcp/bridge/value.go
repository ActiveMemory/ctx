//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package bridge

import (
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	cFlag "github.com/ActiveMemory/ctx/internal/config/flag"
	"github.com/ActiveMemory/ctx/internal/config/mcp/cfg"
	"github.com/ActiveMemory/ctx/internal/config/mcp/schema"
	"github.com/ActiveMemory/ctx/internal/config/token"
	errMcp "github.com/ActiveMemory/ctx/internal/err/mcp"
	"github.com/ActiveMemory/ctx/internal/sanitize"
)

// cliText converts one MCP argument to its CLI text form and
// applies the parameter's own rules to it.
//
// A nil value and an empty or blank string count as absent: the
// CLI treats each as "not given". A boolean is always present
// when sent, so an explicit false overrides a .ctxrc default.
//
// Parameters:
//   - p: the parameter declaration
//   - raw: the decoded JSON value, or nil when absent
//
// Returns:
//   - string: the value as CLI text
//   - bool: true when the argument is present
//   - error: wrong JSON type, a non-integer, negative, or
//     out-of-range number, a string over its cap or outside the
//     enum, or a path outside the project
func cliText(p Param, raw interface{}) (string, bool, error) {
	if raw == nil {
		return "", false, nil
	}
	switch p.Type {
	case schema.Boolean:
		v, ok := raw.(bool)
		if !ok {
			return "", false, errMcp.ArgType(p.Name, p.Type)
		}
		return strconv.FormatBool(v), true, nil
	case schema.Integer:
		v, ok := raw.(float64)
		if !ok || v != math.Trunc(v) || math.Abs(v) > cfg.MaxInteger {
			return "", false, errMcp.ArgType(p.Name, p.Type)
		}
		// Every integer argument is a count, a budget, or an ID.
		if v < 0 {
			return "", false, errMcp.ArgNegative(p.Name)
		}
		return strconv.FormatInt(int64(v), 10), true, nil
	}

	v, ok := raw.(string)
	if !ok {
		return "", false, errMcp.ArgType(p.Name, p.Type)
	}
	maxLen := p.MaxLen
	if maxLen == 0 {
		maxLen = cfg.MaxOptsFieldLen
	}
	if len(v) > maxLen {
		return "", false, errMcp.InputTooLong(p.Name, maxLen)
	}
	if strings.TrimSpace(v) == "" {
		return "", false, nil
	}
	if len(p.Enum) > 0 && !slices.Contains(p.Enum, v) {
		return "", false, errMcp.ArgEnum(
			p.Name, strings.Join(p.Enum, token.CommaSpace),
		)
	}
	if p.InProject {
		if pathErr := inProject(p.Name, v); pathErr != nil {
			return "", false, pathErr
		}
	}
	if p.Content {
		v = sanitize.Content(v)
	}
	return v, true, nil
}

// flagArg writes one flag as "--name=value". Binding the value
// with "=" keeps a value that starts with a dash from being read
// as another flag.
//
// Parameters:
//   - name: flag name without dashes
//   - value: the flag's value
//
// Returns:
//   - string: the flag argument
func flagArg(name, value string) string {
	return cFlag.PrefixLong + name + token.KeyValueSep + value
}

// inProject rejects a file path that leaves the project root,
// which is the server's working directory.
//
// A ".." element is refused outright, wherever it appears: with
// none in the path, the cleaned path names the same file the
// operating system will open, and only links can still lead out.
// Those are followed ([resolved]) on both the root and the path
// before the two are compared. A trailing ":<line-range>", as
// `ctx trace file` accepts, stays part of the last path element
// and does not affect the result.
//
// Parameters:
//   - name: the argument name, for the error
//   - path: the client-supplied path, relative or absolute
//
// Returns:
//   - error: nil when the path stays inside the project
func inProject(name, path string) error {
	if slices.Contains(
		strings.Split(filepath.ToSlash(path), token.Slash),
		token.ParentDir,
	) {
		return errMcp.ArgOutsideProject(name)
	}
	root, rootErr := os.Getwd()
	if rootErr != nil {
		return rootErr
	}
	abs := path
	if !filepath.IsAbs(abs) {
		abs = filepath.Join(root, abs)
	}
	if !within(resolved(root), resolved(abs)) {
		return errMcp.ArgOutsideProject(name)
	}
	return nil
}

// resolved returns path with symbolic links resolved. A path that
// does not exist yet is resolved through its deepest existing
// ancestor, so a link in the middle of a path to a new file is
// still followed.
//
// Parameters:
//   - path: absolute path
//
// Returns:
//   - string: the path with every existing link resolved
func resolved(path string) string {
	existing, rest := path, ""
	for {
		realPath, linkErr := filepath.EvalSymlinks(existing)
		if linkErr == nil {
			return filepath.Join(realPath, rest)
		}
		parent := filepath.Dir(existing)
		if parent == existing {
			return path
		}
		rest = filepath.Join(filepath.Base(existing), rest)
		existing = parent
	}
}

// within reports whether path is root or lies below it.
//
// Parameters:
//   - root: absolute directory
//   - path: absolute path to test
//
// Returns:
//   - bool: true when path does not leave root
func within(root, path string) bool {
	rel, relErr := filepath.Rel(root, path)
	return relErr == nil && filepath.IsLocal(rel)
}

// split breaks a comma-separated value into trimmed, non-empty
// items.
//
// Parameters:
//   - value: comma-separated text
//
// Returns:
//   - []string: the items, in order
func split(value string) []string {
	var items []string
	for _, item := range strings.Split(value, token.Comma) {
		if item = strings.TrimSpace(item); item != "" {
			items = append(items, item)
		}
	}
	return items
}

// checkRules applies a tool's cross-argument rules to the set of
// arguments a call actually gave.
//
// Parameters:
//   - t: the tool declaration
//   - given: names of the arguments present in the call
//
// Returns:
//   - error: none of the OneOf arguments was given, or more than
//     one of the Conflicts arguments was
func checkRules(t Tool, given map[string]bool) error {
	if len(t.OneOf) > 0 {
		found := false
		for _, name := range t.OneOf {
			found = found || given[name]
		}
		if !found {
			return errMcp.ArgOneOf(
				strings.Join(t.OneOf, token.CommaSpace),
			)
		}
	}
	var clash []string
	for _, name := range t.Conflicts {
		if given[name] {
			clash = append(clash, name)
		}
	}
	if len(clash) > 1 {
		return errMcp.ArgConflict(
			strings.Join(clash, token.CommaSpace),
		)
	}
	return nil
}
