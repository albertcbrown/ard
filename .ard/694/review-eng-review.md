---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/committer/merge.go"
    line: 54
    severity: low
    blocking: false
    message: |
      An error from IsAncestor is folded into ErrMergeParent, so a transient git failure looks like a malformed merge parent.
      Return the error when err != nil and only use ErrMergeParent when anc is false. No test covers the IsAncestor error path.
---
The committer now merges onto a newer main when no declared path changed, and returns ErrMainMoved (an ErrConflict) otherwise. The worker turns ErrMainMoved into a hold so the merger starts a new conflict round. The change matches the issue's acceptance cases and is covered by new tests.

## Checks
- `go build ./...` passed. `go test ./internal/committer ./internal/worker` passed.
- `make lint`: `go vet` ran, then failed on `internal/roles/testdata/docs/skips/src/_x.go`, a testdata file the change did not touch. Nothing was reported on the changed files.
- Diff coverage: not measured with a profile. The tests exercise the clean-advance, conflicting-advance and non-ancestor branches, plus the worker hold. The IsAncestor and ChangedPaths error returns are not exercised.
