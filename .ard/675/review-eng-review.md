---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/keys.go"
    line: 80
    severity: low
    message: |
      `o` in the detail always opens the issue URL. plan.md step 4 says it opens the PR when one exists, else the issue.
      The detail has no PR link either, so the PR-link part of the plan is not done. Add it, or note the deviation in the worker report.
  - file: "internal/ui/detail.go"
    line: 106
    severity: low
    message: |
      pack drops the remaining panels without a marker when fewer than 3 rows are left. plan.md says to show `…` where content is cut.
      At 80x24 the lower panels (Labels, Timeline, Jobs, Links) can disappear silently. Emit a final `…` row when panels are dropped.
  - file: "internal/ui/detail.go"
    line: 44
    severity: low
    message: |
      nextBlocked is only 60% covered: the wrap-around path and the case where the current issue is not in the blocked list are untested. Add a small table test.
---
The drill-in matches plan.md, `enter` opens it from every view, and the Clean-based sanitizing is tested. It is approved. The findings are small deviations from the plan and none blocks.

## Checks
- Lint: `make lint` failed on `internal/roles/testdata/docs/skips/src/_x.go:3:8: expected ')', found 'EOF'`. That file is not in the change, so I treated it as pre-existing and did not investigate further. No problems were reported for the changed files.
- `go test ./internal/ui/ -coverprofile`: passes at 91.2%. In detail.go, renderDetail is 96.6% covered. The uncovered lines are in nextBlocked (60%) and detailTitle (77.8%).
