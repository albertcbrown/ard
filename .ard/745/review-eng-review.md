---
role: eng-review
status: done
attempt: 2
verdict: changes
findings:
  - file: "internal/snapshot/config.go"
    line: 107
    severity: high
    blocking: true
    message: |
      The config screen still does not show `intervals.issues`, which the issue's "Done when" list requires.
      The `Intervals` list stops at `approvals`, and the change does not touch this file.
      Add `{"issues", time.Duration(iv.Issues)}` and a test or golden covering the config screen line.
  - file: "internal/servecmd/issues.go"
    line: 21
    severity: low
    message: |
      The doc comment starts with "issuesLoop owns..." but sits on the type `issuesTicker`. Rename it to match.
---
The previous blocking finding is still present: `intervals.issues` is not shown on the config screen, a stated acceptance item. The rest of the change is unchanged and its tests pass.

## Checks
- Lint: gofmt reports nothing on the changed packages.
- Tests: `go test` on servecmd, snapshot, ui and config all pass.

## Previous findings
- internal/snapshot/config.go: still present
- internal/servecmd/issues.go (doc comment): still present
- internal/snapshot/issues.go (long comment line): resolved; no over-long line remains
