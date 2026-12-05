//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package dream

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	cfgDream "github.com/ActiveMemory/ctx/internal/config/dream"
	cfgFile "github.com/ActiveMemory/ctx/internal/config/file"
	"github.com/ActiveMemory/ctx/internal/config/regex"
	cfgSanitize "github.com/ActiveMemory/ctx/internal/config/sanitize"
	cfgToken "github.com/ActiveMemory/ctx/internal/config/token"
	"github.com/ActiveMemory/ctx/internal/entity"
	"github.com/ActiveMemory/ctx/internal/i18n"
	ctxIo "github.com/ActiveMemory/ctx/internal/io"
	"github.com/ActiveMemory/ctx/internal/parse"
)

// sessionDurationSec returns the session elapsed duration in whole
// seconds, falling back to EndTime - StartTime when Duration is unset
// and clamping negative values to zero.
//
// Parameters:
//   - sess: parsed conversation session
//
// Returns:
//   - int64: non-negative duration in whole seconds
func sessionDurationSec(sess *entity.Session) int64 {
	dur := sess.Duration
	if dur == 0 && !sess.EndTime.IsZero() && !sess.StartTime.IsZero() {
		dur = sess.EndTime.Sub(sess.StartTime)
	}
	sec := int64(dur.Seconds())
	if sec < 0 {
		return 0
	}
	return sec
}

// extractFirstUserGoal selects the opening user prompt from
// sess.FirstUserMsg (or the first non-empty user message when unset),
// redacts paths and secrets, and wraps it in the untrusted envelope.
//
// Parameters:
//   - sess: parsed conversation session
//   - opts: path redaction roots
//
// Returns:
//   - string: redacted, untrusted-wrapped opening prompt or ""
func extractFirstUserGoal(
	sess *entity.Session, opts EpisodeOpts,
) string {
	raw := strings.TrimSpace(sess.FirstUserMsg)
	if raw == "" {
		for _, msg := range sess.Messages {
			if !msg.BelongsToUser() {
				continue
			}
			if strings.TrimSpace(msg.Text) != "" {
				raw = msg.Text
				break
			}
		}
	}
	if raw == "" {
		return ""
	}
	redacted := RedactEpisodeText(raw, opts.ProjectRoot, opts.HomeDir)
	return WrapUntrusted(redacted)
}

// loadJournalEnrichment scans opts.JournalDir for a Markdown entry
// whose YAML frontmatter session_id matches sessionID and returns its
// redacted summary, topics, and outcome. Missing directories or parse
// errors are silently ignored.
//
// Parameters:
//   - sessionID: source session identifier to match
//   - opts: path redaction roots and optional journal directory
//
// Returns:
//   - *JournalEnrichment: populated metadata when found, else nil
func loadJournalEnrichment(
	sessionID string, opts EpisodeOpts,
) *JournalEnrichment {
	if strings.TrimSpace(opts.JournalDir) == "" ||
		strings.TrimSpace(sessionID) == "" {
		return nil
	}
	entries, readDirErr := os.ReadDir(opts.JournalDir)
	if readDirErr != nil {
		return nil
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if !strings.HasSuffix(
			i18n.Fold(entry.Name()), cfgFile.ExtMarkdown,
		) {
			continue
		}
		raw, readErr := ctxIo.SafeReadFile(
			opts.JournalDir, entry.Name(),
		)
		if readErr != nil {
			continue
		}
		normalized := strings.ReplaceAll(
			string(raw), cfgToken.NewlineCRLF, cfgToken.NewlineLF,
		)
		fm, _, splitErr := parse.SplitFrontmatter([]byte(normalized))
		if splitErr != nil {
			continue
		}
		var jf entity.JournalFrontmatter
		if unmarshalErr := yaml.Unmarshal(fm, &jf); unmarshalErr != nil {
			continue
		}
		if !journalSessionMatches(jf.SessionID, sessionID) {
			continue
		}
		if enrichment := buildJournalEnrichment(jf, opts); enrichment != nil {
			return enrichment
		}
	}
	return nil
}

