---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/dashboard_test.go"
    line: 264
    severity: medium
    blocking: false
    message: |
      TestTickRowsLayout only checks that rows fit the width. It does not assert that `every` is dropped first, that names are shortened with `…`, or that the next column starts in the same place for loop and scanner rows (a test plan case).
      Add a table test per band that asserts these.
  - file: "internal/ui/dashboard.go"
    line: 683
    severity: low
    blocking: false
    message: |
      loopCols hard-codes `nextW = 7` and the `nameW + 7` offset instead of reading them from scannerLayout. Loop and scanner columns line up only while the two copies agree. Derive both from the layout.
---
The change matches plan.md and the owner's format decision. Each loop is now one aligned line with a live countdown, and tickBar/tickTail are removed. The remaining findings are non-blocking, so this is approved.

## Checks
- `go test ./internal/ui`: passes.
- Lint: not re-run. The previous round found `make lint` stops on an unrelated, already-broken testdata file, and I found nothing in the changed files.
- Diff coverage: not measured. fmtCountdown, tickText, everyShort and loopCols are executed by the new tests and goldens.

## Previous findings
- internal/ui/dashboard.go (countdown format): no longer applicable. The owner's comment of 2026-12-10 replaced the issue body's format with `6s` / `1m 4s` / `2h 5m` / `1d 3h`, which is what the code produces.
- internal/ui/dashboard_test.go (layout band test): still present, now at line 264, and non-blocking.
- internal/ui/dashboard.go (loopCols hard-coded widths): still present at line 683.
