//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package dream

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"

	cfgDream "github.com/ActiveMemory/ctx/internal/config/dream"
	"github.com/ActiveMemory/ctx/internal/config/regex"
	cfgSanitize "github.com/ActiveMemory/ctx/internal/config/sanitize"
	cfgToken "github.com/ActiveMemory/ctx/internal/config/token"
	"github.com/ActiveMemory/ctx/internal/entity"
	"github.com/ActiveMemory/ctx/internal/i18n"
)

// shellTool reports whether name identifies a shell execution tool
// across supported AI coding harnesses.
//
// Parameters:
//   - name: tool name from a ToolUse block
//
// Returns:
//   - bool: true when name matches a known shell execution tool
func shellTool(name string) bool {
	folded := i18n.Fold(strings.TrimSpace(name))
	return stringInSlice(folded, cfgDream.EpisodeShellTools)
}

// editTool reports whether name identifies a file-mutating edit or
// write tool across supported AI coding harnesses.
//
// Parameters:
//   - name: tool name from a ToolUse block
//
// Returns:
//   - bool: true when name matches a known file edit or write tool
func editTool(name string) bool {
	folded := i18n.Fold(strings.TrimSpace(name))
	return stringInSlice(folded, cfgDream.EpisodeEditTools)
}

// booleanProbe reports whether a failing tool invocation is a harmless
// read-only boolean probe (such as rg/grep exit 1, git check-ignore,
// git diff --quiet, or test -f) rather than actionable friction.
// Genuine syntax, flag, permission, or missing-binary errors and
// compound commands containing non-probe steps return false.
//
// Parameters:
//   - toolName: tool name from the ToolUse block
//   - command: shell command string or search query
//   - errorSnippet: error output text from the matching ToolResult
//
// Returns:
//   - bool: true when the failure is a benign boolean probe
func booleanProbe(toolName, command, errorSnippet string) bool {
	if fatalErrorSnippet(errorSnippet) {
		return false
	}
	foldedTool := i18n.Fold(strings.TrimSpace(toolName))
	if stringInSlice(foldedTool, cfgDream.EpisodeSearchTools) {
		return true
	}
	if !shellTool(toolName) {
		return false
	}
	cleaned := stripEnvPrefixes(command)
	segments := splitShellSegments(cleaned)
	if len(segments) == 0 {
		return false
	}
	for _, seg := range segments {
		if !probeSegment(seg) {
			return false
		}
	}
	return true
}

// healthyOneStepTDD reports whether a failure sequence represents a
// clean single-iteration fail-edit-pass TDD loop rather than repeated
// friction or a mid-session pivot.
//
// Parameters:
//   - failCount: number of failing calls in the sequence
//   - editCount: number of intervening file edits
//   - resolved: true when the sequence ended with a passing step
//   - pivoted: true when the resolution required a flag or command pivot
//
// Returns:
//   - bool: true only for 1 failure, 1 edit, resolved, and not pivoted
func healthyOneStepTDD(
	failCount, editCount int, resolved, pivoted bool,
) bool {
	return failCount == 1 && editCount == 1 && resolved && !pivoted
}

// sessionWrappedUp reports whether sess contains an explicit wrap-up
// ceremony signal: a user /ctx-wrap-up invocation, a Skill tool call
// targeting ctx-wrap-up, or a shell command running ctx handover write.
//
// Parameters:
//   - sess: parsed conversation session to inspect
//
// Returns:
//   - bool: true when an explicit wrap-up signal is present
func sessionWrappedUp(sess *entity.Session) bool {
	if sess == nil {
		return false
	}
	for _, msg := range sess.Messages {
		if msg.BelongsToUser() &&
			regex.EpisodeWrapUpSlash.MatchString(msg.Text) {
			return true
		}
		for _, tu := range msg.ToolUses {
			folded := i18n.Fold(strings.TrimSpace(tu.Name))
			if folded == cfgDream.EpisodeToolSkill &&
				wrapUpSkillInput(tu.Input) {
				return true
			}
			if shellTool(tu.Name) &&
				handoverWriteCommand(toolCommand(tu.Input)) {
				return true
			}
		}
	}
	return false
}

