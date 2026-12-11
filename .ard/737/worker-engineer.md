---
role: engineer
status: done
attempt: 1
---
Compacts the Dashboard's Next tick box to one aligned line per loop. A live countdown (`6s`, `1m 4s`, `2h 5m`, `1d 3h`, the owner's format) replaces the progress bar, and loop rows share the scanner table's column layout.

## Changes
- `internal/ui/dashboard.go`: new `fmtCountdown` and `everyShort`. `tickText` now handles running/paused/due itself. `tickRows` prints a `loop next every` header and one line per loop, with no bar or blank between loops, and uses `m.clock()` so the countdown advances each redraw. The selected row's `> ` marker takes the gutter. `newScannerLayout` takes the loop names too (variadic) and a new `loopCols` aligns the loop `next` column's right edge with the scanner `next` column. Removed `tickBar`, `tickTail`, `everyText` and the `fill`/`empty` glyphs.
- `internal/ui/ui_test.go`: the test model's clock is fixed to the snapshot time so goldens are deterministic.
- `internal/ui/dashboard_test.go`: `TestTickBar` replaced by tests for the formatter, tick text states, row widths (many widths, 15 long-named loops, no blank lines) and countdown advance.
- `internal/ui/testdata/*.golden`: regenerated (dashboard and runnow).
- `docs/proposal.md`: Next tick box description updated.

## Testing
`go vet ./internal/ui`, `go test ./...` pass. Goldens regenerated with `-update` and checked by hand for the 80x24 and 120x40 frames.

## Open issues
- The formatter is added here; #738 must reuse it or match its zero-unit form (`1m 0s`, `1h 0m`), and the two PRs may conflict.
- Backoff loops now show the normal countdown rather than `backoff Nm`.
- Loop `next` is 7 wide (to fit `59m 59s`) in the scanner `next` column's right edge, so loop rows keep a blank under the scanner `last` column. The blank line after the scanner sub-table is kept.
- 160x45 and 200x60 widths are covered by the row-width test, not individual new goldens.
