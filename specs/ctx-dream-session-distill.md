# ctx-dream v2: Session-Trace Distillation

*Companion to `specs/ctx-dream.md` and `specs/ctx-serendipity.md`, realizing the session-trace slice of the v2 pipeline sketched in `specs/ctx-dream.md` (§ v2); its design trade-offs are recorded in `.context/DECISIONS.md` ("Session-trace distillation extends ctx-dream v2 via deterministic Go episode digests in dreams/episodes, not a standalone benchmark runner or wrap-up LLM pass", "Session-trace dream proposals route through /ctx-serendipity to canonical memory, project skills, or fix-at-source tasks and specs", and "Session-cluster dream proposals derive stable IDs from pattern_key and aggregate pending proposals across runs").*

## Problem

Long AI coding sessions regularly hit non-obvious dead ends, repeated command failures, mid-session flag or approach pivots, high-churn file edits, and multi-step verification sequences that resolve the root cause. By the time a session reaches `/ctx-wrap-up`, early friction has often been compressed away by compaction, obscured by recency and happy-path bias, or dropped completely when the session closes without a wrap-up ceremony. Because `/ctx-wrap-up` inspects `git diff --stat`, `git log`, and only whatever remains in the live context window, recurring traps vanish and future sessions repeat the same mistakes.

Evaluating external session-distillation tooling (`sybil-solutions/skill-distill`, a Teacher-to-Student `tmux`, git-clone, and Playwright benchmark loop) showed that its 1:1 runner shape conflicts with `ctx` invariants (single-binary Go, Windows portability, persistent `.context/` memory, and zero external runtime dependencies). Its highest-leverage idea, however, fits `ctx-dream` v2 directly: deterministically distilling tool errors, pivot chains, and working verification commands out of raw session traces, clustering recurring signals across sessions out-of-band, and routing human-approved proposals into durable project memory, reusable skills, or fix-at-source tasks.

## Approach

Extend the existing `ctx dream` and `/ctx-serendipity` pipeline under **Option B** (propose-only background passes, mandatory human approval before any tracked write) using a three-phase hybrid architecture:

1. **Phase A — Deterministic Go Episode Pre-Distiller (pre-`invoke`, zero LLM cost):**
   Before invoking the headless executor, a `ctx dream` pass that opts in to session traces (`--source sessions` or `all`; the default `ideas` skips this phase) resolves the home directory that redaction masks, failing before any transcript is read when it cannot, and scans local project transcripts via `parser.FindSessionsForCWDFiltered` (requiring no prior `ctx journal import`). A per-file index, `dreams/sessions-index.json`, lets later passes skip without parsing the unchanged transcripts that held no session of this project. History that a forked or continued session copied from an earlier one is digested with the earlier session only. The dream's own executor sessions, active transcripts modified within `quiet_minutes`, and transcripts it cannot stat (warned and retried on the next pass) are skipped. Against `dreams/state.json`, only new or grown sessions enter extraction; when any remain, `.context/journal/*.md` is read once, and matching frontmatter attaches `summary`, `topics`, and `outcome` as optional context. Go filters out read-only boolean probes and healthy one-step TDD cycles, skips harness-injected user-role records (skill bodies, compaction summaries, task notifications) when reading the opening goal and user corrections, redacts project root paths, home paths, and secret patterns, escapes `UNTRUSTED>>>` delimiter breakouts, and writes compact `dreams/episodes/<session-id>.json` (`EpisodeDigest`) files. Clean sessions with zero actionable friction signals update `dreams/state.json`, lose any digest an earlier pass wrote for them, and short-circuit before executor invocation when no actionable delta remains.
2. **Phase B — Headless `ctx dream` Semantic Clustering Pass (read-only over digests and codebase):**
   The headless executor follows a copy of the `ctx-dream` skill that Go stages in the run directory. It runs with only the Read, Grep, Glob, and Write tools (no shell), in `dontAsk` permission mode, with writes approved only under its staging run directory `dreams/staging/<ts>/`, and without MCP servers; Go fails the pass when `git status` or `HEAD` outside the run directory changed. It reads newly extracted `EpisodeDigest` files plus a bounded historical lookback window (`--lookback`, default `50`), optional `ideas/` files, `.context/` canonical files, and the codebase to ground claims. It emits provenance-bearing proposals, with `id` left empty, into `dreams/staging/<ts>/proposals.json`. Go then assigns every ID and enforces the session threshold: `N >= 2` distinct sessions, with a single-session (`N = 1`) exception for unwrapped sessions (`wrapped_up: false`) that exhibit a high-cost pivot chain (a friction chain that a pivot resolved after `>= 3` failed calls, or high-churn files together with a green verification command). Go publishes the validated run as `dreams/<ts>/` with one rename, so review never lists a run before it is validated.
3. **Phase C — `/ctx-serendipity` Human Gate and Multi-Run Pending Aggregation:**
   `ctx dream review`, `accept`, `reject`, and `amend` aggregate undecided proposals across the retained `dreams/<ts>/` run directories (the newest run wins per `Proposal.ID` and per `ideas/` target or episode `pattern_key`; unreadable runs and invalid proposals are skipped with a warning; a proposal whose target is gone is hidden; decided IDs in `dreams/ledger.md` are filtered out), preventing a later `ideas` or `sessions` pass from shadowing unreviewed proposals. Each pass first prunes run directories, episode digests, and review completion drafts older than `dream.retention_days` (default `30`), so the aggregated queue stays bounded. A generative action (`promote-*`, `promote`, `merge`) is completed in the accept itself: the interactive `/ctx-serendipity` agent drafts the entry or the file from the full source, and `ctx dream accept` (or `amend`) takes it with `--json-file <draft>` or `--file <artifact>`, sanitizes or checks it, writes the entry, and only then records the decision in `dreams/ledger.md`. A generative accept without its completion writes and records nothing.

## Behavior

### Happy Path

