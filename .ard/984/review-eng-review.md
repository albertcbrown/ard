---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/issuelist_bar_test.go"
    line: 61
    severity: low
    message: |
      The scroll test's last-row check only looks for "[ ]", which any unselected item satisfies, so it does not prove the window ends on the selected item.
      Consider asserting the exact label of the final item (for example "label: <last>" or "status: <last>").
---
The change adds test-only files that match plan.md and cover all three functions the issue names, with 100% statement coverage on each. Approved.

## Checks
- Lint: `make lint` ran `go vet`, which reported a parse error in `internal/roles/testdata/docs/skips/src/_x.go`. That file is a testdata fixture the change did not touch. The output was cut off, so I could not see the rest of the lint run.
- Tests: `go test ./internal/ui -run 'TestChecked|TestIlBar|TestJobName'` passes.
- Diff coverage: `checkbox`, `ilBarRows` and `jobName` are each at 100.0%.
