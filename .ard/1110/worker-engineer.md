---
role: engineer
status: done
attempt: 1
---
Changes the default triage interval from 15m to 1m and adds a scheduler watchdog that logs `loop.overrun` once when a loop's tick runs past its deadline plus a grace period. The mirror-only tick is out of scope for this issue and moves to follow-up issues.

## Changes
- Config defaults, types comment and defaults test: `intervals.triage` defaults to 1m; `internal/triage/loop.go` `defaultInterval` matches.
- `internal/controller/scheduler.go` and `status.go`: overrun watchdog (one WARN per tick, timer stopped when the tick returns) and an overrun field on the loop status.
- `internal/ui`: the command center loop row shows the overrun.
- Docs (`docs/proposal.md`, `docs/site/configuration.md`, command center docs): new default and the overrun indicator.
- Tests: watchdog test in the scheduler tests, config default test.

## Testing
Earlier rounds ran `go test ./internal/controller ./internal/config ./internal/triage`; all pass. This round changed no code, so I did not rerun them.

## Review findings
- `internal/triage/loop.go:29` (blocking): not changed. The issue body now says its scope is only the 1m default and the watchdog (plan steps 1, 11, 12). The mirror-only tick moves to the follow-up issues #1171, #1172 and #1173, so the identity cache, mirror-only sweep, claim re-read and repo-lock audit belong there.
- `internal/triage/loop_test.go:31` (blocking): not changed. The listed tests cover the mirror-only tick and go with those follow-ups.
- `internal/controller/scheduler.go:140` (low): no change needed; the reviewer found the watchdog correct.
- `internal/config/defaults.go:29` (low): not changed. `.ard/config.yaml` is maintainer-owned.

## Open issues
- A maintainer should change the `.ard/config.yaml` comment that still says 15m.
- The PR description and the controller's issue reference should not claim that this PR fixes the stall; it only adds the 1m default and the watchdog.
- The dashboard `tickText` overrun and `countdown` branches have no direct test.
