//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package freehand

import (
	"path/filepath"
	"testing"

	cfgEnv "github.com/ActiveMemory/ctx/internal/config/env"
	cfgFreeHand "github.com/ActiveMemory/ctx/internal/config/freehand"
)

// fakeUserHome points the user home directory of every OS ($HOME on
// Linux and macOS, %USERPROFILE% on Windows) at value.
func fakeUserHome(t *testing.T, value string) {
	t.Helper()
	t.Setenv(cfgEnv.Home, value)
	t.Setenv("USERPROFILE", value)
}

func TestHome_HonorsEnvVerbatim(t *testing.T) {
	fakeUserHome(t, t.TempDir())
	dir := t.TempDir()
	for _, value := range []string{dir, "  " + dir + "  "} {
		t.Setenv(cfgFreeHand.EnvHome, value)
		got, homeErr := Home()
		if homeErr != nil {
			t.Fatalf("Home() with %q: %v", value, homeErr)
		}
		if got != value {
			t.Errorf("Home() = %q, want %q verbatim", got, value)
		}
	}
}

func TestHome_DefaultsToDotFreeHand(t *testing.T) {
	userHome := t.TempDir()
	fakeUserHome(t, userHome)
	t.Setenv(cfgFreeHand.EnvHome, "")

	got, homeErr := Home()
	if homeErr != nil {
		t.Fatalf("Home(): %v", homeErr)
	}
	if want := filepath.Join(userHome, cfgFreeHand.DirHome); got != want {
		t.Errorf("Home() = %q, want %q", got, want)
	}
}

func TestHome_ErrorsWithoutUserHome(t *testing.T) {
	fakeUserHome(t, "")
	t.Setenv(cfgFreeHand.EnvHome, "")

	got, homeErr := Home()
	if homeErr == nil {
		t.Fatalf("Home() = %q, want an error without a user home", got)
	}
	if got != "" {
		t.Errorf("Home() = %q on error, want empty", got)
	}
}
