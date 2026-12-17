//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package handover

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	cfgFile "github.com/ActiveMemory/ctx/internal/config/file"
	errHandover "github.com/ActiveMemory/ctx/internal/err/handover"
)

// LatestFile returns the parsed File of the most recent handover
// under handoversDir, or (File{}, false, nil) when no handover
// exists yet.
//
// Filename order is the ordering contract: a handover's name
// starts with the UTC timestamp of its generated-at value, so
// the last Markdown file whose name starts with such a
// timestamp is the newest. Only that file is read; directories
// and hand-dropped notes without a timestamp prefix are
// ignored. When the newest file cannot be read or parsed,
// LatestFile returns an error naming it from the project root
// (the parent of the context directory that holds handoversDir)
// and never falls back to an older handover.
//
// A second-precision name, written by a ctx release before
// millisecond names, sorts after a millisecond name from the
// same second ('Z' sorts after '.'), so when both forms were
// written within one second the second-precision file is taken
// as the newest.
//
// When handoversDir is a regular file, Windows reports the path
// as not found, so LatestFile returns (File{}, false, nil);
// Linux and macOS return the directory-read error.
//
// Parameters:
//   - handoversDir: absolute path to .context/handovers/.
//
// Returns:
//   - File: parsed latest handover file.
//   - bool: true when a handover was found.
//   - error: non-nil when the directory cannot be read or the
//     newest handover cannot be read or parsed.
func LatestFile(handoversDir string) (File, bool, error) {
	entries, readErr := os.ReadDir(handoversDir)
	if errors.Is(readErr, os.ErrNotExist) {
		return File{}, false, nil
	}
	if readErr != nil {
		return File{}, false, errHandover.ReadHandoversDir(readErr)
	}
	for i := len(entries) - 1; i >= 0; i-- {
		name := entries[i].Name()
		if entries[i].IsDir() ||
			!strings.HasSuffix(name, cfgFile.ExtMarkdown) ||
			!hasTimestampPrefix(name) {
			continue
		}
		path := filepath.Join(handoversDir, name)
		f, parseErr := readFile(path)
		if parseErr != nil {
			shown := filepath.ToSlash(filepath.Join(
				filepath.Base(filepath.Dir(handoversDir)),
				filepath.Base(handoversDir), name,
			))
			return File{}, false, errHandover.ParseLatest(shown, parseErr)
		}
		return f, true, nil
	}
	return File{}, false, nil
}
