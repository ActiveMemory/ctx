# Learnings

<!-- INDEX:START -->
| Date | Learning |
|----|--------|
| 2026-08-28 | JSONC trailing comma silently skips OpenCode MCP registration |
| 2026-08-23 | Codex trust and hook wiring facts verified against codex 0.148 |
| 2026-08-23 | hack scripts must survive macOS /bin/bash 3.2 and BSD grep |
| 2026-08-23 | make lint SA5011 false positives mean a corrupted golangci-lint cache |
| 2026-08-19 | Empty-array expansion under set -u kills lint-drift.sh on stock macOS bash 3.2 |
| 2026-08-19 | Exact zensical pin does not prevent site/ churn: underlying libs drift |
| 2026-07-25 | Using the proprietary sibling repo as design evidence leaks its internals into tracked files |
| 2026-07-25 | Skill and doc examples of a serialized structure must round-trip through the real parser |
| 2026-07-25 | A guard derived from a capability accessor silently lifts when the accessor is extended |
| 2026-07-19 | The disclosure parser is a deliberately dumb line-scanner (skips <!-- --> comments, not code fences) |
| 2026-07-19 | Measurement gates surface a real bug in every disclosure milestone |
<!-- INDEX:END -->

<!--
UPDATE WHEN:
- Discover a gotcha, bug, or unexpected behavior
- Debugging reveals non-obvious root cause
- External dependency has quirks worth documenting
- "I wish I knew this earlier" moments
- Production incidents reveal gaps

DO NOT UPDATE FOR:
- Well-documented behavior (link to docs instead)
- Temporary workarounds (use TASKS.md for follow-up)
- Opinions without evidence
-->


## [2026-12-09-132039] Dependabot groups with `directories` open one PR across all directories; Tauri npm/cargo pairs must be bumped together

**Context**: PR #223 added a multi-directory npm entry (five roots) with a minor/patch group and documented it as 'one grouped PR per directory'. Review (reading dependabot-core's group update operations) showed a group in a multi-directory entry folds every directory into a single PR; only ungrouped updates go per directory. The same review found npm (weekly) and cargo (monthly) would let Tauri's JS and Rust halves drift: the Tauri CLI fails `tauri build` on a major.minor mismatch between tauri and @tauri-apps/api or a plugin pair, and ctx CI never runs the Tauri CLI, so main would break silently.

**Lesson**: In Dependabot, `directories` plus `groups` means one PR per group for the whole entry, so one failing directory holds back every directory's bumps and a pin's bump hides inside the combined PR. Packages that must move in lockstep across ecosystems cannot be left to independent schedules, and a CI that skips the real build tool will not catch the mismatch.

**Application**: Put deps that need their own review signal (the plugin-API pins) in the group's exclude-patterns, or split into one `directory:` entry per manifest when per-directory PRs are the real intent. Keep Tauri minors ignored on both the npm (@tauri-apps/*) and cargo (tauri*) entries and bump both sides by hand in one PR; patch bumps can flow.

---

## [2026-12-05-131854] OpenCode 2 moved the shell exit code between 2.2.x and 2.3.0

**Context**: A coworker on OpenCode 2.2.5 reported that the ctx post-commit hook never fired. The plugin read result.output.exitCode, which we had verified live only on 2.4.3. Reading the shell tool source at several tags showed the field was renamed.

**Lesson**: In OpenCode 2.2.5 and 2.2.7 the shell tool result carries the code at result.output.exit; from 2.3.0 through 2.4.3 it is result.output.exitCode (number or null). result.metadata.exit is present in both. These shapes are untyped in @opencode/plugin, so the typecheck gate and a live check on one version both miss a rename in another. This narrows the earlier learning that named result.output.exitCode alone.

**Application**: Read the exit code through shellExitCode in the OpenCode 2 plugin, which tries all three locations. Before claiming support for a version range, read the tool's result shape in the OpenCode source at the oldest and newest tag in the range, not only the version installed locally.

---

## [2026-12-05-131333] Bun's shell and libuv resolve a bare command name differently on Windows

**Context**: Hardening how the OpenCode and Pi plugins find ctx, we first assumed every plugin could pick up a ctx.exe sitting in the project root on Windows. An independent review read Bun's source and showed that is only true for the libuv route.

