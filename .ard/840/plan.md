# Plan for #840

## Implementation

### Steps
1. Edit `internal/timefmt/timefmt_test.go` (existing, package `timefmt`); add tests only, no production change. Reuse the `loc(t, name)` helper.
2. Add `TestClockSec` (new): table over `Zone.ClockSec` covering a `America/Los_Angeles` zone in winter (PST) and summer (PDT), and the zero `Zone{}` (UTC). Compare with the literal strings, so the seconds field is checked, e.g. `2026-01-15T20:04:05Z` gives `12:04:05 PST`.
3. Add `TestIsSet` (new): save the old value with `old := current.Load()` and restore it in `t.Cleanup(func(){ current.Store(old) })`. Call `current.Store(nil)` and expect `IsSet()` false. Call `Set(Zone{})` and expect `IsSet()` true. The existing `TestSetCurrent` cleanup leaves a zone set, so the test must reset the pointer itself to be order-independent.
4. Add `TestLogReplaceAttrCurrent` (new), with the same save/restore of `current`:
   - Zone not set (`current.Store(nil)`): build a `slog.NewTextHandler` into a `bytes.Buffer` with `ReplaceAttr: LogReplaceAttrCurrent()`. Call the returned func directly with a `slog.Time(slog.TimeKey, <UTC time>)` attr and expect the value unchanged (same `Location`).
   - Zone set (`Set(Zone{Loc: time.FixedZone("X", 3600)})`): the same attr comes back in zone X, checked with `a.Value.Time().Format("15:04 MST")` or the buffer containing `+01:00`.
   - Handler built before `Set` follows a later `Set`: create the func first, then `Set`, then call it. This is the documented purpose.
   - Non-time attr and non-empty groups are left untouched.

### Network inputs
None.

### Test plan
- File: `internal/timefmt/timefmt_test.go`. Cases: `TestClockSec` (winter, summer, zero zone), `TestIsSet` (unset false, set true), `TestLogReplaceAttrCurrent` (unset passthrough, set converts, set after build, non-time attr and grouped attr untouched).
- Command: `go test ./internal/timefmt/ -run 'ClockSec|IsSet|LogReplaceAttrCurrent' -v`, then `make lint test`.
- Edge cases: the global `current` state must be restored so other tests are unaffected; skip with `loc()` when tzdata is missing. Do not use `t.Parallel()` in these tests.
- Failure cases: none (the functions do not return errors).

### Risk
Low. Tests only, no protected paths, no public interface change. Other scanner issues for this package (#841, #842) will probably touch the same test file, so expect merge conflicts if they run at the same time.

### Size
S (about 60 lines, under M's limit; one file): `internal/timefmt/timefmt_test.go`.
