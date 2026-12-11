---
role: engineer
status: done
attempt: 1
---
Adds one display time zone (ARD_TIMEZONE, then `display.timezone`, then the system zone, then UTC) and uses it for every user-facing time: command center, GitHub comments, digest, reaper notes, serve.log and the daily budget day. Stored and parsed timestamps stay UTC.

## Changes
- New `internal/timefmt`: `Resolve`, `Zone` formatters (`Clock`, `Short`, `DateTime`, `Day`, `DayStart`, `NextDayStart`, `DayAbbr`), a process-wide `Set`/`Current`, and slog `ReplaceAttr` helpers.
- `internal/config`: `display.timezone` parsed, validated with `time.LoadLocation` (error names file and key), rendered in the config dump, listed in `Keys()`. The starter `internal/roles/config.yaml` gets a commented block. `.ard/config.yaml` is not touched.
- `internal/servecmd/serve.go`, `internal/cli/log.go`: the zone is resolved at startup (an invalid value exits with code 2), logged once as `display.timezone source=… zone=…`, and kept for the run (`display.timezone.changed restart_required` is logged once if a reload differs). Log handlers rewrite the record time into the zone.
- `internal/budget`, `internal/snapshot`, `internal/digest`: the day boundary is local midnight in the display zone (DST days are 23 or 25 h). Texts name the zone abbreviation. Marker keys keep the `YYYY-MM-DD` format.
- Closeout, reaper, pool, snapshot idle text, limits notify and summary use the zone formatter.
- `internal/ui`: all `.UTC().Format` sites use the zone. The header shows the zone once and tight cells drop the `Z`. Goldens were regenerated with a pinned fixed-offset zone.
- Docs: `docs/proposal.md`, `docs/site/configuration.md`, `docs/layout.md`.

## Testing
Ran `go test -short ./...` (all pass) and `go vet ./...`. New tests: `TestResolve`, DST formatting and log attr tests in `internal/timefmt`. Config tests cover valid, unknown name, unknown subkey and the render. Budget tests cover an LA zone, a 23:30 PST spend and the 23 h day. A digest heading test and a starter-config test were added. A UI grep guard (`internal/ui/zone_test.go`) pins the zone in `TestMain`. Existing UI tests and the config and UI goldens were updated.

## Open issues
- Budget, digest and snapshot read `timefmt.Current()` instead of a `Zone` field on each constructor; the default is UTC, so existing callers are unchanged.
- The zone is resolved with the first config at startup. If that first load fails, only ARD_TIMEZONE and the system zone apply until restart.
- The digest and budget notice day keys change meaning once at the switch, so one day may repeat or be skipped. Overlaps with #750 and #751 in `internal/budget`.
- `go vet`/gofmt report a pre-existing parse error in `internal/roles/testdata/docs/skips/src/_x.go`, a deliberate fixture. The `internal/roles` Docker integration tests were not run; only the new starter-config test was.
- No dedicated tests for the reaper and closeout abbreviation text; their existing tests pass.
- The owner must set `display.timezone` in `.ard/config.yaml` in a human PR.