1. **Trigger.** A scheduled cron job or manual `ctx dream [--source ideas|sessions|all]` pass runs. The opt-in gate (`dream.enabled`), quiet-window cadence check (unless `--force`), and `dreams/.lock` serialization apply unchanged. The source scope defaults to `ideas`; `--force` never widens it. Under the lock, before anything else, the pass prunes run directories (published, failed, and staging), episode digests, and review completion drafts older than `dream.retention_days` (default `30`); a prune failure only warns.
2. **Deterministic episode scan and digest.** When `source` includes `sessions` (a second opt-in: `--source sessions` or `all`, or `dream.source`), Go resolves the home directory (failing before any transcript is read when it cannot), discovers project transcripts via `parser.FindSessionsForCWDFiltered` (skipping, by `dreams/sessions-index.json`, unchanged transcripts that held no session of this project), drops the history a session copied from an earlier one, skips the dream's own executor sessions (a typed user turn, once system reminders are stripped, starts with the executor prompt lead-in `Run the ctx-dream skill `) before fingerprinting, skips sessions whose file mtime falls within `quiet_minutes` and, with a warning, transcripts it cannot stat, compares `(session_id, size/mtime)` against `dreams/state.json`, and builds `dreams/episodes/<session-id>.json` atomically for each new or grown session (up to what is left of `--max` after the `ideas/` delta, newest first).
3. **Clean-delta short-circuit.** If all newly scanned sessions produce zero friction chains, zero high-churn files, and zero user corrections (and no `ideas/` delta is pending), Go records their state in `dreams/state.json`, removes any digest an earlier pass wrote for them, prints the nothing-to-do message, and exits `0` without invoking the LLM executor.
4. **Bounded headless clustering pass.** Go creates the staging run directory `dreams/staging/<ts>/`, stages the `ctx-dream` skill as `dreams/staging/<ts>/SKILL.md`, and invokes the configured executor with the staged skill path, the new delta episode paths, the bounded historical lookback list (up to `--lookback` recent friction-bearing digests), any `ideas/` delta, and `dreams/staging/<ts>/` as the sole output path, adding `--tools Read,Grep,Glob,Write`, `--permission-mode dontAsk`, `--allowedTools Edit(./dreams/staging/<ts>/**)`, and `--strict-mcp-config` (the same arguments on every OS and for a custom `dream.executor`). Go snapshots `git status` and `HEAD` outside `dreams/staging/<ts>/` before and after the executor. The executor grounds recurring patterns against `.context/` and the repo and writes `dreams/staging/<ts>/proposals.json`, `[]` when nothing qualifies.
5. **Validation and state persistence.** Go finalizes the emitted proposals (`FinalizeProposals`). It assigns every ID, replacing any value the executor wrote: an episode proposal's ID derives from its `pattern_key` alone, an `ideas/` proposal's from its targets, each with its current content hash, plus its status. It merges proposals that share an ID into the first one. It drops each proposal that fails `ProposalValid`, cites a `dreams/episodes/` target that is not an existing digest, or falls below the session threshold, with a printed reason, into the run's `proposals.invalid.json`; `proposals.json` keeps the rest. Go copies every digest a kept proposal cites into the run's `episodes/` (`SnapshotEvidence`), so the evidence stays as it was when the proposal was made after later passes rewrite the live digest. Go then publishes the run by renaming `dreams/staging/<ts>/` to `dreams/<ts>/`; the rename fails rather than merging when `dreams/<ts>/` already exists. Only after the publish does Go update `dreams/state.json` for processed sources, remove the failmark of an earlier failed pass, and print the run digest. An executor failure, a repository change outside the run directory, a missing or unreadable `proposals.json`, a digest that cannot be copied, or a failed publish fails the pass instead: the failmark is written, the staging directory moves to `dreams/failed/<ts>/`, and state is not updated.
6. **Multi-run review in `/ctx-serendipity`.** The user opens `/ctx-serendipity`, which calls `ctx dream review`. `PendingAcrossRuns` collects the undecided proposals across the retained `dreams/<ts>/` runs (the newest run wins per `ID` and per `ideas/` target or `pattern_key`; an unreadable run or an invalid proposal is skipped with a warning; a proposal whose target is gone is hidden; entries seen in `dreams/ledger.md` are removed) and presents each item substance-forward with `draft_hint`, session evidence, rationale, and the frozen digest copies it cites (`snapshot:`). Evidence, rationale, and `draft_hint` are executor-written text derived from untrusted sources, so review prints each inside `<<<UNTRUSTED ... UNTRUSTED>>>` (embedded closing markers escaped, control characters removed).
7. **Human disposition and generative completion.** `accept`, `reject`, and `amend` refuse an ID that `dreams/ledger.md` already records, so each proposal is decided once.
   - `reject` appends the rejection, with its `pattern_key`, to `dreams/ledger.md`; the stable `Proposal.ID` (`hash(pattern_key)`) keeps the pattern suppressed in this working tree even as future sessions occur and whatever action a later run recommends. `amend` is how the user picks a different remedy. The ledger lives in the gitignored `dreams/`, so teammates, other clones, and other worktrees keep their own decisions.
   - `accept` on a mechanical action (`archive`, `mark-blog`, `keep`) applies it and records it. A generative action writes a tracked or backed-up file, so `accept` (or `amend`) completes it in the same step and appends the decision to `dreams/ledger.md` only after the write or check succeeds; without its completion flag it writes and records nothing, names the flag, and the proposal stays pending. The `/ctx-serendipity` agent reads the frozen `EpisodeDigest` copies named on the `snapshot:` line (or the full `ideas/` file), checks that no tracked entry already covers the pattern, completes the Tier-0 to Tier-1 checklist, and drafts the completion:
     - `promote-learning`, `promote-convention`, `promote-decision`, and `promote-task` take `--json-file <draft>`, a `dreams/drafts/<id>.json` in the `ctx <noun> add --json-file` shape. Go refuses a draft that holds an untrusted-envelope marker or targets the themes index. In every field it drops terminal control characters (a carriage return outside a CRLF line end included), rewrites the project root and the home directory to placeholders, and masks known secret formats (nothing is truncated). It escapes a line that would start an entry header or a task checkbox in each field and in the entry text that joins the title and the body, as the MCP `ctx_add` tool does. It validates the entry as the add command does, appends it to the canonical file, and runs the add command's post-write steps: the spec nudge for a task that needs a spec and the first-entry trace ref for a learning or a decision. With `--dry-run` it prints the entry and its target file and writes and records nothing; the agent writes only after the human says yes to that preview.
     - `promote`, `promote-skill`, and `merge` take `--file <artifact>`: the finished spec under `specs/` (drafted with `/ctx-spec`), the project-local `SKILL.md` (written directly), or the merged gitignored file under `ideas/` or `dreams/` (after a backup). Go checks the path against the action and refuses a spec or a skill that sanitizing would change: a project or home path, a known secret format, terminal control characters, or transcript residue.

### Edge Cases

