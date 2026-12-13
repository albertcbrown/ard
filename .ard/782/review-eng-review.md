---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/stages.go"
    line: 337
    severity: low
    message: |
      The bare `{` block left where the old `if` was is still there. It does nothing and adds nesting. Remove the braces and dedent the body.
---
The Done column is now a rolling 24h window from the snapshot time, with new title and strip label, newest first, and the docs updated. The 24h boundary, a later running job, a failed latest job and the unchanged budget day are tested. Only a cosmetic leftover remains, so this is approved.

## Checks
- Lint: the repository's lint entry point was not run. `gofmt -l` and `go vet` on internal/snapshot and internal/ui are clean.
- Tests: `go test ./internal/snapshot ./internal/ui` passes.
- Diff coverage: not measured. `finishedViews` and `issueCost` are exercised by TestFinishedWindow and TestIssuesAndCache, and the card building by TestDoneColumnRolling24h and the goldens.

## Previous findings
- internal/ui/stages.go (bare block): still present at line 337, low and non-blocking.