**Lesson**: The OpenCode 2 plugin and the Pi extension spawn through Node execFile (libuv), which on Windows looks in the working directory before PATH and strips quotes from PATH entries. The OpenCode 1 plugin uses Bun's shell, which resolves a bare name through PATH only (relative entries included) and consults the working directory only when the name contains a slash. A claim about one runtime's lookup does not carry to the other.

**Application**: When writing code, comments, specs or docs about how a plugin finds a binary, state the spawn route (libuv or Bun shell) and check the claim against that runtime's source. Resolve ctx to an absolute path from absolute PATH entries in every plugin so neither lookup rule matters.

---

## [2026-12-01-081152] OpenCode 1 before 1.18.24 rejects the whole config when mcp.servers exists

**Context**: The first draft of the OpenCode 2 port wrote OpenCode 2's native mcp.servers.ctx and removed the legacy mcp.ctx. A reviewer flagged that both generations read the same global opencode.json.

**Lesson**: OpenCode 1.18.18 fails with 'Configuration is invalid ... mcp.servers' on any config holding OpenCode 2's native container, so one setup run under OpenCode 2 broke OpenCode 1 on the same machine. OpenCode 2 reads the legacy mcp.<name> shape without complaint. The rejection is version-bound: 1.18.24 added a compatibility layer that accepts the container (found in review, reproduced on 1.18.33), and that layer logs a conflict on every load when mcp.ctx and mcp.servers.ctx both exist, even with matching commands. So setup removes a native ctx entry instead of syncing it.

**Application**: Write a shared config file in the shape every reader accepts, and test a format change against every version that reads the file, not only the one it targets. State a version-specific finding with the version it was observed on: 'OpenCode 1 rejects' was true of 1.18.18 and false of 1.18.33.

---

## [2026-11-30-221058] OpenCode 2 reports a non-zero shell exit as a completed tool call

**Context**: The OpenCode 2 plugin skipped post-commit when execute.after had status error, on the assumption that a failed git commit would arrive that way. A live failing git commit arrived with status completed.

**Lesson**: In OpenCode 2, execute.after status describes the tool call, not the command: a shell command that exits 1 is completed, with the code at result.output.exitCode. Tool ids and result shapes are untyped in the SDK, so the typecheck gate cannot see them.

**Application**: Gate on result.output.exitCode for shell commands, and re-verify tool ids and shapes against a live OpenCode when bumping @opencode/plugin. Verify behavioral claims with a failing case, not only the happy path.

---

## [2026-11-30-221058] OpenCode 2 delivers session.created server-wide and misses it for the first session after a plugin load

**Context**: Building the OpenCode 2 plugin, a probe plugin for project A logged session.created for a session created in project B, and logged nothing for the first session after a service restart.

**Lesson**: OpenCode 2 plugin instances are per project location but ctx.event.subscribe is a server-wide stream, and plugins load lazily on first use, after that session's creation event. Session hooks such as prompt are location-scoped and awaited.

**Application**: Hang once-per-session work off ctx.session.hook("prompt") with a per-session guard. If an event subscription is ever needed, filter on event.data.location.directory.

---

## [2026-09-08-153411] Hub cluster mode never started: two defects hid each other

**Context**: Wiring issue #96's leadership fields through the Status RPC looked like plumbing until the built binary was exercised live: ctx hub start --daemon --peers started a standalone hub (RunDaemon built its re-exec argv from --port and --data-dir only, so --peers was parsed and never forwarded), and in the foreground Run advertised fmt.Sprintf(':%d', port+1) to raft.NewTCPTransport, which refuses an unspecified advertise address.

**Lesson**: A daemon re-exec argv is a second, silent flag surface: a flag missing there is a flag the process never sees, while the parent still reports success. The daemon path was also hiding the startup crash the foreground path would have shown, so neither bug was visible from the other side alone. Package tests passed throughout.

**Application**: For any fork/re-exec path, extract the argv into a testable function and pin every flag it must carry (daemonArgs + TestDaemonArgs_ForwardsClusterFlags). Before claiming a CLI feature works, run the built binary through the documented flow, not just the package tests.

