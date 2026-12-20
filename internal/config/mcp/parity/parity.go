//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package parity

import "github.com/ActiveMemory/ctx/internal/config/mcp/tool"

// Reasons a CLI command has no MCP tool.
const (
	// ReasonSetup marks commands that install, configure, or
	// inspect how ctx and its AI-tool integrations are wired on
	// this machine: setup, hooks, triggers, permissions, runtime
	// profiles. A person runs them at a terminal while setting up
	// or debugging an integration, not an agent in a session.
	ReasonSetup = "configures or debugs this machine's ctx integrations"
	// ReasonAdmin marks commands that operate a ctx Hub server
	// or need its admin credential.
	ReasonAdmin = "hub server administration"
	// ReasonScratchpad marks the encrypted scratchpad. An MCP
	// client must not get a path that decrypts it.
	ReasonScratchpad = "encrypted scratchpad: no decrypting path over MCP"
	// ReasonStream marks commands that never return: they watch,
	// listen, or serve until interrupted.
	ReasonStream = "runs until interrupted"
	// ReasonHelp marks commands that print help written for a
	// person at a terminal, some of it through an interactive
	// menu. An agent has the tool descriptions instead.
	ReasonHelp = "human-facing help text"
	// ReasonSkill marks commands that only validate input and
	// print the skill invocation that does the work.
	ReasonSkill = "prints a skill invocation; the skill does the work"
	// ReasonRewrite marks commands that rewrite many files at
	// once, change git hooks, or write outside .context/. A
	// person runs them and reviews the result.
	ReasonRewrite = "bulk rewrite or out-of-tree write a person reviews"
	// ReasonMaintenance marks housekeeping that a person, a hook,
	// or CI runs: pruning stale state, validating or repairing
	// journal bookkeeping, renumbering.
	ReasonMaintenance = "housekeeping run by a person, a hook, or CI"
)

// Covered maps a CLI command path (as cobra prints it, without
// the leading "ctx") to the MCP tools that expose it.
var Covered = map[string][]string{
	"agent":              {tool.Agent},
	"change":             {tool.Change},
	"compact":            {tool.Compact},
	"connection publish": {tool.ConnectionPublish},
	"connection status":  {tool.ConnectionStatus},
	"connection subscribe": {
		tool.ConnectionSubscribe,
	},
	"connection sync":    {tool.ConnectionSync},
	"convention add":     {tool.Add, tool.WatchUpdate},
	"decision add":       {tool.Add, tool.WatchUpdate},
	"disclosure inspect": {tool.DisclosureInspect},
	"doctor":             {tool.Doctor},
	"dream":              {tool.DreamRun},
	"dream accept":       {tool.DreamAccept, tool.DreamPreview},
	"dream amend":        {tool.DreamAmend},
	"dream reject":       {tool.DreamReject},
	"dream review":       {tool.DreamReview},
	"drift":              {tool.Drift},
	"handover write":     {tool.HandoverWrite},
	"index":              {tool.Index},
	"journal import":     {tool.JournalImport},
	"journal lock":       {tool.JournalLock},
	"journal source": {
		tool.JournalSource, tool.JournalGet, tool.JournalSearch,
	},
	"journal unlock":   {tool.JournalUnlock},
	"kb note":          {tool.KBNote},
	"kb reindex":       {tool.KBReindex},
	"kb topic new":     {tool.KBTopicNew},
	"learning add":     {tool.Add, tool.WatchUpdate},
	"load":             {tool.Load},
	"memory diff":      {tool.MemoryDiff},
	"memory import":    {tool.MemoryImport},
	"memory status":    {tool.MemoryStatus},
	"memory sync":      {tool.MemorySync},
	"remind":           {tool.Remind},
	"remind add":       {tool.RemindAdd},
	"remind dismiss":   {tool.RemindDismiss},
	"remind list":      {tool.Remind},
	"skill install":    {tool.SkillInstall},
	"skill list":       {tool.SkillList},
	"skill remove":     {tool.SkillRemove},
	"status":           {tool.Status},
	"steering list":    {tool.SteeringList},
	"steering preview": {tool.SteeringPreview, tool.SteeringGet},
	"sync":             {tool.Sync},
	"sysinfo":          {tool.Sysinfo},
	"task add":         {tool.Add, tool.WatchUpdate},
	"task archive":     {tool.TaskArchive},
	"task complete":    {tool.Complete},
	"task snapshot":    {tool.TaskSnapshot},
	"trace":            {tool.Trace},
	"trace file":       {tool.TraceFile},
	"trace tag":        {tool.TraceTag},
	"usage":            {tool.Usage},
}

