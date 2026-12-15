# Plan for #1169

## Implementation

### Steps
1. Edit `internal/limits/notify/notify_test.go` (existing, package `notify`; already imports `strings`, `testing`, `time`, `limits`). Add three table-driven tests that call the renderers by name, so the scanner sees them named. No production code changes.
   - `TestRenderPause(t *testing.T)` calls `RenderPause(limits.Summary{...})`.
   - `TestRenderResume(t *testing.T)` calls `RenderResume(noticeData{...})`.
   - `TestRenderNoSignal(t *testing.T)` calls `RenderNoSignal(n int)`.
2. Run `go test ./internal/limits/notify/` then `make lint test`.

### Network inputs
None.

### Test plan
File: `internal/limits/notify/notify_test.go`.
- TestRenderPause/five_hour_with_reset: Summary{Window: limits.WindowFiveHour, Percent: 91.4, ResetsAt: time.Date(2026,12,15,10,0,0,0,time.UTC)}. Expect the output to contain `usage limit pause`, `five-hour window at 91%`, `The window resets at ` followed by `timefmt.Current().DateTime(ResetsAt)` (compute the expected string with that call so the test is zone-independent), and `.ard/config.yaml`.
- TestRenderPause/unknown_reset: zero ResetsAt. Expect no `resets at`.
- TestRenderPause/hostile_window: Window "x@evil". Expect `?` window name and no `@` in the output.
- TestRenderResume/seven_day: noticeData{Window: limits.WindowSevenDay}. Expect `pause over`, `seven-day window`, `New jobs start`.
- TestRenderResume/hostile_window: Window "A B". Expect `? window`.
- TestRenderNoSignal: n=5. Expect `no usage signal`, `last 5 subscription agent steps`, `posted once`. Also assert no `@`.
Test command: `go test ./internal/limits/notify/`, then `make lint test`.

### Risk
Low. Test-only change in one file. It touches no protected paths, public interfaces, migrations or concurrency. The tests must not depend on the local time zone.

### Size
S (about 60 changed lines, so near the S/M boundary). File touched: `internal/limits/notify/notify_test.go`.