---

## [2026-09-05-202947] Concurrent tool-integration branches collide at a fixed set of insertion points

**Context**: The Pi and Codex branches conflicted in exactly seven files, every one a place where each ctx setup <tool> integration adds a line or block; git auto-merged the rest.

**Lesson**: The tool surface has known shared insertion points: setup run.go imports and switch, setup doc.go tool list, write/setup/hook.go Info* helpers, hooks.yaml hook.supported-tools, docs/cli/setup.md table and examples, read/skill frontmatter_test.go skillTrees, zensical.toml nav, plus TASKS.md and LEARNINGS.md.

**Application**: When two tool integrations are in flight, expect conflicts at these files and keep both sides with the newer tool after the older one; for interleaved hunks rebuild the file from git show :3: plus the branch block extracted from git show :2: instead of hand-editing markers.

---

## [2026-09-05-202947] Proving zero new test failures on this Windows machine means diffing FAIL sets against an upstream/main worktree baseline

**Context**: go test ./... here has 28 pre-existing failing packages (CRLF render drift, .exe exec, audit path exemptions). internal/cli/notify failed once while npm ci and a review agent ran concurrently, then passed 4 of 4 in isolation.

**Lesson**: A raw pass/fail count is meaningless on this machine; the branch is clean when its FAIL package set equals the FAIL set of a detached upstream/main worktree run with the same env, and internal/cli/notify is timing-flaky under CPU load.

**Application**: git worktree add --detach <tmp> upstream/main, run CGO_ENABLED=0 CTX_SKIP_PATH_CHECK=1 go test ./... in both trees, comm -13 the sorted FAIL package lists; re-run a lone flipped package with -count=1 in isolation before chasing it; git worktree remove the baseline afterwards.

---

## [2026-09-05-202947] go.work.sum drifts after a dependabot bump on main; commit the delta instead of reverting it

**Context**: After merging upstream main (grpc 1.82.1 to 1.83.2, x/tools 0.49.0) the first go build appended two google.golang.org/grpc v1.83.1 sum lines to go.work.sum; a clean detached worktree of upstream/main did the same, and upstream history has periodic "chore: refresh go.work.sum" commits (aeefc3f1, 6feec5bf).

**Lesson**: Workspace mode (go.work with tools/ctxctl) auto-appends missing module sums, so a dependabot bump that only touches go.mod and go.sum leaves the tree dirty after the next build, and the clean-tree commit gate then fails on every attempt.

**Application**: After merging a dependency bump, build once and commit the go.work.sum delta, bundled into the next functional commit or as a chore commit citing specs/meta/chores.md; do not revert it before each commit.

---

## [2026-09-05-195906] golangci-lint exits 7 with 0 issues when tools/typecheck/*/node_modules exists on this Windows machine

**Context**: After npm ci in tools/typecheck/pi (the CI typecheck gate run locally), golangci-lint run ./... printed 0 issues but exited 7 with: typechecking error: pattern ./...: open tools\typecheck\pi\node_modules\@earendil-works\pi-coding-agent\dist\extensions: The system cannot find the file specified. Deleting node_modules restored exit 0 with the tree otherwise unchanged.

**Lesson**: The golangci-lint package loader walks ./... into node_modules and fails on a directory it cannot open on Windows; the exit code, not the printed issue count, is the gate signal. Upstream CI is unaffected because lint and typecheck run in separate jobs.

**Application**: Run the local typecheck in tools/typecheck/<tool>, then delete its node_modules before golangci-lint (or lint first). Treat a non-zero golangci exit with 0 issues as an environment failure, not a clean run.

---

## [2026-08-28-183206] JSONC trailing comma silently skips OpenCode MCP registration

**Context**: Smoke-testing the OpenCode integration, ctx never appeared in opencode mcp list. The user's ~/.config/opencode/opencode.json had a trailing comma; ctx setup opencode --write failed the MCP merge with 'marshal mcp config: invalid character }' as a WARN, not a fatal, so setup looked successful (skills deployed fine).

**Lesson**: ctx treats OpenCode's global config as strict JSON; any JSONC-ism makes the MCP merge a warning-level no-op while the rest of setup succeeds — a half-installed integration that is easy to misdiagnose.