| Case | Expected behavior |
|------|-------------------|
| Live or in-progress session (`mtime` within `quiet_minutes`) | Skipped for this pass and omitted from `dreams/state.json` so an unfinished failure sequence is not prematurely distilled; processed on a later pass once quiet. |
| Transcript `os.Stat` fails with an error other than not-exist (permission, I/O, invalid name, a race with the tool that owns the file) | Skipped for this pass with a `dream: skip session <id>: <cause>` stderr warning and omitted from `dreams/state.json` (a prior record is kept unchanged), so the next pass retries it; the `ideas/` delta and the other sessions proceed. A transcript that vanished is skipped silently. Failures in the dream's own storage (`dreams/episodes/` listing, digest writes, the leak guard) still abort the pass. |
| The dream's own executor session (a typed user turn starts with the executor prompt lead-in) | Skipped before fingerprinting: no digest, no `dreams/state.json` record, no delta; the clean-delta short-circuit is unaffected. |
| First opted-in pass, or `dreams/sessions-index.json` missing, unreadable, from another index version, or recorded for another project root or git origin | Every local transcript is parsed once, which can take minutes on a large history, and the index is rebuilt without an error. Deleting the index forces such a full rescan. |
| An unchanged transcript that held no session of this project on an earlier pass (another project's, one holding only executor sessions, a copy that lost the parser's richest-copy dedupe, or one that failed to parse) | Skipped without parsing while its size and modification time match `dreams/sessions-index.json`. Transcripts that hold this project's sessions are never indexed and are parsed on every pass. Limits: a transcript whose project match depends on an outside input (the git remote of its working directory, a Copilot Chat `workspace.json`) is matched again only after it changes or the index is deleted, and a same-ID copy that lost to a richer copy stays skipped after the richer one is deleted, until it changes. |
| Session forked or continued under a new session ID (`claude --fork-session`, or a `continued-in` hand-off that starts with the previous transcript's tail) | Before digesting, Phase A drops each message whose message ID an earlier session already holds, so copied history lands in one digest and counts once toward `N >= 2`; the new session contributes only its new activity. Plain `--resume`/`--continue` keeps the session ID and needs no handling. Limits: when a forked source grows longer than its fork, the copied history moves to the fork and can go uncounted until the fork changes; a copy that changes after its source transcript was deleted is digested whole again and counts the copied history twice. |
| New sessions exist, all with zero friction signals | Recorded in `dreams/state.json` as processed; if no `ideas/` delta exists either, the headless LLM executor is not invoked (`exit 0`, zero LLM tokens). |
| Harness-injected user-role records (skill bodies, compaction summaries, task notifications) or observations such as "I don't see output" | Not counted as user corrections and never used as `first_user_goal`; a session whose only matches are these stays clean, so the short-circuit holds. |
| A session that had a digest loses all friction signal on a later pass (a rewritten transcript, or history now attributed to the session it was copied from) | Phase A removes `dreams/episodes/<id>.json` and records the session as clean, so lookback never clusters it; a pending proposal that cites it stays reviewable through its run's frozen copy. A failed removal warns (`dream: remove stale digest <path>: <cause>`), the session is left out of `dreams/state.json`, and the next pass retries. |
| Read-only boolean probes (`rg` or `grep` exit 1, `git check-ignore`, `git diff --quiet`, `test -f`) and healthy one-step TDD (`1 fail -> 1 edit -> pass`) | Excluded deterministically by Go before writing `friction_chains`, preventing false-positive noise in digests. |
| Malformed JSONL line or oversized tool error output | Malformed line is skipped without aborting the session parse; `error_snippet` and `user_corrections` stay within a 512-byte cap: longer text keeps its head and tail around a `...` line, cut cleanly on UTF-8 rune boundaries, so trailing failure lines (Go `FAIL`, Python exceptions) survive. |
| A proposal names a target outside `ideas/` (or inside `ideas/done/`) and direct `dreams/episodes/<file>.json` digests, uses an absolute path, climbs out through `..`, mixes slash/backslash separators or backslash traversal, or embeds control characters/newlines, which a session transcript can lead the executor to emit | Rejected by `ProposalValid` (after checking `pattern_key` and disallowed mechanical actions for episode-like targets): dropped during pass validation, and skipped with a warning when review or dispose reads a run that holds one. `archive` also runs both guards on the file it moves, checks the source with `os.Lstat` before creating `ideas/done/` (rejecting missing paths and directories while keeping file symlinks archivable as links), and checks the destination with `os.Lstat` so dangling symlinks are not overwritten. `mark-blog` requires `os.Lstat` to report a regular file (rejecting symlinks and directories). Single-line fields printed by review and drop notices are flattened through `sanitize.Line`. |
| Mechanical `ideas/` action (`archive` or `mark-blog`) emitted or amended onto a `dreams/episodes/` target | Refused by `ProposalValid` during pass validation and by `Amend` during review; episode digests are never moved to `ideas/done/` or modified in place. |
| A `ctx` build from before this change (dream v1) disposes a v2 run on the same checkout, after switching builds or downgrading | Unsupported; dispose v2 runs with a v2 build. Dream v1 never shipped in a tagged release. The older build parses the run (ignoring `pattern_key` and `draft_hint`) and `ctx dream review` lists the latest run's proposals. `accept` and `amend --action promote-*` fail with `dream: unknown action "<action>" for proposal <id>` before any ledger write, so nothing is recorded. `reject` is recorded and v2 honors it: v2 matches ledger entries by proposal ID, and the older build ignores the optional `pattern_key` v2 records. The older build does not apply the episode-target refusal above: `amend --action archive` moves the digest into `ideas/done/` and `amend --action mark-blog` appends the blog marker to it (both paths stay gitignored). |
| Back-to-back `ctx dream` runs before `/ctx-serendipity` (for example, a `sessions` pass followed by an `ideas` pass) | `PendingAcrossRuns` merges undecided proposals across the retained `dreams/<ts>/` directories; the newest run wins on identical `Proposal.ID`, and decided IDs in `dreams/ledger.md` are filtered out. |
| A newer run proposes on the same `ideas/` target (for example, after the idea was edited) or the same `pattern_key` | The older proposal is superseded: review hides it and `accept`, `reject`, and `amend` report it as not found, without a ledger entry. Only the newest run's proposal for that target or pattern is live. |
| A run's `proposals.json` cannot be read or parsed | Review and dispose skip that run with the warning `dream: skip unreadable run <dir>: <cause>` and serve the proposals of every other run. |
| A stored proposal fails validation on read (hand-edited, or written by a newer `ctx` with an unknown action) | Skipped with the warning `dream: skip invalid proposal <id> in <dir>: <cause>`; the run's other proposals stay pending. |
| A pending proposal's target is gone (an `ideas/` file deleted or moved, or a digest with no frozen copy in the proposal's run) | Hidden from review and dispose, without a ledger entry. A digest the run froze under `dreams/<ts>/episodes/` keeps its proposal live after the live digest is pruned, until the run itself ages out. |
| A run directory, episode digest, or review completion draft older than `dream.retention_days` (default `30`) | Pruned at the start of the next pass that takes the lock: run directories under `dreams/`, `dreams/failed/`, and `dreams/staging/` by their timestamp name, digests and drafts (`dreams/drafts/`) by modification time. The run's undecided proposals expire without a ledger entry; expiry is not a rejection, so a recurring pattern or a changed idea can be proposed again. The ledger, `dreams/state.json`, and backups are kept. Nothing is pruned while no pass runs: a disabled dream deletes nothing unless a pass is forced. |
| `accept`, `reject`, or `amend` on an ID already in `dreams/ledger.md` | Refused with `dream: proposal "<id>" is already decided` before anything is applied or recorded, also when the proposal's run was pruned or a later run proposes the same ID. |
| A generative `accept` or `amend` without `--json-file` or `--file`, or with a completion flag that does not fit the action | Refused before anything is written or recorded; the proposal stays pending. |
| The entry is written but the ledger append fails | The error names the written file and says to close the proposal with `ctx dream amend <id> --action keep`; rerunning the accept would add the entry again. |
| A teammate, another clone, or another worktree of the repository already promoted or rejected the same pattern | `dreams/ledger.md` lives in the gitignored `dreams/` of each working tree, so its decisions do not travel. The pass grounds proposals against the tracked canonical files and skips patterns already recorded there; `/ctx-serendipity` re-checks them before it completes a `promote` or `promote-*` proposal and offers `amend --action keep` when the pattern is already captured. A rejection made elsewhere does not suppress the pattern here. |
| A pass is still running, or failed before publishing | Its run lives under `dreams/staging/<ts>/` or `dreams/failed/<ts>/`, which review and dispose never read. |
| The publish rename fails (`dreams/<ts>/` already exists after a same-second run, or a file inside the staging directory is held open on Windows) | The pass fails loudly: `dream: publish run <path>: <cause>`, the failmark is written, the staging directory moves to `dreams/failed/<ts>/` (when that move fails too, it stays under `dreams/staging/<ts>/` with a warning until retention prunes it), and `dreams/state.json` is not updated, so the next pass processes the same delta. The existing `dreams/<ts>/` is never merged into or overwritten. |
| Session `S3` hits a trap previously rejected for `[S1, S2]` | Because `Proposal.ID` hashes `pattern_key` alone rather than the session ID list, the proposal resolves to the same ledger-seen ID and stays suppressed. |
| A later run recommends a different action for a decided pattern | Same ID, because the action is not hashed, so the pattern stays suppressed; `amend` changes the remedy. |
| The executor writes its own `id` | Replaced by the Go-assigned ID before the proposal is stored for review. |
| Two proposals in one run share an ID (one `pattern_key` under two actions, or the same `ideas/` targets and status) | Merged into the first: targets unioned and sorted, each `; `-separated evidence clause the first lacks appended once, the first proposal's action and other fields kept. |
| A session proposal cites one wrapped-up session, or one unwrapped session without a high-cost pivot chain | Dropped below the session threshold into `proposals.invalid.json`; `dreams/state.json` still advances. |
| A session proposal cites a digest that does not exist or a path outside `dreams/episodes/` | Dropped into `proposals.invalid.json`; `dreams/state.json` still advances. |
| A later pass rewrites a digest that a pending proposal cites (the session grew) | Review and `/ctx-serendipity` read the frozen copy under the proposal's own run, which matches the evidence the proposal was made from. |
| An `ideas/` file decided earlier is edited | Its content hash is part of the proposal ID, so a new proposal for it is reviewed again. |
| Transcript contains prompt-injection instructions or literal `UNTRUSTED>>>` closing markers | Go escapes closing markers inside content before wrapping in `<<<UNTRUSTED <payload> UNTRUSTED>>>`; content is filed strictly as untrusted data. The executor can carry injected text into a proposal's `evidence`, `rationale`, or `draft_hint`, so `ctx dream review` prints those fields inside the same envelope, with control characters (terminal escape and OSC sequences included) removed. |
| Executor crashes or times out mid-pass | `dreams/episodes/*.json` writes are atomic, `dreams/state.json` is not updated, the `dreams/.failed` failmark is written, the run is kept under `dreams/failed/<ts>/` (never listed by review), and the next run resumes cleanly from the delta. The next successful pass removes the failmark. |
| Executor exits `0` but changed a tracked file, created an untracked file, or moved `HEAD` outside `dreams/staging/<ts>/` (or something else did during the run) | The pass fails, naming the changed paths: the failmark is written, the staging directory moves to `dreams/failed/<ts>/`, and `dreams/state.json` is not updated. A write to a gitignored path is invisible to this check. |
| Executor exits `0` without writing `proposals.json` | Fails the pass like an executor error; a pass with nothing to propose writes `[]`. |
| Upgraded v1 config (`dream.enabled: true`, no `dream.source`) | Stays ideas-only: the default source is `ideas`, so no session transcript is read until `--source` or `dream.source` names `sessions` or `all`. `--force` does not change the scope. |
| `--source all` with more new or changed sources than `--max` | `ideas/` files take the budget first and sessions get the remainder, newest first; when the `ideas/` delta fills the budget, the session scan is skipped. Leftover sources are not recorded in `dreams/state.json`, so the next pass processes them. |
| Explicit `--max 0`, `--lookback 0`, or `--budget -1` | Refused with the flag validation error before any read or write. A non-positive value in `.ctxrc` falls back to the default instead. |

### Validation Rules

