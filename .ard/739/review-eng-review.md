---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/dashboard.go"
    line: 87
    severity: info
    message: |
      idleReason ranks stages with a fixed switch (worker, review) and treats any other role stage as rank 0.
      A future stage would sort below worker. No action needed now.
---
The change filters the Issues box to open issues with an ard: label, replaces the false "done" with an idle or stage reason, and refreshes or removes cached issues on GetIssue and ListIssues. It matches the issue and its test plan, and I found no blocking problems.

## Checks
- Lint: `make lint` stops at `go vet` with a parse error in `internal/roles/testdata/docs/skips/src/_x.go`. The change did not touch that file, so I treated it as pre-existing. I did not run the other lint steps.
- Tests: `go test ./internal/ui ./internal/servecmd` passes, including the new TestDashRows and TestCachingReaderGetAndList.
- Diff coverage: not measured. Every new function (hasArdLabel, idleReason, GetIssue, ListIssues, cacheIssues) is exercised by those tests.