// journalSessionMatches reports whether a frontmatter session_id equals
// sessionID or matches its prefix with at least
// cfgDream.EpisodeMinSessionPrefix characters.
//
// Parameters:
//   - frontmatterID: session_id value parsed from journal frontmatter
//   - sessionID: full session identifier from the raw transcript
//
// Returns:
//   - bool: true when frontmatterID identifies sessionID
func journalSessionMatches(frontmatterID, sessionID string) bool {
	trimmed := strings.TrimSpace(frontmatterID)
	if trimmed == "" {
		return false
	}
	if trimmed == sessionID {
		return true
	}
	return len(trimmed) >= cfgDream.EpisodeMinSessionPrefix &&
		strings.HasPrefix(sessionID, trimmed)
}

// buildJournalEnrichment redacts and packages non-empty journal
// frontmatter fields into a JournalEnrichment pointer.
//
// Parameters:
//   - jf: decoded journal YAML frontmatter
//   - opts: path redaction roots
//
// Returns:
//   - *JournalEnrichment: populated struct, or nil if all fields empty
func buildJournalEnrichment(
	jf entity.JournalFrontmatter, opts EpisodeOpts,
) *JournalEnrichment {
	summary := RedactEpisodeText(
		jf.Summary, opts.ProjectRoot, opts.HomeDir,
	)
	outcome := strings.TrimSpace(jf.Outcome)
	var topics []string
	for _, topic := range jf.Topics {
		if trimmed := strings.TrimSpace(topic); trimmed != "" {
			topics = append(topics, trimmed)
		}
	}
	if summary == "" && len(topics) == 0 && outcome == "" {
		return nil
	}
	return &JournalEnrichment{
		Summary: summary,
		Topics:  topics,
		Outcome: outcome,
	}
}

// correlateToolEvents walks msgs in chronological order, binding each
// ToolUse block to its matching ToolResult in the same or a subsequent
// message and extracting shell commands or redacted edit paths.
//
// Parameters:
//   - msgs: chronological conversation messages
//   - opts: path redaction roots
//
// Returns:
//   - []toolEvent: correlated tool invocations in invocation order
func correlateToolEvents(
	msgs []entity.Message, opts EpisodeOpts,
) []toolEvent {
	resultsByID := make(map[string][]*toolResultRef)
	for i, msg := range msgs {
		for _, tr := range msg.ToolResults {
			ref := &toolResultRef{msgIdx: i, result: tr}
			resultsByID[tr.ToolUseID] = append(
				resultsByID[tr.ToolUseID], ref,
			)
		}
	}

	var events []toolEvent
	for i, msg := range msgs {
		turn := i + 1
		for _, tu := range msg.ToolUses {
			res, matched := matchToolResult(resultsByID, tu.ID, i)
			ev := toolEvent{
				turn:     turn,
				toolName: tu.Name,
			}
			if matched {
				ev.isError = res.IsError
				ev.errText = res.Content
			}
			switch {
			case shellTool(tu.Name):
				ev.command = toolCommand(tu.Input)
			case editTool(tu.Name):
				ev.editPaths = extractEditPaths(tu.Input, opts)
			default:
				ev.rawSummary = extractFallbackSummary(
					tu.Name, tu.Input,
				)
			}
			events = append(events, ev)
		}
	}
	return events
}

// matchToolResult locates and consumes the first unmatched ToolResult
// corresponding to useID at or after minMsgIdx.
//
// Parameters:
//   - resultsByID: index of ToolResults keyed by ToolUseID
//   - useID: ToolUse.ID to correlate
//   - minMsgIdx: 0-based message index of the ToolUse
//
// Returns:
//   - entity.ToolResult: matched tool result
//   - bool: true when a matching result was found
func matchToolResult(
	resultsByID map[string][]*toolResultRef,
	useID string,
	minMsgIdx int,
) (entity.ToolResult, bool) {
	refs := resultsByID[useID]
	for _, ref := range refs {
		if ref.used || ref.msgIdx < minMsgIdx {
			continue
		}
		if useID == "" && ref.msgIdx > minMsgIdx+1 {
			continue
		}
		ref.used = true
		return ref.result, true
	}
	return entity.ToolResult{}, false
}

