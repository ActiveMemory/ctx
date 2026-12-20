//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package bridge

import (
	"strconv"

	"github.com/ActiveMemory/ctx/internal/config/mcp/cfg"
	"github.com/ActiveMemory/ctx/internal/config/mcp/schema"
	errMcp "github.com/ActiveMemory/ctx/internal/err/mcp"
)

// Argv validates MCP tool arguments against a tool declaration
// and builds the CLI argument vector for its command.
//
// Flags come first as "--name=value", then the tool's fixed
// arguments, then "--" and the positionals. No value can be read
// as a flag: a flag value is bound by "=", and everything after
// "--" is positional. Arguments the tool does not declare are
// ignored.
//
// An argument with a Stage function is written to a file only
// after every argument and rule has passed, so a rejected call
// leaves nothing behind. The returned cleanup removes what was
// staged; call it once the command has run.
//
// Parameters:
//   - t: the tool declaration
//   - args: MCP tool arguments as decoded from JSON
//
// Returns:
//   - []string: argument vector, without the command name
//   - func(): removes staged files; never nil
//   - error: a required argument is missing, a value has the
//     wrong JSON type, is negative, is not an allowed value,
//     exceeds its cap, or names a path outside the project; the
//     arguments break the tool's one-of or conflict rule; or
//     staging failed
func Argv(
	t Tool, args map[string]interface{},
) ([]string, func(), error) {
	var flags, positional []string
	var staged []Param
	values := make(map[string]string, len(t.Params))
	given := make(map[string]bool, len(t.Params))
	noop := func() {}

	for _, p := range t.Params {
		value, present, valueErr := cliText(p, args[p.Name])
		if valueErr != nil {
			return nil, noop, valueErr
		}
		var items []string
		if present && p.Split {
			items = split(value)
			present = len(items) > 0
		}
		if !present {
			if p.Required {
				return nil, noop, errMcp.ArgRequired(p.Name)
			}
			continue
		}
		// A boolean sent as false is passed on, so it can override
		// a default, but it does not count as choosing that option.
		given[p.Name] = p.Type != schema.Boolean ||
			value == strconv.FormatBool(true)
		switch {
		case p.Stage != nil:
			staged = append(staged, p)
			values[p.Name] = value
		case p.Flag != "":
			flags = append(flags, flagArg(p.Flag, value))
		case p.Split:
			positional = append(positional, items...)
		default:
			positional = append(positional, value)
		}
	}

	if ruleErr := checkRules(t, given); ruleErr != nil {
		return nil, noop, ruleErr
	}

	var cleanups []func()
	cleanup := func() {
		for _, remove := range cleanups {
			remove()
		}
	}
	for _, p := range staged {
		path, remove, stageErr := p.Stage(values[p.Name], args)
		if stageErr != nil {
			cleanup()
			return nil, noop, stageErr
		}
		cleanups = append(cleanups, remove)
		flags = append(flags, flagArg(p.Flag, path))
	}

	argv := make(
		[]string, 0, len(flags)+len(t.Fixed)+len(positional)+1,
	)
	argv = append(argv, flags...)
	argv = append(argv, t.Fixed...)
	if len(positional) > 0 {
		argv = append(argv, cfg.ArgsEnd)
		argv = append(argv, positional...)
	}
	return argv, cleanup, nil
}
