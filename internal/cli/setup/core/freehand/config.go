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
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/spf13/cobra"

	cfgCli "github.com/ActiveMemory/ctx/internal/config/cli"
	cfgEnv "github.com/ActiveMemory/ctx/internal/config/env"
	cfgFreeHand "github.com/ActiveMemory/ctx/internal/config/freehand"
	"github.com/ActiveMemory/ctx/internal/config/fs"
	"github.com/ActiveMemory/ctx/internal/config/token"
	errFs "github.com/ActiveMemory/ctx/internal/err/fs"
	errInit "github.com/ActiveMemory/ctx/internal/err/initialize"
	errSetup "github.com/ActiveMemory/ctx/internal/err/setup"
	"github.com/ActiveMemory/ctx/internal/freehand"
	ctxIo "github.com/ActiveMemory/ctx/internal/io"
	writeSetup "github.com/ActiveMemory/ctx/internal/write/setup"
)

// ensureConfig merges the ctx `post_turn` hook into FreeHand's
// global `config.json`.
//
// A missing FreeHand home is created owner-only ([fs.PermKeyDir],
// 0700) because FreeHand keeps credentials and session transcripts
// there; an existing directory keeps its mode. Newly created config
// files are written with [fs.PermSecret] (0600); existing files
// preserve their permission bits. Writes use
// [ctxIo.SafeWriteFileAtomic] so FreeHand never sees a truncated
// config.
//
// Parameters:
//   - cmd: Cobra command for output messages
//
// Returns:
//   - error: non-nil if validation, read, parse, or write fails
func ensureConfig(cmd *cobra.Command) error {
	plan, planErr := planConfig()
	if planErr != nil {
		return planErr
	}
	if plan.outcome == OutcomeSkipped {
		writeSetup.InfoFreeHandSkipped(cmd, plan.target)
		return nil
	}

	dir := filepath.Dir(plan.target)
	if mkErr := ctxIo.SafeMkdirAll(dir, fs.PermKeyDir); mkErr != nil {
		return errFs.Mkdir(dir, mkErr)
	}

	perm := os.FileMode(fs.PermSecret)
	if plan.exists {
		if info, statErr := ctxIo.SafeStat(plan.target); statErr == nil {
			perm = info.Mode().Perm()
		}
	}

	if writeErr := ctxIo.SafeWriteFileAtomic(
		plan.target, plan.merged, perm,
	); writeErr != nil {
		return errFs.FileWrite(plan.target, writeErr)
	}

	switch plan.outcome {
	case OutcomeCreated:
		writeSetup.InfoFreeHandCreated(cmd, plan.target)
	case OutcomeMerged:
		writeSetup.InfoFreeHandMerged(cmd, plan.target)
	}
	return nil
}

// planConfig resolves, validates, and reads FreeHand's global
// `config.json`, then merges the ctx `post_turn` hook in memory.
// It writes nothing, so [Detect] and [ensureConfig] share one rule
// for whether `ctx setup freehand --write` can update the file.
//
// Returns:
//   - configPlan: target path, existence, merged bytes, and outcome
//   - error: non-nil when the path cannot be resolved, the target is
//     not a regular file, ctx is not on PATH, or the file cannot be
//     read or merged
func planConfig() (configPlan, error) {
	target, pathErr := globalConfigPath()
	if pathErr != nil {
		return configPlan{}, pathErr
	}

	exists, validateErr := validateManagedTarget(target)
	if validateErr != nil {
		return configPlan{}, validateErr
	}

	var existing []byte
	if exists {
		data, readErr := ctxIo.SafeReadUserFile(target)
		if readErr != nil {
			return configPlan{}, errFs.FileRead(target, readErr)
		}
		existing = data
	}

	command, cmdErr := launchCommand()
	if cmdErr != nil {
		return configPlan{}, errFs.FileUpdate(target, cmdErr)
	}
	merged, outcome, mergeErr := MergePostTurnHook(existing, command)
	if mergeErr != nil {
		return configPlan{}, errFs.FileUpdate(target, mergeErr)
	}
	return configPlan{
		target: target, exists: exists, merged: merged, outcome: outcome,
	}, nil
}

