# Decisions

<!-- INDEX:START -->
| Date | Decision |
|----|--------|
| 2026-11-30 | OpenCode 2 plugin keeps the context pointer in a session instruction entry written on the first prompt, with no compaction hook and no session.created subscription |
| 2026-11-30 | OpenCode setup deploys a plugin per detected major version and keeps one MCP shape both versions read |
| 2026-10-22 | ctx init writes the agent instructions to AGENTS.md; CLAUDE.md becomes an @AGENTS.md import |
| 2026-09-05 | Pi extension deploys as a flat single file (.pi/extensions/ctx.ts) with no package.json |
| 2026-09-05 | Pi re-injection predicate scans the live context instead of a flag or a custom compaction summary |
| 2026-09-05 | Pi extension injects the ctx packet with display:true (visible in the TUI) |
| 2026-08-23 | Codex memories are out of scope for the ctx memory bridge |
| 2026-08-23 | ctx never parses Codex config.toml: it appends the [mcp_servers.ctx] table and scans header lines |
| 2026-08-23 | Codex plugin root lives at internal/assets/codex with a repo marketplace at .agents/plugins/marketplace.json |
| 2026-07-25 | Beyond a byte ceiling, knowledge content should become tooling, not more Markdown |
| 2026-07-25 | M5 knowledge health is two suggest-only signals: foldable root (staging count) and heavy page (bytes) |
| 2026-07-25 | Theme declaration via the Themes section keyword, on all three canonical kinds |
| 2026-07-25 | ctx convention add requires --section; no default; placeholders rejected (strict) |
| 2026-07-19 | M4 conventions digestion: curated ## -section taxonomy, unified into the entry-kind mover |
<!-- INDEX:END -->

<!-- DECISION FORMATS

## Quick Format (Y-Statement)

For lightweight decisions, a single statement suffices:

> "In the context of [situation], facing [constraint], we decided for [choice]
> and against [alternatives], to achieve [benefit], accepting that [trade-off]."

## Full Format

For significant decisions:

## [YYYY-MM-DD] Decision Title

**Status**: Accepted | Superseded | Deprecated

**Context**: What situation prompted this decision? What constraints exist?

**Alternatives Considered**:
- Option A: [Pros] / [Cons]
- Option B: [Pros] / [Cons]

**Decision**: What was decided?

**Rationale**: Why this choice over the alternatives?

**Consequence**: What are the implications? (Include both positive and negative)

**Related**: See also [other decision] | Supersedes [old decision]

## When to Record a Decision

✓ Trade-offs between alternatives
✓ Non-obvious design choices
✓ Choices that affect architecture
✓ "Why" that needs preservation

✗ Minor implementation details
✗ Routine maintenance
✗ Configuration changes
✗ No real alternatives existed

-->

## [2026-12-06-174342] FreeHand journal parser replays rewind cuts, preserves transcript_edit notes, and flags transcript_revert as error

**Status**: Accepted

**Context**: FreeHand stores append-only log/journal.jsonl files under $FREEHAND_HOME/sessions/<id>/ alongside session.json, config.json, .state/meta.json, task.md (for headless freehand -p runs), and external log/outputs/tNNN_cK.txt files, including user rewind rollbacks, model-managed context events (transcript_edit, transcript_revert), and turn_end error events.

**Decision**: FreeHand journal parser replays rewind cuts, preserves transcript_edit notes, and flags transcript_revert as error

**Rationale**: Matching FreeHand export.timeline() (applying rewind truncation and stripping leading <context>...</context> on every user message after rewinds and resumes) keeps imported journals faithful to the kept conversation, reading <session>/task.md covers headless freehand -p sessions with no opening user event, and rendering transcript_edit as a compact note while emitting IsApiError and ToolResult.IsError on transcript_revert, turn_end error events, and non-zero or killed bash calls surfaces self-pruning failures, API errors, and shell pivots downstream. FreeHand-specific walk and filename rules live in the FreeHand parser behind optional parser hooks instead of per-tool branches in shared code: its dirSkipper hook makes ScanDirectory skip per-session snapshots.git (older or forked sessions; current FreeHand uses shared $FREEHAND_HOME/snapshots/) and images only beside a session.json, and log/outputs only beside a journal.jsonl, so a user project with the same directory name is still walked.

