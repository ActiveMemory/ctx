//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package assets

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"testing"

	cfgAgy "github.com/ActiveMemory/ctx/internal/config/agy"
	"github.com/ActiveMemory/ctx/internal/config/asset"
	cfgCodex "github.com/ActiveMemory/ctx/internal/config/codex"
	embedCmd "github.com/ActiveMemory/ctx/internal/config/embed/cmd"
	cfgEvent "github.com/ActiveMemory/ctx/internal/config/event"
	cFlag "github.com/ActiveMemory/ctx/internal/config/flag"
	"github.com/ActiveMemory/ctx/internal/config/hook"
	cfgJournal "github.com/ActiveMemory/ctx/internal/config/journal"
)

// agyPluginManifest is the subset of internal/assets/agy/plugin.json
// inspected by the guard.
type agyPluginManifest struct {
	Name        string `json:"name"`
	DisplayName string `json:"displayName"`
	Version     string `json:"version"`
	Description string `json:"description"`
	Logo        string `json:"logo"`
}

// TestAgyPluginManifest asserts that the Antigravity plugin manifest
// has name == "ctx", carries the repo version, and points to a valid
// logo that resolves in the embedded FS.
func TestAgyPluginManifest(t *testing.T) {
	data, err := FS.ReadFile(asset.PathAgyPluginJSON)
	if err != nil {
		t.Fatalf("read %s: %v", asset.PathAgyPluginJSON, err)
	}
	var m agyPluginManifest
	if unmarshalErr := json.Unmarshal(data, &m); unmarshalErr != nil {
		t.Fatalf("parse %s: %v", asset.PathAgyPluginJSON, unmarshalErr)
	}
	if m.Name != "ctx" {
		t.Errorf("name = %q, want %q", m.Name, "ctx")
	}
	if want := repoVersion(t); m.Version != want {
		t.Errorf("version = %q, want %q (VERSION file)", m.Version, want)
	}
	if m.Logo == "" {
		t.Error("logo is empty")
	} else {
		logoPath := path.Join(asset.DirAgy, m.Logo)
		if _, statErr := fs.Stat(FS, logoPath); statErr != nil {
			t.Errorf(
				"logo %q not found in embedded FS (%s): %v",
				m.Logo, logoPath, statErr,
			)
		}
	}
}

// agyMCPConfig represents the structure of agy/mcp_config.json.
type agyMCPConfig struct {
	MCPServers map[string]struct {
		Command string   `json:"command"`
		Args    []string `json:"args"`
	} `json:"mcpServers"`
}

// TestAgyMCPConfig asserts that mcp_config.json registers the ctx MCP
// server with command "ctx" and args ["mcp", "serve"].
func TestAgyMCPConfig(t *testing.T) {
	data, err := FS.ReadFile(asset.PathAgyMCPJSON)
	if err != nil {
		t.Fatalf("read %s: %v", asset.PathAgyMCPJSON, err)
	}
	var cfg agyMCPConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		t.Fatalf("parse %s: %v", asset.PathAgyMCPJSON, err)
	}
	server, ok := cfg.MCPServers["ctx"]
	if !ok {
		t.Fatalf("%s missing mcpServers.ctx", asset.PathAgyMCPJSON)
	}
	if server.Command != "ctx" {
		t.Errorf("command = %q, want %q", server.Command, "ctx")
	}
	wantArgs := []string{"mcp", "serve"}
	if !slices.Equal(server.Args, wantArgs) {
		t.Errorf("args = %v, want %v", server.Args, wantArgs)
	}
}

// agyCallerSuffix ends every Antigravity hook command: the flag that
// selects the Antigravity hook protocol.
var agyCallerSuffix = " " + cFlag.PrefixLong + cFlag.Caller + " " +
	hook.ToolAgy