// globalConfigPath returns the absolute path to FreeHand's global
// `config.json` (`$FREEHAND_HOME/config.json` or
// `~/.freehand/config.json`).
//
// Returns:
//   - string: path to FreeHand's global config.json
//   - error: non-nil when the user home directory cannot be resolved
func globalConfigPath() (string, error) {
	dir, dirErr := freehand.Home()
	if dirErr != nil {
		return "", dirErr
	}
	return filepath.Join(dir, cfgFreeHand.FileConfig), nil
}

// launchCommand returns the shell command FreeHand runs for the
// `post_turn` hook, with the path quoted by [quoteExecutable]:
// `'/abs/path/to/ctx' system freehand-post-turn` on macOS and Linux,
// `"C:\path\to\ctx.exe" system freehand-post-turn` on Windows.
//
// Resolves `ctx` on PATH via [exec.LookPath] and [filepath.Abs] and
// records that absolute path, so FreeHand Desktop and other GUI
// sessions with a minimal PATH still find ctx. Without ctx on PATH it
// refuses, as `ctx init` does, instead of recording whichever binary
// is running.
//
// Returns:
//   - string: formatted shell command string
//   - error: [errInit.CtxNotInPath] when ctx is not on PATH
func launchCommand() (string, error) {
	resolved, lookErr := exec.LookPath(cfgCli.Binary)
	if lookErr != nil {
		return "", errInit.CtxNotInPath()
	}
	bin := resolved
	if abs, absErr := filepath.Abs(resolved); absErr == nil {
		bin = abs
	}
	return quoteExecutable(bin) + token.Space +
		cfgFreeHand.CmdSystem + token.Space +
		cfgFreeHand.CmdFreeHandPostTurn, nil
}

// quoteExecutable quotes a binary path safely for the host shell:
// double quotes on Windows and POSIX single quotes elsewhere so shell
// metacharacters (`$`, backticks, backslashes) never expand under
// `shell=True`.
//
// Parameters:
//   - bin: executable path to quote
//
// Returns:
//   - string: shell-quoted executable path
func quoteExecutable(bin string) string {
	return quoteExecutableForOS(bin, runtime.GOOS)
}

// quoteExecutableForOS quotes a binary path for targetOS: double
// quotes on Windows and POSIX single quotes (escaping embedded single
// quotes with [cfgFreeHand.SingleQuoteEscape]) on all other operating
// systems.
//
// Parameters:
//   - bin: executable path to quote
//   - targetOS: Go runtime.GOOS identifier
//
// Returns:
//   - string: shell-quoted executable path
func quoteExecutableForOS(bin, targetOS string) string {
	if targetOS == cfgEnv.OSWindows {
		escaped := strings.ReplaceAll(
			bin, token.DoubleQuote, token.EscapedDoubleQuote,
		)
		return token.DoubleQuote + escaped + token.DoubleQuote
	}
	escaped := strings.ReplaceAll(
		bin, cfgFreeHand.SingleQuote, cfgFreeHand.SingleQuoteEscape,
	)
	return cfgFreeHand.SingleQuote + escaped + cfgFreeHand.SingleQuote
}

// marshalConfig encodes v as compact JSON without HTML escaping, so
// shell operators such as `&&`, `>`, and `<` stay verbatim (also
// inside the foreign entries' raw bytes).
//
// Parameters:
//   - v: value to encode
//
// Returns:
//   - []byte: compact JSON bytes without a trailing newline
//   - error: non-nil if JSON encoding fails
func marshalConfig(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if encodeErr := enc.Encode(v); encodeErr != nil {
		return nil, errSetup.MarshalHookConfig(encodeErr)
	}
	return bytes.TrimSpace(buf.Bytes()), nil
}
