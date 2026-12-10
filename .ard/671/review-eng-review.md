---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/glyph.go"
    line: 9
    severity: low
    message: |
      utf8Locale is dead code and duplicates asciiFromEnv in masterdetail.go (which model.go already uses to set m.ascii).
      Nothing calls it and it has 0% coverage. Delete it and reuse asciiFromEnv. Note the two disagree on an unset locale (this one returns false, so UTF-8 is not assumed; asciiFromEnv returns ascii=true).
  - file: "internal/ui/stages_test.go"
    line: 663
    severity: low
    message: |
      Several breakpoint assertions cannot fail. The "Done (today)" string never appears (the title is "Done · today"), so the 139-column stacking check is skipped. The 20x8 check ends in `&& false`, which is dead code.
      Assert stacking by comparing the row of the "Waiting on you" header with the row of the "Work" header instead, and drop the dead check.
  - file: "internal/ui/stages.go"
    line: 339
    severity: medium
    message: |
      The scroll path in colBox, which keeps the focused card visible when a column overflows, is not exercised by any test (colBox is 81% covered). The expression `lines[first-(h-4):]` is easy to get wrong.
      Add a test with many cards in one stage at 80x24, moving j past the visible area, and assert that the "> " row stays on screen.
  - file: "internal/ui/stages.go"
    line: 325
    severity: low
    message: |
      The Done column is titled "Done · today" but includes every issue whose state ends in " done". It is not filtered by date.
      Filter by today, or rename the column if the snapshot only holds today's issues.
---
The view 2 change follows the issue (six columns, 140/100 breakpoints, a narrow strip, h/l/j/k/enter keys, an ASCII fallback, goldens at three sizes). It has no blocking bugs. Only small test and cleanup gaps remain.

## Checks
- `make lint`: it stopped on an existing parse error in `internal/roles/testdata/docs/skips/src/_x.go`, which the change does not touch. `go build ./...`, `go vet` and `gofmt -l internal/ui` were clean.
- `go test ./internal/ui -cover`: passes, 92.2% overall. Uncovered added lines: `utf8Locale` (dead), part of the colBox scroll path, and `stageOf` branches.
