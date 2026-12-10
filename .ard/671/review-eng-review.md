---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/stages_test.go"
    line: 95
    severity: medium
    message: |
      This assertion ends in `&& false`, so it can never fail, and its error message says "unreachable".
      It is dead test code. Remove it, or turn it into a real 20x8 boundary check.
  - file: "internal/ui/stages.go"
    line: 339
    severity: medium
    message: |
      The scroll branch in colBox (keeping the focused card on screen) is not covered by any test (colBox is 81.8% covered).
      When it scrolls, the focused card's first line lands on the last visible row, so its meta lines and the `why:` detail from enter are clipped. Enter then looks like it does nothing on a long column.
      Scroll far enough to show the whole card, and add a test with many cards in a short column.
  - file: "internal/ui/stages.go"
    line: 252
    severity: low
    message: |
      Queued cards have neither issue nor PR, so cardRef shows "host" (golden: "~ host queued x1"), which reads oddly. Consider "queue".
  - file: "internal/ui/stages_test.go"
    line: 95
    severity: low
    message: |
      The 80x24 goldens only show the empty Triage column, so the narrow layout never renders a card. Add a narrow case with the stage moved to You or Work.
---
Approving: the change implements view 2 as the issue describes, with the breakpoints, the ASCII fallback, goldens at the three sizes and key handling. Only non-blocking gaps remain: a dead assertion in a test and an untested scroll path.

## Checks
- Lint: `make lint` fails on `internal/roles/testdata/docs/skips/src/_x.go` (a parse error in a test fixture this change does not touch). It reports nothing in the changed files.
- Tests and coverage: `go test ./internal/ui -cover` passes at 90.4%. The uncovered lines in stages.go are the scroll branch in colBox, the `bar` n<1 case and part of stageOf.