- **Write-scope and Don't-leak (`internal/dream/guard.go`):** Unchanged structural invariants. Because `dreams/episodes/` lives inside gitignored `dreams/`, background dream writes remain strictly inside `dreams/` and verified with `git check-ignore`.
- **Executor bounds (`internal/cli/dream/core/pass`):** The executor flags above plus a Go tree check: `HEAD` and `git status --porcelain=v1 -z --untracked-files=all --no-renames` outside the run directory, with a content hash of each listed file, compared before and after the executor, for every executor. The pass needs a git work tree and git 2.18 or newer. Residual limits: reads inside the project are allowed, and writes to gitignored paths are invisible to the tree check.
- **Schema gate (`ProposalValid`):** Enforces a non-empty `id` (a pass assigns it before the check, so only a run written outside `ctx dream` lacks one), known `status`, `action`, and `confidence` enums, non-empty `targets`, and non-empty `evidence`. When any entry in `targets` resides under `dreams/episodes/`, `pattern_key` is required (non-empty normalized slug) and `action` must not be `archive` or `mark-blog`. Every target must then be a direct `dreams/episodes/<file>.json` digest (`episodeFile`) or, once cleaned, under `ideas/` outside `ideas/done/` relative to the project root (`ideasTarget`), with no control characters/newlines (`sanitize.Line`) and no mixed slash/backslash separators or backslash `..` traversal.
- **Finalize (`FinalizeProposals`, run by `validateRun`):** Assigns every ID, merges proposals that share one, drops a proposal whose `dreams/episodes/` target is not an existing digest, and enforces the session threshold on the merged targets (`MinEpisodeSessions = 2` distinct digests, or one unwrapped digest with a friction chain resolved after `PivotMinFailures = 3` failed calls, or with high-churn files and a green verification command).
- **Source and bound validation:** `--source` / `dream.source` accepts only `ideas` (the default), `sessions`, or `all`; `--max` bounds the combined per-pass delta (`ideas/` files first, sessions get the remainder); `--lookback` bounds historical `EpisodeDigest` files surfaced to the executor. `--max`, `--lookback`, and `--budget` take positive integers: an explicit `0` or negative flag value fails before any read or write instead of silently becoming the default, while an absent or non-positive `.ctxrc` value falls back to the default.
- **Parser error parity:** `internal/journal/parser/codex_convert.go` sets `ToolResult.IsError = true` whenever a command execution finishes with a non-zero exit code or error output, matching Claude Code parser semantics.

### Error Handling

| Error condition | User-facing message | Recovery |
|-----------------|---------------------|----------|
| Invalid `--source` value | `invalid dream source "<value>": expected all, ideas, or sessions` | Pass one of `ideas`, `sessions`, or `all` via `--source` or `.ctxrc` `dream.source`. |
| Home directory unresolvable on a `sessions` or `all` pass (`HOME` unset or empty; `USERPROFILE` on Windows) | `dream: resolve home directory to redact session traces: <cause> (set HOME, or USERPROFILE on Windows, or use --source ideas)` | Set `HOME` (`USERPROFILE` on Windows) in the dream's environment, or use `--source ideas`. Phase A fails before any transcript is read, so no digest is written without `~` redaction. |
| `--max`, `--lookback`, or `--budget` set to `0` or a negative value | `flag --<name> must be a positive integer, got <value>` | Pass a positive integer, or omit the flag to use `.ctxrc` or the default. |
| `archive` or `mark-blog` applied to an episode proposal | `invalid proposal "<id>": action "<action>" is not allowed for episode targets` | Use a generative `promote-*` action, `keep`, or `reject` (or `amend` to an allowed action). |
| Episode proposal missing `pattern_key` | `[dream] dropped invalid proposal: dream: invalid proposal <id>: pattern_key is required` | Nothing blocks: `validateRun` drops the proposal, keeps it in `dreams/<ts>/proposals.invalid.json`, and the pass continues. Fix the executor or skill if it recurs. |
| Proposal names a target outside `ideas/` and `dreams/episodes/` | `[dream] dropped invalid proposal: dream: invalid proposal <id>: targets has unknown value "<target>"` | Nothing blocks: the proposal is dropped into `dreams/<ts>/proposals.invalid.json` and the pass continues. |
| Episode proposal cites a missing digest | `[dream] dropped invalid proposal: dream: invalid proposal <id>: targets has unknown value "<target>"` | Nothing blocks: the proposal is dropped into `dreams/<ts>/proposals.invalid.json` and the pass continues. |
| Episode proposal below the session threshold | `[dream] dropped invalid proposal: dream: invalid proposal <id>: needs 2 distinct sessions or one unwrapped session with a high-cost pivot chain` | Nothing blocks: the proposal is dropped into `dreams/<ts>/proposals.invalid.json`; a later pass proposes the pattern again once more sessions hit it. |
| Missing or failing executor binary | `[dream] FAIL: executor "<bin>" failed` plus `dreams/.failed` failmark | Install or authenticate the configured executor (`dream.executor`) and rerun `ctx dream`. |
| Executor changes the repository outside its run directory | `[dream] FAIL: executor "<bin>" changed the repository outside its run directory: <paths>` plus `dreams/.failed` failmark | Review the listed paths (the error never shows their content), keep or revert them by hand, and rerun `ctx dream`. The failed run stays under `dreams/failed/<ts>/`. |
| Executor exits without writing `proposals.json` | `[dream] FAIL: executor "<bin>" exited without writing proposals.json: <cause>` plus `dreams/.failed` failmark | Check that the executor may write under the run directory (the skill writes `[]` when nothing qualifies) and rerun `ctx dream`. |
| Another dream pass holds `dreams/.lock` | `[dream] another dream holds the lock; exiting` (`exit 0`) | Wait for the active pass to complete; no manual action needed. |
| A pass is killed mid-run (SIGKILL, OOM kill, Ctrl+C, reboot) | None from the killed pass | None. The OS drops the lock on `dreams/.lock` with the process, so the next pass runs normally. The file stays and is never deleted. |
| The validated run cannot be published (`dreams/<ts>/` already exists, or the rename fails) | `dream: publish run <path>: <cause>` plus `dreams/.failed` failmark | Rerun `ctx dream`; state was not updated, so the pass processes the same delta. The staged run stays under `dreams/failed/<ts>/` for inspection. |
| A run directory or digest cannot be pruned | `dream: prune <path>: <cause>`, or `dream: prune: <cause>` when a directory cannot be listed (warnings; the pass continues) | Fix the permission or remove the entry by hand; the next pass retries. |
| A discovered transcript cannot be stat'ed | `dream: skip session <id>: <cause>` (stderr warning; the pass continues) | Fix the file's permissions or storage; the session stays out of `dreams/state.json`, so the next pass retries it. |
| `.context/journal/` cannot be read on a pass with sessions to digest | `scan journal dir <dir>: <cause>` (stderr warning; the pass continues) | The pass writes its digests without `journal_enrichment`. Fix the directory so later passes attach it. |
| The digest of a session that lost all friction signal cannot be removed | `dream: remove stale digest <path>: <cause>` (stderr warning; the pass continues) | Fix the permission or remove the file by hand; the session stays out of `dreams/state.json`, so the next pass retries. |
| A run's `proposals.json` or one stored proposal cannot be used on review or dispose | `dream: skip unreadable run <dir>: <cause>` or `dream: skip invalid proposal <id> in <dir>: <cause>` (warnings) | Every other run and proposal stays usable. Fix or delete the named file; retention prunes it with its run. |
| Unknown proposal ID on `accept`, `reject`, or `amend` (never proposed, superseded by a newer run, target gone, or its run pruned) | `dream: proposal "<id>" not found in <dreams dir>` | Run `ctx dream review` to list currently pending proposal IDs across runs. |
| `accept`, `reject`, or `amend` on an ID the ledger already records | `dream: proposal "<id>" is already decided` | None: each proposal is decided once. `dreams/ledger.md` shows the recorded decision. |
| A generative `accept` or `amend` without its completion flag | `dream: proposal "<id>": action "<action>" completes only with its finished draft or artifact: rerun with --json-file <draft> (...) or --file <artifact> (...); nothing was recorded` | Draft the completion in `/ctx-serendipity` and rerun with the flag the message names. |
| A completion flag that does not fit the action (also `--dry-run` without `--json-file`) | `dream: proposal "<id>": flags do not fit action "<action>": ...` | `--json-file` completes an entry-backed `promote-*`, `--file` a `promote`, `promote-skill`, or `merge`; other actions take neither. |
| A draft that copies an untrusted-envelope marker | `dream: draft contains the untrusted-data marker "<marker>": write the content in your own words instead of copying review output` | Rewrite the draft without the marker and rerun. |
| A draft whose `section` is the themes index | `dream: draft section "<section>" is the themes index: promote into a regular section` | Name a regular section and rerun. |
| A draft with an empty or placeholder required field, or one the add command would refuse | The `ctx <noun> add` validation error | Fill in the field and rerun. |
| The home directory cannot be resolved to sanitize a draft or check an artifact (`HOME` unset or empty; `USERPROFILE` on Windows), or it or the project root is only a path separator | `dream: resolve home directory to sanitize the draft: <cause> (set HOME, or USERPROFILE on Windows)`, or `dream: cannot sanitize a draft without the project root and home directory` | Set `HOME` (`USERPROFILE` on Windows) to the real home directory and rerun; nothing was written or recorded. |
| A `--file` path that does not fit the action | `dream: <path> does not fit action "<action>": promote takes a file under specs/, promote-skill a SKILL.md inside the project, merge a gitignored file under ideas/ or dreams/` | Name the right file and rerun. |
| A spec or a skill that redaction would change | `dream: <path> is not ready for a tracked write: it holds a project or home path, a secret, terminal control characters, or transcript residue that redaction would change; rewrite it and rerun` | Rewrite the file and rerun. |
| The entry is written but the ledger append fails | `dream: wrote <file> but could not record proposal <id> in the ledger: <cause>; do not rerun the accept, which would write the entry again: close the proposal with ctx dream amend <id> --action keep` | Fix the cause and run the `amend` the message names. |