// verificationCommand checks whether a passing shell command runs a
// recognized test, build, lint, typecheck, or ctx health verification
// command and returns the env-stripped normalized command string.
//
// Parameters:
//   - toolName: tool name from the ToolUse block
//   - command: raw shell command string
//   - isError: true when the tool result reported a failure
//
// Returns:
//   - string: normalized verification command when recognized, else ""
//   - bool: true when the command is a green verification command
func verificationCommand(
	toolName, command string, isError bool,
) (string, bool) {
	if isError || !shellTool(toolName) {
		return "", false
	}
	normalized := stripEnvPrefixes(command)
	fields := strings.Fields(normalized)
	if len(fields) == 0 {
		return "", false
	}
	head := baseCommand(fields[0])
	if stringInSlice(head, cfgDream.EpisodeVerifySingleTools) {
		return normalized, true
	}
	if len(fields) >= 2 {
		sub := i18n.Fold(fields[1])
		if subs, ok := cfgDream.EpisodeVerifyTwoWord[head]; ok &&
			stringInSlice(sub, subs) {
			return normalized, true
		}
	}
	return "", false
}

// fatalErrorSnippet reports whether errorSnippet carries markers of a
// genuine command syntax, flag, permission, or missing-binary failure.
//
// Parameters:
//   - errorSnippet: error output from a failing tool call
//
// Returns:
//   - bool: true when any fatal error indicator is present
func fatalErrorSnippet(errorSnippet string) bool {
	folded := i18n.Fold(errorSnippet)
	for _, marker := range cfgDream.EpisodeFatalErrorMarkers {
		if strings.Contains(folded, marker) {
			return true
		}
	}
	return false
}

// probeSegment reports whether a single shell pipeline or list segment
// executes a recognized read-only boolean probe command.
//
// Parameters:
//   - seg: single command segment without unquoted list separators
//
// Returns:
//   - bool: true when seg is a benign read-only probe
func probeSegment(seg string) bool {
	cleaned := stripEnvPrefixes(seg)
	fields := strings.Fields(cleaned)
	if len(fields) == 0 {
		return false
	}
	head := baseCommand(fields[0])
	if stringInSlice(head, cfgDream.EpisodeProbeHeads) {
		return true
	}
	if head == cfgDream.EpisodeCmdTest {
		return testProbe(fields)
	}
	if head == cfgDream.EpisodeCmdCommand {
		return len(fields) >= 2 &&
			i18n.Fold(fields[1]) == cfgDream.EpisodeFlagCommandV
	}
	if head == cfgDream.EpisodeCmdGit {
		return gitProbe(fields)
	}
	return false
}

// testProbe reports whether a tokenized POSIX test invocation checks a
// read-only boolean predicate flag (-f, -d, -e, -s, -n, -z), with an
// optional leading negation operator (!).
//
// Parameters:
//   - fields: whitespace-split tokens beginning with "test"
//
// Returns:
//   - bool: true when a recognized boolean test flag follows
func testProbe(fields []string) bool {
	idx := 1
	if idx < len(fields) && fields[idx] == cfgToken.PrefixBang {
		idx++
	}
	if idx >= len(fields) {
		return false
	}
	return stringInSlice(
		i18n.Fold(fields[idx]), cfgDream.EpisodeTestProbeFlags,
	)
}