**Application**: When skills are present but the MCP server is missing, check opencode.json for JSONC constructs, fix, re-run setup, verify with opencode mcp list.

---

## [2026-08-23-204632] Windows git over HTTPS fails with SEC_E_NO_CREDENTIALS unless the openssl backend is pinned

**Context**: During the pi integration, every `git fetch`/`ls-remote` over an https remote on this Windows machine failed with `schannel: AcquireCredentialsHandle failed: SEC_E_NO_CREDENTIALS (0x8009030e)` - git's default TLS (schannel) has no usable credential state here. `gh` (own TLS stack) worked fine, and SSH keys were rejected, so the failure looked like a credentials/remote problem.

**Lesson**: git's schannel backend and the Windows credential manager can be broken independently of the remote; the fix is a per-invocation backend override, not key/credential surgery.

**Application**: On this machine, run every git https remote operation as `git -c http.sslBackend=openssl <cmd>` (git 2.51 supports it). Diagnose with `gh api` first to rule out remote-side auth before touching keys.

---

## [2026-08-23-204632] zensical site rebuilds are non-reproducible off the canonical toolchain (entity-escape drift)

**Context**: Rebuilding site/ locally with the pinned zensical 0.0.51 (fresh venv, Python 3.10) produced 120 files of pure escape drift (`&#39;` vs literal `'` inside highlighted code blocks) against the committed artifacts; pinning pygments older did not help.

**Lesson**: The zensical pin only pins the generator, not its transitive deps (markdown/pygments/jinja resolution drifts), so committed site/ output is not reproducible on arbitrary machines; the drift is user-invisible (entities render identically) but is pure diff churn that flips back on the next canonical build.

**Application**: After a local `zensical build`, run `git diff --ignore-cr-at-eol --numstat site/` and inspect representative hunks BEFORE committing; if the delta is escape drift rather than real content, revert site/ (`git checkout -- site/`, remove new untracked pages) and defer the rebuild to the canonical build machine; record the deferral in the task notes.

---

## [2026-08-23-170949] Hook commands must survive four shells and hostile cwds; hosts punish pre-ctx aborts

**Context**: Adversarial audit of every ctx hook surface (Claude/Codex/Copilot manifests, 16 Copilot wrapper scripts, OpenCode plugin, trace hook, plugin-reload) after the Codex non-repo-cwd anchor bug: 20 confirmed defects in 7 classes.

**Lesson**: Recurring classes: (1) ${VAR:?} aborts have SHELL-DEPENDENT exit codes (127 bash, 1 zsh, 2 dash) and exit 2 means BLOCK to Claude Code — never use :? in hook commands; guard with [ -d ... ] || { echo remedy >&2; exit 1; }. (2) Hosts may run hooks from non-repo cwds (Codex: plugin cache) — anchor with git rev-parse ... || pwd, or the host's schema-native cwd field (Copilot: "cwd": "."). (3) set -euo pipefail + jq/grep in command substitutions aborts whole hooks on non-JSON stdin — append || true inside the substitution. (4) INPUT=$(cat) hangs on host-held pipes — bound reads or < /dev/null. (5) Dead wrapper scripts accumulate real bugs invisibly; if a manifest calls ctx directly, ship no scripts.

**Application**: When adding any hook surface, test the command matrix under sh/bash3.2/zsh/dash from repo root, a subdir, a non-repo dir, with ctx absent, and with stdin held open. See specs/hook-surface-robustness.md.

---

## [2026-08-23-162206] Codex marketplace resolution diverges between CLI and TUI; dual-manifest plugin roots close it

**Context**: With both .agents/plugins/marketplace.json and legacy .claude-plugin/marketplace.json at the same root (same marketplace name, same plugin name), codex 0.148/0.149 CLI 'plugin add' resolved the .agents one, but the 0.149 TUI /plugins browser re-materialized the cache from the LEGACY one — silently swapping the installed ctx plugin back to the Claude variant whose ${CLAUDE_PROJECT_DIR:?} hooks all exit 1 under Codex (seen live as 13 UserPromptSubmit + 4 PreToolUse hook failures).