// TestAgyHooksManifestShape asserts that hooks.json has the top-level
// "ctx" group, valid lifecycle events, and non-empty commands that each
// end with --caller agy, the flag that selects the Antigravity hook
// protocol.
func TestAgyHooksManifestShape(t *testing.T) {
	callerSuffix := agyCallerSuffix
	data, err := FS.ReadFile(asset.PathAgyHooksJSON)
	if err != nil {
		t.Fatalf("read %s: %v", asset.PathAgyHooksJSON, err)
	}
	var manifest map[string]map[string]json.RawMessage
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatalf("parse %s: %v", asset.PathAgyHooksJSON, err)
	}
	ctxHooks, ok := manifest["ctx"]
	if !ok {
		t.Fatalf(
			"%s missing top-level %q hook group",
			asset.PathAgyHooksJSON, "ctx",
		)
	}

	validEvents := []string{
		"SessionStart",
		"PreInvocation",
		"PreToolUse",
		"PostToolUse",
		"PostInvocation",
		"Stop",
	}

	for event := range ctxHooks {
		if !slices.Contains(validEvents, event) {
			t.Errorf("unexpected event %q in hooks.json", event)
		}
	}
	for _, event := range validEvents {
		raw, ok := ctxHooks[event]
		if !ok {
			t.Errorf("missing expected event %q in hooks.json", event)
			continue
		}
		var flatHandlers []struct {
			Type    string `json:"type"`
			Command string `json:"command"`
		}
		var matcherGroups []struct {
			Matcher string `json:"matcher"`
			Hooks   []struct {
				Type    string `json:"type"`
				Command string `json:"command"`
			} `json:"hooks"`
		}

		if event == "PreToolUse" || event == "PostToolUse" {
			if err := json.Unmarshal(raw, &matcherGroups); err != nil {
				t.Errorf("%s: unmarshal matcher groups: %v", event, err)
			}
			if len(matcherGroups) == 0 {
				t.Errorf("%s: no matcher groups configured", event)
			}
			for i, g := range matcherGroups {
				if g.Matcher == "" {
					t.Errorf("%s group %d: empty matcher", event, i)
				}
				if len(g.Hooks) == 0 {
					t.Errorf("%s group %d: no hooks configured", event, i)
				}
				for j, h := range g.Hooks {
					if h.Type != "command" {
						t.Errorf(
							"%s group %d hook %d: type = %q, want %q",
							event, i, j, h.Type, "command",
						)
					}
					if strings.TrimSpace(h.Command) == "" {
						t.Errorf(
							"%s group %d hook %d: command is empty",
							event, i, j,
						)
					}
					if !strings.HasSuffix(h.Command, callerSuffix) {
						t.Errorf(
							"%s group %d hook %d: %q does not end with %q",
							event, i, j, h.Command, callerSuffix,
						)
					}
				}
			}
		} else {
			if err := json.Unmarshal(raw, &flatHandlers); err != nil {
				t.Errorf("%s: unmarshal flat handlers: %v", event, err)
			}
			if len(flatHandlers) == 0 {
				t.Errorf("%s: no handlers configured", event)
			}
			for i, h := range flatHandlers {
				if h.Type != "command" {
					t.Errorf(
						"%s handler %d: type = %q, want %q",
						event, i, h.Type, "command",
					)
				}
				if strings.TrimSpace(h.Command) == "" {
					t.Errorf("%s handler %d: command is empty", event, i)
				}
				if !strings.HasSuffix(h.Command, callerSuffix) {
					t.Errorf("%s handler %d: %q does not end with %q",
						event, i, h.Command, callerSuffix)
				}
			}
		}
	}
}

// agyClaudeMatcherAlias maps a Claude Code tool matcher to the
// Antigravity tool that stands in for it. A tool-scoped Claude hook
// whose matcher is missing here fails TestAgyHooksParityWithClaude
// until it is mapped.
var agyClaudeMatcherAlias = map[string]string{
	hook.ToolBash:   cfgAgy.ToolRunCommand,
	"Edit":          cfgAgy.ToolEditFile,
	"Write":         cfgAgy.ToolWriteFile,
	"EnterPlanMode": cfgAgy.ToolEnterPlanMode,
}

// ctxSystemPrefix starts every `ctx system …` hook command.
const ctxSystemPrefix = "ctx system "

// agyGateTail and agyHeartbeatTail are the Claude Code hooks that
// Antigravity wires under events of its own (see agyEventsFor).
// agyStopTail is the Antigravity Stop hook, which stands in for the
// Claude SessionEnd journal import: it starts the same import.
var (
	agyGateTail      = ctxSystemPrefix + embedCmd.UseSystemContextLoadGate
	agyHeartbeatTail = ctxSystemPrefix + embedCmd.UseSystemHeartbeat
	agyStopTail      = ctxSystemPrefix + embedCmd.UseSystemSessionEvent +
		" " + cFlag.PrefixLong + cFlag.Type + " " + cfgEvent.TypeEnd
	claudeImportPrefix = "ctx " + cfgJournal.ArgJournal + " " +
		cfgJournal.ArgImport + " "
)

