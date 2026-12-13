---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/help.go"
    line: 267
    severity: info
    message: |
      The issue lists the groups Change the issue, Filter and Run, but no key does those on the job page. The help omits them, as plan.md says, and the issue's rule "no key that does nothing here" wins. Say so in the PR description.
---
The job-page help lists exactly the keys `jobKey` and the global handlers accept, with a table test in both directions. The footer is within 80 cells, the goldens are regenerated, and the change follows plan.md. Approved.

## Checks
- `go test ./internal/ui`: passes, including the new help, key-consistency, footer-width and golden tests.
- `make lint`: `go vet ./...` stopped on `internal/roles/testdata/docs/skips/src/_x.go` (a parse error in an existing fixture the change does not touch). I did not rerun the other lint steps.
- Diff coverage: not measured. The new `jobPageHelp`, the `renderHelp` branch and the footer text are all exercised by the new tests.
