---
role: engineer
status: done
attempt: 1
---
Adds one display time zone (`ARD_TIMEZONE`, then `display.timezone`, then the system zone, then UTC) and uses it for the budget day, the digest, GitHub comments, logs and the UI. Stored timestamps stay UTC.

## Changes
- New `internal/timefmt` package: zone resolution, formatters, day boundaries, log time rewriting.
- Config: `display.timezone`, validated at load and shown in the config dump. `ard init` template and docs updated.
- Serve startup and logger use the zone. Budget, digest, closeout, reaper, pool, snapshot and limits use the zone formatters.
- UI: the `.UTC()` call sites are replaced, including the Log tab. A grep guard test, `internal/ui/utc_test.go`, is added.
- Budget notice comments reworded from "UTC day" to the display-zone day.

## Testing
`go test -short ./internal/ui` and `./internal/budget` both pass. In this round `TestNoHardCodedUTC` already passes, because logtab.go now uses `timefmt.Current().ShortSec`. I did not rerun the other packages this round. `make lint` was not rerun; it stopped earlier on an existing unparsable fixture.

## Review findings
- internal/ui/logtab.go:283 (blocking): fixed. The Log tab formats with the display zone and the guard test passes.
- internal/budget/notice.go:176,200 and the snapshot.go:537 comment: fixed. They now say display zone.
- internal/servecmd/serve.go:1029 (serve wiring untested): not changed. It is non-blocking and I did not add the test this round.
- internal/timefmt/timefmt.go:45 (startup log shows `zone=Local`): not changed, low severity.

## Open issues
- The serve zone wiring has no test.
- The startup log may show `zone=Local` when the zone comes from /etc/localtime.
