---
role: eng-review
status: done
attempt: 1
verdict: changes
findings:
  - file: "internal/ui/ctllog_test.go"
    line: 78
    severity: high
    blocking: true
    message: |
      plan.md's test case (f), "action unbound: hint dropped", was not written.
      The `logHint` branch for an empty key label is never run (83% coverage). Add a test that unbinds `full_log` (or makes `keyLabel` return "") and checks the box title shows no "full log" at all three widths, and that no stray "  " or path-only gap appears.
  - file: "internal/ui/ctllog.go"
    line: 107
    severity: medium
    message: |
      The tick refresh (`ctlRefresh`, called from `Update`) is untested, and so is the follow-the-end behaviour when new lines arrive. Add a test that opens the page, changes the injected `readLog` result, sends the tick message, and checks the new line is shown.
  - file: "internal/ui/ctllog_test.go"
    line: 20
    severity: medium
    message: |
      Plan case (c) names wrap `w`, but no test presses it. The page-up/down scroll keys are not tested either (`ctlLogKey` has 58% coverage). The "mark" toast branch and the `help`/`quit` branches are also unexecuted. Add a case for wrap and for scrolling.
  - file: "internal/ui/ctllog.go"
    line: 124
    severity: low
    message: |
      `ctlScrollBy` is never called and has 0% coverage. It is dead code, so remove it.
  - file: "internal/ui/testdata/dashboard-help-80x24.golden"
    line: 22
    severity: info
    message: |
      plan.md expected the goldens to stay unchanged. They changed because help gained a row. The 80x24 golden lost its trailing blank row, which is expected from the added line.
---
The feature matches the issue and plan: the action is registered, the hint is built from the effective key and hidden without a log path, and the docs are updated. It needs changes because plan.md's "action unbound" test case is missing. The tick refresh and wrap are also untested.

## Checks
- Lint: `make lint` runs `go vet ./...` and `gofmt -l .`. Its output was dominated by dependency downloads and by an existing parse error in `internal/roles/testdata/docs/skips/src/_x.go`, which the change did not touch. `go vet` and `gofmt -l` on `internal/ui` and `internal/keymap` are clean.
- Tests: `go test ./internal/ui ./internal/keymap ./internal/docscheck` pass.
- Diff coverage: `tailFile` 83%, `logHint` 83%, `ctlRefresh` 50%, `ctlLogKey` 58%, `ctlScrollBy` 0%. See the findings above.
