---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "docs/proposal.md-e"
    severity: medium
    message: |
      The stray 649-line backup file docs/proposal.md-e (a `sed -i -e` leftover) is still committed, for the second round. Nobody asked for it and it duplicates the proposal. Delete it from the PR before merge. It does not change behaviour, so it does not block.
  - file: "internal/ui/dashboard.go"
    line: 78
    severity: low
    message: |
      hasArdLabel and the same prefix loop in servecmd/snapshot.go are two copies of the "has an ard: label" rule. Consider moving it to the labels package.
---
The change filters the Issues box to issues with `ard:` labels, adds the idle row kind and keeps the cache current on GetIssue and ListIssues. It matches the issue, and its tests pass. The stray `docs/proposal.md-e` is still in the PR and should be deleted, but it does not block.

## Checks
- Lint: not run. This round I only ran the tests.
- Tests: `go test ./internal/ui ./internal/servecmd` passes.
- Diff coverage: no profile run. By reading, the new functions are exercised by the dashboard and cache tests plus the goldens.

## Previous findings
- docs/proposal.md-e: still present
- internal/ui/dashboard.go: still present (low, line 78)