// gitProbe reports whether a tokenized git command is a read-only
// boolean probe (git grep, git check-ignore, or git diff with --quiet
// or --exit-code).
//
// Parameters:
//   - fields: whitespace-split tokens beginning with "git"
//
// Returns:
//   - bool: true when the git subcommand and flags form a probe
func gitProbe(fields []string) bool {
	sub, rest := gitSubcommand(fields)
	switch sub {
	case cfgDream.EpisodeGitSubcmdGrep,
		cfgDream.EpisodeGitSubcmdCheckIgnore:
		return true
	case cfgDream.EpisodeGitSubcmdDiff:
		for _, arg := range rest {
			if stringInSlice(
				i18n.Fold(arg), cfgDream.EpisodeGitDiffProbeFlags,
			) {
				return true
			}
		}
	}
	return false
}

// gitSubcommand skips leading git global options to return the folded
// subcommand name and its remaining argument slice.
//
// Parameters:
//   - fields: whitespace-split tokens beginning with "git"
//
// Returns:
//   - string: folded git subcommand name, or "" if none present
//   - []string: argument tokens following the subcommand
func gitSubcommand(fields []string) (string, []string) {
	i := 1
	for i < len(fields) {
		arg := fields[i]
		if !strings.HasPrefix(arg, cfgToken.Dash) {
			return i18n.Fold(arg), fields[i+1:]
		}
		if stringInSlice(i18n.Fold(arg), cfgDream.EpisodeGitValueFlags) {
			i += 2
			continue
		}
		i++
	}
	return "", nil
}

// wrapUpSkillInput reports whether a Skill tool's input invokes the
// ctx-wrap-up skill (either as a JSON payload or plain skill name).
//
// Parameters:
//   - input: raw ToolUse.Input string
//
// Returns:
//   - bool: true when input targets ctx-wrap-up
func wrapUpSkillInput(input string) bool {
	if regex.EpisodeWrapUpSkill.MatchString(input) {
		return true
	}
	trimmed := strings.TrimPrefix(
		i18n.Fold(strings.TrimSpace(input)), cfgSanitize.ForwardSlash,
	)
	return trimmed == cfgDream.EpisodeSkillWrapUp
}

// handoverWriteCommand reports whether any segment in cmd invokes
// "ctx handover write".
//
// Parameters:
//   - cmd: shell command string extracted from a ToolUse input
//
// Returns:
//   - bool: true when a command segment runs ctx handover write
func handoverWriteCommand(cmd string) bool {
	for _, seg := range splitShellSegments(stripEnvPrefixes(cmd)) {
		fields := strings.Fields(stripEnvPrefixes(seg))
		if len(fields) < 3 {
			continue
		}
		if baseCommand(fields[0]) == cfgDream.EpisodeCmdCtx &&
			i18n.Fold(fields[1]) == cfgDream.EpisodeSubcmdHandover &&
			i18n.Fold(fields[2]) == cfgDream.EpisodeSubcmdWrite {
			return true
		}
	}
	return false
}

// toolCommand extracts a shell command string from a ToolUse.Input
// JSON object (or returns the raw string when input is not JSON).
// Keys are tried in cfgDream.EpisodeToolInputKeys order and the
// spellings of one key in sorted order, so an input carrying several
// command keys resolves the same way on every run.
//
// Parameters:
//   - input: raw ToolUse.Input payload
//
// Returns:
//   - string: extracted shell command text
func toolCommand(input string) string {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return ""
	}
	var obj map[string]any
	if unmarshalErr := json.Unmarshal(
		[]byte(trimmed), &obj,
	); unmarshalErr != nil {
		return trimmed
	}
	keys := slices.Sorted(maps.Keys(obj))
	for _, want := range cfgDream.EpisodeToolInputKeys {
		for _, k := range keys {
			if i18n.Fold(k) != want {
				continue
			}
			switch v := obj[k].(type) {
			case string:
				return v
			case []any:
				return unwrapCommandSlice(v)
			}
		}
	}
	return ""
}

