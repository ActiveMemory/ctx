# Dependabot Coverage for Every Manifest

`.github/dependabot.yml` covered two of the repo's four dependency
ecosystems, and only one of its two Go modules. Everything else got
an update only after an advisory was published, and only when
Dependabot's security updater could resolve the fix by itself.

## Problem

The repo tracks these manifests:

| Ecosystem | Directory | Covered before |
|-----------|-----------|----------------|
| gomod | `/` (ctx binary) | yes |
| gomod | `/tools/ctxctl` | no |
| github-actions | `/` (`.github/workflows/`) | yes |
| npm | `/editors/vscode` | no |
| npm | `/ctx-desktop` | no |
| npm | `/tools/typecheck/opencode` | no |
| npm | `/tools/typecheck/opencode-v2` | no |
| npm | `/tools/typecheck/pi` | no |
| cargo | `/ctx-desktop/src-tauri` | no |

Without version updates, the uncovered directories drift until an
advisory lands on them. On 2026-12-07, 34 Dependabot alerts were
open, all in uncovered directories, and no fix PR had been opened
for any of them. Example: `tools/typecheck/opencode` was locked to
`@opencode-ai/plugin` 1.14.48 while 1.19.6 satisfied its own
`^1.4.0` range, and the old tree carried critical `cross-spawn`
and high `toml` advisories. `specs/go-work-sum-sync.md` also
assumed Dependabot maintained `tools/ctxctl/go.sum`, which was not
configured.

## Approach

Add every manifest directory to `.github/dependabot.yml`:

- **gomod:** `directories: ["/", "/tools/ctxctl"]`, weekly.
- **github-actions:** unchanged.
- **npm:** one entry with `directories` listing the five npm
  roots, weekly, `open-pull-requests-limit: 5`. A `groups` entry
  batches minor and patch bumps. For a multi-directory entry,
  Dependabot opens one PR per group across every listed directory,
  so all five directories' minor and patch bumps arrive in a single
  PR. Ungrouped updates (majors) arrive one per dependency and
  directory, so a breaking change gets its own review. The two exact
  plugin-API pins are excluded from the group (`exclude-patterns`),
  so each of their bumps gets its own PR. `@tauri-apps/*` minors are
  ignored (see cargo).
- **cargo:** `/ctx-desktop/src-tauri`, monthly,
  `open-pull-requests-limit: 3`, minor and patch grouped. The Tauri
  tree moves often and only affects the desktop build. `tauri*`
  minors are ignored, so a Tauri minor is bumped by hand on both
  sides at once (see Edge Cases).

All entries keep the existing `dependencies` label and `deps`
commit prefix. Security updates are unaffected: they still open
regardless of schedule.

## Behavior

### Happy Path

Each week Dependabot checks every directory and opens one grouped
minor/patch PR covering all five npm directories, a separate PR for
each bump of the two pinned plugin APIs, and any major bumps. Cargo
does the same monthly with one grouped PR. CI validates them through
the existing jobs: the three typecheck harness jobs, the VS Code
build and `vsce package` dry run, and the Go lint/test jobs.

### Edge Cases

| Case | Expected behavior |
|------|-------------------|
| Go bump in either module | `go.work.sum` is not updated by Dependabot; `check-go-work-sum` fails the PR until a maintainer runs `make check-go-work-sum` on the branch and commits the delta (`specs/go-work-sum-sync.md`). |
| Same Go dependency in both modules | One PR per module. Merge them together and refresh `go.work.sum` once. |
| Exact pins (`@opencode/plugin` 2.4.3 in `opencode-v2`, `@earendil-works/pi-coding-agent` 1.8.0 in `pi`) | Excluded from the npm group, so Dependabot proposes each newer version in its own PR. These pins are the plugin API the integration is typechecked against, so the PR is the signal to recheck compatibility; merge only when the typecheck job passes and the plugin still matches the new API. Not ignored on purpose. |
| A bump in one npm directory breaks its CI job | The grouped PR fails as a whole and holds back minor/patch bumps for all five directories. Fix forward on the PR branch, or close it and add an `ignore` for the offending version. |
| Tauri minor release | Held on both sides: `@tauri-apps/*` (npm) and `tauri*` (cargo) minors are ignored. The Tauri CLI fails `tauri build` with "Found version mismatched Tauri packages" when `tauri` / `@tauri-apps/api`, or a `tauri-plugin-*` / `@tauri-apps/plugin-*` pair, differ in major.minor, and CI never runs the Tauri CLI, so a weekly npm bump landing before the monthly cargo bump would break `npm run tauri build` on `main` unnoticed. Bump both sides together by hand; patch bumps keep flowing. |
| Advisory with no upstream fix (e.g. minimatch via the latest `@vscode/vsce`, glib via Tauri's GTK3 stack) | No PR; the alert stays open until upstream ships a fix. |
| PR limit reached | Dependabot waits until open PRs are merged or closed. |

## Non-Goals

- Auto-merge of Dependabot PRs.
- Automating the `go.work.sum` refresh (see
  `specs/go-work-sum-sync.md`, Non-Goals).
- Fixing the currently open alerts; this only keeps the
  manifests moving so fixes arrive as PRs.

## See Also

- `specs/go-work-sum-sync.md`: why Go bumps need a `go.work.sum`
  refresh on the PR.