// agyHookItem is one element of an Antigravity event array: a flat
// handler (SessionStart, PreInvocation, PostInvocation, Stop) or a
// matcher group (PreToolUse, PostToolUse).
type agyHookItem struct {
	Command  string        `json:"command"`
	Matcher  string        `json:"matcher"`
	Handlers []hookHandler `json:"hooks"`
}

// readAgyHooks flattens the embedded Antigravity manifest into
// event → (matcher, command) entries, in manifest order, with the
// `--caller agy` suffix stripped (TestAgyHooksManifestShape checks
// that every command carries it).
func readAgyHooks(t *testing.T) map[string][]hookEntry {
	t.Helper()
	data, err := FS.ReadFile(asset.PathAgyHooksJSON)
	if err != nil {
		t.Fatalf("read %s: %v", asset.PathAgyHooksJSON, err)
	}
	var m map[string]map[string][]agyHookItem
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatalf("parse %s: %v", asset.PathAgyHooksJSON, err)
	}
	events, ok := m[cfgAgy.KeyCtx]
	if !ok {
		t.Fatalf(
			"%s: missing %q hook group",
			asset.PathAgyHooksJSON, cfgAgy.KeyCtx,
		)
	}
	tail := func(command string) string {
		return strings.TrimSuffix(command, agyCallerSuffix)
	}
	out := make(map[string][]hookEntry, len(events))
	for event, items := range events {
		for _, it := range items {
			if it.Command != "" {
				out[event] = append(out[event],
					hookEntry{Tail: tail(it.Command)})
			}
			for _, h := range it.Handlers {
				out[event] = append(out[event], hookEntry{
					Matcher: it.Matcher, Tail: tail(h.Command),
				})
			}
		}
	}
	return out
}

// agyEventsFor returns the Antigravity events a Claude Code hook
// must be wired under and the command it runs there
// (specs/agy-integration.md "Hook Lifecycle Mapping"). Antigravity
// has no UserPromptSubmit: the prompt nudges run before each model
// call and the heartbeat after it. Its PreToolUse cannot inject
// steps, so the load gate runs on SessionStart and PreInvocation,
// and the `ctx agent` packet rides in the gate's SessionStart
// response. It has no session end either: Stop runs session-event,
// which starts the journal import.
func agyEventsFor(claudeEvent, tail string) ([]string, string) {
	switch {
	case strings.HasPrefix(tail, agentTailPrefix):
		return []string{cfgAgy.EventSessionStart}, agyGateTail
	case tail == agyGateTail:
		return []string{
			cfgAgy.EventSessionStart, cfgAgy.EventPreInvocation,
		}, tail
	case tail == agyHeartbeatTail:
		return []string{cfgAgy.EventPostInvocation}, tail
	case claudeEvent == cfgCodex.EventUserPromptSubmit:
		return []string{cfgAgy.EventPreInvocation}, tail
	case claudeEvent == cfgCodex.EventSessionEnd &&
		strings.HasPrefix(tail, claudeImportPrefix):
		return []string{cfgAgy.EventStop}, agyStopTail
	}
	return []string{claudeEvent}, tail
}

// agyMatcherCompatible reports whether an Antigravity hook under
// agyEvent with agyMatcher stands in for a Claude Code hook under
// claudeEvent with claudeMatcher: any matcher when the hook moved
// to another event, otherwise the aliased Antigravity tool must be
// one of the `|`-alternatives of agyMatcher.
func agyMatcherCompatible(
	claudeEvent, claudeMatcher, agyEvent, agyMatcher string,
) bool {
	if claudeEvent != agyEvent {
		return true
	}
	alias, ok := agyClaudeMatcherAlias[claudeMatcher]
	return ok && slices.Contains(strings.Split(agyMatcher, "|"), alias)
}