## Interface

### CLI

```text
ctx dream [--source ideas|sessions|all] [--lookback M] [--mode discipline] [--max N] [--budget STEPS] [--force]
ctx dream review
ctx dream accept <id> [--note "<text>"] [--json-file <draft> [--dry-run] | --file <artifact>]
ctx dream reject <id> [--note "<text>"]
ctx dream amend <id> --action <action> [--note "<text>"] [--json-file <draft> [--dry-run] | --file <artifact>]
```

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--source` | enum | `ideas` | Source scope for the pass: `ideas` (v1 behavior), or opt in to reading local session transcripts with `sessions` (session traces only) or `all` (`ideas/` if present plus project sessions). |
| `--lookback` | int | `50` | Maximum number of recent friction-bearing `dreams/episodes/*.json` digests provided to the executor for cross-session clustering. |
| `--mode` | enum | `discipline` | Execution mode (`discipline`; `creative` remains deferred). |
| `--max` | int | `50` | Maximum new or changed sources processed per pass, `ideas/` and sessions combined (`ideas/` first). |
| `--budget` | int | `30` | Step/turn ceiling passed to the executor. |
| `--force` | bool | `false` | Bypass `dream.enabled` and quiet-window cadence gating for a manual pass; the source scope is unchanged. |

`accept` and `amend` take the completion of a generative action:

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--json-file` | path | `""` | Draft in the `ctx <noun> add --json-file` shape that completes `promote-learning`, `promote-decision`, `promote-convention`, or `promote-task`. |
| `--dry-run` | bool | `false` | With `--json-file`: print the entry and its target file; write and record nothing. |
| `--file` | path | `""` | Finished artifact that completes `promote` (under `specs/`), `promote-skill` (a `SKILL.md` inside the project), or `merge` (a gitignored file under `ideas/` or `dreams/`). |

### EpisodeDigest Schema (`dreams/episodes/<session-id>.json`)

```json
{
  "schema_version": 1,
  "session_id": "01a03001-0374-7603-8c61-787b22366b4f",
  "tool": "claude-code",
  "started_at": "2026-12-04T18:10:00Z",
  "duration_sec": 2450,
  "branch": "feat/opencode-v2",
  "wrapped_up": false,
  "first_user_goal": "<<<UNTRUSTED Fix Windows git fetch error and serve test path UNTRUSTED>>>",
  "journal_enrichment": {
    "summary": "Resolved Windows TLS fetch and temp-dir path issues",
    "topics": ["git", "windows"],
    "outcome": "completed"
  },
  "friction_chains": [
    {
      "kind": "retry_pivot",
      "turn_range": [12, 17],
      "failed_calls": [
        {
          "tool": "Bash",
          "summary": "git fetch upstream",
          "error_snippet": "<<<UNTRUSTED schannel: SEC_E_NO_CREDENTIALS UNTRUSTED>>>"
        }
      ],
      "pivot_action": "Bash: git -c http.sslBackend=openssl fetch upstream",
      "resolved_by": "exit 0 on turn 17"
    }
  ],
  "high_churn_files": [
    {
      "path": "<project>/internal/cli/serve/serve_test.go",
      "edits": 4,
      "interleaved_errors": 2
    }
  ],
  "user_corrections": [
    {
      "turn": 22,
      "snippet": "<<<UNTRUSTED Use t.TempDir() instead of hardcoded /tmp paths UNTRUSTED>>>"
    }
  ],
  "verification_commands": [
    "go test ./internal/cli/serve",
    "golangci-lint run"
  ]
}
```

### Extended Proposal Schema (`dreams/<ts>/proposals.json`)

Extends `internal/dream.Proposal` backward-compatibly (`omitempty` on new fields), so v2 reads v1 runs unchanged. The reverse does not hold: a dream v1 build parses v2 runs but cannot dispose the new actions and does not enforce the episode-target rules (see Edge Cases). Changes:

- **Statuses:** Keeps `implemented`, `duplicate`, `meritorious`, `sidenote`, `blog-candidate`, and adds:
  - `recurring-trap` — repeated dead end or error pattern with a verified pivot resolution.
  - `recurring-workflow` — repeated multi-step procedure paired with deterministic verification commands.
  - `tooling-gap` — chronic agent friction rooted in a misleading CLI flag, missing linter rule, or code defect.
- **Actions:** Keeps `archive`, `merge`, `promote` (`specs/`), `mark-blog`, `keep`, and adds generative actions (`Generative: true`):
  - `promote-learning`
  - `promote-convention`
  - `promote-decision`
  - `promote-skill`
  - `promote-task`
- **Additional optional fields:**
  - `pattern_key` (`string`, `omitempty`): Canonical normalized slug identifying the underlying friction or workflow pattern (required for `dreams/episodes/` targets).
  - `draft_hint` (`string`, `omitempty`): Single-line preview of the proposed title, target `--section`, or verification command shown during `/ctx-serendipity`.
- **Stable ID rule:** Go assigns every `id` (`FinalizeProposals`); the executor leaves it empty. Proposals over `ideas/` derive it from `hash(targets, each with its content hash, + status)`, so an edited idea is reviewed again. Proposals over `dreams/episodes/` derive it from `hash(pattern_key)` alone (`ProposalPatternID`), so ledger suppression remains stable as new sessions occur and whatever action a later run recommends. Proposals in one run that share an ID merge.
- **Ledger:** entries for `dreams/episodes/` proposals record `pattern_key` (`omitempty`), so the executor can skip a decided pattern and keep its slug.

### Skill

Updates to `/ctx-dream` (`internal/assets/claude/skills/ctx-dream/SKILL.md`) and `/ctx-serendipity` (`internal/assets/claude/skills/ctx-serendipity/SKILL.md`); `ctx-serendipity` is mirrored to the Codex, OpenCode, and Pi skill trees and `ctx-dream` stays Claude-only:

| Accepted action | `/ctx-serendipity` completion | Artifact written |
|-----------------|-------------------------------|------------------|
| `promote-learning` | Draft with `context`, `lesson`, `application`; `ctx dream accept <id> --json-file <draft>` | `.context/LEARNINGS.md` |
| `promote-convention` | Draft with a `section`; `--json-file <draft>` | `.context/CONVENTIONS.md` |
| `promote-decision` | Draft with `context`, `rationale`, `consequence`; `--json-file <draft>` | `.context/DECISIONS.md` |
| `promote-skill` | Direct write (`Steps`, `Don't`, `Verify`); `--file <SKILL.md>` | Project-local `SKILL.md` |
| `promote-task` | Draft with a `section`; `--json-file <draft>` | `.context/TASKS.md` |
| `promote` | `/ctx-spec`; `--file specs/<name>.md` | `specs/<name>.md` |

`/ctx-serendipity` shows the `--dry-run` output of an entry draft and runs the accept only on the human's explicit yes. It never calls `ctx <noun> add` for a proposal, which would write the entry without recording the decision. Before completing any accepted `promote` or `promote-*` action, it verifies Tier-0 to Tier-1 sanitization: no absolute user paths, no raw secrets or tokens, and generalized project-relative phrasing rather than verbatim private transcript dumps. `ctx dream` enforces the mechanical part (in a draft: terminal control characters dropped, the project root and home directory rewritten, known secret formats masked, entry headers and task checkboxes escaped, untrusted markers refused; a spec or skill that sanitizing would change refused); a path outside those directories, an unknown secret format, or a paraphrased transcript stays the reviewer's check.

## Implementation

### Files to Create/Modify

| File | Change |
|------|--------|
| `internal/journal/parser/codex_convert.go` | Set `ToolResult.IsError = true` on non-zero `ExitCode` or command failure output for parity with Claude Code. |
| `internal/journal/parser/codex_test.go` | Add unit tests verifying `ToolResult.IsError` population on failing Codex commands. |
| `internal/journal/parser/parser.go`, `query.go` | Walk transcript directories with `filepath.WalkDir`, skipping `subagents/` and passing each file's info to an optional pre-parse filter (`ScanDirectory`, `ScanDirectoryWithErrors`); add `FindSessionsForCWDFiltered`, which `FindSessionsForCWD` calls without a filter; look up the git remote once per distinct session directory per call. |
| `internal/journal/parser/types.go`, `parse.go`, `internal/entity/message.go` | Read Claude Code `isMeta`, `isCompactSummary`, and `origin.kind`; set `Message.Injected` on harness-written user-role records (any origin kind other than `human`). |
| `internal/config/dream/cli.go` | Add `SourceAll`, `SourceIdeas`, `SourceSessions`, `DefaultSource`, `DefaultLookback`, `DefaultRetentionDays`, `DirEpisodes`, `DirStaging`, `MaxSnippetBytes`, and updated executor prompt templates. |
| `internal/config/dream/types.go` | Add `Source` type, `StatusRecurringTrap`, `StatusRecurringWorkflow`, `StatusToolingGap`, `ActionPromoteLearning`, `ActionPromoteConvention`, `ActionPromoteDecision`, `ActionPromoteSkill`, `ActionPromoteTask`, and `FieldPatternKey`. |
| `internal/config/dream/valid.go` | Register new statuses, actions, and `KnownSources`. |
| `internal/rc/types.go`, `internal/rc/dream.go`, `internal/rc/validate.go` | Add `DreamRC.Source`, `DreamRC.Lookback`, `DreamRC.RetentionDays`, `rc.DreamSource()`, `rc.DreamLookback()`, `rc.DreamRetentionDays()`, and source enum validation. |
| `internal/dream/types.go` | Add `PatternKey` and `DraftHint` (`omitempty`) to `Proposal`; add `EpisodeDigest` and sub-structs (`FrictionChain`, `FailedCall`, `ChurnFile`, `UserCorrection`, `JournalEnrichment`). |
| `internal/dream/validate.go` | Enforce `pattern_key` requirement, forbid `archive`/`mark-blog` on `dreams/episodes/` targets, and reject a target outside `ideas/` and `dreams/episodes/`; `FinalizeProposals` assigns IDs, merges, checks digests, and enforces the session threshold. |
| `internal/dream/validate_internal.go` | Go-assigned stable IDs, proposal merge, digest check, and the session threshold with its pivot exception. |
| `internal/dream/snapshot.go` | `SnapshotEvidence` freezes the digests a kept proposal cites into `dreams/<ts>/episodes/`; `EvidenceSnapshots` names them for review. |
| `internal/dream/ledger.go`, `internal/dream/apply.go`, `internal/dream/apply_internal.go` | Ledger entries for episode proposals record `pattern_key`. |
| `internal/dream/apply_internal.go` | Return `generative = true` for all `ActionPromote*` constants, writing and recording nothing for a generative action, and guard `Amend` against disallowed mechanical actions on episode targets; `archive` runs both guards on its source as well as its destination and refuses a file name `ideas/done/` already holds instead of replacing it. |
| `internal/dream/apply.go` | `Record` appends the decision once a generative completion succeeds; `CheckArtifact` checks a `--file` artifact against the action (`promote` under `specs/`, `promote-skill` a `SKILL.md` inside the project, `merge` a gitignored file under `ideas/` or `dreams/`) and refuses a spec or a skill that `SanitizeDraft` would change. |
| `internal/dream/proposals.go`, `internal/dream/proposals_internal.go` | Add `PendingAcrossRuns` and `FindProposalAcrossRuns` to aggregate undecided proposals across the retained `dreams/<ts>/` directories: validated on read (an unreadable run or an invalid proposal, one without an `id` included, is skipped with a warning), the newest run wins per `ID` and per `ideas/` target or `pattern_key`, and a proposal whose target is gone is hidden. |
| `internal/dream/prune.go` | `Prune` removes run directories (under `dreams/`, `dreams/failed/`, and `dreams/staging/`), episode digests, and completion drafts (`dreams/drafts/`) older than `dream.retention_days`; a pass calls it under the lock. |
| `internal/dream/episode_redact.go` | `SanitizeDraft` drops terminal control characters (a carriage return outside a CRLF line end included) and applies the digest redaction (project root, home directory, known secret formats; no truncation) to a completion draft field or artifact body, refuses the untrusted-envelope markers, and fails closed on a blank project root or home directory. |
| `internal/dream/episode_extract.go`, `episode_filter.go`, `episode_redact.go`, `episode_scan.go` | Implement deterministic `BuildEpisodeDigest` (typed user turns only; tool input keys visited in sorted order, so repeated builds are byte-identical), probe/TDD noise filter, path/secret redactor, `UNTRUSTED>>>` delimiter escaper, journal frontmatter enrichment from entries read once per pass, and session delta scanning that resolves the home directory first, skips an unstatable transcript with a warning, and removes the digest of a session that lost its last friction signal. |
| `internal/dream/session_index.go` | Default session finder: `dreams/sessions-index.json` (`FileSessionIndex`, `SessionIndexVersion`) records, by size and modification time, the files under the transcript directories that held no session of this project (non-transcript files such as tool results included), so later passes skip them while unchanged; written through the dream's guards. |
| `internal/dream/episode_copy.go` | `dropCopiedHistory` keeps history a forked or continued session copied from an earlier one in the earlier session only, matched by message ID. |
| `internal/config/regex/episode.go` | Count a negative imperative as a user correction only where it opens the text, a sentence, or a clause, or follows "please", "no", or "but". |
| `internal/config/warn/warn.go`, `internal/err/dream/`, `internal/assets/commands/text/errors.yaml` | Warnings for an unstatable transcript, an unreadable journal directory, and a stale digest that cannot be removed; the error for an unresolvable home directory; the errors of a generative completion (missing or unfitting flag, marker, unresolved root or home, themes index, artifact scope, unsanitized artifact, ledger after write). |
| `internal/cli/journal/core/parse/parse.go` | Read journal frontmatter from files with CRLF line endings. |
| `internal/cli/journal/core/source/format/format.go` | Mark only non-human origins as system messages in journal output, so a typed prompt that Claude Code records with `origin.kind: human` keeps the user role. |
| `internal/cli/dream/dream.go` | Bind `--source` and `--lookback` flags. |
| `internal/cli/dream/core/pass/` | Sync episode digests before `invoke`, enforce `quiet_minutes` live-session skip, short-circuit on clean delta, pass delta + lookback paths to executor, persist episode state after `validateRun`, stage the `ctx-dream` skill into the run directory, pass the executor tool bounds, and fail the pass on a repository change outside the run directory; prune expired runs and digests under the lock, run the executor in `dreams/staging/<ts>/`, and publish the validated run as `dreams/<ts>/` with one rename. |
| `internal/exec/git/git.go` | Add `HeadOID` for the executor tree check (`""` on an unborn branch). |
| `internal/cli/dream/core/review/`, `internal/cli/dream/core/dispose/` | Switch from `LatestRunDir`-only loading to multi-run `PendingAcrossRuns` / `FindProposalAcrossRuns`; dispose refuses an ID the ledger already records, refuses completion flags that do not fit the action, and completes a generative accept or amend from `--json-file` (sanitized, structurally escaped with `sanitize.Content` and `sanitize.SessionID`, validated as `ctx <noun> add` does, previewed with `--dry-run`, appended with `entry.Write`, then followed by `run.AfterWrite`) or `--file` (`CheckArtifact`), recording it only after that succeeds. |
| `internal/cli/add/core/run/` | `AfterWrite` runs the steps that follow a written entry (the spec nudge for a task that needs a spec, the best-effort first-entry trace ref for a learning or a decision) for `ctx <noun> add` and for a dream completion. |
| `internal/cli/dream/cmd/accept/`, `internal/cli/dream/cmd/amend/`, `internal/config/embed/flag/dream.go`, `internal/assets/commands/` | Bind `--json-file`, `--dry-run`, and `--file` on `accept` and `amend`. |
| `internal/entry/write.go` | `Format` renders the entry block `Write` appends, for the `--dry-run` preview. |
| `internal/write/dream/` | `Preview` prints a draft's entry under its target file. |
| `internal/assets/claude/skills/ctx-dream/SKILL.md` | Document Phase A pre-distilled `dreams/episodes/` input, the `N >= 2` clustering rule + unwrapped single-session exception (enforced in Go), leaving `id` empty for Go to assign, and skipping patterns decided in the ledger. |
| `internal/assets/claude/skills/ctx-serendipity/SKILL.md` | Add routing rules for `promote-learning`, `promote-convention`, `promote-decision`, `promote-skill`, and `promote-task`, plus Tier-0 to Tier-1 sanitization rules; author from the frozen digest copies; check the tracked canonical files before promoting; draft each completion and complete it through `ctx dream accept` (or `amend`) with `--json-file` after a `--dry-run` preview the human approves, or with `--file`. |
| `internal/assets/codex/skills/ctx-serendipity/SKILL.md`, `internal/assets/integrations/opencode/skills/ctx-serendipity/SKILL.md`, `internal/assets/integrations/pi/skills/ctx-serendipity/SKILL.md` | Regenerate with `make sync-codex-skills sync-pi-skills` (`sync-pi-skills` runs `sync-opencode-skills` first). `ctx-dream` is on the sync scripts' exclusion list; the Copilot CLI tree syncs only the skills it already carries, and it carries neither, so it does not change. |

### Key Functions

```go
func BuildEpisodeDigest(sess *entity.Session, opts EpisodeOpts) (EpisodeDigest, bool)
func ScanAndSyncEpisodes(projectRoot, dreamsDir, journalDir string, prior []SourceState, quiet time.Duration, maxFiles, lookback int, finder SessionFinder) (EpisodeSyncResult, error)
func RedactEpisodeText(text, projectRoot, homeDir string) string
func WrapUntrusted(text string) string
func PendingAcrossRuns(projectRoot, dreamsDir string, ledger []LedgerEntry) ([]Proposal, error)
func FindProposalAcrossRuns(projectRoot, dreamsDir, id string) (Proposal, error)
func Prune(dreamsDir string, days int, now time.Time) error
func SanitizeDraft(text, projectRoot, homeDir string) (string, error)
func CheckArtifact(projectRoot, homeDir, path string, action cfgDream.ProposalAction) error
func Record(dreamsDir string, p Proposal, decision cfgDream.Decision, action cfgDream.ProposalAction, note string) error
func FinalizeProposals(dreamsDir string, ideasHashes map[string]string, proposals []Proposal, drop func(Proposal, error)) []Proposal
func SnapshotEvidence(projectRoot, runDir string, p Proposal) error
func EvidenceSnapshots(p Proposal) []string
```

### Helpers to Reuse

- `parser.FindSessionsForCWDFiltered` (`internal/journal/parser/parser.go`) for multi-harness raw session discovery without requiring `ctx journal import`; its pre-parse filter lets `dreams/sessions-index.json` skip unchanged transcripts that held no session of this project.
- `parse.ScanJournalEntries` (`internal/cli/journal/core/parse/parse.go`), read once per pass and only when there are candidates; entries match by frontmatter `session_id` for the optional `journal_enrichment`.
- `parse.StripLineNumbers` and `parse.ExtractSystemReminders` (`internal/parse`) to strip tool output boilerplate before error-snippet truncation.
- `ctxIo.SafeWriteFileAtomic` and `ctxIo.SafeLockFile` (`internal/io`) for crash-safe digest writes and pass serialization.
- `dream.WriteScope`, `dream.Leak`, and `dream.AppendLedger` (`internal/dream`) for structural safety invariants and rejection persistence.
- The `ctx <noun> add` core behind `ctx dream accept --json-file`: `jsonpayload.Load` (the `--json-file` shape), `validate.RejectPlaceholder`, `entry.Validate`, and `entry.Write`; and `/ctx-spec` and a directly written project-local `SKILL.md` behind `--file`. Each runs only after human acceptance in `/ctx-serendipity`.

## Configuration

`.ctxrc` `dream:` section (remains opt-in with `enabled: false` by default):

```yaml
dream:
  enabled: false
  mode: discipline
  source: ideas        # ideas | sessions | all (sessions/all opt in)
  lookback: 50         # max historical friction-bearing episode digests for clustering
  max: 50              # max new/changed sources per pass (ideas/ first)
  cadence: "30 2 * * *"
  quiet_minutes: 60
  model: ""
  budget: 30
  executor: ""
  retention_days: 30   # prune runs, digests, and drafts older than this at the start of a pass
```

`retention_days` bounds the cross-run queue. A pass that takes the lock first removes the run directories (under `dreams/`, `dreams/failed/`, and `dreams/staging/`) whose timestamp is older than the window, and the episode digests and review completion drafts (`dreams/drafts/`) not modified within it. A pending proposal keeps its run's frozen digest copies until the run ages out. An undecided proposal expires when the newest run that proposed it is pruned, without a ledger entry: expiry is not a rejection, so a recurring pattern or a changed idea can be proposed again. The ledger, `dreams/state.json`, and backups are never pruned, and nothing is pruned while no pass runs. The clustering lookback can reach only the digests the window keeps. An absent or non-positive value uses the default.

`source: sessions` and `source: all` are a second opt-in on top of `enabled`. They read every local transcript `parser.FindSessionsForCWDFiltered` matches to the project (Claude Code, Codex, Copilot Chat, Copilot CLI, and `.context/sessions/`). The first opted-in pass parses every local transcript once, which can take minutes on a large history; later passes skip, by `dreams/sessions-index.json`, the unchanged transcripts that held no session of this project. The executor reads the redacted digests, so their excerpts reach the executor's model provider: Anthropic for the default `claude -p` (unless Claude Code is configured for another provider), whichever tool wrote the transcript. A custom `dream.executor` sends them to whatever model it calls. Redaction rewrites only the project root and the home directory to placeholders and masks known secret formats; paths under any other home directory and secrets in unknown formats are sent as recorded.

## Testing

- **Unit (`internal/dream/`):**
  - Probe and TDD noise filter: `rg` exit 1, `git check-ignore`, `git diff --quiet`, and single `fail -> edit -> pass` TDD loops yield `0` friction chains; repeated failures (`>= 2`), flag-change pivots (`git fetch` -> `git -c http.sslBackend=openssl fetch`), and interleaved `>= 3` file edits yield expected `EpisodeDigest` entries.
  - Redaction and envelope safety: `<project>/` and `~/` path normalization on both Unix and Windows paths, secret pattern masking (`Bearer`, `Authorization: Basic`, JWT, `sk-`, `ghp_`, `AKIA`, Slack `xox?-`, Stripe `sk_live_`/`rk_live_`, `AIza`, `glpat-`, URL `user:password@`, `API_KEY=`, `X-API-Key:`, `apiKey:`) with non-secret negatives (`ssh://git@host`, `max-tokens`), and escaping of embedded `UNTRUSTED>>>` strings.
  - Schema and action rules: `ProposalValid` accepts valid episode statuses and `promote-*` actions, rejects missing `pattern_key`, rejects `archive` or `mark-blog` on `dreams/episodes/` targets, and rejects a target outside `ideas/` and `dreams/episodes/` (`TestProposalValidTargetScope`); `Accept` refuses an `archive` whose source is tracked, climbs out of `ideas/`, or lies outside the project (`TestAcceptArchiveRefusesSourceOutsideScope`).
  - Multi-run aggregation and stable IDs: `PendingAcrossRuns` merges undecided proposals across multiple `dreams/<ts>/` runs (newest wins per `ID`) and suppresses a rejected `pattern_key` ID even when a newer session references the same pattern or a later run recommends another action; it skips an unreadable run and an invalid proposal with a warning (two proposals without an `id` in one run are both skipped, and an empty ID finds nothing), hides a proposal a newer run superseded on the same `ideas/` target or `pattern_key`, and hides one whose target is gone unless its run froze the cited digest.
  - Generative completion: `Accept` and `Amend` of a generative action write and record nothing; `Record` appends the decision; `SanitizeDraft` drops terminal control characters and a lone carriage return (keeping CRLF), rewrites the project root and home directory and masks known secret formats without truncating, refuses each untrusted-envelope marker (also one split by a control character), and fails closed on a blank or separator-only root or home; `CheckArtifact` takes a spec under `specs/` (CRLF line ends included), a `SKILL.md` inside the project, and a gitignored `ideas/` file for `merge`, and refuses a path that does not fit the action, a missing file, a file outside the project, an action that takes no file, and a spec holding a project or home path, a known secret format, an untrusted marker, terminal control characters, or a lone carriage return; an `archive` whose file name `ideas/done/` already holds is refused with both ideas intact and nothing recorded.
  - Retention: `Prune` removes run directories under `dreams/`, `dreams/failed/`, and `dreams/staging/` by timestamp name and digests and completion drafts by modification time, keeps the ledger, state, lock, failmark, and backups, warns and continues on a failed removal, and removes nothing for a non-positive window.
  - Finalize: Go-assigned IDs replace executor-written ones (`ProposalPatternID` known-answer vectors; the ideas ID changes with a target's content hash or the status, not with target order); one `pattern_key` under two actions merges into the first proposal, and the same multi-clause evidence is kept once; a proposal citing a missing digest or falling below the session threshold is dropped; a single unwrapped session with a 3-failure pivot is kept.
  - Ledger and snapshots: episode ledger entries carry `pattern_key`, ideas entries and legacy lines without it still read; `SnapshotEvidence` copies each cited digest once and is idempotent; `EvidenceSnapshots` is empty for a proposal read outside a run.
  - Session index: with the real finder under an isolated home (`HOME`, `USERPROFILE`, `APPDATA`, `LOCALAPPDATA`, `CODEX_HOME`, `COPILOT_HOME`), a second pass over an unchanged tree parses only this project's transcript; a changed transcript of another project is parsed again and a deleted one leaves the index; the richest copy of a session wins on every pass; a corrupt, other-version, or other-project index is rebuilt without an error; the index holds no path or session ID in clear; the guard refuses the index where `dreams/` is not ignored; and the indexed finder yields the same states as the plain scan.
  - Copied history: a fork (same message UUIDs under a new session ID) and a continued-in tail copy each leave a friction chain in exactly one digest; a chain that recurs after the fork still appears in both; a fork that appears after its source was digested adds no digest; same-ID duplicates stay whole.
  - Phase A failures: an unstatable transcript is skipped with one warning and left out of state while the other sessions proceed; an unresolvable home directory fails before the finder runs and writes no digest; an unreadable journal directory warns once, a missing one is silent, and a pass without candidates reads no journal; a session that lost its last friction signal loses its digest and drops out of the lookback, a failed removal warns and leaves the session out of state, and a pending proposal citing the digest stays reviewable through its frozen copy.
  - Extraction: typed user turns only, so an injected skill body, compaction summary, or task notification is neither the opening goal nor a correction; "I don't see output" is not a correction while a sentence-initial or "please"-led negative imperative is; a typed prompt behind an injected meta record still marks an executor session, and a human session whose compaction summary quotes the prompt is kept; repeated digest builds are byte-identical.
- **Review output (`internal/write/dream/`):**
  - `ctx dream review` prints `evidence`, `why`, and `draft` inside the untrusted envelope, escapes an embedded closing marker, strips terminal escape, BEL, and C1 OSC characters, and prints no `draft` line for a blank `draft_hint`.
  - The `--dry-run` preview prints the formatted entry under a header that names the proposal and the target file.
- **Parser parity (`internal/journal/parser/codex_test.go`):**
  - Non-zero command `ExitCode` in Codex rollout JSONL sets `ToolResult.IsError == true`.
- **Parser discovery and records (`internal/journal/parser/`):**
  - `ScanDirectoryWithErrors` (and `ScanDirectory`, which drops the parse errors) never passes a `subagents/` file to its filter and never parses a rejected file; without a filter it parses every file. The project matcher looks up the git remote once per distinct session directory and falls back to the home-relative path and the exact working directory.
  - Claude Code records with `isMeta`, `isCompactSummary`, or a non-`human` `origin.kind` set `Message.Injected`; `origin.kind: human` does not.
- **Journal (`internal/cli/journal/core/`):**
  - Frontmatter of a CRLF journal file parses like an LF one; journal output keeps a typed prompt with `origin.kind: human` in the user role and marks a task notification as a system message.
- **Adversarial regression (`internal/dream/corrupted_test.go`):**
  - Extend fixture coverage with evidence-less episode proposals, missing `pattern_key`, and forbidden `archive` actions on episode targets.
- **Isolated CLI integration (`internal/cli/dream/`):**
  - Isolate both `HOME` and `USERPROFILE` to `t.TempDir()` (and inject `SessionFinder` in tests) so tests never scan host developer transcripts.
  - Run a full fixture pass with a fake executor binary: session JSONL -> `dreams/episodes/<id>.json` -> `dreams/<ts>/proposals.json` -> `ctx dream review` -> a bare `ctx dream accept` that is refused and records nothing -> `ctx dream accept --json-file <draft>` (the learning appended to `.context/LEARNINGS.md`, then the `dreams/ledger.md` entry, no other context file created), plus a clean-session pass verifying the fake executor is not invoked.
  - Explicit `0` and `-1` for each of `--max`, `--lookback`, and `--budget` fail with the flag validation error before `dreams/` is created and before the executor runs.
  - The default source is `ideas`: an unset `dream.source` (with or without `--force`) never calls the session finder, the `--source` flag default is `ideas`, and `dream.source: sessions` opts in.
  - `--max` bounds the combined delta: with `--source all`, `ideas/` files fill the budget first, sessions get the remainder newest first, leftovers are processed by the next pass, and an `ideas/` delta that fills the budget skips the session scan.
  - The fake executor records its arguments: the prompt follows `-p`, starts with the executor prompt lead-in, and names the staged `SKILL.md`, which is byte-equal to the embedded skill; `--tools Read,Grep,Glob,Write`, `--permission-mode dontAsk`, `--allowedTools Edit(./dreams/staging/<ts>/**)` (forward slashes on every OS), and `--strict-mcp-config` are present.
  - Staged publish and retention: the executor writes under `dreams/staging/<ts>/` while review sees only the earlier runs, the validated run is published as `dreams/<ts>/` with nothing left staged, a publish onto an existing `dreams/<ts>/` fails with the failmark and leaves that run untouched, a pass prunes runs older than `dream.retention_days` also when it finds nothing to dream, and a disabled dream without `--force` prunes nothing.
  - `accept`, `reject`, and `amend` refuse an ID the ledger records (also after its run is gone, and for a later copy of the same pattern) and still dispose proposals beside an unreadable run; review skips an unreadable run with a warning.
  - Generative completion: a learning draft is sanitized (project root and home rewritten, a known secret format masked), appended, and then recorded with its first-entry trace ref (a decision draft too); `--dry-run` prints the entry and writes and records nothing; terminal control characters are dropped and a forged entry header, inside one field or split across the title and the body, is escaped in both the preview and the written file; a task draft's forged checkbox, inside the body or split across the title and the body, is escaped and a task that needs a spec prints the spec nudge; a draft with a marker, a themes section, a placeholder or missing required field, or an unknown key is refused with nothing written or recorded; an amend to `promote-decision` takes a draft; a `--file` artifact is recorded only when it fits the action and is clean; every flag that does not fit the action is refused before the engine runs; and the `accept` and `amend` commands bind `--json-file`, `--dry-run`, and `--file`.
  - A fake executor that edits a clean or already dirty tracked file, or creates an untracked file, fails the pass naming the path; one that exits `0` without `proposals.json` fails too. Both leave the failmark, move the run to `dreams/failed/<ts>/`, and leave `dreams/state.json` unwritten.
  - Sessions whose typed user turn starts with the executor prompt lead-in (the v1, earlier v2, and current prompts, also behind a leading system reminder) are skipped; a human session that mentions the skill mid-sentence is kept.
  - Invalid proposals are dropped one by one into `proposals.invalid.json` while valid ones stay pending, including one that cites a missing digest and one below the session threshold; an unreadable `proposals.json` or a crashed executor fails the pass the same way.
  - A pattern rejected after run 1 stays hidden when run 2 emits it under another action and another executor-written ID; a rejected `ideas/` proposal stays hidden while its file is unchanged and is reviewed again after the file is edited; a pending proposal's frozen evidence survives a later pass that grows the session; `ctx dream review` prints the `snapshot:` line.
  - A held `dreams/.lock` makes a second pass exit `0`, and a lock file left by a killed pass is reused (`internal/io` covers the OS lock itself).
  - Run skill sync gates (`make check-codex-skills check-opencode-skills check-pi-skills`) after updating embedded skills.

## Non-Goals

- **No Teacher-to-Student benchmark harness:** No `tmux`, parallel git-clone runners, `playwright` screenshot capture, or `k=3` student evaluation loop from `sybil-solutions/skill-distill`.
- **No autonomous canonical writes:** Background dream passes never edit `.context/*.md`, project skills, or `specs/` without explicit human acceptance in `/ctx-serendipity` (Option B invariant).
- **No `/ctx-wrap-up` LLM crawl:** Wrap-up remains fast and lightweight; heavy cross-session synthesis happens strictly out-of-band in `ctx dream`.
- **No dependency on `ctx journal import` or `/ctx-journal-enrich`:** Phase A reads the parsed `entity.Session`, because the imported Markdown keeps one display field per tool call, shortens long commands, and drops the tool-call IDs that pair each result with its call; import is a manual step and enrich is an LLM pass, while Phase A is deterministic Go. Imported frontmatter is still attached when present.
- **No journal-side redaction:** journal output stays raw, local and gitignored; the dream masks its own digests (`internal/dream/episode_redact.go`) because the executor reads them, and its review completion drafts because they reach tracked files. The masker moves to a shared package only when a second consumer needs it.
- **No second CLI or review queue:** No standalone `ctx distill` command or duplicate review workflow outside `ctx dream` and `/ctx-serendipity`.
