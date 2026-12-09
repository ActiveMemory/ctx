# Fix the VS Code Lockfile Version Stamp in release.sh

`hack/release.sh` stamps the release version into
`editors/vscode/package-lock.json` with the same `sed` it uses for
the plugin manifests. In a lockfile that `sed` rewrites every
dependency's `version` too.

## Problem

The `sed` has no address: it replaces the first `"version": "x.y.z"`
on every line. A manifest has one such line; the lockfile has one per
package. The v0.8.0 release commit left all 432 `version` fields of
`editors/vscode/package-lock.json` at `0.8.0`, so every dependency in
the lockfile claimed version 0.8.0 until a later `npm install`
rewrote them. Run on the lockfile on `main` with a version of
`9.9.9`, the `sed` changes 332 lines.

Found in the review of #178 (its version question).

## Fix

Only the first two `version` fields of a lockfile v3 belong to the
extension: the root `version` and `packages[""].version`, which npm
writes before any dependency. `release.sh` rewrites those two with a
short POSIX `awk` and leaves the rest of the file alone. `awk` is
portable across the GNU and BSD tools the script already relies on.
The `package.json` stamp is unchanged: that file has one `version`
field.

## Non-Goals

- Repairing the v0.8.0 tag: `main`'s lockfile was already regenerated.
- Replacing the other `sed` stamps: each targets a manifest with one
  `version` field.

## Verification

On a copy of `main`'s `editors/vscode/package-lock.json` with a
version of `9.9.9`: the old `sed` changes 332 lines; the new `awk`
changes 2 (lines 3 and 9), and the result parses as JSON with
`version` and `packages[""].version` both `9.9.9`.
`bash -n hack/release.sh` passes.