// Excluded maps a CLI command path to the reason it has no MCP
// tool.
var Excluded = map[string]string{
	"config schema":        ReasonSetup,
	"config status":        ReasonSetup,
	"config switch":        ReasonSetup,
	"connection listen":    ReasonStream,
	"connection register":  ReasonAdmin,
	"disclosure apply":     ReasonRewrite,
	"fmt":                  ReasonRewrite,
	"guide":                ReasonHelp,
	"hook":                 ReasonSetup,
	"hook event":           ReasonSetup,
	"hook message edit":    ReasonSetup,
	"hook message list":    ReasonSetup,
	"hook message reset":   ReasonSetup,
	"hook message show":    ReasonSetup,
	"hook notify":          ReasonSetup,
	"hook notify setup":    ReasonSetup,
	"hook notify test":     ReasonSetup,
	"hook pause":           ReasonSetup,
	"hook resume":          ReasonSetup,
	"hub peer":             ReasonAdmin,
	"hub revoke":           ReasonAdmin,
	"hub start":            ReasonAdmin,
	"hub status":           ReasonAdmin,
	"hub stepdown":         ReasonAdmin,
	"hub stop":             ReasonAdmin,
	"init":                 ReasonSetup,
	"journal obsidian":     ReasonRewrite,
	"journal schema check": ReasonMaintenance,
	"journal schema dump":  ReasonMaintenance,
	"journal site":         ReasonRewrite,
	"journal sync":         ReasonMaintenance,
	"kb ask":               ReasonSkill,
	"kb ground":            ReasonSkill,
	"kb ingest":            ReasonSkill,
	"kb site-review":       ReasonSkill,
	"loop":                 ReasonSetup,
	"mcp serve":            ReasonSetup,
	"memory publish":       ReasonRewrite,
	"memory unpublish":     ReasonRewrite,
	"pad":                  ReasonScratchpad,
	"pad add":              ReasonScratchpad,
	"pad edit":             ReasonScratchpad,
	"pad export":           ReasonScratchpad,
	"pad import":           ReasonScratchpad,
	"pad merge":            ReasonScratchpad,
	"pad mv":               ReasonScratchpad,
	"pad normalize":        ReasonScratchpad,
	"pad resolve":          ReasonScratchpad,
	"pad rm":               ReasonScratchpad,
	"pad show":             ReasonScratchpad,
	"pad tag":              ReasonScratchpad,
	"pad undo":             ReasonScratchpad,
	"permission restore":   ReasonSetup,
	"permission snapshot":  ReasonSetup,
	"prune":                ReasonMaintenance,
	"remind normalize":     ReasonMaintenance,
	"serve":                ReasonSetup,
	"setup":                ReasonSetup,
	"steering add":         ReasonSetup,
	"steering init":        ReasonSetup,
	"steering sync":        ReasonSetup,
	"trace hook":           ReasonRewrite,
	"trigger add":          ReasonSetup,
	"trigger disable":      ReasonSetup,
	"trigger enable":       ReasonSetup,
	"trigger list":         ReasonSetup,
	"trigger test":         ReasonSetup,
	"watch":                ReasonStream,
	"why":                  ReasonHelp,
}

// MCPOnly lists the MCP tools that have no CLI command: the
// session lifecycle and task-nudge tools, context search, and the
// read-only tools implemented in the handler package.
var MCPOnly = []string{
	tool.Search,
	tool.Next,
	tool.CheckTaskCompletion,
	tool.SessionEvent,
	tool.SessionStart,
	tool.SessionEnd,
	tool.DreamStatus,
	tool.HandoverLatest,
	tool.HandoverList,
	tool.KBTopics,
	tool.KBRead,
	tool.KBSearch,
	tool.SkillGet,
}