// unwrapCommandSlice converts a JSON argv array into a shell command
// string, unwrapping shell wrapper pairs such as ["bash", "-lc", ...].
//
// Parameters:
//   - items: JSON-decoded argument array
//
// Returns:
//   - string: unwrapped command string
func unwrapCommandSlice(items []any) string {
	parts := make([]string, 0, len(items))
	for _, item := range items {
		if s, ok := item.(string); ok {
			parts = append(parts, s)
		}
	}
	if len(parts) == 0 {
		return ""
	}
	if len(parts) >= 3 &&
		stringInSlice(
			baseCommand(parts[0]), cfgDream.EpisodeShellWrappers,
		) &&
		stringInSlice(
			i18n.Fold(parts[1]), cfgDream.EpisodeShellExecFlags,
		) {
		return parts[2]
	}
	return strings.Join(parts, cfgToken.Space)
}

// stripEnvPrefixes removes leading POSIX (KEY=val) and PowerShell
// ($env:KEY = val;) environment variable assignments from cmd.
//
// Parameters:
//   - cmd: raw shell command string
//
// Returns:
//   - string: command with leading environment assignments stripped
func stripEnvPrefixes(cmd string) string {
	cur := strings.TrimSpace(cmd)
	for {
		next := regex.EpisodePSEnvPrefix.ReplaceAllString(cur, "")
		next = regex.EpisodeEnvPrefix.ReplaceAllString(next, "")
		next = strings.TrimSpace(next)
		if next == cur {
			return cur
		}
		cur = next
	}
}

// splitShellSegments splits cmd on unquoted command list and pipeline
// separators (&&, ||, |, ;, and newlines) while preserving operators
// inside single or double quotes.
//
// Parameters:
//   - cmd: shell command string
//
// Returns:
//   - []string: non-empty trimmed command segments in source order
func splitShellSegments(cmd string) []string {
	var segments []string
	var cur strings.Builder
	inSingle := false
	inDouble := false
	escaped := false

	flush := func() {
		if s := strings.TrimSpace(cur.String()); s != "" {
			segments = append(segments, s)
		}
		cur.Reset()
	}

	for i := 0; i < len(cmd); i++ {
		ch := cmd[i]
		if escaped {
			cur.WriteByte(ch)
			escaped = false
			continue
		}
		if ch == cfgSanitize.Backslash[0] && !inSingle {
			cur.WriteByte(ch)
			escaped = true
			continue
		}
		if ch == '\'' && !inDouble {
			inSingle = !inSingle
			cur.WriteByte(ch)
			continue
		}
		if ch == '"' && !inSingle {
			inDouble = !inDouble
			cur.WriteByte(ch)
			continue
		}
		if inSingle || inDouble {
			cur.WriteByte(ch)
			continue
		}
		if ch == ';' || strings.ContainsRune(cfgToken.TrimCR, rune(ch)) {
			flush()
			continue
		}
		if ch == '|' {
			flush()
			if i+1 < len(cmd) && cmd[i+1] == '|' {
				i++
			}
			continue
		}
		if ch == '&' && i+1 < len(cmd) && cmd[i+1] == '&' {
			flush()
			i++
			continue
		}
		cur.WriteByte(ch)
	}
	flush()
	return segments
}

// baseCommand normalizes a command token to its folded base executable
// name without leading directory segments or a trailing .exe suffix.
//
// Parameters:
//   - raw: first command token (possibly quoted or path-qualified)
//
// Returns:
//   - string: folded executable name
func baseCommand(raw string) string {
	trimmed := strings.Trim(raw, cfgToken.Quotes)
	if idx := strings.LastIndexAny(
		trimmed, cfgDream.PathSeparators,
	); idx >= 0 {
		trimmed = trimmed[idx+1:]
	}
	folded := i18n.Fold(trimmed)
	return strings.TrimSuffix(folded, cfgDream.ExtExe)
}

// stringInSlice reports whether target equals any element of list.
//
// Parameters:
//   - target: string value to locate
//   - list: candidate strings to compare against
//
// Returns:
//   - bool: true when target appears in list
func stringInSlice(target string, list []string) bool {
	for _, item := range list {
		if item == target {
			return true
		}
	}
	return false
}