// TestAgyHooksParityWithClaude asserts the Antigravity manifest
// wires the same `ctx …` commands as the Claude Code manifest,
// under the mapping in agyEventsFor, keeps the Claude
// UserPromptSubmit order for the PreInvocation nudges, and runs the
// load gate first on SessionStart and PreInvocation. A hook added
// to the Claude manifest fails here until it is mirrored; an
// Antigravity-only hook fails until it is justified by a Claude
// counterpart.
func TestAgyHooksParityWithClaude(t *testing.T) {
	claude := tails(t, claudeHooksPath, readClaudeHooks(t), claudeHookAnchor)
	agy := readAgyHooks(t)

	// Claude → Antigravity: every Claude hook has a counterpart
	// under each mapped event with a compatible matcher.
	for claudeEvent, entries := range claude {
		for _, e := range entries {
			events, tail := agyEventsFor(claudeEvent, e.Tail)
			for _, agyEvent := range events {
				found := hasCounterpart(
					agy[agyEvent], tail,
					func(agyMatcher string) bool {
						return agyMatcherCompatible(
							claudeEvent, e.Matcher, agyEvent, agyMatcher,
						)
					},
				)
				if !found {
					t.Errorf(
						"Claude %s [%q] %q has no Antigravity counterpart %q under %s",
						claudeEvent, e.Matcher, e.Tail, tail, agyEvent,
					)
				}
			}
		}
	}

	// Antigravity → Claude: every Antigravity hook traces back to a
	// Claude hook.
	for agyEvent, entries := range agy {
		for _, e := range entries {
			found := false
			for claudeEvent, claudeEntries := range claude {
				found = found || slices.ContainsFunc(
					claudeEntries,
					func(c hookEntry) bool {
						events, tail := agyEventsFor(claudeEvent, c.Tail)
						return tail == e.Tail &&
							slices.Contains(events, agyEvent) &&
							agyMatcherCompatible(
								claudeEvent, c.Matcher, agyEvent, e.Matcher,
							)
					},
				)
			}
			if !found {
				t.Errorf(
					"Antigravity %s [%q] %q has no Claude counterpart",
					agyEvent, e.Matcher, e.Tail,
				)
			}
		}
	}

	// The gate runs first, so a conversation whose SessionStart did
	// not load context gets the packet before any nudge.
	for _, event := range []string{
		cfgAgy.EventSessionStart, cfgAgy.EventPreInvocation,
	} {
		if es := agy[event]; len(es) == 0 || es[0].Tail != agyGateTail {
			t.Errorf("%s: first handler must be %q", event, agyGateTail)
		}
	}

	// The PreInvocation nudges keep the Claude UserPromptSubmit
	// order (context size first).
	var want, got []string
	for _, e := range claude[cfgCodex.EventUserPromptSubmit] {
		if e.Tail != agyHeartbeatTail {
			want = append(want, e.Tail)
		}
	}
	for _, e := range agy[cfgAgy.EventPreInvocation] {
		if e.Tail != agyGateTail {
			got = append(got, e.Tail)
		}
	}
	if len(want) == 0 {
		t.Fatal("Claude manifest wires no UserPromptSubmit nudges")
	}
	if !slices.Equal(got, want) {
		t.Errorf(
			"PreInvocation nudges differ from Claude UserPromptSubmit\n"+
				"   agy: %q\nclaude: %q",
			got, want,
		)
	}
}

// treeFiles returns every file under root in fsys, keyed by its
// slash path relative to root.
func treeFiles(
	t *testing.T, fsys fs.FS, root string,
) map[string][]byte {
	t.Helper()
	sub, subErr := fs.Sub(fsys, root)
	if subErr != nil {
		t.Fatalf("sub %s: %v", root, subErr)
	}
	files := make(map[string][]byte)
	walkErr := fs.WalkDir(sub, ".",
		func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			data, readErr := fs.ReadFile(sub, p)
			files[p] = data
			return readErr
		})
	if walkErr != nil {
		t.Fatalf("walk %s: %v", root, walkErr)
	}
	return files
}

// TestAgyPluginTree asserts that the embedded Antigravity plugin,
// which ctx setup agy --plugin writes, holds exactly the files of
// internal/assets/agy, which agy plugin install copies from a
// checkout, and that it ships no rules/: plugin rules apply in every
// workspace while the plugin is enabled, so ctx instructions stay per
// project in AGENTS.md.
func TestAgyPluginTree(t *testing.T) {
	embedded := treeFiles(t, FS, asset.DirAgy)
	onDisk := treeFiles(t, os.DirFS("."), asset.DirAgy)
	for rel, data := range onDisk {
		if got, ok := embedded[rel]; !ok || !bytes.Equal(got, data) {
			t.Errorf("%s/%s: on disk but not embedded; check embed.go",
				asset.DirAgy, rel)
		}
	}
	for rel := range embedded {
		if _, ok := onDisk[rel]; !ok {
			t.Errorf("%s/%s: embedded but not on disk", asset.DirAgy, rel)
		}
		if strings.HasPrefix(rel, "rules/") {
			t.Errorf("%s/%s: the plugin must ship no rules/; ctx "+
				"instructions stay in the project's AGENTS.md",
				asset.DirAgy, rel)
		}
	}
}

