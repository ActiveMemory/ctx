//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package server

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	ctxIo "github.com/ActiveMemory/ctx/internal/io"
	"github.com/ActiveMemory/ctx/internal/mcp/proto"
	mem "github.com/ActiveMemory/ctx/internal/memory"
)

// newBridgeServer returns a test server whose project passes the
// CLI gate (.context/ initialized, .git/ present) and whose
// detached starts are recorded instead of run.
func newBridgeServer(t *testing.T) (*Server, string, *[][]string) {
	t.Helper()
	srv, contextDir := newTestServer(t)
	root := filepath.Dir(contextDir)
	if err := os.MkdirAll(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatalf("mkdir .git: %v", err)
	}
	spawned := &[][]string{}
	srv.deps.Spawn = func(args []string) (int, error) {
		*spawned = append(*spawned, args)
		return 4242, nil
	}
	return srv, contextDir, spawned
}

// call runs one tool and returns its text and error flag.
func call(
	t *testing.T, srv *Server, name string, args map[string]interface{},
) (string, bool) {
	t.Helper()
	resp := request(t, srv, "tools/call", proto.CallToolParams{
		Name: name, Arguments: args,
	})
	if resp.Error != nil {
		t.Fatalf("%s: protocol error: %s", name, resp.Error.Message)
	}
	raw, _ := json.Marshal(resp.Result)
	var result proto.CallToolResult
	if err := json.Unmarshal(raw, &result); err != nil {
		t.Fatalf("%s: unmarshal: %v", name, err)
	}
	if len(result.Content) == 0 {
		t.Fatalf("%s: empty content", name)
	}
	return result.Content[0].Text, result.IsError
}

// ok runs one tool and fails the test when it reports an error.
func ok(
	t *testing.T, srv *Server, name string, args map[string]interface{},
) string {
	t.Helper()
	text, isErr := call(t, srv, name, args)
	if isErr {
		t.Fatalf("%s: tool error: %s", name, text)
	}
	return text
}

func wantContains(t *testing.T, label, text string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(text, want) {
			t.Errorf("%s: missing %q in:\n%s", label, want, text)
		}
	}
}

func TestBridgeHandoverRoundTrip(t *testing.T) {
	srv, contextDir, _ := newBridgeServer(t)
	// The handover records the git head, so this needs a real
	// repository rather than the bare .git directory.
	gitInit(t, filepath.Dir(contextDir))

	text := ok(t, srv, "ctx_handover_latest", nil)
	wantContains(t, "latest before write", text, "No handovers found")

	ok(t, srv, "ctx_handover_write", map[string]interface{}{
		"title":   "Bridge parity",
		"summary": "Wired the command bridge.",
		"next":    "Run the review.",
		"facts":   "--not-a-flag stays text",
		"no_fold": true,
	})
	entries, err := os.ReadDir(filepath.Join(contextDir, "handovers"))
	if err != nil || len(entries) != 1 {
		t.Fatalf("handovers dir: %v entries, err %v", len(entries), err)
	}

	text = ok(t, srv, "ctx_handover_latest", nil)
	wantContains(t, "latest", text,
		"Handover: .context/handovers/", "Wired the command bridge.",
		"Run the review.", "--not-a-flag stays text",
	)
	text = ok(t, srv, "ctx_handover_list", nil)
	wantContains(t, "list", text, "Handovers (1, newest first)",
		entries[0].Name())
}

func TestBridgeHandoverWriteRequiresFields(t *testing.T) {
	srv, contextDir, _ := newBridgeServer(t)
	text, isErr := call(t, srv, "ctx_handover_write",
		map[string]interface{}{"title": "t", "summary": "s"})
	if !isErr {
		t.Fatalf("write without next succeeded: %s", text)
	}
	wantContains(t, "error", text, "next is required")
	if _, err := os.Stat(filepath.Join(contextDir, "handovers")); err == nil {
		t.Error("a handover was written despite the validation error")
	}
}

