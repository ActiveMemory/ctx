//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package freehand

import (
	"os"
	"path/filepath"

	cfgFreeHand "github.com/ActiveMemory/ctx/internal/config/freehand"
)

// Home returns the FreeHand home directory: `$FREEHAND_HOME` verbatim
// when set, otherwise `~/.freehand`, matching FreeHand's own lookup.
//
// Returns:
//   - string: FreeHand home path; empty on error
//   - error: non-nil when `$FREEHAND_HOME` is unset and the user home
//     directory cannot be resolved
func Home() (string, error) {
	if fromEnv := os.Getenv(cfgFreeHand.EnvHome); fromEnv != "" {
		return fromEnv, nil
	}
	userHome, homeErr := os.UserHomeDir()
	if homeErr != nil {
		return "", homeErr
	}
	return filepath.Join(userHome, cfgFreeHand.DirHome), nil
}
