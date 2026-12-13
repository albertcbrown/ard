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
      A bare `{` block is left where the old `if strings.HasSuffix(...)` was. It does nothing and adds nesting. Remove the braces and dedent the body.
---
The Done column is now a rolling 24h window from the snapshot time. It is newest first, and the window boundary, a running later job, a failed latest job and the unchanged budget day are tested. Only a cosmetic leftover remains, so this is approved.

## Checks
- Lint: not re-run in full. `go vet` and `gofmt -l` on internal/snapshot and internal/ui are clean.
- Tests: `go test ./internal/snapshot ./internal/ui` passes.
- Diff coverage: not run. `finishedViews` and `issueCost` are exercised by TestFinishedWindow and TestIssuesAndCache, and the card building by TestDoneColumnRolling24h and the goldens.

## Previous findings
- internal/snapshot/snapshot.go (fake state coupled to EndedSince call order): resolved. The fake now keeps separate `since` and `since24` fields, and TestFinishedWindow checks the window start.
