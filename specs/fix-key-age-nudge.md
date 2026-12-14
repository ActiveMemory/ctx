# Spec: restore the key-age nudge in check-version

## Problem

`specs/released/v0.8.0/webhook-notify.md` ("Encryption Key Rotation")
promises a VERBATIM reminder to rotate the encryption key once it is
older than `key_rotation_days` (default 90), emitted by
`check-version`. `docs/recipes/webhook-notifications.md` ("Key
Rotation") and `docs/recipes/system-hooks-audit.md` (`check-version`)
describe the same reminder.

It has never fired. Since the commit that added it (145fa056),
`ctx system check-version` ran `CheckKeyAge` only at the end of the
version-mismatch path. Every other outcome returned first: a dev
build, an unreadable embedded manifest, an unparsable version, a
silenced mismatch message, and equal major.minor versions. Outside
Antigravity the hook compares the binary's version with the embedded
`plugin.json`, which is compiled into the same binary and kept equal
to `VERSION` by `make check-version-sync`. A release build therefore
always takes the "versions match" return, and a `go install` build
reports `dev` and returns even earlier. The key age was never
checked, for Claude Code, Codex and Copilot CLI alike. Under
Antigravity it ran only on the days the installed plugin differed
from the binary.

The reminder also advised `ctx pad rotate-key`, a command that has
never existed. No `ctx` command rotates the key: `ctx init`, the
first encrypted `ctx pad` write or `ctx hook notify setup` creates
it when it is missing, and the scratchpad, `.notify.enc` and the hub
connection config of every project on the machine are encrypted
with it.

## Design

The key-age check is independent of the version comparison. On
every non-throttled day `check-version`:

1. compares the versions and prints the mismatch nudge when they
   differ (unchanged);
2. touches the daily throttle marker;
3. runs `CheckKeyAge`, whatever step 1 found, and prints its
   reminder when the key at the resolved key path
   (`~/.ctx/.ctx.key`, or `key_path` in `.ctxrc`) is older than
   `key_rotation_days`.

A day that prints both shows the version nudge first. A fresh or
absent key prints nothing (the old mismatch path printed an empty
line after the version box for a fresh key).

The reminder names no command. It points at the manual rotation
steps in `docs/recipes/webhook-notifications.md` ("Key Rotation"):
move the old key aside, re-encrypt each project's scratchpad with
`ctx pad merge --key <old key>` (the first merge creates the new
key) and drop its undo snapshots, run `ctx hook notify setup` again,
and revoke (with the hub admin token) and re-register a hub
connection. On every other machine that shares the key, the same
steps run in the same order for each encrypted file that does not
arrive re-encrypted through git, with the new key copied in where
the old one was moved aside; the old key is deleted on a machine
only after that. It also says that
`key_rotation_days` in `.ctxrc` sets the threshold.

| Case | Version nudge | Key-age reminder (key past threshold) |
|------|---------------|---------------------------------------|
| Throttled (already ran today) | no | no |
| Dev build | no | yes |
| Embedded manifest unreadable | read-error warning | yes |
| Unparsable binary or plugin version | no | yes |
| Antigravity hook without `PLUGIN_ROOT` | no | yes |
| Equal major.minor | no | yes |
| Different major.minor | yes | yes, after it |
| Relay of the mismatch nudge fails | yes | no; the marker is not touched, so the next prompt runs the hook again (as before) |

## Implementation

- `internal/cli/system/core/version/version.go`: new `CheckMismatch`
  holds the version comparison that was inline in `Run`, unchanged
  except that it no longer touches the throttle marker. It lives in
  `core/version` next to `CheckKeyAge` because a `cmd/` package holds
  only `cmd.go`, `run.go` and `doc.go` (`TestCLICmdStructure`) and
  `run.go` cannot hold an unexported helper next to `Run`
  (`TestNoMixedVisibility`).
- `internal/cli/system/cmd/checkversion/run.go`: `Run` is preamble,
  throttle, `CheckMismatch`, marker, `CheckKeyAge`; an empty key
  result prints nothing.
- `internal/cli/system/cmd/checkversion/doc.go`,
  `internal/cli/system/core/version/doc.go` and `system.checkversion`
  in `internal/assets/commands/commands.yaml` (the `--help` text):
  describe the order.
- `internal/assets/hooks/messages/check-version/key-rotation.txt` and
  `check-version.key-fallback` in
  `internal/assets/commands/text/hooks.yaml`: the reminder text.
- `docs/recipes/webhook-notifications.md` ("Key Rotation"): the
  manual rotation steps.
- `internal/notify/doc.go` ("Encryption Key"): points at those steps
  instead of a `ctx pad init` command, which does not exist either.
- `docs/recipes/hook-sequence-diagrams.md`: the Check-Version diagram
  runs the key-age check after every comparison outcome.

## Tests

`internal/cli/system/cmd/checkversion/run_test.go`; each test uses a
fresh temp home whose `~/.ctx/.ctx.key` gets the age the test needs:

- `TestRun_KeyAgeNudgeWithMatchingVersions`: a 100-day-old key and a
  binary equal to the embedded plugin version print the Key Rotation
  box and no version box; the box does not name `rotate-key`.
- `TestRun_KeyAgeNudgeThrottled`: the second run on the same day
  prints nothing.
- `TestRun_SilentWithFreshKey`: a 10-day-old key with equal versions
  prints nothing, not even an empty line.
- `TestRun_KeyAgeNudgeWhateverVersionResult`: with a 100-day-old key,
  the reminder appears for a Claude Code mismatch, dev build and
  unparsable binary version, and for an Antigravity mismatch, match
  and missing `PLUGIN_ROOT`; on a mismatch the version box comes
  first.
- The Antigravity tests (`TestRun_Agy*`) run with no key and keep
  their assertions.

## Acceptance

- A user whose key is older than `key_rotation_days` sees the Key
  Rotation reminder once a day, whichever tool runs `check-version`
  (Claude Code, Codex, Copilot CLI, Antigravity) and whatever the
  version comparison found.
- The reminder names no missing command, and the steps it points at
  move a project's scratchpad and webhook URL to a new key.
- The version-mismatch nudge and its throttle behave as before.
- `make lint` clean; the `checkversion` tests pass.

## Release Note

> `check-version` now checks the encryption key age every day, as
> documented: users of every integration whose key is older than
> `key_rotation_days` (default 90) get a daily reminder to rotate it,
> which points at the manual rotation steps in the webhook
> notifications recipe ("Key Rotation"). Before, the check ran only
> after a version-mismatch warning and never fired, and the reminder
> named a `ctx pad rotate-key` command that does not exist.

## Non-Goals

- The version comparison is unchanged: outside Antigravity it still
  compares the binary with the manifest embedded in it, not with the
  installed Claude Code plugin.
- No rotate command. Rotating re-encrypts files in every project on
  the machine, which one command run in one project cannot reach.
- No change to the threshold, the key path resolution or the notify
  relay of either nudge.