**Consequence**: Adds parser.FreeHand (ToolFreeHand = freehand), prefers session.json project over cwd for worktree sessions, uses the unique hex suffix after the last - for FreeHand journal filename short IDs (preventing same-day collisions) through its shortIDer hook, which parser.ShortID consults for the journal filename code, resolves symlinked or moved $FREEHAND_HOME output paths safely by basename inside <session>/log/outputs/, and validates against traversal and symlinks with graceful fallback after manual freehand gc (--days 30 default). Spec: specs/freehand-integration.md.

---

## [2026-12-06-174341] FreeHand setup deploys project skills to .freehand/skills from the existing Agent Skills mirror

**Status**: Accepted

**Context**: In trusted repositories, FreeHand loads AGENTS.md and scans ~/.freehand/skills, <repo>/.agents/skills, and <repo>/.freehand/skills (folder trust gates AGENTS.md and both project directories), registering every SKILL.md as a /ctx-* slash command; when two directories hold a skill of the same name, the later one wins, so .freehand/skills replaces .agents/skills (https://github.com/microsoft/FreeHand/blob/76605265a2a4e86ded91e1491f138fb24df7fad2/src/freehand/session.py#L1020-L1043). ctx already embeds the tool-neutral Agent Skills mirror at internal/assets/codex/skills and deploys it to .agents/skills for Codex: ctx setup codex writes that directory on its project route, and its plugin route skips it and tells users to delete it.

**Decision**: FreeHand setup deploys project skills to .freehand/skills from the existing Agent Skills mirror

**Rationale**: .freehand/ is FreeHand's own project directory (it also reads .freehand/commands/), behind the same folder-trust gate, and it wins name collisions with .agents/skills/. With one ctx writer per directory, FreeHand setup never re-creates or refreshes files owned by another tool's setup, and deleting .agents/skills/ for the Codex plugin route keeps FreeHand's commands. Reusing the existing embedded Agent Skills mirror avoids adding a sixth embedded skill copy and sync script to the ctx binary.

**Consequence**: ctx setup freehand --write deploys AGENTS.md (marker-merged so 3-line CLAUDE.md redirect stubs do not hide instructions under FreeHand first-match PROJECT_FILES loading) and .freehand/skills/ctx-*/SKILL.md (+ references/) with SkillManaged foreign-file protection, and leaves .agents/skills/ alone; no new hack/sync-*-skills.sh script is needed. A repository that also uses the Codex project route holds two identical copies; FreeHand loads one per name. Spec: specs/freehand-integration.md.

---

## [2026-12-06-174340] FreeHand setup wires a global post_turn hook to ctx system freehand-post-turn, omitting mcp_servers and pre_bash

**Status**: Accepted

**Context**: FreeHand (microsoft/FreeHand v0.1.3) forbids repository configuration, exposes only bash to the model (invoking MCP tools via freehand mcp call in bash with no MCP resources or prompts), discards stdout and stderr on observational hooks, and runs as a CLI, a web interface, and an Electron Desktop app (minimal macOS GUI PATH) on macOS and Linux; native Windows is not supported in 0.1.3. Hooks run through shell=True with temporary-file stdio (https://github.com/microsoft/FreeHand/blob/76605265a2a4e86ded91e1491f138fb24df7fad2/src/freehand/hooks.py#L74-L85), and upstream documents that a background process a hook starts keeps such a file until it exits (https://github.com/microsoft/FreeHand/blob/76605265a2a4e86ded91e1491f138fb24df7fad2/docs/config.md#L347-L349).

**Decision**: FreeHand setup wires a global post_turn hook to ctx system freehand-post-turn, omitting mcp_servers and pre_bash

**Rationale**: ctx is already a direct PATH CLI in bash, so mcp_servers.ctx adds subprocess indirection and context overhead for zero gain, while global pre_bash blocking clashes with FreeHand autonomy across non-ctx repos. Resolving the absolute ctx binary into a hidden, FreeHand-only ctx system freehand-post-turn Go subcommand (resolving worktree sessions via session.json project into the main repo, exiting immediately without spawning a child when .context is absent or the session has no log/journal.jsonl, and spawning a detached per-session worker, ctx system freehand-post-turn --session-id <id>, with nil stdio) survives GUI PATH limits and shell differences and, as a precaution, never holds the hook's temporary stdio files, while archiving outputs in .context/journal/ ahead of any later manual freehand gc (--days 30 default) pass. Importing only the hook's own session keeps a turn from parsing every tool's transcripts or importing other sessions mid-flight. The command is named after its tool (freehand-post-turn, not a generic post-turn) before the first release, because setup writes it into every user's global config.json and FreeHand silently ignores a failing observational hook: a later rename would stop existing installs from importing, with no error, until each user re-ran ctx setup freehand --write.

**Consequence**: ctx setup freehand --write merges one idempotent hooks.post_turn entry into $FREEHAND_HOME/config.json (preserving permissions and foreign hooks; malformed JSON is never overwritten and fails the command after AGENTS.md and skills deploy) and adds hidden ctx system freehand-post-turn, whose worker imports that one session with the growth-aware plan of ctx journal import --all and, like the Codex Stop hook's import, takes no lock. FREEHAND_HOME is resolved once (internal/freehand Home) and used exactly as set, as FreeHand does. Headless freehand -p runs and interrupted or failed last turns (which fire no post_turn in 0.1.3) reach the journal with the session's next completed turn, a manual ctx journal import --all or ctx journal import <session-id>, or a Claude Code or Codex session-end import in the same repository; FindSessionsForCWD lists them. Spec: specs/freehand-integration.md.

---

## [2026-11-30-221058] OpenCode 2 plugin keeps the context pointer in a session instruction entry written on the first prompt, with no compaction hook and no session.created subscription

**Status**: Accepted

**Context**: The OpenCode 1 plugin re-runs ctx system bootstrap on every compaction and pushes it into the compaction prompt. OpenCode 2 offers keyed session instruction entries that it preserves across compaction and forks itself. Its event stream is server-wide and plugins load lazily.

**Decision**: OpenCode 2 plugin keeps the context pointer in a session instruction entry written on the first prompt, with no compaction hook and no session.created subscription

**Rationale**: One write per session replaces a subprocess and prompt addition per compaction, and survival no longer depends on the summarizer. The prompt hook is location-scoped, awaited, and fires for sessions older than the plugin; session.created is delivered for other projects' sessions and is missed for the first session after a plugin load.

**Consequence**: About 200 tokens of bootstrap output stand in the session instructions for every request (cached by providers that cache prompts). The entry API is experimental upstream; the pinned typecheck gate guards its shape. Spec: specs/opencode-v2-compat.md.

---

## [2026-11-30-221058] OpenCode setup deploys a plugin per detected major version and keeps one MCP shape both versions read

**Status**: Accepted

**Context**: OpenCode 2 cannot load OpenCode 1 plugins. It nests MCP servers under mcp.servers but still reads the legacy shape. A single dual-export plugin is possible, but OpenCode 1.x only accepts that object entrypoint from 1.18.29. Issue #210.

**Decision**: OpenCode setup deploys a plugin per detected major version and keeps one MCP shape both versions read

**Rationale**: Detecting the major at setup time (CTX_OPENCODE_MAJOR override, then opencode --version, then the OpenCode 2 plugin an earlier run deployed in the project, then OpenCode 1) keeps every 1.x install working and makes the choice visible in setup output. Both plugins deploy to the same .opencode/plugins/ctx.ts so re-running setup migrates in place.

**Consequence**: Two embedded plugin sources and two typecheck gates to maintain until OpenCode 1 support is dropped. The MCP entry stays in the legacy mcp.ctx shape for both: OpenCode 1 before 1.18.24 rejects any config that contains OpenCode 2's mcp.servers container, and the two share one global file. A ctx entry already present in that container is removed, not synced: newer OpenCode 1 logs a conflict for the pair on every load. Spec: specs/opencode-v2-compat.md.

---

## [2026-10-22-205524] ctx init writes the agent instructions to AGENTS.md; CLAUDE.md becomes an @AGENTS.md import

**Status**: Accepted

**Context**: AGENTS.md (agents.md, stewarded by the Agentic AI Foundation under the Linux Foundation since 2025-12-09) is read natively by Codex, Cursor, OpenCode and Pi, by Copilot in VS Code, the Copilot CLI, the cloud agent and code review (Copilot Chat on github.com and in other IDEs reads only .github/copilot-instructions.md) and, since Claude Code 2.1.277 (2026-09-18), by Claude Code, by default only when no CLAUDE.md, .claude/CLAUDE.md or CLAUDE.local.md exists in the working directory or above it (Claude Code memory docs, AGENTS.md section); Gemini CLI reads it only when context.fileName in .gemini/settings.json lists it (its default is GEMINI.md). ctx init wrote the bootstrap instructions only to CLAUDE.md, while ctx setup codex/opencode/pi deployed a second, older AGENTS.md template; mixed-tool teams got two diverging texts and non-Claude users got nothing from ctx init. Upstream issue ActiveMemory/ctx#197.

**Decision**: ctx init writes the agent instructions to AGENTS.md; CLAUDE.md becomes an @AGENTS.md import

**Rationale**: One tool-neutral template (internal/assets/integrations/agents.md), loaded once by every agent that loads AGENTS.md. ctx init creates or merges AGENTS.md with the same merge.OrCreate semantics CLAUDE.md had, between the ctx:agents markers the setup deployers already recognise. CLAUDE.md keeps a ctx block that is only an @AGENTS.md import: the Claude Code fallback needs 2.1.277 or newer, is unavailable in some sessions, never runs under the claude-md Project instructions setting, and by default any hand-written CLAUDE.md in the working directory or above it switches it off, which is exactly the --merge case; Claude Code never loads an imported AGENTS.md twice, so the bridge costs nothing where the fallback runs. ctx setup copilot writes a ctx:copilot block in .github/copilot-instructions.md that points back to AGENTS.md, for the Copilot surfaces that read only that file. Alternatives rejected: AGENTS.md only (silent loss on older Claude Code or once a CLAUDE.md appears), full content in both files (two copies, loaded twice), a symlink (not portable to Windows checkouts; ctx refuses to write through a symlink).

**Consequence**: ctx init writes AGENTS.md (ctx:agents ... ctx:agents:end) and a CLAUDE.md whose ctx:context block is the bridge; the bridge is written only when AGENTS.md holds the current ctx block. Existing projects migrate with ctx init --merge, which keeps every .context/ file, creates or merges AGENTS.md and, after a timestamped backup, turns the old full CLAUDE.md block into the bridge. ctx init --reset is not an upgrade step: it rewrites the .context/ files from their templates, after backing them all up. ctx setup agents|codex|copilot|opencode|pi now ship the richer shared template and write AGENTS.md through the same writer as ctx init (no prompt; an existing block is kept, an outdated one gets a notice). Supersedes the 2026-01-25 decision 'Removed AGENTS.md from project root' (archive/decisions-consolidated-2026-02-26.md), whose premise that no tool auto-loads AGENTS.md no longer holds. Spec: specs/init-agents-md.md.

---

## [2026-09-05-195906] Pi extension deploys as a flat single file (.pi/extensions/ctx.ts) with no package.json

**Status**: Accepted

**Context**: Pi loads both flat .pi/extensions/*.ts and subdirectory .pi/extensions/<name>/index.ts extensions; only the subdirectory form can carry a package.json with runtime dependencies. Decided 2026-08-23.

**Decision**: Pi extension deploys as a flat single file (.pi/extensions/ctx.ts) with no package.json

**Rationale**: The shim needs only a type-only import of @earendil-works/pi-coding-agent plus node:child_process, so a flat file keeps exact symmetry with the OpenCode plugin deploy (one managed path, refresh in place, the same validate semantics) and no npm install step for users.

**Consequence**: ctx setup pi manages exactly one extension path. A future extension that needs runtime dependencies must move to the subdirectory form. node:child_process stays mandatory because the Pi exec helper has no stdin pipe for the hook envelope.

---

## [2026-09-05-195906] Pi re-injection predicate scans the live context instead of a flag or a custom compaction summary

**Status**: Accepted

**Context**: After Pi compaction the injected packet is either folded into the lossy LLM summary or survives in the kept tail. Alternatives were a boolean injected flag in extension memory and a custom session_before_compact summary owned by ctx. Decided 2026-08-23; shipped in 694f6d37.

**Decision**: Pi re-injection predicate scans the live context instead of a flag or a custom compaction summary

**Rationale**: sessionManager.buildContextEntries() (summary + kept tail + post-compaction entries) is the ground truth for what the model can still see, so scanning it for the ctx customType re-injects exactly when the packet is gone and never duplicates one that survived. A flag is lost on extension teardown (/new /resume /fork /reload), and a custom summary would replace the Pi summary with undocumented cross-extension precedence.

**Consequence**: No extension state decides injection; only the packet cache is in memory and is re-warmed on session_start. Known edge: an overflow compaction with willRetry skips before_agent_start, so re-injection waits for the next prompt.

---

## [2026-09-05-195906] Pi extension injects the ctx packet with display:true (visible in the TUI)

**Status**: Accepted

**Context**: Pi before_agent_start can inject a persistent custom_message with display true or false; the ctx packet could be hidden from the user like a system-prompt fragment. Decided 2026-08-23 during the Pi integration design (specs/pi-cli-integration.md, resolved open question 1).

**Decision**: Pi extension injects the ctx packet with display:true (visible in the TUI)

**Rationale**: Transparency: the user sees exactly what ctx put in front of the model, and an injection bug (duplicate, stale, missing) shows in the TUI instead of failing silently.

**Consequence**: The packet appears in the Pi transcript on the first prompt and after every re-injection; any future nudge-to-LLM change (PI.8 c) keeps the same visibility rule.

---

## [2026-08-23-120839] Codex memories are out of scope for the ctx memory bridge

**Status**: Accepted

**Context**: ctx bridges Claude Code auto-memory (~/.claude/projects/<slug>/memory/MEMORY.md) into .context. Codex memories live under ~/.codex/memories as SQLite-backed generated state, are off by default (features.memories), and OpenAI documents them as not to be edited by hand.

**Decision**: Codex memories are out of scope for the ctx memory bridge

**Rationale**: There is no stable, documented file contract to mirror; mirroring opaque generated state would be fragile and the feature is opt-in and disabled by default.

**Consequence**: ctx setup codex delivers hooks, MCP, skills, AGENTS.md, and journal import, but not a memory bridge. Revisit when OpenAI documents the memory file format.

---

## [2026-08-23-120839] ctx never parses Codex config.toml: it appends the [mcp_servers.ctx] table and scans header lines

**Status**: Accepted

**Context**: ctx setup codex --write must register the ctx MCP server in .codex/config.toml and detect whether the ctx plugin is enabled in ~/.codex/config.toml. ctx has no TOML dependency; both files are user-owned and carry comments and ordering.

**Decision**: ctx never parses Codex config.toml: it appends the [mcp_servers.ctx] table and scans header lines

**Rationale**: A read-modify-write through a TOML library would drop comments and reorder tables in a file the user edits by hand. Appending a table header at EOF is always valid TOML, and skipping when the exact header line already exists is sufficient for idempotency. Detection only needs the plugin table header and its enabled key. This keeps go.mod free of a new dependency for a narrow need.

**Consequence**: ctx does not update an existing [mcp_servers.ctx] body (the user owns it). Detection is a line scan, so unusual TOML (the header inside a multi-line string) could misdetect; acceptable for config files Codex itself writes. If ctx ever needs to rewrite Codex config, revisit with a TOML library.

---

## [2026-08-23-120839] Codex plugin root lives at internal/assets/codex with a repo marketplace at .agents/plugins/marketplace.json

**Status**: Accepted

**Context**: Codex 0.148 ships plugins (.codex-plugin/plugin.json + hooks/hooks.json + skills/ + .mcp.json) and repo marketplaces (.agents/plugins/marketplace.json) as stable features, with a hook contract that mirrors Claude Code's. ctx already delivers Claude support as a plugin rooted at internal/assets/claude, referenced by .claude-plugin/marketplace.json.

**Decision**: Codex plugin root lives at internal/assets/codex with a repo marketplace at .agents/plugins/marketplace.json

**Rationale**: Mirroring the Claude layout (plugin root under internal/assets/<tool>, marketplace at the repo root) gives one-command install (codex plugin marketplace add ActiveMemory/ctx; codex plugin add ctx@activememory-ctx) and lets the same embedded hooks.json/skills serve the project-local route (ctx setup codex --write). Putting it under internal/assets/integrations/ like Copilot CLI would have broken the marketplace source path convention (./internal/assets/<plugin-root>) and split the Claude/Codex symmetry.

**Consequence**: Two plugin roots must stay version-synced (make sync-version / check-version-sync cover both plus the Codex marketplace). Codex skills are generated from the Claude skills by hack/sync-codex-skills.sh (allowed-tools stripped; Claude-only skills excluded) and guarded by make check-codex-skills, the same way Copilot CLI skills are.

---

## [2026-07-25-190410] Beyond a byte ceiling, knowledge content should become tooling, not more Markdown

**Status**: Accepted

**Context**: Designing M5's heavy-page signal; the failure case is a convention theme file growing toward ~1MB.

**Decision**: Beyond a byte ceiling, knowledge content should become tooling, not more Markdown

**Rationale**: An LLM is a poor linter: it cannot reliably apply a large ruleset expressed as prose. Past a ceiling, recursive folding (more Markdown) is the wrong fix; the right move is extracting the content to actual tooling (a linter), code, or docs. So the heavy-page remedy is an advisory 'split OR extract to tooling', decided by the human, not tier-2 auto-fold.

**Consequence**: The heavy-page nudge frames the ceiling as a smell ('a context file this heavy is a linter in prose'), prompting extraction rather than endless subdivision. Tier-2 theme recursion remains deferred, not precluded.

---

## [2026-07-25-190410] M5 knowledge health is two suggest-only signals: foldable root (staging count) and heavy page (bytes)

**Status**: Accepted

**Context**: M5 wires the growth nudge, /ctx-remember, and /ctx-wrap-up to progressive disclosure. The 2026-07-16 foundational decision already fixed staging-as-watermark, the three surfaces, and suggest-only. Left open: the signal/threshold, and that the original root-only measure was blind to theme-file bloat that folding itself creates.

**Decision**: M5 knowledge health is two suggest-only signals: foldable root (staging count) and heavy page (bytes)

**Rationale**: Two questions need two measures. 'Should I fold?' is a COUNT of staged entries/sections via disclosure.StagedEntries (suggest /ctx-digest). 'Is this page too heavy to be useful context?' is a BYTE count, scanned over the root AND every theme file under .context/<noun>/ (suggest split or extract). Folding relocates bulk into theme files, so a root-only signal is blind to the bloat it creates. One knowledge.Health function feeds all three surfaces so hook and skills cannot drift. No state file: staging plus on-disk bytes are self-describing.

**Consequence**: convention_line_count (200 lines) is replaced by convention_section_count (foldability) plus a shared theme_page_byte_ceiling (weight); a deliberate behavior change, framed as user education. Theme files are now scanned. Reuses disclosure.StagedEntries and the check-knowledge daily-throttle / log-first plumbing.

---

## [2026-07-25-132759] Theme declaration via the Themes section keyword, on all three canonical kinds

**Status**: Accepted

**Context**: pd-m4 needed a way to NAME a theme up front (ctx <kind> add --section Themes), distinct from folding entries into it. The section-vs-entry distinction in conventions surfaced the need.

**Decision**: Theme declaration via the Themes section keyword, on all three canonical kinds

**Rationale**: Content is '<name> — <gist>', split on the same em-dash separator the theme parser reads back, so it round-trips. It writes BOTH the gist bullet and the theme file, because a bullet without its file fails the gist-to-file pairing invariant and would leave a root ctx disclosure refuses to touch. Generalized to learnings/decisions since they also have a ## Themes region.

**Consequence**: New internal/write/theme package + disclosure.AddTheme; theme adds bypass the per-kind body-flag gate (a theme has only a name and gist); a new user-facing CLI surface across all three canonical kinds.

---

## [2026-07-25-132719] ctx convention add requires --section; no default; placeholders rejected (strict)

**Status**: Accepted

**Context**: The convention add-path (pd-m4). A default or catch-all section is where an undecided caller dumps every convention, defeating the H2-section grouping the digest pass folds on.

**Decision**: ctx convention add requires --section; no default; placeholders rejected (strict)

**Rationale**: Choosing the section IS the thinking; the CLI refuses to do it for the caller. Enforced strictly via validate.RejectPlaceholder, which rejects empty/whitespace AND the shipped placeholder set (TBD, n/a, none, pending, …). Deviates deliberately from the plan's original T16 ('just move the anchor').

**Consequence**: ctx convention add errors without a concrete --section; agents and scripts must name the target H2 section. Pinned by TestConventionAddRequiresSection (7 cases); a refused add leaves the root byte-identical.

---

## [2026-07-19-100259] M4 conventions digestion: curated ## -section taxonomy, unified into the entry-kind mover

**Status**: Accepted

**Context**: CONVENTIONS.md is the last unbounded canonical root (390 lines, 18 stable curated ## sections). The M3 mover refuses the convention kind (ErrApplyNotEntryKind). The spec assumed conventions accrete as ### entries under a ## Recent staging zone, but the real file is a curated ## -section taxonomy with no ## Recent and no timestamps — the blocking TBD for M4.

**Decision**: M4 conventions digestion: curated ## -section taxonomy, unified into the entry-kind mover

**Rationale**: Approach A (unify) over a separate convention path or a one-time script: the file already fits the entry-kind preamble|staging|## Themes shape, so parametrizing the mover by a per-kind entry prefix (## for conventions vs ## [) removes special-case code instead of adding a parallel path. Identity = section title (no timestamp). Keep the scanner dumb — no fence detection (a rabbit hole in a destructive parser); byte-conservation plus the human-gated plan review make a dumb scanner safe against false ## boundaries. Curated-taxonomy matches what conventions are: stable, not accreting.

**Consequence**: Retire parseConvention, ConventionLinePrefix and HeadingRecent (## Recent); the three-self-similar-tiers claim becomes literally true. New sentinel ErrDuplicateStagedTitle (fail-loud on duplicate ## titles). heading.ParseEntryBlocks stays untouched (zero regression to the live LEARNINGS/DECISIONS path). ctx convention add joins the unified prepend anchor (insert before the first ## section, skipping the structural ## Themes; fallback AfterHeader), landing new conventions newest-first in staging above ## Themes — correcting the old AppendAtEnd inconsistency (decisions/learnings already prepend). This add-path change is IN M4 scope. specs/progressive-disclosure.md revised accordingly.

---

## Themes

- package-structure-and-quality-gates — Package taxonomy & quality gates: write/ output, internal/err, config/ constants, doc.go floor, AST audit tests, log split, GraphBuilder interface → [package-structure-and-quality-gates](decisions/package-structure-and-quality-gates.md)
- cli-command-surface — CLI surface: singular command names, flag naming (--json-file/--consequence), flags-not-subcommands, hook->setup, bootstrap placement, backup/recall removal → [cli-command-surface](decisions/cli-command-surface.md)
- skills-and-agent-architecture — Skill & agent architecture: ctx-dream design, architecture skill triad, analysis/enrichment split, prompt-templates removed, skill promotion, agent autonomy → [skills-and-agent-architecture](decisions/skills-and-agent-architecture.md)
- context-model-and-state — Context model & on-disk state: CWD-anchored resolution, encryption-key resolution, pad snapshot, gitignore handovers/memory, server-authoritative Author, init guard → [context-model-and-state](decisions/context-model-and-state.md)
- hooks-session-and-telemetry — Hooks, session & telemetry: hook-relay provenance, memory-pressure signals, billing piggyback, heartbeat telemetry, context-window detection, notifications → [hooks-session-and-telemetry](decisions/hooks-session-and-telemetry.md)
- journal-and-knowledge-lifecycle — Journal & knowledge lifecycle: verbatim journal render, journal-local vs shareable LEARNINGS, #done removal, write-once-then-consolidate, task/knowledge mgmt → [journal-and-knowledge-lifecycle](decisions/journal-and-knowledge-lifecycle.md)
- kb-and-vocabulary — KB pipeline & vocabulary: Phase-KB editorial design, localizable i18n primitives, config-driven per-file freshness checks → [kb-and-vocabulary](decisions/kb-and-vocabulary.md)
- integrations-and-assets — Integrations & assets: YAML text externalization, ctxctl audit binary, companion-tool peer-MCP (no gateway), editor-integration harnesses, Desktop shell-out → [integrations-and-assets](decisions/integrations-and-assets.md)
- product-community-and-deps — Product, community & deps: progressive disclosure, ceremony-credit throttle, statusline informs-not-gates, sonnet 200k default, IRC->Discord, drop fatih/color → [product-community-and-deps](decisions/product-community-and-deps.md)
- security-and-permissions — Security & permissions: system-path deny-list as safety net not boundary; permission-model decisions → [security-and-permissions](decisions/security-and-permissions.md)
