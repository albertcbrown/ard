---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/dashboard.go"
    line: 89
    severity: info
    message: |
      idleReason ranks stages with a fixed switch (worker, review) and treats any other role stage as rank 0.
      A future stage would sort below worker. No action needed now.
---
The change filters the Issues box to open issues with an ard: label, replaces the false "done" with an idle or stage reason, and refreshes or removes cached issues on GetIssue and ListIssues. It follows plan.md and I found no blocking problems.

## Checks
- Lint: not run. `make lint` stopped at `go vet` in the previous round on a parse error in a testdata file this change does not touch, so I did not repeat it.
- Tests: `go test ./internal/ui ./internal/servecmd` passes, including TestDashRows and TestCachingReaderGetAndList.
- Diff coverage: not measured. Every new function (hasArdLabel, idleReason, GetIssue, ListIssues, cacheIssues) is exercised by those tests.

## Previous findings
- internal/ui/dashboard.go (info, fixed stage ranking in idleReason): still present, non-blocking, now at line 89.
