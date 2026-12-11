---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "docs/proposal.md-e"
    severity: medium
    message: |
      The stray 649-line backup file docs/proposal.md-e (a `sed -i -e` leftover) is still committed. Nobody asked for it and it duplicates the proposal. Delete it from the PR. It does not change behaviour, so it does not block.
  - file: "internal/ui/dashboard.go"
    line: 78
    severity: low
    message: |
      hasArdLabel and the same prefix loop in servecmd/snapshot.go are two copies of the "has an ard: label" rule. Consider moving it to the labels package if view 2 reuses it.
---
The change matches the issue and its tests pass. The stray `docs/proposal.md-e` file from the last round is still there, so please delete it before merge. It is not blocking.

## Checks
- Lint: not run. A `go vet` failure on test data that the change did not touch was seen last round and is unrelated.
- Tests: `go test ./internal/ui ./internal/servecmd` passes.
- Diff coverage: no profile run. By reading, the new functions are exercised by the dashboard and cache tests plus the goldens.

## Previous findings
- docs/proposal.md-e: still present
- internal/ui/dashboard.go: still present (low, now at line 78)