// extractEditPaths extracts, redacts, and deduplicates target file
// paths from a file-editing tool input (JSON path keys or apply_patch
// headers).
//
// Parameters:
//   - input: raw ToolUse.Input payload
//   - opts: path redaction roots
//
// Returns:
//   - []string: deduplicated redacted forward-slash target paths
func extractEditPaths(input string, opts EpisodeOpts) []string {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return nil
	}
	var rawPaths []string
	var obj map[string]any
	if unmarshalErr := json.Unmarshal(
		[]byte(trimmed), &obj,
	); unmarshalErr == nil {
		for _, key := range cfgDream.EpisodeEditPathKeys {
			if val := lookupJSONString(obj, key); val != "" {
				rawPaths = append(rawPaths, val)
			}
		}
		for _, key := range cfgDream.EpisodePatchInputKeys {
			if val := lookupJSONString(obj, key); val != "" {
				rawPaths = append(rawPaths, extractPatchPaths(val)...)
			}
		}
	} else {
		rawPaths = extractPatchPaths(trimmed)
	}

	seen := make(map[string]bool)
	var out []string
	for _, raw := range rawPaths {
		norm := RedactEpisodeText(raw, opts.ProjectRoot, opts.HomeDir)
		norm = strings.ReplaceAll(
			norm, cfgSanitize.Backslash, cfgSanitize.ForwardSlash,
		)
		if norm == "" || seen[norm] {
			continue
		}
		seen[norm] = true
		out = append(out, norm)
	}
	return out
}

// lookupJSONString finds the string value for targetKey inside obj
// using case-folded key comparison.
//
// Parameters:
//   - obj: decoded JSON object map
//   - targetKey: folded key name to look up
//
// Returns:
//   - string: trimmed string value when present, else ""
func lookupJSONString(obj map[string]any, targetKey string) string {
	for k, v := range obj {
		if i18n.Fold(k) != targetKey {
			continue
		}
		if s, ok := v.(string); ok {
			return strings.TrimSpace(s)
		}
	}
	return ""
}

// extractPatchPaths extracts target file paths from apply_patch
// "*** Update File:" and "*** Add File:" header lines.
//
// Parameters:
//   - patch: raw patch text
//
// Returns:
//   - []string: extracted target paths in appearance order
func extractPatchPaths(patch string) []string {
	matches := regex.EpisodePatchFile.FindAllStringSubmatch(patch, -1)
	var out []string
	for _, m := range matches {
		if len(m) > 1 {
			if trimmed := strings.TrimSpace(m[1]); trimmed != "" {
				out = append(out, trimmed)
			}
		}
	}
	return out
}

// extractFallbackSummary builds a compact raw summary string for a
// non-shell, non-edit tool invocation from common JSON input keys or
// the trimmed payload.
//
// Parameters:
//   - toolName: tool name fallback when input is empty
//   - input: raw ToolUse.Input payload
//
// Returns:
//   - string: raw summary string before redaction
func extractFallbackSummary(toolName, input string) string {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return toolName
	}
	var obj map[string]any
	if unmarshalErr := json.Unmarshal(
		[]byte(trimmed), &obj,
	); unmarshalErr == nil {
		for _, key := range cfgDream.EpisodeSummaryInputKeys {
			if val := lookupJSONString(obj, key); val != "" {
				return val
			}
		}
	}
	return trimmed
}

