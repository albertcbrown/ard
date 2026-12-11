# Plan for #737

## Implementation

### Steps
1. `internal/ui/dashboard.go`: add `fmtCountdown(d time.Duration) string` (new, shared formatter that #738 can reuse; if #738 has landed first, reuse its formatter instead and skip this). Owner format from the issue comment: under 1m `6s`; under 1h `1m 4s`; under 48h `2h 5m`; otherwise `1d 3h`. Negative values clamp to 0. Round to whole seconds. Reason: the body's `4m05s` format was superseded by the owner's comment.
2. `internal/ui/dashboard.go`: add a short-every formatter `everyShort(t snapshot.TickView) string` (replaces `everyText`): the NextAt-End gap via the existing `durText` (`5m`, `24h`), `""` when unknown, `<1m` when under a minute, no "every" prefix.
3. `internal/ui/dashboard.go`: generalise `scannerLayout`/`newScannerLayout` (line ~624) into a layout shared by loops and scanners. Name width is the longest of loop names and scanner names, capped (keep `scannerNameMax` 16). Add a loop row method, e.g. `cols2(name, next, every)`, whose `next` column ends in the same position as the scanner `next` column, so values line up across both. Keep the 2-space gutter. Bands: wide (name, next, every), `every` dropped, name shortened with `…`, minimum (name width 4). Keep `scannerRow` output unchanged. `newScannerLayout` takes the loop names too, so change its signature to `newScannerLayout(items []tickItem, w int)` or add a `loops []snapshot.TickView` argument.
4. `internal/ui/dashboard.go` `tickRows` (line ~457): print a header line `loop  next  every` (dim) once at the top. Render each loop as one line: name, `tickText(...)`, `everyShort`. Remove the bar line and the trailing blank. Keep a single blank line only after the scanner sub-table. Make the selected row use the `> ` marker in the gutter for loop rows too (same `TrimPrefix(first, "  ")` as scanners). Compute `now` as `m.clock()` instead of `s.TakenAt`, so the countdown advances every second with the same snapshot. Update `tickText` to use `fmtCountdown(t.NextAt.Sub(now))`, keeping `due` (yellow), `running`, `paused`. Backoff display: keep it consistent with the formatter; do not change `countdown` in `view.go:599` (other views and goldens rely on it).
5. `internal/ui/dashboard.go`: remove `tickBar`, `tickTail`, `everyText`, and the `fill` and `empty` fields in `dashGlyphs` and `glyphSet` (both literals; `dashBar` and `bfill`/`bempty` stay, the limits box uses them). Remove `bw` in `tickRows`.
6. Callers: `renderDashboard` passes `now := s.TakenAt` to other panels; leave those. Check `internal/ui/masterdetail.go:302-313` and `stages.go`, `timeline.go`, which use `countdown` and are not in scope.
7. Delete `TestTickBar` (`internal/ui/dashboard_test.go:~225-245`) and add the tests below.
8. Regenerate the goldens (`internal/ui/testdata/`: `dashboard-*`, `runnow-scanners-*`, `view3-*`, `80x24/120x40/200x60*` as the repo's update flag changes them). Find the update flag by grepping `internal/ui` tests for `flag.Bool("update"`. Review the diff by hand: no bar glyphs, rows fit the width.
9. `docs/proposal.md` line ~566 (Command center, view 1): replace "a countdown bar per loop" and the Next tick description with a one-line-per-loop table: name, live countdown (`6s`, `1m 4s`, `2h 5m`, `1d 3h`), and `every`.

### Network inputs
None.

### Test plan
Command: `make lint test` (or `go test ./internal/ui/...`). All tests are offline.
- `TestFmtCountdown` (`internal/ui/dashboard_test.go`), table: 0s→`0s`, 6s→`6s`, 59s→`59s`, 60s→`1m 0s`, 4m5s→`4m 5s`, 59m59s→`59m 59s`, 1h→`1h 0m`, 47h59m→`47h 59m`, 48h→`2d 0h`, 75h→`3d 3h`, negative→`0s`. Adjust the 1m+ forms to whatever #738's formatter gives (zero units kept or dropped must match there).
- `TestTickLayoutBands`: widths wide, every dropped, names shortened, and minimum (w=26 and smaller); each row's `ansi.StringWidth` is at most w, and the next column starts in the same place for loop and scanner rows.
- `TestTickCountdownAdvances`: same snapshot, `m.now` set to t0 and t0+1s; the Next tick box shows `6s` then `5s`.
- Status cases: `due` (yellow), `running`, `paused` still shown.
- Selected loop row keeps column alignment with the `> ` marker.
- Width test at 80x24, 120x40, 160x45 and 200x60: no Next tick row overflows or wraps. Goldens cover the dashboard and runnow views.
- Edge: 15 loops plus scanners with no blank lines between loops fit; zero-length `every`, a zero NextAt, a long loop name.

### Risk
Low. UI rendering only, in `internal/ui`, with no protected paths (`docs/proposal.md` is not protected). No migrations, security-sensitive code or concurrency. A merge conflict with #738 is possible because of the shared formatter, and the many golden files make the diff large.

### Size
L, mostly regenerated goldens. Hand-written changes are about 150 lines. Files: `internal/ui/dashboard.go`, `internal/ui/dashboard_test.go`, `internal/ui/runnow_test.go` (if needed), `internal/ui/testdata/*.golden`, `docs/proposal.md`.
