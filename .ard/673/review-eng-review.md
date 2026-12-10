---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/timeline.go"
    line: 539
    severity: low
    message: |
      An active (running) tick shows "next running", where plan.md says it should show "running".
      Also, diamonds are not repeated at the loop interval; the plan only asked for that when the interval is known.
      Neither blocks. Drop the "next " prefix when `t.Active`.
  - file: "internal/ui/timeline_test.go"
    line: 911
    severity: low
    message: |
      The breakpoint test's assertion is loose. Its `||` fallback strips the trailing newline from the wanted string, so "Jobs\n" at 100 and 139 reduces to a plain "Jobs" substring match.
      The explicit negative checks for 139 and 100 still pin the layouts down, so this is only a clarity point.
  - file: "internal/ui/model.go"
    line: 33
    severity: info
    message: |
      The gofmt realignment of the struct fields touches the existing `ascii`, `tab` and `focusDetail` lines. That is harmless but adds conflict surface with views 1-3 and 5 (#670-#672).
---
View 4 follows plan.md: three layouts picked by width, an ASCII glyph fallback, `j`/`k`/`enter`/`esc` keys, and goldens for idle and busy fixtures at the three sizes. The tests pass and no blocking problems were found, so this is approved.

## Checks
- Lint: `make lint` printed only a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, a deliberately broken fixture the change does not touch. Nothing was reported on the changed files.
- Tests and diff coverage: `go test ./internal/ui -cover` passes, with 92.5% of statements covered. In `timeline.go` the uncovered lines are small branches only (`isUTF8` fallthrough, `colAt` guard, a few edge branches). Every core function is exercised by the goldens and the edge tests.