// analyzeToolEvents scans correlated tool events to extract friction
// chains, high-churn files, and unique green verification commands
// while filtering out benign boolean probes and routine TDD loops.
//
// Parameters:
//   - events: chronological correlated tool events
//   - opts: path redaction roots
//
// Returns:
//   - []FrictionChain: extracted friction chains (capped)
//   - []ChurnFile: sorted high-churn files (capped)
//   - []string: deduplicated green verification commands (capped)
func analyzeToolEvents(
	events []toolEvent, opts EpisodeOpts,
) ([]FrictionChain, []ChurnFile, []string) {
	var chains []FrictionChain
	var win *frictionWindow
	churnMap := make(map[string]*fileChurnState)
	var verifyCmds []string
	seenVerify := make(map[string]bool)

	for _, ev := range events {
		if ev.isError {
			if booleanProbe(ev.toolName, ev.command, ev.errText) {
				continue
			}
			recordInterleavedError(churnMap)
			fc := buildFailedCall(ev, opts)
			if win != nil && !failureRelatedToWindow(win, ev) {
				chains = flushUnresolvedWindow(chains, win)
				win = nil
			}
			win = extendFrictionWindow(win, ev, fc)
			continue
		}

		if vCmd, ok := verificationCommand(
			ev.toolName, ev.command, false,
		); ok {
			redacted := RedactEpisodeText(
				vCmd, opts.ProjectRoot, opts.HomeDir,
			)
			if redacted != "" && !seenVerify[redacted] &&
				len(verifyCmds) < cfgDream.MaxVerificationCommands {
				seenVerify[redacted] = true
				verifyCmds = append(verifyCmds, redacted)
			}
		}

		if editTool(ev.toolName) {
			recordFileEdits(churnMap, ev.editPaths)
		}

		if win != nil {
			chain, closed := advanceFrictionWindow(win, ev, opts)
			if closed {
				if chain != nil &&
					len(chains) < cfgDream.MaxFrictionChains {
					chains = append(chains, *chain)
				}
				win = nil
			}
		}
	}

	chains = flushUnresolvedWindow(chains, win)
	churn := collectHighChurnFiles(churnMap)
	return chains, churn, verifyCmds
}

// flushUnresolvedWindow emits win as a repeated_error FrictionChain
// when it accumulated at least two failures and capacity remains.
//
// Parameters:
//   - chains: existing emitted friction chains
//   - win: open friction window at boundary or end of session
//
// Returns:
//   - []FrictionChain: updated friction chains slice
func flushUnresolvedWindow(
	chains []FrictionChain, win *frictionWindow,
) []FrictionChain {
	if win == nil || len(win.failedCalls) < 2 ||
		len(chains) >= cfgDream.MaxFrictionChains {
		return chains
	}
	return append(chains, FrictionChain{
		Kind:        cfgDream.FrictionKindRepeatedError,
		TurnRange:   [2]int{win.startTurn, win.lastTurn},
		FailedCalls: win.failedCalls,
	})
}

// buildFailedCall constructs a redacted, untrusted-wrapped FailedCall
// summary for one failing tool event.
//
// Parameters:
//   - ev: failing tool event
//   - opts: path redaction roots
//
// Returns:
//   - FailedCall: sanitized failure record
func buildFailedCall(ev toolEvent, opts EpisodeOpts) FailedCall {
	var summary string
	switch {
	case shellTool(ev.toolName) && ev.command != "":
		summary = RedactEpisodeText(
			ev.command, opts.ProjectRoot, opts.HomeDir,
		)
	case editTool(ev.toolName) && len(ev.editPaths) > 0:
		summary = strings.Join(ev.editPaths, cfgToken.CommaSpace)
	default:
		summary = RedactEpisodeText(
			ev.rawSummary, opts.ProjectRoot, opts.HomeDir,
		)
	}
	redactedErr := RedactEpisodeText(
		ev.errText, opts.ProjectRoot, opts.HomeDir,
	)
	return FailedCall{
		Tool:         ev.toolName,
		Summary:      summary,
		ErrorSnippet: WrapUntrusted(redactedErr),
	}
}