**Lesson**: Codex plugin-root ingestion prefers .codex-plugin/plugin.json when a root carries both manifest dirs (proven with a scratch legacy-only marketplace + marker hook). So a dual-manifest plugin root — .codex-plugin/plugin.json with hooks: ./hooks/codex.json next to the Claude manifest — yields working Codex hooks regardless of which marketplace file any Codex code path resolves.

**Application**: internal/assets/claude is now dual-manifest (codex.json synced by hack/sync-codex-skills.sh, byte-parity guarded by TestClaudeRootDualManifest). If Codex hooks suddenly fail with exit 1 en masse, check the cache root for a missing .codex-plugin/ and restart the codex session after reinstalling.

---

## [2026-08-23-154756] Codex marketplace add falls back to the legacy .claude-plugin marketplace

**Context**: User ran 'codex plugin marketplace add ActiveMemory/ctx' before the Codex marketplace landed on main. Codex 0.148 cloned GitHub main, found no .agents/plugins/marketplace.json, and silently used the legacy-compatible .claude-plugin/marketplace.json — installing the CLAUDE plugin variant (CLAUDE_PROJECT_DIR-anchored hooks that cannot run under Codex) into ~/.codex/plugins/cache under the same name and version.

**Lesson**: Codex marketplace resolution: .agents/plugins/marketplace.json is preferred when both exist (verified with a local dir containing both), but a source revision lacking it silently falls back to .claude-plugin/marketplace.json. The wrong variant is detectable by .claude-plugin/ in the installed cache root. Also: ctx's plugin-enabled detection cannot distinguish variants, so ctx setup codex --write short-circuits even when the wrong variant is installed.

**Application**: Until the branch is merged, install the Codex plugin from a local checkout of feat/codex-integration. When debugging 'plugin installed but hooks error', check the cache root for .claude-plugin/. Documented in docs/home/codex.md troubleshooting.

---

## [2026-08-23-125635] Codex trust and hook wiring facts verified against codex 0.148

**Context**: Live-tested the ctx Codex integration with codex exec on Codex CLI 0.148.0.

**Lesson**: (1) Project .codex/hooks.json loads only when the project path is trusted in the REAL ~/.codex/config.toml; a -c 'projects."...".trust_level="trusted"' CLI override is ignored for trust. (2) SessionStart plain-text stdout is injected verbatim as a developer message. (3) Codex's code-mode unified exec matches hook matcher 'Bash', and the legacy {"decision":"block"} shape blocks it. (4) SessionEnd hooks fire on codex exec process exit and ctx journal import completes within the 3 s cap. (5) trust for a parent dir (/Users/x) does NOT extend to subdirectories.

**Application**: When debugging 'ctx hooks not firing in Codex', check project trust in ~/.codex/config.toml first; do not suggest -c trust overrides.

---

## [2026-08-23-125635] hack scripts must survive macOS /bin/bash 3.2 and BSD grep