func TestBridgeKnowledgeBase(t *testing.T) {
	srv, contextDir, _ := newBridgeServer(t)

	text := ok(t, srv, "ctx_kb_topics", nil)
	wantContains(t, "topics without kb", text, "No knowledge base found")
	text = ok(t, srv, "ctx_kb_search", map[string]interface{}{"query": "x"})
	wantContains(t, "search without kb", text, "No knowledge base found")

	topic := filepath.Join(contextDir, "kb", "topics", "cursor-hooks")
	if err := os.MkdirAll(topic, 0o755); err != nil {
		t.Fatal(err)
	}
	page := "# Cursor Hooks\n\nHooks fire Asynchronously.\n"
	if err := os.WriteFile(
		filepath.Join(topic, "index.md"), []byte(page), 0o644,
	); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(
		filepath.Join(contextDir, "kb", "index.md"),
		[]byte("# KB\n"), 0o644,
	); err != nil {
		t.Fatal(err)
	}

	text = ok(t, srv, "ctx_kb_topics", nil)
	wantContains(t, "topics", text, "Topics (1):", "- cursor-hooks")

	text = ok(t, srv, "ctx_kb_read",
		map[string]interface{}{"topic": "cursor-hooks"})
	if text[:len(page)] != page {
		t.Errorf("read returned %q, want the page", text)
	}
	text = ok(t, srv, "ctx_kb_read", nil)
	wantContains(t, "read index", text, "# KB")

	text = ok(t, srv, "ctx_kb_search",
		map[string]interface{}{"query": "ASYNCHRONOUSLY"})
	wantContains(t, "search", text,
		"topics/cursor-hooks/index.md:3: Hooks fire Asynchronously.")
	text = ok(t, srv, "ctx_kb_search",
		map[string]interface{}{"query": "no-such-text"})
	wantContains(t, "search miss", text, "No matches")

	// A grouped topic is listed and read by its path; the group
	// folder holds no page of its own and is not listed.
	grouped := filepath.Join(
		contextDir, "kb", "topics", "networking", "dns-basics",
	)
	if err := os.MkdirAll(grouped, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(
		filepath.Join(grouped, "index.md"), []byte("# DNS basics\n"), 0o644,
	); err != nil {
		t.Fatal(err)
	}
	text = ok(t, srv, "ctx_kb_topics", nil)
	wantContains(t, "grouped topics", text,
		"Topics (2):", "- cursor-hooks", "- networking/dns-basics")
	if strings.Contains(text, "- networking\n") {
		t.Errorf("a group folder is listed as a topic:\n%s", text)
	}
	text = ok(t, srv, "ctx_kb_read",
		map[string]interface{}{"topic": "networking/dns-basics"})
	wantContains(t, "grouped read", text, "# DNS basics")
	text, groupErr := call(t, srv, "ctx_kb_read",
		map[string]interface{}{"topic": "networking"})
	if !groupErr || !strings.Contains(text, "topic not found: networking") {
		t.Errorf("group folder read: got (%v) %s", groupErr, text)
	}

	for _, bad := range []string{
		"../../TASKS.md", "..", "/etc", ".", "a/../../b",
		"networking/../cursor-hooks", "networking//dns-basics",
		"networking/dns-basics/", "/",
	} {
		got, isErr := call(t, srv, "ctx_kb_read",
			map[string]interface{}{"topic": bad})
		if !isErr || !strings.Contains(got, "invalid topic name") {
			t.Errorf("topic %q: got (%v) %s", bad, isErr, got)
		}
	}
	text, isErr := call(t, srv, "ctx_kb_read",
		map[string]interface{}{"topic": "missing"})
	if !isErr || !strings.Contains(text, "topic not found: missing") {
		t.Errorf("missing topic: got (%v) %s", isErr, text)
	}
}

func TestBridgeSkillRoundTrip(t *testing.T) {
	srv, contextDir, _ := newBridgeServer(t)

	// The source must be inside the project: over MCP a skill is
	// not installed from an arbitrary directory on the machine.
	source := filepath.Join(filepath.Dir(contextDir), "react-patterns")
	if err := os.MkdirAll(source, 0o755); err != nil {
		t.Fatal(err)
	}
	skill := "---\nname: react-patterns\ndescription: React idioms\n" +
		"---\n\nPrefer function components.\n"
	if err := os.WriteFile(
		filepath.Join(source, "SKILL.md"), []byte(skill), 0o644,
	); err != nil {
		t.Fatal(err)
	}

	ok(t, srv, "ctx_skill_install", map[string]interface{}{"source": source})
	text := ok(t, srv, "ctx_skill_list", nil)
	wantContains(t, "list", text, "react-patterns")
	text = ok(t, srv, "ctx_skill_get",
		map[string]interface{}{"name": "react-patterns"})
	wantContains(t, "get", text, "Prefer function components.")

	ok(t, srv, "ctx_skill_remove",
		map[string]interface{}{"name": "react-patterns"})
	if _, err := os.Stat(
		filepath.Join(contextDir, "skills", "react-patterns"),
	); err == nil {
		t.Error("skill directory still exists after remove")
	}
	text, isErr := call(t, srv, "ctx_skill_get",
		map[string]interface{}{"name": "react-patterns"})
	if !isErr {
		t.Errorf("get after remove succeeded: %s", text)
	}
}

func TestBridgeReminders(t *testing.T) {
	srv, _, _ := newBridgeServer(t)

	ok(t, srv, "ctx_remind_add",
		map[string]interface{}{"text": "--review the PR"})
	text := ok(t, srv, "ctx_remind", nil)
	wantContains(t, "list", text, "--review the PR")

	ok(t, srv, "ctx_remind_dismiss", map[string]interface{}{"id": float64(1)})
	text = ok(t, srv, "ctx_remind", nil)
	if strings.Contains(text, "--review the PR") {
		t.Errorf("reminder still listed after dismiss:\n%s", text)
	}
}

func TestBridgeTaskSnapshotAndArchive(t *testing.T) {
	srv, contextDir, _ := newBridgeServer(t)

	ok(t, srv, "ctx_task_snapshot", map[string]interface{}{"name": "before"})
	entries, err := os.ReadDir(filepath.Join(contextDir, "archive"))
	if err != nil || len(entries) != 1 ||
		!strings.Contains(entries[0].Name(), "before") {
		t.Fatalf("snapshot not written: %v, err %v", entries, err)
	}

	before, _ := os.ReadFile(filepath.Join(contextDir, "TASKS.md"))
	ok(t, srv, "ctx_task_archive", map[string]interface{}{"dry_run": true})
	after, _ := os.ReadFile(filepath.Join(contextDir, "TASKS.md"))
	if string(before) != string(after) {
		t.Error("dry-run archive changed TASKS.md")
	}
}

func TestBridgeContextReaders(t *testing.T) {
	srv, contextDir, _ := newBridgeServer(t)

	text := ok(t, srv, "ctx_agent", map[string]interface{}{
		"budget": float64(2000), "format": "json",
	})
	var packet map[string]interface{}
	if err := json.Unmarshal(
		[]byte(text[:strings.LastIndex(text, "}")+1]), &packet,
	); err != nil {
		t.Errorf("ctx_agent format=json is not JSON: %v\n%s", err, text)
	}
	// The cooldown is off: a second call returns the packet again.
	text = ok(t, srv, "ctx_agent", nil)
	wantContains(t, "second agent call", text, "Context Packet")

	text = ok(t, srv, "ctx_load", map[string]interface{}{"raw": true})
	wantContains(t, "load", text, "Build MCP server")

	text = ok(t, srv, "ctx_index", map[string]interface{}{
		"file": ".context/TASKS.md", "json": true,
	})
	if !strings.HasPrefix(strings.TrimSpace(text), "[") &&
		!strings.HasPrefix(strings.TrimSpace(text), "{") {
		t.Errorf("ctx_index json=true is not JSON:\n%s", text)
	}

	text = ok(t, srv, "ctx_doctor", nil)
	wantContains(t, "doctor", text, "Context initialized")
	steeringDir := filepath.Join(contextDir, "steering")
	if err := os.MkdirAll(steeringDir, 0o755); err != nil {
		t.Fatal(err)
	}
	rule := "---\nname: tech\ninclusion: always\n---\n\nUse Go.\n"
	if err := os.WriteFile(
		filepath.Join(steeringDir, "tech.md"), []byte(rule), 0o644,
	); err != nil {
		t.Fatal(err)
	}
	text = ok(t, srv, "ctx_steering_list", nil)
	wantContains(t, "steering list", text, "tech")
	text = ok(t, srv, "ctx_steering_preview",
		map[string]interface{}{"prompt": "write a handler"})
	wantContains(t, "steering preview", text, "tech")
	text = ok(t, srv, "ctx_dream_review", nil)
	wantContains(t, "dream review", text, "No pending proposals")
	text = ok(t, srv, "ctx_dream_status", nil)
	wantContains(t, "dream status", text, "No dream runs yet")
}

func TestBridgeDreamStatusReportsRunsAndFailure(t *testing.T) {
	srv, contextDir, _ := newBridgeServer(t)
	dreams := filepath.Join(filepath.Dir(contextDir), "dreams")
	run := filepath.Join(dreams, "20261205T010000Z")
	if err := os.MkdirAll(run, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(
		filepath.Join(run, "proposals.json"), []byte("[]"), 0o600,
	); err != nil {
		t.Fatal(err)
	}
	// A running pass holds the notebook lock; stale files do not
	// count as a running pass.
	lock, acquired, lockErr := ctxIo.SafeLockFile(
		filepath.Join(dreams, ".lock"), 0o600,
	)
	if lockErr != nil || !acquired {
		t.Fatalf("lock: acquired=%v err=%v", acquired, lockErr)
	}
	if err := os.WriteFile(
		filepath.Join(dreams, ".failed"), nil, 0o600,
	); err != nil {
		t.Fatal(err)
	}

	text := ok(t, srv, "ctx_dream_status", nil)
	wantContains(t, "dream status", text,
		"Published runs: 1", "Latest run: 20261205T010000Z",
		"Pending proposals: 0", "Pass running: true",
		"Last pass failed: true",
	)

	if err := ctxIo.SafeReleaseLock(lock); err != nil {
		t.Fatal(err)
	}
	text = ok(t, srv, "ctx_dream_status", nil)
	wantContains(t, "after release", text, "Pass running: false")
}

func TestBridgeDreamRunIsDetached(t *testing.T) {
	srv, _, spawned := newBridgeServer(t)
	text := ok(t, srv, "ctx_dream_run", map[string]interface{}{
		"source": "sessions", "lookback": float64(30), "force": true,
	})
	want := [][]string{{
		"dream", "--source=sessions", "--lookback=30", "--force=true",
	}}
	if !reflect.DeepEqual(*spawned, want) {
		t.Errorf("spawned %q, want %q", *spawned, want)
	}
	wantContains(t, "notice", text, "ctx dream", "4242")
}

func TestBridgeJournalImportDetachesOnlyFullRuns(t *testing.T) {
	// The dry run scans the user's session transcripts; point it
	// at an empty home so the test reads nothing of the machine's.
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", os.Getenv("HOME"))
	srv, _, spawned := newBridgeServer(t)

	ok(t, srv, "ctx_journal_import", map[string]interface{}{"all": true})
	want := [][]string{{"journal", "import", "--all=true", "--yes"}}
	if !reflect.DeepEqual(*spawned, want) {
		t.Fatalf("spawned %q, want %q", *spawned, want)
	}

	// A dry run prints its plan, so it runs in-process.
	call(t, srv, "ctx_journal_import",
		map[string]interface{}{"all": true, "dry_run": true})
	if len(*spawned) != 1 {
		t.Errorf("dry run was detached: %q", *spawned)
	}
}

func TestBridgeArgumentErrors(t *testing.T) {
	srv, _, _ := newBridgeServer(t)
	tests := []struct {
		tool string
		args map[string]interface{}
		want string
	}{
		{"ctx_dream_accept", nil, "id is required"},
		{
			"ctx_agent", map[string]interface{}{"budget": "big"},
			"budget must be of type integer",
		},
		{
			"ctx_journal_get", map[string]interface{}{"session": 7},
			"session must be of type string",
		},
		{
			"ctx_kb_note",
			map[string]interface{}{"text": strings.Repeat("x", 32_001)},
			"text exceeds maximum length",
		},
		{"ctx_kb_search", nil, "query is required"},
	}
	for _, tc := range tests {
		text, isErr := call(t, srv, tc.tool, tc.args)
		if !isErr || !strings.Contains(text, tc.want) {
			t.Errorf("%s: got (%v) %q, want error %q",
				tc.tool, isErr, text, tc.want)
		}
	}
}

// A command error reaches the client with the command's own text,
// and a value that looks like a flag is treated as a value.
func TestBridgeCommandErrorAndFlagInjection(t *testing.T) {
	srv, _, _ := newBridgeServer(t)
	text, isErr := call(t, srv, "ctx_dream_reject",
		map[string]interface{}{"id": "--note=injected"})
	if !isErr {
		t.Fatalf("reject of an unknown proposal succeeded: %s", text)
	}
	wantContains(t, "error", text, "--note=injected", "not found")
}

// Bridged commands are gated like the CLI: without a git tree
// they refuse to run.
func TestBridgeAppliesCLIGate(t *testing.T) {
	srv, contextDir, _ := newBridgeServer(t)
	if err := os.Remove(
		filepath.Join(filepath.Dir(contextDir), ".git"),
	); err != nil {
		t.Fatal(err)
	}
	text, isErr := call(t, srv, "ctx_skill_list", nil)
	if !isErr || !strings.Contains(text, "git") {
		t.Errorf("gated call: got (%v) %s", isErr, text)
	}
	// doctor is exempt on the CLI and stays exempt here.
	ok(t, srv, "ctx_doctor", nil)
}

func TestBridgeRecordsGovernance(t *testing.T) {
	srv, _, _ := newBridgeServer(t)

	ok(t, srv, "ctx_agent", nil)
	if !srv.deps.Session.ContextLoaded {
		t.Error("ctx_agent did not record a context load")
	}
	ok(t, srv, "ctx_skill_list", nil)
	if srv.deps.Session.CallsSinceWrite == 0 {
		t.Error("read-only calls should count toward calls since write")
	}
	ok(t, srv, "ctx_remind_add", map[string]interface{}{"text": "x"})
	reads := srv.deps.Session.CallsSinceWrite
	ok(t, srv, "ctx_task_snapshot", nil)
	if srv.deps.Session.CallsSinceWrite >= reads {
		t.Errorf(
			"a writing tool did not reset calls since write: %d -> %d",
			reads, srv.deps.Session.CallsSinceWrite,
		)
	}
}

// On the CLI, `ctx memory status` exits the process with code 2
// on drift. Over MCP the same report must come back as a normal
// result: an exit would end the server (and this test binary).
func TestBridgeMemoryStatusReportsDriftWithoutExiting(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	srv, contextDir, _ := newBridgeServer(t)

	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	memDir := filepath.Join(
		home, ".claude", "projects", mem.ProjectSlug(cwd), "memory",
	)
	if err := os.MkdirAll(memDir, 0o755); err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(memDir, "MEMORY.md")
	if err := os.WriteFile(source, []byte("- one\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	ok(t, srv, "ctx_memory_sync", map[string]interface{}{"dry_run": true})
	mirror := filepath.Join(contextDir, "memory", "mirror.md")
	if _, err := os.Stat(mirror); err == nil {
		t.Fatal("dry-run sync wrote the mirror")
	}
	ok(t, srv, "ctx_memory_sync", nil)
	if _, err := os.Stat(mirror); err != nil {
		t.Fatalf("sync did not write the mirror: %v", err)
	}
	synced := ok(t, srv, "ctx_memory_status", nil)

	later := time.Now().Add(time.Hour)
	if err := os.WriteFile(
		source, []byte("- one\n- two\n"), 0o644,
	); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(source, later, later); err != nil {
		t.Fatal(err)
	}
	drifted := ok(t, srv, "ctx_memory_status", nil)
	if drifted == synced {
		t.Errorf("status did not change after the source drifted:\n%s",
			drifted)
	}
	wantContains(t, "drifted status", drifted, "MEMORY.md", "2 lines")

	text := ok(t, srv, "ctx_memory_diff", nil)
	wantContains(t, "diff", text, "two")
}

// A background pass prints its outcome to a log; status shows it,
// so "started" is never the last thing a client hears.
func TestBridgeDreamStatusShowsBackgroundOutput(t *testing.T) {
	srv, contextDir, _ := newBridgeServer(t)
	logPath := filepath.Join(contextDir, "state", "mcp-dream.log")
	if err := os.MkdirAll(filepath.Dir(logPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(
		logPath, []byte("Nothing to dream about.\n"), 0o600,
	); err != nil {
		t.Fatal(err)
	}
	text := ok(t, srv, "ctx_dream_status", nil)
	wantContains(t, "status", text,
		"Last pass started with ctx_dream_run", "Nothing to dream about.",
		"Pass running: false",
	)
}

// The reviewer's exploit, end to end: a commit argument that is a
// git option must not rewrite a file, and ctx_trace stays
// read-only.
func TestBridgeTraceRejectsGitOptionInjection(t *testing.T) {
	srv, contextDir, _ := newBridgeServer(t)
	root := filepath.Dir(contextDir)
	gitInit(t, root)
	victim := filepath.Join(root, "victim.txt")
	if err := os.WriteFile(victim, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, evil := range []string{
		"--output=victim.txt", "--output=" + victim, "-o", "nonexistent",
	} {
		text, isErr := call(t, srv, "ctx_trace",
			map[string]interface{}{"commit": evil})
		if !isErr {
			t.Errorf("ctx_trace commit=%q succeeded: %s", evil, text)
		}
		text, isErr = call(t, srv, "ctx_trace_tag",
			map[string]interface{}{"commit": evil, "note": "n"})
		if !isErr {
			t.Errorf("ctx_trace_tag commit=%q succeeded: %s", evil, text)
		}
	}
	data, err := os.ReadFile(victim)
	if err != nil || string(data) != "keep" {
		t.Fatalf("victim file was rewritten: %q (err %v)", data, err)
	}

	text := ok(t, srv, "ctx_trace", map[string]interface{}{"commit": "HEAD"})
	wantContains(t, "trace HEAD", text, "init")
	text = ok(t, srv, "ctx_trace", map[string]interface{}{"last": float64(1)})
	wantContains(t, "trace last", text, "init")
}

func TestBridgeTraceTagFileAndChange(t *testing.T) {
	srv, contextDir, _ := newBridgeServer(t)
	root := filepath.Dir(contextDir)
	gitInit(t, root)
	if err := os.WriteFile(
		filepath.Join(root, "main.go"), []byte("package main\n"), 0o644,
	); err != nil {
		t.Fatal(err)
	}
	runGit(t, root, "add", "main.go")
	runGit(t, root, "commit", "-q", "-m", "add main")

	ok(t, srv, "ctx_trace_tag", map[string]interface{}{
		"commit": "HEAD", "note": "Hotfix for the outage",
	})
	text := ok(t, srv, "ctx_trace", map[string]interface{}{"commit": "HEAD"})
	wantContains(t, "trace after tag", text, "Hotfix for the outage")

	text = ok(t, srv, "ctx_trace_file",
		map[string]interface{}{"path": "main.go"})
	wantContains(t, "trace file", text, "add main")
	text, isErr := call(t, srv, "ctx_trace_file",
		map[string]interface{}{"path": "../outside.go"})
	if !isErr || !strings.Contains(text, "inside the project") {
		t.Errorf("escaping path: got (%v) %s", isErr, text)
	}

	text = ok(t, srv, "ctx_change", map[string]interface{}{"since": "24h"})
	wantContains(t, "change", text, "TASKS.md")
}

// The reviewer's other exploit: a skill name is a folder name.
// ".." must not remove the context directory or read outside it.
func TestBridgeSkillNameCannotTraverse(t *testing.T) {
	srv, contextDir, _ := newBridgeServer(t)
	if err := os.MkdirAll(
		filepath.Join(contextDir, "skills", "real"), 0o755,
	); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"..", ".", "../..", "real/.."} {
		text, isErr := call(t, srv, "ctx_skill_remove",
			map[string]interface{}{"name": name})
		if !isErr || !strings.Contains(text, "invalid skill name") {
			t.Errorf("remove %q: got (%v) %s", name, isErr, text)
		}
		text, isErr = call(t, srv, "ctx_skill_get",
			map[string]interface{}{"name": name})
		if !isErr {
			t.Errorf("get %q succeeded: %s", name, text)
		}
		text, isErr = call(t, srv, "ctx_agent",
			map[string]interface{}{"skill": name})
		if !isErr {
			t.Errorf("agent skill %q succeeded: %s", name, text)
		}
	}
	for _, path := range []string{
		filepath.Join(contextDir, "TASKS.md"),
		filepath.Join(contextDir, "skills", "real"),
	} {
		if _, err := os.Stat(path); err != nil {
			t.Errorf("%s did not survive: %v", path, err)
		}
	}
}

// File arguments stay inside the project.
func TestBridgeFileArgumentsAreConfined(t *testing.T) {
	srv, _, _ := newBridgeServer(t)
	outside := filepath.Join(t.TempDir(), "secret.md")
	if err := os.WriteFile(
		outside, []byte("## SECRET_TOKEN=abc123\n"), 0o644,
	); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		tool string
		args map[string]interface{}
	}{
		{"ctx_index", map[string]interface{}{"file": outside}},
		{"ctx_index", map[string]interface{}{"file": "../x.md"}},
		{"ctx_disclosure_inspect", map[string]interface{}{"file": outside}},
		{"ctx_skill_install", map[string]interface{}{
			"source": filepath.Dir(outside),
		}},
		{"ctx_dream_preview", map[string]interface{}{
			"id": "p1", "json_file": outside,
		}},
		{"ctx_dream_accept", map[string]interface{}{
			"id": "p1", "file": outside,
		}},
	} {
		text, isErr := call(t, srv, tc.tool, tc.args)
		if !isErr || !strings.Contains(text, "inside the project") {
			t.Errorf("%s %v: got (%v) %s", tc.tool, tc.args, isErr, text)
		}
		if strings.Contains(text, "SECRET_TOKEN") {
			t.Errorf("%s leaked the outside file", tc.tool)
		}
	}
}

// Machine-readable output must parse: no governance prose after it.
func TestBridgeJSONOutputCarriesNoGovernanceText(t *testing.T) {
	srv, _, _ := newBridgeServer(t)
	for _, tc := range []struct {
		tool string
		args map[string]interface{}
	}{
		{"ctx_sysinfo", map[string]interface{}{"json": true}},
		{"ctx_doctor", map[string]interface{}{"json": true}},
		{"ctx_index", map[string]interface{}{
			"file": ".context/TASKS.md", "json": true,
		}},
		{"ctx_agent", map[string]interface{}{"format": "json"}},
	} {
		text := ok(t, srv, tc.tool, tc.args)
		var parsed interface{}
		if err := json.Unmarshal([]byte(text), &parsed); err != nil {
			t.Errorf("%s: output is not JSON: %v\n%s", tc.tool, err, text)
		}
	}
	// Prose output still carries the nudge.
	text := ok(t, srv, "ctx_sysinfo", nil)
	wantContains(t, "prose output", text, "Session not started")
	// An argument the tool does not declare cannot switch it off.
	text = ok(t, srv, "ctx_status",
		map[string]interface{}{"json": true, "format": "json"})
	wantContains(t, "undeclared json", text, "Session not started")
}

// A dry run and a failed call are not writes: neither resets the
// persist nudge.
func TestBridgeOnlyRealWritesCountAsWrites(t *testing.T) {
	srv, _, _ := newBridgeServer(t)
	ok(t, srv, "ctx_skill_list", nil)
	before := srv.deps.Session.CallsSinceWrite

	ok(t, srv, "ctx_task_archive", map[string]interface{}{"dry_run": true})
	if got := srv.deps.Session.CallsSinceWrite; got != before+1 {
		t.Errorf("dry run reset the counter: %d -> %d", before, got)
	}
	call(t, srv, "ctx_kb_note", nil) // rejected: text is required
	if got := srv.deps.Session.CallsSinceWrite; got != before+2 {
		t.Errorf("failed call reset the counter: %d -> %d", before, got)
	}
	ok(t, srv, "ctx_sync", nil) // read-only: reports, never writes
	if got := srv.deps.Session.CallsSinceWrite; got != before+3 {
		t.Errorf("ctx_sync reset the counter: %d -> %d", before, got)
	}
}

// A call that selects nothing is an error naming the choice, not
// the command's help text returned as a success.
func TestBridgeSelectionRules(t *testing.T) {
	// The import dry run scans session transcripts; keep it hermetic.
	t.Setenv("HOME", t.TempDir())
	srv, _, spawned := newBridgeServer(t)
	for _, tc := range []struct {
		tool string
		args map[string]interface{}
		want string
	}{
		{"ctx_journal_import", nil, "one of these is required: session, all"},
		{
			"ctx_journal_import", map[string]interface{}{"all": false},
			"one of these is required: session, all",
		},
		{
			"ctx_journal_lock", map[string]interface{}{"all": false},
			"one of these is required: pattern, all",
		},
		{
			"ctx_remind_dismiss", map[string]interface{}{"id": float64(-1)},
			"id must not be negative",
		},
		{"ctx_journal_lock", nil, "one of these is required: pattern, all"},
		{"ctx_journal_unlock", nil, "one of these is required: pattern, all"},
		{"ctx_remind_dismiss", nil, "one of these is required: id, all"},
		{
			"ctx_journal_import",
			map[string]interface{}{"session": "abc", "all": true},
			"give only one of: session, all",
		},
		{
			"ctx_dream_preview", map[string]interface{}{"id": "p1"},
			"one of these is required: json_file, draft",
		},
		{
			"ctx_connection_subscribe",
			map[string]interface{}{"types": " , "}, "types is required",
		},
		{
			"ctx_agent", map[string]interface{}{"format": "xml"},
			"format must be one of: md, json",
		},
	} {
		text, isErr := call(t, srv, tc.tool, tc.args)
		if !isErr || !strings.Contains(text, tc.want) {
			t.Errorf("%s %v: got (%v) %q, want %q",
				tc.tool, tc.args, isErr, text, tc.want)
		}
	}
	if len(*spawned) != 0 {
		t.Errorf("an invalid call started a background process: %q", *spawned)
	}
}

// An inline draft is handed to the command as its --json-file, so
// a client that cannot write files can still complete a promote
// action. The scratch file is gone afterwards: a preview is
// read-only and leaves nothing behind.
func TestBridgeDreamDraftIsStagedAndRemoved(t *testing.T) {
	srv, contextDir, _ := newBridgeServer(t)
	root := filepath.Dir(contextDir)
	before := tree(t, root)

	text, isErr := call(t, srv, "ctx_dream_preview", map[string]interface{}{
		"id": "abc123", "draft": `{"content":"Lesson"}`,
	})
	// No such proposal exists, so the command fails after reading
	// its arguments; what matters is that it was reached.
	if !isErr || !strings.Contains(text, "abc123") {
		t.Errorf("preview of an unknown proposal: (%v) %s", isErr, text)
	}

	for _, tc := range []struct {
		args map[string]interface{}
		want string
	}{
		{
			map[string]interface{}{"id": "abc123", "draft": "{not json"},
			"draft must be valid JSON",
		},
		{
			map[string]interface{}{"id": "../../x", "draft": "{}"},
			"invalid id: ../../x",
		},
		{
			map[string]interface{}{"id": "/", "draft": "{}"},
			"invalid id: /",
		},
		{
			map[string]interface{}{"id": ".", "draft": "{}"},
			"invalid id: .",
		},
		{
			map[string]interface{}{"draft": "{}"},
			"id is required",
		},
		{
			map[string]interface{}{
				"id": "abc123", "draft": "{}", "json_file": "a.json",
			},
			"give only one of: json_file, draft",
		},
	} {
		got, gotErr := call(t, srv, "ctx_dream_preview", tc.args)
		if !gotErr || !strings.Contains(got, tc.want) {
			t.Errorf("%v: got (%v) %q, want %q", tc.args, gotErr, got, tc.want)
		}
	}

	if after := tree(t, root); !reflect.DeepEqual(before, after) {
		t.Errorf("ctx_dream_preview left files behind:\nbefore %q\nafter  %q",
			before, after)
	}
}

// tree lists every regular file under root, relative to it.
func tree(t *testing.T, root string) []string {
	t.Helper()
	var files []string
	err := filepath.WalkDir(root, func(
		path string, entry os.DirEntry, walkErr error,
	) error {
		if walkErr != nil {
			return walkErr
		}
		if !entry.IsDir() {
			rel, _ := filepath.Rel(root, path)
			files = append(files, rel)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// Without a registered hub the connection tools fail fast with the
// command's own error; they must never hang the server.
func TestBridgeConnectionToolsFailFastWithoutAHub(t *testing.T) {
	srv, _, _ := newBridgeServer(t)
	for _, tc := range []struct {
		tool string
		args map[string]interface{}
	}{
		{"ctx_connection_status", nil},
		{"ctx_connection_sync", nil},
		{"ctx_connection_publish", map[string]interface{}{
			"type": "learning", "content": "x",
		}},
	} {
		start := time.Now()
		if _, isErr := call(t, srv, tc.tool, tc.args); !isErr {
			t.Errorf("%s succeeded without a hub", tc.tool)
		}
		if elapsed := time.Since(start); elapsed > 10*time.Second {
			t.Errorf("%s took %s without a hub", tc.tool, elapsed)
		}
	}
}

// repoRoot returns the repository root, found from this file's
// location because the test servers change the working directory.
func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate the test file")
	}
	return filepath.Join(filepath.Dir(file), "..", "..", "..")
}

// Every tool the server lists has a section in the reference page,
// with every argument named in it.
func TestToolReferenceDocumentsEveryTool(t *testing.T) {
	srv, _, _ := newBridgeServer(t)
	doc, err := os.ReadFile(filepath.Join(
		repoRoot(t), "docs", "cli", "mcp.md",
	))
	if err != nil {
		t.Fatalf("read reference: %v", err)
	}
	resp := request(t, srv, "tools/list", nil)
	raw, _ := json.Marshal(resp.Result)
	var result proto.ToolListResult
	if err := json.Unmarshal(raw, &result); err != nil {
		t.Fatal(err)
	}
	sections := strings.Split(string(doc), "\n### `")
	byName := map[string]string{}
	for _, section := range sections[1:] {
		name, _, _ := strings.Cut(section, "`")
		byName[name] = section
	}
	for _, tool := range result.Tools {
		section, found := byName[tool.Name]
		if !found {
			t.Errorf("docs/cli/mcp.md has no section for %s", tool.Name)
			continue
		}
		for arg := range tool.InputSchema.Properties {
			if !strings.Contains(section, "| `"+arg+"`") {
				t.Errorf("docs/cli/mcp.md: %s does not document %q",
					tool.Name, arg)
			}
		}
	}
}
