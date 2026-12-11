---
role: eng-review
status: done
attempt: 1
verdict: changes
findings:
  - file: "internal/ui/dashboard.go"
    line: 241
    severity: high
    blocking: true
    message: |
      fmtCountdown does not produce the format the issue specifies: it gives `4m 5s`, `3h 12m` and `3d 3h`, but "Done when" requires `6s` / `4m05s` / `3h12m` / `2d`.
      The issue's day band is days only (`2d`), and minutes and seconds are zero-padded with no space. The docs/proposal.md edit repeats the invented format (`1m 4s`, `1d 3h`).
      Change the formatter to match the issue (or have the plan record an agreed deviation), and update the TestFmtCountdown cases and the goldens and docs to match.
  - file: "internal/ui/dashboard_test.go"
    line: 229
    severity: medium
    blocking: false
    message: |
      The issue's test list asks for a table test of the layout bands (wide, every dropped, names shortened, minimum). TestTickRowsLayout only checks that rows are no wider than the box at a few widths.
      It never asserts that `every` is dropped first or that names are shortened with `…`. Add a table test that asserts each band.
  - file: "internal/ui/dashboard.go"
    line: 683
    severity: low
    blocking: false
    message: |
      loopCols hard-codes `nextW = 7` and the `nameW + 7` offset instead of reading them from scannerLayout. The loop and scanner columns line up only while the two copies agree. Derive both from the layout.
---
The compact one-line-per-loop layout, the live countdown from the render-time clock and the removal of tickBar/tickTail are done. But the countdown text does not match the format the issue requires (`4m05s`, `3h12m`, `2d`), so this needs changes.

## Checks
- `go test ./internal/ui`: passes.
- `make lint`: `go vet` stops on `internal/roles/testdata/docs/skips/src/_x.go`. That file is outside the change and was already broken. I found no lint problems in the changed files.
- Diff coverage: not measured. The new functions (fmtCountdown, tickText, everyShort, loopCols) are all executed by the new tests and goldens.
