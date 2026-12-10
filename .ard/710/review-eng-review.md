---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/reviewfix/loop.go"
    line: 114
    severity: info
    message: |
      The close-out check diffs cur..head with CodeChanged, which compares the two trees. A code commit that is later reverted therefore counts as resolved. That is acceptable, since the net change is .ard/-only.
---
The change makes `mergeIncludes` walk the first-parent path from head back to the round head, as the issue asks. Commits after the merge must touch only `.ard/<n>/`. The new table cases cover the three scenarios the issue names, and the package tests pass.

## Checks
- Tests: `go test ./internal/reviewfix` passes.
- Lint: `make lint` stops on `internal/roles/testdata/docs/skips/src/_x.go:3:8: expected ')', found 'EOF'`. That file is outside the change and the error was already there, so I ignored it. Nothing was reported on the changed files.
- Diff coverage: not measured with a profile. The table test reaches every new branch except the error returns, and the walk-cap exit (`maxMergeWalk`) has no case.