// TestAgySkills asserts that the Antigravity skill tree is a byte copy
// of the Codex skill tree (Codex and Antigravity share .agents/skills,
// so both deploy that one tree), and that its skills contain no
// `allowed-tools:` frontmatter, stay under the 24,000-byte body cap,
// close every code fence they open (in SKILL.md and in a split's
// references/extended.md), and cite only embedded reference files.
// Content parity with the canonical skills is TestSyncedSkillParity's.
func TestAgySkills(t *testing.T) {
	codexFiles := treeFiles(t, FS, asset.DirCodexSkills)
	agyFiles := treeFiles(t, FS, asset.DirAgySkills)
	for rel, data := range codexFiles {
		agyData, ok := agyFiles[rel]
		if !ok || !bytes.Equal(agyData, data) {
			t.Errorf(
				"%s: missing or not a byte copy of %s; "+
					"run make sync-agy-skills",
				path.Join(asset.DirAgySkills, rel),
				path.Join(asset.DirCodexSkills, rel),
			)
		}
	}
	for rel := range agyFiles {
		if _, ok := codexFiles[rel]; !ok {
			t.Errorf(
				"%s: no Codex counterpart; run make sync-agy-skills",
				path.Join(asset.DirAgySkills, rel),
			)
		}
	}

	reRef := regexp.MustCompile(`references/[A-Za-z0-9._-]+`)
	fence := []byte("---")
	// The size split must not cut inside a code fence: a half with an
	// odd number of fence lines leaves a block open, so the rest of the
	// file renders as code.
	reCodeFence := regexp.MustCompile("(?m)^[ \t]*```")
	checkFences := func(p string, data []byte) {
		if n := len(reCodeFence.FindAll(data, -1)); n%2 != 0 {
			t.Errorf("%s: %d code-fence lines; a fence is left open", p, n)
		}
	}

	for _, name := range skillDirs(t, asset.DirAgySkills) {
		skillPath := path.Join(asset.DirAgySkills, name, asset.FileSKILLMd)
		body, err := FS.ReadFile(skillPath)
		if err != nil {
			t.Errorf("read %s: %v", skillPath, err)
			continue
		}
		checkFences(skillPath, body)

		lines := bytes.Split(body, []byte("\n"))
		for i, line := range lines {
			if bytes.HasPrefix(bytes.TrimSpace(line), []byte("allowed-tools:")) {
				t.Errorf(
					"%s:%d: carries allowed-tools: frontmatter",
					skillPath, i+1,
				)
			}
		}

		// Body after YAML frontmatter
		fmEnd := -1
		if len(lines) > 0 && bytes.Equal(bytes.TrimSpace(lines[0]), fence) {
			for i := 1; i < len(lines); i++ {
				if bytes.Equal(bytes.TrimSpace(lines[i]), fence) {
					fmEnd = i
					break
				}
			}
		}
		var contentAfterFM []byte
		if fmEnd != -1 && fmEnd+1 < len(lines) {
			contentAfterFM = bytes.Join(lines[fmEnd+1:], []byte("\n"))
		} else {
			contentAfterFM = body
		}

		// Antigravity strict validator limit: body <= 24,000 bytes
		if len(contentAfterFM) > 24000 {
			t.Errorf(
				"%s: body size %d exceeds Antigravity 24,000-byte limit",
				skillPath, len(contentAfterFM),
			)
		}

		// Check every cited references/... exists in embedded FS
		for _, ref := range reRef.FindAllString(string(body), -1) {
			refPath := path.Join(asset.DirAgySkills, name, ref)
			if _, statErr := fs.Stat(FS, refPath); statErr != nil {
				t.Errorf(
					"%s cites %s but it is not embedded: %v",
					skillPath, ref, statErr,
				)
			}
		}

		// If references/extended.md exists, verify its citations as well
		extendedPath := path.Join(
			asset.DirAgySkills, name, asset.DirReferences, "extended.md",
		)
		if extBody, extErr := FS.ReadFile(extendedPath); extErr == nil {
			checkFences(extendedPath, extBody)
			for _, ref := range reRef.FindAllString(string(extBody), -1) {
				refPath := path.Join(asset.DirAgySkills, name, ref)
				if _, statErr := fs.Stat(FS, refPath); statErr != nil {
					t.Errorf(
						"%s cites %s but it is not embedded: %v",
						extendedPath, ref, statErr,
					)
				}
			}
		}
	}
}