// extendFrictionWindow opens a new frictionWindow or appends a related
// failing call to an existing window.
//
// Parameters:
//   - win: active friction window, or nil to start a new one
//   - ev: failing tool event
//   - fc: sanitized FailedCall entry
//
// Returns:
//   - *frictionWindow: active window including the new failure
func extendFrictionWindow(
	win *frictionWindow, ev toolEvent, fc FailedCall,
) *frictionWindow {
	if win == nil {
		win = &frictionWindow{
			startTurn:    ev.turn,
			lastTurn:     ev.turn,
			failedCalls:  []FailedCall{fc},
			firstFailCmd: ev.command,
			lastFailCmd:  ev.command,
		}
		recordWindowEditPaths(win, ev)
		return win
	}
	win.lastTurn = ev.turn
	if len(win.failedCalls) < cfgDream.MaxFailedCallsPerChain {
		win.failedCalls = append(win.failedCalls, fc)
	}
	if ev.command != "" {
		if win.firstFailCmd == "" {
			win.firstFailCmd = ev.command
		}
		win.lastFailCmd = ev.command
	}
	recordWindowEditPaths(win, ev)
	return win
}

// recordWindowEditPaths records target file paths from a failing edit
// tool call on win.
//
// Parameters:
//   - win: active friction window
//   - ev: failing tool event
func recordWindowEditPaths(win *frictionWindow, ev toolEvent) {
	if !editTool(ev.toolName) || len(ev.editPaths) == 0 {
		return
	}
	if win.failEditPaths == nil {
		win.failEditPaths = make(map[string]bool)
	}
	for _, p := range ev.editPaths {
		win.failEditPaths[p] = true
	}
}

// failureRelatedToWindow reports whether a new non-probe failure
// belongs to the active friction window rather than starting an
// unrelated friction sequence.
//
// Parameters:
//   - win: currently open friction window
//   - ev: newly observed failing tool event
//
// Returns:
//   - bool: true when ev continues win
func failureRelatedToWindow(win *frictionWindow, ev toolEvent) bool {
	if sameCommandFamily(win.firstFailCmd, ev.command) ||
		sameCommandFamily(win.lastFailCmd, ev.command) {
		return true
	}
	if editTool(ev.toolName) || win.firstFailCmd == "" {
		return true
	}
	if verificationCommandHead(ev.command) &&
		(verificationCommandHead(win.firstFailCmd) ||
			verificationCommandHead(win.lastFailCmd)) {
		return true
	}
	return ev.turn-win.lastTurn <= 2
}

// advanceFrictionWindow updates an open friction window on a passing
// tool event, returning an emitted FrictionChain when the window closes
// with actionable friction or (nil, true) when dropped as routine TDD.
//
// Parameters:
//   - win: active friction window
//   - ev: passing tool event
//   - opts: path redaction roots
//
// Returns:
//   - *FrictionChain: emitted chain when actionable, else nil
//   - bool: true when win is resolved and should be closed
func advanceFrictionWindow(
	win *frictionWindow, ev toolEvent, opts EpisodeOpts,
) (*FrictionChain, bool) {
	if editTool(ev.toolName) {
		if win.firstFailCmd == "" &&
			overlapsEditPaths(win.failEditPaths, ev.editPaths) {
			if len(win.failedCalls) < 2 {
				return nil, true
			}
			action := formatPivotAction(
				ev.toolName,
				strings.Join(ev.editPaths, cfgToken.CommaSpace),
				opts,
			)
			return &FrictionChain{
				Kind:        cfgDream.FrictionKindRetryPivot,
				TurnRange:   [2]int{win.startTurn, ev.turn},
				FailedCalls: win.failedCalls,
				PivotAction: action,
				ResolvedBy:  fmt.Sprintf(cfgDream.FmtResolvedBy, ev.turn),
			}, true
		}
		win.editsBetween++
		return nil, false
	}

	if !shellTool(ev.toolName) {
		return nil, false
	}

	resolved, pivoted := shellResolvesWindow(win, ev)
	if !resolved {
		return nil, false
	}
	if healthyOneStepTDD(
		len(win.failedCalls), win.editsBetween, true, pivoted,
	) {
		return nil, true
	}
	if len(win.failedCalls) == 1 && !pivoted {
		return nil, true
	}
	action := formatPivotAction(ev.toolName, ev.command, opts)
	return &FrictionChain{
		Kind:        cfgDream.FrictionKindRetryPivot,
		TurnRange:   [2]int{win.startTurn, ev.turn},
		FailedCalls: win.failedCalls,
		PivotAction: action,
		ResolvedBy:  fmt.Sprintf(cfgDream.FmtResolvedBy, ev.turn),
	}, true
}