**Context**: make audit failed on macOS with 'unexpected EOF while looking for matching quote' in hack/lint-docstrings.sh (shebang #!/bin/bash = macOS bash 3.2.57). Root cause: bash 3.2's $( ) re-parser treats an apostrophe inside a COMMENT (didn't) as an open quote. Separately, the script's grep -cP (PCRE) silently fails on BSD grep, turning fieldcount empty and emitting 59 MISSING_FIELDS false positives.

**Lesson**: Two portability traps in hack/*.sh: (1) no apostrophes in comments inside command substitutions (bash 3.2 chokes); (2) no grep -P (BSD grep lacks PCRE) — use grep -E with a literal tab via TAB=$(printf '\t') and [[:space:]]. CI on Linux hides both.

**Application**: When adding hack scripts, test with /bin/bash (not Homebrew bash) on macOS; prefer 'did not' over contractions in comments inside $( ); use grep -E with POSIX classes.

---

## [2026-08-23-125635] make lint SA5011 false positives mean a corrupted golangci-lint cache

**Context**: make lint failed with 6 staticcheck SA5011 'possible nil pointer dereference' findings in test files untouched by the branch (if x == nil { t.Fatal } followed by x.Field). The flagged file set VARIED between runs (serve/compat one run, bootstrap/init the next).

**Lesson**: Nondeterministic staticcheck SA5011 on the guarded nil-check pattern is a corrupted golangci-lint build cache, not real findings. 'golangci-lint cache clean && make lint' returned 0 issues.

**Application**: Before chasing staticcheck findings in files a branch never touched, check whether the finding set is stable across two runs; if it varies, clean the golangci-lint cache first.

---

## [2026-08-19-211547] Empty-array expansion under set -u kills lint-drift.sh on stock macOS bash 3.2

**Context**: make audit had never passed on this stock macOS machine: lint-drift.sh died with "exclude_args[@]: unbound variable" because bash 3.2 treats expanding an empty array as an unset-variable error under set -u. (The sibling lint-docstrings.sh gotchas — apostrophe in a $( ) comment, grep -P on BSD grep — are covered by the 2026-08-23 "hack scripts must survive macOS /bin/bash 3.2 and BSD grep" learning.)

**Lesson**: Bash 3.2 under set -u aborts on ${arr[@]} when the array is empty; bash 4.4+ made this legal, so Linux CI never sees it.

**Application**: In hack/ scripts guard every possibly-empty array expansion with ${arr[@]+"${arr[@]}"}. Per specs/hack-script-portability.md.
## [2026-08-19-221024] Exact zensical pin does not prevent site/ churn: underlying libs drift

**Context**: make site with the exactly-pinned zensical 0.0.51 (fresh pipx install) still churned 100+ committed site/ pages with HTML-entity encoding differences (&#39; vs ') untouched by the docs change — the pin fixes the generator version, not its Python dependency tree.

**Lesson**: The generator pin is necessary but not sufficient for reproducible site builds; markdown-renderer deps under zensical encode entities differently across environments, and CI never rebuilds the site to catch it.

**Application**: After make site, review git status -- site/ and commit ONLY pages your docs change affects (plus search.json); restore the rest. If full-site churn is ever intended, do it as its own chore commit.

---

## [2026-07-25-124457] Using the proprietary sibling repo as design evidence leaks its internals into tracked files

**Context**: While deciding the pd-m4 add-path shape, I read the sibling repo's convention file to settle the question, then quoted its guide text and attributed the decision to it in a tracked plan file. An unrelated build warning prompted the sweep that caught it.

**Lesson**: The leak vector is not NAMING the sibling (allowed) — it is citing its designs or guide text as evidence in tracked specs/plans. Both the quote and the attribution are leaks.

**Application**: Cite ctx's OWN files as design evidence and describe designs on their merits; never quote or attribute to the sibling in tracked files; git grep the staged tree before committing any spec authored while consulting it. Per specs/public-repo-hygiene.md.

---

## [2026-07-25-124457] Skill and doc examples of a serialized structure must round-trip through the real parser

**Context**: The ctx-digest skill documented digest-plan entries as JSON strings, but Assignment.Entries is []StagedEntry{timestamp,title}; the documented form failed json.Unmarshal. Latent since M3 — any agent following the skill verbatim failed at the apply step.

**Lesson**: A hand-authored example of a serialized structure drifts from the code silently; nothing tests the prose.

**Application**: Verify skill/doc JSON/YAML examples against the actual unmarshal target — build the binary and run the exact documented command — before shipping the skill.

---

## [2026-07-25-124457] A guard derived from a capability accessor silently lifts when the accessor is extended

**Context**: pd-m4 T04 made ThemeDir(convention) return true; Apply's refusal of the convention kind was DERIVED from ThemeDir returning false. That one-line 'vocabulary' change silently opened the destructive mover to CONVENTIONS.md before the convention parse/validate/dup-title paths existed. Caught by TestApply_Refusals.

**Lesson**: When a refusal is derived from a capability check (if !capable { refuse }) instead of an explicit guard, extending that capability lifts the refusal as an invisible side effect — and the two tasks look independent in the plan.

**Application**: Before extending a capability accessor, grep for guards that read it. When a multi-task arc will open a destructive path, add an EXPLICIT gate that the opening task removes deliberately, so it cannot open early.

---

## [2026-07-19-210439] The disclosure parser is a deliberately dumb line-scanner (skips <!-- --> comments, not code fences)

**Context**: M4 unifies conventions into the ## -section entry model, where ## collides far more than ## [. Fence detection was considered and rejected.

**Lesson**: Fence detection (nested/tilde/indented fences) is a rabbit hole in a parser that does destructive moves. Safety comes from byte-conservation (a mis-cut is a reversible mis-grouping, not loss) plus the human-gated plan review (a false entry shows up at inspect).

**Application**: Don't add fence-awareness to the disclosure scanner; a stray ## inside a fenced code block is fixed at authoring time (rewrite that one line), never by the tool.

---

## [2026-07-19-210439] Measurement gates surface a real bug in every disclosure milestone

**Context**: pd-m1's add-path measurement gate flushed the insert.AfterHeader tail-truncation bug; pd-m3's T17 real rollout surfaced the DECISIONS-template comment-parse bug (a ## [ inside <!-- --> read as staging, so Validate returned ErrStagingUnparsable once the fold emptied real staging).

**Lesson**: For the disclosure work, driving the REAL fold — not unit tests — is where bugs hide. The measurement gate is not ceremony.

**Application**: Treat pd-m4 T20 (drive the digest on the real CONVENTIONS.md) as the authoritative gate; expect it to find something; verify conservation + all invariants on the real file before T21's human-gated rollout.

---

---

## Themes

- go-idioms-and-structure — Go language & package layout: import cycles, constant/helper placement, sync.Once smells, toolchain/build-tag pitfalls, error sentinels, test isolation → [go-idioms-and-structure](learnings/go-idioms-and-structure.md)
- audit-lint-compliance — Mechanical enforcement: the internal/audit AST gauntlet, compliance tests as command style guide, cmd/ purity, docstring floors, gosec triggers, linter quirks → [audit-lint-compliance](learnings/audit-lint-compliance.md)
- cli-command-design — cobra/CLI surface conventions: bare-invocation existence probing, legacyArgs silent-success on groups, commands named after input not output → [cli-command-design](learnings/cli-command-design.md)
- hooks-and-integration — Hook & editor-integration mechanics: output channels, key names, compliance wiring, Cursor/OpenCode plugins, project-local hooks, notify webhooks → [hooks-and-integration](learnings/hooks-and-integration.md)
- context-model-and-state — Context-dir resolution & on-disk state: single-source ContextDir, tombstones/logs/fs hygiene, managed-block guards, handover metadata, hub raft-lite → [context-model-and-state](learnings/context-model-and-state.md)
- text-markdown-serialization — Text/markdown/JSON hazards: line-sweep corruption, insert-helper tail drops, diacritic stripping, title-case brands, RFC3339 sort, key-dropping round-trips → [text-markdown-serialization](learnings/text-markdown-serialization.md)
- model-context-window — LLM model->context-window mapping: silent 200k fallback for new families, ordered prefix matching, doctor token_budget vs context_window → [model-context-window](learnings/model-context-window.md)
- git-and-signing — git CLI wrapping quirks: filter-branch leftover refs, hunk-level feature carving, GPG signing from non-TTY (pinentry) → [git-and-signing](learnings/git-and-signing.md)
- environment-and-platform — Cross-platform gotchas: macOS minimal PATH & /var symlink, Tauri rustc floor, GitNexus in-container pruning, host-pressure alerting → [environment-and-platform](learnings/environment-and-platform.md)
- skills-agents-and-tasks — Skill/agent workflow: skill lifecycle & shipping, agent context-loading/routing/behavior, task exit-criteria, ctx-dream design, refactor mechanics → [skills-agents-and-tasks](learnings/skills-agents-and-tasks.md)
- docs-and-templates — Docs/template/asset drift: tracked build output, magic-string discipline, contributor-PR reintroduction, docs/code divergence, redundant scripts → [docs-and-templates](learnings/docs-and-templates.md)
- editorial-and-product-signals — KB editorial & product signals: single topic-enumeration site, decision-recording, creator-confusion as doc-quality signal, editorial leverage, IDE-is-the-UI → [editorial-and-product-signals](learnings/editorial-and-product-signals.md)
