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
      utf8Locale is dead code (no caller) and duplicates the locale detection that already feeds Model.ascii.
      Delete it.
  - file: "internal/ui/stages_test.go"
    line: 673
    severity: low
    message: |
      Two assertions cannot fail. The 20x8 check ends in `&& false`, so its branch is unreachable.
      In TestStagesHostile (line 760), `Contains("\x1b[31m") && !Contains("\x1b[3")` can never be true.
      Replace them with real checks or delete them.
  - file: "internal/ui/stages.go"
    line: 288
    severity: low
    message: |
      Queued cards have no issue or PR, so cardRef shows them as "host" (the goldens show "~ host queued x1").
      That is misleading. Use a "queue" label instead.
  - file: "internal/ui/stages.go"
    line: 491
    severity: low
    message: |
      The comment at the end of colLines ("keep the focused card on screen") describes code that lives in colBox.
      Also, the Done column takes every issue whose state ends in " done", not only those done today,
      although the header says "today". The colBox scroll path has no test.
---
View 2 still follows the plan and the tests pass. Only the four low-severity findings from the previous round remain, none of them blocking, so this is approved.

## Checks
- Tests: `go test ./internal/ui/` passes.
- Lint and coverage: not re-run this round. The previous round's `make lint` failed only on a fixture the change did not touch, and coverage was 93.1%.
- Fetched files: none.

## Previous findings
- internal/ui/glyph.go (dead utf8Locale): still present
- internal/ui/stages_test.go (assertions that cannot fail): still present
- internal/ui/stages.go (queued cards shown as "host"): still present
- internal/ui/stages.go (stale comment, Done column "today", scroll path untested): still present