// overlapsEditPaths reports whether any redacted path in paths appears
// in tracked.
//
// Parameters:
//   - tracked: map of failing edit paths
//   - paths: target paths from a passing edit call
//
// Returns:
//   - bool: true when at least one path overlaps
func overlapsEditPaths(
	tracked map[string]bool, paths []string,
) bool {
	for _, p := range paths {
		if tracked[p] {
			return true
		}
	}
	return false
}

// shellResolvesWindow determines whether a passing shell event resolves
// win and whether the resolution required a flag, env, or command pivot.
//
// Parameters:
//   - win: open friction window
//   - ev: passing shell tool event
//
// Returns:
//   - bool: true when ev resolves win
//   - bool: true when ev materially pivoted flags, env, or command
func shellResolvesWindow(
	win *frictionWindow, ev toolEvent,
) (bool, bool) {
	sameFam := sameCommandFamily(win.firstFailCmd, ev.command) ||
		sameCommandFamily(win.lastFailCmd, ev.command)
	if !sameFam && readOnlyShellCommand(ev.command) {
		return false, false
	}
	if sameFam {
		pivoted := commandPivoted(win.firstFailCmd, ev.command)
		return true, pivoted
	}
	if _, greenVerify := verificationCommand(
		ev.toolName, ev.command, false,
	); greenVerify {
		if len(win.failedCalls) >= 2 {
			return true, true
		}
		failHead, _ := commandSignature(win.firstFailCmd)
		passHead, _ := commandSignature(ev.command)
		if win.editsBetween == 0 &&
			verificationCommandHead(win.firstFailCmd) &&
			failHead != "" && failHead != passHead {
			return true, true
		}
	}
	return false, false
}

// formatPivotAction formats and redacts the resolving "<Tool>: <detail>"
// pivot action string for a FrictionChain.
//
// Parameters:
//   - toolName: tool name that resolved the chain
//   - detail: command or target summary
//   - opts: path redaction roots
//
// Returns:
//   - string: redacted pivot action description
func formatPivotAction(
	toolName, detail string, opts EpisodeOpts,
) string {
	norm := normalizeCommand(detail)
	if norm == "" {
		return toolName
	}
	raw := toolName + cfgToken.ColonSpace + norm
	return RedactEpisodeText(raw, opts.ProjectRoot, opts.HomeDir)
}

// sameCommandFamily reports whether two shell commands invoke the same
// executable and (for subcommand-based tools) the same subcommand.
//
// Parameters:
//   - cmdA: first shell command string
//   - cmdB: second shell command string
//
// Returns:
//   - bool: true when both commands share the same command family
func sameCommandFamily(cmdA, cmdB string) bool {
	headA, subA := commandSignature(cmdA)
	headB, subB := commandSignature(cmdB)
	if headA == "" || headB == "" || headA != headB {
		return false
	}
	if subA != "" || subB != "" {
		return subA == subB
	}
	return true
}

