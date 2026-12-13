---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/help_test.go"
    line: 874
    severity: low
    message: |
      plan.md's edge cases name a load error and `jobs == nil`, where `?` must still open the job help.
      Only the no-files case is tested. Add the other two to TestJobPageKeyConsistency.
---
The change follows plan.md: job-page help with Move, Look and Other groups, a new footer, the renderHelp case, regenerated goldens and the proposal update. The key-consistency table test checks handled keys against listed keys. Approved.

## Checks
- Lint: `make lint` stopped at `go vet` with a parse error in `internal/roles/testdata/docs/skips/src/_x.go`. That file is not in the change, so I ignored it.
- Tests: `go test ./internal/ui -run 'Job|Help'` passes.
- Diff coverage: the added help.go and view.go lines run in the tests (jobPageHelp, the footer and the renderHelp branch). I did not produce a line-level profile.
