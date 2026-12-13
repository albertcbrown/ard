# Plan for #841

## Implementation

### Steps
1. Edit `internal/timefmt/timefmt_test.go` (existing file, package `timefmt`): add `TestDateTimeSecDay`, table-driven, using the existing `loc(t, name)` helper. Zone `America/Los_Angeles` (`Zone{Loc: la}`) and a zero `Zone{}` (UTC). Calls `Zone.DateTimeSec` and `Zone.Day` by name. Reason: the scanner needs a test that names each method.
2. In the same file add `TestDayAbbr`, table-driven, calling `Zone.DayAbbr`. Includes the unparseable-day fallback, which is the one statement no test runs today (`return z.Name()`).
3. Do not change `internal/timefmt/timefmt.go`. If a test finds a real bug, report it and do not fix it silently.
4. Run `go test ./internal/timefmt/...`, then `make lint test`.

### Network inputs
None.

### Test plan
File: `internal/timefmt/timefmt_test.go`. Command: `go test -cover ./internal/timefmt/...`, then `make lint test`.
- `TestDateTimeSecDay/la winter`: input 2026-01-15T20:30:45Z in LA. Expected DateTimeSec `2026-01-15 12:30:45 PST`, Day `2026-01-15`.
- `.../la summer`: input 2026-07-15T20:30:45Z in LA. Expected `2026-07-15 13:30:45 PDT`, Day `2026-07-15`.
- `.../day rolls back`: input 2026-01-15T03:00:00Z in LA. Expected Day `2026-01-14` (the display zone decides the day, not UTC), DateTimeSec `2026-01-14 19:00:00 PST`.
- `.../zero zone is UTC`: `Zone{}` with a non-UTC input time. Expected UTC rendering, `UTC` abbreviation.
- `TestDayAbbr/winter`: `2026-01-15` in LA gives `PST`.
- `.../summer`: `2026-07-15` gives `PDT`.
- `.../dst switch day`: `2026-03-08` in LA gives `PDT`: noon on the switch day is already daylight time, so this guards the noon choice.
- `.../zero zone`: `Zone{}` with `2026-07-15` gives `UTC`.
- Failure cases: `not-a-day` and the empty string return `z.Name()` (`America/Los_Angeles` for the LA zone, `UTC` for the zero zone).
- Edge: use `t.Skipf` through `loc()` when tzdata is missing. Do not use the network.

### Risk
Low. Tests only; no production code, no protected paths, no public interface or migration. Issues #840 and #842 also edit `internal/timefmt/timefmt_test.go`, so their PRs may conflict. Use distinct test function names, such as the ones above, and merge them one after another.

### Size
S (about 60 lines, near the S/M boundary). Files touched: `internal/timefmt/timefmt_test.go`.