// commandSignature extracts the folded executable head and optional
// subcommand from a shell command after stripping env prefixes and
// leading directory-change segments.
//
// Parameters:
//   - cmd: raw shell command string
//
// Returns:
//   - string: folded base executable name, or ""
//   - string: folded subcommand name for subcommand tools, or ""
func commandSignature(cmd string) (string, string) {
	cleaned := stripEnvPrefixes(cmd)
	segments := splitShellSegments(cleaned)
	if len(segments) == 0 {
		return "", ""
	}
	chosen := segments[0]
	for _, seg := range segments {
		segFields := strings.Fields(stripEnvPrefixes(seg))
		if len(segFields) == 0 {
			continue
		}
		if !stringInSlice(
			baseCommand(segFields[0]), cfgDream.EpisodeDirChangeHeads,
		) {
			chosen = seg
			break
		}
	}
	fields := strings.Fields(stripEnvPrefixes(chosen))
	if len(fields) == 0 {
		return "", ""
	}
	head := baseCommand(fields[0])
	if head == cfgDream.EpisodeCmdGit {
		sub, _ := gitSubcommand(fields)
		return head, sub
	}
	if stringInSlice(head, cfgDream.EpisodeSubcommandTools) {
		for _, tok := range fields[1:] {
			if !strings.HasPrefix(tok, cfgToken.Dash) {
				return head, i18n.Fold(tok)
			}
		}
	}
	return head, ""
}

// commandPivoted reports whether passCmd differs materially from
// failCmd after collapsing whitespace while preserving flags and
// environment prefixes.
//
// Parameters:
//   - failCmd: initial failing shell command
//   - passCmd: resolving passing shell command
//
// Returns:
//   - bool: true when flags, env prefixes, or arguments changed
func commandPivoted(failCmd, passCmd string) bool {
	normFail := normalizeCommand(failCmd)
	normPass := normalizeCommand(passCmd)
	if normFail == "" || normPass == "" {
		return false
	}
	return normFail != normPass
}

// normalizeCommand trims and collapses internal whitespace runs to
// single spaces while preserving flags and env variable prefixes.
//
// Parameters:
//   - cmd: raw shell command string
//
// Returns:
//   - string: whitespace-normalized command string
func normalizeCommand(cmd string) string {
	return strings.Join(strings.Fields(cmd), cfgToken.Space)
}

// verificationCommandHead reports whether cmd invokes a recognized
// test, build, lint, typecheck, or ctx health command.
//
// Parameters:
//   - cmd: raw shell command string
//
// Returns:
//   - bool: true when cmd matches the verification command catalog
func verificationCommandHead(cmd string) bool {
	if len(cfgDream.EpisodeShellTools) == 0 {
		return false
	}
	_, ok := verificationCommand(
		cfgDream.EpisodeShellTools[0], cmd, false,
	)
	return ok
}

// readOnlyShellCommand reports whether every segment in cmd is a
// read-only boolean probe or inspection command that does not resolve
// an active build, test, or write failure.
//
// Parameters:
//   - cmd: raw shell command string
//
// Returns:
//   - bool: true when cmd performs only read-only inspection
func readOnlyShellCommand(cmd string) bool {
	cleaned := stripEnvPrefixes(cmd)
	segments := splitShellSegments(cleaned)
	if len(segments) == 0 {
		return true
	}
	for _, seg := range segments {
		if probeSegment(seg) || readOnlyInspectSegment(seg) {
			continue
		}
		return false
	}
	return true
}

// readOnlyInspectSegment reports whether a single shell segment runs a
// read-only inspection command or read-only git subcommand.
//
// Parameters:
//   - seg: single shell command segment
//
// Returns:
//   - bool: true when seg is read-only inspection
func readOnlyInspectSegment(seg string) bool {
	fields := strings.Fields(stripEnvPrefixes(seg))
	if len(fields) == 0 {
		return true
	}
	head := baseCommand(fields[0])
	if stringInSlice(head, cfgDream.EpisodeReadOnlyHeads) {
		return true
	}
	if head == cfgDream.EpisodeCmdGit {
		sub, _ := gitSubcommand(fields)
		return stringInSlice(sub, cfgDream.EpisodeGitReadOnlySubcmds)
	}
	return false
}

