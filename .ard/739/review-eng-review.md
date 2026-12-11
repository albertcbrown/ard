---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "docs/proposal.md-e"
    severity: medium
    message: |
      A stray 649-line backup file, docs/proposal.md-e, was committed. It looks like the leftover of `sed -i -e` on macOS.
      Nobody asked for it, and it duplicates the proposal. Delete it from the PR. It is not blocking because it does not change behaviour.
  - file: "internal/ui/dashboard.go"
    line: 76
    severity: low
    message: |
      hasArdLabel and the same prefix loop in servecmd/snapshot.go are two copies of the rule "has an ard: label".
      This is fine for now. If view 2 (#744) reuses the helper, consider moving it to the labels package.
---
The change matches the issue. It filters unlabelled issues in `dashRows`, drops closed issues in `GetIssue` and `ListIssues`, replaces `done` with an idle row for open issues, and adds tests. I approve. Delete the stray `docs/proposal.md-e` file before merge.

## Checks
- Lint: `make lint` runs `go vet`, which failed on `internal/roles/testdata/docs/skips/src/_x.go`. That file is deliberate test data the change did not touch, so I count it as an existing failure. Nothing was reported on the changed files.
- Tests: `go test ./internal/ui ./internal/servecmd` passes.
- Diff coverage: I did not run a coverage profile. By reading, `hasArdLabel`, `idleReason`, `kindOf` and `cacheIssues` are exercised by `TestDashRows` and `TestCachingReaderGetAndList`, and the golden files cover the rendering.
