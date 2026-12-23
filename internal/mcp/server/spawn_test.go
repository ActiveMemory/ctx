//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package server

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// waitForLog polls the log until done accepts its content.
func waitForLog(
	t *testing.T, path string, done func(string) bool,
) string {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		data, _ := os.ReadFile(path)
		if done(string(data)) {
			return string(data)
		}
		if time.Now().After(deadline) {
			t.Fatalf("log never reached the expected state: %q", data)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// A second start of a command whose first run is still going must
// not cut the log the first run is writing: it used to truncate
// it, losing the earlier output and leaving a gap of NUL bytes
// before the first run's next line.
func TestSpawnKeepsTheLogOfARunStillGoing(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses a shell script as the binary")
	}
	root := t.TempDir()
	contextDir := filepath.Join(root, ".context")
	release := filepath.Join(root, "release")
	script := filepath.Join(root, "fake-ctx")
	body := "#!/bin/sh\n" +
		"if [ \"$2\" = slow ]; then\n" +
		"  echo first\n" +
		"  while [ ! -e '" + release + "' ]; do sleep 0.02; done\n" +
		"  echo late\n" +
		"else\n" +
		"  echo second\n" +
		"fi\n"
	if err := os.WriteFile(script, []byte(body), 0o700); err != nil {
		t.Fatal(err)
	}
	// Let the slow run end even when the test fails before it
	// releases it; it would otherwise poll for ever.
	t.Cleanup(func() { _ = os.WriteFile(release, nil, 0o600) })
	spawn := spawnWith(
		func() (string, error) { return script, nil }, contextDir,
	)
	logPath := filepath.Join(contextDir, "state", "mcp-dream.log")
	has := func(wants ...string) func(string) bool {
		return func(log string) bool {
			for _, want := range wants {
				if !strings.Contains(log, want) {
					return false
				}
			}
			return true
		}
	}

	if _, err := spawn([]string{"dream", "slow"}); err != nil {
		t.Fatalf("first start: %v", err)
	}
	waitForLog(t, logPath, has("first"))
	if _, err := spawn([]string{"dream", "fast"}); err != nil {
		t.Fatalf("second start: %v", err)
	}
	waitForLog(t, logPath, has("first", "second"))
	if err := os.WriteFile(release, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	log := waitForLog(t, logPath, has("late"))
	if log != "first\nsecond\nlate\n" {
		t.Errorf("log = %q, want the three lines in order", log)
	}
	if bytes.ContainsRune([]byte(log), 0) {
		t.Errorf("log has a gap of NUL bytes: %q", log)
	}

	// Once nothing is running, a start begins the log afresh. The
	// runs above are reaped in the background, so allow a few
	// starts for that to have happened.
	fresh := false
	for range 200 {
		if _, err := spawn([]string{"dream", "fast"}); err != nil {
			t.Fatalf("later start: %v", err)
		}
		log = waitForLog(t, logPath, has("second"))
		if log == "second\n" {
			fresh = true
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !fresh {
		t.Errorf("log was never started afresh: %q", log)
	}
}