// recordInterleavedError increments the pending error counter on every
// file that has already been edited at least once in churnMap.
//
// Parameters:
//   - churnMap: per-file edit and error tracking map
func recordInterleavedError(churnMap map[string]*fileChurnState) {
	for _, st := range churnMap {
		if st.edits > 0 {
			st.pendingErrors++
		}
	}
}

// recordFileEdits increments edit counts for each redacted path and
// commits any pending interleaved errors observed since the prior edit.
//
// Parameters:
//   - churnMap: per-file edit and error tracking map
//   - paths: redacted file paths mutated by one edit tool call
func recordFileEdits(
	churnMap map[string]*fileChurnState, paths []string,
) {
	for _, p := range paths {
		st, exists := churnMap[p]
		if !exists {
			st = &fileChurnState{}
			churnMap[p] = st
		}
		if st.edits > 0 && st.pendingErrors > 0 {
			st.interleavedErrors += st.pendingErrors
			st.pendingErrors = 0
		}
		st.edits++
	}
}

// collectHighChurnFiles filters churnMap to files meeting the edit and
// interleaved-error thresholds, sorts them deterministically, and caps
// the resulting slice.
//
// Parameters:
//   - churnMap: per-file edit and error tracking map
//
// Returns:
//   - []ChurnFile: sorted high-churn file entries
func collectHighChurnFiles(
	churnMap map[string]*fileChurnState,
) []ChurnFile {
	var out []ChurnFile
	for fpath, st := range churnMap {
		if st.edits >= cfgDream.ChurnMinEdits &&
			st.interleavedErrors >= cfgDream.ChurnMinInterleavedErrors {
			out = append(out, ChurnFile{
				Path:              fpath,
				Edits:             st.edits,
				InterleavedErrors: st.interleavedErrors,
			})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Edits != out[j].Edits {
			return out[i].Edits > out[j].Edits
		}
		if out[i].InterleavedErrors != out[j].InterleavedErrors {
			return out[i].InterleavedErrors > out[j].InterleavedErrors
		}
		return out[i].Path < out[j].Path
	})
	if len(out) > cfgDream.MaxHighChurnFiles {
		out = out[:cfgDream.MaxHighChurnFiles]
	}
	return out
}

// extractUserCorrections scans user messages after the first
// substantive user prompt, skipping pure slash-command invocations, and
// returns redacted, untrusted-wrapped corrective steering turns.
//
// Parameters:
//   - msgs: chronological conversation messages
//   - opts: path redaction roots
//
// Returns:
//   - []UserCorrection: extracted user correction turns (capped)
func extractUserCorrections(
	msgs []entity.Message, opts EpisodeOpts,
) []UserCorrection {
	var corrections []UserCorrection
	seenFirst := false
	for i, msg := range msgs {
		if !msg.BelongsToUser() {
			continue
		}
		cleaned, _ := parse.ExtractSystemReminders(msg.Text)
		trimmed := strings.TrimSpace(cleaned)
		if trimmed == "" || regex.EpisodeSlashOnly.MatchString(trimmed) {
			continue
		}
		if !seenFirst {
			seenFirst = true
			continue
		}
		if !regex.EpisodeUserCorrection.MatchString(trimmed) {
			continue
		}
		if len(corrections) >= cfgDream.MaxUserCorrections {
			break
		}
		redacted := RedactEpisodeText(
			trimmed, opts.ProjectRoot, opts.HomeDir,
		)
		if snippet := WrapUntrusted(redacted); snippet != "" {
			corrections = append(corrections, UserCorrection{
				Turn:    i + 1,
				Snippet: snippet,
			})
		}
	}
	return corrections
}
