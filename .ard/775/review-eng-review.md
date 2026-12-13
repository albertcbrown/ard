---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/help_test.go"
    line: 197
    severity: low
    message: |
      plan.md's edge cases name a load error and `jobs == nil`, where `?` must still open the job help.
      Only the no-files case is tested (lines 197-206). Add the other two cases to TestJobPageKeyConsistency.
---
The change follows plan.md: job-page help with Move, Look and Other groups, the new footer, the renderHelp case, regenerated goldens and the proposal update. It has no blocking problems. Approved.

## Checks
- Tests: `go test ./internal/ui -run 'Job|Help'` passes.
- Lint: not re-run this round. The previous round's `make lint` failed in an unrelated testdata file.
- Diff coverage: no line-level profile. The tests run the added help.go and view.go lines (jobPageHelp, the footer, the renderHelp branch).

## Previous findings
- internal/ui/help_test.go (load error and `jobs == nil` cases): still present. It is low and non-blocking.
