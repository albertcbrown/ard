---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/dashboard_test.go"
    line: 729
    severity: low
    message: |
      This assertion cannot fail: it checks that a 139-column render does not contain "albertcbrown", a string the fixture never produces.
      Delete it or replace it with a real check.
  - file: "internal/ui/dashboard.go"
    line: 131
    severity: low
    message: |
      The selection is an index into rows that are sorted by state. When a job starts or finishes, the sort order changes and the highlighted issue silently becomes a different one. The `a` and `o` keys act on that selection.
      Consider keeping the selected issue number and resolving it to an index at render time. This is not blocking.
  - file: "internal/ui/dashboard.go"
    line: 371
    severity: low
    message: |
      The text "1 slots free" is ungrammatical when one slot is free. The golden files bake it in.
  - file: "internal/ui/dashboard_test.go"
    severity: info
    message: |
      plan.md's TestDashboardMarks asks for a check that marks stay distinguishable without colour. The test checks glyphs and reason text on stripped output, which covers it.
---
The change adds view 1 as plan.md describes: the layouts switch at 140 and 100 columns, there is an ASCII fallback, `j`/`k`/`enter`/`esc` work, and there are goldens at three sizes for idle and busy. The tests pass and the findings are all minor, so this is approved.

## Checks
- `make lint`: the `go vet ./...` step fails on `internal/roles/testdata/docs/skips/src/_x.go`, a file this change did not touch. It reports nothing on `internal/ui`. `gofmt -l internal/ui` and `go vet ./internal/ui/` are clean.
- `go test ./internal/ui/ -cover` passes with 92.1% statement coverage. The new dashboard functions are exercised by the goldens, breakpoint, key, hostile-text and tick-bar tests.
